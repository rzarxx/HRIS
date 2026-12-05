// Package permission adalah satu-satunya peta role ke permission (MASTER.md §3.2).
// Permission yang tidak tertulis di sini berarti ditolak. Akses akun admin web (peran sdm) berasal dari role
// akses buatan super admin yang disimpan di database; Catalog adalah daftar akses yang boleh dipakai role itu (D81).
package permission

import (
	"slices"
	"sort"
)

type Scope string

const (
	ScopeNone        Scope = ""
	ScopeSelf        Scope = "self"
	ScopeSubdivision Scope = "subdivision"
	ScopeDivision    Scope = "division"
	ScopeAll         Scope = "all"
)

const (
	RolePejuang    = "pejuang"
	RoleSubdiv     = "subdiv"
	RoleKadiv      = "kadiv"
	RoleSDM        = "sdm"
	RoleSuperadmin = "superadmin"
)

// Permission key.
const (
	ProfileRead        = "profile:read"
	ProfileUpdate      = "profile:update"
	OrgRead            = "org:read"
	OrgWrite           = "org:write"
	EmployeeRead       = "employee:read"
	EmployeeWrite      = "employee:write"
	UserManage         = "user:manage"
	UserReset          = "user:reset"
	DeviceRegister     = "device:register"
	DeviceReview       = "device:review"
	FaceEnroll         = "face:enroll"
	FaceReset          = "face:reset"
	AttendanceClock    = "attendance:clock"
	AttendanceRead     = "attendance:read"
	AttendanceReview   = "attendance:review"
	AttendanceReport   = "attendance:report"
	LocationManage     = "location:manage"
	ShiftManage        = "shift:manage"
	LeaveCreate        = "leave:create"
	CashAdvanceCreate  = "cash_advance:create"
	TransferCreate     = "transfer:create"
	LeaveRead          = "leave:read"
	CashAdvanceRead    = "cash_advance:read"
	TransferRead       = "transfer:read"
	ApprovalAct        = "approval:act"
	PayslipRead        = "payslip:read"
	PayrollManage      = "payroll:manage"
	PayrollFinalize    = "payroll:finalize"
	WarningRead        = "warning:read"
	WarningManage      = "warning:manage"
	AnnouncementRead   = "announcement:read"
	AnnouncementManage = "announcement:manage"
	// Memutus langkah pool "Tim SDM" per jenis pengajuan (D81).
	ApprovalPoolLeave       = "approval:pool_leave"
	ApprovalPoolCashAdvance = "approval:pool_cash_advance"
	ApprovalPoolTransfer    = "approval:pool_transfer"
	// Melihat dan mengubah ubar orang lain (D34): bagian Finance (D81).
	SalaryManage = "salary:manage"
	// E-monev 360 derajat (D80).
	EmonevRespond      = "emonev:respond"
	EmonevResultRead   = "emonev:result_read"
	EmonevManage       = "emonev:manage"
	DashboardRead      = "dashboard:read"
	ApprovalFlowManage = "approval_flow:manage"
	AuditRead          = "audit:read"
	// Pengaturan aplikasi (footer, SMTP): hanya super admin.
	SettingsManage = "settings:manage"
	// Peran SDM dan A2F wajib per akun (D60): hanya super admin.
	AccountManage = "account:manage"
)

// RequiresMFA menjawab apakah akun wajib memakai MFA (§5.2, D25, D60). Super admin selalu wajib;
// SDM wajib kecuali super admin menjadikannya opsional untuk akun itu (accountRequired false).
func RequiresMFA(role string, accountRequired bool) bool {
	return role == RoleSuperadmin || (role == RoleSDM && accountRequired)
}

// ManagesSalary menjawab siapa yang boleh melihat dan mengubah ubar orang lain (D34, D81).
func ManagesSalary(a Access) bool { return Allows(a, SalaryManage) }

