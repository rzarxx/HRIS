-- name: ListFlowSteps :many
SELECT * FROM approval_flow_steps WHERE request_type = $1 ORDER BY step_order;

-- name: DeleteFlowSteps :exec
DELETE FROM approval_flow_steps WHERE request_type = $1;

-- name: InsertFlowStep :exec
INSERT INTO approval_flow_steps (request_type, step_order, approver_role) VALUES ($1, $2, $3);

-- Kepala subdiv dan divisi pemohon. Kepala yang akunnya nonaktif dianggap kosong.
-- name: GetRequesterHeads :one
SELECT e.id AS employee_id, su.employee_id AS subdivision_head_id, du.employee_id AS division_head_id
FROM employees e
JOIN subdivisions s ON s.id = e.subdivision_id
JOIN divisions d ON d.id = s.division_id
LEFT JOIN users su ON su.employee_id = s.head_employee_id AND su.is_active
LEFT JOIN users du ON du.employee_id = d.head_employee_id AND du.is_active
WHERE e.id = $1 AND e.deleted_at IS NULL;

-- name: InsertApproval :one
INSERT INTO approvals (request_type, request_id, requester_employee_id, step_order, approver_role, assigned_employee_id, status, note, pending_since, acted_at)
VALUES (@request_type, @request_id, @requester_employee_id, @step_order, @approver_role, @assigned_employee_id, @status, @note, @pending_since, @acted_at)
RETURNING *;

-- name: ListApprovalsForRequest :many
SELECT a.*, e.full_name AS approver_name
FROM approvals a
LEFT JOIN employees e ON e.id = a.assigned_employee_id
WHERE a.request_type = $1 AND a.request_id = $2
ORDER BY a.step_order;

-- name: ListApprovalsForRequests :many
SELECT a.*, e.full_name AS approver_name
FROM approvals a
LEFT JOIN employees e ON e.id = a.assigned_employee_id
WHERE a.request_type = $1 AND a.request_id = ANY(@request_ids::uuid[])
ORDER BY a.request_id, a.step_order;

-- name: LockApproval :one
SELECT * FROM approvals WHERE id = $1 FOR UPDATE;

-- name: LockApprovalsForRequest :many
SELECT * FROM approvals WHERE request_type = $1 AND request_id = $2 ORDER BY step_order FOR UPDATE;

-- name: SetApprovalDecision :exec
UPDATE approvals SET status = @status, note = @note, acted_by = @acted_by, acted_at = @acted_at WHERE id = @id;

-- name: ActivateApproval :exec
UPDATE approvals SET status = 'pending', pending_since = @pending_since WHERE id = @id AND status = 'waiting';

-- name: SkipOpenApprovals :exec
UPDATE approvals SET status = 'skipped'
WHERE request_type = $1 AND request_id = $2 AND status IN ('waiting', 'pending');

-- Langkah yang menunggu keputusan orang ini: ditugaskan kepadanya, atau pool sdm untuk jenis pengajuan
-- yang boleh diputusnya lewat role akses (D81).
-- Pengajuan sendiri tidak pernah tampil (APPROVAL_SELF_FORBIDDEN).
-- name: ListPendingApprovals :many
SELECT a.*, e.full_name AS requester_name, s.name AS requester_subdivision
FROM approvals a
JOIN employees e ON e.id = a.requester_employee_id
JOIN subdivisions s ON s.id = e.subdivision_id
WHERE a.status = 'pending'
  AND a.requester_employee_id <> @employee_id
  AND (a.assigned_employee_id = @employee_id OR (a.assigned_employee_id IS NULL AND a.request_type = ANY(@sdm_kinds::request_kind[])))
ORDER BY a.created_at, a.step_order;

-- name: GetApprovalDetail :one
SELECT a.*, e.full_name AS requester_name, s.name AS requester_subdivision
FROM approvals a
JOIN employees e ON e.id = a.requester_employee_id
JOIN subdivisions s ON s.id = e.subdivision_id
WHERE a.id = $1;

-- Langkah yang dilewati sistem (D72): approver cuti atau tidak merespons. Catatan menjelaskan alasannya.
-- name: SkipApproval :exec
UPDATE approvals SET status = 'skipped', note = @note, acted_at = @acted_at
WHERE id = @id AND status IN ('waiting', 'pending');

-- Pegawai yang sedang cuti atau izin disetujui pada tanggal itu (D72).
-- name: EmployeesOnLeave :many
SELECT DISTINCT employee_id FROM leave_requests
WHERE status = 'approved' AND employee_id = ANY(@employee_ids::uuid[])
  AND @on_date::date BETWEEN start_date AND end_date;

-- Langkah kepala unit yang sedang menunggu keputusan, untuk job eskalasi (D72).
-- name: ListPendingHeadApprovals :many
SELECT id, request_type, request_id, step_order, approver_role, assigned_employee_id, pending_since
FROM approvals
WHERE status = 'pending' AND assigned_employee_id IS NOT NULL
ORDER BY pending_since;


-- Notifikasi pengajuan (D73). Satu notifikasi per penerima, jenis, dan rujukan; aman diulang.
-- name: InsertNotifications :exec
INSERT INTO notifications (employee_id, type, ref_id, title, body)
SELECT unnest(@employee_ids::uuid[]), @type, @ref_id, @title, @body
ON CONFLICT (employee_id, type, ref_id) DO NOTHING;

-- Akun admin web aktif yang menerima notifikasi langkah pool SDM: role penuh, atau role yang memegang izin
-- persetujuan jenis pengajuan itu (D81).
-- name: ActiveSDMEmployees :many
SELECT u.employee_id FROM users u
JOIN employees e ON e.id = u.employee_id AND e.deleted_at IS NULL AND e.status = 'active'
WHERE u.role = 'sdm' AND u.is_active AND EXISTS (
  SELECT 1 FROM user_access_roles ur
  JOIN access_roles r ON r.id = ur.role_id
  LEFT JOIN access_role_permissions p ON p.role_id = r.id AND p.permission_key = @permission_key
  WHERE ur.user_id = u.id AND (r.is_full OR p.permission_key IS NOT NULL));

-- name: GetRequesterName :one
SELECT full_name FROM employees WHERE id = $1;
