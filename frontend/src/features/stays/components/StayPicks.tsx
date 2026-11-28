"use client";

import Link from "next/link";
import { ChevronRight, Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { TLocale } from "@/i18n/config";
import { formatNumber, formatVndShort } from "@/lib/format";
import type { TStayStrings } from "../strings";
import type { TStay } from "../types";
import { BookingLinks } from "./BookingLinks";
import { StayTypeIcon } from "./StayTypeIcon";

type StayPicksProps = {
  stays: TStay[];
  lang: TLocale;
  href: string;
  disabled: boolean;
  onChoose: (stayId: string) => void;
  onInspect?: (stay: TStay) => void;
  strings: TStayStrings;
};

/** The top stays inside the itinerary's check-in block (E4-S2), with 1-tap Choose, detail sheet & Booking.com/Agoda/Traveloka links. */
export function StayPicks({ stays, lang, href, disabled, onChoose, onInspect, strings: s }: StayPicksProps) {
  return (
    <div className="ticket-divider flex flex-col gap-1.5 pt-2.5">
      <div className="flex items-center justify-between gap-2">
        <span className="font-mono text-[0.68rem] font-medium tracking-[0.1em] uppercase text-muted-foreground">
          {s.trip.topPicks}
        </span>
        <Link
          href={href}
          className="inline-flex min-h-8 items-center text-xs font-semibold text-primary hover:text-primary/80 sm:min-h-0"
        >
          {s.trip.seeAll} →
        </Link>
      </div>

      <ul className="divide-y divide-border/75">
        {stays.map((st) => {
          const meta = (
            <span className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 font-mono text-[0.72rem] tabular-nums text-muted-foreground">
              {st.rating != null && (
                <span className="inline-flex items-center gap-0.5 text-foreground">
                  <Star className="size-3 fill-ochre text-ochre" aria-hidden />
                  {formatNumber(lang, st.rating, 1)}
                </span>
              )}
              <span className="whitespace-nowrap">
                ~{formatVndShort(st.price_per_night.min)}–{formatVndShort(st.price_per_night.max)}
                {s.perNight}
              </span>
              {st.area && <span className="font-sans">{st.area.name}</span>}
            </span>
          );

          return (
            <li key={st.id} className="flex flex-col gap-2 py-2.5 first:pt-1 last:pb-0">
              <div className="flex items-start justify-between gap-3">
                {onInspect ? (
                  <button
                    type="button"
                    onClick={() => onInspect(st)}
                    className="group/stay flex min-w-0 flex-1 items-start gap-2 rounded-lg text-left focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
                  >
                    <StayTypeIcon type={st.type} className="mt-0.5 shrink-0" />
                    <span className="min-w-0 flex-1">
                      <span className="flex items-center gap-1 text-sm leading-snug font-semibold text-foreground transition-colors group-hover/stay:text-primary">
                        <span className="line-clamp-2 min-w-0">{st.name}</span>
                        <ChevronRight
                          className="size-3.5 shrink-0 text-muted-foreground transition-transform group-hover/stay:translate-x-0.5 group-hover/stay:text-primary"
                          aria-hidden
                        />
                      </span>
                      {meta}
                    </span>
                  </button>
                ) : (
                  <div className="flex min-w-0 flex-1 items-start gap-2">
                    <StayTypeIcon type={st.type} className="mt-0.5 shrink-0" />
                    <div className="min-w-0 flex-1">
                      <span className="line-clamp-2 block text-sm leading-snug font-semibold text-foreground">{st.name}</span>
                      {meta}
                    </div>
                  </div>
                )}

                <Button
                  variant="outline"
                  size="sm"
                  className="h-9 shrink-0 rounded-lg border-primary/50 bg-card px-3 font-sans font-semibold text-primary hover:border-primary hover:bg-primary hover:text-primary-foreground sm:h-8"
                  disabled={disabled}
                  onClick={() => onChoose(st.id)}
                >
                  {s.trip.choose}
                </Button>
              </div>

              {st.booking.length > 0 && (
                <BookingLinks links={st.booking} labels={s.book} hint={s.bookHint} size="compact" className="sm:pl-6" />
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}
