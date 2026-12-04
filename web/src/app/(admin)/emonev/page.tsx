"use client";

import { ChevronRight, Plus } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { EmonevPeriodForm } from "@/components/emonev/period-form";
import { EmonevStatusBadge } from "@/components/emonev/status";
import { Button } from "@/components/ui/button";
import { Card, EmptyState, ErrorState, Loading, PageHeader } from "@/components/ui/layout";
import { Table, Td, Th } from "@/components/ui/table";
import { dateLong } from "@/lib/format";
import { useEmonevPeriods } from "@/lib/hooks";

export default function EmonevPage() {
  const list = useEmonevPeriods();
  const router = useRouter();
  const [creating, setCreating] = useState(false);

  return (
    <>
      <PageHeader
        title="E-monev"
        description="Penilaian 360 derajat yang rahasia: Pejuang menilai rekan satu subdiv, kadiv menilai dan dinilai anggota divisinya. Selama dibuka, aplikasi Pejuang terkunci sampai e-monev diisi."
        actions={
          <Button onClick={() => setCreating(true)}>
            <Plus className="size-4" /> Buat e-monev
          </Button>
        }
      />
      <Card bodyClassName="">
        {list.isPending ? (
          <Loading />
        ) : list.isError ? (
          <ErrorState message={list.error.message} onRetry={() => list.refetch()} />
        ) : list.data.length === 0 ? (
          <EmptyState title="Belum ada e-monev" description="Buat e-monev, atur aspek yang dinilai, lalu buka saat siap." />
        ) : (
          <Table actions="always">
            <thead>
              <tr>
                <Th>Judul</Th>
                <Th>Jadwal</Th>
                <Th>Status</Th>
                <Th align="right">Sudah mengisi</Th>
                <Th align="right">
                  <span className="sr-only">Buka</span>
                </Th>
              </tr>
            </thead>
            <tbody>
              {list.data.map((p) => (
                <tr key={p.id} className="hover:bg-slate-50">
                  <Td className="font-medium text-slate-900">
                    <Link href={`/emonev/periode?id=${p.id}`} className="hover:underline">
                      {p.title}
                    </Link>
                  </Td>
                  <Td className="whitespace-nowrap">
                    {dateLong(p.starts_on)} sampai {dateLong(p.ends_on)}
                  </Td>
                  <Td>
                    <EmonevStatusBadge status={p.status} />
                  </Td>
                  <Td align="right" className="tabular-nums whitespace-nowrap">
                    {p.status === "draft" ? "-" : `${p.submitted_count} dari ${p.rater_count}`}
                  </Td>
                  <Td align="right">
                    <Link
                      href={`/emonev/periode?id=${p.id}`}
                      aria-label={`Buka ${p.title}`}
                      className="inline-flex size-8 items-center justify-center rounded-md text-slate-500 hover:bg-slate-100"
                    >
                      <ChevronRight className="size-4" />
                    </Link>
                  </Td>
                </tr>
              ))}
            </tbody>
          </Table>
        )}
      </Card>

      {creating && (
        <EmonevPeriodForm
          onClose={() => setCreating(false)}
          onSaved={(p) => {
            setCreating(false);
            router.push(`/emonev/periode?id=${p.id}`);
          }}
        />
      )}
    </>
  );
}
