-- D78: Pejuang menyelesaikan sendiri urusan yang dulu menunggu SDM.
-- Kode OTP 6 angka ikut dikirim bersama tautan atur ulang kata sandi. Yang disimpan hanya hash-nya,
-- dan kode hangus setelah 5 kali salah.
ALTER TABLE password_reset_tokens
  ADD COLUMN code_hash     TEXT CHECK (code_hash ~ '^[0-9a-f]{64}$'),
  ADD COLUMN code_attempts INT NOT NULL DEFAULT 0 CHECK (code_attempts >= 0);

-- Verifikasi wajah untuk menyetujui HP baru dan mengatur ulang kata sandi.
ALTER TABLE attendance_challenges DROP CONSTRAINT attendance_challenges_purpose_check;
ALTER TABLE attendance_challenges ADD CONSTRAINT attendance_challenges_purpose_check
  CHECK (purpose IN ('clock_in', 'clock_out', 'face_enroll', 'device_verify', 'password_reset'));
ALTER TABLE face_captures DROP CONSTRAINT face_captures_purpose_check;
ALTER TABLE face_captures ADD CONSTRAINT face_captures_purpose_check
  CHECK (purpose IN ('clock_in', 'clock_out', 'face_enroll', 'device_verify', 'password_reset'));
