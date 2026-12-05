package approval

import (
	"context"

	"github.com/google/uuid"

	"github.com/rzarxx/HRIS/backend/internal/permission"
	"github.com/rzarxx/HRIS/backend/internal/store"
)

// Notifikasi pengajuan (D73) ditulis di dalam transaksi yang sama dengan perubahan langkah, sehingga
// tidak ada notifikasi untuk perubahan yang batal. Aplikasi dan web membacanya lewat /v1/notifications.

var kindLabel = map[store.RequestKind]string{
	store.RequestKindLeave:       "cuti/izin",
	store.RequestKindCashAdvance: "kasbon",
	store.RequestKindTransfer:    "mutasi",
}

func label(kind store.RequestKind) string {
	if l, ok := kindLabel[kind]; ok {
		return l
	}
	return string(kind)
}

func notify(ctx context.Context, q *store.Queries, to []uuid.UUID, typ store.NotificationType, ref uuid.UUID, title, body string) error {
	if len(to) == 0 {
		return nil
	}
	return q.InsertNotifications(ctx, store.InsertNotificationsParams{
		EmployeeIds: to, Type: typ, RefID: uuid.NullUUID{UUID: ref, Valid: true}, Title: title, Body: body,
	})
}

// notifyPending memberi tahu approver langkah yang baru menunggu: kepala unit yang ditugaskan, atau semua
// akun admin web aktif yang role aksesnya boleh memutus jenis pengajuan itu untuk langkah pool (D81). Pemohon
// tidak pernah menerima notifikasi pengajuannya sendiri.
func notifyPending(ctx context.Context, q *store.Queries, step store.Approval) error {
	var to []uuid.UUID
	if step.AssignedEmployeeID.Valid {
		to = []uuid.UUID{step.AssignedEmployeeID.UUID}
	} else {
		sdm, err := q.ActiveSDMEmployees(ctx, permission.PoolPermission(string(step.RequestType)))
		if err != nil {
			return err
		}
		to = sdm
	}
	to = without(to, step.RequesterEmployeeID)
	name, err := q.GetRequesterName(ctx, step.RequesterEmployeeID)
	if err != nil {
		return err
	}
	return notify(ctx, q, to, store.NotificationTypeApprovalPending, step.ID,
		"Pengajuan "+label(step.RequestType)+" menunggu persetujuan",
		name+" mengajukan "+label(step.RequestType)+". Buka Persetujuan untuk memutuskan.")
}

// notifyDecided memberi tahu pemohon keputusan akhir pengajuannya.
func notifyDecided(ctx context.Context, q *store.Queries, kind store.RequestKind, requestID, requester uuid.UUID, status store.RequestStatus) error {
	title, body := "Pengajuan "+label(kind)+" disetujui", "Pengajuan Anda sudah disetujui."
	if status == store.RequestStatusRejected {
		title, body = "Pengajuan "+label(kind)+" ditolak", "Pengajuan Anda tidak disetujui. Lihat alasannya di rincian pengajuan."
	}
	return notify(ctx, q, []uuid.UUID{requester}, store.NotificationTypeRequestDecided, requestID, title, body)
}

// notifyEscalated memberi tahu kepala unit yang dilewati dan pemohonnya (D72).
func notifyEscalated(ctx context.Context, q *store.Queries, step store.Approval, reason string) error {
	name, err := q.GetRequesterName(ctx, step.RequesterEmployeeID)
	if err != nil {
		return err
	}
	why := "belum diputuskan dalam 2 hari kerja"
	if reason == reasonOnLeave {
		why = "approver sedang cuti atau izin"
	}
	if step.AssignedEmployeeID.Valid {
		if err := notify(ctx, q, []uuid.UUID{step.AssignedEmployeeID.UUID}, store.NotificationTypeApprovalEscalated, step.ID,
			"Pengajuan "+label(step.RequestType)+" dilanjutkan",
			"Pengajuan "+name+" "+why+", jadi diteruskan tanpa menunggu keputusan Anda."); err != nil {
			return err
		}
	}
	return notify(ctx, q, []uuid.UUID{step.RequesterEmployeeID}, store.NotificationTypeApprovalEscalated, step.ID,
		"Pengajuan "+label(step.RequestType)+" dilanjutkan",
		"Pengajuan Anda "+why+", jadi diteruskan ke langkah berikutnya.")
}

func without(ids []uuid.UUID, drop uuid.UUID) []uuid.UUID {
	out := ids[:0:0]
	for _, id := range ids {
		if id != drop {
			out = append(out, id)
		}
	}
	return out
}
