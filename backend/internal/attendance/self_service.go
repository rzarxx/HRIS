package attendance

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rzarxx/HRIS/backend/internal/audit"
	"github.com/rzarxx/HRIS/backend/internal/auth"
	"github.com/rzarxx/HRIS/backend/internal/device"
	"github.com/rzarxx/HRIS/backend/internal/platform/database"
	"github.com/rzarxx/HRIS/backend/internal/platform/httpx"
	"github.com/rzarxx/HRIS/backend/internal/platform/integrity"
	"github.com/rzarxx/HRIS/backend/internal/platform/pgconv"
	"github.com/rzarxx/HRIS/backend/internal/store"
)

// Verifikasi wajah mandiri (D78): Pejuang menyetujui HP barunya sendiri dan mengatur ulang kata sandi
// tanpa menunggu SDM, dengan wajah yang cocok dengan template terdaftar. Ambangnya lebih ketat daripada
// presensi: hanya kemiripan di atas face.threshold_pass yang diterima, tanpa jalur review.
const (
	PurposeDeviceVerify  = "device_verify"
	PurposePasswordReset = "password_reset"

	// Gagal wajah berturut-turut per tujuan sebelum verifikasi mandiri ditahan sementara.
	selfServiceFailureLimit  = 5
	selfServiceFailureWindow = time.Hour
)

var deviceHashPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// Accounts dipenuhi auth.Service: mencari akun dan memasang kata sandi setelah wajah terverifikasi.
type Accounts interface {
	FindResetAccount(ctx context.Context, identifier string) (auth.ResetAccount, bool, error)
	CheckResetPassword(ctx context.Context, userID uuid.UUID, password string) error
	ResetPasswordVerified(ctx context.Context, userID uuid.UUID, password string, ip *netip.Addr, now time.Time) error
	NotifySecurity(ctx context.Context, userID uuid.UUID, purpose, what string)
}

// WithAccounts memasang layanan akun untuk verifikasi wajah mandiri.
func (s *Service) WithAccounts(a Accounts) *Service {
	s.accounts = a
	return s
}

func errVerifyBlocked() error {
	return httpx.NewError(http.StatusUnprocessableEntity, "VERIFY_BLOCKED", "Verifikasi belum dapat dilakukan dari HP ini. Silakan hubungi SDM.")
}

func errFaceResetUnavailable() error {
	return httpx.NewError(http.StatusUnprocessableEntity, "FACE_RESET_UNAVAILABLE",
		"Atur ulang lewat wajah hanya bisa dari HP yang sudah terdaftar untuk akun ini dan wajah yang sudah didaftarkan. Gunakan kode dari email atau hubungi SDM.")
}

func errSelfServiceRetries() error {
	return httpx.NewError(http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak percobaan verifikasi wajah. Silakan coba lagi 1 jam lagi.")
}

// FaceCheckInput adalah payload verifikasi wajah mandiri. Foto dikirim sebagai berkas multipart
// `selfie` (wajah lurus) dan `gesture` (saat menoleh).
type FaceCheckInput struct {
	ChallengeID      string   `json:"challenge_id"`
	CapturedAt       string   `json:"captured_at"`
	IntegrityToken   string   `json:"integrity_token"`
	DeviceProof      string   `json:"device_proof"`
	AttestationChain []string `json:"attestation_chain"`
	SelfieSHA256     string   `json:"selfie_sha256"`
	GestureSHA256    string   `json:"gesture_sha256"`
	LivenessPassed   *bool    `json:"liveness_passed"`
	LivenessAction   string   `json:"liveness_action"`
	Signals          Signals  `json:"signals"`

	selfie  []byte
	gesture []byte
}

func (in FaceCheckInput) validate() (uuid.UUID, time.Time, error) {
	fields := map[string]string{}
	challengeID, err := uuid.Parse(in.ChallengeID)
	if err != nil {
		fields["challenge_id"] = "Sesi verifikasi belum dikenali. Silakan ulangi."
	}
	capturedAt, err := time.Parse(time.RFC3339Nano, in.CapturedAt)
	if err != nil {
		fields["captured_at"] = "Waktu foto tidak valid."
	}
	if len(in.selfie) == 0 {
		fields["selfie"] = "Foto wajah wajib dikirim."
	} else if !strings.EqualFold(in.SelfieSHA256, sha256Hex(in.selfie)) {
		fields["selfie_sha256"] = "Hash foto wajah tidak sesuai."
	}
	if len(in.gesture) == 0 {
		fields["gesture"] = errGestureMissing
	} else if !strings.EqualFold(in.GestureSHA256, sha256Hex(in.gesture)) {
		fields["gesture_sha256"] = "Hash foto gerakan tidak sesuai."
	}
	if len(fields) > 0 {
		return challengeID, capturedAt, httpx.Validation(fields)
	}
	return challengeID, capturedAt, nil
}

// newFaceChallenge membuat challenge sekali pakai untuk perangkat tertentu.
func (s *Service) newFaceChallenge(ctx context.Context, employeeID, deviceID uuid.UUID, purpose string) (Challenge, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Challenge{}, err
	}
	action, err := randomLivenessAction()
	if err != nil {
		return Challenge{}, err
	}
	row, err := s.q.CreateAttendanceChallenge(ctx, store.CreateAttendanceChallengeParams{
		EmployeeID: employeeID, DeviceID: deviceID, Nonce: hex.EncodeToString(raw), Purpose: purpose,
		ExpiresAt: pgconv.Time(s.opt.Now().Add(s.opt.ChallengeTTL)), LivenessAction: pgtype.Text{String: action, Valid: true},
	})
	if err != nil {
		return Challenge{}, err
	}
	return Challenge{
		ChallengeID: row.ID.String(), Nonce: row.Nonce, ExpiresAt: row.ExpiresAt.Time.UTC().Format(time.RFC3339),
		LivenessAction: row.LivenessAction.String,
	}, nil
}

