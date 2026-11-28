import type { TLocale } from "@/i18n/config";
import { formatNumber, monthName } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { TMonthlyWeather } from "../types";

type WeatherStripProps = {
  lang: TLocale;
  weather: TMonthlyWeather[];
  bestMonths: number[];
  rainLabel: string;
  currentMonth?: number;
};

/**
 * Twelve-month climate chart: floating min-max temperature range bars above monsoon-blue
 * rainfall bars, with ideal travel months tinted in highland pine.
 */
export function WeatherStrip({ lang, weather, bestMonths, rainLabel, currentMonth }: WeatherStripProps) {
  if (weather.length === 0) return null;

  const sorted = [...weather].sort((a, b) => a.month - b.month);
  const maxRain = Math.max(...sorted.map((w) => w.rainfall_mm), 1);
  const minTemp = Math.min(...sorted.map((w) => w.temp_min_c));
  const maxTemp = Math.max(...sorted.map((w) => w.temp_max_c));
  const tempSpan = Math.max(maxTemp - minTemp, 1);

  return (
    <ol className="-mx-4 grid snap-x scroll-px-4 auto-cols-[5.25rem] grid-flow-col gap-2 overflow-x-auto px-4 pb-2 sm:mx-0 sm:grid-flow-row sm:grid-cols-6 sm:overflow-visible sm:px-0 lg:grid-cols-12">
      {sorted.map((w) => {
        const best = bestMonths.includes(w.month);
        const isCurrent = currentMonth === w.month;
        const bottomPct = ((w.temp_min_c - minTemp) / tempSpan) * 100;
        const heightPct = Math.max(((w.temp_max_c - w.temp_min_c) / tempSpan) * 100, 16);

        return (
          <li
            key={w.month}
            title={w.note || undefined}
            className={cn(
              "flex snap-start flex-col gap-2.5 rounded-xl border px-2 py-3 text-center transition-colors",
              best
                ? "border-pine/30 bg-pine-soft/75 text-pine-foreground"
                : "border-border bg-card text-foreground",
              isCurrent && "ring-2 ring-primary/50",
            )}
          >
            <div className="flex items-center justify-center gap-1">
              {best && <span className="size-1.5 rounded-full bg-pine" aria-hidden />}
              <span className={cn("font-mono text-xs font-semibold", !best && "text-muted-foreground")}>
                {monthName(lang, w.month)}
              </span>
            </div>

            {/* Temperature min-max range */}
            <div className="flex flex-col items-center gap-1.5">
              <span className="font-mono text-[0.72rem] font-semibold tabular-nums">
                {Math.round(w.temp_min_c)}–{Math.round(w.temp_max_c)}°
              </span>
              <span className="relative h-10 w-2 rounded-full bg-border/60" aria-hidden>
                <span
                  className={cn(
                    "absolute right-0 left-0 rounded-full",
                    best ? "bg-primary" : "bg-ochre/80",
                  )}
                  style={{
                    bottom: `${Math.min(bottomPct, 84)}%`,
                    height: `${Math.min(heightPct, 100 - Math.min(bottomPct, 84))}%`,
                  }}
                />
              </span>
            </div>

            {/* Rainfall bar */}
            <div className="ticket-divider flex flex-col items-center gap-1.5 pt-2">
              <span className="flex h-12 items-end justify-center" aria-hidden>
                <span
                  className={cn("w-2.5 rounded-t-sm", best ? "bg-monsoon/60" : "bg-monsoon")}
                  style={{ height: `${Math.max((w.rainfall_mm / maxRain) * 100, 6)}%` }}
                />
              </span>
              <span className="font-mono text-[0.68rem] text-muted-foreground tabular-nums">
                {formatNumber(lang, w.rainfall_mm)}
                <span className="ml-0.5 text-[0.62rem]">mm</span>
                <span className="sr-only"> {rainLabel}</span>
              </span>
            </div>
          </li>
        );
      })}
    </ol>
  );
}
