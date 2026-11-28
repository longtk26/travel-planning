import Link from "next/link";
import { MapPin, Route, Sparkles } from "lucide-react";
import { t } from "@/i18n/translate";
import { formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { TStayStrings } from "../strings";
import type { TArea } from "../types";

type AreaCardsProps = {
  areas: TArea[];
  strings: TStayStrings;
  selected?: string;
  /** Public page: each card links to the area filter. */
  hrefFor?: (code: string) => string;
  /** Trip page: each card toggles the area filter. */
  onSelect?: (code: string) => void;
};

function range(min: number, max: number) {
  return min === max ? formatVnd(min) : `${formatVnd(min)} – ${formatVnd(max)}`;
}

/** Area guide (E4-S1): what each area is like, its typical price and, with an itinerary, the travel it implies. */
export function AreaCards({ areas, strings: s, selected, hrefFor, onSelect }: AreaCardsProps) {
  return (
    <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      {areas.map((a) => {
        const active = selected === a.code;
        const body = (
          <>
            <span className="flex items-start justify-between gap-2">
              <span className="flex items-center gap-1.5 text-sm font-semibold text-foreground">
                <MapPin className="size-4 text-primary" aria-hidden />
                {a.name}
              </span>
              {a.recommended && (
                <span className="inline-flex shrink-0 items-center gap-1 rounded-md bg-secondary px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-secondary-foreground">
                  <Sparkles className="size-3" aria-hidden />
                  {s.bestArea}
                </span>
              )}
            </span>
            {a.description && <span className="text-xs leading-relaxed text-muted-foreground">{a.description}</span>}
            <span className="flex flex-wrap gap-1.5 text-[0.7rem]">
              {a.pros.map((p) => (
                <span key={p} className="rounded-md bg-pine-soft px-1.5 py-0.5 font-medium text-pine-foreground">
                  + {(s.pros as Record<string, string>)[p] ?? p}
                </span>
              ))}
              {a.cons.map((c) => (
                <span key={c} className="rounded-md bg-muted px-1.5 py-0.5 font-medium text-muted-foreground">
                  − {(s.cons as Record<string, string>)[c] ?? c}
                </span>
              ))}
            </span>
            <span className="ticket-divider mt-auto flex flex-wrap items-baseline justify-between gap-2 pt-2 font-mono text-xs tabular-nums">
              <span className="text-foreground">
                {range(a.price.min, a.price.max)}
                <span className="text-muted-foreground">{s.perNight}</span>
              </span>
              <span className="text-muted-foreground">
                {a.km_per_day != null && (
                  <span className="mr-2 inline-flex items-center gap-1">
                    <Route className="size-3 text-monsoon" aria-hidden />
                    {t(s.kmPerDay, { km: a.km_per_day })}
                  </span>
                )}
                {t(s.stayCount, { count: a.stay_count })}
              </span>
            </span>
          </>
        );
        const className = cn(
          "flex h-full flex-col gap-2 rounded-2xl border bg-card p-4 text-left transition-colors hover:border-foreground/40 focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
          active ? "border-foreground shadow-2xs" : "border-border",
        );
        return (
          <li key={a.code}>
            {hrefFor ? (
              <Link href={hrefFor(a.code)} scroll={false} aria-current={active ? "true" : undefined} className={className}>
                {body}
              </Link>
            ) : (
              <button type="button" aria-pressed={active} onClick={() => onSelect?.(a.code)} className={className}>
                {body}
              </button>
            )}
          </li>
        );
      })}
    </ul>
  );
}
