// Package server merakit router. Setiap route /v1 terdaftar di tabel routes beserta
// permission-nya; route tanpa permission eksplisit hanya boleh bertanda Public/AnyUser.
package server

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/rzarxx/HRIS/backend/internal/accessrole"
	"github.com/rzarxx/HRIS/backend/internal/announcement"
	"github.com/rzarxx/HRIS/backend/internal/approval"
	"github.com/rzarxx/HRIS/backend/internal/attendance"
	"github.com/rzarxx/HRIS/backend/internal/auth"
	"github.com/rzarxx/HRIS/backend/internal/dashboard"
	"github.com/rzarxx/HRIS/backend/internal/device"
	"github.com/rzarxx/HRIS/backend/internal/emonev"
	"github.com/rzarxx/HRIS/backend/internal/employee"
	"github.com/rzarxx/HRIS/backend/internal/leave"
	"github.com/rzarxx/HRIS/backend/internal/location"
	"github.com/rzarxx/HRIS/backend/internal/mail"
	"github.com/rzarxx/HRIS/backend/internal/org"
	"github.com/rzarxx/HRIS/backend/internal/payroll"
	"github.com/rzarxx/HRIS/backend/internal/permission"
	"github.com/rzarxx/HRIS/backend/internal/platform/httpx"
	"github.com/rzarxx/HRIS/backend/internal/report"
	"github.com/rzarxx/HRIS/backend/internal/settings"
	"github.com/rzarxx/HRIS/backend/internal/shift"
	"github.com/rzarxx/HRIS/backend/internal/storageadmin"
)

// Deps adalah handler tiap modul.
type Deps struct {
	Auth         *auth.Handler
	Org          *org.Handler
	Employee     *employee.Handler
	Announcement *announcement.Handler
	Settings     *settings.Handler
	Storage      *storageadmin.Handler
	Mail         *mail.Handler
	Dashboard    *dashboard.Handler
	Report       *report.Handler
	Location     *location.Handler
	Device       *device.Handler
	Attendance   *attendance.Handler
	Shift        *shift.Handler
	Approval     *approval.Handler
	Leave        *leave.Handler
	Payroll      *payroll.Handler
	Emonev       *emonev.Handler
	AccessRole   *accessrole.Handler
	Signer       *auth.TokenSigner
	SessionCheck auth.SessionChecker
	Limiter      auth.Limiter
	Ready        func(context.Context) error
	// MinAppCode adalah versi minimum aplikasi Android (D63); nil berarti tidak diperiksa.
	MinAppCode func(context.Context) int
	Options    Options
}

// Access menyatakan siapa yang boleh memanggil route.
type Access int

const (
	Public  Access = iota // tanpa login
	AnyUser               // login saja, data milik sendiri
	Guarded               // login + permission
)

// Route adalah satu baris tabel endpoint.
type Route struct {
	Method      string
	Path        string
	Access      Access
	Permissions []string
	Handler     httpx.Handler
}

