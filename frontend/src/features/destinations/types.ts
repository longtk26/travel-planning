import type { TGeoPoint, TPlaceCard } from "@/features/places/types";

export type TDestinationStatus = "published" | "coming_soon";

/** Who took a destination photo and under which licence (Wikimedia Commons photos must be credited). */
export type TImageCredit = { author: string; license: string; license_url: string; source_url: string };

export type TDestinationCard = {
  id: string;
  slug: string;
  slug_en: string;
  name: string;
  tagline: string;
  province: string;
  hero_image_url: string;
  hero_image_credit: TImageCredit | null;
  best_months: number[];
  status: TDestinationStatus;
  /** requested = prepared on a traveller's request: places only (no curated stays, transport or photo). */
  origin: TDestinationOrigin;
  /** ISO 3166-1 alpha-2; "" when unknown (open sea, disputed islands). */
  country_code: string;
  place_count: number;
  center: TGeoPoint;
  radius_km: number;
};

export type TDestinationOrigin = "curated" | "requested";
export type TPrepState = "queued" | "running" | "ready" | "failed";

/** Homepage search: destinations we know, or a place on the map that is not in the notebook yet. */
export type TDestinationLookup = {
  destinations: TDestinationCard[];
  area: TLookupArea | null;
  map_search: boolean;
  too_broad?: boolean;
};

export type TLookupArea = {
  place_id: string;
  name: string;
  province: string;
  country_code: string;
  center: TGeoPoint;
  radius_km: number;
  bounds: { low: TGeoPoint; high: TGeoPoint };
};

export type TDestinationRequestResult = { slug: string; slug_en: string; prep_state: TPrepState };

/** A requested destination the signed-in traveller asked for or opened ("Điểm đến của bạn"). */
export type TMyDestination = TDestinationCard & { prep_state: TPrepState };

export type TMyDestinations = { items: TMyDestination[] };

export type TDestinationList = { items: TDestinationCard[] };

export type TMonthlyWeather = {
  month: number;
  temp_min_c: number;
  temp_max_c: number;
  rainfall_mm: number;
  note: string;
};

export type TDestinationOverview = {
  id: string;
  slug: string;
  slug_en: string;
  name: string;
  tagline: string;
  intro: string;
  province: string;
  hero_image_url: string;
  hero_image_credit: TImageCredit | null;
  center: TGeoPoint;
  best_months: number[];
  typical_weather: TMonthlyWeather[];
  top_areas: { name: string; description: string }[];
  budget_per_person_per_day: { min_vnd: number; max_vnd: number };
  top_places: TPlaceCard[];
  place_count: number;
  seo: { title: string; description: string; canonical_slug: string; alternates: Record<string, string> };
  origin: TDestinationOrigin;
  country_code: string;
  prep_state: TPrepState;
  prep_error?: "quota" | "no_places" | "error";
  place_id?: string;
};
