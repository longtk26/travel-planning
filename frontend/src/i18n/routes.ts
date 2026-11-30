import {
  costsSegment,
  creditsSegment,
  defaultLocale,
  groupSegment,
  joinSegment,
  placesSegment,
  planSegment,
  staySegment,
  transportSegment,
  tripsSegment,
  type TLocale,
} from "./config";

function prefix(lang: TLocale): string {
  return lang === defaultLocale ? "" : `/${lang}`;
}

export type TAdminSection = "overview" | "google" | "users" | "activity" | "system";

/** Public (visible) URLs. The proxy maps them onto the internal `app/[lang]/...` tree. */
export const routes = {
  home: (lang: TLocale) => prefix(lang) || "/",
  destination: (lang: TLocale, slug: string) => `${prefix(lang)}/${slug}`,
  places: (lang: TLocale, slug: string, query = "") =>
    `${prefix(lang)}/${slug}/${placesSegment[lang]}${query ? `?${query}` : ""}`,
  place: (lang: TLocale, slug: string, placeId: string) =>
    `${prefix(lang)}/${slug}/${placesSegment[lang]}/${placeId}`,
  plan: (lang: TLocale, slug: string, query = "") =>
    `${prefix(lang)}/${slug}/${planSegment[lang]}${query ? `?${query}` : ""}`,
  transport: (lang: TLocale, slug: string, query = "") =>
    `${prefix(lang)}/${slug}/${transportSegment[lang]}${query ? `?${query}` : ""}`,
  tripTransport: (lang: TLocale, tripId: string) => `${prefix(lang)}/${tripsSegment[lang]}/${tripId}/${transportSegment[lang]}`,
  stays: (lang: TLocale, slug: string, query = "") =>
    `${prefix(lang)}/${slug}/${staySegment[lang]}${query ? `?${query}` : ""}`,
  tripStay: (lang: TLocale, tripId: string) => `${prefix(lang)}/${tripsSegment[lang]}/${tripId}/${staySegment[lang]}`,
  tripGroup: (lang: TLocale, tripId: string) => `${prefix(lang)}/${tripsSegment[lang]}/${tripId}/${groupSegment[lang]}`,
  tripCosts: (lang: TLocale, tripId: string) => `${prefix(lang)}/${tripsSegment[lang]}/${tripId}/${costsSegment[lang]}`,
  join: (lang: TLocale, code: string) => `${prefix(lang)}/${joinSegment[lang]}/${code}`,
  trips: (lang: TLocale) => `${prefix(lang)}/${tripsSegment[lang]}`,
  admin: (lang: TLocale, section: TAdminSection = "overview") => `${prefix(lang)}/admin${section === "overview" ? "" : `/${section}`}`,
  credits: (lang: TLocale) => `${prefix(lang)}/${creditsSegment[lang]}`,
  trip: (lang: TLocale, tripId: string, query = "") =>
    `${prefix(lang)}/${tripsSegment[lang]}/${tripId}${query ? `?${query}` : ""}`,
};

/**
 * Same page in the other language. Destination slugs are kept as-is: the API accepts both the
 * Vietnamese and English slug, and the page then redirects to the canonical slug for its language.
 */
export function switchLocalePath(pathname: string, target: TLocale): string {
  const segments = pathname.split("/").filter(Boolean);
  const current: TLocale = segments[0] === "en" ? "en" : "vi";
  if (current !== defaultLocale) segments.shift();
  if (segments[0] === tripsSegment[current]) segments[0] = tripsSegment[target];
  if (segments[1] === placesSegment[current]) segments[1] = placesSegment[target];
  if (segments[1] === planSegment[current]) segments[1] = planSegment[target];
  if (segments[1] === transportSegment[current]) segments[1] = transportSegment[target];
  if (segments[1] === staySegment[current]) segments[1] = staySegment[target];
  if (segments[0] === tripsSegment[target] && segments[2] === transportSegment[current]) segments[2] = transportSegment[target];
  if (segments[0] === tripsSegment[target] && segments[2] === staySegment[current]) segments[2] = staySegment[target];
  if (segments[0] === tripsSegment[target] && segments[2] === groupSegment[current]) segments[2] = groupSegment[target];
  if (segments[0] === tripsSegment[target] && segments[2] === costsSegment[current]) segments[2] = costsSegment[target];
  if (segments[0] === joinSegment[current]) segments[0] = joinSegment[target];
  if (segments[0] === creditsSegment[current]) segments[0] = creditsSegment[target];
  const path = segments.join("/");
  if (target === defaultLocale) return `/${path}`;
  return path ? `/${target}/${path}` : `/${target}`;
}
