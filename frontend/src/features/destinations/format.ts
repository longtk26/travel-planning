import type { TLocale } from "@/i18n/config";
import { countryName } from "@/lib/format";

type Located = { name: string; province: string; country_code: string };

export function isAbroad(d: { country_code: string }): boolean {
  return d.country_code !== "VN";
}

/** Where a destination is: its province, plus the country when it is not Vietnam ("New York · Hoa Kỳ"). */
export function locationLabel(lang: TLocale, d: Located): string {
  const country = isAbroad(d) ? countryName(lang, d.country_code) : "";
  const province = isAbroad(d) && (d.province === d.name || d.province === country) ? "" : d.province;
  // A city-state's country is its own name: saying it once is enough.
  return [province, country === d.name ? "" : country].filter(Boolean).join(" · ");
}

/** "40.71°N · 74.01°W" */
export function formatCoordinates(lat: number, lng: number): string {
  return `${Math.abs(lat).toFixed(2)}°${lat < 0 ? "S" : "N"} · ${Math.abs(lng).toFixed(2)}°${lng < 0 ? "W" : "E"}`;
}

/** Height the zoom is fitted to: the finder's map is never shorter than 288 px (h-72). */
const MAP_PX = 288;

/** Google Maps zoom that shows radiusKm around a point. */
export function zoomForRadius(radiusKm: number, lat: number): number {
  const metersPerPixelAtZoom0 = 156_543 * Math.cos((lat * Math.PI) / 180);
  const zoom = Math.floor(Math.log2((metersPerPixelAtZoom0 * MAP_PX) / (2 * Math.max(radiusKm, 1) * 1000)));
  return Math.min(Math.max(zoom, 6), 15);
}
