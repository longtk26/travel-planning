import { Coffee, Landmark, Moon, Mountain, Store, Trees, UtensilsCrossed, type LucideProps } from "lucide-react";
import type { TPlaceCategory } from "../types";

const icons: Record<TPlaceCategory, typeof Landmark> = {
  attraction: Landmark,
  food: UtensilsCrossed,
  cafe: Coffee,
  viewpoint: Mountain,
  market: Store,
  nightlife: Moon,
  nature: Trees,
};

type CategoryIconProps = LucideProps & { category: TPlaceCategory };

export function CategoryIcon({ category, ...props }: CategoryIconProps) {
  const Icon = icons[category] ?? Landmark;
  return <Icon aria-hidden {...props} />;
}
