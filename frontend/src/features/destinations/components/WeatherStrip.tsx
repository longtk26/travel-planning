import type { TLocale } from "@/i18n/config";
import { formatNumber, monthName } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { TMonthlyWeather } from "../types";

type WeatherStripProps = {
  lang: TLocale;
  weather: TMonthlyWeather[];
  bestMonths: number[];
  rainLabel: string;
};

/** Twelve months side by side: temperature range and a rainfall bar (no track), best months tinted. */
export function WeatherStrip({ lang, weather, bestMonths, rainLabel }: WeatherStripProps) {
  if (weather.length === 0) return null;
  const maxRain = Math.max(...weather.map((w) => w.rainfall_mm), 1);
  const sorted = [...weather].sort((a, b) => a.month - b.month);

  return (
    <ol className="-mx-4 grid snap-x scroll-px-4 auto-cols-[4.75rem] grid-flow-col gap-1.5 overflow-x-auto px-4 pb-2 sm:mx-0 sm:grid-flow-row sm:grid-cols-12 sm:overflow-visible sm:px-0">
      {sorted.map((w) => {
        const best = bestMonths.includes(w.month);
        return (
          <li
            key={w.month}
            title={w.note || undefined}
            className={cn(
              "flex snap-start flex-col gap-3 rounded-xl px-2 py-3 text-center",
              best ? "bg-secondary text-secondary-foreground" : "text-foreground",
            )}
          >
            <span className={cn("text-xs font-semibold", best ? "" : "text-muted-foreground")}>
              {monthName(lang, w.month)}
            </span>
            <span className="text-sm font-semibold tabular-nums">
              {Math.round(w.temp_min_c)}-{Math.round(w.temp_max_c)}°
            </span>
            <span className="flex h-16 items-end justify-center" aria-hidden>
              <span
                className={cn("w-2.5 rounded-full", best ? "bg-primary" : "bg-primary/35")}
                style={{ height: `${Math.max((w.rainfall_mm / maxRain) * 100, 4)}%` }}
              />
            </span>
            <span className="text-[0.7rem] text-muted-foreground tabular-nums">
              {formatNumber(lang, w.rainfall_mm)} mm
              <span className="sr-only"> {rainLabel}</span>
            </span>
          </li>
        );
      })}
    </ol>
  );
}
