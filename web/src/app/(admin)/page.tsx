"use client";

import { Building2, CalendarCheck, Network, Users } from "lucide-react";
import Link from "next/link";
import { AnnouncementStatusBadge } from "@/components/announcements/status";
import { EmployeesPerSubdivChart, SubdivsPerDivisionChart } from "@/components/dashboard/charts";
import { Card, ErrorState, Loading, PageHeader } from "@/components/ui/layout";
import { dateLong, dateTime, number, percent } from "@/lib/format";
import { useAnnouncements, useDashboardSummary, useMe, useOrgChart } from "@/lib/hooks";

function Stat({ label, value, sub, icon: Icon }: { label: string; value: string; sub?: string; icon: typeof Users }) {
  return (
    <div className="surface group p-4 transition-shadow duration-200 hover:shadow-[var(--shadow-card-hover)] sm:p-5">
      <div className="flex items-start justify-between gap-2">
        <p className="min-w-0 text-sm font-medium text-slate-500">{label}</p>
        <span className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-emerald-50 to-primary-100 text-primary-700 ring-1 ring-primary-600/10">
          <Icon className="size-4" aria-hidden />
        </span>
      </div>
      <p className="mt-1 text-2xl font-bold tracking-tight text-slate-900 tabular-nums sm:text-3xl">{value}</p>
      {sub && <p className="mt-0.5 text-xs text-slate-500">{sub}</p>}
    </div>
  );
}

export default function HomePage() {
  const { data: me } = useMe();
  if (!me) return <Loading />;
  if (me.permissions.includes("dashboard:read")) return <OrgDashboard />;
  return <PageHeader title={`Selamat datang, ${me.full_name.split(" ")[0]}`} description="Pilih menu di samping untuk mulai bekerja." />;
}

function OrgDashboard() {
  const { data: me } = useMe();
  const summary = useDashboardSummary();
  const chart = useOrgChart();
  const announcements = useAnnouncements();

  if (summary.isPending || chart.isPending) return <Loading />;
  if (summary.isError) return <ErrorState message={summary.error.message} onRetry={() => summary.refetch()} />;
  if (chart.isError) return <ErrorState message={chart.error.message} onRetry={() => chart.refetch()} />;

  const s = summary.data;
  return (
    <>
      <PageHeader
        title={`Selamat datang${me ? `, ${me.full_name.split(" ")[0]}` : ""}`}
        description={`Ringkasan organisasi per ${dateLong(s.work_date)}`}
      />

      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <Stat label="Total Pejuang aktif" value={number(s.employee_count)} icon={Users} />
        <Stat label="Divisi" value={number(s.division_count)} icon={Building2} />
        <Stat label="Subdiv" value={number(s.subdivision_count)} icon={Network} />
        <Stat
          label="Hadir hari ini"
          value={number(s.present_today)}
          sub={`${s.employee_count ? percent(s.present_today / s.employee_count) : "0%"} · ${number(s.late_today)} terlambat`}
          icon={CalendarCheck}
        />
      </div>

      <div className="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-5">
        <div className="xl:col-span-3">
          <EmployeesPerSubdivChart data={chart.data} />
        </div>
        <div className="flex flex-col gap-4 xl:col-span-2">
          <SubdivsPerDivisionChart data={chart.data} />
          <Card
            title="Pengumuman terbaru"
            actions={
              <Link href="/pengumuman" className="text-xs font-medium text-primary-600 hover:underline">
                Lihat semua
              </Link>
            }
            bodyClassName="divide-y divide-slate-100"
          >
            {announcements.data?.slice(0, 4).map((a) => (
              <div key={a.id} className="px-5 py-3">
                <div className="flex items-start justify-between gap-2">
                  <p className="text-sm font-medium text-slate-800">{a.title}</p>
                  <AnnouncementStatusBadge a={a} />
                </div>
                <p className="mt-0.5 text-xs text-slate-500">
                  {a.type === "popup" ? "Pop-up" : "Banner"} · {a.division_name ?? "Semua divisi"} · {dateTime(a.starts_at)}
                </p>
              </div>
            )) ?? <Loading />}
            {announcements.data?.length === 0 && <p className="px-5 py-6 text-sm text-slate-500">Belum ada pengumuman.</p>}
          </Card>
        </div>
      </div>
    </>
  );
}
