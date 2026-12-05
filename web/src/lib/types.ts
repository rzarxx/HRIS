// Alias nama pendek untuk tipe hasil generate. Jangan menulis tipe API manual di sini:
// ubah backend/api/openapi.yaml lalu jalankan `npm run gen:api` (MASTER.md §7.7).
import type { components } from "@/api/schema";

type Schemas = components["schemas"];

export type Role = Schemas["Role"];
export type AccessRole = Schemas["AccessRole"];
export type AccessRoleInput = Schemas["AccessRoleInput"];
export type PermissionCatalogItem = Schemas["PermissionCatalogItem"];
export type AnnouncementType = Schemas["AnnouncementType"];
export type EmployeeStatus = Schemas["EmployeeStatus"];
export type Money = Schemas["Money"];
export type ErrorCode = Schemas["ErrorCode"];
export type Permission = Schemas["Permission"];

export type DivisionWithStats = Schemas["Division"];
export type SubdivisionWithStats = Schemas["Subdivision"];
export type EmployeeListItem = Schemas["Employee"];
export type EmployeeCreated = Schemas["EmployeeCreated"];
export type InitialCredential = Schemas["InitialCredential"];
export type EmployeeImportResult = Schemas["EmployeeImportResult"];
export type Branch = Schemas["Branch"];
export type EmployeeChild = Schemas["EmployeeChild"];
export type Gender = NonNullable<Schemas["Gender"]>;
export type MaritalStatus = NonNullable<Schemas["MaritalStatus"]>;
export type CurrentUser = Schemas["Me"];
export type AnnouncementListItem = Schemas["Announcement"];
export type AnnouncementReader = Schemas["AnnouncementReader"];
export type AnnouncementAttachment = Schemas["AnnouncementAttachment"];
export type Branding = Schemas["Branding"];
export type AppVersion = Schemas["AppVersion"];
export type AppVersionInput = Schemas["AppVersionInput"];
export type SmtpSettings = Schemas["SmtpSettings"];
export type SmtpInput = Schemas["SmtpInput"];
export type StorageSettings = Schemas["StorageSettings"];
export type StorageInput = Schemas["StorageInput"];
export type DashboardSummary = Schemas["DashboardSummary"];
export type OrgChartData = Schemas["OrgChart"];
export type AttendanceReportRow = Schemas["AttendanceReportRow"];
export type PayrollPeriod = Schemas["PayrollPeriod"];
export type PayrollPeriodDetail = Schemas["PayrollPeriodDetail"];
export type EmonevPeriod = Schemas["EmonevPeriod"];
export type EmonevPeriodInput = Schemas["EmonevPeriodInput"];
export type EmonevProgressRow = Schemas["EmonevProgressRow"];
export type EmonevResult = Schemas["EmonevResult"];
export type EmployeePayroll = Schemas["EmployeePayroll"];
export type PayrollComponent = Schemas["PayrollComponent"];
export type PayrollCalcMethod = Schemas["PayrollCalcMethod"];
export type PayrollSettings = Schemas["PayrollSettings"];
export type EmployeePayrollComponent = Schemas["EmployeePayrollComponent"];
export type Session = Schemas["Session"];
export type OfficeLocation = Schemas["OfficeLocation"];
export type Shift = Schemas["Shift"];
export type Holiday = Schemas["Holiday"];
export type WorkArrangement = Schemas["WorkArrangement"];
export type AppNotification = Schemas["Notification"];
export type AttendanceReviewItem = Schemas["AttendanceReviewItem"];
export type AttendanceMonitorItem = Schemas["AttendanceMonitorItem"];
export type AttendanceAttempt = Schemas["AttendanceAttempt"];
export type BulkWorkArrangementInput = Schemas["BulkWorkArrangementInput"];
export type BulkWorkArrangementResult = Schemas["BulkWorkArrangementResult"];
export type AttendanceResolveInput = Schemas["AttendanceResolveInput"];
export type AutoClockOutItem = Schemas["AutoClockOutItem"];
export type AttendanceAdjustInput = Schemas["AttendanceAdjustInput"];
export type WorkArrangementInput = Schemas["WorkArrangementInput"];
export type AdminDevice = Schemas["AdminDevice"];
export type DeviceStatus = Schemas["DeviceStatus"];
export type DeviceIntegrityTier = Schemas["DeviceIntegrityTier"];
export type DeviceTierInput = Schemas["DeviceTierInput"];
export type MfaSetup = Schemas["MfaSetup"];
export type MfaEnabled = Schemas["MfaEnabled"];
export type RequestKind = Schemas["RequestKind"];
export type RequestStatus = Schemas["RequestStatus"];
export type ApprovalStepStatus = Schemas["ApprovalStepStatus"];
export type ApprovalStep = Schemas["ApprovalStep"];
export type ApprovalItem = Schemas["ApprovalItem"];
export type ApprovalDecision = Schemas["ApprovalDecision"];
export type ApprovalFlow = Schemas["ApprovalFlow"];
export type ApprovalFlowInput = Schemas["ApprovalFlowInput"];
export type ApproverRole = ApprovalStep["approver_role"];
export type LeaveType = Schemas["LeaveType"];
export type LeaveTypeInput = Schemas["LeaveTypeInput"];
export type LeaveQuotaKind = LeaveType["quota_kind"];
export type LeaveRequest = Schemas["LeaveRequest"];

export interface Paginated<T> {
  data: T[];
  meta: Schemas["PageMeta"];
}

export interface ListResponse<T> {
  data: T[];
}

export interface ItemResponse<T> {
  data: T;
}
