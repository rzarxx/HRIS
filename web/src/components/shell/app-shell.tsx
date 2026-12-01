"use client";

import { X } from "lucide-react";
import { useEffect, useState } from "react";
import { ForcedPasswordModal } from "@/components/settings/forced-password-modal";
import { IconButton } from "@/components/ui/button";
import { Loading } from "@/components/ui/layout";
import { api } from "@/lib/api-client";
import { useMe } from "@/lib/hooks";
import { Header } from "./header";
import { Sidebar } from "./sidebar";
import { SiteFooter } from "./site-footer";

const IDLE_LIMIT_MS = 30 * 60 * 1000; // MASTER.md §5.8

/** Keluar otomatis setelah 30 menit tanpa aktivitas. */
function useIdleLogout() {
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>;
    const logout = async () => {
      await api.post("/auth/logout").catch(() => {});
      window.location.href = "/login/";
    };
    const reset = () => {
      clearTimeout(timer);
      timer = setTimeout(logout, IDLE_LIMIT_MS);
    };
    const events = ["mousedown", "keydown", "scroll", "touchstart"] as const;
    events.forEach((e) => window.addEventListener(e, reset, { passive: true }));
    reset();
    return () => {
      clearTimeout(timer);
      events.forEach((e) => window.removeEventListener(e, reset));
    };
  }, []);
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const [mobileOpen, setMobileOpen] = useState(false);
  const me = useMe();
  useIdleLogout();

  useEffect(() => {
    if (!mobileOpen) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setMobileOpen(false);
    };
    document.addEventListener("keydown", onKey);
    document.documentElement.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.documentElement.style.overflow = "";
    };
  }, [mobileOpen]);

  // Karena web statis, penjagaan ini hanya kenyamanan; penegakan akses ada di API.
  // Bila sesi tidak valid, api-client mengarahkan ke halaman login.
  if (me.isPending || me.isError) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <Loading label={me.isError ? "Mengalihkan ke halaman masuk..." : "Memuat..."} />
      </div>
    );
  }

  // Masuk dengan kata sandi awal: langsung disodori popup ganti kata sandi sebelum halaman apa pun (D53).
  if (me.data.must_change_password) {
    return (
      <div className="min-h-screen">
        <ForcedPasswordModal name={me.data.full_name} />
      </div>
    );
  }

  return (
    <div className="min-h-screen">
      <aside className="fixed inset-y-0 left-0 z-40 hidden w-64 border-r border-white/70 bg-white/80 shadow-[1px_0_0_rgb(15_23_42/0.04),8px_0_24px_-16px_rgb(15_23_42/0.12)] backdrop-blur-xl lg:block">
        <Sidebar permissions={me.data.permissions} />
      </aside>

      {mobileOpen && (
        <div className="fixed inset-0 z-50 lg:hidden">
          <div className="absolute inset-0 bg-slate-900/40 backdrop-blur-[2px]" onClick={() => setMobileOpen(false)} aria-hidden />
          <aside className="absolute inset-y-0 left-0 w-[min(18rem,85vw)] rounded-r-2xl bg-white shadow-[var(--shadow-pop)]">
            <IconButton label="Tutup menu" onClick={() => setMobileOpen(false)} className="absolute top-3 right-3">
              <X className="size-5" />
            </IconButton>
            <Sidebar permissions={me.data.permissions} onNavigate={() => setMobileOpen(false)} />
          </aside>
        </div>
      )}

      <div className="flex min-h-screen flex-col lg:pl-64">
        <Header onMenu={() => setMobileOpen(true)} />
        <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-5 sm:px-6 sm:py-7">{children}</main>
        <SiteFooter className="border-t border-slate-900/5" />
      </div>
    </div>
  );
}
