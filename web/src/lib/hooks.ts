"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, ApiError } from "./api-client";
import type {
  AccessRole,
  PermissionCatalogItem,
  Branch,
  AdminDevice,
  AnnouncementListItem,
  AnnouncementReader,
  AppVersion,
  Branding,
  SmtpSettings,
  StorageSettings,
  ApprovalFlow,
  ApprovalItem,
  AttendanceAttempt,
  AttendanceMonitorItem,
  AttendanceReportRow,
  AttendanceReviewItem,
  AppNotification,
  AutoClockOutItem,
  CurrentUser,
  DashboardSummary,
  DivisionWithStats,
  EmployeeListItem,
  Holiday,
  ItemResponse,
  LeaveRequest,
  LeaveType,
  ListResponse,
  OfficeLocation,
  OrgChartData,
  Paginated,
  PayrollPeriod,
  PayrollPeriodDetail,
  EmployeePayroll,
  PayrollComponent,
  PayrollSettings,
  EmployeePayrollComponent,
  EmonevPeriod,
  EmonevProgressRow,
  EmonevResult,
  Shift,
  WorkArrangement,
  SubdivisionWithStats,
} from "./types";
import { useToast } from "@/components/ui/toast";

export const useMe = () =>
  useQuery({
    queryKey: ["me"],
    queryFn: () => api.get<ItemResponse<CurrentUser>>("/me").then((r) => r.data),
    staleTime: Infinity,
    retry: false,
  });

export const useDashboardSummary = () =>
  useQuery({
    queryKey: ["dashboard-summary"],
    queryFn: () => api.get<ItemResponse<DashboardSummary>>("/admin/dashboard/summary").then((r) => r.data),
  });

export const useOrgChart = () =>
  useQuery({
    queryKey: ["org-chart"],
    queryFn: () => api.get<ItemResponse<OrgChartData>>("/admin/dashboard/org-chart").then((r) => r.data),
  });

export const useBranches = () =>
  useQuery({
    queryKey: ["branches"],
    queryFn: () => api.get<ListResponse<Branch>>("/admin/branches").then((r) => r.data),
  });

export const useDivisions = () =>
  useQuery({
    queryKey: ["divisions"],
    queryFn: () => api.get<ListResponse<DivisionWithStats>>("/admin/divisions").then((r) => r.data),
  });

export const useSubdivisions = () =>
  useQuery({
    queryKey: ["subdivisions"],
    queryFn: () => api.get<ListResponse<SubdivisionWithStats>>("/admin/subdivisions").then((r) => r.data),
  });

export const useOfficeLocations = () =>
  useQuery({
    queryKey: ["office-locations"],
    queryFn: () => api.get<ListResponse<OfficeLocation>>("/admin/office-locations").then((r) => r.data),
  });

export const useEmployeeLocations = (employeeId: string) =>
  useQuery({
    queryKey: ["employee-locations", employeeId],
    queryFn: () => api.get<ListResponse<OfficeLocation>>(`/admin/employees/${employeeId}/locations`).then((r) => r.data),
  });

export const useWorkArrangements = (employeeId: string) =>
  useQuery({
    queryKey: ["work-arrangements", employeeId],
    queryFn: () => api.get<ListResponse<WorkArrangement>>(`/admin/employees/${employeeId}/work-arrangements`).then((r) => r.data),
  });

// Diperbarui tiap 60 detik selama yang dilihat adalah hari ini.
export const useAttendanceMonitor = (f: { date: string; division_id: string }, live: boolean) =>
  useQuery({
    queryKey: ["attendance-monitor", f],
    queryFn: () => api.get<ListResponse<AttendanceMonitorItem>>("/admin/attendance/monitor", { ...f }).then((r) => r.data),
    placeholderData: keepPreviousData,
    refetchInterval: live ? 60_000 : false,
  });

