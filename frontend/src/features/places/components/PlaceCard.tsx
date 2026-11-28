"use client";

import { useState } from "react";
import Link from "next/link";
import { Clock, MapPin } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatDistance, formatDuration, formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { TPlaceCard, TPlaceCategory } from "../types";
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

const categoryTint: Record<TPlaceCategory, string> = {
  attraction: "bg-secondary text-secondary-foreground",
  nature: "bg-pine-soft text-pine-foreground",
  viewpoint: "bg-monsoon-soft text-monsoon",
  food: "bg-ochre-soft text-foreground",
  cafe: "bg-secondary text-secondary-foreground",
  market: "bg-ochre-soft text-foreground",
  nightlife: "bg-surface text-surface-foreground",
};

function priceLabel(place: TPlaceCard, free: string): string | null {
  const price = place.ticket_price_vnd ?? place.avg_spend_vnd;
  if (price === null) return null;
  return price === 0 ? free : formatVnd(price);
}

export function PlaceCard({ lang, destinationSlug, place, strings, rank }: PlaceCardProps) {
  const [imgFailed, setImgFailed] = useState(false);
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

  const showPhoto = Boolean(place.photo_url) && !imgFailed;

  return (
    <Link
      href={routes.place(lang, destinationSlug, place.id)}
      className="group flex h-full gap-4 rounded-2xl border border-border bg-card p-3.5 transition-[border-color,box-shadow,transform] duration-200 ease-out hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-[0_12px_28px_-16px_color-mix(in_oklch,var(--foreground)_26%,transparent)] focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none active:translate-y-0"
    >
      {/* Visual thumbnail or crafted category stamp */}
      <div className="relative size-22 shrink-0 overflow-hidden rounded-xl border border-border/60 sm:size-26">
        {showPhoto ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={place.photo_url ?? undefined}
            alt={place.name}
            loading="lazy"
            onError={() => setImgFailed(true)}
            className="size-full object-cover transition-transform duration-300 ease-out group-hover:scale-105"
          />
        ) : (
          <div
            className={cn(
              "relative flex size-full flex-col items-center justify-center gap-1",
              categoryTint[place.category],
            )}
          >
            <div
              aria-hidden
              className="pointer-events-none absolute inset-1.5 rounded-lg border border-dashed border-current/20"
            />
            <CategoryIcon category={place.category} className="size-6 opacity-90" />
          </div>
        )}
        {rank !== undefined && (
          <span className="absolute top-1.5 left-1.5 flex h-5 min-w-5 items-center justify-center rounded-md bg-foreground/90 px-1 font-mono text-[0.68rem] font-semibold tabular-nums text-background">
            {String(rank).padStart(2, "0")}
          </span>
        )}
      </div>

      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <div className="flex items-center justify-between gap-2">
          <span className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
            <CategoryIcon category={place.category} className="size-3.5 text-primary/80" />
            {strings.categories[place.category]}
          </span>
          {place.open_now !== null && (
            <span
              className={cn(
                "inline-flex shrink-0 items-center gap-1.5 rounded-md px-2 py-0.5 text-[0.7rem] font-semibold",
                place.open_now
                  ? "bg-pine-soft text-pine-foreground"
                  : "bg-muted text-muted-foreground",
              )}
            >
              <span
                aria-hidden
                className={cn("size-1.5 rounded-full", place.open_now ? "bg-pine" : "bg-muted-foreground/50")}
              />
              {place.open_now ? strings.openBadge : strings.closedBadge}
            </span>
          )}
        </div>

        <h3 className="line-clamp-2 text-base leading-snug font-semibold text-foreground transition-colors group-hover:text-primary">
          {place.name}
        </h3>

        <RatingLine
          lang={lang}
          rating={place.rating}
          count={place.user_rating_count}
          provider={place.attribution?.provider ?? null}
          reviewsLabel={strings.reviews}
        />

        {(price || meta.length > 0) && (
          <div className="ticket-divider mt-auto flex flex-wrap items-center justify-between gap-x-3 gap-y-1 pt-2 text-xs text-muted-foreground">
            <ul className="flex flex-wrap items-center gap-x-3 gap-y-1">
              {meta.map(({ icon: Icon, text }) => (
                <li key={text} className="flex items-center gap-1">
                  <Icon className="size-3.5 shrink-0" aria-hidden />
                  <span className="truncate">{text}</span>
                </li>
              ))}
            </ul>
            {price && (
              <span className="font-mono text-xs font-semibold tabular-nums text-foreground">
                {price}
              </span>
            )}
          </div>
        )}
      </div>
    </Link>
  );
}

export function PlaceCardSkeleton() {
  return (
    <div className="flex gap-4 rounded-2xl border border-border bg-card p-3.5" aria-hidden>
      <div className="size-22 shrink-0 animate-pulse rounded-xl bg-muted sm:size-26" />
      <div className="flex flex-1 flex-col gap-2.5 pt-1">
        <div className="h-3.5 w-24 animate-pulse rounded-md bg-muted" />
        <div className="h-4 w-3/4 animate-pulse rounded-md bg-muted" />
        <div className="h-3.5 w-1/2 animate-pulse rounded-md bg-muted" />
        <div className="mt-auto h-3.5 w-2/3 animate-pulse rounded-md bg-muted" />
      </div>
    </div>
  );
}
