import { defaultLocale, placesSegment, type TLocale } from "./config";

function prefix(lang: TLocale): string {
  return lang === defaultLocale ? "" : `/${lang}`;
}

/** Public (visible) URLs. The proxy maps them onto the internal `app/[lang]/...` tree. */
export const routes = {
  home: (lang: TLocale) => prefix(lang) || "/",
  destination: (lang: TLocale, slug: string) => `${prefix(lang)}/${slug}`,
  places: (lang: TLocale, slug: string, query = "") =>
    `${prefix(lang)}/${slug}/${placesSegment[lang]}${query ? `?${query}` : ""}`,
  place: (lang: TLocale, slug: string, placeId: string) =>
    `${prefix(lang)}/${slug}/${placesSegment[lang]}/${placeId}`,
};

/**
 * Same page in the other language. Destination slugs are kept as-is: the API accepts both the
 * Vietnamese and English slug, and the page then redirects to the canonical slug for its language.
 */
export function switchLocalePath(pathname: string, target: TLocale): string {
  const segments = pathname.split("/").filter(Boolean);
  const current: TLocale = segments[0] === "en" ? "en" : "vi";
  if (current !== defaultLocale) segments.shift();
  if (segments[1] === placesSegment[current]) segments[1] = placesSegment[target];
  const path = segments.join("/");
  if (target === defaultLocale) return `/${path}`;
  return path ? `/${target}/${path}` : `/${target}`;
}
