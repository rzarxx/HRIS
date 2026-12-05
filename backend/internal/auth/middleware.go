package auth

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/rzarxx/HRIS/backend/internal/permission"
	"github.com/rzarxx/HRIS/backend/internal/platform/httpx"
)

const (
	CookieAccess  = "hris_at"
	CookieRefresh = "hris_rt"
	CookieCSRF    = "hris_csrf"
	HeaderCSRF    = "X-CSRF-Token"
)

// Principal adalah identitas hasil verifikasi token.
type Principal struct {
	UserID     uuid.UUID
	EmployeeID uuid.UUID
	SessionID  uuid.UUID
	Role       string
	DeviceID   uuid.UUID
	// Akses akun admin web dari role aksesnya, dibaca dari database setiap request agar toggle langsung
	// berlaku (D81). AccessFull = memegang role penuh.
	AccessFull  bool
	AccessPerms []string
	// Syarat yang belum dipenuhi; fitur selain akun sendiri ditolak sampai dipenuhi. MustChangePassword
	// hanya benar bila kata sandi awal sudah lewat masa tenggang (D77).
	MustChangePassword bool
	MFASetupRequired   bool
	// EmonevPending: sesi aplikasi yang belum mengisi e-monev terbuka; fitur selain e-monev dikunci (D80).
	EmonevPending bool
}

// Access adalah peran dan bagian SDM yang dinilai permission (D81).
func (p Principal) Access() permission.Access {
	return permission.Access{Role: p.Role, Full: p.AccessFull, Perms: p.AccessPerms}
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFrom mengembalikan identitas; handler di balik Authenticate selalu memilikinya.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// SessionState adalah keadaan sesi terkini dari database, bukan dari klaim JWT.
type SessionState struct {
	Active             bool
	MustChangePassword bool
	MFASetupRequired   bool
	UserID             uuid.UUID
	EmployeeID         uuid.UUID
	Role               string
	AccessFull         bool
	AccessPerms        []string
	Client             string
	DeviceID           uuid.NullUUID
	DeviceActive       bool
	// EmonevPending hanya diisi untuk sesi aplikasi (D80).
	EmonevPending bool
}

// SessionChecker memeriksa sesi; sesi dicabut = token langsung mati.
type SessionChecker func(ctx context.Context, sessionID uuid.UUID) (SessionState, error)

// AuthenticateMobile memverifikasi bearer, sesi, dan perangkat sebelum menerima request.
func AuthenticateMobile(signer *TokenSigner, active SessionChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := strings.Fields(r.Header.Get("Authorization"))
			if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
				httpx.WriteError(w, r, httpx.ErrUnauthenticated())
				return
			}
			claims, err := signer.VerifyMobile(header[1])
			if err != nil {
				httpx.WriteError(w, r, httpx.ErrUnauthenticated())
				return
			}
			p, ok := principalFromClaims(claims)
			deviceID, deviceErr := uuid.Parse(claims.DID)
			if !ok || deviceErr != nil {
				httpx.WriteError(w, r, httpx.ErrUnauthenticated())
				return
			}
			state, err := active(r.Context(), p.SessionID)
			if err != nil {
				httpx.WriteError(w, r, err)
				return
			}
			if !state.Active || state.Client != "mobile" || !state.DeviceActive || !state.DeviceID.Valid || state.DeviceID.UUID != deviceID || state.UserID != p.UserID || state.EmployeeID != p.EmployeeID || state.Role != p.Role {
				httpx.WriteError(w, r, httpx.ErrUnauthenticated())
				return
			}
			p.DeviceID = deviceID
			p.MustChangePassword, p.MFASetupRequired = state.MustChangePassword, state.MFASetupRequired
			p.EmonevPending = state.EmonevPending
			p.AccessFull, p.AccessPerms = state.AccessFull, state.AccessPerms
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		})
	}
}

