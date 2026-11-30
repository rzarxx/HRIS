package approval

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rzarxx/HRIS/backend/internal/audit"
	"github.com/rzarxx/HRIS/backend/internal/platform/database"
	"github.com/rzarxx/HRIS/backend/internal/platform/pgconv"
	"github.com/rzarxx/HRIS/backend/internal/store"
)

// D72: kepala unit yang sedang cuti dilewati, dan yang belum memutuskan dalam HeadResponseDays hari
// kerja dilewati langsung ke SDM agar pengajuan tidak tertahan.
const (
	HeadResponseDays = 2

	noteOnLeave = "Approver sedang cuti atau izin, dilanjutkan ke langkah berikutnya."
	noteTimeout = "Tidak direspons 2 hari kerja, dilanjutkan ke SDM."
	noteToSDM   = "Dilewati karena pengajuan dilanjutkan ke SDM."
)

// Alasan eskalasi di audit approval.escalated.
const (
	reasonOnLeave = "on_leave"
	reasonTimeout = "timeout"
)

// DueAt adalah batas keputusan langkah yang mulai menunggu pada since: days hari kerja kemudian pada jam
// yang sama (WIB). Hari kerja adalah Senin sampai Jumat yang bukan hari libur.
func DueAt(since time.Time, days int, holiday func(time.Time) bool) time.Time {
	t := since.In(pgconv.WIB)
	for n := 0; n < days; {
		t = t.AddDate(0, 0, 1)
		if wd := t.Weekday(); wd != time.Saturday && wd != time.Sunday && !holiday(t) {
			n++
		}
	}
	return t
}

// leaveSet mengembalikan kepala unit yang sedang cuti atau izin disetujui pada tanggal kerja now.
func leaveSet(ctx context.Context, q *store.Queries, now time.Time, ids ...uuid.NullUUID) (map[uuid.UUID]bool, error) {
	list := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id.Valid {
			list = append(list, id.UUID)
		}
	}
	out := map[uuid.UUID]bool{}
	if len(list) == 0 {
		return out, nil
	}
	rows, err := q.EmployeesOnLeave(ctx, store.EmployeesOnLeaveParams{EmployeeIds: list, OnDate: pgconv.Date(pgconv.WorkDate(now))})
	if err != nil {
		return nil, err
	}
	for _, id := range rows {
		out[id] = true
	}
	return out, nil
}

// activateNext mengaktifkan langkah menunggu berikutnya setelah step order after. Langkah kepala unit yang
// sedang cuti dilewati; toSDM melewati semua langkah selain SDM. Bila ada langkah yang dilewati dan tidak
// tersisa langkah SDM, langkah SDM ditambahkan agar keputusan tetap diambil orang (D72). Mengembalikan
// false bila tidak ada langkah tersisa, artinya pengajuan selesai disetujui.
func activateNext(ctx context.Context, q *store.Queries, steps []store.Approval, after int16, now time.Time, toSDM bool) (bool, error) {
	heads := make([]uuid.NullUUID, 0, len(steps))
	for _, st := range steps {
		heads = append(heads, st.AssignedEmployeeID)
	}
	onLeave, err := leaveSet(ctx, q, now, heads...)
	if err != nil {
		return false, err
	}
	skipped, sdmApproved := toSDM, false
	last := after
	var sample store.Approval
	for _, st := range steps {
		sample = st
		last = max(last, st.StepOrder)
		if st.ApproverRole == store.UserRoleSdm && st.Status == store.ApprovalStepStatusApproved {
			sdmApproved = true
		}
		if st.StepOrder <= after || st.Status != store.ApprovalStepStatusWaiting {
			continue
		}
		note := ""
		switch {
		case toSDM && st.ApproverRole != store.UserRoleSdm:
			note = noteToSDM
		case st.AssignedEmployeeID.Valid && onLeave[st.AssignedEmployeeID.UUID]:
			note = noteOnLeave
		}
		if note != "" {
			if err := q.SkipApproval(ctx, store.SkipApprovalParams{ID: st.ID, Note: pgconv.Text(&note), ActedAt: pgconv.Time(now)}); err != nil {
				return false, err
			}
			skipped = true
			continue
		}
		if err := q.ActivateApproval(ctx, store.ActivateApprovalParams{ID: st.ID, PendingSince: pgconv.Time(now)}); err != nil {
			return false, err
		}
		return true, notifyPending(ctx, q, st)
	}
	if !skipped || sdmApproved || len(steps) == 0 {
		return false, nil
	}
	row, err := q.InsertApproval(ctx, store.InsertApprovalParams{
		RequestType: sample.RequestType, RequestID: sample.RequestID, RequesterEmployeeID: sample.RequesterEmployeeID,
		StepOrder: last + 1, ApproverRole: store.UserRoleSdm, Status: store.ApprovalStepStatusPending, PendingSince: pgconv.Time(now),
	})
	if err != nil {
		return false, err
	}
	return true, notifyPending(ctx, q, row)
}

