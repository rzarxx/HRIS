-- D72: semua pengajuan melewati kadiv; langkah yang menunggu terlalu lama atau approvernya sedang cuti
-- dilewati ke SDM. pending_since adalah saat langkah mulai menunggu keputusan.
ALTER TABLE approvals ADD COLUMN pending_since TIMESTAMPTZ;

UPDATE approvals a
SET pending_since = COALESCE(
  (SELECT max(b.acted_at) FROM approvals b
   WHERE b.request_type = a.request_type AND b.request_id = a.request_id AND b.step_order < a.step_order),
  a.created_at)
WHERE a.status = 'pending';

CREATE INDEX idx_approvals_pending_since ON approvals (pending_since)
  WHERE status = 'pending' AND assigned_employee_id IS NOT NULL;

-- Alur tanpa kadiv diberi langkah kadiv setelah subdiv (atau di depan bila tanpa subdiv), dan jenis
-- pengajuan yang belum punya alur memakai bawaan kadiv lalu SDM.
DO $$
DECLARE
  kind request_kind;
  roles user_role[];
  pos int;
BEGIN
  FOREACH kind IN ARRAY enum_range(NULL::request_kind) LOOP
    SELECT array_agg(approver_role ORDER BY step_order) INTO roles
    FROM approval_flow_steps WHERE request_type = kind;
    IF roles IS NULL THEN
      roles := ARRAY['kadiv', 'sdm']::user_role[];
    ELSIF NOT ('kadiv' = ANY (roles)) THEN
      pos := array_position(roles, 'subdiv'::user_role);
      IF pos IS NULL THEN
        roles := ARRAY['kadiv']::user_role[] || roles;
      ELSE
        roles := roles[1:pos] || ARRAY['kadiv']::user_role[] || roles[pos + 1:];
      END IF;
    ELSE
      CONTINUE;
    END IF;
    IF array_length(roles, 1) > 5 THEN
      roles := roles[1:5];
    END IF;
    DELETE FROM approval_flow_steps WHERE request_type = kind;
    INSERT INTO approval_flow_steps (request_type, step_order, approver_role)
    SELECT kind, i, roles[i] FROM generate_subscripts(roles, 1) AS i;
  END LOOP;
END $$;