func routes(d Deps) []Route {
	guarded := func(method, path string, h httpx.Handler, perms ...string) Route {
		return Route{Method: method, Path: path, Access: Guarded, Permissions: perms, Handler: h}
	}
	return []Route{
		{http.MethodPost, "/v1/auth/web/login", Public, nil, d.Auth.Login},
		{http.MethodPost, "/v1/auth/web/refresh", Public, nil, d.Auth.Refresh},
		{http.MethodPost, "/v1/auth/web/mfa/verify", Public, nil, d.Auth.MFAVerify},
		{http.MethodPost, "/v1/auth/mobile/login", Public, nil, d.Auth.MobileLogin},
		{http.MethodPost, "/v1/auth/mobile/refresh", Public, nil, d.Auth.MobileRefresh},
		// Lupa kata sandi lewat email (D30): selalu 202 dan dibatasi per akun dan per IP.
		{http.MethodPost, "/v1/auth/password/forgot", Public, nil, d.Auth.ForgotPassword},
		{http.MethodPost, "/v1/auth/password/reset", Public, nil, d.Auth.ResetPassword},
		{http.MethodPost, "/v1/auth/password/reset-code", Public, nil, d.Auth.ResetPasswordWithCode},
		{http.MethodPost, "/v1/auth/password/face-challenge", Public, nil, d.Attendance.PasswordFaceChallenge},
		{http.MethodPost, "/v1/auth/password/face-reset", Public, nil, d.Attendance.PasswordFaceReset},
		// Konfirmasi ganti email (D59): tautan bisa dibuka di perangkat mana pun, tanpa login.
		{http.MethodPost, "/v1/auth/email/confirm", Public, nil, d.Auth.ConfirmEmail},
		// Footer dan merek tampil di layar masuk web dan aplikasi, sebelum login.
		{http.MethodGet, "/v1/branding", Public, nil, d.Settings.Branding},
		// Versi aplikasi terbaru dan minimum (D63): dibaca aplikasi saat dibuka, termasuk versi lama.
		{http.MethodGet, "/v1/app/version", Public, nil, d.Settings.AppVersion},
		{http.MethodPost, "/v1/auth/logout", AnyUser, nil, d.Auth.Logout},
		{http.MethodPost, "/v1/auth/password/change", AnyUser, nil, d.Auth.ChangePassword},
		{http.MethodGet, "/v1/auth/sessions", AnyUser, nil, d.Auth.ListSessions},
		{http.MethodDelete, "/v1/auth/sessions/{session_id}", AnyUser, nil, d.Auth.RevokeSession},
		{http.MethodPost, "/v1/auth/mfa/setup", AnyUser, nil, d.Auth.MFASetup},
		{http.MethodPost, "/v1/auth/mfa/enable", AnyUser, nil, d.Auth.MFAEnable},
		// Tetap terbuka saat sandi/MFA belum dipenuhi agar web tahu apa yang harus dilakukan.
		{http.MethodGet, "/v1/me", AnyUser, nil, d.Auth.GetMe},
		// Notifikasi di aplikasi milik sendiri (D68).
		{http.MethodGet, "/v1/notifications", AnyUser, nil, d.Payroll.Notifications},
		{http.MethodPost, "/v1/notifications/{id}/read", AnyUser, nil, d.Payroll.ReadNotification},
		{http.MethodPost, "/v1/notifications/read-all", AnyUser, nil, d.Payroll.ReadAllNotifications},
		// Slip ubar sendiri, hanya periode final atau dibayar (D68).
		guarded(http.MethodGet, "/v1/payslips", d.Payroll.MyPayslips, permission.PayslipRead),
		guarded(http.MethodGet, "/v1/payslips/{id}", d.Payroll.MyPayslip, permission.PayslipRead),
		guarded(http.MethodGet, "/v1/payslips/{id}/pdf", d.Payroll.MyPayslipPDF, permission.PayslipRead),
		// E-monev 360 derajat (D80): satu-satunya fitur aplikasi yang terbuka saat e-monev wajib diisi.
		guarded(http.MethodGet, "/v1/emonev/current", d.Emonev.Current, permission.EmonevRespond),
		guarded(http.MethodPost, "/v1/emonev/current/submit", d.Emonev.Submit, permission.EmonevRespond),
		guarded(http.MethodGet, "/v1/emonev/results", d.Emonev.MyResults, permission.EmonevResultRead),
		guarded(http.MethodPatch, "/v1/me", d.Employee.UpdateMe, permission.ProfileUpdate),
		guarded(http.MethodDelete, "/v1/me/email-change", d.Auth.CancelEmailChange, permission.ProfileUpdate),
		guarded(http.MethodGet, "/v1/me/children", d.Employee.MyChildren, permission.ProfileRead),
		guarded(http.MethodPut, "/v1/me/photo", d.Employee.SetMyPhoto, permission.ProfileUpdate),
		guarded(http.MethodDelete, "/v1/me/photo", d.Employee.DeleteMyPhoto, permission.ProfileUpdate),
		guarded(http.MethodGet, "/v1/employees/{id}/photo", d.Employee.Photo, permission.ProfileRead),

		guarded(http.MethodPost, "/v1/admin/users/{user_id}/reset-password", d.Auth.AdminResetPassword, permission.UserReset),
		guarded(http.MethodPost, "/v1/admin/users/{user_id}/lock", d.Auth.AdminLock, permission.UserManage),
		guarded(http.MethodPost, "/v1/admin/users/{user_id}/unlock", d.Auth.AdminUnlock, permission.UserManage),
		guarded(http.MethodPost, "/v1/admin/users/{user_id}/revoke-sessions", d.Auth.AdminRevokeSessions, permission.UserManage),
		// Peran SDM dan A2F wajib per akun, hanya super admin (D60).
		guarded(http.MethodPut, "/v1/admin/users/{user_id}/role", d.Auth.AdminSetRole, permission.AccountManage),
		guarded(http.MethodPut, "/v1/admin/users/{user_id}/access-roles", d.Auth.AdminSetAccessRoles, permission.AccountManage),
		// Role akses buatan super admin (D81).
		guarded(http.MethodGet, "/v1/admin/access-roles", d.AccessRole.List, permission.AccountManage),
		guarded(http.MethodPost, "/v1/admin/access-roles", d.AccessRole.Create, permission.AccountManage),
		guarded(http.MethodGet, "/v1/admin/access-roles/catalog", d.AccessRole.Catalog, permission.AccountManage),
		guarded(http.MethodPatch, "/v1/admin/access-roles/{id}", d.AccessRole.Update, permission.AccountManage),
		guarded(http.MethodDelete, "/v1/admin/access-roles/{id}", d.AccessRole.Delete, permission.AccountManage),
		guarded(http.MethodPut, "/v1/admin/users/{user_id}/mfa-policy", d.Auth.AdminSetMFAPolicy, permission.AccountManage),
		// Reset A2F akun SDM atau super admin lain, misalnya HP authenticator hilang (D71).
		guarded(http.MethodDelete, "/v1/admin/users/{user_id}/mfa", d.Auth.AdminResetMFA, permission.AccountManage),

		guarded(http.MethodGet, "/v1/admin/branches", d.Org.ListBranches, permission.OrgWrite),
		guarded(http.MethodPost, "/v1/admin/branches", d.Org.CreateBranch, permission.OrgWrite),
		guarded(http.MethodPatch, "/v1/admin/branches/{id}", d.Org.UpdateBranch, permission.OrgWrite),
		guarded(http.MethodDelete, "/v1/admin/branches/{id}", d.Org.DeleteBranch, permission.OrgWrite),

		guarded(http.MethodGet, "/v1/admin/divisions", d.Org.ListDivisions, permission.OrgWrite),
		guarded(http.MethodPost, "/v1/admin/divisions", d.Org.CreateDivision, permission.OrgWrite),
		guarded(http.MethodPatch, "/v1/admin/divisions/{id}", d.Org.UpdateDivision, permission.OrgWrite),
		guarded(http.MethodDelete, "/v1/admin/divisions/{id}", d.Org.DeleteDivision, permission.OrgWrite),

		guarded(http.MethodGet, "/v1/admin/subdivisions", d.Org.ListSubdivisions, permission.OrgWrite),
		guarded(http.MethodPost, "/v1/admin/subdivisions", d.Org.CreateSubdivision, permission.OrgWrite),
		guarded(http.MethodPatch, "/v1/admin/subdivisions/{id}", d.Org.UpdateSubdivision, permission.OrgWrite),
		guarded(http.MethodDelete, "/v1/admin/subdivisions/{id}", d.Org.DeleteSubdivision, permission.OrgWrite),

		guarded(http.MethodGet, "/v1/admin/employees", d.Employee.List, permission.EmployeeRead),
		guarded(http.MethodPost, "/v1/admin/employees", d.Employee.Create, permission.EmployeeWrite),
		guarded(http.MethodGet, "/v1/admin/employees/import-template", d.Employee.ImportTemplate, permission.EmployeeWrite),
		guarded(http.MethodPost, "/v1/admin/employees/import", d.Employee.Import, permission.EmployeeWrite),
		guarded(http.MethodGet, "/v1/admin/employees/{id}", d.Employee.Get, permission.EmployeeRead),
		guarded(http.MethodPatch, "/v1/admin/employees/{id}", d.Employee.Update, permission.EmployeeWrite),
		guarded(http.MethodPost, "/v1/admin/employees/{id}/deactivate", d.Employee.Deactivate, permission.EmployeeWrite),

		guarded(http.MethodGet, "/v1/admin/employees/{id}/locations", d.Location.ForEmployee, permission.EmployeeWrite),
		guarded(http.MethodPut, "/v1/admin/employees/{id}/locations", d.Location.SetForEmployee, permission.EmployeeWrite),

		guarded(http.MethodGet, "/v1/admin/employees/{id}/work-arrangements", d.Attendance.ListArrangements, permission.EmployeeWrite),
		guarded(http.MethodPost, "/v1/admin/employees/{id}/work-arrangements", d.Attendance.CreateArrangement, permission.EmployeeWrite),
		guarded(http.MethodDelete, "/v1/admin/employees/{id}/work-arrangements/{arrangement_id}", d.Attendance.DeleteArrangement, permission.EmployeeWrite),
		guarded(http.MethodPost, "/v1/admin/work-arrangements/bulk", d.Attendance.CreateArrangementsBulk, permission.EmployeeWrite),

		guarded(http.MethodPost, "/v1/attendance/challenge", d.Attendance.Challenge, permission.AttendanceClock),
		guarded(http.MethodPost, "/v1/attendance/clock-in", d.Attendance.ClockIn, permission.AttendanceClock),
		guarded(http.MethodPost, "/v1/attendance/clock-out", d.Attendance.ClockOut, permission.AttendanceClock),
		guarded(http.MethodGet, "/v1/attendance", d.Attendance.Mine, permission.AttendanceRead),
		guarded(http.MethodPost, "/v1/face/enroll", d.Attendance.Enroll, permission.FaceEnroll),
		guarded(http.MethodGet, "/v1/face/status", d.Attendance.FaceStatus, permission.FaceEnroll),
		guarded(http.MethodPost, "/v1/consents", d.Attendance.Consent, permission.FaceEnroll),
		guarded(http.MethodPost, "/v1/admin/employees/{id}/face/reset", d.Attendance.ResetFace, permission.FaceReset),
		guarded(http.MethodGet, "/v1/admin/employees/{id}/face/remote-permission", d.Attendance.RemoteFacePermission, permission.FaceReset),
		guarded(http.MethodPut, "/v1/admin/employees/{id}/face/remote-permission", d.Attendance.RemoteFacePermission, permission.FaceReset),
		guarded(http.MethodDelete, "/v1/admin/employees/{id}/face/remote-permission", d.Attendance.RemoteFacePermission, permission.FaceReset),
		guarded(http.MethodGet, "/v1/admin/attendance/monitor", d.Attendance.Monitor, permission.AttendanceReview),
		guarded(http.MethodGet, "/v1/admin/attendance/review", d.Attendance.ReviewQueue, permission.AttendanceReview),
		guarded(http.MethodGet, "/v1/admin/attendance/{id}/selfie/{purpose}", d.Attendance.ReviewSelfie, permission.AttendanceReview),
		guarded(http.MethodGet, "/v1/admin/attendance/attempts", d.Attendance.Attempts, permission.AttendanceReview),
		guarded(http.MethodPost, "/v1/admin/attendance/{id}/resolve", d.Attendance.Resolve, permission.AttendanceReview),
		// Pulang otomatis yang dicek SDM: sesuai, ganti jam pulang, atau tidak hadir (D69).
		guarded(http.MethodGet, "/v1/admin/attendance/auto-clock-outs", d.Attendance.AutoClockOuts, permission.AttendanceReview),
		guarded(http.MethodPost, "/v1/admin/attendance/{id}/adjust", d.Attendance.Adjust, permission.AttendanceReview),

		guarded(http.MethodPost, "/v1/devices/register", d.Device.Register, permission.DeviceRegister),
		guarded(http.MethodGet, "/v1/devices/me", d.Device.Mine, permission.DeviceRegister),
		guarded(http.MethodPost, "/v1/devices/me/verify-face", d.Attendance.VerifyDevice, permission.DeviceRegister),
		guarded(http.MethodGet, "/v1/admin/devices", d.Device.List, permission.DeviceReview),
		guarded(http.MethodPost, "/v1/admin/devices/{id}/approve", d.Device.Approve, permission.DeviceReview),
		guarded(http.MethodPost, "/v1/admin/devices/{id}/revoke", d.Device.Revoke, permission.DeviceReview),
		guarded(http.MethodPost, "/v1/admin/devices/{id}/tier", d.Device.SetTier, permission.DeviceReview),

		// Daftar dibaca semua bagian SDM untuk menetapkan lokasi dan shift Pejuang; mengubahnya tetap
		// khusus Presensi & Cuti (D81).
		guarded(http.MethodGet, "/v1/admin/office-locations", d.Location.List, permission.EmployeeWrite),
		guarded(http.MethodPost, "/v1/admin/office-locations", d.Location.Create, permission.LocationManage),
		guarded(http.MethodPatch, "/v1/admin/office-locations/{id}", d.Location.Update, permission.LocationManage),
		guarded(http.MethodDelete, "/v1/admin/office-locations/{id}", d.Location.Delete, permission.LocationManage),

		guarded(http.MethodGet, "/v1/admin/shifts", d.Shift.List, permission.EmployeeWrite),
		guarded(http.MethodPost, "/v1/admin/shifts", d.Shift.Create, permission.ShiftManage),
		guarded(http.MethodPatch, "/v1/admin/shifts/{id}", d.Shift.Update, permission.ShiftManage),
		guarded(http.MethodDelete, "/v1/admin/shifts/{id}", d.Shift.Delete, permission.ShiftManage),
		guarded(http.MethodGet, "/v1/admin/holidays", d.Shift.ListHolidays, permission.ShiftManage),
		guarded(http.MethodPost, "/v1/admin/holidays", d.Shift.CreateHoliday, permission.ShiftManage),
		guarded(http.MethodDelete, "/v1/admin/holidays/{date}", d.Shift.DeleteHoliday, permission.ShiftManage),

		guarded(http.MethodGet, "/v1/admin/announcements", d.Announcement.List, permission.AnnouncementManage),
		guarded(http.MethodPost, "/v1/admin/announcements", d.Announcement.Create, permission.AnnouncementManage),
		guarded(http.MethodGet, "/v1/admin/announcements/{id}", d.Announcement.Get, permission.AnnouncementManage),
		guarded(http.MethodPatch, "/v1/admin/announcements/{id}", d.Announcement.Update, permission.AnnouncementManage),
		guarded(http.MethodDelete, "/v1/admin/announcements/{id}", d.Announcement.Delete, permission.AnnouncementManage),
		guarded(http.MethodGet, "/v1/admin/announcements/{id}/reads", d.Announcement.Readers, permission.AnnouncementManage),
		guarded(http.MethodPost, "/v1/admin/announcements/{id}/attachments", d.Announcement.AddAttachment, permission.AnnouncementManage),
		guarded(http.MethodDelete, "/v1/admin/announcements/{id}/attachments/{attachment_id}", d.Announcement.DeleteAttachment, permission.AnnouncementManage),
		guarded(http.MethodGet, "/v1/announcements/active", d.Announcement.Active, permission.AnnouncementRead),
		guarded(http.MethodPost, "/v1/announcements/{id}/open", d.Announcement.Open, permission.AnnouncementRead),
		guarded(http.MethodPost, "/v1/announcements/{id}/read", d.Announcement.Read, permission.AnnouncementRead),
		guarded(http.MethodGet, "/v1/announcements/{id}/attachments/{attachment_id}", d.Announcement.Attachment, permission.AnnouncementRead),

		guarded(http.MethodGet, "/v1/admin/settings/footer", d.Settings.Branding, permission.SettingsManage),
		guarded(http.MethodPut, "/v1/admin/settings/footer", d.Settings.SetFooter, permission.SettingsManage),
		guarded(http.MethodGet, "/v1/admin/settings/app-version", d.Settings.AppVersion, permission.SettingsManage),
		guarded(http.MethodPut, "/v1/admin/settings/app-version", d.Settings.SetAppVersion, permission.SettingsManage),
		guarded(http.MethodGet, "/v1/admin/settings/smtp", d.Mail.Settings, permission.SettingsManage),
		guarded(http.MethodPut, "/v1/admin/settings/smtp", d.Mail.Save, permission.SettingsManage),
		guarded(http.MethodDelete, "/v1/admin/settings/smtp", d.Mail.Disable, permission.SettingsManage),
		guarded(http.MethodGet, "/v1/admin/settings/storage", d.Storage.Settings, permission.SettingsManage),
		guarded(http.MethodPut, "/v1/admin/settings/storage", d.Storage.Save, permission.SettingsManage),
		guarded(http.MethodPost, "/v1/admin/settings/storage/sync", d.Storage.Sync, permission.SettingsManage),

		guarded(http.MethodGet, "/v1/admin/dashboard/summary", d.Dashboard.Summary, permission.DashboardRead),
		guarded(http.MethodGet, "/v1/admin/dashboard/org-chart", d.Dashboard.OrgChart, permission.DashboardRead),

		guarded(http.MethodGet, "/v1/leave-types", d.Leave.Types, permission.LeaveCreate),
		guarded(http.MethodPost, "/v1/leaves", d.Leave.Create, permission.LeaveCreate),
		guarded(http.MethodGet, "/v1/leaves", d.Leave.Mine, permission.LeaveRead),
		guarded(http.MethodGet, "/v1/leaves/{id}", d.Leave.Get, permission.LeaveRead),
		guarded(http.MethodPost, "/v1/leaves/{id}/cancel", d.Leave.Cancel, permission.LeaveCreate),
		guarded(http.MethodGet, "/v1/admin/leaves", d.Leave.AdminList, permission.LeaveRead),
		guarded(http.MethodGet, "/v1/admin/leave-types", d.Leave.AdminTypes, permission.ApprovalFlowManage),
		guarded(http.MethodPost, "/v1/admin/leave-types", d.Leave.CreateType, permission.ApprovalFlowManage),
		guarded(http.MethodPatch, "/v1/admin/leave-types/{id}", d.Leave.UpdateType, permission.ApprovalFlowManage),

		guarded(http.MethodGet, "/v1/approvals/pending", d.Approval.Pending, permission.ApprovalAct),
		guarded(http.MethodGet, "/v1/approvals/{id}", d.Approval.Get, permission.ApprovalAct),
		guarded(http.MethodPost, "/v1/approvals/{id}/approve", d.Approval.Approve, permission.ApprovalAct),
		guarded(http.MethodPost, "/v1/approvals/{id}/reject", d.Approval.Reject, permission.ApprovalAct),
		guarded(http.MethodGet, "/v1/admin/approval-flows/{request_type}", d.Approval.Flow, permission.ApprovalFlowManage),
		guarded(http.MethodPut, "/v1/admin/approval-flows/{request_type}", d.Approval.SetFlow, permission.ApprovalFlowManage),

		guarded(http.MethodGet, "/v1/admin/reports/attendance", d.Report.Attendance, permission.AttendanceReport),
		guarded(http.MethodGet, "/v1/admin/reports/attendance/export", d.Report.AttendanceExport, permission.AttendanceReport),

		// Komponen ubar dan setelan payroll (D66): khusus SDM, diaudit payroll.rules_changed.
		guarded(http.MethodGet, "/v1/admin/payroll/components", d.Payroll.ListComponents, permission.PayrollManage),
		guarded(http.MethodPost, "/v1/admin/payroll/components", d.Payroll.CreateComponent, permission.PayrollManage),
		guarded(http.MethodPatch, "/v1/admin/payroll/components/{id}", d.Payroll.UpdateComponent, permission.PayrollManage),
		guarded(http.MethodGet, "/v1/admin/payroll/periods", d.Payroll.ListPeriods, permission.PayrollManage),
		guarded(http.MethodPost, "/v1/admin/payroll/periods", d.Payroll.CreatePeriod, permission.PayrollManage),
		guarded(http.MethodGet, "/v1/admin/payroll/periods/{id}", d.Payroll.Period, permission.PayrollManage),
		guarded(http.MethodDelete, "/v1/admin/payroll/periods/{id}", d.Payroll.DeletePeriod, permission.PayrollManage),
		// Periode ubar maker-checker (D67): menghitung dan mengajukan payroll:manage, menyetujui payroll:finalize oleh SDM lain.
		guarded(http.MethodPost, "/v1/admin/payroll/periods/{id}/generate", d.Payroll.Generate, permission.PayrollManage),
		guarded(http.MethodPost, "/v1/admin/payroll/periods/{id}/submit", d.Payroll.Submit, permission.PayrollManage),
		guarded(http.MethodPost, "/v1/admin/payroll/periods/{id}/reject", d.Payroll.Reject, permission.PayrollFinalize),
		guarded(http.MethodPost, "/v1/admin/payroll/periods/{id}/finalize", d.Payroll.Finalize, permission.PayrollFinalize),
		guarded(http.MethodPost, "/v1/admin/payroll/periods/{id}/mark-paid", d.Payroll.MarkPaid, permission.PayrollFinalize),
		guarded(http.MethodGet, "/v1/admin/payroll/periods/{id}/employees/{employee_id}", d.Payroll.EmployeePayroll, permission.PayrollManage),
		guarded(http.MethodPut, "/v1/admin/payroll/periods/{id}/employees/{employee_id}", d.Payroll.SetInputs, permission.PayrollManage),
		guarded(http.MethodGet, "/v1/admin/payroll/periods/{id}/employees/{employee_id}/pdf", d.Payroll.AdminPayslipPDF, permission.PayrollManage),
		guarded(http.MethodGet, "/v1/admin/payroll/settings", d.Payroll.Settings, permission.PayrollManage),
		guarded(http.MethodPut, "/v1/admin/payroll/settings", d.Payroll.SetSettings, permission.PayrollManage),
		guarded(http.MethodGet, "/v1/admin/employees/{id}/payroll-components", d.Payroll.EmployeeComponents, permission.PayrollManage),
		guarded(http.MethodPut, "/v1/admin/employees/{id}/payroll-components", d.Payroll.SetEmployeeComponents, permission.PayrollManage),
		// E-monev (D80): periode, aspek, progres, dan hasil tanpa nama penilai.
		guarded(http.MethodGet, "/v1/admin/emonev/periods", d.Emonev.ListPeriods, permission.EmonevManage),
		guarded(http.MethodPost, "/v1/admin/emonev/periods", d.Emonev.CreatePeriod, permission.EmonevManage),
		guarded(http.MethodGet, "/v1/admin/emonev/periods/{id}", d.Emonev.Period, permission.EmonevManage),
		guarded(http.MethodPatch, "/v1/admin/emonev/periods/{id}", d.Emonev.UpdatePeriod, permission.EmonevManage),
		guarded(http.MethodDelete, "/v1/admin/emonev/periods/{id}", d.Emonev.DeletePeriod, permission.EmonevManage),
		guarded(http.MethodPost, "/v1/admin/emonev/periods/{id}/open", d.Emonev.Open, permission.EmonevManage),
		guarded(http.MethodPost, "/v1/admin/emonev/periods/{id}/close", d.Emonev.Close, permission.EmonevManage),
		guarded(http.MethodGet, "/v1/admin/emonev/periods/{id}/progress", d.Emonev.Progress, permission.EmonevManage),
		guarded(http.MethodGet, "/v1/admin/emonev/periods/{id}/results", d.Emonev.Results, permission.EmonevManage),
	}
}

