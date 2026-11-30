import { intlLocale, type TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";

/** VND is always shown Vietnamese-style (`1.250.000 ₫`), whatever the UI language. */
const vnd = new Intl.NumberFormat("vi-VN", { style: "currency", currency: "VND", maximumFractionDigits: 0 });

export function formatVnd(value: number): string {
  return vnd.format(value);
}

/** Compact VND for filter chips, e.g. `100k`. */
export function formatVndShort(value: number): string {
  return value >= 1000 ? `${Math.round(value / 1000)}k ₫` : formatVnd(value);
}

export function formatNumber(lang: TLocale, value: number, fractionDigits = 0): string {
  return new Intl.NumberFormat(intlLocale[lang], {
    minimumFractionDigits: fractionDigits,
    maximumFractionDigits: fractionDigits,
  }).format(value);
}

/** Country name from its ISO code, in the UI language; "" when unknown. */
export function countryName(lang: TLocale, code: string): string {
  if (!/^[A-Z]{2}$/.test(code)) return "";
  return new Intl.DisplayNames(intlLocale[lang], { type: "region", fallback: "none" }).of(code) ?? "";
}

export function formatDistance(lang: TLocale, meters: number): string {
  if (meters < 1000) return `${formatNumber(lang, Math.round(meters / 10) * 10)} m`;
  return `${formatNumber(lang, meters / 1000, 1)} km`;
}

type TUnitStrings = { hours: string; minutes: string; hoursMinutes: string };

export function formatDuration(units: TUnitStrings, minutes: number): string {
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  if (h === 0) return t(units.minutes, { m });
  if (m === 0) return t(units.hours, { h });
  return t(units.hoursMinutes, { h, m });
}

export function monthName(lang: TLocale, month: number, style: "short" | "long" = "short"): string {
  if (lang === "vi") return style === "short" ? `Th${month}` : `Tháng ${month}`;
  return new Intl.DateTimeFormat("en-US", { month: style, timeZone: "UTC" }).format(
    new Date(Date.UTC(2026, month - 1, 1)),
  );
}

/** Groups consecutive months (wrapping Dec to Jan) into ranges, e.g. [10,11,12,3,4] -> "Th10 - Th12, Th3 - Th4". */
export function formatMonthRange(lang: TLocale, months: number[]): string {
  const runs: number[][] = [];
  for (const month of months) {
    const run = runs[runs.length - 1];
    if (run && month === (run[run.length - 1] % 12) + 1) run.push(month);
    else runs.push([month]);
  }
  return runs
    .map((run) =>
      run.length === 1 ? monthName(lang, run[0]) : `${monthName(lang, run[0])} - ${monthName(lang, run[run.length - 1])}`,
    )
    .join(", ");
}
