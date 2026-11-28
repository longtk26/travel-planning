// Mirrors the Go API DTOs (snake_case JSON) in backend/app/modules/discovery/dto.

export type TPlaceCategory =
  | "attraction"
  | "food"
  | "cafe"
  | "viewpoint"
  | "market"
  | "nightlife"
  | "nature";

export const placeCategories: TPlaceCategory[] = [
  "attraction",
  "nature",
  "viewpoint",
  "food",
  "cafe",
  "market",
  "nightlife",
];

export type TGeoPoint = { lat: number; lng: number };

export type TAttribution = { provider: string; required: boolean };

export type TPlaceCard = {
  id: string;
  name: string;
  category: TPlaceCategory;
  tags: string[];
  area: string | null;
  rating: number | null;
  user_rating_count: number | null;
  suggested_duration_min: number | null;
  ticket_price_vnd: number | null;
  avg_spend_vnd: number | null;
  location: TGeoPoint | null;
  distance_m?: number;
  open_now: boolean | null;
  score: number | null;
  photo_url: string | null;
  attribution: TAttribution | null;
};

export type TPageMeta = { page: number; page_size: number; total: number };

export type TPlacePage = { items: TPlaceCard[]; meta: TPageMeta };

export type TAuthorAttribution = { display_name: string; uri: string };

export type TPhoto = {
  url: string;
  width_px: number;
  height_px: number;
  author_attributions: TAuthorAttribution[];
};

export type TPlaceDetail = {
  id: string;
  name: string;
  category: TPlaceCategory;
  tags: string[];
  area: string | null;
  address: string | null;
  destination: { id: string; slug: string; name: string };
  rating: number | null;
  user_rating_count: number | null;
  price_level: string | null;
  opening_hours: { weekday_descriptions: string[]; open_now: boolean | null } | null;
  ticket_price_vnd: number | null;
  avg_spend_vnd: number | null;
  suggested_duration_min: number | null;
  best_time_of_day: string | null;
  editorial_note: string | null;
  location: TGeoPoint | null;
  photos: TPhoto[];
  google_place_id: string | null;
  google_maps_url: string | null;
  attribution: TAttribution | null;
};

export type TPlaceSort = "score" | "price" | "distance";

export type TPlaceFilters = {
  category: TPlaceCategory | null;
  tags: string[];
  openNow: boolean;
  priceMax: number | null;
  sort: TPlaceSort;
  /** Only set for sort = distance; never written to the URL. */
  near: TGeoPoint | null;
};
