"use client";

import { RotateCcw } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { cn } from "@/lib/utils";
import { usePlaceBrowser } from "../hooks/use-place-browser";
import type { TPlaceFilters, TPlacePage } from "../types";
import { PlaceCard, PlaceCardSkeleton, type TPlaceCardStrings } from "./PlaceCard";
import { PlaceFilters, type TFilterStrings } from "./PlaceFilters";

export type TBrowserStrings = {
  count: string;
  locating: string;
  locationDenied: string;
  loadMore: string;
  loading: string;
  empty: string;
  clearFilters: string;
  error: string;
  retry: string;
  filters: TFilterStrings;
  card: TPlaceCardStrings;
};

type PlaceBrowserProps = {
  lang: TLocale;
  destinationSlug: string;
  initialFilters: TPlaceFilters;
  initialPage: TPlacePage;
  strings: TBrowserStrings;
};

export function PlaceBrowser({ lang, destinationSlug, initialFilters, initialPage, strings }: PlaceBrowserProps) {
  const browser = usePlaceBrowser(destinationSlug, lang, initialFilters, initialPage);

  return (
    <div className="flex flex-col gap-6">
      <PlaceFilters
        filters={browser.filters}
        total={browser.total}
        strings={strings.filters}
        onChange={browser.update}
        onToggleTag={browser.toggleTag}
        onSort={browser.setSort}
        onClear={browser.clear}
      />

      <div className="flex min-h-6 flex-wrap items-center justify-between gap-3" aria-live="polite">
        <p className="font-mono text-xs font-medium tracking-wide uppercase text-muted-foreground tabular-nums">
          {browser.isLoading ? strings.loading : t(strings.count, { count: formatNumber(lang, browser.total) })}
        </p>
        {browser.locationState === "locating" && <p className="text-xs text-muted-foreground">{strings.locating}</p>}
        {browser.locationState === "denied" && <p className="text-xs text-destructive">{strings.locationDenied}</p>}
      </div>

      {browser.isError ? (
        <div className="flex flex-col items-start gap-4 rounded-2xl border border-border bg-card px-6 py-10">
          <p className="font-medium text-foreground">{strings.error}</p>
          <Button variant="outline" className="rounded-xl" onClick={browser.retry}>
            <RotateCcw data-icon="inline-start" />
            {strings.retry}
          </Button>
        </div>
      ) : browser.isLoading ? (
        <ul className="grid gap-4 md:grid-cols-2" aria-hidden>
          {Array.from({ length: 6 }, (_, i) => (
            <li key={i}>
              <PlaceCardSkeleton />
            </li>
          ))}
        </ul>
      ) : browser.places.length === 0 ? (
        <div className="flex flex-col items-center gap-4 rounded-2xl border border-dashed border-input bg-card/60 px-6 py-14 text-center">
          <p className="font-display text-xl font-semibold text-foreground">{strings.empty}</p>
          {browser.hasActiveFilters && (
            <Button variant="outline" className="rounded-xl" onClick={browser.clear}>
              {strings.clearFilters}
            </Button>
          )}
        </div>
      ) : (
        <>
          <ul
            className={cn(
              "grid gap-4 transition-opacity duration-200 md:grid-cols-2",
              browser.isRefreshing && "opacity-60",
            )}
          >
            {browser.places.map((place) => (
              <li key={place.id}>
                <PlaceCard lang={lang} destinationSlug={destinationSlug} place={place} strings={strings.card} />
              </li>
            ))}
          </ul>
          {browser.hasNextPage && (
            <div className="flex justify-center pt-4">
              <Button
                variant="outline"
                size="lg"
                className="h-11 rounded-xl border-border bg-card px-6 font-semibold hover:border-primary/40"
                onClick={browser.fetchNextPage}
                disabled={browser.isFetchingNextPage}
              >
                {browser.isFetchingNextPage ? strings.loading : strings.loadMore}
              </Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
