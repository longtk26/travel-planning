export const locales = ["vi", "en"] as const;

export type TLocale = (typeof locales)[number];

/** Vietnamese is served without a URL prefix; other locales are prefixed (`/en/...`). */
export const defaultLocale: TLocale = "vi";

export function isLocale(value: string): value is TLocale {
  return (locales as readonly string[]).includes(value);
}

/** Localized name of the "places" route segment. The app folder is always `places`. */
export const placesSegment: Record<TLocale, string> = {
  vi: "dia-diem",
  en: "places",
};

/** Localized "plan a trip" segment under a destination. The app folder is always `plan`. */
export const planSegment: Record<TLocale, string> = {
  vi: "len-ke-hoach",
  en: "plan",
};

/** Localized top-level "trips" segment. The app folder is always `trips`. */
export const tripsSegment: Record<TLocale, string> = {
  vi: "chuyen-di",
  en: "trips",
};

/** Localized "transport" segment under a destination and under a trip. The app folder is always `transport`. */
export const transportSegment: Record<TLocale, string> = {
  vi: "di-chuyen",
  en: "transport",
};

/** Localized "where to stay" segment under a destination and under a trip. The app folder is always `stay`. */
export const staySegment: Record<TLocale, string> = {
  vi: "cho-o",
  en: "stay",
};

/** Group trips (Epic 5): pages under a trip, and the top-level invite page. App folders: `group`, `costs`, `join`. */
export const groupSegment: Record<TLocale, string> = { vi: "nhom", en: "group" };
export const costsSegment: Record<TLocale, string> = { vi: "chi-phi", en: "costs" };
export const joinSegment: Record<TLocale, string> = { vi: "tham-gia", en: "join" };

/** Photo credits page (licences of the destination photos). App folder: `credits`. */
export const creditsSegment: Record<TLocale, string> = { vi: "nguon-anh", en: "photo-credits" };

export const intlLocale: Record<TLocale, string> = {
  vi: "vi-VN",
  en: "en-US",
};
