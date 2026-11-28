"use client";

import Link from "next/link";
import { ArrowRight, BedDouble, ChevronRight, MapPin, Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { TTripDetail } from "@/features/trips/types";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { formatNumber, formatVnd, formatVndShort } from "@/lib/format";
import { roomOptionLabel } from "../format";
import type { TStayStrings } from "../strings";
import type { TStay } from "../types";
import { BookingLinks } from "./BookingLinks";
import { StayTypeIcon } from "./StayTypeIcon";

type StaySummaryProps = {
  detail: TTripDetail;
  lang: TLocale;
  strings: TStayStrings;
  onInspectStay?: (stay: TStay) => void;
};

/** Trip page card: the chosen stay (or top stay list) with direct Booking.com/Agoda/Traveloka links (Epic 4). */
export function StaySummary({ detail, lang, strings: s, onInspectStay }: StaySummaryProps) {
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
        <div className="flex flex-col gap-3">
          <div className="flex items-start gap-2.5 text-sm">
            <StayTypeIcon type={st.type} className="mt-0.5 shrink-0" />
            <div className="flex min-w-0 flex-1 flex-col gap-0.5">
              {onInspectStay ? (
                <button
                  type="button"
                  onClick={() => onInspectStay(st)}
                  className="group flex items-center gap-1 text-left font-semibold text-foreground hover:text-primary focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
                >
                  <span className="truncate">{st.name}</span>
                  <ChevronRight className="size-3.5 shrink-0 text-muted-foreground group-hover:text-primary" aria-hidden />
                </button>
              ) : (
                <span className="font-semibold text-foreground">{st.name}</span>
              )}
              <span className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted-foreground">
                {st.rating != null && (
                  <span className="inline-flex items-center gap-0.5 font-mono tabular-nums text-foreground">
                    <Star className="size-3 fill-ochre text-ochre" aria-hidden />
                    {formatNumber(lang, st.rating, 1)}
                  </span>
                )}
                {st.area && (
                  <span className="inline-flex items-center gap-1">
                    <MapPin className="size-3" aria-hidden />
                    {st.area.name}
                  </span>
                )}
              </span>
              {info.option && <span className="text-xs text-muted-foreground">{roomOptionLabel(info.option, s)}</span>}
              <span className="font-mono text-xs tabular-nums text-muted-foreground">
                {info.booked
                  ? `${s.trip.summaryBooked}${info.actual_total_vnd ? ` · ${formatVnd(info.actual_total_vnd)}` : ""}`
                  : s.trip.summaryEstimate}
              </span>
            </div>
          </div>

          {!info.booked && st.booking.length > 0 && (
            <div className="ticket-divider flex flex-col gap-2 pt-3">
              <span className="text-xs font-medium text-muted-foreground">{s.trip.bookOnline}</span>
              <BookingLinks links={st.booking} labels={s.book} hint={s.bookHint} size="compact" />
            </div>
          )}
        </div>
      ) : info.top.length > 0 ? (
        <div className="flex flex-col gap-2">
          <p className="text-xs leading-relaxed text-muted-foreground">{s.trip.summaryEmpty}</p>
          <ul className="ticket-divider divide-y divide-border/75 pt-1">
            {info.top.slice(0, 3).map((pick) => (
              <li key={pick.id} className="flex flex-col gap-1.5 py-2.5 last:pb-0">
                {onInspectStay ? (
                  <button
                    type="button"
                    onClick={() => onInspectStay(pick)}
                    className="group flex items-start justify-between gap-2 text-left focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
                  >
                    <span className="min-w-0">
                      <span className="line-clamp-1 block text-xs font-semibold text-foreground group-hover:text-primary">
                        {pick.name}
                      </span>
                      <span className="flex flex-wrap items-center gap-x-2 font-mono text-[0.68rem] tabular-nums text-muted-foreground">
                        {pick.rating != null && (
                          <span className="inline-flex items-center gap-0.5 text-foreground">
                            <Star className="size-3 fill-ochre text-ochre" aria-hidden />
                            {formatNumber(lang, pick.rating, 1)}
                          </span>
                        )}
                        <span>
                          ~{formatVndShort(pick.price_per_night.min)}–{formatVndShort(pick.price_per_night.max)}
                          {s.perNight}
                        </span>
                      </span>
                    </span>
                    <ChevronRight className="mt-0.5 size-3.5 shrink-0 text-muted-foreground group-hover:text-primary" aria-hidden />
                  </button>
                ) : (
                  <div>
                    <span className="line-clamp-1 block text-xs font-semibold text-foreground">{pick.name}</span>
                    <span className="font-mono text-[0.68rem] tabular-nums text-muted-foreground">
                      ~{formatVndShort(pick.price_per_night.min)}–{formatVndShort(pick.price_per_night.max)}
                      {s.perNight}
                    </span>
                  </div>
                )}
                {pick.booking.length > 0 && (
                  <BookingLinks links={pick.booking} labels={s.book} hint={s.bookHint} size="compact" />
                )}
              </li>
            ))}
          </ul>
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
