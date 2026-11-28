"use client";

import { useState } from "react";
import Link from "next/link";
import { ArrowRight, Calendar, MapPin, Search, X } from "lucide-react";
import { Input } from "@/components/ui/input";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatMonthRange, formatNumber } from "@/lib/format";
import { cn } from "@/lib/utils";
import { getDestinationArt, type TDestinationRegion } from "../art";
import { useDestinationSearch } from "../hooks/use-destination-search";
import type { TDestinationCard } from "../types";
import { DestinationVisual } from "./DestinationVisual";

export type TExplorerStrings = {
  searchLabel: string;
  searchPlaceholder: string;
  clearSearch: string;
  comingSoon: string;
  bestTime: string;
  noResults: string;
  noResultsHint: string;
  explore: string;
  allDestinations: string;
  placeCount: string;
  placesUpdating: string;
  featuredLabel: string;
  inSeasonBadge: string;
  filterAll: string;
  filterSeason: string;
  regionNorth: string;
  regionCentral: string;
  regionSouth: string;
};

type TQuickFilter = "all" | "season" | TDestinationRegion;

type DestinationExplorerProps = {
  lang: TLocale;
  initialItems: TDestinationCard[];
  currentMonth: number;
  strings: TExplorerStrings;
};

const FEATURED = 3;

