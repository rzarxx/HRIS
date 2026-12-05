package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rzarxx/HRIS/backend/internal/audit"
	"github.com/rzarxx/HRIS/backend/internal/permission"
	"github.com/rzarxx/HRIS/backend/internal/platform/database"
	"github.com/rzarxx/HRIS/backend/internal/platform/fieldcrypt"
	"github.com/rzarxx/HRIS/backend/internal/platform/httpx"
	"github.com/rzarxx/HRIS/backend/internal/platform/pgconv"
	"github.com/rzarxx/HRIS/backend/internal/platform/phone"
	"github.com/rzarxx/HRIS/backend/internal/store"
)

const (
	maxLoginAttempts = 5
	lockoutDuration  = 15 * time.Minute
	webIdleTTL       = 30 * time.Minute
	webAbsoluteTTL   = 12 * time.Hour
)

// Service memuat aturan login dan sesi (MASTER.md §5.2, F4, F6).
type Service struct {
	pool   *pgxpool.Pool
	q      *store.Queries
	signer *TokenSigner
	// fieldCipher mengenkripsi secret TOTP.
	fieldCipher *fieldcrypt.Cipher
	// requireMFA mewajibkan MFA untuk role sdm (MASTER.md §5.2).
	requireMFA bool
	// dummyHash dipakai saat email tidak ada agar waktu respons tidak membocorkan keberadaan akun.
	dummyHash string
	// bindDevice mengikat perangkat saat login mobile (F5).
	bindDevice DeviceBinder
	// mailer mengirim email akun (reset kata sandi, pemberitahuan keamanan); nil bila tidak dipasang.
	mailer Mailer
	// publicWebURL adalah alamat web admin untuk tautan di email (PUBLIC_WEB_URL).
	publicWebURL string
}

func NewService(pool *pgxpool.Pool, signer *TokenSigner, fieldCipher *fieldcrypt.Cipher, requireMFA bool) (*Service, error) {
	dummy, err := HashPassword("dummy-untuk-menyamakan-waktu")
	if err != nil {
		return nil, err
	}
	return &Service{pool: pool, q: store.New(pool), signer: signer, fieldCipher: fieldCipher, requireMFA: requireMFA, dummyHash: dummy}, nil
}

// Tokens adalah hasil login atau refresh, ditulis ke cookie oleh handler.
type Tokens struct {
	Access  string
	Refresh string
	CSRF    string
}