// Access adalah identitas yang dinilai permission: peran, dan untuk akun admin web (peran sdm) gabungan
// toggle role aksesnya. Full berarti memegang role penuh (Kepala SDM): semua isi Catalog.
type Access struct {
	Role  string
	Full  bool
	Perms []string
}

// Of membentuk Access peran tanpa role akses.
func Of(role string) Access { return Access{Role: role} }

// SDM membentuk Access akun admin web dari toggle role aksesnya.
func SDM(full bool, perms ...string) Access { return Access{Role: RoleSDM, Full: full, Perms: perms} }

// CatalogItem adalah satu akses yang bisa dinyalakan per role akses (D81).
type CatalogItem struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Group       string   `json:"group"`
	Requires    []string `json:"requires"`
	scope       Scope
}

func item(key, group, label, description string, requires ...string) CatalogItem {
	if requires == nil {
		requires = []string{}
	}
	return CatalogItem{Key: key, Group: group, Label: label, Description: description, Requires: requires, scope: ScopeAll}
}

// Catalog adalah semua akses yang bisa diberikan ke role akses, dalam urutan tampil. Akses khusus super admin
// (settings:manage, account:manage) sengaja tidak ada di sini.
var Catalog = func() []CatalogItem {
	approval := item(ApprovalAct, "Pengajuan", "Kotak persetujuan", "Membuka kotak persetujuan dan memutus langkah yang menjadi bagiannya")
	approval.scope = ScopeSelf
	return []CatalogItem{
		item(DashboardRead, "Umum", "Dasbor", "Ringkasan organisasi di halaman depan"),
		item(AnnouncementManage, "Umum", "Kelola pengumuman", "Membuat, mengubah, dan menghapus pengumuman"),
		item(AuditRead, "Umum", "Log audit", "Membaca catatan aktivitas"),
		item(OrgWrite, "Data & akun", "Struktur organisasi", "Mengubah cabang, divisi, dan subdiv", EmployeeRead),
		item(EmployeeRead, "Data & akun", "Lihat data Pejuang", "Melihat data semua Pejuang"),
		item(EmployeeWrite, "Data & akun", "Ubah data Pejuang", "Menambah, mengubah, menonaktifkan Pejuang, dan menetapkan lokasi serta shift-nya", EmployeeRead),
		item(UserManage, "Data & akun", "Kunci akun", "Mengunci, membuka kunci, dan mencabut sesi akun", EmployeeRead),
		item(UserReset, "Data & akun", "Reset kata sandi", "Mengembalikan akun ke kata sandi awal", EmployeeRead),
		item(DeviceReview, "Data & akun", "Perangkat", "Menyetujui dan mencabut perangkat Pejuang"),
		item(FaceReset, "Data & akun", "Reset wajah", "Menghapus data wajah dan memberi izin daftar wajah jarak jauh", EmployeeRead),
		item(AttendanceRead, "Presensi", "Lihat presensi", "Melihat presensi semua Pejuang"),
		item(AttendanceReview, "Presensi", "Tinjau presensi", "Meninjau presensi yang ditandai", AttendanceRead),
		item(AttendanceReport, "Presensi", "Laporan presensi", "Membuka dan mengunduh laporan presensi", AttendanceRead),
		item(LocationManage, "Presensi", "Lokasi kantor", "Mengelola lokasi kantor dan radiusnya"),
		item(ShiftManage, "Presensi", "Shift dan hari libur", "Mengelola shift dan hari libur"),
		approval,
		item(ApprovalFlowManage, "Pengajuan", "Alur persetujuan", "Mengatur langkah persetujuan dan jenis cuti"),
		item(LeaveRead, "Pengajuan", "Lihat cuti dan izin", "Melihat pengajuan cuti dan izin semua Pejuang"),
		item(ApprovalPoolLeave, "Pengajuan", "Putuskan cuti dan izin", "Memutus langkah \"Tim SDM\" untuk cuti, izin, sakit, dan WFA", ApprovalAct),
		item(TransferRead, "Pengajuan", "Lihat mutasi", "Melihat pengajuan mutasi semua Pejuang"),
		item(ApprovalPoolTransfer, "Pengajuan", "Putuskan mutasi", "Memutus langkah \"Tim SDM\" untuk mutasi", ApprovalAct),
		item(CashAdvanceRead, "Keuangan", "Lihat kasbon", "Melihat kasbon dan pinjaman semua Pejuang"),
		item(ApprovalPoolCashAdvance, "Keuangan", "Putuskan kasbon", "Memutus langkah \"Tim SDM\" untuk kasbon", ApprovalAct),
		item(SalaryManage, "Keuangan", "Ubar Pejuang", "Melihat dan mengubah ubar pokok Pejuang lain", EmployeeRead),
		item(PayrollManage, "Keuangan", "Payroll", "Membuat periode ubar, menghitung, dan mengajukannya", SalaryManage),
		item(PayrollFinalize, "Keuangan", "Finalisasi payroll", "Memeriksa dan memfinalisasi periode ubar buatan orang lain", PayrollManage),
		item(EmonevManage, "Pembinaan", "E-monev", "Membuat, membuka, menutup e-monev, dan melihat hasilnya"),
		item(WarningManage, "Pembinaan", "Surat peringatan", "Menerbitkan dan mencabut surat peringatan", EmployeeRead),
	}
}()

