"use client";

import Link from "next/link";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Toggle } from "@/components/ui/form";
import { ErrorState, Loading } from "@/components/ui/layout";
import { Modal } from "@/components/ui/modal";
import { api } from "@/lib/api-client";
import { useAccessRoles, useSave } from "@/lib/hooks";
import type { EmployeeListItem } from "@/lib/types";

/**
 * Pilih role akses akun (D81). Untuk Pejuang, menyimpan menjadikannya akun admin web (SDM) dan mencabut sesinya;
 * untuk akun SDM, hanya mengganti role dan berlaku tanpa keluar.
 */
export function AccessRolesModal({ employee, onClose }: { employee: EmployeeListItem; onClose: () => void }) {
  const account = employee.account!;
  const promote = account.role !== "sdm";
  const roles = useAccessRoles();
  const [selected, setSelected] = useState<string[]>(promote ? [] : account.access_roles.map((r) => r.id));

  const save = useSave(
    (ids: string[]) =>
      promote
        ? api.put(`/admin/users/${account.user_id}/role`, { role: "sdm", access_role_ids: ids })
        : api.put(`/admin/users/${account.user_id}/access-roles`, { access_role_ids: ids }),
    {
      success: promote ? "Akun dijadikan SDM. Sesinya dicabut agar akses baru langsung berlaku." : "Role akun diperbarui.",
      onDone: onClose,
    },
  );

  function toggle(id: string) {
    setSelected((cur) => (cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id]));
  }

  return (
    <Modal
      open
      title={promote ? `Jadikan ${employee.full_name} SDM` : `Role ${employee.full_name}`}
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            Batal
          </Button>
          <Button onClick={() => save.mutate(selected)} loading={save.isPending} disabled={selected.length === 0}>
            {promote ? "Jadikan SDM" : "Simpan"}
          </Button>
        </>
      }
    >
      <p className="mb-3 text-sm text-slate-500">
        Akses akun ini gabungan dari role yang dipilih. Pilih minimal satu role. Isi tiap role diatur di{" "}
        <Link href="/role-akses" className="font-medium text-primary-700 hover:underline">
          Role &amp; akses
        </Link>
        .{promote && " Sesinya dicabut, dan saat masuk lagi wajib mengaktifkan A2F kecuali Anda menjadikannya opsional."}
      </p>
      {roles.isError ? (
        <ErrorState message={roles.error.message} onRetry={() => roles.refetch()} />
      ) : !roles.data ? (
        <Loading />
      ) : (
        <ul className="grid grid-cols-1 gap-2">
          {roles.data.map((r) => (
            <li key={r.id}>
              <Toggle checked={selected.includes(r.id)} onChange={() => toggle(r.id)}>
                <span className="font-medium">{r.name}</span>
                {r.description && <span className="ml-1 text-xs text-slate-500">{r.description}</span>}
              </Toggle>
            </li>
          ))}
        </ul>
      )}
    </Modal>
  );
}
