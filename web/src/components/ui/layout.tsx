"use client";

import { Construction, Inbox, Loader2 } from "lucide-react";
import { useEffect, type ReactNode } from "react";

export function PageHeader({ title, description, actions }: { title: string; description?: string; actions?: ReactNode }) {
  useEffect(() => {
    document.title = `${title} · HRIS Al Bahjah`;
  }, [title]);

  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
      <div className="min-w-0">
        <h1 className="text-xl font-bold tracking-tight text-slate-900 sm:text-2xl">{title}</h1>
        {description && <p className="mt-1 text-sm text-slate-500">{description}</p>}
      </div>
      {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
    </div>
  );
}

export function Card({ title, actions, children, className = "", bodyClassName = "p-5" }: {
  title?: string;
  actions?: ReactNode;
  children: ReactNode;
  className?: string;
  bodyClassName?: string;
}) {
  return (
    <section
      className={`overflow-hidden rounded-[var(--radius-card)] border border-white/80 bg-white/90 shadow-[var(--shadow-card)] ring-1 ring-slate-900/5 backdrop-blur-sm ${className}`}
    >
      {title && (
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100/80 px-5 py-3.5">
          <h2 className="text-sm font-semibold text-slate-900">{title}</h2>
          {actions}
        </div>
      )}
      <div className={bodyClassName}>{children}</div>
    </section>
  );
}

const badgeTones = {
  gray: "bg-slate-100 text-slate-700 ring-slate-500/10",
  accent: "bg-primary-50 text-primary-700 ring-primary-600/15",
  green: "bg-emerald-50 text-emerald-700 ring-emerald-600/15",
  amber: "bg-amber-50 text-amber-800 ring-amber-600/20",
  red: "bg-red-50 text-red-700 ring-red-600/15",
} as const;

export function Badge({ tone = "gray", children }: { tone?: keyof typeof badgeTones; children: ReactNode }) {
  return (
    <span className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ring-1 ring-inset ${badgeTones[tone]}`}>{children}</span>
  );
}

export function Loading({ label = "Memuat data..." }: { label?: string }) {
  return (
    <div className="flex items-center justify-center gap-2 py-12 text-sm text-slate-500">
      <Loader2 className="size-4 animate-spin" aria-hidden /> {label}
    </div>
  );
}

export function EmptyState({ title, description, action }: { title: string; description?: string; action?: ReactNode }) {
  return (
    <div className="flex flex-col items-center justify-center gap-2 py-12 text-center">
      <Inbox className="size-8 text-slate-300" aria-hidden />
      <p className="text-sm font-medium text-slate-700">{title}</p>
      {description && <p className="max-w-sm text-sm text-slate-500">{description}</p>}
      {action}
    </div>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="flex flex-col items-center gap-2 py-12 text-center text-sm">
      <p className="text-red-600">{message}</p>
      {onRetry && (
        <button type="button" onClick={onRetry} className="font-medium text-primary-600 hover:underline">
          Coba lagi
        </button>
      )}
    </div>
  );
}

/** Halaman menu yang fiturnya belum tersedia. Tanpa tanggal agar tidak menjadi janji jadwal. */
export function ComingSoon({ title, items }: { title: string; items: string[] }) {
  return (
    <>
      <PageHeader title={title} />
      <Card>
        <div className="flex flex-col items-center py-10 text-center">
          <div className="mb-3 flex size-12 items-center justify-center rounded-full bg-primary-50">
            <Construction className="size-6 text-primary-600" aria-hidden />
          </div>
          <p className="text-base font-semibold text-slate-900">Dalam pengembangan</p>
          <p className="mt-1 text-sm text-slate-500">Modul ini sedang disiapkan. Rencana fiturnya:</p>
          <ul className="mt-5 grid grid-cols-1 gap-2 text-left text-sm text-slate-600 sm:grid-cols-2">
            {items.map((i) => (
              <li key={i} className="flex items-start gap-2">
                <span className="mt-1.5 size-1.5 shrink-0 rounded-full bg-primary-600" aria-hidden />
                {i}
              </li>
            ))}
          </ul>
        </div>
      </Card>
    </>
  );
}
