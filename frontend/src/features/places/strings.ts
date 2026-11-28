import type { TDictionary } from "@/i18n/get-dictionary";
import type { TPlaceCardStrings } from "./components/PlaceCard";

/** The slice of the dictionary a place card needs (passed to client components as plain props). */
export function placeCardStrings(dict: TDictionary): TPlaceCardStrings {
  return {
    categories: dict.categories,
    units: dict.units,
    reviews: dict.places.reviews,
    free: dict.places.free,
    openBadge: dict.places.openBadge,
    closedBadge: dict.places.closedBadge,
    away: dict.places.away,
  };
}
