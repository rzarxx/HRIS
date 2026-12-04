"use client";

import { ArrowLeft, EyeOff, Lock, LockOpen, MessageSquareText, Pencil, Search, ShieldCheck, Trash2 } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useMemo, useState } from "react";
import { EmonevPeriodForm } from "@/components/emonev/period-form";
import { EmonevStatusBadge, score } from "@/components/emonev/status";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/form";
import { Card, EmptyState, ErrorState, Loading, PageHeader } from "@/components/ui/layout";
import { ConfirmDialog, Modal } from "@/components/ui/modal";
import { Table, Td, Th } from "@/components/ui/table";
import { api } from "@/lib/api-client";
import { dateLong, dateTime } from "@/lib/format";
import { useEmonevPeriod, useEmonevProgress, useEmonevResults, useSave } from "@/lib/hooks";
import type { EmonevResult } from "@/lib/types";

const MIN_RATERS = 3;

function PeriodDetail() {
  const id = useSearchParams().get("id");
  const router = useRouter();
  const detail = useEmonevPeriod(id);
  const status = detail.data?.status;
  const progress = useEmonevProgress(id, status === "open" || status === "closed");
  const results = useEmonevResults(id, status === "closed");
  const [editing, setEditing] = useState(false);
  const [confirm, setConfirm] = useState<"open" | "close" | "delete" | null>(null);
  const [q, setQ] = useState("");
  const [comments, setComments] = useState<EmonevResult | null>(null);

  const act = useSave((a: "open" | "close") => api.post(`/admin/emonev/periods/${id}/${a}`), {
    success: confirm === "open" ? "E-monev dibuka. Aplikasi Pejuang terkunci sampai mengisi." : "E-monev ditutup. Hasil bisa dilihat.",
    onDone: () => setConfirm(null),
  });
  const remove = useSave(() => api.del(`/admin/emonev/periods/${id}`), {
    success: "E-monev dihapus.",
    onDone: () => router.push("/emonev"),
  });

  const term = q.trim().toLowerCase();
  const match = (r: { full_name?: string; nip?: string }) => !term || !!r.full_name?.toLowerCase().includes(term) || !!r.nip?.toLowerCase().includes(term);
  const pending = useMemo(() => (progress.data ?? []).filter((r) => !r.submitted && match(r)), [progress.data, term]); // eslint-disable-line react-hooks/exhaustive-deps
  const rows = useMemo(() => (results.data ?? []).filter(match), [results.data, term]); // eslint-disable-line react-hooks/exhaustive-deps

  if (!id) return <EmptyState title="E-monev tidak ditemukan" description="Buka dari daftar E-monev." />;
  if (detail.isPending) return <Loading />;
  if (detail.isError) return <ErrorState message={detail.error.message} onRetry={() => detail.refetch()} />;

  const p = detail.data;
  const draft = p.status === "draft";
  const percent = p.rater_count > 0 ? Math.round((p.submitted_count / p.rater_count) * 100) : 0;

  return (
    <>
      <Link href="/emonev" className="mb-3 inline-flex items-center gap-1 text-sm text-slate-600 hover:text-slate-900">
        <ArrowLeft className="size-4" /> E-monev
      </Link>
      <PageHeader
        title={p.title}
        description={`Jadwal ${dateLong(p.starts_on)} sampai ${dateLong(p.ends_on)}.`}
        actions={
          <div className="flex flex-wrap gap-2">
            {draft && (
              <>
                <Button variant="secondary" onClick={() => setConfirm("delete")} aria-label="Hapus e-monev">
                  <Trash2 className="size-4" />
                </Button>
                <Button variant="secondary" onClick={() => setEditing(true)}>
                  <Pencil className="size-4" /> Ubah
                </Button>
                <Button onClick={() => setConfirm("open")}>
                  <Lock className="size-4" /> Buka e-monev
                </Button>
              </>
            )}
            {p.status === "open" && (
              <Button onClick={() => setConfirm("close")}>
                <LockOpen className="size-4" /> Tutup e-monev
              </Button>
            )}
          </div>
        }
      />

      <div className="mb-4 flex flex-wrap items-center gap-3 text-sm text-slate-600">
        <EmonevStatusBadge status={p.status} />
        {p.opened_at && <span>Dibuka {dateTime(p.opened_at)}</span>}
        {p.closed_at && <span>· Ditutup {dateTime(p.closed_at)}</span>}
      </div>

      <div className="mb-4 flex items-start gap-2 rounded-md border border-slate-200 bg-slate-50 px-3 py-2 text-sm text-slate-700">
        <ShieldCheck className="mt-0.5 size-4 shrink-0 text-primary-700" aria-hidden />
        <span>
          Nilai disimpan sebagai rata-rata tanpa nama penilai; SDM pun tidak bisa melihat siapa memberi nilai berapa. Hasil tampil setelah ditutup, dan disembunyikan bila
          penilainya kurang dari {MIN_RATERS} orang.
        </span>
      </div>

      <div className="grid gap-4 lg:grid-cols-3">
        <Card title="Aspek yang dinilai" className="lg:col-span-1">
          {p.description && <p className="mb-3 text-sm whitespace-pre-line text-slate-600">{p.description}</p>}
          <ol className="space-y-2">
            {p.criteria.map((c, i) => (
              <li key={c.id} className="text-sm">
                <span className="font-medium text-slate-900">
                  {i + 1}. {c.name}
                </span>
                {c.description && <span className="block text-xs text-slate-500">{c.description}</span>}
              </li>
            ))}
          </ol>
          <p className="mt-3 text-xs text-slate-500">Skala 1 sampai 5, ditambah komentar opsional per rekan.</p>
        </Card>

        <Card title="Pengisian" className="lg:col-span-2">
          {draft ? (
            <EmptyState
              title="Belum dibuka"
              description="Saat dibuka, pasangan penilai dibentuk dari susunan organisasi sekarang dan aplikasi Pejuang terkunci sampai e-monev diisi."
            />
          ) : progress.isPending ? (
            <Loading />
          ) : progress.isError ? (
            <ErrorState message={progress.error.message} onRetry={() => progress.refetch()} />
          ) : (
            <div className="space-y-4">
              <div>
                <div className="flex items-baseline justify-between text-sm">
                  <span className="text-slate-600">Sudah mengisi</span>
                  <span className="font-semibold text-slate-900 tabular-nums">
                    {p.submitted_count} dari {p.rater_count} ({percent}%)
                  </span>
                </div>
                <div className="mt-1.5 h-2 overflow-hidden rounded-full bg-slate-100" role="progressbar" aria-valuenow={percent} aria-valuemin={0} aria-valuemax={100} aria-label="Progres pengisian">
                  <div className="h-full rounded-full bg-primary-600" style={{ width: `${percent}%` }} />
                </div>
              </div>
              {p.submitted_count < p.rater_count && (
                <div>
                  <p className="mb-2 text-sm font-medium text-slate-700">Belum mengisi ({p.rater_count - p.submitted_count})</p>
                  <ul className="max-h-72 divide-y divide-slate-100 overflow-y-auto rounded-md border border-slate-200">
                    {pending.map((r) => (
                      <li key={r.employee_id} className="flex items-center justify-between gap-3 px-3 py-2 text-sm">
                        <span className="font-medium text-slate-900">{r.full_name}</span>
                        <span className="text-right text-xs text-slate-500">
                          {r.division_name} · {r.subdivision_name}
                        </span>
                      </li>
                    ))}
                    {pending.length === 0 && <li className="px-3 py-2 text-sm text-slate-500">Tidak ada yang cocok dengan pencarian.</li>}
                  </ul>
                </div>
              )}
            </div>
          )}
        </Card>
      </div>

      {(p.status !== "draft") && (
        <div className="relative mt-4 max-w-sm">
          <Search className="pointer-events-none absolute top-2.5 left-3 size-4 text-slate-400" aria-hidden />
          <Input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Cari nama atau NIPY" aria-label="Cari Pejuang" className="pl-9" />
        </div>
      )}

      {p.status === "closed" && (
        <Card title="Hasil per Pejuang" className="mt-4" bodyClassName="">
          {results.isPending ? (
            <Loading />
          ) : results.isError ? (
            <ErrorState message={results.error.message} onRetry={() => results.refetch()} />
          ) : rows.length === 0 ? (
            <EmptyState title="Tidak ada hasil" description="Ubah kata pencarian." />
          ) : (
            <Table>
              <thead>
                <tr>
                  <Th>Nama</Th>
                  <Th align="right">Penilai</Th>
                  <Th align="right">Rata-rata</Th>
                  {p.criteria.map((c) => (
                    <Th key={c.id} align="right">
                      {c.name}
                    </Th>
                  ))}
                  <Th align="right">Komentar</Th>
                </tr>
              </thead>
              <tbody>
                {rows.map((r) => (
                  <tr key={r.employee_id} className="hover:bg-slate-50">
                    <Td className="whitespace-nowrap">
                      <span className="font-medium text-slate-900">{r.full_name}</span>
                      <span className="block text-xs text-slate-500">
                        {r.nip} · {r.subdivision_name}
                      </span>
                    </Td>
                    <Td align="right" className="tabular-nums">{r.rater_count}</Td>
                    {r.hidden ? (
                      <Td colSpan={p.criteria.length + 2} align="right" className="text-xs text-slate-500">
                        <span className="inline-flex items-center gap-1">
                          <EyeOff className="size-3.5" aria-hidden /> Disembunyikan, penilai kurang dari {MIN_RATERS}
                        </span>
                      </Td>
                    ) : (
                      <>
                        <Td align="right" className="font-semibold tabular-nums text-slate-900">{score(r.overall)}</Td>
                        {p.criteria.map((c) => (
                          <Td key={c.id} align="right" className="tabular-nums">
                            {score(r.scores.find((s) => s.criterion_id === c.id)?.average)}
                          </Td>
                        ))}
                        <Td align="right">
                          {r.comments.length > 0 ? (
                            <Button variant="ghost" size="sm" onClick={() => setComments(r)} aria-label={`Komentar untuk ${r.full_name}`}>
                              <MessageSquareText className="size-4" /> {r.comments.length}
                            </Button>
                          ) : (
                            <span className="text-slate-400">-</span>
                          )}
                        </Td>
                      </>
                    )}
                  </tr>
                ))}
              </tbody>
            </Table>
          )}
        </Card>
      )}

      {editing && <EmonevPeriodForm period={p} onClose={() => setEditing(false)} onSaved={() => setEditing(false)} />}

      <Modal open={!!comments} title={`Komentar untuk ${comments?.full_name ?? ""}`} onClose={() => setComments(null)}>
        <p className="mb-3 text-xs text-slate-500">Tanpa nama penilai, diurutkan menurut isi.</p>
        <ul className="space-y-2">
          {comments?.comments.map((c, i) => (
            <li key={i} className="rounded-md bg-slate-50 px-3 py-2 text-sm whitespace-pre-line text-slate-800">
              {c}
            </li>
          ))}
        </ul>
      </Modal>

      <ConfirmDialog
        open={confirm === "open"}
        title="Buka e-monev?"
        confirmLabel="Buka"
        message={
          <>
            Pasangan penilai dibentuk dari susunan organisasi sekarang dan aspek tidak bisa diubah lagi. Sejak dibuka, <strong className="text-slate-800">aplikasi semua Pejuang terkunci</strong>{" "}
            sampai mereka mengisi e-monev. Pastikan aplikasi Pejuang sudah versi terbaru.
          </>
        }
        loading={act.isPending}
        onConfirm={() => act.mutate("open")}
        onClose={() => setConfirm(null)}
      />
      <ConfirmDialog
        open={confirm === "close"}
        title="Tutup e-monev?"
        confirmLabel="Tutup"
        message={
          <>
            {p.rater_count - p.submitted_count > 0 && `${p.rater_count - p.submitted_count} Pejuang belum mengisi dan tidak bisa mengisi lagi. `}
            Kunci aplikasi terlepas dan hasil tampil untuk SDM dan Pejuang yang dinilai. E-monev yang ditutup tidak bisa dibuka lagi.
          </>
        }
        loading={act.isPending}
        onConfirm={() => act.mutate("close")}
        onClose={() => setConfirm(null)}
      />
      <ConfirmDialog
        open={confirm === "delete"}
        title="Hapus e-monev?"
        message={<>E-monev {p.title} beserta aspeknya akan dihapus.</>}
        loading={remove.isPending}
        onConfirm={() => remove.mutate(undefined)}
        onClose={() => setConfirm(null)}
      />
    </>
  );
}

export default function EmonevPeriodPage() {
  return (
    <Suspense fallback={<Loading />}>
      <PeriodDetail />
    </Suspense>
  );
}