export const useAttendanceReview = (f: { work_mode: string; page: number; per_page: number }) =>
  useQuery({
    queryKey: ["attendance-review", f],
    queryFn: () => api.get<Paginated<AttendanceReviewItem>>("/admin/attendance/review", { ...f }),
    placeholderData: keepPreviousData,
  });

// Presensi lupa pulang yang ditutup otomatis dan belum dicek SDM (D69).
export const useAutoClockOuts = (f: { page: number; per_page: number }) =>
  useQuery({
    queryKey: ["attendance-auto-clock-outs", f],
    queryFn: () => api.get<Paginated<AutoClockOutItem>>("/admin/attendance/auto-clock-outs", { ...f }),
    placeholderData: keepPreviousData,
  });

// Notifikasi milik sendiri (D73), diperbarui setiap menit dan saat tab kembali aktif.
export const useNotifications = () =>
  useQuery({
    queryKey: ["notifications"],
    queryFn: () => api.get<{ data: AppNotification[]; meta: { unread: number } }>("/notifications"),
    refetchInterval: 60_000,
    refetchOnWindowFocus: true,
  });

export const useAttendanceAttempts = (f: { date: string; outcome: string; page: number; per_page: number }) =>
  useQuery({
    queryKey: ["attendance-attempts", f],
    queryFn: () => api.get<Paginated<AttendanceAttempt>>("/admin/attendance/attempts", { ...f }),
    placeholderData: keepPreviousData,
  });

export const useShifts = () =>
  useQuery({
    queryKey: ["shifts"],
    queryFn: () => api.get<ListResponse<Shift>>("/admin/shifts").then((r) => r.data),
  });

export const usePayrollComponents = () =>
  useQuery({
    queryKey: ["payroll-components"],
    queryFn: () => api.get<ListResponse<PayrollComponent>>("/admin/payroll/components").then((r) => r.data),
  });

export const usePayrollSettings = () =>
  useQuery({
    queryKey: ["payroll-settings"],
    queryFn: () => api.get<{ data: PayrollSettings }>("/admin/payroll/settings").then((r) => r.data),
  });

export const useEmployeePayrollComponents = (employeeId: string | undefined) =>
  useQuery({
    queryKey: ["employee-payroll-components", employeeId],
    queryFn: () => api.get<ListResponse<EmployeePayrollComponent>>(`/admin/employees/${employeeId}/payroll-components`).then((r) => r.data),
    enabled: !!employeeId,
  });

export const useHolidays = (year: number) =>
  useQuery({
    queryKey: ["holidays", year],
    queryFn: () => api.get<ListResponse<Holiday>>("/admin/holidays", { year }).then((r) => r.data),
  });

export const useAdminDevices = (f: { status: string; page: number; per_page: number }) =>
  useQuery({
    queryKey: ["admin-devices", f],
    queryFn: () => api.get<Paginated<AdminDevice>>("/admin/devices", { ...f }),
    placeholderData: keepPreviousData,
  });

export interface EmployeeFilter {
  q?: string;
  branch_id?: string;
  division_id?: string;
  subdivision_id?: string;
  status?: string;
  page: number;
  per_page: number;
}

export const useEmployees = (filter: EmployeeFilter) =>
  useQuery({
    queryKey: ["employees", filter],
    queryFn: () => api.get<Paginated<EmployeeListItem>>("/admin/employees", { ...filter }),
    placeholderData: keepPreviousData,
  });

/** Detail satu Pejuang, termasuk data anak untuk SDM dan super admin. */
export const useEmployee = (id: string | null) =>
  useQuery({
    queryKey: ["employees", "detail", id],
    queryFn: () => api.get<ItemResponse<EmployeeListItem>>(`/admin/employees/${id}`).then((r) => r.data),
    enabled: id !== null,
  });

/** Pejuang aktif untuk pilihan kepala divisi/subdiv (maksimum per_page API = 100). */
export const useAllEmployees = () =>
  useQuery({
    queryKey: ["employees", "all"],
    queryFn: () => api.get<Paginated<EmployeeListItem>>("/admin/employees", { per_page: 100, status: "active" }).then((r) => r.data),
  });

