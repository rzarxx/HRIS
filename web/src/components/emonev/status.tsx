import { Badge } from "@/components/ui/layout";
import type { EmonevPeriod } from "@/lib/types";

/** Status periode e-monev (D80). */
export const EMONEV_STATUS: Record<EmonevPeriod["status"], { label: string; tone: "gray" | "amber" | "green" }> = {
  draft: { label: "Draft", tone: "gray" },
  open: { label: "Dibuka", tone: "amber" },
  closed: { label: "Ditutup", tone: "green" },
};

export function EmonevStatusBadge({ status }: { status: EmonevPeriod["status"] }) {
  const s = EMONEV_STATUS[status];
  return <Badge tone={s.tone}>{s.label}</Badge>;
}

/** Nilai rata-rata 1-5 dengan koma desimal. */
export const score = (v: number | null | undefined) => (v == null ? "-" : v.toLocaleString("id-ID", { minimumFractionDigits: 2, maximumFractionDigits: 2 }));