// faceCheck memakai challenge, memeriksa integritas perangkat dan liveness, lalu mencocokkan wajah dengan
// template aktif. Hanya kemiripan di atas ambang lolos yang diterima. Setiap penolakan tercatat di
// attendance_attempts dan audit seperti presensi.
func (s *Service) faceCheck(ctx context.Context, a *attempt, d store.Device, in FaceCheckInput) (faceResult, error) {
	challengeID, capturedAt, err := in.validate()
	if err != nil {
		return faceResult{}, err
	}
	if !s.faceReady() {
		return faceResult{}, errFaceUnavailable()
	}
	a.device = uuid.NullUUID{UUID: d.ID, Valid: true}
	failures, err := s.q.CountRecentFaceFailures(ctx, store.CountRecentFaceFailuresParams{
		EmployeeID: a.p.EmployeeID, Purpose: a.purpose, Since: pgconv.Time(s.opt.Now().Add(-selfServiceFailureWindow)),
	})
	if err != nil {
		return faceResult{}, err
	}
	if failures >= selfServiceFailureLimit {
		return faceResult{}, errSelfServiceRetries()
	}
	challenge, err := s.q.ConsumeAttendanceChallenge(ctx, store.ConsumeAttendanceChallengeParams{
		Now: pgconv.Time(s.opt.Now()), ID: challengeID, EmployeeID: a.p.EmployeeID, DeviceID: d.ID, Purpose: a.purpose,
	})
	if err != nil {
		if pgconv.IsNoRows(err) {
			return faceResult{}, s.reject(ctx, *a, "challenge_expired", httpx.NewError(http.StatusUnprocessableEntity, "CHALLENGE_EXPIRED", "Waktu verifikasi habis, silakan ulangi."))
		}
		return faceResult{}, err
	}
	a.challenge = uuid.NullUUID{UUID: challengeID, Valid: true}
	a.livenessAction = challenge.LivenessAction.String
	if hard := in.Signals.hardFlags(); len(hard) > 0 {
		a.flags = append(a.flags, hard...)
		return faceResult{}, s.reject(ctx, *a, "hard_signal", errVerifyBlocked())
	}
	if !s.opt.AllowUnverified {
		hash, err := integrity.FaceCheckHash(a.purpose, challenge.Nonce, capturedAt, in.SelfieSHA256, in.GestureSHA256)
		if err != nil {
			a.flags = append(a.flags, flagIntegrityFailed)
			return faceResult{}, s.reject(ctx, *a, flagIntegrityFailed, errVerifyBlocked())
		}
		if _, reason, ok := s.verifyDeviceIntegrity(ctx, d, hash, in.IntegrityToken, in.DeviceProof, in.AttestationChain, false); !ok {
			a.flags = append(a.flags, reason)
			return faceResult{}, s.reject(ctx, *a, reason, errVerifyBlocked())
		}
	}
	out, err := s.checkFace(ctx, a, ClockInput{
		LivenessPassed: in.LivenessPassed, LivenessAction: in.LivenessAction, selfie: in.selfie, gesture: in.gesture,
	})
	if err != nil {
		var he *httpx.Error
		if errors.As(err, &he) && he.Code == "ATTENDANCE_BLOCKED" {
			return faceResult{}, errVerifyBlocked()
		}
		return faceResult{}, err
	}
	if slices.Contains(a.flags, flagFaceBorderline) {
		return faceResult{}, s.reject(ctx, *a, "face_mismatch", httpx.NewError(http.StatusUnprocessableEntity, "FACE_MISMATCH", "Wajah belum cocok dengan data terdaftar. Silakan ulangi dengan cahaya cukup dan wajah menghadap kamera."))
	}
	params, err := a.params("accepted", "ok")
	if err != nil {
		return faceResult{}, err
	}
	if err := s.q.InsertAttendanceAttempt(ctx, params); err != nil {
		return faceResult{}, err
	}
	return out, nil
}

