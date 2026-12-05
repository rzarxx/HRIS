-- E-monev 360 derajat (D80). Pejuang menilai rekan satu subdiv; kadiv menilai dan dinilai anggota
-- divisinya. Nilai disimpan hanya sebagai agregat per Pejuang dan aspek, dan komentar tanpa penilai,
-- sehingga siapa memberi nilai berapa tidak bisa dibaca siapa pun, termasuk SDM. Yang dicatat per
-- penilai hanya bahwa ia sudah mengisi (untuk kunci aplikasi dan daftar yang belum mengisi).
CREATE TYPE emonev_status AS ENUM ('draft', 'open', 'closed');

CREATE TABLE emonev_periods (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  title       TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
  description TEXT NOT NULL DEFAULT '' CHECK (char_length(description) <= 1000),
  starts_on   DATE NOT NULL,
  ends_on     DATE NOT NULL,
  status      emonev_status NOT NULL DEFAULT 'draft',
  created_by  UUID NOT NULL REFERENCES users(id),
  opened_by   UUID REFERENCES users(id),
  opened_at   TIMESTAMPTZ,
  closed_by   UUID REFERENCES users(id),
  closed_at   TIMESTAMPTZ,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (ends_on >= starts_on)
);
-- Paling banyak satu periode terbuka, agar kunci aplikasi tidak bertumpuk.
CREATE UNIQUE INDEX uq_emonev_one_open ON emonev_periods ((true)) WHERE status = 'open';

CREATE TABLE emonev_criteria (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  period_id   UUID NOT NULL REFERENCES emonev_periods(id) ON DELETE CASCADE,
  name        TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
  description TEXT NOT NULL DEFAULT '' CHECK (char_length(description) <= 500),
  sort_order  SMALLINT NOT NULL DEFAULT 0
);
CREATE INDEX idx_emonev_criteria_period ON emonev_criteria (period_id, sort_order);

-- Pasangan penilai -> yang dinilai, dibuat saat periode dibuka (cuplikan susunan organisasi).
CREATE TABLE emonev_assignments (
  period_id UUID NOT NULL REFERENCES emonev_periods(id) ON DELETE CASCADE,
  rater_id  UUID NOT NULL REFERENCES employees(id),
  ratee_id  UUID NOT NULL REFERENCES employees(id),
  PRIMARY KEY (period_id, rater_id, ratee_id),
  CHECK (rater_id <> ratee_id)
);
CREATE INDEX idx_emonev_assignments_ratee ON emonev_assignments (period_id, ratee_id);

CREATE TABLE emonev_submissions (
  period_id    UUID NOT NULL REFERENCES emonev_periods(id) ON DELETE CASCADE,
  rater_id     UUID NOT NULL REFERENCES employees(id),
  submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (period_id, rater_id)
);

-- Agregat nilai: tidak ada kolom penilai.
CREATE TABLE emonev_totals (
  period_id    UUID NOT NULL REFERENCES emonev_periods(id) ON DELETE CASCADE,
  ratee_id     UUID NOT NULL REFERENCES employees(id),
  criterion_id UUID NOT NULL REFERENCES emonev_criteria(id) ON DELETE CASCADE,
  score_sum    INTEGER NOT NULL DEFAULT 0,
  score_count  INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (period_id, ratee_id, criterion_id)
);

-- Komentar tanpa penilai dan tanpa waktu; disisipkan dalam urutan acak per kiriman.
CREATE TABLE emonev_comments (
  id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  period_id UUID NOT NULL REFERENCES emonev_periods(id) ON DELETE CASCADE,
  ratee_id  UUID NOT NULL REFERENCES employees(id),
  body      TEXT NOT NULL CHECK (char_length(body) BETWEEN 1 AND 500)
);
CREATE INDEX idx_emonev_comments_ratee ON emonev_comments (period_id, ratee_id);
