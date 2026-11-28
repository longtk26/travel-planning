import Link from "next/link";
import { ArrowRight, BedDouble } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { TTripDetail } from "@/features/trips/types";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { formatVnd } from "@/lib/format";
import { roomOptionLabel } from "../format";
import type { TStayStrings } from "../strings";
import { StayTypeIcon } from "./StayTypeIcon";

/** Trip page card: the chosen stay at a glance, linking to the stay page (Epic 4). */
export function StaySummary({ detail, lang, strings: s }: { detail: TTripDetail; lang: TLocale; strings: TStayStrings }) {
  const info = detail.stay;
  if (!info.available) return null;
  const st = info.selected;
  const href = routes.tripStay(lang, detail.trip.id);
  return (
    <section aria-labelledby="stay-title" className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-5 shadow-2xs">
      <div className="flex items-center justify-between gap-2">
        <h2 id="stay-title" className="font-mono text-xs font-semibold tracking-[0.14em] uppercase text-muted-foreground">
          {s.trip.summaryTitle}
        </h2>
        <BedDouble className="size-4 text-pine" aria-hidden />
      </div>
      {st ? (
        <div className="flex items-start gap-2 text-sm">
          <StayTypeIcon type={st.type} className="mt-0.5 shrink-0" />
          <span className="flex min-w-0 flex-col gap-0.5">
            <span className="font-semibold text-foreground">{st.name}</span>
            {info.option && <span className="text-xs text-muted-foreground">{roomOptionLabel(info.option, s)}</span>}
            <span className="font-mono text-xs tabular-nums text-muted-foreground">
              {info.booked
                ? `${s.trip.summaryBooked}${info.actual_total_vnd ? ` · ${formatVnd(info.actual_total_vnd)}` : ""}`
                : s.trip.summaryEstimate}
            </span>
          </span>
        </div>
      ) : (
        <p className="text-sm leading-relaxed text-muted-foreground">{s.trip.summaryEmpty}</p>
      )}
      <Button asChild variant={st ? "outline" : "default"} className="h-10 w-full rounded-xl font-semibold">
        <Link href={href}>
          {st ? s.trip.change : s.trip.summaryChoose}
          <ArrowRight data-icon="inline-end" />
        </Link>
      </Button>
    </section>
  );
}
