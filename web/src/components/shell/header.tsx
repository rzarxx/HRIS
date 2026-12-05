"use client";

import { LogOut, Menu, Search } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { IconButton } from "@/components/ui/button";
import { api } from "@/lib/api-client";
import { Avatar } from "@/components/avatar";
import { NotificationBell } from "@/components/shell/notification-bell";
import { useMe } from "@/lib/hooks";
import { accessRolesLabel } from "@/lib/access-roles";

const ROLE_LABEL = { sdm: "SDM",
  superadmin: "Super Admin", kadiv: "Kadiv", subdiv: "Subdiv", pejuang: "Pejuang" } as const;

export function Header({ onMenu }: { onMenu: () => void }) {
  const router = useRouter();
  const { data: me } = useMe();
  const [q, setQ] = useState("");
  const [open, setOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const close = (e: MouseEvent) => {
      if (!menuRef.current?.contains(e.target as Node)) setOpen(false);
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

  async function logout() {
    await api.post("/auth/logout").catch(() => {});
    window.location.href = "/login/";
  }

  return (
    <header className="sticky top-0 z-30 flex h-16 items-center gap-3 border-b border-slate-900/5 bg-white/75 px-4 backdrop-blur-xl sm:px-6">
      <IconButton label="Buka menu" onClick={onMenu} className="lg:hidden">
        <Menu className="size-5" />
      </IconButton>

      <form
        role="search"
        className="relative max-w-md flex-1"
        onSubmit={(e) => {
          e.preventDefault();
          if (q.trim()) router.push(`/master/pejuang?q=${encodeURIComponent(q.trim())}`);
        }}
      >
        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-slate-400" aria-hidden />
        <input
          type="search"
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder="Cari nama / NIPY..."
          aria-label="Cari Pejuang"
          className="h-10 w-full rounded-xl border border-slate-200/80 bg-white/70 pr-3 pl-9 text-sm shadow-[inset_0_1px_2px_rgb(15_23_42/0.04)] transition focus:border-primary-600 focus:bg-white focus:ring-4 focus:ring-primary-100 focus:outline-none"
        />
      </form>

      <div className="ml-auto flex items-center gap-2">
        <NotificationBell />
        <div className="relative" ref={menuRef}>
          <button
            type="button"
            onClick={() => setOpen((o) => !o)}
            aria-expanded={open}
            aria-haspopup="menu"
            className="flex items-center gap-2.5 rounded-xl py-1 pr-2 pl-1 transition-colors hover:bg-slate-900/[0.04]"
          >
            <Avatar employeeId={me?.employee_id} name={me?.full_name} hasPhoto={me?.has_photo} version={me?.photo_updated_at} />
            <span className="hidden text-left leading-tight sm:block">
              <span className="block text-sm font-medium text-slate-800">{me?.full_name ?? "Memuat..."}</span>
              <span className="block text-xs text-slate-500">{me ? (me.role === "sdm" ? accessRolesLabel(me.access_roles) : ROLE_LABEL[me.role]) : ""}</span>
            </span>
          </button>
          {open && (
            <div role="menu" className="absolute right-0 mt-2 w-60 overflow-hidden rounded-xl border border-slate-200/80 bg-white py-1 shadow-[var(--shadow-pop)]">
              <div className="border-b border-slate-100 px-3 py-2">
                <p className="truncate text-sm font-medium text-slate-800">{me?.full_name}</p>
                <p className="truncate text-xs text-slate-500">{me?.email ?? `NIPY ${me?.nip ?? ""}`}</p>
              </div>
              <button
                type="button"
                role="menuitem"
                onClick={logout}
                className="flex w-full items-center gap-2 px-3 py-2 text-sm text-slate-700 hover:bg-slate-50"
              >
                <LogOut className="size-4" aria-hidden /> Keluar
              </button>
            </div>
          )}
        </div>
      </div>
    </header>
  );
}
