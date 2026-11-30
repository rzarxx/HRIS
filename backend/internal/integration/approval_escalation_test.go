package integration

import (
	"context"
	"net/http"
	"testing"
)

func stepsOf(t *testing.T, c *client, id string) []leaveStep {
	t.Helper()
	return data[leaveRow](t, c.do(http.MethodGet, "/v1/leaves/"+id, nil).want(t, http.StatusOK)).Approvals
}

func escalate(t *testing.T) int {
	t.Helper()
	n, err := testApproval.Escalate(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// TestApprovalEscalation menguji D72: kadiv yang tidak merespons 2 hari kerja atau sedang cuti dilewati ke SDM.
func TestApprovalEscalation(t *testing.T) {
	f := newClockFixture(t, options{}, "08:00", "17:00") // Senin 2 Nov 2026 08.00 WIB
	exec(t, `UPDATE employees SET join_date = '2020-01-06' WHERE id = $1`, f.account.employeeID)
	kadivAcc := activeAccount(t, "kadiv", "OPS-LAP")
	kadiv := login(t, f.srv, kadivAcc.email, seedPassword)
	annual := leaveTypeID(t, f.hp, "annual")
	t.Cleanup(func() {
		exec(t, `DELETE FROM approval_flow_steps WHERE request_type = 'leave'`)
		exec(t, `INSERT INTO approval_flow_steps VALUES ('leave', 1, 'kadiv'), ('leave', 2, 'sdm')`)
	})

	// Tidak direspons: batasnya Rabu 4 Nov 08.00 (2 hari kerja).
	slow := data[leaveRow](t, submitLeave(f.hp, annual.ID, "2026-11-16", "2026-11-16").want(t, http.StatusCreated))
	f.clock.Set(wibTime(4, 7, 59))
	if n := escalate(t); n != 0 {
		t.Fatalf("sebelum batas dilewati %d", n)
	}
	f.clock.Set(wibTime(4, 8, 0))
	if n := escalate(t); n != 1 {
		t.Fatalf("setelah batas dilewati %d, ingin 1", n)
	}
	steps := stepsOf(t, f.hp, slow.ID)
	if steps[0].Status != "skipped" || steps[0].Note == nil || *steps[0].Note != "Tidak direspons 2 hari kerja, dilanjutkan ke SDM." ||
		steps[1].ApproverRole != "sdm" || steps[1].Status != "pending" {
		t.Fatalf("timeline setelah eskalasi = %+v", steps)
	}
	kadiv.do(http.MethodPost, "/v1/approvals/"+approvalID(t, slow.ID, 1)+"/approve", nil).wantError(t, http.StatusConflict, "REQUEST_NOT_PENDING")
	f.sdm.do(http.MethodPost, "/v1/approvals/"+approvalID(t, slow.ID, 2)+"/approve", nil).want(t, http.StatusOK)
	if n := countAudit(t, "approval.escalated"); n != 1 {
		t.Errorf("audit approval.escalated = %d, ingin 1", n)
	}

	// Kadiv sedang cuti saat pengajuan dibuat: langsung ke SDM.
	exec(t, `INSERT INTO leave_requests (employee_id, leave_type_id, start_date, end_date, days, reason, status)
		VALUES ($1, $2, '2026-11-04', '2026-11-05', 2, 'Uji', 'approved')`, kadivAcc.employeeID, annual.ID)
	away := data[leaveRow](t, submitLeave(f.hp, annual.ID, "2026-11-17", "2026-11-17").want(t, http.StatusCreated))
	if away.Approvals[0].Status != "skipped" || away.Approvals[1].Status != "pending" {
		t.Fatalf("kadiv cuti tidak dilewati: %+v", away.Approvals)
	}

	// Kadiv mulai cuti setelah pengajuan masuk: job melewatinya tanpa menunggu batas.
	f.clock.Set(wibTime(6, 9, 0))
	later := data[leaveRow](t, submitLeave(f.hp, annual.ID, "2026-11-18", "2026-11-18").want(t, http.StatusCreated))
	if later.Approvals[0].Status != "pending" {
		t.Fatalf("kadiv tidak cuti harus menunggu: %+v", later.Approvals)
	}
	exec(t, `INSERT INTO leave_requests (employee_id, leave_type_id, start_date, end_date, days, reason, status)
		VALUES ($1, $2, '2026-11-09', '2026-11-09', 1, 'Uji', 'approved')`, kadivAcc.employeeID, annual.ID)
	f.clock.Set(wibTime(9, 7, 0))
	escalate(t)
	if s := stepsOf(t, f.hp, later.ID); s[0].Status != "skipped" || s[1].Status != "pending" {
		t.Fatalf("kadiv cuti di tengah jalan tidak dilewati: %+v", s)
	}

	// Alur tanpa langkah SDM tetap berakhir di SDM saat kadiv dilewati.
	exec(t, `DELETE FROM approval_flow_steps WHERE request_type = 'leave'`)
	exec(t, `INSERT INTO approval_flow_steps VALUES ('leave', 1, 'kadiv')`)
	f.clock.Set(wibTime(10, 9, 0))
	solo := data[leaveRow](t, submitLeave(f.hp, annual.ID, "2026-11-19", "2026-11-19").want(t, http.StatusCreated))
	f.clock.Set(wibTime(12, 9, 0))
	escalate(t)
	s := stepsOf(t, f.hp, solo.ID)
	if len(s) != 2 || s[1].ApproverRole != "sdm" || s[1].Status != "pending" {
		t.Fatalf("SDM tidak ditambahkan: %+v", s)
	}
	f.sdm.do(http.MethodPost, "/v1/approvals/"+approvalID(t, solo.ID, 2)+"/approve", nil).want(t, http.StatusOK)
	if got := data[leaveRow](t, f.hp.do(http.MethodGet, "/v1/leaves/"+solo.ID, nil).want(t, http.StatusOK)); got.Status != "approved" {
		t.Fatalf("pengajuan setelah SDM menyetujui = %s", got.Status)
	}
}
