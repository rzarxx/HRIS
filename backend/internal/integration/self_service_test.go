package integration

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rzarxx/HRIS/backend/internal/mail"
)

// D78: urusan akun yang dulu menunggu SDM diselesaikan Pejuang sendiri lewat wajah atau kode email.

const smtpSetting = `INSERT INTO app_settings (key, value) VALUES ('smtp', '{"host":"smtp.example.test","port":587,"from_email":"hris@albahjah.or.id"}')`

var resetCode = regexp.MustCompile(`aplikasi HRIS Pejuang: ([0-9]{6})`)

func codeFrom(t *testing.T, msg mail.Message) string {
	t.Helper()
	m := resetCode.FindStringSubmatch(msg.Body)
	if m == nil {
		t.Fatalf("email tanpa kode reset: %q", msg.Body)
	}
	return m[1]
}

// faceCheckBody menyusun payload verifikasi wajah mandiri untuk challenge tertentu.
func faceCheckBody(c faceChallenge, selfie, gesture []byte) map[string]any {
	return map[string]any{
		"challenge_id": c.ChallengeID, "captured_at": time.Now().UTC().Format(time.RFC3339Nano),
		"selfie_sha256": sha(selfie), "gesture_sha256": sha(gesture),
		"liveness_passed": true, "liveness_action": c.LivenessAction,
		"signals": map[string]any{"app_version": "1.0.0"},
	}
}

func facePartsFor(selfie, gesture []byte) []filePart {
	return []filePart{{"selfie", [][]byte{selfie}}, {"gesture", [][]byte{gesture}}}
}

// verifyDevice meminta challenge device_verify dari HP tertentu lalu mengirim selfie.
func verifyDevice(t *testing.T, c *client, selfie []byte) response {
	t.Helper()
	ch := data[faceChallenge](t, c.do(http.MethodPost, "/v1/attendance/challenge", map[string]any{"purpose": "device_verify"}).want(t, http.StatusCreated))
	gesture := gestureFor(selfie)
	return c.uploadParts("/v1/devices/me/verify-face", faceCheckBody(ch, selfie, gesture), facePartsFor(selfie, gesture)...)
}

