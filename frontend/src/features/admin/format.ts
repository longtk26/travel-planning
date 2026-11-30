import { intlLocale, type TLocale } from "@/i18n/config";
import { formatNumber } from "@/lib/format";

/** dd/MM/yyyy HH:mm in Vietnam time, whatever the admin's device says. */
export function formatDateTime(lang: TLocale, iso: string): string {
  return new Intl.DateTimeFormat(intlLocale[lang], {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZone: "Asia/Ho_Chi_Minh",
  }).format(new Date(iso));
}

export function formatDate(lang: TLocale, iso: string): string {
  return new Intl.DateTimeFormat(intlLocale[lang], { day: "2-digit", month: "2-digit", year: "numeric", timeZone: "Asia/Ho_Chi_Minh" }).format(new Date(iso));
}

/** A calendar day ("2026-12-01") as 01/12 (vi) or 12/01 (en). */
export function formatDay(lang: TLocale, day: string): string {
  const [, month, date] = day.split("-");
  return lang === "vi" ? `${date}/${month}` : `${month}/${date}`;
}

export function formatBytes(lang: TLocale, bytes: number): string {
  return `${formatNumber(lang, bytes / 1_048_576, 1)} MB`;
}

/** The last `days` calendar days up to `last` ("2026-12-01"), oldest first. */
export function lastDays(last: string, days: number): string[] {
  const end = Date.parse(`${last}T00:00:00Z`);
  return Array.from({ length: days }, (_, i) => new Date(end - (days - 1 - i) * 86_400_000).toISOString().slice(0, 10));
}

/** A label from the dictionary, or the raw code for one we do not know. */
export function labelOf(labels: Record<string, string>, code: string): string {
  return labels[code] ?? code;
}
