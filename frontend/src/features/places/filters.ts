import { placeCategories, type TPlaceCategory, type TPlaceFilters } from "./types";

export const PAGE_SIZE = 12;

/** Tags offered as filter chips (the curated vocabulary used in the place CSVs). */
export const popularTags = [
  "check-in",
  "sunrise",
  "local-food",
  "family",
  "rainy-day-ok",
  "view",
  "free",
  "night",
  "adventure",
  "culture",
];

export const priceOptions = [0, 50_000, 100_000, 300_000];

export const defaultFilters: TPlaceFilters = {
  category: null,
  tags: [],
  openNow: false,
  priceMax: null,
  sort: "score",
  near: null,
};

type TSearchParams = Record<string, string | string[] | undefined>;

function first(value: string | string[] | undefined): string | undefined {
  return Array.isArray(value) ? value[0] : value;
}

/** Reads filters from the page URL. Distance sort is not persisted (it needs live coordinates). */
export function filtersFromSearchParams(params: TSearchParams): TPlaceFilters {
  const category = first(params.category);
  const price = Number(first(params.price_max));
  const sort = first(params.sort);
  return {
    category: placeCategories.includes(category as TPlaceCategory) ? (category as TPlaceCategory) : null,
    tags: (first(params.tags) ?? "").split(",").map((tag) => tag.trim()).filter(Boolean),
    openNow: first(params.open_now) === "true",
    priceMax: Number.isFinite(price) && first(params.price_max) !== undefined ? price : null,
    sort: sort === "price" ? "price" : "score",
    near: null,
  };
}

/** Shareable URL query for the current filters. */
export function filtersToSearchParams(filters: TPlaceFilters): URLSearchParams {
  const params = new URLSearchParams();
  if (filters.category) params.set("category", filters.category);
  if (filters.tags.length) params.set("tags", filters.tags.join(","));
  if (filters.openNow) params.set("open_now", "true");
  if (filters.priceMax !== null) params.set("price_max", String(filters.priceMax));
  if (filters.sort === "price") params.set("sort", "price");
  return params;
}

/** API query for one page of results. */
export function filtersToApiQuery(filters: TPlaceFilters, page: number, lang: string): URLSearchParams {
  const params = filtersToSearchParams(filters);
  if (filters.sort === "distance" && filters.near) {
    params.set("sort", "distance");
    params.set("lat", String(filters.near.lat));
    params.set("lng", String(filters.near.lng));
  }
  params.set("page", String(page));
  params.set("page_size", String(PAGE_SIZE));
  params.set("lang", lang);
  return params;
}

export function hasActiveFilters(filters: TPlaceFilters): boolean {
  return Boolean(filters.category || filters.tags.length || filters.openNow || filters.priceMax !== null);
}