func errInvalidCredentials() error {
	return httpx.NewError(http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS", "NIPY, email, nomor WA, atau kata sandi belum sesuai. Silakan periksa kembali.")
}

// Login mengembalikan user ID dan token. Pesan gagal selalu generik.
func (s *Service) Login(ctx context.Context, identifier, password string, ip *netip.Addr, userAgent string, now time.Time) (uuid.UUID, Tokens, error) {
	user, err := s.checkPassword(ctx, identifier, password, ip, now)
	if err != nil {
		return uuid.Nil, Tokens{}, err
	}

	// MFA aktif: sesi baru dibuat setelah kode TOTP benar.
	mfa, err := s.q.GetUserMfa(ctx, user.ID)
	if err != nil && !pgconv.IsNoRows(err) {
		return uuid.Nil, Tokens{}, err
	}
	if err == nil && mfa.EnabledAt.Valid {
		mfaToken, err := s.signer.SignMFA(user.ID, now)
		if err != nil {
			return uuid.Nil, Tokens{}, err
		}
		return uuid.Nil, Tokens{}, &httpx.Error{
			Status:  http.StatusUnauthorized,
			Code:    "AUTH_MFA_REQUIRED",
			Message: "Masukkan kode dari aplikasi authenticator.",
			Details: map[string]any{"mfa_token": mfaToken},
		}
	}
	tokens, err := s.startSession(ctx, user.ID, user.EmployeeID, string(user.Role), ip, userAgent, now)
	if err != nil {
		return uuid.Nil, Tokens{}, err
	}
	return user.ID, tokens, nil
}

// VerifyMFA menyelesaikan login dari token sementara dan kode TOTP atau kode pemulihan.
// findLoginUser mencari akun dari NIPY, email, atau nomor WA (D53). Identitas berisi "@" selalu
// dibaca sebagai email; selain itu NIPY dicoba lebih dulu, lalu nomor WA, agar NIPY yang kebetulan
// berupa angka tidak tertukar dengan nomor orang lain.
func (s *Service) findLoginUser(ctx context.Context, identifier string) (store.GetUserForLoginRow, error) {
	return lookupLoginUser(ctx, s.q, identifier)
}

func lookupLoginUser(ctx context.Context, q *store.Queries, identifier string) (store.GetUserForLoginRow, error) {
	identifier = strings.TrimSpace(identifier)
	if strings.Contains(identifier, "@") {
		return q.GetUserForLogin(ctx, store.GetUserForLoginParams{Email: pgtype.Text{String: identifier, Valid: true}})
	}
	user, err := q.GetUserForLogin(ctx, store.GetUserForLoginParams{Nip: pgtype.Text{String: identifier, Valid: true}})
	if !pgconv.IsNoRows(err) {
		return user, err
	}
	if normalized, ok := phone.Normalize(identifier); ok {
		return q.GetUserForLogin(ctx, store.GetUserForLoginParams{Phone: pgtype.Text{String: normalized, Valid: true}})
	}
	return user, err
}

// checkPassword memeriksa identitas, sandi, kunci akun, dan status aktif, lalu mencatat kegagalan (F4).
func (s *Service) checkPassword(ctx context.Context, identifier, password string, ip *netip.Addr, now time.Time) (store.GetUserForLoginRow, error) {
	user, err := s.findLoginUser(ctx, identifier)
	if pgconv.IsNoRows(err) {
		_, _ = VerifyPassword(password, s.dummyHash)
		s.auditBestEffort(ctx, audit.Entry{Action: audit.AuthLoginFailed, IP: ip})
		return user, errInvalidCredentials()
	}
	if err != nil {
		return user, err
	}

	if user.LockedUntil.Valid && user.LockedUntil.Time.After(now) {
		return user, &httpx.Error{
			Status:  http.StatusLocked,
			Code:    "AUTH_ACCOUNT_LOCKED",
			Message: "Akun terkunci sementara. Coba lagi nanti.",
			Details: map[string]any{"retry_after_seconds": int(user.LockedUntil.Time.Sub(now).Seconds()) + 1},
		}
	}

	ok, err := VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return user, err
	}
	if !ok || !user.IsActive {
		if err := s.registerFailure(ctx, user.ID, ip, now); err != nil {
			return user, err
		}
		return user, errInvalidCredentials()
	}
	// Kata sandi awal yang lewat masa tenggang tetap bisa dipakai masuk, tetapi sesi itu hanya bisa
	// mengganti kata sandi (D77), agar Pejuang tidak perlu meminta SDM mereset.
	return user, nil
}

func (s *Service) VerifyMFA(ctx context.Context, mfaToken, code string, ip *netip.Addr, userAgent string, now time.Time) (uuid.UUID, Tokens, error) {
	userID, err := s.signer.VerifyMFA(mfaToken)
	if err != nil {
		return uuid.Nil, Tokens{}, httpx.NewError(http.StatusUnauthorized, "AUTH_TOKEN_INVALID", "Waktu verifikasi habis, silakan masuk kembali.")
	}
	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		return uuid.Nil, Tokens{}, err
	}
	if !user.IsActive || (user.LockedUntil.Valid && user.LockedUntil.Time.After(now)) {
		return uuid.Nil, Tokens{}, errInvalidCredentials()
	}
	if err := s.checkMFACode(ctx, userID, code, now); err != nil {
		s.auditBestEffort(ctx, audit.Entry{UserID: audit.Actor(userID), Action: audit.AuthMFAFailed, Entity: "user", EntityID: userID, IP: ip})
		return uuid.Nil, Tokens{}, err
	}
	tokens, err := s.startSession(ctx, userID, user.EmployeeID, string(user.Role), ip, userAgent, now)
	if err != nil {
		return uuid.Nil, Tokens{}, err
	}
	return userID, tokens, nil
}

