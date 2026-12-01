"use client";

import { useQueryClient } from "@tanstack/react-query";
import { Bell, CheckCheck, ClipboardCheck, FileText, Forward, Inbox } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { api } from "@/lib/api-client";
import { timeAgo } from "@/lib/format";
import { useNotifications } from "@/lib/hooks";
import type { AppNotification } from "@/lib/types";

const ICON: Record<AppNotification["type"], typeof Bell> = {
  approval_pending: ClipboardCheck,
  request_decided: Inbox,
  approval_escalated: Forward,
  payslip_ready: FileText,
};

/** Tujuan saat notifikasi diklik. Slip hanya bisa dibuka Pejuang di aplikasi. */
function target(n: AppNotification): string | null {
  switch (n.type) {
    case "approval_pending":
      return "/pengajuan/persetujuan/";
    case "request_decided":
    case "approval_escalated":
      return "/pengajuan/cuti/";
    default:
      return null;
  }
}

/** Lonceng notifikasi di header (D73): angka belum dibaca dan daftar notifikasi terbaru. */
export function NotificationBell() {
  const router = useRouter();
  const qc = useQueryClient();
  const list = useNotifications();
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  const unread = list.data?.meta.unread ?? 0;
  const items = list.data?.data ?? [];

  useEffect(() => {
    if (!open) return;
    const close = (e: MouseEvent) => {
      if (!box.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", close);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", close);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  async function openItem(n: AppNotification) {
    if (!n.read_at) {
      await api.post(`/notifications/${n.id}/read`).catch(() => {});
      qc.invalidateQueries({ queryKey: ["notifications"] });
    }
    const href = target(n);
    setOpen(false);
    if (href) router.push(href);
  }

  async function readAll() {
    await api.post("/notifications/read-all").catch(() => {});
    qc.invalidateQueries({ queryKey: ["notifications"] });
  }

  return (
    <div className="relative" ref={box}>
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-expanded={open}
        aria-haspopup="dialog"
        aria-label={unread > 0 ? `Notifikasi, ${unread} belum dibaca` : "Notifikasi"}
        className="relative inline-flex size-9 items-center justify-center rounded-md text-slate-600 transition hover:bg-slate-100 hover:text-slate-900"
      >
        <Bell className="size-5" aria-hidden />
        {unread > 0 && (
          <span className="absolute -top-0.5 -right-0.5 flex min-w-4.5 items-center justify-center rounded-full bg-red-600 px-1 text-[10px] leading-4.5 font-semibold text-white ring-2 ring-white">
            {unread > 99 ? "99+" : unread}
          </span>
        )}
      </button>
      {open && (
        <div
          role="dialog"
          aria-label="Notifikasi"
          className="fixed inset-x-3 top-16 z-50 overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-[var(--shadow-pop)] sm:absolute sm:inset-x-auto sm:top-auto sm:right-0 sm:mt-2 sm:w-96"
        >
          <div className="flex items-center justify-between border-b border-slate-100 px-4 py-3">
            <p className="text-sm font-semibold text-slate-900">Notifikasi</p>
            {unread > 0 && (
              <button type="button" onClick={readAll} className="inline-flex items-center gap-1 text-xs font-medium text-primary-700 hover:underline">
                <CheckCheck className="size-3.5" aria-hidden /> Tandai semua dibaca
              </button>
            )}
          </div>
          {items.length === 0 ? (
            <p className="px-4 py-8 text-center text-sm text-slate-500">{list.isPending ? "Memuat..." : "Belum ada notifikasi."}</p>
          ) : (
            <ul className="max-h-[min(28rem,70vh)] divide-y divide-slate-100 overflow-y-auto">
              {items.map((n) => {
                const Icon = ICON[n.type] ?? Bell;
                return (
                  <li key={n.id}>
                    <button
                      type="button"
                      onClick={() => openItem(n)}
                      className={`flex w-full gap-3 px-4 py-3 text-left transition hover:bg-slate-50 ${n.read_at ? "" : "bg-primary-50/50"}`}
                    >
                      <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full bg-primary-100 text-primary-700">
                        <Icon className="size-4" aria-hidden />
                      </span>
                      <span className="min-w-0 flex-1">
                        <span className="flex items-start gap-2">
                          <span className={`flex-1 text-sm ${n.read_at ? "text-slate-700" : "font-semibold text-slate-900"}`}>{n.title}</span>
                          {!n.read_at && <span className="mt-1.5 size-2 shrink-0 rounded-full bg-primary-600" aria-label="Belum dibaca" />}
                        </span>
                        {n.body && <span className="mt-0.5 block text-xs leading-relaxed text-slate-600">{n.body}</span>}
                        <span className="mt-1 block text-[11px] text-slate-400">{timeAgo(n.created_at)}</span>
                      </span>
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      )}
    </div>
  );
}
