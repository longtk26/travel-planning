"use client";

import { Check, Sparkles, TriangleAlert } from "lucide-react";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";
import { formatPriceRange } from "../format";
import type { TTransportStrings } from "../strings";
import type { TLocalEstimate, TLocalMode } from "../types";
import { TransportIcon } from "./TransportIcon";

type LocalEstimateCardsProps = {
  estimates: TLocalEstimate[];
  selected: TLocalMode | "";
  onSelect: (mode: TLocalMode) => void;
  strings: TTransportStrings;
};

/** Local transport options for the trip with full-trip costs, the recommended one first (E3-S2). */
export function LocalEstimateCards({ estimates, selected, onSelect, strings: s }: LocalEstimateCardsProps) {
  const sorted = [...estimates].sort((a, b) => Number(b.recommended) - Number(a.recommended));
  return (
    <ul className="grid gap-3 md:grid-cols-2" role="radiogroup">
      {sorted.map((e) => {
        const active = selected === e.mode;
        return (
          <li key={e.mode}>
            <button
              type="button"
              role="radio"
              aria-checked={active}
              onClick={() => onSelect(e.mode)}
              className={cn(
                "flex h-full w-full flex-col gap-3 rounded-2xl border bg-card p-4 text-left transition-colors hover:border-foreground/40 focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
                active ? "border-foreground shadow-2xs" : "border-border",
              )}
            >
              <span className="flex items-start justify-between gap-2">
                <span className="flex items-center gap-2 text-sm font-semibold text-foreground">
                  <TransportIcon mode={e.mode} />
                  {s.localModes[e.mode]}
                </span>
                {active ? (
                  <span className="inline-flex items-center gap-1 rounded-md bg-foreground px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-background">
                    <Check className="size-3" aria-hidden />
                    {s.trip.selected}
                  </span>
                ) : (
                  e.recommended && (
                    <span className="inline-flex items-center gap-1 rounded-md bg-secondary px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-secondary-foreground">
                      <Sparkles className="size-3" aria-hidden />
                      {s.trip.recommended}
                    </span>
                  )
                )}
              </span>
              <span className="flex flex-wrap items-baseline justify-between gap-2">
                <span className="font-mono text-xs tabular-nums text-muted-foreground">
                  {t(s.fleet, { count: e.vehicles, vehicle: s.vehicles[e.vehicle] })}
                  {e.per_day && ` · ${formatPriceRange(e.per_day)}${s.perDay}`}
                  {e.rides > 0 && ` · ${t(s.trip.rides, { count: e.rides })}`}
                </span>
                <span className="flex flex-col items-end">
                  <span className="font-mono text-sm font-semibold tabular-nums text-foreground">{formatPriceRange(e.per_person)}</span>
                  <span className="text-[0.7rem] text-muted-foreground">
                    {s.perPerson} · {s.trip.wholeTrip} {formatPriceRange(e.total)}
                  </span>
                </span>
              </span>
              {e.recommended && e.reasons.length > 0 && (
                <span className="text-xs leading-relaxed text-foreground">
                  {e.reasons.map((r) => (s.reasons as Record<string, string>)[r] ?? r).join(" · ")}
                </span>
              )}
              {e.warnings.length > 0 && (
                <span className="flex flex-col gap-1">
                  {e.warnings.map((w) => (
                    <span key={w} className="flex items-start gap-1.5 rounded-lg bg-ochre-soft px-2 py-1 text-xs text-foreground">
                      <TriangleAlert className="mt-px size-3.5 shrink-0 text-ochre" aria-hidden />
                      {(s.warnings as Record<string, string>)[w] ?? w}
                    </span>
                  ))}
                </span>
              )}
              {e.requirements.length > 0 && (
                <span className="flex flex-wrap gap-1.5">
                  {e.requirements.map((r) => (
                    <span key={r} className="rounded-md bg-muted px-2 py-0.5 text-[0.7rem] text-muted-foreground">
                      {(s.requirements as Record<string, string>)[r] ?? r}
                    </span>
                  ))}
                </span>
              )}
            </button>
          </li>
        );
      })}
    </ul>
  );
}