func TestDeviceSelfApprovalByFace(t *testing.T) {
	box := &mailbox{}
	f := newClockFixture(t, options{mailbox: box}, "08:00", "17:00")
	exec(t, smtpSetting)

	baru := data[deviceRow](t, register(f.hp, "baru").want(t, http.StatusCreated))
	if baru.Status != "pending" {
		t.Fatalf("HP kedua: %+v", baru)
	}
	hpBaru := f.hp.clone().withHeaders(map[string]string{"X-Device-Id": baru.ID})
	// Tanpa wajah terdaftar, HP baru tetap lewat SDM.
	hpBaru.do(http.MethodPost, "/v1/attendance/challenge", map[string]any{"purpose": "device_verify"}).
		wantError(t, http.StatusUnprocessableEntity, "FACE_NOT_ENROLLED")

	f.enroll(t, enrollSamples(), nil).want(t, http.StatusCreated)
	// HP yang sudah disetujui tidak perlu verifikasi.
	f.challenge(t, "clock_in")
	f.hp.do(http.MethodPost, "/v1/attendance/challenge", map[string]any{"purpose": "device_verify"}).
		wantError(t, http.StatusConflict, "CONFLICT_DUPLICATE")
	// HP yang masih menunggu tidak bisa presensi.
	hpBaru.do(http.MethodPost, "/v1/attendance/challenge", map[string]any{"purpose": "clock_in"}).
		wantError(t, http.StatusForbidden, "DEVICE_PENDING_APPROVAL")

	// Wajah orang lain dan wajah yang hanya mirip (jalur review presensi) ditolak.
	verifyDevice(t, hpBaru, photo("2", 0)).wantError(t, http.StatusUnprocessableEntity, "FACE_MISMATCH")
	verifyDevice(t, hpBaru, photo("1", 0.67)).wantError(t, http.StatusUnprocessableEntity, "FACE_MISMATCH")
	if _, reason, _ := lastAttempt(t, f.account.employeeID); reason != "face_mismatch" {
		t.Errorf("alasan penolakan: %s", reason)
	}

	out := data[map[string]string](t, verifyDevice(t, hpBaru, photo("1", 0.01)).want(t, http.StatusOK))
	if out["device_status"] != "approved" || out["device_id"] != baru.ID {
		t.Fatalf("hasil verifikasi: %v", out)
	}
	var oldStatus, approvedBy, method string
	if err := ownerPool.QueryRow(context.Background(), `SELECT status FROM devices WHERE id = $1`, f.deviceID).Scan(&oldStatus); err != nil || oldStatus != "revoked" {
		t.Fatalf("HP lama: %s %v", oldStatus, err)
	}
	if err := ownerPool.QueryRow(context.Background(), `
		SELECT d.approved_by::text, a.detail->>'method' FROM devices d
		JOIN audit_logs a ON a.entity_id = d.id AND a.action = 'device.approved'
		WHERE d.id = $1`, baru.ID).Scan(&approvedBy, &method); err != nil || approvedBy != f.account.userID || method != "face" {
		t.Fatalf("persetujuan mandiri: %s %s %v", approvedBy, method, err)
	}
	notice := box.wait(t, 1)[0]
	if notice.To != f.account.email || !strings.Contains(notice.Body, "verifikasi wajah") {
		t.Errorf("pemberitahuan keamanan: %+v", notice)
	}
	// Setelah disetujui, HP baru bisa presensi dan tidak meminta verifikasi lagi.
	hpBaru.do(http.MethodPost, "/v1/attendance/challenge", map[string]any{"purpose": "device_verify"}).
		wantError(t, http.StatusConflict, "CONFLICT_DUPLICATE")
	hpBaru.do(http.MethodPost, "/v1/attendance/challenge", map[string]any{"purpose": "clock_in"}).want(t, http.StatusCreated)

	// HP yang dicabut SDM tetap lewat SDM.
	ketiga := data[deviceRow](t, register(f.hp, "ketiga").want(t, http.StatusCreated))
	f.sdm.do(http.MethodPost, "/v1/admin/devices/"+ketiga.ID+"/revoke", nil).want(t, http.StatusOK)
	f.hp.clone().withHeaders(map[string]string{"X-Device-Id": ketiga.ID}).
		do(http.MethodPost, "/v1/attendance/challenge", map[string]any{"purpose": "device_verify"}).
		wantError(t, http.StatusForbidden, "DEVICE_REVOKED")
}

func faceResetChallenge(anon *client, identifier, hash string) response {
	return anon.do(http.MethodPost, "/v1/auth/password/face-challenge", map[string]any{"identifier": identifier, "device_hash": hash})
}

func faceReset(t *testing.T, anon *client, identifier, hash string, selfie []byte, password string) response {
	t.Helper()
	ch := data[faceChallenge](t, faceResetChallenge(anon, identifier, hash).want(t, http.StatusCreated))
	gesture := gestureFor(selfie)
	body := faceCheckBody(ch, selfie, gesture)
	body["identifier"], body["device_hash"], body["password"] = identifier, hash, password
	return anon.uploadParts("/v1/auth/password/face-reset", body, facePartsFor(selfie, gesture)...)
}