// DeviceVerified adalah hasil persetujuan HP lewat wajah.
type DeviceVerified struct {
	DeviceID     string `json:"device_id"`
	DeviceStatus string `json:"device_status"`
}

// VerifyDevice menyetujui HP baru yang sedang dipakai login setelah wajah Pejuang cocok (D78). HP lama
// dicabut beserta sesinya, sama seperti persetujuan SDM. HP yang dicabut SDM dan akun yang belum
// mendaftarkan wajah tetap lewat SDM.
func (s *Service) VerifyDevice(ctx context.Context, p auth.Principal, ip *netip.Addr, deviceHeader string, in FaceCheckInput) (DeviceVerified, error) {
	d, err := s.deviceOf(ctx, p, deviceHeader)
	switch {
	case err == nil:
		return DeviceVerified{DeviceID: d.ID.String(), DeviceStatus: string(d.Status)}, nil
	case d.Status != store.DeviceStatusPending:
		return DeviceVerified{}, err
	}
	a := attempt{p: p, ip: ip, purpose: PurposeDeviceVerify}
	result, err := s.faceCheck(ctx, &a, d, in)
	if err != nil {
		return DeviceVerified{}, err
	}
	detail := map[string]any{"face_score": result.score.Decimal.String()}
	if err := database.InTx(ctx, s.pool, func(q *store.Queries) error {
		return device.SelfApprove(ctx, q, p, d.ID, ip, detail)
	}); err != nil {
		return DeviceVerified{}, err
	}
	model := "baru"
	if d.Model.Valid && d.Model.String != "" {
		model = d.Model.String
	}
	if s.accounts != nil {
		s.accounts.NotifySecurity(ctx, p.UserID, "device_self_approved", "HP "+model+" disetujui lewat verifikasi wajah dan HP sebelumnya dilepas")
	}
	return DeviceVerified{DeviceID: d.ID.String(), DeviceStatus: string(store.DeviceStatusApproved)}, nil
}

// resetDevice mencari akun dan HP approved yang sudah mengikat kunci, tempat reset lewat wajah diizinkan.
// Semua kegagalan dijawab sama agar tidak membocorkan akun atau HP mana yang terdaftar.
func (s *Service) resetDevice(ctx context.Context, identifier, deviceHash string) (auth.ResetAccount, store.Device, error) {
	if s.accounts == nil {
		return auth.ResetAccount{}, store.Device{}, errFaceResetUnavailable()
	}
	identifier = strings.TrimSpace(identifier)
	if identifier == "" || len(identifier) > 254 || !deviceHashPattern.MatchString(deviceHash) {
		return auth.ResetAccount{}, store.Device{}, errFaceResetUnavailable()
	}
	account, ok, err := s.accounts.FindResetAccount(ctx, identifier)
	if err != nil {
		return account, store.Device{}, err
	}
	if !ok {
		return account, store.Device{}, errFaceResetUnavailable()
	}
	d, err := s.q.GetDeviceByHash(ctx, store.GetDeviceByHashParams{EmployeeID: account.EmployeeID, DeviceHash: deviceHash})
	if pgconv.IsNoRows(err) {
		return account, d, errFaceResetUnavailable()
	}
	if err != nil {
		return account, d, err
	}
	if d.Status != store.DeviceStatusApproved || (len(d.PublicKey) == 0 && !s.opt.AllowUnverified) {
		return account, d, errFaceResetUnavailable()
	}
	return account, d, nil
}

// PasswordFaceChallenge membuat challenge atur ulang kata sandi lewat wajah untuk HP approved milik akun
// itu (D78). Tidak perlu login, karena Pejuang lupa kata sandinya; kepemilikan HP dibuktikan kunci perangkat.
func (s *Service) PasswordFaceChallenge(ctx context.Context, identifier, deviceHash string) (Challenge, error) {
	account, d, err := s.resetDevice(ctx, identifier, deviceHash)
	if err != nil {
		return Challenge{}, err
	}
	if _, err := s.activeTemplate(ctx, account.EmployeeID); err != nil {
		if errors.Is(err, errNoTemplate) {
			return Challenge{}, errFaceResetUnavailable()
		}
		return Challenge{}, err
	}
	return s.newFaceChallenge(ctx, account.EmployeeID, d.ID, PurposePasswordReset)
}