func (s *Service) startSession(ctx context.Context, userID, employeeID uuid.UUID, role string, ip *netip.Addr, userAgent string, now time.Time) (Tokens, error) {
	tokens := Tokens{}
	err := database.InTx(ctx, s.pool, func(q *store.Queries) error {
		if err := q.RegisterLoginSuccess(ctx, userID); err != nil {
			return err
		}
		refresh, err := NewOpaqueToken()
		if err != nil {
			return err
		}
		ua := pgtype.Text{}
		if userAgent != "" {
			ua = pgtype.Text{String: truncate(userAgent, 256), Valid: true}
		}
		sessionID, err := q.CreateSession(ctx, store.CreateSessionParams{
			UserID:            userID,
			Client:            "web",
			RefreshHash:       HashToken(refresh),
			Ip:                ip,
			UserAgent:         ua,
			IdleExpiresAt:     pgconv.Time(now.Add(webIdleTTL)),
			AbsoluteExpiresAt: pgconv.Time(now.Add(webAbsoluteTTL)),
		})
		if err != nil {
			return err
		}
		if tokens, err = s.issue(userID, employeeID, sessionID, role, refresh, now); err != nil {
			return err
		}
		return audit.Write(ctx, q, audit.Entry{
			UserID: audit.Actor(userID), Action: audit.AuthLoginSuccess, Entity: "session", EntityID: sessionID, IP: ip,
		})
	})
	return tokens, err
}

func (s *Service) registerFailure(ctx context.Context, userID uuid.UUID, ip *netip.Addr, now time.Time) error {
	return database.InTx(ctx, s.pool, func(q *store.Queries) error {
		row, err := q.RegisterLoginFailure(ctx, store.RegisterLoginFailureParams{
			ID:          userID,
			MaxAttempts: maxLoginAttempts,
			LockedUntil: pgconv.Time(now.Add(lockoutDuration)),
		})
		if err != nil {
			return err
		}
		if err := audit.Write(ctx, q, audit.Entry{
			UserID: audit.Actor(userID), Action: audit.AuthLoginFailed, Entity: "user", EntityID: userID, IP: ip,
		}); err != nil {
			return err
		}
		if row.FailedLoginCount == maxLoginAttempts {
			return audit.Write(ctx, q, audit.Entry{
				UserID: audit.Actor(userID), Action: audit.UserLocked, Entity: "user", EntityID: userID, IP: ip,
			})
		}
		return nil
	})
}

// Refresh merotasi refresh token. Token lama yang dipakai ulang mencabut sesi (F6).
func (s *Service) Refresh(ctx context.Context, refresh string, ip *netip.Addr, now time.Time) (Tokens, error) {
	sess, next, err := s.rotate(ctx, refresh, "web", webIdleTTL, ip, now)
	if err != nil {
		return Tokens{}, err
	}
	return s.issue(sess.UserID, sess.EmployeeID, sess.ID, string(sess.Role), next, now)
}

