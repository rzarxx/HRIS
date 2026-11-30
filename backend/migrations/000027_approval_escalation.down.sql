DROP INDEX IF EXISTS idx_approvals_pending_since;
ALTER TABLE approvals DROP COLUMN IF EXISTS pending_since;