// Escalate melewati langkah kepala unit yang approvernya sedang cuti atau sudah melewati batas
// HeadResponseDays hari kerja (D72). Dijalankan berkala oleh API; mengembalikan jumlah langkah yang dilewati.
func (s *Service) Escalate(ctx context.Context) (int, error) {
	now := s.now()
	rows, err := s.q.ListPendingHeadApprovals(ctx)
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	holidays, err := s.holidaysSince(ctx, rows[0].PendingSince, now)
	if err != nil {
		return 0, err
	}
	isHoliday := func(t time.Time) bool { return holidays[t.Format(time.DateOnly)] }
	onLeave, err := leaveSet(ctx, s.q, now, headsOf(rows)...)
	if err != nil {
		return 0, err
	}
	done := 0
	for _, r := range rows {
		reason := ""
		switch {
		case onLeave[r.AssignedEmployeeID.UUID]:
			reason = reasonOnLeave
		case r.PendingSince.Valid && !now.Before(DueAt(r.PendingSince.Time, HeadResponseDays, isHoliday)):
			reason = reasonTimeout
		default:
			continue
		}
		ok, err := s.escalate(ctx, r.ID, r.RequestType, r.RequestID, reason, now)
		if err != nil {
			slog.Error("eskalasi persetujuan gagal", "approval_id", r.ID, "error", err.Error())
			continue
		}
		if ok {
			done++
		}
	}
	return done, nil
}

func headsOf(rows []store.ListPendingHeadApprovalsRow) []uuid.NullUUID {
	out := make([]uuid.NullUUID, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.AssignedEmployeeID)
	}
	return out
}

func (s *Service) holidaysSince(ctx context.Context, since pgtype.Timestamptz, now time.Time) (map[string]bool, error) {
	from := now.AddDate(0, 0, -31)
	if since.Valid && since.Time.Before(from) {
		from = since.Time
	}
	days, err := s.q.HolidaysInRange(ctx, store.HolidaysInRangeParams{
		StartDate: pgconv.Date(pgconv.WorkDate(from)), EndDate: pgconv.Date(pgconv.WorkDate(now).AddDate(0, 0, 31)),
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(days))
	for _, d := range days {
		out[d.Time.Format(time.DateOnly)] = true
	}
	return out, nil
}

// escalate melewati satu langkah di dalam transaksi, setelah memastikan pengajuan dan langkahnya masih
// menunggu. Alasan timeout langsung ke SDM; alasan cuti ke langkah berikutnya.
func (s *Service) escalate(ctx context.Context, id uuid.UUID, kindName store.RequestKind, requestID uuid.UUID, reason string, now time.Time) (bool, error) {
	kind, ok := s.kinds[kindName]
	if !ok {
		return false, nil
	}
	escalated := false
	err := database.InTx(ctx, s.pool, func(q *store.Queries) error {
		status, err := kind.Lock(ctx, q, requestID)
		if err != nil || status != store.RequestStatusPending {
			return err
		}
		steps, err := q.LockApprovalsForRequest(ctx, store.LockApprovalsForRequestParams{RequestType: kindName, RequestID: requestID})
		if err != nil {
			return err
		}
		var cur *store.Approval
		for i := range steps {
			if steps[i].ID == id {
				cur = &steps[i]
			}
		}
		if cur == nil || cur.Status != store.ApprovalStepStatusPending {
			return nil
		}
		note := noteOnLeave
		if reason == reasonTimeout {
			note = noteTimeout
		}
		if err := q.SkipApproval(ctx, store.SkipApprovalParams{ID: cur.ID, Note: pgconv.Text(&note), ActedAt: pgconv.Time(now)}); err != nil {
			return err
		}
		cur.Status = store.ApprovalStepStatusSkipped
		active, err := activateNext(ctx, q, steps, cur.StepOrder, now, reason == reasonTimeout)
		if err != nil {
			return err
		}
		if !active {
			if err := kind.Decided(ctx, q, requestID, store.RequestStatusApproved, now); err != nil {
				return err
			}
			if err := notifyDecided(ctx, q, kindName, requestID, cur.RequesterEmployeeID, store.RequestStatusApproved); err != nil {
				return err
			}
		}
		if err := notifyEscalated(ctx, q, *cur, reason); err != nil {
			return err
		}
		escalated = true
		return audit.Write(ctx, q, audit.Entry{
			Action: audit.ApprovalEscalated, Entity: string(kindName), EntityID: requestID,
			Detail: map[string]any{"approval_id": cur.ID, "step_order": cur.StepOrder, "approver_role": cur.ApproverRole, "reason": reason},
		})
	})
	return escalated, err
}

// RunEscalation menjalankan Escalate setiap interval sampai ctx selesai.
func (s *Service) RunEscalation(ctx context.Context, interval time.Duration) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		if n, err := s.Escalate(ctx); err != nil {
			slog.Error("eskalasi persetujuan gagal", "error", err.Error())
		} else if n > 0 {
			slog.Info("persetujuan dilanjutkan", "langkah", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