// rotate memeriksa refresh token milik jenis klien itu saja, lalu menggantinya dengan yang baru.
func (s *Service) rotate(ctx context.Context, refresh, client string, idleTTL time.Duration, ip *netip.Addr, now time.Time) (store.GetSessionByRefreshHashRow, string, error) {
	var none store.GetSessionByRefreshHashRow
	if refresh == "" {
		return none, "", httpx.ErrUnauthenticated()
	}
	hash := HashToken(refresh)
	sess, err := s.q.GetSessionByRefreshHash(ctx, hash)
	if pgconv.IsNoRows(err) {
		return none, "", s.handleReuse(ctx, hash, client, ip)
	}
	if err != nil {
		return none, "", err
	}
	if sess.Client != client || sess.RevokedAt.Valid || !sess.IsActive ||
		now.After(sess.IdleExpiresAt.Time) || now.After(sess.AbsoluteExpiresAt.Time) {
		return none, "", httpx.ErrUnauthenticated()
	}
	// Sesi mobile mati bersama perangkatnya, walau pencabutan sesi saat perangkat dicabut terlewat.
	if client == "mobile" && (!sess.DeviceID.Valid || !sess.DeviceStatus.Valid || sess.DeviceStatus.DeviceStatus == store.DeviceStatusRevoked) {
		return none, "", httpx.ErrUnauthenticated()
	}

	next, err := NewOpaqueToken()
	if err != nil {
		return none, "", err
	}
	idle := now.Add(idleTTL)
	if idle.After(sess.AbsoluteExpiresAt.Time) {
		idle = sess.AbsoluteExpiresAt.Time
	}
	if err := s.q.RotateSession(ctx, store.RotateSessionParams{
		ID: sess.ID, NewHash: HashToken(next), IdleExpiresAt: pgconv.Time(idle),
	}); err != nil {
		return none, "", err
	}
	return sess, next, nil
}

func (s *Service) handleReuse(ctx context.Context, hash, client string, ip *netip.Addr) error {
	prev, err := s.q.GetSessionByPrevRefreshHash(ctx, store.GetSessionByPrevRefreshHashParams{PrevRefreshHash: pgtype.Text{String: hash, Valid: true}, Client: client})
	if pgconv.IsNoRows(err) {
		return httpx.ErrUnauthenticated()
	}
	if err != nil {
		return err
	}
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		if err := q.RevokeSession(ctx, store.RevokeSessionParams{
			ID: prev.ID, RevokeReason: pgtype.Text{String: "refresh_reuse", Valid: true},
		}); err != nil {
			return err
		}
		return audit.Write(ctx, q, audit.Entry{
			UserID: audit.Actor(prev.UserID), Action: audit.AuthRefreshReuse, Entity: "session", EntityID: prev.ID, IP: ip,
		})
	})
	if err != nil {
		return err
	}
	return httpx.ErrUnauthenticated()
}

// Logout mencabut sesi dari access token yang sudah diverifikasi middleware.
func (s *Service) Logout(ctx context.Context, p Principal, ip *netip.Addr) error {
	return database.InTx(ctx, s.pool, func(q *store.Queries) error {
		if err := q.RevokeSession(ctx, store.RevokeSessionParams{
			ID: p.SessionID, RevokeReason: pgtype.Text{String: "logout", Valid: true},
		}); err != nil {
			return err
		}
		return audit.Write(ctx, q, audit.Entry{
			UserID: audit.Actor(p.UserID), Action: audit.AuthLogout, Entity: "session", EntityID: p.SessionID, IP: ip,
		})
	})
}

// SessionState dipakai middleware agar sesi yang dicabut langsung mati.
func (s *Service) SessionState(ctx context.Context, sessionID uuid.UUID) (SessionState, error) {
	row, err := s.q.GetSessionAuthState(ctx, sessionID)
	if pgconv.IsNoRows(err) {
		return SessionState{}, nil
	}
	if err != nil {
		return SessionState{}, err
	}
	// Kunci e-monev hanya untuk aplikasi; web admin SDM tetap bisa membuka dan menutup periode (D80).
	emonevPending := false
	if row.IsActive && row.Client == "mobile" {
		if emonevPending, err = s.q.EmonevPendingFor(ctx, row.EmployeeID); err != nil {
			return SessionState{}, err
		}
	}
	return SessionState{
		EmonevPending:      emonevPending,
		Active:             row.IsActive,
		MustChangePassword: row.PasswordChangeRequired,
		MFASetupRequired:   s.mfaSetupRequired(string(row.Role), row.MfaEnabled, row.MfaRequired),
		UserID:             row.UserID,
		EmployeeID:         row.EmployeeID,
		Role:               string(row.Role),
		AccessFull:         row.AccessFull,
		AccessPerms:        row.AccessPerms,
		Client:             row.Client,
		DeviceID:           row.DeviceID,
		DeviceActive:       row.DeviceActive,
	}, nil
}

