package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rzarxx/HRIS/backend/internal/audit"
	"github.com/rzarxx/HRIS/backend/internal/platform/database"
	"github.com/rzarxx/HRIS/backend/internal/platform/httpx"
	"github.com/rzarxx/HRIS/backend/internal/platform/pgconv"
	"github.com/rzarxx/HRIS/backend/internal/store"
)

// Reset kata sandi lewat email (D30, MASTER.md §5.2.1).
const (
	resetTokenTTL  = time.Hour
	resetSendLimit = 30 * time.Second
)

// Mailer mengirim email akun. Diisi dari paket mail saat SMTP tersedia; tanpa itu email tidak dikirim.
type Mailer interface {
	Enabled(ctx context.Context) bool
	Send(ctx context.Context, to, subject, body string) error
}

// SetMailer memasang pengirim email dan alamat web publik untuk tautan reset (PUBLIC_WEB_URL).
func (s *Service) SetMailer(m Mailer, publicWebURL string) {
	s.mailer = m
	s.publicWebURL = strings.TrimRight(publicWebURL, "/")
}

// sendAsync mengirim email di latar belakang setelah transaksi selesai, agar lama respons tidak
// membocorkan apa pun dan kegagalan SMTP tidak menggagalkan aksi utama. Kegagalan dicatat di audit.
func (s *Service) sendAsync(userID uuid.UUID, to, purpose, subject, body string) {
	if s.mailer == nil || to == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), resetSendLimit)
		defer cancel()
		if err := s.mailer.Send(ctx, to, subject, body); err != nil {
			slog.Warn("email akun belum terkirim", "purpose", purpose, "error", err.Error())
			s.auditBestEffort(ctx, audit.Entry{
				UserID: audit.Actor(userID), Action: audit.EmailDeliveryFailed, Entity: "user", EntityID: userID,
				Detail: map[string]any{"purpose": purpose},
			})
		}
	}()
}

// notifySecurity mengirim pemberitahuan keamanan ke email terdaftar bila SMTP aktif (best-effort).
func (s *Service) notifySecurity(ctx context.Context, userID uuid.UUID, purpose, what string) {
	if s.mailer == nil || !s.mailer.Enabled(ctx) {
		return
	}
	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil || !user.Email.Valid {
		return
	}
	body := "Assalamu'alaikum.\n\n" + what + " pada akun HRIS Al Bahjah Anda (" +
		time.Now().In(pgconv.WIB).Format("02-01-2006 15:04") + " WIB).\n\n" +
		"Bila ini bukan Anda, segera ganti kata sandi dan hubungi SDM.\n\nEmail ini dikirim otomatis; mohon tidak dibalas."
	s.sendAsync(userID, user.Email.String, purpose, "Pemberitahuan keamanan akun HRIS Al Bahjah", body)
}

func hashResetToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// ForgotPassword membuat tautan reset beserta kode OTP 6 angka (D78) dan mengirim keduanya ke email
// terdaftar. Hasilnya selalu sama agar tidak membocorkan akun mana yang terdaftar atau punya email;
// pemanggil menjawab 202 apa pun yang terjadi. Tanpa PUBLIC_WEB_URL, email hanya berisi kode.
func (s *Service) ForgotPassword(ctx context.Context, identifier string, ip *netip.Addr, now time.Time) error {
	if s.mailer == nil || !s.mailer.Enabled(ctx) {
		return nil
	}
	user, err := s.findLoginUser(ctx, identifier)
	if pgconv.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !user.IsActive || !user.Email.Valid || user.Email.String == "" {
		return nil
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	code, err := newResetCode()
	if err != nil {
		return err
	}
	expires := now.Add(resetTokenTTL)
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		if err := q.InvalidatePasswordResetTokens(ctx, store.InvalidatePasswordResetTokensParams{Now: pgconv.Time(now), UserID: user.ID}); err != nil {
			return err
		}
		if err := q.CreatePasswordResetToken(ctx, store.CreatePasswordResetTokenParams{
			UserID: user.ID, TokenHash: hashResetToken(token), ExpiresAt: pgconv.Time(expires),
			CodeHash: pgtype.Text{String: hashResetCode(user.ID, code), Valid: true},
		}); err != nil {
			return err
		}
		return audit.Write(ctx, q, audit.Entry{
			UserID: audit.Actor(user.ID), Action: audit.AuthPasswordResetRequested, Entity: "user", EntityID: user.ID, IP: ip,
		})
	})
	if err != nil {
		return err
	}
	body := "Assalamu'alaikum " + user.FullName + ".\n\n" +
		"Kami menerima permintaan untuk mengatur ulang kata sandi akun HRIS Al Bahjah Anda.\n\n" +
		"Kode atur ulang di aplikasi HRIS Pejuang: " + code + "\n\n"
	if s.publicWebURL != "" {
		body += "Atau buka tautan berikut untuk membuat kata sandi baru di web:\n\n" +
			s.publicWebURL + "/reset-kata-sandi/#token=" + token + "\n\n"
	}
	body += "Kode dan tautan hanya bisa dipakai sekali dan berlaku sampai " + expires.In(pgconv.WIB).Format("02-01-2006 15:04") + " WIB. " +
		"Jangan berikan kode ini kepada siapa pun, termasuk yang mengaku SDM.\n" +
		"Bila Anda tidak meminta ini, abaikan email ini; kata sandi Anda tidak berubah.\n\nEmail ini dikirim otomatis; mohon tidak dibalas."
	s.sendAsync(user.ID, user.Email.String, "password_reset", "Atur ulang kata sandi HRIS Al Bahjah", body)
	return nil
}

