-- E-monev 360 derajat (D80) ----------------------------------------------------------------------------

-- name: ListEmonevPeriods :many
SELECT p.*,
       (SELECT count(DISTINCT a.rater_id) FROM emonev_assignments a WHERE a.period_id = p.id)::bigint AS rater_count,
       (SELECT count(*) FROM emonev_submissions s WHERE s.period_id = p.id)::bigint AS submitted_count
FROM emonev_periods p
ORDER BY p.starts_on DESC, p.created_at DESC;

-- name: GetEmonevPeriod :one
SELECT * FROM emonev_periods WHERE id = $1;

-- name: LockEmonevPeriod :one
SELECT * FROM emonev_periods WHERE id = $1 FOR UPDATE;

-- name: OpenEmonevPeriodRow :one
SELECT * FROM emonev_periods WHERE status = 'open' LIMIT 1;

-- name: InsertEmonevPeriod :one
INSERT INTO emonev_periods (title, description, starts_on, ends_on, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateEmonevPeriod :one
UPDATE emonev_periods
SET title = $2, description = $3, starts_on = $4, ends_on = $5, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteEmonevPeriod :execrows
DELETE FROM emonev_periods WHERE id = $1 AND status = 'draft';

-- name: SetEmonevPeriodOpen :one
UPDATE emonev_periods
SET status = 'open', opened_by = @user_id, opened_at = now(), updated_at = now()
WHERE id = @id
RETURNING *;

-- name: SetEmonevPeriodClosed :one
UPDATE emonev_periods
SET status = 'closed', closed_by = @user_id, closed_at = now(), updated_at = now()
WHERE id = @id
RETURNING *;

-- name: ListEmonevCriteria :many
SELECT * FROM emonev_criteria WHERE period_id = $1 ORDER BY sort_order, name;

-- name: DeleteEmonevCriteria :exec
DELETE FROM emonev_criteria WHERE period_id = $1;

-- name: InsertEmonevCriterion :exec
INSERT INTO emonev_criteria (period_id, name, description, sort_order) VALUES ($1, $2, $3, $4);

-- Pasangan penilai: rekan satu subdiv, kadiv -> anggota divisinya, anggota -> kadivnya. Penilai harus
-- punya akun aktif; yang dinilai cukup Pejuang aktif.

-- name: CreateEmonevAssignments :execrows
WITH active AS (
  SELECT e.id, e.subdivision_id AS sub, s.division_id AS div
  FROM employees e JOIN subdivisions s ON s.id = e.subdivision_id
  WHERE e.status = 'active' AND e.deleted_at IS NULL
), raters AS (
  SELECT a.* FROM active a JOIN users u ON u.employee_id = a.id WHERE u.is_active
)
INSERT INTO emonev_assignments (period_id, rater_id, ratee_id)
SELECT @period_id::uuid, pair.rater, pair.ratee FROM (
  SELECT r.id AS rater, t.id AS ratee FROM raters r JOIN active t ON t.sub = r.sub AND t.id <> r.id
  UNION
  SELECT r.id, t.id FROM raters r JOIN divisions d ON d.head_employee_id = r.id JOIN active t ON t.div = d.id AND t.id <> r.id
  UNION
  SELECT r.id, h.id FROM raters r JOIN divisions d ON d.id = r.div JOIN active h ON h.id = d.head_employee_id AND h.id <> r.id
) pair
ON CONFLICT DO NOTHING;

-- name: ListEmonevRatees :many
SELECT e.id, e.full_name, e.nip, e.position, s.name AS subdivision_name
FROM emonev_assignments a
JOIN employees e ON e.id = a.ratee_id
JOIN subdivisions s ON s.id = e.subdivision_id
WHERE a.period_id = @period_id::uuid AND a.rater_id = @rater_id
ORDER BY e.full_name, e.id;

-- name: EmonevHasAssignment :one
SELECT EXISTS (SELECT 1 FROM emonev_assignments WHERE period_id = @period_id::uuid AND rater_id = @rater_id);

-- name: EmonevSubmitted :one
SELECT EXISTS (SELECT 1 FROM emonev_submissions WHERE period_id = @period_id::uuid AND rater_id = @rater_id);

-- Kunci aplikasi: ada periode terbuka, karyawan ini penilai, dan belum mengirim.

-- name: EmonevPendingFor :one
SELECT EXISTS (
  SELECT 1 FROM emonev_periods p
  JOIN emonev_assignments a ON a.period_id = p.id AND a.rater_id = @employee_id
  WHERE p.status = 'open'
    AND NOT EXISTS (SELECT 1 FROM emonev_submissions s WHERE s.period_id = p.id AND s.rater_id = @employee_id)
);

-- name: InsertEmonevSubmission :execrows
INSERT INTO emonev_submissions (period_id, rater_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: AddEmonevScore :exec
INSERT INTO emonev_totals (period_id, ratee_id, criterion_id, score_sum, score_count)
VALUES (@period_id, @ratee_id, @criterion_id, @score, 1)
ON CONFLICT (period_id, ratee_id, criterion_id)
DO UPDATE SET score_sum = emonev_totals.score_sum + EXCLUDED.score_sum, score_count = emonev_totals.score_count + 1;

-- name: InsertEmonevComment :exec
INSERT INTO emonev_comments (period_id, ratee_id, body) VALUES ($1, $2, $3);

-- name: EmonevProgress :many
SELECT e.id, e.full_name, e.nip, s.name AS subdivision_name, d.name AS division_name,
       (sub.rater_id IS NOT NULL)::boolean AS submitted
FROM (SELECT DISTINCT rater_id FROM emonev_assignments WHERE period_id = @period_id::uuid) r
JOIN employees e ON e.id = r.rater_id
JOIN subdivisions s ON s.id = e.subdivision_id
JOIN divisions d ON d.id = s.division_id
LEFT JOIN emonev_submissions sub ON sub.period_id = @period_id::uuid AND sub.rater_id = r.rater_id
ORDER BY (sub.rater_id IS NOT NULL), d.name, s.name, e.full_name, e.id;

-- name: EmonevRateeList :many
SELECT e.id, e.full_name, e.nip, s.name AS subdivision_name, d.name AS division_name
FROM (SELECT DISTINCT ratee_id FROM emonev_assignments WHERE period_id = @period_id::uuid) r
JOIN employees e ON e.id = r.ratee_id
JOIN subdivisions s ON s.id = e.subdivision_id
JOIN divisions d ON d.id = s.division_id
ORDER BY d.name, s.name, e.full_name, e.id;

-- name: EmonevTotals :many
SELECT t.ratee_id, t.criterion_id, t.score_sum, t.score_count
FROM emonev_totals t
WHERE t.period_id = @period_id::uuid
  AND (sqlc.narg('ratee_id')::uuid IS NULL OR t.ratee_id = sqlc.narg('ratee_id')::uuid);

-- Komentar diurutkan menurut isi agar urutan tidak mencerminkan urutan kiriman.

-- name: EmonevComments :many
SELECT ratee_id, body FROM emonev_comments
WHERE period_id = @period_id::uuid
  AND (sqlc.narg('ratee_id')::uuid IS NULL OR ratee_id = sqlc.narg('ratee_id')::uuid)
ORDER BY ratee_id, body;

-- name: ListClosedEmonevPeriodsFor :many
SELECT p.* FROM emonev_periods p
WHERE p.status = 'closed'
  AND EXISTS (SELECT 1 FROM emonev_assignments a WHERE a.period_id = p.id AND a.ratee_id = @employee_id)
ORDER BY p.closed_at DESC;