// Authenticate memverifikasi cookie hris_at lalu mengecek sesi dan CSRF (urutan F2).
func Authenticate(signer *TokenSigner, active SessionChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(CookieAccess)
			if err != nil {
				httpx.WriteError(w, r, httpx.ErrUnauthenticated())
				return
			}
			claims, err := signer.Verify(cookie.Value)
			if err != nil {
				httpx.WriteError(w, r, httpx.ErrUnauthenticated())
				return
			}
			p, ok := principalFromClaims(claims)
			if !ok {
				httpx.WriteError(w, r, httpx.ErrUnauthenticated())
				return
			}
			state, err := active(r.Context(), p.SessionID)
			if err != nil {
				httpx.WriteError(w, r, err)
				return
			}
			if !state.Active || state.Client != "web" {
				httpx.WriteError(w, r, httpx.ErrUnauthenticated())
				return
			}
			p.MustChangePassword = state.MustChangePassword
			p.MFASetupRequired = state.MFASetupRequired
			p.AccessFull, p.AccessPerms = state.AccessFull, state.AccessPerms
			if !CSRFValid(r) {
				httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "CSRF_INVALID", "Sesi keamanan halaman sudah berakhir. Silakan muat ulang halaman."))
				return
			}
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		})
	}
}

func principalFromClaims(c *Claims) (Principal, bool) {
	userID, err1 := uuid.Parse(c.Subject)
	employeeID, err2 := uuid.Parse(c.EID)
	sessionID, err3 := uuid.Parse(c.SID)
	if err1 != nil || err2 != nil || err3 != nil {
		return Principal{}, false
	}
	return Principal{UserID: userID, EmployeeID: employeeID, SessionID: sessionID, Role: c.Role}, true
}

// CSRFValid menerapkan double-submit cookie pada semua method selain GET.
func CSRFValid(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	cookie, err := r.Cookie(CookieCSRF)
	if err != nil || cookie.Value == "" {
		return false
	}
	header := r.Header.Get(HeaderCSRF)
	return subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(header)) == 1
}

// Require menolak bila role tidak memiliki SEMUA permission yang diminta.
func Require(keys ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := PrincipalFrom(r.Context())
			if !ok {
				httpx.WriteError(w, r, httpx.ErrUnauthenticated())
				return
			}
			// Sandi sementara dan MFA wajib lebih dulu dipenuhi (F3, F4).
			if p.MustChangePassword {
				httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "PASSWORD_CHANGE_REQUIRED", "Silakan ganti kata sandi terlebih dahulu."))
				return
			}
			if p.MFASetupRequired {
				httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "MFA_SETUP_REQUIRED", "Aktifkan verifikasi dua langkah terlebih dahulu."))
				return
			}
			// E-monev yang terbuka wajib diisi dulu; hanya e-monev dan presensi yang tetap terbuka (D80).
			if p.EmonevPending && !emonevRoute(keys) {
				httpx.WriteError(w, r, httpx.NewError(http.StatusForbidden, "EMONEV_REQUIRED", "Silakan isi e-monev terlebih dahulu."))
				return
			}
			for _, key := range keys {
				if !permission.Allows(p.Access(), key) {
					httpx.WriteError(w, r, httpx.ErrForbidden())
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// emonevOpen adalah izin yang rutenya tetap terbuka saat e-monev wajib diisi: e-monev sendiri, dan
// presensi beserta syaratnya (wajah, perangkat) agar Pejuang tidak terlambat atau lupa pulang (D80).
var emonevOpen = map[string]bool{
	permission.EmonevRespond:    true,
	permission.EmonevResultRead: true,
	permission.AttendanceClock:  true,
	permission.AttendanceRead:   true,
	permission.FaceEnroll:       true,
	permission.DeviceRegister:   true,
}

// emonevRoute: rute yang hanya meminta izin di emonevOpen tetap terbuka saat e-monev wajib diisi.
func emonevRoute(keys []string) bool {
	if len(keys) == 0 {
		return false
	}
	for _, k := range keys {
		if !emonevOpen[k] {
			return false
		}
	}
	return true
}