func TestPasswordResetByFace(t *testing.T) {
	box := &mailbox{}
	f := newClockFixture(t, options{mailbox: box}, "08:00", "17:00")
	exec(t, smtpSetting)
	anon := newClient(t, f.srv)
	hash := deviceHash("utama")
	id := f.account.email

	// Belum ada wajah, HP tidak dikenal, atau akun tidak dikenal: jawabannya sama.
	faceResetChallenge(anon, id, hash).wantError(t, http.StatusUnprocessableEntity, "FACE_RESET_UNAVAILABLE")
	f.enroll(t, enrollSamples(), nil).want(t, http.StatusCreated)
	faceResetChallenge(anon, id, deviceHash("lain")).wantError(t, http.StatusUnprocessableEntity, "FACE_RESET_UNAVAILABLE")
	faceResetChallenge(anon, "tidak-ada@pejuang.test", hash).wantError(t, http.StatusUnprocessableEntity, "FACE_RESET_UNAVAILABLE")
	// HP yang masih menunggu persetujuan tidak bisa dipakai.
	register(f.hp, "baru").want(t, http.StatusCreated)
	faceResetChallenge(anon, id, deviceHash("baru")).wantError(t, http.StatusUnprocessableEntity, "FACE_RESET_UNAVAILABLE")

	// Kata sandi lemah ditolak sebelum challenge dan foto dipakai.
	weak := faceReset(t, anon, id, hash, photo("1", 0.01), "abc12").want(t, http.StatusBadRequest)
	if weak.fields()["password"] == nil {
		t.Fatalf("galat kata sandi lemah: %s", weak.body)
	}
	faceReset(t, anon, id, hash, photo("2", 0), "Kebun-Kurma-2026").wantError(t, http.StatusUnprocessableEntity, "FACE_MISMATCH")

	// Akun terkunci karena salah kata sandi ikut dibuka; sesi lama dicabut.
	exec(t, `UPDATE users SET locked_until = now() + interval '10 minutes', failed_login_count = 5 WHERE id = $1`, f.account.userID)
	faceReset(t, anon, id, hash, photo("1", 0.01), "Kebun-Kurma-2026").want(t, http.StatusNoContent)
	f.web.do(http.MethodGet, "/v1/me", nil).wantError(t, http.StatusUnauthorized, "AUTH_TOKEN_INVALID")
	login(t, f.srv, id, "Kebun-Kurma-2026")
	var method string
	if err := ownerPool.QueryRow(context.Background(), `SELECT detail->>'method' FROM audit_logs WHERE action = 'auth.password_reset_completed'`).Scan(&method); err != nil || method != "face" {
		t.Fatalf("audit reset: %s %v", method, err)
	}
	notice := box.wait(t, 1)[0]
	if notice.To != id || !strings.Contains(notice.Body, "verifikasi wajah") {
		t.Errorf("pemberitahuan keamanan: %+v", notice)
	}

	// Kunci dari SDM tidak dibuka lewat reset mandiri.
	exec(t, `UPDATE users SET locked_until = now() + interval '50 years' WHERE id = $1`, f.account.userID)
	faceReset(t, anon, id, hash, photo("1", 0.02), "Kebun-Kurma-2027").want(t, http.StatusNoContent)
	newClient(t, f.srv).do(http.MethodPost, "/v1/auth/web/login", map[string]any{"email": id, "password": "Kebun-Kurma-2027"}).
		wantError(t, http.StatusLocked, "AUTH_ACCOUNT_LOCKED")
	exec(t, `UPDATE users SET locked_until = NULL WHERE id = $1`, f.account.userID)

	// Lima kali gagal wajah dalam satu jam menahan verifikasi.
	for i := 0; i < 4; i++ {
		faceReset(t, anon, id, hash, photo("2", 0), "Kebun-Kurma-2028").wantError(t, http.StatusUnprocessableEntity, "FACE_MISMATCH")
	}
	faceReset(t, anon, id, hash, photo("1", 0.03), "Kebun-Kurma-2028").wantError(t, http.StatusTooManyRequests, "RATE_LIMITED")
}

