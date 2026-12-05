package permission

import (
	"slices"
	"testing"
)

// full adalah akun admin web dengan role penuh (Kepala SDM), setara peran sdm sebelum D81.
var full = SDM(true)

// Tabel ini menyalin matriks MASTER.md §3.2. Bila salah satu berubah, tes gagal
// sehingga dokumen dan kode harus diperbarui bersama.
func TestMatrix(t *testing.T) {
	cases := []struct {
		key                         string
		pejuang, subdiv, kadiv, sdm Scope
	}{
		{ProfileRead, ScopeSelf, ScopeSelf, ScopeSelf, ScopeSelf},
		{OrgRead, ScopeAll, ScopeAll, ScopeAll, ScopeAll},
		{OrgWrite, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{EmployeeRead, ScopeNone, ScopeSubdivision, ScopeDivision, ScopeAll},
		{EmployeeWrite, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{UserManage, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{DeviceReview, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{FaceReset, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{AttendanceClock, ScopeSelf, ScopeSelf, ScopeSelf, ScopeSelf},
		{AttendanceRead, ScopeSelf, ScopeSubdivision, ScopeDivision, ScopeAll},
		{AttendanceReview, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{AttendanceReport, ScopeNone, ScopeNone, ScopeDivision, ScopeAll},
		{LocationManage, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{LeaveRead, ScopeSelf, ScopeSubdivision, ScopeDivision, ScopeAll},
		{ApprovalAct, ScopeNone, ScopeSelf, ScopeSelf, ScopeSelf},
		{ApprovalPoolLeave, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{PayslipRead, ScopeSelf, ScopeSelf, ScopeSelf, ScopeSelf},
		{PayrollManage, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{PayrollFinalize, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{SalaryManage, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{WarningManage, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{AnnouncementRead, ScopeAll, ScopeAll, ScopeAll, ScopeAll},
		{AnnouncementManage, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{DashboardRead, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{AuditRead, ScopeNone, ScopeNone, ScopeNone, ScopeAll},
		{SettingsManage, ScopeNone, ScopeNone, ScopeNone, ScopeNone},
		{AccountManage, ScopeNone, ScopeNone, ScopeNone, ScopeNone},
	}
	for _, c := range cases {
		for name, a := range map[string]Access{RolePejuang: Of(RolePejuang), RoleSubdiv: Of(RoleSubdiv), RoleKadiv: Of(RoleKadiv), "kepala": full} {
			want := map[string]Scope{RolePejuang: c.pejuang, RoleSubdiv: c.subdiv, RoleKadiv: c.kadiv, "kepala": c.sdm}[name]
			if got := ScopeOf(a, c.key); got != want {
				t.Errorf("ScopeOf(%s, %s) = %q, ingin %q", name, c.key, got, want)
			}
		}
	}
}

// Role akses (D81): hanya toggle yang menyala; selebihnya kembali ke scope Pejuang.
func TestAccessRoleToggles(t *testing.T) {
	a := SDM(false, PayrollManage, SalaryManage, EmployeeRead)
	if !Allows(a, PayrollManage) || ScopeOf(a, EmployeeRead) != ScopeAll {
		t.Errorf("toggle yang menyala harus berlaku: %v", Keys(a))
	}
	if Allows(a, EmonevManage) || ScopeOf(a, AttendanceRead) != ScopeSelf || Allows(a, ApprovalAct) {
		t.Errorf("toggle yang mati harus kembali ke scope Pejuang: %v", Keys(a))
	}
	// Key di luar katalog, termasuk akses khusus super admin, tidak pernah berlaku.
	if Allows(SDM(false, SettingsManage, AccountManage, "ngarang:x"), SettingsManage) || Allows(SDM(false, AccountManage), AccountManage) {
		t.Error("akses khusus super admin tidak boleh lewat role akses")
	}
	// Akun admin web tanpa role tidak punya akses admin.
	if Allows(SDM(false), EmployeeRead) {
		t.Error("tanpa role akses tidak boleh punya akses admin")
	}
	// Role penuh = semua isi katalog.
	for _, c := range Catalog {
		if !Allows(full, c.Key) {
			t.Errorf("role penuh tidak punya %s", c.Key)
		}
	}
	// Toggle tidak berarti apa-apa untuk peran lain.
	if Allows(Access{Role: RolePejuang, Full: true, Perms: []string{PayrollManage}}, PayrollManage) {
		t.Error("role akses pada peran pejuang harus diabaikan")
	}
}

func TestCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Catalog {
		if seen[c.Key] {
			t.Errorf("katalog ganda: %s", c.Key)
		}
		seen[c.Key] = true
		if c.Label == "" || c.Group == "" || c.Description == "" {
			t.Errorf("katalog %s belum lengkap", c.Key)
		}
		for _, r := range c.Requires {
			if !InCatalog(r) {
				t.Errorf("%s membutuhkan %s yang tidak ada di katalog", c.Key, r)
			}
		}
	}
	for _, k := range []string{SettingsManage, AccountManage, ProfileRead, AttendanceClock} {
		if InCatalog(k) {
			t.Errorf("%s tidak boleh ada di katalog", k)
		}
	}
	if got := MissingRequirements([]string{PayrollFinalize}); !slices.Equal(got, []string{PayrollManage}) {
		t.Errorf("MissingRequirements = %v", got)
	}
	if got := MissingRequirements([]string{PayrollFinalize, PayrollManage, SalaryManage, EmployeeRead}); len(got) != 0 {
		t.Errorf("syarat lengkap masih kurang: %v", got)
	}
}

func TestSdmKinds(t *testing.T) {
	if got := SdmKinds(full); !slices.Equal(got, []string{"cash_advance", "leave", "transfer"}) {
		t.Errorf("SdmKinds(penuh) = %v", got)
	}
	if got := SdmKinds(SDM(false, ApprovalAct, ApprovalPoolLeave)); !slices.Equal(got, []string{"leave"}) {
		t.Errorf("SdmKinds(cuti) = %v", got)
	}
	for _, a := range []Access{Of(RoleKadiv), Of(RoleSuperadmin), SDM(false, ApprovalAct)} {
		if got := SdmKinds(a); len(got) != 0 {
			t.Errorf("%v tidak memegang pool SDM: %v", a, got)
		}
	}
	if PoolPermission("leave") != ApprovalPoolLeave || PoolPermission("ngarang") != "" {
		t.Error("PoolPermission salah")
	}
}

func TestSuperadminHasAllExceptFinance(t *testing.T) {
	super := Of(RoleSuperadmin)
	for _, key := range Keys(full) {
		finance := key == PayrollManage || key == PayrollFinalize || key == SalaryManage
		pool := PoolPermission("leave") == key || PoolPermission("cash_advance") == key || PoolPermission("transfer") == key
		if Allows(super, key) == (finance || pool) {
			t.Errorf("super admin dan %s: %v", key, Allows(super, key))
		}
	}
	if ScopeOf(super, CashAdvanceRead) != ScopeSelf {
		t.Error("super admin hanya boleh melihat pinjaman sendiri")
	}
	if ManagesSalary(super) || !ManagesSalary(full) || !ManagesSalary(SDM(false, SalaryManage)) || ManagesSalary(SDM(false, PayrollManage)) {
		t.Error("ubar orang lain hanya untuk role dengan salary:manage")
	}
	if !RequiresMFA(RoleSuperadmin, false) || !RequiresMFA(RoleSDM, true) || RequiresMFA(RolePejuang, true) {
		t.Error("MFA wajib untuk SDM dan super admin saja")
	}
	// D60: A2F opsional hanya bisa untuk SDM; super admin tetap wajib.
	if RequiresMFA(RoleSDM, false) || !RequiresMFA(RoleSuperadmin, false) {
		t.Error("A2F opsional hanya untuk akun SDM")
	}
}

func TestDenyByDefault(t *testing.T) {
	if Allows(Of("admin"), DashboardRead) {
		t.Error("role tak dikenal tidak boleh punya akses")
	}
	if Allows(full, "permission:ngarang") {
		t.Error("permission tak dikenal harus ditolak")
	}
	if got := Keys(Of("admin")); len(got) != 0 {
		t.Errorf("Keys role tak dikenal = %v", got)
	}
}

func TestKeysConsistentWithAllows(t *testing.T) {
	for _, a := range []Access{Of(RolePejuang), Of(RoleSubdiv), Of(RoleKadiv), full, SDM(false, PayrollManage), Of(RoleSuperadmin)} {
		for _, key := range Keys(a) {
			if !Allows(a, key) {
				t.Errorf("%v: Keys memuat %s tetapi Allows false", a, key)
			}
		}
	}
}
