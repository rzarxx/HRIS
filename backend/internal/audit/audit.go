// Package audit menulis audit_logs. Nama event hanya dari registry MASTER.md §5.11.
package audit

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/netip"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rzarxx/HRIS/backend/internal/store"
)

const (
	AuthLoginSuccess               = "auth.login_success"
	AuthLoginFailed                = "auth.login_failed"
	AuthLogout                     = "auth.logout"
	AuthMFAEnabled                 = "auth.mfa_enabled"
	AuthMFAFailed                  = "auth.mfa_failed"
	AuthPasswordChanged            = "auth.password_changed"
	AuthPasswordResetRequested     = "auth.password_reset_requested"
	AuthPasswordResetCompleted     = "auth.password_reset_completed"
	EmailDeliveryFailed            = "email.delivery_failed"
	AuthSessionRevoked             = "auth.session_revoked"
	AuthRefreshReuse               = "auth.refresh_reuse_detected"
	UserCreated                    = "user.created"
	UserLocked                     = "user.locked"
	UserUnlocked                   = "user.unlocked"
	UserPasswordReset              = "user.password_reset"
	UserEmailChanged               = "user.email_changed"
	UserEmailChangeRequested       = "user.email_change_requested"
	OrgUpdated                     = "org.updated"
	EmployeeCreated                = "employee.created"
	EmployeeUpdated                = "employee.updated"
	EmployeeDeactivated            = "employee.deactivated"
	EmployeeImported               = "employee.imported"
	EmployeeSalaryChanged          = "employee.salary_changed"
	AnnouncementCreated            = "announcement.created"
	AnnouncementUpdated            = "announcement.updated"
	AnnouncementDeleted            = "announcement.deleted"
	SettingsChanged                = "settings.changed"
	PayrollRulesChanged            = "payroll.rules_changed"
	PayrollPeriodCreated           = "payroll.period_created"
	PayrollGenerated               = "payroll.generated"
	PayrollAdjusted                = "payroll.adjusted"
	PayrollSubmitted               = "payroll.submitted"
	PayrollRejected                = "payroll.rejected"
	PayrollFinalized               = "payroll.finalized"
	PayrollPaid                    = "payroll.paid"
	EmonevPeriodCreated            = "emonev.period_created"
	EmonevPeriodUpdated            = "emonev.period_updated"
	EmonevOpened                   = "emonev.opened"
	EmonevClosed                   = "emonev.closed"
	EmonevSubmitted                = "emonev.submitted"
	UserRoleChanged                = "user.role_changed"
	UserMFAPolicyChanged           = "user.mfa_policy_changed"
	UserAccessRolesChanged         = "user.access_roles_changed"
	AccessRoleCreated              = "access_role.created"
	AccessRoleUpdated              = "access_role.updated"
	AccessRoleDeleted              = "access_role.deleted"
	UserMFAReset                   = "user.mfa_reset"
	DeviceRegistered               = "device.registered"
	DeviceApproved                 = "device.approved"
	DeviceRevoked                  = "device.revoked"
	DeviceIntegrityTierChanged     = "device.integrity_tier_changed"
	AttendanceClockIn              = "attendance.clock_in"
	AttendanceClockOut             = "attendance.clock_out"
	AttendanceRejected             = "attendance.rejected"
	AttendanceReviewResolved       = "attendance.review_resolved"
	AttendanceAdjusted             = "attendance.adjusted"
	EmployeeWorkArrangementChanged = "employee.work_arrangement_changed"
	FaceEnrolled                   = "face.enrolled"
	FaceReset                      = "face.reset"
	FaceCaptureViewed              = "face.capture_viewed"
	FaceRemotePermissionGranted    = "face.remote_permission_granted"
	FaceRemotePermissionRevoked    = "face.remote_permission_revoked"
	ApprovalApproved               = "approval.approved"
	ApprovalRejected               = "approval.rejected"
	ApprovalEscalated              = "approval.escalated"
	LeaveRequested                 = "leave.requested"
	LeaveCancelled                 = "leave.cancelled"
	LeaveTypeChanged               = "leave_type.changed"
)

// Entry adalah satu baris audit. Detail tidak boleh memuat kata sandi atau token.
type Entry struct {
	UserID   uuid.NullUUID
	Action   string
	Entity   string
	EntityID uuid.UUID
	Detail   map[string]any
	IP       *netip.Addr
}

// Write memakai q agar bisa ikut transaksi aksi yang dicatat.
func Write(ctx context.Context, q *store.Queries, e Entry) error {
	var detail []byte
	if e.Detail != nil {
		var err error
		if detail, err = json.Marshal(e.Detail); err != nil {
			return err
		}
	}
	entity := pgtype.Text{}
	if e.Entity != "" {
		entity = pgtype.Text{String: e.Entity, Valid: true}
	}
	entityID := uuid.NullUUID{}
	if e.EntityID != uuid.Nil {
		entityID = uuid.NullUUID{UUID: e.EntityID, Valid: true}
	}
	return q.InsertAuditLog(ctx, store.InsertAuditLogParams{
		UserID:   e.UserID,
		Action:   e.Action,
		Entity:   entity,
		EntityID: entityID,
		Detail:   detail,
		Ip:       e.IP,
	})
}

// ClientIP mengambil IP klien dari RemoteAddr. Di balik reverse proxy, nilainya sudah
// diganti middleware realIP di internal/server.
func ClientIP(r *http.Request) *netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return nil
	}
	addr = addr.Unmap().WithZone("")
	return &addr
}

// Actor mengubah user ID menjadi NullUUID untuk Entry.
func Actor(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: true} }