export const useAnnouncements = () =>
  useQuery({
    queryKey: ["announcements"],
    queryFn: () => api.get<Paginated<AnnouncementListItem>>("/admin/announcements", { per_page: 100 }).then((r) => r.data),
  });

/** Teks bawaan bila footer belum termuat; tahun mengikuti jam perangkat. */
export const defaultFooter = () => `© ${new Date().getFullYear()} PUTI (Pusat Teknologi Informasi) Al Bahjah`;

/** Footer dan merek; tanpa login, dipakai juga di halaman masuk. */
export const useBranding = () =>
  useQuery({
    queryKey: ["branding"],
    queryFn: () => api.get<ItemResponse<Branding>>("/branding").then((r) => r.data),
    staleTime: 60 * 60 * 1000,
    retry: 1,
  });

/** Versi aplikasi Android terbaru dan minimum (D63), diatur super admin. */
export const useAppVersion = () =>
  useQuery({
    queryKey: ["settings", "app-version"],
    queryFn: () => api.get<ItemResponse<AppVersion>>("/admin/settings/app-version").then((r) => r.data),
  });

/** Pengaturan SMTP (super admin); kata sandi tidak pernah dikirim balik. */
export const useSmtpSettings = () =>
  useQuery({
    queryKey: ["settings", "smtp"],
    queryFn: () => api.get<ItemResponse<SmtpSettings>>("/admin/settings/smtp").then((r) => r.data),
  });

export const useStorageSettings = () =>
  useQuery({
    queryKey: ["settings", "storage"],
    queryFn: () => api.get<ItemResponse<StorageSettings>>("/admin/settings/storage").then((r) => r.data),
  });

/** Status baca tiap Pejuang sasaran satu pengumuman; dimuat saat dialog rekap dibuka. */
export const useAnnouncementReaders = (id: string | null) =>
  useQuery({
    queryKey: ["announcements", id, "reads"],
    queryFn: () => api.get<ListResponse<AnnouncementReader>>(`/admin/announcements/${id}/reads`).then((r) => r.data),
    enabled: id !== null,
  });

export interface LeaveFilter {
  from: string;
  to: string;
}

/** Semua pengajuan cuti/izin dalam scope untuk rentang tanggal; status disaring di klien agar tab instan. */
export const useAdminLeaves = (f: LeaveFilter) =>
  useQuery({
    queryKey: ["admin-leaves", f],
    queryFn: () => api.get<ListResponse<LeaveRequest>>("/admin/leaves", { ...f }).then((r) => r.data),
    placeholderData: keepPreviousData,
  });

export const useAdminLeaveTypes = () =>
  useQuery({
    queryKey: ["admin-leave-types"],
    queryFn: () => api.get<ListResponse<LeaveType>>("/admin/leave-types").then((r) => r.data),
  });

export const useApprovalFlow = (kind: ApprovalFlow["request_type"]) =>
  useQuery({
    queryKey: ["approval-flow", kind],
    queryFn: () => api.get<ItemResponse<ApprovalFlow>>(`/admin/approval-flows/${kind}`).then((r) => r.data),
  });

/** Kotak masuk persetujuan; diperbarui tiap menit agar lencana menu tetap segar. */
export const usePendingApprovals = (enabled = true) =>
  useQuery({
    queryKey: ["approvals-pending"],
    queryFn: () => api.get<ListResponse<ApprovalItem>>("/approvals/pending").then((r) => r.data),
    enabled,
    refetchInterval: 60_000,
  });

export const useApprovalDetail = (id: string) =>
  useQuery({
    queryKey: ["approval", id],
    queryFn: () => api.get<ItemResponse<ApprovalItem>>(`/approvals/${id}`).then((r) => r.data),
  });

export interface PeriodFilter {
  year: number;
  month: number;
  division_id?: string;
}

export type AttendanceReportFilter = PeriodFilter & { work_mode?: "onsite" | "wfa" | "field" };

