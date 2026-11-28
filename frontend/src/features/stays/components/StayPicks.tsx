"use client";

import Link from "next/link";
import { Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { TLocale } from "@/i18n/config";
import { formatNumber, formatVndShort } from "@/lib/format";
import type { TStayStrings } from "../strings";
import type { TStay } from "../types";
import { StayTypeIcon } from "./StayTypeIcon";

type StayPicksProps = {
  stays: TStay[];
  lang: TLocale;
  href: string;
  disabled: boolean;
  onChoose: (stayId: string) => void;
  strings: TStayStrings;
};

/** The top 3 stays inside the itinerary's check-in block (E4-S2), each one tap away. */
export function StayPicks({ stays, lang, href, disabled, onChoose, strings: s }: StayPicksProps) {
  return (
    <div className="mt-2 flex flex-col gap-2">
      <span className="font-mono text-[0.68rem] font-medium tracking-[0.1em] uppercase text-muted-foreground">{s.trip.topPicks}</span>
      <ul className="flex flex-col gap-1.5">
        {stays.map((st) => (
          <li key={st.id} className="flex flex-col gap-1 rounded-lg border border-border bg-background px-2.5 py-2">
            <span className="flex items-start gap-2">
              <StayTypeIcon type={st.type} className="mt-0.5 shrink-0" />
              <span className="line-clamp-2 min-w-0 text-sm font-medium text-foreground">{st.name}</span>
            </span>
            <span className="flex flex-wrap items-center gap-x-2 gap-y-1 pl-6 font-mono text-[0.7rem] tabular-nums text-muted-foreground">
              {st.rating != null && (
                <span className="inline-flex items-center gap-0.5">
                  <Star className="size-3 fill-ochre text-ochre" aria-hidden />
                  {formatNumber(lang, st.rating, 1)}
                </span>
              )}
              <span className="whitespace-nowrap">
                ~{formatVndShort(st.price_per_night.min)}–{formatVndShort(st.price_per_night.max)}
                {s.perNight}
              </span>
              {st.area && <span className="font-sans">{st.area.name}</span>}
              <Button size="sm" className="ml-auto h-8 shrink-0 rounded-lg px-3 font-sans font-semibold" disabled={disabled} onClick={() => onChoose(st.id)}>
                {s.trip.choose}
              </Button>
            </span>
          </li>
        ))}
      </ul>
      <Link href={href} className="w-fit text-xs font-semibold text-primary hover:text-primary/80">
        {s.trip.seeAll} →
      </Link>
    </div>
  );
}