func (s *Service) mfaSetupRequired(role string, enabled, accountRequired bool) bool {
	return s.requireMFA && permission.RequiresMFA(role, accountRequired) && !enabled
}

// Me membentuk objek baku GET /v1/me (MASTER.md §7.6).
type Me struct {
	UserID     string `json:"user_id"`
	EmployeeID string `json:"employee_id"`
	Role       string `json:"role"`
	// Bagian SDM (D81); kosong untuk peran selain sdm.
	// Role akses akun admin web (D81); kosong untuk peran lain.
	AccessRoles        []Ref    `json:"access_roles"`
	FullName           string   `json:"full_name"`
	Nip                string   `json:"nip"`
	Email              *string  `json:"email"`
	Position           *string  `json:"position"`
	Subdivision        Ref      `json:"subdivision"`
	Division           Ref      `json:"division"`
	Permissions        []string `json:"permissions"`
	MustChangePassword bool     `json:"must_change_password"`
	// PasswordChangeRequired: kata sandi awal lewat masa tenggang, fitur dikunci sampai diganti (D77).
	PasswordChangeRequired bool `json:"password_change_required"`
	// PasswordChangeDueAt: batas masa tenggang kata sandi awal; null bila kata sandi sudah pilihan sendiri.
	PasswordChangeDueAt *string `json:"password_change_due_at"`
	MFAEnabled          bool    `json:"mfa_enabled"`
	// MFARequired menyatakan A2F wajib untuk akun ini (D60).
	MFARequired bool `json:"mfa_required"`
	// DeviceStatus hanya terisi untuk sesi aplikasi, agar aplikasi tahu layar yang harus ditampilkan (F5).
	DeviceStatus *string `json:"device_status"`
	// FaceEnrolled memberi tahu aplikasi apakah harus membuka alur daftar wajah (F7).
	FaceEnrolled bool    `json:"face_enrolled"`
	Phone        *string `json:"phone"`
	HasPhoto     bool    `json:"has_photo"`
	// PhotoUpdatedAt dipakai klien sebagai penanda cache foto profil.
	PhotoUpdatedAt *string `json:"photo_updated_at"`
	// PendingEmail adalah email baru yang menunggu konfirmasi lewat tautan di email itu (D59).
	PendingEmail *string `json:"pending_email"`
	// EmonevPending: ada e-monev terbuka yang belum diisi; aplikasi menampilkan layar e-monev dan fitur lain
	// dikunci (D80).
	EmonevPending bool `json:"emonev_pending"`
}