// Kode OTP reset (D78): 6 angka, hangus setelah 5 kali salah atau saat tautan kedaluwarsa.
const (
	resetCodeDigits      = 6
	resetCodeMaxAttempts = 5
)

func newResetCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// hashResetCode mengikat kode ke akunnya, agar hash yang sama tidak berlaku untuk akun lain.
func hashResetCode(userID uuid.UUID, code string) string {
	sum := sha256.Sum256([]byte("password-reset-code|" + userID.String() + "|" + code))
	return hex.EncodeToString(sum[:])
}

func errResetTokenInvalid() error {
	return httpx.NewError(http.StatusBadRequest, "RESET_TOKEN_INVALID",
		"Tautan atur ulang kata sandi sudah tidak berlaku. Silakan minta tautan baru dari halaman Lupa kata sandi.")
}

func errResetCodeInvalid() error {
	return httpx.NewError(http.StatusBadRequest, "RESET_CODE_INVALID",
		"Kode tidak cocok atau sudah tidak berlaku. Periksa email terbaru, atau minta kode baru.")
}

// checkNewPassword memeriksa kata sandi baru sebelum token, kode, atau wajah dipakai, agar salah isi tidak
// menghabiskan kesempatan.
func checkNewPassword(password string) error {
	if password == "" {
		return httpx.Validation(map[string]string{"password": "Kata sandi baru wajib diisi."})
	}
	if len(password) > 256 {
		return httpx.Validation(map[string]string{"password": "Kata sandi melebihi panjang maksimal."})
	}
	if msg := ValidatePassword(password, ""); msg != "" {
		return httpx.Validation(map[string]string{"password": msg})
	}
	return nil
}

// completeReset memasang kata sandi baru, membuka kunci karena salah kata sandi, dan mencabut semua sesi.
// Kunci dari SDM tetap berlaku. MFA tetap diminta saat login berikutnya.
func completeReset(ctx context.Context, q *store.Queries, user store.User, hash, method string, ip *netip.Addr, now time.Time) error {
	if err := q.SetUserPassword(ctx, store.SetUserPasswordParams{ID: user.ID, PasswordHash: hash}); err != nil {
		return err
	}
	if err := q.ClearLoginLock(ctx, store.ClearLoginLockParams{ID: user.ID, AdminLockFrom: pgconv.Time(now.Add(adminLockDuration / 2))}); err != nil {
		return err
	}
	if err := q.RevokeAllSessions(ctx, store.RevokeAllSessionsParams{UserID: user.ID, Reason: pgtype.Text{String: "password_reset", Valid: true}}); err != nil {
		return err
	}
	return audit.Write(ctx, q, audit.Entry{
		UserID: audit.Actor(user.ID), Action: audit.AuthPasswordResetCompleted, Entity: "user", EntityID: user.ID, IP: ip,
		Detail: map[string]any{"method": method},
	})
}

// ResetPasswordWithToken memakai tautan sekali pakai untuk memasang kata sandi baru.
func (s *Service) ResetPasswordWithToken(ctx context.Context, token, password string, ip *netip.Addr, now time.Time) error {
	token = strings.TrimSpace(token)
	if token == "" || len(token) > 128 {
		return errResetTokenInvalid()
	}
	if err := checkNewPassword(password); err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	var userID uuid.UUID
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		id, err := q.ConsumePasswordResetToken(ctx, store.ConsumePasswordResetTokenParams{Now: pgconv.Time(now), TokenHash: hashResetToken(token)})
		if pgconv.IsNoRows(err) {
			return errResetTokenInvalid()
		}
		if err != nil {
			return err
		}
		user, err := q.GetUserByID(ctx, id)
		if err != nil {
			return err
		}
		if !user.IsActive {
			return errResetTokenInvalid()
		}
		if msg := ValidatePassword(password, user.Email.String); msg != "" {
			return httpx.Validation(map[string]string{"password": msg})
		}
		userID = id
		return completeReset(ctx, q, user, hash, "link", ip, now)
	})
	if err != nil {
		return err
	}
	s.notifySecurity(ctx, userID, "password_reset_completed", "Kata sandi baru dipasang lewat tautan atur ulang kata sandi")
	return nil
}