// New membangun http.Handler lengkap dengan urutan middleware MASTER.md §11.2.
func New(d Deps) http.Handler {
	return build(d, routes(d))
}

func build(d Deps, table []Route) http.Handler {
	r := chi.NewRouter()
	r.Use(realIP(d.Options.TrustProxy), requestID, recoverer, requestLogger, securityHeaders(d.Options.Secure), blockDirectAccess(d.Options.AllowedOrigins), limitBody, withTimeout, cors(d.Options.AllowedOrigins), limitByIP(d.Limiter), requireAppVersion(d.MinAppCode))

	r.NotFound(func(w http.ResponseWriter, req *http.Request) { httpx.WriteError(w, req, httpx.ErrNotFound()) })
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		httpx.WriteError(w, req, httpx.NewError(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Metode tidak diizinkan."))
	})

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		if d.Ready != nil && d.Ready(req.Context()) != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	authenticate := auth.Authenticate(d.Signer, d.SessionCheck)
	authenticateMobile := auth.AuthenticateMobile(d.Signer, d.SessionCheck)
	for _, route := range table {
		var chain http.Handler = httpx.H(route.Handler)
		if route.Access == Guarded {
			chain = auth.Require(route.Permissions...)(chain)
		}
		if route.Access != Public {
			if clockPaths[route.Path] {
				chain = limitClock(d.Limiter)(chain)
			}
			limited := limitByUser(d.Limiter)(chain)
			web := authenticate(limited)
			mobile := authenticateMobile(limited)
			chain = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Header.Get("Authorization") != "" {
					mobile.ServeHTTP(w, req)
					return
				}
				web.ServeHTTP(w, req)
			})
		}
		r.Method(route.Method, route.Path, chain)
	}
	return r
}