func TestPasswordResetByEmailCode(t *testing.T) {
	box := &mailbox{}
	srv := fresh(t, options{mailbox: box})
	acc := activeAccount(t, "pejuang", "OPS-GDG")
	exec(t, smtpSetting)
	old := login(t, srv, acc.email, seedPassword)
	anon := newClient(t, srv)
	forgot := func() string {
		n := box.count()
		anon.do(http.MethodPost, "/v1/auth/password/forgot", map[string]any{"identifier": acc.email}).want(t, http.StatusAccepted)
		msg := box.wait(t, n+1)[n]
		resetToken(t, msg) // tautan web tetap ada
		return codeFrom(t, msg)
	}
	reset := func(identifier, code, password string) response {
		return anon.do(http.MethodPost, "/v1/auth/password/reset-code", map[string]any{"identifier": identifier, "code": code, "password": password})
	}
	wrong := func(code string) string {
		if code == "000000" {
			return "000001"
		}
		return "000000"
	}

	code := forgot()
	reset(acc.email, "12ab", "Kebun-Kurma-2026").want(t, http.StatusBadRequest)
	reset("tidak-ada@pejuang.test", code, "Kebun-Kurma-2026").wantError(t, http.StatusBadRequest, "RESET_CODE_INVALID")
	reset(acc.email, wrong(code), "Kebun-Kurma-2026").wantError(t, http.StatusBadRequest, "RESET_CODE_INVALID")
	// Kata sandi lemah tidak menghabiskan kode.
	reset(acc.email, code, "abc12").want(t, http.StatusBadRequest)
	exec(t, `UPDATE users SET locked_until = now() + interval '10 minutes', failed_login_count = 5 WHERE id = $1`, acc.userID)
	reset(acc.email, code, "Kebun-Kurma-2026").want(t, http.StatusNoContent)
	reset(acc.email, code, "Kebun-Kurma-2027").wantError(t, http.StatusBadRequest, "RESET_CODE_INVALID")
	old.do(http.MethodGet, "/v1/me", nil).wantError(t, http.StatusUnauthorized, "AUTH_TOKEN_INVALID")
	login(t, srv, acc.email, "Kebun-Kurma-2026")
	var method string
	if err := ownerPool.QueryRow(context.Background(), `SELECT detail->>'method' FROM audit_logs WHERE action = 'auth.password_reset_completed'`).Scan(&method); err != nil || method != "code" {
		t.Fatalf("audit reset: %s %v", method, err)
	}

	// Lima kali salah menghanguskan kode, meski kode benar dikirim sesudahnya.
	code = forgot()
	for i := 0; i < 5; i++ {
		reset(acc.email, wrong(code), "Kebun-Kurma-2028").wantError(t, http.StatusBadRequest, "RESET_CODE_INVALID")
	}
	reset(acc.email, code, "Kebun-Kurma-2028").wantError(t, http.StatusBadRequest, "RESET_CODE_INVALID")

	// Kode kedaluwarsa bersama tautannya.
	code = forgot()
	exec(t, `UPDATE password_reset_tokens SET expires_at = now() - interval '1 minute' WHERE used_at IS NULL`)
	reset(acc.email, code, "Kebun-Kurma-2029").wantError(t, http.StatusBadRequest, "RESET_CODE_INVALID")
}

func TestFaceReenrollAnywhereWhenMatching(t *testing.T) {
	f := newClockFixture(t, options{}, "08:00", "17:00")
	outside := map[string]any{"latitude": officeLat + 0.05}
	// Pendaftaran pertama tetap di kantor.
	f.enroll(t, enrollSamples(), outside).wantError(t, http.StatusUnprocessableEntity, "GEOFENCE_OUT")
	f.enroll(t, enrollSamples(), nil).want(t, http.StatusCreated)

	// Daftar ulang di luar kantor diterima bila wajah baru cocok dengan wajah lama.
	f.enroll(t, [][]byte{photo("1", 0.01), photo("1", 0.03), photo("1", 0.05)}, outside).want(t, http.StatusCreated)
	var matched bool
	if err := ownerPool.QueryRow(context.Background(), `
		SELECT (detail->>'matched_previous')::boolean FROM audit_logs WHERE action = 'face.enrolled' ORDER BY created_at DESC LIMIT 1`).Scan(&matched); err != nil || !matched {
		t.Fatalf("audit daftar ulang: %v %v", matched, err)
	}
	// Wajah orang lain tidak bisa menggantikan template dari luar kantor.
	f.enroll(t, [][]byte{photo("2", 0), photo("2", 0.02), photo("2", 0.04)}, outside).wantError(t, http.StatusUnprocessableEntity, "GEOFENCE_OUT")
	f.faceClock(t, "clock_in", photo("1", 0.02), nil).want(t, http.StatusCreated)
}

// Di luar development, reset lewat wajah butuh HP yang sudah mengikat kunci perangkat.
func TestPasswordFaceResetNeedsDeviceKey(t *testing.T) {
	verifier := &fakePlayVerifier{}
	f := newClockFixture(t, options{strictIntegrity: true, playVerifier: verifier}, "08:00", "17:00")
	proof := map[string]any{"captured_at": f.clock.Now().UTC().Format(time.RFC3339), "integrity_token": "token"}
	f.enroll(t, enrollSamples(), proof).want(t, http.StatusCreated)
	faceResetChallenge(newClient(t, f.srv), f.account.email, deviceHash("utama")).
		wantError(t, http.StatusUnprocessableEntity, "FACE_RESET_UNAVAILABLE")
}
