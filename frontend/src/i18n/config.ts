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

export const intlLocale: Record<TLocale, string> = {
  vi: "vi-VN",
  en: "en-US",
};