export const useAttendanceReport = (f: AttendanceReportFilter) =>
  useQuery({
    queryKey: ["report-attendance", f],
    queryFn: () => api.get<ListResponse<AttendanceReportRow>>("/admin/reports/attendance", { ...f }).then((r) => r.data),
    placeholderData: keepPreviousData,
  });

export const usePayrollPeriods = () =>
  useQuery({
    queryKey: ["payroll-periods"],
    queryFn: () => api.get<ListResponse<PayrollPeriod>>("/admin/payroll/periods").then((r) => r.data),
  });

export const usePayrollPeriod = (id: string | null) =>
  useQuery({
    queryKey: ["payroll-period", id],
    queryFn: () => api.get<ItemResponse<PayrollPeriodDetail>>(`/admin/payroll/periods/${id}`).then((r) => r.data),
    enabled: !!id,
  });

// Role akses buatan super admin (D81).
export const useAccessRoles = (enabled = true) =>
  useQuery({
    queryKey: ["access-roles"],
    queryFn: () => api.get<ListResponse<AccessRole>>("/admin/access-roles").then((r) => r.data),
    enabled,
  });

export const usePermissionCatalog = (enabled = true) =>
  useQuery({
    queryKey: ["access-roles", "catalog"],
    queryFn: () => api.get<ListResponse<PermissionCatalogItem>>("/admin/access-roles/catalog").then((r) => r.data),
    enabled,
    staleTime: Infinity,
  });

export const useEmonevPeriods = () =>
  useQuery({
    queryKey: ["emonev-periods"],
    queryFn: () => api.get<ListResponse<EmonevPeriod>>("/admin/emonev/periods").then((r) => r.data),
  });

export const useEmonevPeriod = (id: string | null) =>
  useQuery({
    queryKey: ["emonev-period", id],
    queryFn: () => api.get<ItemResponse<EmonevPeriod>>(`/admin/emonev/periods/${id}`).then((r) => r.data),
    enabled: !!id,
  });

export const useEmonevProgress = (id: string | null, enabled: boolean) =>
  useQuery({
    queryKey: ["emonev-progress", id],
    queryFn: () => api.get<ListResponse<EmonevProgressRow>>(`/admin/emonev/periods/${id}/progress`).then((r) => r.data),
    enabled: !!id && enabled,
  });

export const useEmonevResults = (id: string | null, enabled: boolean) =>
  useQuery({
    queryKey: ["emonev-results", id],
    queryFn: () => api.get<ListResponse<EmonevResult>>(`/admin/emonev/periods/${id}/results`).then((r) => r.data),
    enabled: !!id && enabled,
  });

export const useEmployeePayroll = (periodId: string, employeeId: string | null) =>
  useQuery({
    queryKey: ["employee-payroll", periodId, employeeId],
    queryFn: () => api.get<ItemResponse<EmployeePayroll>>(`/admin/payroll/periods/${periodId}/employees/${employeeId}`).then((r) => r.data),
    enabled: !!employeeId,
  });

/**
 * Mutasi data: setelah sukses semua query di-refresh (grafik, tabel, laporan ikut berubah).
 * Error validasi per field dikembalikan lewat onFieldErrors.
 */
export function useSave<TVars, TRes = unknown>(
  fn: (vars: TVars) => Promise<TRes>,
  opts: { success?: string; onDone?: (res: TRes) => void; onFieldErrors?: (f: Record<string, string>) => void } = {},
) {
  const qc = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: fn,
    onSuccess: async (res) => {
      await qc.invalidateQueries({ predicate: (q) => q.queryKey[0] !== "me" });
      if (opts.success) toast.success(opts.success);
      opts.onDone?.(res);
    },
    onError: (e) => {
      if (e instanceof ApiError && e.fields && opts.onFieldErrors) opts.onFieldErrors(e.fields);
      toast.error(e instanceof ApiError ? e.message : "Data belum tersimpan. Silakan periksa koneksi lalu coba lagi.");
    },
  });
}
