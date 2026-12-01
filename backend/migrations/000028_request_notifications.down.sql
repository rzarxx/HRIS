-- Nilai enum tidak bisa dihapus; notifikasi pengajuan dibersihkan saja.
DELETE FROM notifications WHERE type::text IN ('approval_pending', 'request_decided', 'approval_escalated');