export function DestinationExplorer({ lang, initialItems, currentMonth, strings }: DestinationExplorerProps) {
  const { query, setQuery, published, comingSoon, isEmpty, isSearching } = useDestinationSearch(lang, initialItems);
  const [quickFilter, setQuickFilter] = useState<TQuickFilter>("all");

  const searching = query.trim() !== "";
  const filteredPublished = published.filter((destination) => {
    if (quickFilter === "all") return true;
    if (quickFilter === "season") return destination.best_months.includes(currentMonth);
    return getDestinationArt(destination.slug).region === quickFilter;
  });

  const showEditorialHero = !searching && quickFilter === "all" && filteredPublished.length >= FEATURED;
  const [first, ...secondary] = showEditorialHero ? filteredPublished.slice(0, FEATURED) : [];
  const rest = showEditorialHero ? filteredPublished.slice(FEATURED) : filteredPublished;
  const nothingToShow = isEmpty || (filteredPublished.length === 0 && comingSoon.length === 0);

  const filterChips: { value: TQuickFilter; label: string }[] = [
    { value: "all", label: strings.filterAll },
    { value: "season", label: strings.filterSeason },
    { value: "north", label: strings.regionNorth },
    { value: "central", label: strings.regionCentral },
    { value: "south", label: strings.regionSouth },
  ];

  return (
    <div className="flex flex-col gap-10">
      {/* Search + quick region/season rail */}
      <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div className="relative w-full max-w-md">
          <label htmlFor="destination-search" className="sr-only">
            {strings.searchLabel}
          </label>
          <Search
            className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden
          />
          <Input
            id="destination-search"
            type="search"
            autoComplete="off"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder={strings.searchPlaceholder}
            aria-busy={isSearching}
            className="h-11 rounded-xl border-border bg-card pr-9 pl-10 text-sm shadow-2xs"
          />
          {query && (
            <button
              type="button"
              onClick={() => setQuery("")}
              aria-label={strings.clearSearch}
              className="absolute top-1/2 right-2.5 inline-flex size-6 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
            >
              <X className="size-3.5" aria-hidden />
            </button>
          )}
        </div>

        <div className="-mx-4 flex items-center gap-1.5 overflow-x-auto px-4 pb-1 sm:mx-0 sm:flex-wrap sm:px-0 sm:pb-0">
          {filterChips.map((chip) => {
            const active = quickFilter === chip.value;
            return (
              <button
                key={chip.value}
                type="button"
                aria-pressed={active}
                onClick={() => setQuickFilter(chip.value)}
                className={cn(
                  "inline-flex h-9 shrink-0 items-center gap-1.5 rounded-lg border px-3 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
                  active
                    ? "border-foreground bg-foreground text-background"
                    : "border-border bg-card text-foreground hover:border-input hover:bg-muted",
                )}
              >
                {chip.value === "season" && (
                  <span
                    aria-hidden
                    className={cn("size-1.5 rounded-full", active ? "bg-pine" : "bg-pine")}
                  />
                )}
                {chip.label}
              </button>
            );
          })}
        </div>
      </div>

      {nothingToShow ? (
        <div className="rounded-2xl border border-dashed border-input bg-card/60 px-6 py-12 text-center">
          <p className="font-display text-xl font-semibold text-foreground">
            {searching ? t(strings.noResults, { q: query.trim() }) : strings.noResultsHint}
          </p>
          <p className="mt-1.5 text-sm text-muted-foreground">{strings.noResultsHint}</p>
        </div>
      ) : (
        <>
          {first && (
            <section aria-label={strings.featuredLabel} className="grid gap-5 lg:grid-cols-[minmax(0,1.55fr)_minmax(0,1fr)]">
              <FeaturedDestination
                lang={lang}
                destination={first}
                currentMonth={currentMonth}
                strings={strings}
              />
              <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-1">
                {secondary.map((destination) => (
                  <SecondaryDestination
                    key={destination.id}
                    lang={lang}
                    destination={destination}
                    currentMonth={currentMonth}
                    strings={strings}
                  />
                ))}
              </div>
            </section>
          )}

          {rest.length > 0 && (
            <section aria-labelledby="all-destinations" className="flex flex-col gap-5">
              {showEditorialHero && (
                <div className="flex items-baseline justify-between gap-4 border-t border-border pt-8">
                  <h2 id="all-destinations" className="font-display text-2xl font-semibold tracking-tight text-foreground sm:text-3xl">
                    {strings.allDestinations}
                  </h2>
                  <span className="font-mono text-xs text-muted-foreground tabular-nums">
                    {formatNumber(lang, rest.length)}
                  </span>
                </div>
              )}
              <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
                {rest.map((destination) => (
                  <li key={destination.id}>
                    <DestinationCard
                      lang={lang}
                      destination={destination}
                      currentMonth={currentMonth}
                      strings={strings}
                    />
                  </li>
                ))}
              </ul>
            </section>
          )}

          {comingSoon.length > 0 && (
            <section aria-labelledby="coming-soon" className="ticket-divider flex flex-col gap-3 pt-6">
              <h2 id="coming-soon" className="font-mono text-xs font-medium tracking-wider uppercase text-muted-foreground">
                {strings.comingSoon}
              </h2>
              <ul className="flex flex-wrap gap-2">
                {comingSoon.map((d) => (
                  <li
                    key={d.id}
                    className="rounded-lg border border-dashed border-border bg-muted/40 px-3 py-1.5 text-sm text-muted-foreground"
                  >
                    {d.name}
                  </li>
                ))}
              </ul>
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
  currentMonth: number;
  strings: TExplorerStrings;
};

function destinationHref(lang: TLocale, destination: TDestinationCard) {
  return routes.destination(lang, lang === "en" ? destination.slug_en : destination.slug);
}

function PlaceCount({ lang, destination, strings }: Pick<CardProps, "lang" | "destination" | "strings">) {
  return (
    <span className="font-mono text-xs font-medium tabular-nums text-foreground">
      {destination.place_count > 0
        ? t(strings.placeCount, { count: formatNumber(lang, destination.place_count) })
        : strings.placesUpdating}
    </span>
  );
}

const cardInteraction =
  "group rounded-2xl border border-border bg-card transition-[border-color,box-shadow,transform] duration-200 ease-out hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-[0_14px_30px_-18px_color-mix(in_oklch,var(--foreground)_28%,transparent)] focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none active:translate-y-0";

function FeaturedDestination({ lang, destination, currentMonth, strings }: CardProps) {
  const inSeason = destination.best_months.includes(currentMonth);

  return (
    <Link
      href={destinationHref(lang, destination)}
      className={cn(cardInteraction, "grid overflow-hidden sm:grid-cols-[minmax(0,1.05fr)_minmax(0,1fr)]")}
    >
      <div className="p-2.5 sm:pr-0">
        <DestinationVisual
          name={destination.name}
          slug={destination.slug}
          imageUrl={destination.hero_image_url}
          priority
          className="aspect-4/3 sm:aspect-auto sm:h-full sm:min-h-80"
        />
      </div>
      <div className="flex flex-col gap-4 p-5 sm:p-7">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="font-mono text-[0.68rem] font-medium tracking-[0.12em] uppercase text-primary">
            {strings.featuredLabel}
          </span>
          {inSeason && (
            <span className="inline-flex items-center gap-1.5 rounded-md bg-pine-soft px-2 py-0.5 text-xs font-medium text-pine-foreground">
              <span className="size-1.5 rounded-full bg-pine" aria-hidden />
              {strings.inSeasonBadge}
            </span>
          )}
        </div>

        <div className="flex flex-col gap-1">
          <p className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
            <MapPin className="size-3.5" aria-hidden />
            {destination.province}
          </p>
          <h2 className="font-display text-3xl font-semibold tracking-tight text-foreground transition-colors group-hover:text-primary sm:text-4xl">
            {destination.name}
          </h2>
        </div>

        <p className="text-sm leading-relaxed text-muted-foreground sm:text-base">{destination.tagline}</p>

        {destination.best_months.length > 0 && (
          <div className="flex items-center gap-2 text-xs text-muted-foreground">
            <Calendar className="size-3.5 shrink-0 text-primary/80" aria-hidden />
            <span>
              {strings.bestTime}{" "}
              <strong className="font-medium text-foreground">{formatMonthRange(lang, destination.best_months)}</strong>
            </span>
          </div>
        )}

        <div className="ticket-divider mt-auto flex items-center justify-between gap-4 pt-4">
          <PlaceCount lang={lang} destination={destination} strings={strings} />
          <span className="inline-flex items-center gap-1.5 text-sm font-semibold text-primary">
            {strings.explore}
            <ArrowRight className="size-4 transition-transform duration-200 ease-out group-hover:translate-x-1" aria-hidden />
          </span>
        </div>
      </div>
    </Link>
  );
}

function SecondaryDestination({ lang, destination, currentMonth, strings }: CardProps) {
  const inSeason = destination.best_months.includes(currentMonth);

  return (
    <Link
      href={destinationHref(lang, destination)}
      className={cn(cardInteraction, "grid grid-cols-[6.75rem_minmax(0,1fr)] gap-4 overflow-hidden p-3 sm:grid-cols-[8rem_minmax(0,1fr)]")}
    >
      <DestinationVisual
        name={destination.name}
        slug={destination.slug}
        imageUrl={destination.hero_image_url}
        compact
        className="h-full min-h-32"
      />
      <div className="flex min-w-0 flex-col gap-1.5 py-1 pr-1">
        <div className="flex items-center justify-between gap-2">
          <p className="truncate text-xs text-muted-foreground">{destination.province}</p>
          {inSeason && <span className="size-2 shrink-0 rounded-full bg-pine" title={strings.inSeasonBadge} />}
        </div>
        <h3 className="font-display text-2xl leading-tight font-semibold tracking-tight text-foreground transition-colors group-hover:text-primary">
          {destination.name}
        </h3>
        <p className="line-clamp-2 text-xs leading-relaxed text-muted-foreground sm:text-sm">{destination.tagline}</p>
        <div className="mt-auto flex items-center justify-between gap-2 pt-2">
          <PlaceCount lang={lang} destination={destination} strings={strings} />
          <ArrowRight className="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:text-primary" aria-hidden />
        </div>
      </div>
    </Link>
  );
}

function DestinationCard({ lang, destination, currentMonth, strings }: CardProps) {
  const inSeason = destination.best_months.includes(currentMonth);

  return (
    <Link href={destinationHref(lang, destination)} className={cn(cardInteraction, "flex h-full flex-col overflow-hidden p-2.5")}>
      <div className="relative">
        <DestinationVisual
          name={destination.name}
          slug={destination.slug}
          imageUrl={destination.hero_image_url}
          compact
          className="aspect-16/10"
        />
        {inSeason && (
          <span className="absolute right-2.5 bottom-2.5 inline-flex items-center gap-1 rounded-md bg-background/90 px-2 py-0.5 text-[0.68rem] font-semibold text-pine-foreground backdrop-blur-xs">
            <span className="size-1.5 rounded-full bg-pine" aria-hidden />
            {strings.inSeasonBadge}
          </span>
        )}
      </div>

      <div className="flex flex-1 flex-col gap-2 px-2 pt-3.5 pb-1.5">
        <div className="flex flex-col gap-0.5">
          <p className="text-xs text-muted-foreground">{destination.province}</p>
          <h3 className="font-display text-xl font-semibold tracking-tight text-foreground transition-colors group-hover:text-primary">
            {destination.name}
          </h3>
        </div>

        <p className="line-clamp-2 text-sm leading-relaxed text-muted-foreground">{destination.tagline}</p>

        <div className="ticket-divider mt-auto flex items-center justify-between gap-2 pt-3">
          {destination.best_months.length > 0 ? (
            <span className="truncate text-xs text-muted-foreground">
              {formatMonthRange(lang, destination.best_months)}
            </span>
          ) : (
            <span />
          )}
          <PlaceCount lang={lang} destination={destination} strings={strings} />
        </div>
      </div>
    </Link>
  );
}

export function DestinationExplorerSkeleton() {
  return (
    <div className="flex flex-col gap-10" aria-hidden>
      <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div className="h-11 w-full max-w-md animate-pulse rounded-xl bg-muted" />
        <div className="flex gap-2">
          {Array.from({ length: 5 }, (_, i) => (
            <div key={i} className="h-9 w-24 animate-pulse rounded-lg bg-muted" />
          ))}
        </div>
      </div>
      <div className="grid gap-5 lg:grid-cols-[minmax(0,1.55fr)_minmax(0,1fr)]">
        <div className="h-84 animate-pulse rounded-2xl bg-muted" />
        <div className="grid gap-5">
          <div className="h-40 animate-pulse rounded-2xl bg-muted" />
          <div className="h-40 animate-pulse rounded-2xl bg-muted" />
        </div>
      </div>
      <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {Array.from({ length: 8 }, (_, i) => (
          <div key={i} className="h-64 animate-pulse rounded-2xl bg-muted" />
        ))}
      </div>
    </div>
  );
}