type Ref struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Service) Me(ctx context.Context, userID, deviceID uuid.UUID) (Me, error) {
	row, err := s.q.GetMe(ctx, userID)
	if pgconv.IsNoRows(err) {
		return Me{}, httpx.ErrUnauthenticated()
	}
	if err != nil {
		return Me{}, err
	}
	role := string(row.Role)
	mfa, err := s.q.GetUserMfa(ctx, userID)
	if err != nil && !pgconv.IsNoRows(err) {
		return Me{}, err
	}
	mfaEnabled := err == nil && mfa.EnabledAt.Valid
	faceEnrolled, err := s.q.EmployeeHasFace(ctx, row.EmployeeID)
	if err != nil {
		return Me{}, err
	}
	var deviceStatus *string
	if deviceID != uuid.Nil {
		status, err := s.q.GetDeviceStatus(ctx, deviceID)
		if err != nil && !pgconv.IsNoRows(err) {
			return Me{}, err
		}
		if err == nil {
			v := string(status)
			deviceStatus = &v
		}
	}
	pendingEmail, err := s.PendingEmail(ctx, userID, time.Now())
	if err != nil {
		return Me{}, err
	}
	emonevPending, err := s.q.EmonevPendingFor(ctx, row.EmployeeID)
	if err != nil {
		return Me{}, err
	}
	roles, err := s.q.UserAccessRoles(ctx, userID)
	if err != nil {
		return Me{}, err
	}
	roleRefs := make([]Ref, len(roles))
	for i, r := range roles {
		roleRefs[i] = Ref{ID: r.ID.String(), Name: r.Name}
	}
	return Me{
		EmonevPending:          emonevPending,
		UserID:                 row.UserID.String(),
		EmployeeID:             row.EmployeeID.String(),
		Role:                   role,
		FullName:               row.FullName,
		Nip:                    row.Nip,
		Email:                  pgconv.TextPtr(row.Email),
		Position:               pgconv.TextPtr(row.Position),
		Subdivision:            Ref{ID: row.SubdivisionID.String(), Name: row.SubdivisionName},
		Division:               Ref{ID: row.DivisionID.String(), Name: row.DivisionName},
		AccessRoles:            roleRefs,
		Permissions:            permission.Keys(permission.Access{Role: role, Full: row.AccessFull, Perms: row.AccessPerms}),
		MustChangePassword:     row.MustChangePassword,
		PasswordChangeRequired: row.PasswordChangeRequired,
		PasswordChangeDueAt:    dueAt(row.MustChangePassword, row.InitialPasswordExpiresAt),
		MFAEnabled:             mfaEnabled,
		MFARequired:            permission.RequiresMFA(role, row.MfaRequired),
		DeviceStatus:           deviceStatus,
		FaceEnrolled:           faceEnrolled,
		Phone:                  pgconv.TextPtr(row.Phone),
		HasPhoto:               row.HasPhoto,
		PhotoUpdatedAt:         pgconv.TimeString(row.PhotoUpdatedAt),
		PendingEmail:           pendingEmail,
	}, nil
}

// dueAt mengembalikan batas masa tenggang kata sandi awal, hanya selama belum diganti.
func dueAt(mustChange bool, expires pgtype.Timestamptz) *string {
	if !mustChange {
		return nil
	}
	return pgconv.TimeString(expires)
}

// ScopeFilter menyatakan data yang boleh dilihat seseorang; dipakai query bertanda scope.
type ScopeFilter struct {
	All            bool
	SubdivisionIDs []uuid.UUID
	DivisionIDs    []uuid.UUID
}

// ResolveScope dihitung dari struktur organisasi di DB, bukan dari klaim JWT (MASTER.md §3.1).
func (s *Service) ResolveScope(ctx context.Context, p Principal, key string) (ScopeFilter, error) {
	head := uuid.NullUUID{UUID: p.EmployeeID, Valid: true}
	switch permission.ScopeOf(p.Access(), key) {
	case permission.ScopeAll:
		return ScopeFilter{All: true}, nil
	case permission.ScopeSubdivision:
		ids, err := s.q.HeadedSubdivisionIDs(ctx, head)
		if err != nil {
			return ScopeFilter{}, err
		}
		return ScopeFilter{SubdivisionIDs: ids}, nil
	case permission.ScopeDivision:
		ids, err := s.q.HeadedDivisionIDs(ctx, head)
		if err != nil {
			return ScopeFilter{}, err
		}
		return ScopeFilter{DivisionIDs: ids}, nil
	default:
		return ScopeFilter{}, httpx.ErrForbidden()
	}
}

func (s *Service) issue(userID, employeeID, sessionID uuid.UUID, role, refresh string, now time.Time) (Tokens, error) {
	access, err := s.signer.Sign(userID, employeeID, sessionID, role, now)
	if err != nil {
		return Tokens{}, err
	}
	csrf, err := NewOpaqueToken()
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{Access: access, Refresh: refresh, CSRF: csrf}, nil
}

func (s *Service) auditBestEffort(ctx context.Context, e audit.Entry) {
	if err := audit.Write(ctx, s.q, e); err != nil && !errors.Is(err, context.Canceled) {
		slog.ErrorContext(ctx, "gagal menulis audit", "action", e.Action, "error", err.Error())
	}
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}
