import type { TGeoPoint, TPlaceCard } from "@/features/places/types";

export type TDestinationStatus = "published" | "coming_soon";

export type TDestinationCard = {
  id: string;
  slug: string;
  slug_en: string;
  name: string;
  tagline: string;
  province: string;
  hero_image_url: string;
  best_months: number[];
  status: TDestinationStatus;
  place_count: number;
};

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
  center: TGeoPoint;
  best_months: number[];
  typical_weather: TMonthlyWeather[];
  top_areas: { name: string; description: string }[];
  budget_per_person_per_day: { min_vnd: number; max_vnd: number };
  top_places: TPlaceCard[];
  place_count: number;
  seo: { title: string; description: string; canonical_slug: string; alternates: Record<string, string> };
};
