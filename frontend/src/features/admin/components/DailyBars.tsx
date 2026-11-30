"use client";

import { useState, type KeyboardEvent } from "react";
import type { TLocale } from "@/i18n/config";
import { formatNumber } from "@/lib/format";
import { cn } from "@/lib/utils";
import { formatDay } from "../format";
import type { TAdminStrings } from "../strings";
import { Panel } from "./Report";

export type TDayBar = { day: string; value: number; note?: string };

type DailyBarsProps = {
  lang: TLocale;
  title: string;
  bars: TDayBar[];
  strings: TAdminStrings;
  tone?: "primary" | "destructive";
  /** What the header reads out when no day is chosen: the total, or the last day when days must not be added up. */
  headline?: "total" | "today";
};

/** A round number at or above the highest bar. */
function axisMax(values: number[]): number {
  const top = Math.max(...values, 1);
  const unit = 10 ** Math.floor(Math.log10(top));
  return [1, 2, 5, 10].map((m) => m * unit).find((m) => m >= top) ?? top;
}

/**
 * One measure per day. The header reads out the total, or the day under the pointer (or chosen with the arrow keys);
 * every value is also in the table below.
 */
export function DailyBars({ lang, title, bars, strings: s, tone = "primary", headline = "total" }: DailyBarsProps) {
  const [active, setActive] = useState<number | null>(null);
  const max = axisMax(bars.map((b) => b.value));
  const summary = headline === "today" ? (bars[bars.length - 1]?.value ?? 0) : bars.reduce((sum, b) => sum + b.value, 0);
  const shown = active === null ? null : bars[active];

  function onKeyDown(e: KeyboardEvent) {
    const step = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
    if (step === undefined) return;
    e.preventDefault();
    setActive((i) => Math.min(Math.max((i ?? (step > 0 ? -1 : bars.length)) + step, 0), bars.length - 1));
  }

  return (
    <Panel className="flex flex-col gap-3">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <h3 className="text-sm font-semibold text-foreground">{title}</h3>
        <p className="text-sm text-muted-foreground" aria-live="polite">
          <strong className="font-semibold text-foreground">{formatNumber(lang, shown ? shown.value : summary)}</strong>{" "}
          {shown ? [formatDay(lang, shown.day), shown.note].filter(Boolean).join(" · ") : s.chart[headline]}
        </p>
      </div>
      <div
        role="group"
        tabIndex={0}
        aria-label={`${title}. ${s.chart.keys}`}
        onKeyDown={onKeyDown}
        onBlur={() => setActive(null)}
        onPointerLeave={() => setActive(null)}
        className="rounded-lg focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
      >
        <span className="font-mono text-[0.65rem] text-muted-foreground tabular-nums" aria-hidden>
          {formatNumber(lang, max)}
        </span>
        <div className="relative h-32 border-b border-border">
          <div className="absolute inset-x-0 top-0 border-t border-border/70" aria-hidden />
          <div className="absolute inset-0 flex items-stretch">
            {bars.map((b, i) => (
              <div key={b.day} className="flex min-w-0 flex-1 items-end justify-center px-px" onPointerEnter={() => setActive(i)}>
                {b.value > 0 && (
                  <div
                    className={cn(
                      "w-full max-w-6 rounded-t-[4px] transition-opacity",
                      tone === "primary" ? "bg-primary" : "bg-destructive",
                      active !== null && active !== i && "opacity-50",
                    )}
                    style={{ height: `${Math.max((b.value / max) * 100, 1.5)}%` }}
                  />
                )}
              </div>
            ))}
          </div>
        </div>
        <div className="mt-1 flex justify-between font-mono text-[0.65rem] text-muted-foreground tabular-nums" aria-hidden>
          <span>{bars.length > 0 && formatDay(lang, bars[0].day)}</span>
          <span>{bars.length > 1 && formatDay(lang, bars[bars.length - 1].day)}</span>
        </div>
      </div>
      <details className="text-sm">
        <summary className="w-fit cursor-pointer rounded-md py-1 text-xs font-medium text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none">
          {s.chart.table}
        </summary>
        <ul className="mt-1 grid max-h-48 gap-x-6 overflow-y-auto font-mono text-xs tabular-nums sm:grid-cols-2">
          {bars.map((b) => (
            <li key={b.day} className="flex justify-between gap-3 border-b border-border/60 py-1">
              <span className="text-muted-foreground">{formatDay(lang, b.day)}</span>
              <span className="text-foreground">{[formatNumber(lang, b.value), b.note].filter(Boolean).join(" · ")}</span>
            </li>
          ))}
        </ul>
      </details>
    </Panel>
  );
}
