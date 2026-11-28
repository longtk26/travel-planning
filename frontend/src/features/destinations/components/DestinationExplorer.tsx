"use client";

import Link from "next/link";
import { ArrowRight, MapPin, Search } from "lucide-react";
import { Input } from "@/components/ui/input";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatMonthRange, formatNumber } from "@/lib/format";
import { cn } from "@/lib/utils";
import { useDestinationSearch } from "../hooks/use-destination-search";
import type { TDestinationCard } from "../types";
import { DestinationVisual } from "./DestinationVisual";

export type TExplorerStrings = {
  searchLabel: string;
  searchPlaceholder: string;
  comingSoon: string;
  bestTime: string;
  noResults: string;
  noResultsHint: string;
  explore: string;
  allDestinations: string;
  placeCount: string;
  placesUpdating: string;
};

type DestinationExplorerProps = {
  lang: TLocale;
  initialItems: TDestinationCard[];
  strings: TExplorerStrings;
};

const FEATURED = 3;

export function DestinationExplorer({ lang, initialItems, strings }: DestinationExplorerProps) {
  const { query, setQuery, published, comingSoon, isEmpty, isSearching } = useDestinationSearch(lang, initialItems);
  const searching = query.trim() !== "";
  const [first, ...secondary] = searching ? [] : published.slice(0, FEATURED);
  const rest = searching ? published : published.slice(FEATURED);

  return (
    <div className="flex flex-col gap-12">
      <div className="flex max-w-xl flex-col gap-2">
        <label htmlFor="destination-search" className="text-sm font-medium text-foreground">
          {strings.searchLabel}
        </label>
        <div className="relative">
          <Search className="pointer-events-none absolute top-1/2 left-4 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
          <Input
            id="destination-search"
            type="search"
            autoComplete="off"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder={strings.searchPlaceholder}
            aria-busy={isSearching}
            className="h-12 rounded-full bg-card pl-11 text-base"
          />
        </div>
      </div>

      {isEmpty ? (
        <div className="rounded-2xl border border-dashed border-input px-6 py-10">
          <p className="font-medium text-foreground">{t(strings.noResults, { q: query.trim() })}</p>
          <p className="mt-1 text-sm text-muted-foreground">{strings.noResultsHint}</p>
        </div>
      ) : (
        <>
          {first && (
            <div className="grid gap-5 lg:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)]">
              <FeaturedDestination lang={lang} destination={first} strings={strings} />
              <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-1">
                {secondary.map((destination) => (
                  <DestinationTile key={destination.id} lang={lang} destination={destination} strings={strings} large />
                ))}
              </div>
            </div>
          )}

          {rest.length > 0 && (
            <section aria-labelledby="all-destinations" className="flex flex-col gap-5">
              {!searching && (
                <h2 id="all-destinations" className="text-2xl font-bold tracking-tight text-foreground">
                  {strings.allDestinations}
                </h2>
              )}
              <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
                {rest.map((destination) => (
                  <li key={destination.id}>
                    <DestinationTile lang={lang} destination={destination} strings={strings} />
                  </li>
                ))}
              </ul>
            </section>
          )}

          {comingSoon.length > 0 && (
            <section aria-labelledby="coming-soon" className="flex flex-col gap-3">
              <h2 id="coming-soon" className="text-sm font-semibold text-muted-foreground">
                {strings.comingSoon}
              </h2>
              <p className="text-muted-foreground">{comingSoon.map((d) => d.name).join(", ")}</p>
            </section>
          )}
        </>
      )}
    </div>
  );
}

type CardProps = {
  lang: TLocale;
  destination: TDestinationCard;
  strings: TExplorerStrings;
};

function destinationHref(lang: TLocale, destination: TDestinationCard) {
  return routes.destination(lang, lang === "en" ? destination.slug_en : destination.slug);
}

function PlaceCount({ lang, destination, strings }: CardProps) {
  return (
    <span className="text-sm font-medium tabular-nums text-foreground">
      {destination.place_count > 0
        ? t(strings.placeCount, { count: formatNumber(lang, destination.place_count) })
        : strings.placesUpdating}
    </span>
  );
}

