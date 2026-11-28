import Link from "next/link";
import { Clock, MapPin } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatDistance, formatDuration, formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { TPlaceCard } from "../types";
import { CategoryIcon } from "./CategoryIcon";
import { RatingLine } from "./RatingLine";

export type TPlaceCardStrings = {
  categories: Record<string, string>;
  units: { hours: string; minutes: string; hoursMinutes: string };
  reviews: string;
  free: string;
  openBadge: string;
  closedBadge: string;
  away: string;
};

type PlaceCardProps = {
  lang: TLocale;
  destinationSlug: string;
  place: TPlaceCard;
  strings: TPlaceCardStrings;
  rank?: number;
};

function priceLabel(place: TPlaceCard, free: string): string | null {
  const price = place.ticket_price_vnd ?? place.avg_spend_vnd;
  if (price === null) return null;
  return price === 0 ? free : formatVnd(price);
}

export function PlaceCard({ lang, destinationSlug, place, strings, rank }: PlaceCardProps) {
  const price = priceLabel(place, strings.free);
  const meta = [
    place.suggested_duration_min !== null && {
      icon: Clock,
      text: formatDuration(strings.units, place.suggested_duration_min),
    },
    place.distance_m !== undefined
      ? { icon: MapPin, text: t(strings.away, { distance: formatDistance(lang, place.distance_m) }) }
      : place.area && { icon: MapPin, text: place.area },
  ].filter(Boolean) as { icon: typeof Clock; text: string }[];

  return (
    <Link
      href={routes.place(lang, destinationSlug, place.id)}
      className="group flex h-full gap-4 rounded-2xl border border-border bg-card p-4 transition-[border-color,box-shadow,transform] duration-200 ease-out hover:-translate-y-0.5 hover:border-input hover:shadow-[0_8px_24px_-12px_color-mix(in_oklch,var(--foreground)_25%,transparent)] focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none active:translate-y-0"
    >
      <div className="relative flex size-12 shrink-0 items-center justify-center rounded-xl bg-secondary text-secondary-foreground">
        <CategoryIcon category={place.category} className="size-5" />
        {rank !== undefined && (
          <span className="absolute -top-1.5 -left-1.5 flex size-5 items-center justify-center rounded-full bg-primary text-[0.7rem] font-semibold tabular-nums text-primary-foreground">
            {rank}
          </span>
        )}
      </div>

      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <div className="flex items-start justify-between gap-3">
          <h3 className="font-semibold leading-snug text-foreground group-hover:text-primary">{place.name}</h3>
          {place.open_now !== null && (
            <span
              className={cn(
                "shrink-0 rounded-full px-2 py-0.5 text-xs font-medium",
                place.open_now ? "bg-secondary text-secondary-foreground" : "bg-muted text-muted-foreground",
              )}
            >
              {place.open_now ? strings.openBadge : strings.closedBadge}
            </span>
          )}
        </div>
        <p className="text-sm text-muted-foreground">
          {strings.categories[place.category]}
          {price && <span className="text-foreground"> · {price}</span>}
        </p>
        <RatingLine
          lang={lang}
          rating={place.rating}
          count={place.user_rating_count}
          provider={place.attribution?.provider ?? null}
          reviewsLabel={strings.reviews}
        />
        {meta.length > 0 && (
          <ul className="mt-auto flex flex-wrap gap-x-4 gap-y-1 pt-1 text-sm text-muted-foreground">
            {meta.map(({ icon: Icon, text }) => (
              <li key={text} className="flex items-center gap-1.5">
                <Icon className="size-3.5" aria-hidden />
                {text}
              </li>
            ))}
          </ul>
        )}
      </div>
    </Link>
  );
}

export function PlaceCardSkeleton() {
  return (
    <div className="flex gap-4 rounded-2xl border border-border bg-card p-4" aria-hidden>
      <div className="size-12 shrink-0 animate-pulse rounded-xl bg-muted" />
      <div className="flex flex-1 flex-col gap-2.5 pt-1">
        <div className="h-4 w-2/3 animate-pulse rounded-full bg-muted" />
        <div className="h-3.5 w-1/3 animate-pulse rounded-full bg-muted" />
        <div className="h-3.5 w-1/2 animate-pulse rounded-full bg-muted" />
      </div>
    </div>
  );
}