// PasswordFaceResetInput menambahkan akun, HP, dan kata sandi baru ke verifikasi wajah.
type PasswordFaceResetInput struct {
	FaceCheckInput
	Identifier string `json:"identifier"`
	DeviceHash string `json:"device_hash"`
	Password   string `json:"password"`
}

// PasswordFaceReset memasang kata sandi baru setelah wajah cocok dari HP approved milik akun itu (D78).
// Kunci karena salah kata sandi ikut dibuka, dan semua sesi dicabut.
func (s *Service) PasswordFaceReset(ctx context.Context, ip *netip.Addr, in PasswordFaceResetInput) error {
	account, d, err := s.resetDevice(ctx, in.Identifier, in.DeviceHash)
	if err != nil {
		return err
	}
	// Kata sandi baru diperiksa dulu agar salah isi tidak menghabiskan challenge dan foto.
	if err := s.accounts.CheckResetPassword(ctx, account.UserID, in.Password); err != nil {
		return err
	}
	a := attempt{p: auth.Principal{UserID: account.UserID, EmployeeID: account.EmployeeID}, ip: ip, purpose: PurposePasswordReset}
	if _, err := s.faceCheck(ctx, &a, d, in.FaceCheckInput); err != nil {
		return err
	}
	return s.accounts.ResetPasswordVerified(ctx, account.UserID, in.Password, ip, s.opt.Now())
}

func readFaceCheck(r *http.Request, payload any, in *FaceCheckInput) error {
	files, err := readUploadFields(r, payload, map[string]int{"selfie": 1, "gesture": 1})
	if err != nil {
		return err
	}
	if f := files["selfie"]; len(f) == 1 {
		in.selfie = f[0]
	}
	if f := files["gesture"]; len(f) == 1 {
		in.gesture = f[0]
	}
	return nil
}

// Batas permintaan verifikasi wajah tanpa login, per IP dan per akun.
const (
	faceResetPerIPLimit      = 10
	faceResetPerAccountLimit = 5
	faceResetWindow          = time.Hour
)

// WithLimiter memasang pembatas permintaan untuk route verifikasi wajah tanpa login.
func (h *Handler) WithLimiter(l auth.Limiter) *Handler {
	h.limiter = l
	return h
}

func (h *Handler) checkLimit(w http.ResponseWriter, r *http.Request, key string, limit int) error {
	if h.limiter == nil {
		return nil
	}
	if addr := audit.ClientIP(r); addr != nil {
		key += "|" + addr.String()
	}
	if ok, wait := h.limiter.Allow(key, limit, faceResetWindow, time.Now()); !ok {
		return auth.RateLimited(w, wait)
	}
	return nil
}

func (h *Handler) limitReset(w http.ResponseWriter, r *http.Request, kind, identifier string) error {
	if err := h.checkLimit(w, r, kind+"-ip", faceResetPerIPLimit); err != nil {
		return err
	}
	return h.checkLimit(w, r, kind+":"+strings.ToLower(strings.TrimSpace(identifier)), faceResetPerAccountLimit)
}

// VerifyDevice melayani POST /v1/devices/me/verify-face.
func (h *Handler) VerifyDevice(w http.ResponseWriter, r *http.Request) error {
	var in FaceCheckInput
	if err := readFaceCheck(r, &in, &in); err != nil {
		return err
	}
	p, _ := auth.PrincipalFrom(r.Context())
	out, err := h.svc.VerifyDevice(r.Context(), p, audit.ClientIP(r), r.Header.Get(headerDeviceID), in)
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusOK, out)
}

// PasswordFaceChallenge melayani POST /v1/auth/password/face-challenge.
func (h *Handler) PasswordFaceChallenge(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Identifier string `json:"identifier"`
		DeviceHash string `json:"device_hash"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := h.limitReset(w, r, "face-challenge", in.Identifier); err != nil {
		return err
	}
	out, err := h.svc.PasswordFaceChallenge(r.Context(), in.Identifier, in.DeviceHash)
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusCreated, out)
}

// PasswordFaceReset melayani POST /v1/auth/password/face-reset.
func (h *Handler) PasswordFaceReset(w http.ResponseWriter, r *http.Request) error {
	var in PasswordFaceResetInput
	if err := readFaceCheck(r, &in, &in.FaceCheckInput); err != nil {
		return err
	}
	if err := h.limitReset(w, r, "face-reset", in.Identifier); err != nil {
		return err
	}
	if err := h.svc.PasswordFaceReset(r.Context(), audit.ClientIP(r), in); err != nil {
		return err
	}
	return httpx.NoContent(w)
}
