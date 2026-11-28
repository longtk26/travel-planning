import { intlLocale, type TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";

/** "07:30" from minutes since midnight. */
export function formatClock(minutes: number): string {
  const m = Math.max(0, Math.min(minutes, 24 * 60));
  return `${String(Math.floor(m / 60)).padStart(2, "0")}:${String(m % 60).padStart(2, "0")}`;
}

/** Minutes since midnight from "HH:MM" (null when invalid). */
export function parseClock(value: string): number | null {
  const match = /^(\d{1,2}):(\d{2})$/.exec(value.trim());
  if (!match) return null;
  const h = Number(match[1]);
  const m = Number(match[2]);
  if (h > 23 || m > 59) return null;
  return h * 60 + m;
}

function parseDate(iso: string): Date {
  const [y, m, d] = iso.split("-").map(Number);
  return new Date(Date.UTC(y, m - 1, d));
}

/** dd/MM/yyyy in Vietnamese (product convention), "Sat 5 Dec" style in English. */
export function formatDate(lang: TLocale, iso: string, withWeekday = false): string {
  const date = parseDate(iso);
  if (lang === "vi") {
    const dd = String(date.getUTCDate()).padStart(2, "0");
    const mm = String(date.getUTCMonth() + 1).padStart(2, "0");
    const base = `${dd}/${mm}/${date.getUTCFullYear()}`;
    if (!withWeekday) return base;
    const weekday = new Intl.DateTimeFormat(intlLocale.vi, { weekday: "short", timeZone: "UTC" }).format(date);
    return `${weekday}, ${base}`;
  }
  return new Intl.DateTimeFormat(intlLocale.en, {
    weekday: withWeekday ? "short" : undefined,
    day: "numeric",
    month: "short",
    year: withWeekday ? undefined : "numeric",
    timeZone: "UTC",
  }).format(date);
}

export function addDays(iso: string, days: number): string {
  const date = parseDate(iso);
  date.setUTCDate(date.getUTCDate() + days);
  return date.toISOString().slice(0, 10);
}

export function formatTripDates(lang: TLocale, startIso: string, days: number): string {
  if (days <= 1) return formatDate(lang, startIso);
  return `${formatDate(lang, startIso)} – ${formatDate(lang, addDays(startIso, days - 1))}`;
}

/** "2N1Đ" / "2D1N" style duration label. */
export function durationLabel(template: string, dayTrip: string, days: number, nights: number): string {
  return days === 1 && nights === 0 ? dayTrip : t(template, { days, nights });
}

/** Today in Vietnam as YYYY-MM-DD (the trip's timezone, whatever the browser's). */
export function todayInVietnam(): string {
  return new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Ho_Chi_Minh" }).format(new Date());
}
