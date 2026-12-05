"use client";

import { Pencil, Plus, Trash2 } from "lucide-react";
import { Fragment, useMemo, useState } from "react";
import { Button, IconButton } from "@/components/ui/button";
import { Field, Input, Select, Toggle } from "@/components/ui/form";
import { Card, ErrorState, Loading, PageHeader } from "@/components/ui/layout";
import { ConfirmDialog, Modal } from "@/components/ui/modal";
import { Table, Td, Th } from "@/components/ui/table";
import { api } from "@/lib/api-client";
import { useAccessRoles, useMe, usePermissionCatalog, useSave } from "@/lib/hooks";
import type { AccessRole, PermissionCatalogItem } from "@/lib/types";

type Key = PermissionCatalogItem["key"];

/** Menyalakan key beserta semua akses yang dibutuhkannya. */
function withRequired(keys: Set<Key>, key: Key, catalog: PermissionCatalogItem[]) {
  keys.add(key);
  for (const r of catalog.find((c) => c.key === key)?.requires ?? []) if (!keys.has(r)) withRequired(keys, r, catalog);
}

/** Mematikan key beserta semua akses yang bergantung padanya. */
function withoutDependents(keys: Set<Key>, key: Key, catalog: PermissionCatalogItem[]) {
  keys.delete(key);
  for (const c of catalog) if (keys.has(c.key) && c.requires.includes(key)) withoutDependents(keys, c.key, catalog);
}

const sameSet = (a: readonly string[], b: readonly string[]) => a.length === b.length && a.every((k) => b.includes(k));

/** Role & akses (D81): super admin membuat role dan menyalakan akses per role lewat toggle. */
export default function AccessRolesPage() {
  const me = useMe();
  const allowed = me.data?.permissions.includes("account:manage") ?? false;
  const roles = useAccessRoles(allowed);
  const catalog = usePermissionCatalog(allowed);
  const [draft, setDraft] = useState<Record<string, Key[]>>({});
  const [confirm, setConfirm] = useState(false);
  const [editing, setEditing] = useState<AccessRole | "new" | null>(null);
  const [deleting, setDeleting] = useState<AccessRole | null>(null);

  const groups = useMemo(() => {
    const out: { name: string; items: PermissionCatalogItem[] }[] = [];
    for (const c of catalog.data ?? []) {
      const g = out.find((x) => x.name === c.group);
      if (g) g.items.push(c);
      else out.push({ name: c.group, items: [c] });
    }
    return out;
  }, [catalog.data]);

  const label = (k: string) => catalog.data?.find((c) => c.key === k)?.label ?? k;
  const keysOf = (r: AccessRole) => draft[r.id] ?? r.permissions;
  const changed = (roles.data ?? []).filter((r) => !r.is_full && draft[r.id] && !sameSet(draft[r.id], r.permissions));

  function toggle(r: AccessRole, key: Key, on: boolean) {
    const keys = new Set(keysOf(r));
    if (on) withRequired(keys, key, catalog.data ?? []);
    else withoutDependents(keys, key, catalog.data ?? []);
    setDraft((d) => ({ ...d, [r.id]: [...keys] }));
  }

  const save = useSave(
    () => Promise.all(changed.map((r) => api.patch(`/admin/access-roles/${r.id}`, { name: r.name, description: r.description, permissions: draft[r.id] }))),
    {
      success: "Akses role disimpan dan langsung berlaku.",
      onDone: () => {
        setDraft({});
        setConfirm(false);
      },
    },
  );
  const remove = useSave((id: string) => api.del(`/admin/access-roles/${id}`), { success: "Role dihapus.", onDone: () => setDeleting(null) });

  if (me.data && !allowed) return <ErrorState message="Halaman ini khusus super admin." />;
  const error = roles.error ?? catalog.error;

  return (
    <>
      <PageHeader
        title="Role & akses"
        description="Buat role untuk akun admin web dan nyalakan akses yang boleh dipakainya. Perubahan langsung berlaku tanpa keluar."
        actions={
          <Button onClick={() => setEditing("new")} disabled={!roles.data}>
            <Plus className="size-4" aria-hidden /> Tambah role
          </Button>
        }
      />
      <Card>
        {error ? (
          <ErrorState message={error.message} onRetry={() => (roles.refetch(), catalog.refetch())} />
        ) : !roles.data || !catalog.data ? (
          <Loading />
        ) : (
          <Table stack={false}>
            <thead>
              <tr>
                <Th className="min-w-64">Akses</Th>
                {roles.data.map((r) => (
                  <Th key={r.id} align="center" className="min-w-36">
                    <div className="flex flex-col items-center gap-1 normal-case">
                      <span className="text-sm font-semibold text-slate-900">{r.name}</span>
                      <span className="text-xs font-normal text-slate-500">{r.account_count} akun</span>
                      <div className="flex">
                        <IconButton label={`Ubah nama ${r.name}`} onClick={() => setEditing(r)}>
                          <Pencil className="size-4" />
                        </IconButton>
                        {!r.is_full && (
                          <IconButton
                            label={r.account_count > 0 ? `${r.name} masih dipakai ${r.account_count} akun` : `Hapus ${r.name}`}
                            disabled={r.account_count > 0}
                            onClick={() => setDeleting(r)}
                            className="hover:text-red-600"
                          >
                            <Trash2 className="size-4" />
                          </IconButton>
                        )}
                      </div>
                    </div>
                  </Th>
                ))}
              </tr>
            </thead>
            <tbody>
              {groups.map((g) => (
                <Fragment key={g.name}>
                  <tr>
                    <Td colSpan={roles.data.length + 1} className="bg-slate-50 text-xs font-semibold tracking-wide text-slate-500 uppercase">
                      {g.name}
                    </Td>
                  </tr>
                  {g.items.map((c) => (
                    <tr key={c.key}>
                      <Td>
                        <p className="font-medium text-slate-900">{c.label}</p>
                        <p className="text-xs text-slate-500">{c.description}</p>
                        {c.requires.length > 0 && <p className="text-xs text-slate-400">Butuh: {c.requires.map(label).join(", ")}</p>}
                      </Td>
                      {roles.data.map((r) => (
                        <Td key={r.id} align="center">
                          <Toggle checked={keysOf(r).includes(c.key)} disabled={r.is_full} onChange={(on) => toggle(r, c.key, on)}>
                            <span className="sr-only">
                              {c.label} untuk {r.name}
                            </span>
                          </Toggle>
                        </Td>
                      ))}
                    </tr>
                  ))}
                </Fragment>
              ))}
            </tbody>
          </Table>
        )}
      </Card>

      {changed.length > 0 && (
        <div className="sticky bottom-4 z-10 mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white px-4 py-3 shadow-lg">
          <p className="text-sm text-slate-700">{changed.length} role berubah dan belum disimpan.</p>
          <div className="flex gap-2">
            <Button variant="secondary" onClick={() => setDraft({})}>
              Batalkan
            </Button>
            <Button onClick={() => setConfirm(true)}>Simpan perubahan</Button>
          </div>
        </div>
      )}

      {confirm && (
        <ConfirmDialog
          open
          title="Simpan perubahan akses?"
          confirmLabel="Simpan"
          loading={save.isPending}
          message={
            <ul className="space-y-2">
              {changed.map((r) => {
                const added = draft[r.id].filter((k) => !r.permissions.includes(k));
                const removed = r.permissions.filter((k) => !draft[r.id].includes(k));
                return (
                  <li key={r.id}>
                    <span className="font-medium">{r.name}</span> ({r.account_count} akun)
                    {added.length > 0 && <span className="block text-emerald-700">+ {added.map(label).join(", ")}</span>}
                    {removed.length > 0 && <span className="block text-red-700">− {removed.map(label).join(", ")}</span>}
                  </li>
                );
              })}
            </ul>
          }
          onConfirm={() => save.mutate(undefined)}
          onClose={() => setConfirm(false)}
        />
      )}

      {editing && roles.data && <RoleForm role={editing === "new" ? null : editing} roles={roles.data} onClose={() => setEditing(null)} />}

      {deleting && (
        <ConfirmDialog
          open
          title={`Hapus role ${deleting.name}?`}
          message="Role ini tidak dipakai akun mana pun. Penghapusan tidak bisa dibatalkan."
          loading={remove.isPending}
          onConfirm={() => remove.mutate(deleting.id)}
          onClose={() => setDeleting(null)}
        />
      )}
    </>
  );
}