const cardInteraction =
  "group rounded-2xl border border-border bg-card transition-[border-color,box-shadow,transform] duration-200 ease-out hover:-translate-y-0.5 hover:border-input hover:shadow-[0_12px_32px_-16px_color-mix(in_oklch,var(--foreground)_30%,transparent)] focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none active:translate-y-0";

function FeaturedDestination({ lang, destination, strings }: CardProps) {
  return (
    <Link
      href={destinationHref(lang, destination)}
      className={cn(cardInteraction, "grid overflow-hidden sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]")}
    >
      <DestinationVisual
        name={destination.name}
        imageUrl={destination.hero_image_url}
        priority
        className="aspect-4/3 rounded-none sm:aspect-auto sm:min-h-80"
      />
      <div className="flex flex-col gap-4 p-6 sm:p-8">
        <div className="flex flex-col gap-1">
          <p className="flex items-center gap-1.5 text-sm text-muted-foreground">
            <MapPin className="size-3.5" aria-hidden />
            {destination.province}
          </p>
          <h2 className="text-3xl font-bold tracking-tight text-foreground">{destination.name}</h2>
        </div>
        <p className="text-muted-foreground">{destination.tagline}</p>
        <dl className="flex flex-col gap-1 text-sm">
          {destination.best_months.length > 0 && (
            <div className="flex gap-1.5">
              <dt className="text-muted-foreground">{strings.bestTime}</dt>
              <dd className="font-medium text-foreground">{formatMonthRange(lang, destination.best_months)}</dd>
            </div>
          )}
        </dl>
        <div className="mt-auto flex items-center justify-between gap-4">
          <PlaceCount lang={lang} destination={destination} strings={strings} />
          <span className="inline-flex items-center gap-2 font-semibold text-primary">
            {strings.explore}
            <ArrowRight className="size-4 transition-transform duration-200 ease-out group-hover:translate-x-1" aria-hidden />
          </span>
        </div>
      </div>
    </Link>
  );
}

function DestinationTile({ lang, destination, strings, large = false }: CardProps & { large?: boolean }) {
  return (
    <Link href={destinationHref(lang, destination)} className={cn(cardInteraction, "flex h-full flex-col gap-3 p-5")}>
      <div className="flex flex-col gap-0.5">
        <p className="text-sm text-muted-foreground">{destination.province}</p>
        <h3 className={cn("font-bold tracking-tight text-foreground group-hover:text-primary", large ? "text-2xl" : "text-xl")}>
          {destination.name}
        </h3>
      </div>
      <p className="line-clamp-2 text-sm text-muted-foreground">{destination.tagline}</p>
      <div className="mt-auto flex flex-col gap-0.5 pt-1">
        {destination.best_months.length > 0 && (
          <span className="text-xs text-muted-foreground">
            {strings.bestTime} {formatMonthRange(lang, destination.best_months)}
          </span>
        )}
        <PlaceCount lang={lang} destination={destination} strings={strings} />
      </div>
    </Link>
  );
}

export function DestinationExplorerSkeleton() {
  return (
    <div className="flex flex-col gap-12" aria-hidden>
      <div className="flex max-w-xl flex-col gap-2">
        <div className="h-4 w-32 animate-pulse rounded-full bg-muted" />
        <div className="h-12 animate-pulse rounded-full bg-muted" />
      </div>
      <div className="grid gap-5 lg:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)]">
        <div className="h-80 animate-pulse rounded-2xl bg-muted" />
        <div className="grid gap-5">
          <div className="h-36 animate-pulse rounded-2xl bg-muted" />
          <div className="h-36 animate-pulse rounded-2xl bg-muted" />
        </div>
      </div>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {Array.from({ length: 8 }, (_, i) => (
          <div key={i} className="h-36 animate-pulse rounded-2xl bg-muted" />
        ))}
      </div>
    </div>
  );
}
