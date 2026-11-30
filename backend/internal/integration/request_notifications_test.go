package integration

import (
	"encoding/json"
	"net/http"
	"testing"
)

type requestNotification struct {
	ID     string  `json:"id"`
	Type   string  `json:"type"`
	RefID  *string `json:"ref_id"`
	Title  string  `json:"title"`
	ReadAt *string `json:"read_at"`
}

func notificationsOf(t *testing.T, c *client) ([]requestNotification, int) {
	t.Helper()
	r := c.do(http.MethodGet, "/v1/notifications", nil).want(t, http.StatusOK)
	var parsed struct {
		Meta struct {
			Unread int `json:"unread"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(r.body, &parsed); err != nil {
		t.Fatal(err)
	}
	return data[[]requestNotification](t, r), parsed.Meta.Unread
}

func hasNotification(rows []requestNotification, typ, ref string) bool {
	for _, n := range rows {
		if n.Type == typ && n.RefID != nil && *n.RefID == ref {
			return true
		}
	}
	return false
}

// TestRequestNotifications menguji D73: approver, pemohon, dan kepala unit yang dilewati diberi tahu.
func TestRequestNotifications(t *testing.T) {
	f := newClockFixture(t, options{}, "08:00", "17:00") // Senin 2 Nov 2026
	exec(t, `UPDATE employees SET join_date = '2020-01-06' WHERE id = $1`, f.account.employeeID)
	kadivAcc := activeAccount(t, "kadiv", "OPS-LAP")
	kadiv := login(t, f.srv, kadivAcc.email, seedPassword)
	annual := leaveTypeID(t, f.hp, "annual")

	lr := data[leaveRow](t, submitLeave(f.hp, annual.ID, "2026-11-16", "2026-11-16").want(t, http.StatusCreated))
	step1, step2 := approvalID(t, lr.ID, 1), approvalID(t, lr.ID, 2)
	rows, unread := notificationsOf(t, kadiv)
	if !hasNotification(rows, "approval_pending", step1) || unread < 1 {
		t.Fatalf("kadiv tidak diberi tahu: %+v (belum dibaca %d)", rows, unread)
	}
	if rows, _ := notificationsOf(t, f.sdm); hasNotification(rows, "approval_pending", step2) {
		t.Fatal("SDM diberi tahu sebelum gilirannya")
	}

	kadiv.do(http.MethodPost, "/v1/approvals/"+step1+"/approve", nil).want(t, http.StatusOK)
	if rows, _ := notificationsOf(t, f.sdm); !hasNotification(rows, "approval_pending", step2) {
		t.Fatalf("SDM tidak diberi tahu gilirannya: %+v", rows)
	}
	f.sdm.do(http.MethodPost, "/v1/approvals/"+step2+"/approve", nil).want(t, http.StatusOK)
	if rows, _ := notificationsOf(t, f.hp); !hasNotification(rows, "request_decided", lr.ID) {
		t.Fatalf("pemohon tidak diberi tahu keputusan: %+v", rows)
	}

	// Ditolak juga diberitahukan.
	rejected := data[leaveRow](t, submitLeave(f.hp, annual.ID, "2026-11-17", "2026-11-17").want(t, http.StatusCreated))
	kadiv.do(http.MethodPost, "/v1/approvals/"+approvalID(t, rejected.ID, 1)+"/reject", map[string]any{"note": "Jadwal padat"}).want(t, http.StatusOK)
	for _, n := range func() []requestNotification { r, _ := notificationsOf(t, f.hp); return r }() {
		if n.Type == "request_decided" && n.RefID != nil && *n.RefID == rejected.ID && n.Title != "Pengajuan cuti/izin ditolak" {
			t.Errorf("judul penolakan: %q", n.Title)
		}
	}

	// Dilewati setelah 2 hari kerja: kadiv dan pemohon diberi tahu.
	slow := data[leaveRow](t, submitLeave(f.hp, annual.ID, "2026-11-18", "2026-11-18").want(t, http.StatusCreated))
	slowStep := approvalID(t, slow.ID, 1)
	f.clock.Set(wibTime(4, 8, 0))
	escalate(t)
	if rows, _ := notificationsOf(t, kadiv); !hasNotification(rows, "approval_escalated", slowStep) {
		t.Fatalf("kadiv tidak diberi tahu pengajuannya dilewati: %+v", rows)
	}
	if rows, _ := notificationsOf(t, f.hp); !hasNotification(rows, "approval_escalated", slowStep) {
		t.Fatalf("pemohon tidak diberi tahu pengajuannya dilanjutkan: %+v", rows)
	}

	// Tandai semua dibaca.
	kadiv.do(http.MethodPost, "/v1/notifications/read-all", nil).want(t, http.StatusNoContent)
	if _, unread := notificationsOf(t, kadiv); unread != 0 {
		t.Errorf("belum dibaca setelah tandai semua = %d", unread)
	}
}
