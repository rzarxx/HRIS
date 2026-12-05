package integration

import (
	"context"
	"net/http"
	"slices"
	"testing"
)

// accessRoleID mengembalikan ID role akses berdasarkan namanya.
func accessRoleID(t *testing.T, name string) string {
	t.Helper()
	var id string
	if err := ownerPool.QueryRow(context.Background(), `SELECT id::text FROM access_roles WHERE name = $1`, name).Scan(&id); err != nil {
		t.Fatalf("role %s: %v", name, err)
	}
	return id
}

func accessRolesOf(t *testing.T, userID string) []string {
	t.Helper()
	rows, err := ownerPool.Query(context.Background(), `
		SELECT r.name FROM user_access_roles ur JOIN access_roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1 ORDER BY r.sort_order`, userID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}

func hasPendingStep(t *testing.T, c *client, stepID string) bool {
	t.Helper()
	for _, it := range data[[]map[string]any](t, c.do(http.MethodGet, "/v1/approvals/pending", nil).want(t, http.StatusOK)) {
		if it["id"] == stepID {
			return true
		}
	}
	return false
}

type accessRoleRow struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	IsFull       bool     `json:"is_full"`
	Permissions  []string `json:"permissions"`
	AccountCount int      `json:"account_count"`
}

// TestAccessRoles menguji D81: role akses buatan super admin menentukan akses, kotak persetujuan pool SDM,
// dan notifikasinya; toggle langsung berlaku tanpa masuk ulang.
func TestAccessRoles(t *testing.T) {
	f := newClockFixture(t, options{}, "08:00", "17:00") // Senin 2 Nov 2026
	exec(t, `UPDATE employees SET join_date = '2020-01-06' WHERE id = $1`, f.account.employeeID)
	admin, _ := superadminClient(t, f.srv, "OPS-LAP")
	kadiv := login(t, f.srv, activeAccount(t, "kadiv", "OPS-LAP").email, seedPassword)

	// Isi awal: lima role, akun SDM seed menjadi Kepala SDM.
	roles := data[[]accessRoleRow](t, admin.do(http.MethodGet, "/v1/admin/access-roles", nil).want(t, http.StatusOK))
	if len(roles) != 5 || !roles[0].IsFull || roles[0].Name != "Kepala SDM" {
		t.Fatalf("role awal = %+v", roles)
	}
	var seedSDM string
	if err := ownerPool.QueryRow(context.Background(), `SELECT id::text FROM users WHERE email = $1`, sdmEmail).Scan(&seedSDM); err != nil {
		t.Fatal(err)
	}
	if got := accessRolesOf(t, seedSDM); !slices.Equal(got, []string{"Kepala SDM"}) {
		t.Fatalf("role SDM seed = %v", got)
	}
	catalog := data[[]map[string]any](t, admin.do(http.MethodGet, "/v1/admin/access-roles/catalog", nil).want(t, http.StatusOK))
	if len(catalog) < 20 {
		t.Fatalf("katalog terlalu sedikit: %d", len(catalog))
	}
	// Hanya super admin.
	f.sdm.do(http.MethodGet, "/v1/admin/access-roles", nil).wantError(t, http.StatusForbidden, "FORBIDDEN_ROLE")

	// Buat role baru: nama wajib dan unik, key dari katalog, syarat ikut menyala.
	admin.do(http.MethodPost, "/v1/admin/access-roles", map[string]any{"name": ""}).want(t, http.StatusBadRequest)
	admin.do(http.MethodPost, "/v1/admin/access-roles", map[string]any{"name": "finance"}).want(t, http.StatusBadRequest)
	admin.do(http.MethodPost, "/v1/admin/access-roles", map[string]any{"name": "Akuntansi", "permissions": []string{"settings:manage"}}).
		want(t, http.StatusBadRequest)
	admin.do(http.MethodPost, "/v1/admin/access-roles", map[string]any{"name": "Akuntansi", "permissions": []string{"payroll:finalize"}}).
		want(t, http.StatusBadRequest)
	akuntansi := data[accessRoleRow](t, admin.do(http.MethodPost, "/v1/admin/access-roles", map[string]any{
		"name": "Akuntansi", "description": "Ubar dan kasbon",
		"permissions": []string{"employee:read", "salary:manage", "payroll:manage", "approval:act", "approval:pool_cash_advance"},
	}).want(t, http.StatusCreated))

	makeAdmin := func(subdivision string, roleIDs ...string) (*client, account) {
		acc := activeAccount(t, "pejuang", subdivision)
		exec(t, `UPDATE users SET mfa_required = false WHERE id = $1`, acc.userID)
		admin.do(http.MethodPut, "/v1/admin/users/"+acc.userID+"/role", map[string]any{"role": "sdm", "access_role_ids": roleIDs}).
			want(t, http.StatusNoContent)
		return login(t, f.srv, acc.email, seedPassword), acc
	}
	staff, staffAcc := makeAdmin("OPS-LAP", akuntansi.ID)
	presensi, _ := makeAdmin("SDM-PRS", accessRoleID(t, "Presensi & Cuti"))

	me := data[map[string]any](t, staff.do(http.MethodGet, "/v1/me", nil).want(t, http.StatusOK))
	if r, _ := me["access_roles"].([]any); len(r) != 1 || r[0].(map[string]any)["name"] != "Akuntansi" {
		t.Fatalf("access_roles = %v", me["access_roles"])
	}

	// Akses mengikuti toggle.
	staff.do(http.MethodGet, "/v1/admin/payroll/periods", nil).want(t, http.StatusOK)
	staff.do(http.MethodGet, "/v1/admin/employees", nil).want(t, http.StatusOK)
	staff.do(http.MethodGet, "/v1/admin/emonev/periods", nil).wantError(t, http.StatusForbidden, "FORBIDDEN_ROLE")
	staff.do(http.MethodPost, "/v1/admin/employees", map[string]any{}).wantError(t, http.StatusForbidden, "FORBIDDEN_ROLE")
	presensi.do(http.MethodGet, "/v1/admin/payroll/periods", nil).wantError(t, http.StatusForbidden, "FORBIDDEN_ROLE")
	// Daftar shift dan lokasi dibaca pemegang employee:write; mengubahnya tetap shift:manage.
	presensi.do(http.MethodGet, "/v1/admin/shifts", nil).want(t, http.StatusOK)
	presensi.do(http.MethodGet, "/v1/admin/office-locations", nil).want(t, http.StatusOK)

	// Langkah pool SDM untuk cuti hanya untuk pemegang approval:pool_leave dan role penuh.
	annual := leaveTypeID(t, f.hp, "annual")
	lr := data[leaveRow](t, submitLeave(f.hp, annual.ID, "2026-11-16", "2026-11-16").want(t, http.StatusCreated))
	step1, step2 := approvalID(t, lr.ID, 1), approvalID(t, lr.ID, 2)
	kadiv.do(http.MethodPost, "/v1/approvals/"+step1+"/approve", nil).want(t, http.StatusOK)
	if hasPendingStep(t, staff, step2) {
		t.Fatal("Akuntansi melihat langkah SDM untuk cuti")
	}
	if !hasPendingStep(t, presensi, step2) || !hasPendingStep(t, f.sdm, step2) {
		t.Fatal("Presensi & Cuti dan Kepala SDM harus melihat langkah SDM untuk cuti")
	}
	staff.do(http.MethodGet, "/v1/approvals/"+step2, nil).want(t, http.StatusNotFound)
	staff.do(http.MethodPost, "/v1/approvals/"+step2+"/approve", nil).wantError(t, http.StatusForbidden, "APPROVAL_NOT_YOUR_TURN")
	if rows, _ := notificationsOf(t, staff); hasNotification(rows, "approval_pending", step2) {
		t.Fatal("Akuntansi diberi tahu langkah cuti")
	}
	if rows, _ := notificationsOf(t, presensi); !hasNotification(rows, "approval_pending", step2) {
		t.Fatalf("Presensi & Cuti tidak diberi tahu: %+v", rows)
	}
	presensi.do(http.MethodPost, "/v1/approvals/"+step2+"/approve", nil).want(t, http.StatusOK)

	// Toggle langsung berlaku tanpa masuk ulang.
	path := "/v1/admin/access-roles/" + akuntansi.ID
	admin.do(http.MethodPatch, path, map[string]any{"name": "Akuntansi", "permissions": []string{"employee:read", "attendance:read", "attendance:review"}}).
		want(t, http.StatusOK)
	staff.do(http.MethodGet, "/v1/admin/payroll/periods", nil).wantError(t, http.StatusForbidden, "FORBIDDEN_ROLE")
	staff.do(http.MethodGet, "/v1/admin/attendance/review", nil).want(t, http.StatusOK)
	// Tanpa permissions, toggle tidak diubah.
	admin.do(http.MethodPatch, path, map[string]any{"name": "Akuntansi Umum"}).want(t, http.StatusOK)
	staff.do(http.MethodGet, "/v1/admin/attendance/review", nil).want(t, http.StatusOK)

	// Role penuh terkunci; role yang dipakai tidak bisa dihapus.
	full := accessRoleID(t, "Kepala SDM")
	admin.do(http.MethodPatch, "/v1/admin/access-roles/"+full, map[string]any{"name": "Kepala SDM", "permissions": []string{}}).
		wantError(t, http.StatusConflict, "ROLE_LOCKED")
	admin.do(http.MethodDelete, "/v1/admin/access-roles/"+full, nil).wantError(t, http.StatusConflict, "ROLE_LOCKED")
	admin.do(http.MethodDelete, path, nil).wantError(t, http.StatusConflict, "ROLE_IN_USE")

	// Mengatur role akun: minimal satu, hanya akun SDM; berlaku tanpa masuk ulang.
	rolesPath := "/v1/admin/users/" + staffAcc.userID + "/access-roles"
	admin.do(http.MethodPut, rolesPath, map[string]any{"access_role_ids": []string{}}).want(t, http.StatusBadRequest)
	admin.do(http.MethodPut, rolesPath, map[string]any{"access_role_ids": []string{"bukan-uuid"}}).want(t, http.StatusBadRequest)
	admin.do(http.MethodPut, "/v1/admin/users/"+activeAccount(t, "pejuang", "OPS-GDG").userID+"/access-roles",
		map[string]any{"access_role_ids": []string{akuntansi.ID}}).wantError(t, http.StatusConflict, "ACCOUNT_CHANGE_NOT_ALLOWED")
	admin.do(http.MethodPut, rolesPath, map[string]any{"access_role_ids": []string{accessRoleID(t, "Finance"), akuntansi.ID}}).
		want(t, http.StatusNoContent)
	if got := accessRolesOf(t, staffAcc.userID); !slices.Equal(got, []string{"Finance", "Akuntansi Umum"}) {
		t.Fatalf("role setelah diubah = %v", got)
	}
	staff.do(http.MethodGet, "/v1/admin/payroll/periods", nil).want(t, http.StatusOK)

	// Kembali ke Pejuang mengosongkan role; role yang tidak dipakai lagi bisa dihapus.
	admin.do(http.MethodPut, "/v1/admin/users/"+staffAcc.userID+"/role", map[string]any{"role": "pejuang"}).want(t, http.StatusNoContent)
	if got := accessRolesOf(t, staffAcc.userID); len(got) != 0 {
		t.Fatalf("role Pejuang = %v", got)
	}
	admin.do(http.MethodDelete, path, nil).want(t, http.StatusNoContent)

	for action, want := range map[string]int{"access_role.created": 1, "access_role.updated": 2, "access_role.deleted": 1, "user.access_roles_changed": 3} {
		if n := countAudit(t, action); n != want {
			t.Errorf("audit %s = %d, ingin %d", action, n, want)
		}
	}
}
