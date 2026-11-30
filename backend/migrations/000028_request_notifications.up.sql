-- D73: notifikasi pengajuan di aplikasi dan web. ref_id menunjuk langkah persetujuan (approvals.id) untuk
-- approval_pending dan approval_escalated, serta pengajuan untuk request_decided.
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'approval_pending';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'request_decided';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'approval_escalated';
