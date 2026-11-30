import { intlLocale, type TLocale } from "@/i18n/config";
import type { TDictionary } from "@/i18n/get-dictionary";
import { t } from "@/i18n/translate";
import { ApiError } from "./api-client";

export type TGoogleLimitStrings = TDictionary["googleLimit"];

/** What to tell a traveller when the API refused because a Google Maps limit is reached; null for any other error. */
export function googleLimitMessage(error: unknown, lang: TLocale, s: TGoogleLimitStrings): string | null {
  if (!(error instanceof ApiError)) return null;
  const template = { GOOGLE_DAILY_LIMIT: s.daily, GOOGLE_MONTHLY_LIMIT: s.monthly, GOOGLE_LIMIT: s.other }[error.code];
  if (!template) return null;
  const at = typeof error.details.reset_at === "string" ? new Date(error.details.reset_at) : null;
  if (!at || Number.isNaN(at.getTime())) return s.other;
  // In the traveller's own time zone: they may be abroad.
  const time = new Intl.DateTimeFormat(intlLocale[lang], { hour: "2-digit", minute: "2-digit", hourCycle: "h23", day: "2-digit", month: "2-digit", year: "numeric" }).format(at);
  return t(template, { time });
}