// ResetPasswordWithCode memakai kode OTP dari email (D78) untuk memasang kata sandi baru dari aplikasi.
// Kode salah dihitung; setelah 5 kali, kode dan tautannya hangus.
func (s *Service) ResetPasswordWithCode(ctx context.Context, identifier, code, password string, ip *netip.Addr, now time.Time) error {
	code = strings.TrimSpace(code)
	if len(code) != resetCodeDigits || strings.Trim(code, "0123456789") != "" {
		return httpx.Validation(map[string]string{"code": "Kode berisi 6 angka dari email."})
	}
	if err := checkNewPassword(password); err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	found, err := s.findLoginUser(ctx, identifier)
	if pgconv.IsNoRows(err) {
		return errResetCodeInvalid()
	}
	if err != nil {
		return err
	}
	var invalid error
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		row, err := q.LockPasswordResetCode(ctx, store.LockPasswordResetCodeParams{UserID: found.ID, Now: pgconv.Time(now)})
		if pgconv.IsNoRows(err) {
			invalid = errResetCodeInvalid()
			return nil
		}
		if err != nil {
			return err
		}
		if subtle.ConstantTimeCompare([]byte(row.CodeHash.String), []byte(hashResetCode(found.ID, code))) != 1 {
			// Hitungan salah tetap tersimpan walau permintaan ditolak.
			if _, err := q.FailPasswordResetCode(ctx, store.FailPasswordResetCodeParams{ID: row.ID, MaxAttempts: resetCodeMaxAttempts, Now: pgconv.Time(now)}); err != nil {
				return err
			}
			invalid = errResetCodeInvalid()
			return nil
		}
		user, err := q.GetUserByID(ctx, found.ID)
		if err != nil {
			return err
		}
		if !user.IsActive {
			invalid = errResetCodeInvalid()
			return nil
		}
		if msg := ValidatePassword(password, user.Email.String); msg != "" {
			invalid = httpx.Validation(map[string]string{"password": msg})
			return nil
		}
		if err := q.UsePasswordResetToken(ctx, store.UsePasswordResetTokenParams{ID: row.ID, Now: pgconv.Time(now)}); err != nil {
			return err
		}
		return completeReset(ctx, q, user, hash, "code", ip, now)
	})
	if err != nil {
		return err
	}
	if invalid != nil {
		return invalid
	}
	s.notifySecurity(ctx, found.ID, "password_reset_completed", "Kata sandi baru dipasang lewat kode atur ulang dari email")
	return nil
}

// ResetAccount adalah akun yang hendak mengatur ulang kata sandi lewat verifikasi wajah (D78).
type ResetAccount struct {
	UserID     uuid.UUID
	EmployeeID uuid.UUID
}

// FindResetAccount mencari akun aktif milik Pejuang dari NIPY, email, atau nomor WA.
func (s *Service) FindResetAccount(ctx context.Context, identifier string) (ResetAccount, bool, error) {
	user, err := s.findLoginUser(ctx, identifier)
	if pgconv.IsNoRows(err) {
		return ResetAccount{}, false, nil
	}
	if err != nil {
		return ResetAccount{}, false, err
	}
	if !user.IsActive || user.EmployeeID == uuid.Nil {
		return ResetAccount{}, false, nil
	}
	return ResetAccount{UserID: user.ID, EmployeeID: user.EmployeeID}, true, nil
}

// CheckResetPassword memeriksa kata sandi baru sebelum wajah diverifikasi.
func (s *Service) CheckResetPassword(ctx context.Context, userID uuid.UUID, password string) error {
	if err := checkNewPassword(password); err != nil {
		return err
	}
	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if msg := ValidatePassword(password, user.Email.String); msg != "" {
		return httpx.Validation(map[string]string{"password": msg})
	}
	return nil
}

// ResetPasswordVerified memasang kata sandi baru setelah wajah Pejuang terverifikasi dari HP-nya
// yang sudah disetujui (D78). Tautan dan kode email yang masih berlaku ikut dibatalkan.
func (s *Service) ResetPasswordVerified(ctx context.Context, userID uuid.UUID, password string, ip *netip.Addr, now time.Time) error {
	if err := s.CheckResetPassword(ctx, userID, password); err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		user, err := q.GetUserByID(ctx, userID)
		if err != nil {
			return err
		}
		if !user.IsActive {
			return httpx.ErrNotFound()
		}
		if err := q.InvalidatePasswordResetTokens(ctx, store.InvalidatePasswordResetTokensParams{Now: pgconv.Time(now), UserID: userID}); err != nil {
			return err
		}
		return completeReset(ctx, q, user, hash, "face", ip, now)
	})
	if err != nil {
		return err
	}
	s.notifySecurity(ctx, userID, "password_reset_completed", "Kata sandi baru dipasang lewat verifikasi wajah di aplikasi")
	return nil
}

// NotifySecurity mengirim pemberitahuan keamanan ke email akun bila SMTP aktif (best-effort), untuk
// aksi mandiri dari paket lain, mis. HP baru disetujui lewat wajah (D78).
func (s *Service) NotifySecurity(ctx context.Context, userID uuid.UUID, purpose, what string) {
	s.notifySecurity(ctx, userID, purpose, what)
}
