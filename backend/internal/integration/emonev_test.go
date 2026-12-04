package integration

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

type emonevPeriod struct {
	ID             string `json:"id"`
	Status         string `json:"status"`
	RaterCount     int    `json:"rater_count"`
	SubmittedCount int    `json:"submitted_count"`
	Criteria       []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"criteria"`
}

type emonevCurrent struct {
	Period    emonevPeriod `json:"period"`
	Submitted bool         `json:"submitted"`
	Ratees    []struct {
		EmployeeID string `json:"employee_id"`
	} `json:"ratees"`
}

type emonevResult struct {
	EmployeeID string   `json:"employee_id"`
	RaterCount int      `json:"rater_count"`
	Hidden     bool     `json:"hidden"`
	Overall    *float64 `json:"overall"`
	Scores     []struct {
		Average float64 `json:"average"`
	} `json:"scores"`
	Comments []string `json:"comments"`
}

type emonevRater struct {
	account
	app *client
}

// emonevRaters mengaktifkan n akun Pejuang di satu subdiv dan memasukkannya lewat aplikasi; akun lain
// dinonaktifkan agar pasangan penilai bisa diperkirakan.
func emonevRaters(t *testing.T, srv interface{ Close() }, subdivision string, n int) []emonevRater {
	t.Helper()
	exec(t, `UPDATE users SET is_active = false WHERE role <> 'sdm'`)
	rows, err := ownerPool.Query(context.Background(), `
		SELECT u.email, u.id::text, e.id::text, s.id::text, s.division_id::text
		FROM users u JOIN employees e ON e.id = u.employee_id JOIN subdivisions s ON s.id = e.subdivision_id
		WHERE u.role = 'pejuang' AND s.code = $1 AND e.status = 'active'
		ORDER BY e.nip LIMIT $2`, subdivision, n)
	if err != nil {
		t.Fatal(err)
	}
	var out []emonevRater
	for rows.Next() {
		var a account
		if err := rows.Scan(&a.email, &a.userID, &a.employeeID, &a.subdivision, &a.division); err != nil {
			t.Fatal(err)
		}
		out = append(out, emonevRater{account: a})
	}
	rows.Close()
	if len(out) != n {
		t.Fatalf("akun Pejuang di %s = %d, ingin %d", subdivision, len(out), n)
	}
	return out
}

func emonevRatings(t *testing.T, cur emonevCurrent, score int, comment string) []map[string]any {
	t.Helper()
	ratings := make([]map[string]any, 0, len(cur.Ratees))
	for _, r := range cur.Ratees {
		scores := map[string]int{}
		for _, c := range cur.Period.Criteria {
			scores[c.ID] = score
		}
		ratings = append(ratings, map[string]any{"employee_id": r.EmployeeID, "scores": scores, "comment": comment})
	}
	return ratings
}

// TestEmonevLockSubmitAndAnonymousResults menguji e-monev 360 derajat (D80): kunci aplikasi sampai mengisi,
// kiriman sekali untuk semua rekan, dan hasil tanpa nama penilai yang tersembunyi bila penilai < 3.
func TestEmonevLockSubmitAndAnonymousResults(t *testing.T) {
	srv := fresh(t, options{})
	sdm := loginSDM(t, srv)
	raters := emonevRaters(t, srv, "OPS-GDG", 4)
	anon := newClient(t, srv)
	for i := range raters {
		exec(t, `UPDATE users SET is_active = true, must_change_password = false, password_hash = $2 WHERE id = $1`, raters[i].userID, testHash)
		tokens := data[mobileTokens](t, mobileLogin(anon, raters[i].email, seedPassword, fmt.Sprintf("hp-emonev-%d", i)).want(t, http.StatusOK))
		raters[i].app = bearer(t, srv, tokens)
	}

	base := "/v1/admin/emonev/periods"
	sdm.do(http.MethodPost, base, map[string]any{"title": "Monev", "starts_on": "2026-12-01", "ends_on": "2026-12-10"}).
		wantError(t, http.StatusBadRequest, "VALIDATION_FAILED")
	input := map[string]any{
		"title": "Monev Desember", "starts_on": "2026-12-01", "ends_on": "2026-12-10",
		"criteria": []map[string]any{{"name": "Disiplin"}, {"name": "Kerja sama", "description": "Membantu rekan"}},
	}
	p := data[emonevPeriod](t, sdm.do(http.MethodPost, base, input).want(t, http.StatusCreated))
	if p.Status != "draft" || len(p.Criteria) != 2 {
		t.Fatalf("periode baru = %+v", p)
	}
	raters[0].app.do(http.MethodGet, base, nil).wantError(t, http.StatusForbidden, "FORBIDDEN_ROLE")

	// Belum dibuka: tidak ada yang wajib diisi, aplikasi tidak terkunci.
	if got := raters[0].app.do(http.MethodGet, "/v1/emonev/current", nil).want(t, http.StatusOK); string(got.body) != "{\"data\":null}\n" {
		t.Fatalf("current sebelum dibuka = %s", got.body)
	}
	sdm.do(http.MethodGet, base+"/"+p.ID+"/results", nil).wantError(t, http.StatusConflict, "PERIOD_LOCKED")

	p = data[emonevPeriod](t, sdm.do(http.MethodPost, base+"/"+p.ID+"/open", nil).want(t, http.StatusOK))
	if p.Status != "open" || p.RaterCount < 4 || p.SubmittedCount != 0 {
		t.Fatalf("setelah dibuka = %+v", p)
	}
	sdm.do(http.MethodPatch, base+"/"+p.ID, input).wantError(t, http.StatusConflict, "PERIOD_LOCKED")
	other := data[emonevPeriod](t, sdm.do(http.MethodPost, base, input).want(t, http.StatusCreated))
	sdm.do(http.MethodPost, base+"/"+other.ID+"/open", nil).wantError(t, http.StatusConflict, "PERIOD_LOCKED")
	sdm.do(http.MethodDelete, base+"/"+other.ID, nil).want(t, http.StatusNoContent)

	// Aplikasi terkunci sampai mengisi; web tidak dikunci.
	first := raters[0].app
	if me := data[map[string]any](t, first.do(http.MethodGet, "/v1/me", nil).want(t, http.StatusOK)); me["emonev_pending"] != true {
		t.Fatalf("me.emonev_pending = %v", me["emonev_pending"])
	}
	// Presensi tidak dikunci agar tidak terlambat; fitur lain dikunci sampai mengisi.
	first.do(http.MethodPost, "/v1/attendance/challenge", map[string]any{"purpose": "clock_in"}).want(t, http.StatusCreated)
	first.do(http.MethodGet, "/v1/attendance", nil).want(t, http.StatusOK)
	first.do(http.MethodGet, "/v1/leaves", nil).wantError(t, http.StatusForbidden, "EMONEV_REQUIRED")
	login(t, srv, raters[1].email, seedPassword).do(http.MethodGet, "/v1/announcements/active", nil).want(t, http.StatusOK)

	cur := data[emonevCurrent](t, first.do(http.MethodGet, "/v1/emonev/current", nil).want(t, http.StatusOK))
	if cur.Submitted || len(cur.Ratees) < 7 || len(cur.Period.Criteria) != 2 {
		t.Fatalf("current = %+v", cur)
	}
	for _, r := range cur.Ratees {
		if r.EmployeeID == raters[0].employeeID {
			t.Fatal("Pejuang tidak boleh menilai diri sendiri")
		}
	}
	full := emonevRatings(t, cur, 5, "Sangat membantu")
	first.do(http.MethodPost, "/v1/emonev/current/submit", map[string]any{"ratings": full[1:]}).
		wantError(t, http.StatusBadRequest, "VALIDATION_FAILED")
	first.do(http.MethodPost, "/v1/emonev/current/submit", map[string]any{"period_id": cur.Period.ID, "ratings": full}).want(t, http.StatusNoContent)
	first.do(http.MethodPost, "/v1/emonev/current/submit", map[string]any{"ratings": full}).
		wantError(t, http.StatusConflict, "EMONEV_ALREADY_SUBMITTED")
	if me := data[map[string]any](t, first.do(http.MethodGet, "/v1/me", nil).want(t, http.StatusOK)); me["emonev_pending"] != false {
		t.Errorf("setelah mengirim, emonev_pending = %v", me["emonev_pending"])
	}
	first.do(http.MethodGet, "/v1/leaves", nil).want(t, http.StatusOK)

	for i, score := range map[int]int{1: 4, 2: 3} {
		c := data[emonevCurrent](t, raters[i].app.do(http.MethodGet, "/v1/emonev/current", nil).want(t, http.StatusOK))
		raters[i].app.do(http.MethodPost, "/v1/emonev/current/submit", map[string]any{"ratings": emonevRatings(t, c, score, "")}).want(t, http.StatusNoContent)
	}
	progress := data[[]map[string]any](t, sdm.do(http.MethodGet, base+"/"+p.ID+"/progress", nil).want(t, http.StatusOK))
	done := 0
	for _, r := range progress {
		if r["submitted"] == true {
			done++
		}
		if r["employee_id"] == raters[3].employeeID && r["submitted"] != false {
			t.Errorf("penilai keempat belum mengisi: %+v", r)
		}
	}
	if done != 3 || len(progress) != p.RaterCount {
		t.Errorf("progres sudah = %d dari %d", done, len(progress))
	}
	// Yang belum mengisi tetap terkunci, kecuali rute e-monev sendiri.
	raters[3].app.do(http.MethodGet, "/v1/payslips", nil).wantError(t, http.StatusForbidden, "EMONEV_REQUIRED")
	raters[3].app.do(http.MethodGet, "/v1/emonev/results", nil).want(t, http.StatusOK)

	sdm.do(http.MethodPost, base+"/"+p.ID+"/close", nil).want(t, http.StatusOK)
	raters[3].app.do(http.MethodPost, "/v1/attendance/challenge", map[string]any{"purpose": "clock_in"}).want(t, http.StatusCreated)

	results := data[[]emonevResult](t, sdm.do(http.MethodGet, base+"/"+p.ID+"/results", nil).want(t, http.StatusOK))
	byID := map[string]emonevResult{}
	for _, r := range results {
		byID[r.EmployeeID] = r
	}
	// Penilai pertama hanya dinilai dua rekan yang mengirim: disembunyikan.
	if r := byID[raters[0].employeeID]; !r.Hidden || r.RaterCount != 2 || len(r.Scores) != 0 || r.Overall != nil {
		t.Errorf("hasil 2 penilai = %+v", r)
	}
	// Penilai keempat dinilai tiga rekan (5, 4, 3): rata-rata 4 dengan satu komentar tanpa nama.
	if r := byID[raters[3].employeeID]; r.Hidden || r.RaterCount != 3 || r.Overall == nil || *r.Overall != 4 || len(r.Scores) != 2 ||
		r.Scores[0].Average != 4 || len(r.Comments) != 1 || r.Comments[0] != "Sangat membantu" {
		t.Errorf("hasil 3 penilai = %+v", r)
	}
	mine := data[[]emonevResult](t, raters[3].app.do(http.MethodGet, "/v1/emonev/results", nil).want(t, http.StatusOK))
	if len(mine) != 1 || mine[0].EmployeeID != raters[3].employeeID || mine[0].Overall == nil || *mine[0].Overall != 4 {
		t.Errorf("hasil sendiri = %+v", mine)
	}

	// Tidak ada kolom penilai atau waktu pada nilai dan komentar; audit kiriman tanpa nilai.
	var leaks int
	if err := ownerPool.QueryRow(context.Background(), `
		SELECT count(*) FROM information_schema.columns
		WHERE table_name IN ('emonev_totals', 'emonev_comments')
		  AND (column_name LIKE '%rater%' OR column_name LIKE '%_at' OR column_name LIKE '%user%')`).Scan(&leaks); err != nil || leaks != 0 {
		t.Errorf("kolom yang bisa mengungkap penilai = %d (%v)", leaks, err)
	}
	var detail string
	if err := ownerPool.QueryRow(context.Background(),
		`SELECT detail::text FROM audit_logs WHERE action = 'emonev.submitted' ORDER BY created_at LIMIT 1`).Scan(&detail); err != nil ||
		detail != fmt.Sprintf(`{"ratee_count": %d}`, len(cur.Ratees)) {
		t.Errorf("audit emonev.submitted = %s (%v)", detail, err)
	}
	if n := countAudit(t, "emonev.submitted"); n != 3 {
		t.Errorf("audit emonev.submitted = %d, ingin 3", n)
	}
}