var catalogIndex = func() map[string]CatalogItem {
	m := make(map[string]CatalogItem, len(Catalog))
	for _, c := range Catalog {
		m[c.Key] = c
	}
	return m
}()

// InCatalog menjawab apakah key bisa diberikan ke role akses.
func InCatalog(key string) bool { _, ok := catalogIndex[key]; return ok }

// MissingRequirements mengembalikan akses yang wajib ikut menyala tetapi tidak ada di keys, terurut.
func MissingRequirements(keys []string) []string {
	missing := map[string]bool{}
	for _, k := range keys {
		for _, r := range catalogIndex[k].Requires {
			if !slices.Contains(keys, r) {
				missing[r] = true
			}
		}
	}
	out := make([]string, 0, len(missing))
	for k := range missing {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// poolKinds memetakan jenis pengajuan ke izin memutus langkah pool "Tim SDM" (D81).
var poolKinds = map[string]string{
	"leave":        ApprovalPoolLeave,
	"cash_advance": ApprovalPoolCashAdvance,
	"transfer":     ApprovalPoolTransfer,
}

// PoolPermission mengembalikan izin memutus langkah pool SDM untuk jenis pengajuan; kosong bila tidak dikenal.
func PoolPermission(kind string) string { return poolKinds[kind] }

// SdmKinds mengembalikan jenis pengajuan yang langkah pool SDM-nya boleh diputus akses ini, terurut.
func SdmKinds(a Access) []string {
	out := []string{}
	for kind, key := range poolKinds {
		if Allows(a, key) {
			out = append(out, kind)
		}
	}
	sort.Strings(out)
	return out
}

// Permission yang dimiliki semua role, dengan scope-nya.
var base = map[string]Scope{
	ProfileRead:       ScopeSelf,
	ProfileUpdate:     ScopeSelf,
	OrgRead:           ScopeAll,
	DeviceRegister:    ScopeSelf,
	FaceEnroll:        ScopeSelf,
	AttendanceClock:   ScopeSelf,
	AttendanceRead:    ScopeSelf,
	LeaveCreate:       ScopeSelf,
	CashAdvanceCreate: ScopeSelf,
	TransferCreate:    ScopeSelf,
	LeaveRead:         ScopeSelf,
	CashAdvanceRead:   ScopeSelf,
	TransferRead:      ScopeSelf,
	PayslipRead:       ScopeSelf,
	WarningRead:       ScopeSelf,
	AnnouncementRead:  ScopeAll,
	EmonevRespond:     ScopeSelf,
	EmonevResultRead:  ScopeSelf,
}

// Tambahan per role; menimpa scope dari base.
var extra = map[string]map[string]Scope{
	RolePejuang: {},
	// Role tertinggi: semua akses kecuali keuangan (D34). Tidak ada payroll dan pinjaman orang
	// lain, dan ubar orang lain tidak pernah tampil atau bisa diubah (lihat ManagesSalary).
	RoleSuperadmin: {
		OrgWrite:           ScopeAll,
		EmployeeRead:       ScopeAll,
		EmployeeWrite:      ScopeAll,
		UserManage:         ScopeAll,
		UserReset:          ScopeAll,
		DeviceReview:       ScopeAll,
		FaceReset:          ScopeAll,
		AttendanceRead:     ScopeAll,
		AttendanceReview:   ScopeAll,
		AttendanceReport:   ScopeAll,
		LocationManage:     ScopeAll,
		ShiftManage:        ScopeAll,
		LeaveRead:          ScopeAll,
		TransferRead:       ScopeAll,
		ApprovalAct:        ScopeSelf,
		WarningManage:      ScopeAll,
		AnnouncementManage: ScopeAll,
		DashboardRead:      ScopeAll,
		ApprovalFlowManage: ScopeAll,
		AuditRead:          ScopeAll,
		SettingsManage:     ScopeAll,
		AccountManage:      ScopeAll,
		EmonevManage:       ScopeAll,
	},
	RoleSubdiv: {
		EmployeeRead:    ScopeSubdivision,
		AttendanceRead:  ScopeSubdivision,
		LeaveRead:       ScopeSubdivision,
		CashAdvanceRead: ScopeSubdivision,
		TransferRead:    ScopeSubdivision,
		ApprovalAct:     ScopeSelf, // hanya langkah miliknya
	},
	RoleKadiv: {
		EmployeeRead:     ScopeDivision,
		AttendanceRead:   ScopeDivision,
		AttendanceReport: ScopeDivision,
		LeaveRead:        ScopeDivision,
		CashAdvanceRead:  ScopeDivision,
		TransferRead:     ScopeDivision,
		ApprovalAct:      ScopeSelf,
	},
}

// sdmPerms adalah tambahan permission akun admin web: semua isi Catalog bila Full, selain itu toggle yang
// menyala di role-role aksesnya. Key di luar Catalog diabaikan.
func sdmPerms(a Access) map[string]Scope {
	out := map[string]Scope{}
	for _, c := range Catalog {
		if a.Full || slices.Contains(a.Perms, c.Key) {
			out[c.Key] = c.scope
		}
	}
	return out
}

// perms mengembalikan tambahan permission akses ini di atas base; ok false untuk peran tak dikenal.
func perms(a Access) (map[string]Scope, bool) {
	if a.Role == RoleSDM {
		return sdmPerms(a), true
	}
	p, ok := extra[a.Role]
	return p, ok
}

// ScopeOf mengembalikan scope akses untuk key; ScopeNone berarti tidak punya akses.
func ScopeOf(a Access, key string) Scope {
	perms, ok := perms(a)
	if !ok {
		return ScopeNone // role tak dikenal ditolak
	}
	if s, ok := perms[key]; ok {
		return s
	}
	return base[key]
}

// Allows menjawab apakah akses memiliki key.
func Allows(a Access, key string) bool { return ScopeOf(a, key) != ScopeNone }

// Keys mengembalikan daftar permission akses untuk GET /v1/me, terurut.
func Keys(a Access) []string {
	perms, ok := perms(a)
	if !ok {
		return []string{}
	}
	keys := make([]string, 0, len(base)+len(perms))
	for k := range base {
		if _, overridden := perms[k]; !overridden {
			keys = append(keys, k)
		}
	}
	for k := range perms {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