/** Buat role baru (boleh menyalin toggle role lain) atau ganti nama dan keterangan role. */
function RoleForm({ role, roles, onClose }: { role: AccessRole | null; roles: AccessRole[]; onClose: () => void }) {
  const [name, setName] = useState(role?.name ?? "");
  const [description, setDescription] = useState(role?.description ?? "");
  const [copyFrom, setCopyFrom] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useSave(
    () => {
      const body = { name: name.trim(), description: description.trim() };
      if (role) return api.patch(`/admin/access-roles/${role.id}`, body);
      return api.post("/admin/access-roles", { ...body, permissions: roles.find((r) => r.id === copyFrom)?.permissions ?? [] });
    },
    { success: role ? "Role diperbarui." : "Role dibuat. Nyalakan aksesnya di tabel.", onDone: onClose, onFieldErrors: setErrors },
  );

  function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      setErrors({ name: "Nama role wajib diisi." });
      return;
    }
    setErrors({});
    save.mutate(undefined);
  }

  return (
    <Modal
      open
      title={role ? `Ubah ${role.name}` : "Tambah role"}
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            Batal
          </Button>
          <Button type="submit" form="role-form" loading={save.isPending}>
            Simpan
          </Button>
        </>
      }
    >
      <form id="role-form" onSubmit={submit} noValidate className="flex flex-col gap-4">
        <Field label="Nama role" htmlFor="role-name" error={errors.name} required>
          <Input id="role-name" value={name} maxLength={60} onChange={(e) => setName(e.target.value)} invalid={!!errors.name} placeholder="Akuntansi" />
        </Field>
        <Field label="Keterangan" htmlFor="role-description" error={errors.description}>
          <Input id="role-description" value={description} maxLength={300} onChange={(e) => setDescription(e.target.value)} placeholder="Ubar dan kasbon" />
        </Field>
        {!role && (
          <Field label="Salin akses dari" htmlFor="role-copy" hint="Kosongkan untuk mulai tanpa akses.">
            <Select id="role-copy" value={copyFrom} onChange={(e) => setCopyFrom(e.target.value)}>
              <option value="">Tanpa akses</option>
              {roles.map((r) => (
                <option key={r.id} value={r.id}>
                  {r.name}
                </option>
              ))}
            </Select>
          </Field>
        )}
        {errors.permissions && <p className="text-xs text-red-600">{errors.permissions}</p>}
      </form>
    </Modal>
  );
}
