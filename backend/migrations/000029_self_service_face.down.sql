DELETE FROM face_captures WHERE purpose IN ('device_verify', 'password_reset');
DELETE FROM attendance_challenges WHERE purpose IN ('device_verify', 'password_reset');
ALTER TABLE face_captures DROP CONSTRAINT face_captures_purpose_check;
ALTER TABLE face_captures ADD CONSTRAINT face_captures_purpose_check
  CHECK (purpose IN ('clock_in', 'clock_out', 'face_enroll'));
ALTER TABLE attendance_challenges DROP CONSTRAINT attendance_challenges_purpose_check;
ALTER TABLE attendance_challenges ADD CONSTRAINT attendance_challenges_purpose_check
  CHECK (purpose IN ('clock_in', 'clock_out', 'face_enroll'));
ALTER TABLE password_reset_tokens DROP COLUMN code_attempts, DROP COLUMN code_hash;
