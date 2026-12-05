"use client";

import { ArrowDown, ArrowUp, Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { Button, IconButton } from "@/components/ui/button";
import { Field, Input, Textarea } from "@/components/ui/form";
import { Modal } from "@/components/ui/modal";
import { api } from "@/lib/api-client";
import { todayWib } from "@/lib/format";
import { useSave } from "@/lib/hooks";
import type { EmonevPeriod, EmonevPeriodInput } from "@/lib/types";

const MAX_CRITERIA = 20;

type Form = { title: string; description: string; starts_on: string; ends_on: string; criteria: { name: string; description: string }[] };

function initial(p?: EmonevPeriod): Form {
  if (p) {
    return {
      title: p.title,
      description: p.description,
      starts_on: p.starts_on,
      ends_on: p.ends_on,
      criteria: p.criteria.map((c) => ({ name: c.name, description: c.description })),
    };
  }
  const today = todayWib();
  return {
    title: "",
    description: "",
    starts_on: today,
    ends_on: today,
    criteria: [
      { name: "Disiplin", description: "Tepat waktu dan mematuhi aturan kerja." },
      { name: "Kerja sama", description: "Membantu rekan dan mudah diajak bekerja sama." },
      { name: "Tanggung jawab", description: "Menyelesaikan tugas sampai tuntas." },
      { name: "Akhlak", description: "Santun dan menjaga adab dalam bekerja." },
    ],
  };
}

/** Buat atau ubah periode e-monev beserta aspeknya (hanya saat draft). */
export function EmonevPeriodForm({ period, onClose, onSaved }: { period?: EmonevPeriod; onClose: () => void; onSaved: (p: EmonevPeriod) => void }) {
  const [form, setForm] = useState<Form>(() => initial(period));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useSave(
    (v: EmonevPeriodInput) =>
      period ? api.patch<{ data: EmonevPeriod }>(`/admin/emonev/periods/${period.id}`, v) : api.post<{ data: EmonevPeriod }>("/admin/emonev/periods", v),
    { success: period ? "E-monev disimpan." : "E-monev dibuat.", onDone: (res) => onSaved(res.data), onFieldErrors: setErrors },
  );

  const setCriterion = (i: number, patch: Partial<Form["criteria"][number]>) =>
    setForm({ ...form, criteria: form.criteria.map((c, j) => (j === i ? { ...c, ...patch } : c)) });
  const move = (i: number, d: -1 | 1) => {
    const next = [...form.criteria];
    [next[i], next[i + d]] = [next[i + d], next[i]];
    setForm({ ...form, criteria: next });
  };

  function submit() {
    const local: Record<string, string> = {};
    if (!form.title.trim()) local.title = "Judul wajib diisi.";
    if (!form.starts_on) local.starts_on = "Mohon isi tanggal mulai.";
    if (!form.ends_on) local.ends_on = "Mohon isi tenggat.";
    else if (form.ends_on < form.starts_on) local.ends_on = "Tenggat harus sama dengan atau setelah tanggal mulai.";
    const named = form.criteria.filter((c) => c.name.trim());
    if (named.length === 0) local.criteria = "Isi minimal satu aspek penilaian.";
    if (Object.keys(local).length) return setErrors(local);
    save.mutate({ ...form, title: form.title.trim(), criteria: named.map((c) => ({ name: c.name.trim(), description: c.description.trim() })) });
  }

  return (
    <Modal
      open
      title={period ? "Ubah e-monev" : "Buat e-monev"}
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            Batal
          </Button>
          <Button onClick={submit} loading={save.isPending}>
            Simpan
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        <Field label="Judul" htmlFor="emonev-title" error={errors.title} required>
          <Input id="emonev-title" maxLength={120} value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} invalid={!!errors.title} placeholder="Contoh: E-monev Semester 1 2027" />
        </Field>
        <Field label="Keterangan" htmlFor="emonev-desc" error={errors.description} hint="Tampil di aplikasi sebelum Pejuang mulai menilai.">
          <Textarea id="emonev-desc" rows={2} maxLength={1000} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
        </Field>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Mulai" htmlFor="emonev-start" error={errors.starts_on} required>
            <Input id="emonev-start" type="date" value={form.starts_on} onChange={(e) => setForm({ ...form, starts_on: e.target.value })} invalid={!!errors.starts_on} />
          </Field>
          <Field label="Tenggat" htmlFor="emonev-end" error={errors.ends_on} required hint="Informasi untuk Pejuang; kunci lepas saat SDM menutup.">
            <Input id="emonev-end" type="date" value={form.ends_on} onChange={(e) => setForm({ ...form, ends_on: e.target.value })} invalid={!!errors.ends_on} />
          </Field>
        </div>

        <fieldset>
          <legend className="mb-1 text-sm font-medium text-slate-700">
            Aspek yang dinilai <span className="text-red-600">*</span>
          </legend>
          <p className="mb-2 text-xs text-slate-500">Setiap aspek dinilai 1 sampai 5. Paling banyak {MAX_CRITERIA} aspek.</p>
          <ol className="space-y-2">
            {form.criteria.map((c, i) => (
              <li key={i} className="flex gap-2 rounded-md border border-slate-200 p-2">
                <span className="mt-2 w-5 shrink-0 text-right text-sm text-slate-500 tabular-nums">{i + 1}.</span>
                <div className="grid flex-1 gap-2">
                  <Input aria-label={`Nama aspek ${i + 1}`} maxLength={120} value={c.name} onChange={(e) => setCriterion(i, { name: e.target.value })} placeholder="Nama aspek" />
                  <Input aria-label={`Penjelasan aspek ${i + 1}`} maxLength={500} value={c.description} onChange={(e) => setCriterion(i, { description: e.target.value })} placeholder="Penjelasan singkat (opsional)" />
                </div>
                <div className="flex flex-col gap-1">
                  <IconButton label={`Naikkan aspek ${i + 1}`} disabled={i === 0} onClick={() => move(i, -1)}>
                    <ArrowUp className="size-4" />
                  </IconButton>
                  <IconButton label={`Turunkan aspek ${i + 1}`} disabled={i === form.criteria.length - 1} onClick={() => move(i, 1)}>
                    <ArrowDown className="size-4" />
                  </IconButton>
                  <IconButton
                    label={`Hapus aspek ${i + 1}`}
                    disabled={form.criteria.length === 1}
                    onClick={() => setForm({ ...form, criteria: form.criteria.filter((_, j) => j !== i) })}
                  >
                    <Trash2 className="size-4" />
                  </IconButton>
                </div>
              </li>
            ))}
          </ol>
          {errors.criteria && <p className="mt-1 text-xs text-red-600">{errors.criteria}</p>}
          <Button
            variant="secondary"
            size="sm"
            className="mt-2"
            disabled={form.criteria.length >= MAX_CRITERIA}
            onClick={() => setForm({ ...form, criteria: [...form.criteria, { name: "", description: "" }] })}
          >
            <Plus className="size-4" /> Tambah aspek
          </Button>
        </fieldset>
      </div>
    </Modal>
  );
}
