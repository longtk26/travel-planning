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
    <div className="flex flex-col gap-8">
      <PlaceFilters
        filters={browser.filters}
        strings={strings.filters}
        onChange={browser.update}
        onToggleTag={browser.toggleTag}
        onSort={browser.setSort}
      />

      <div className="flex min-h-6 flex-wrap items-center justify-between gap-3 border-t border-border pt-6" aria-live="polite">
        <p className="text-sm text-muted-foreground tabular-nums">
          {browser.isLoading ? strings.loading : t(strings.count, { count: formatNumber(lang, browser.total) })}
        </p>
        {browser.locationState === "locating" && <p className="text-sm text-muted-foreground">{strings.locating}</p>}
        {browser.locationState === "denied" && <p className="text-sm text-destructive">{strings.locationDenied}</p>}
      </div>

      {browser.isError ? (
        <div className="flex flex-col items-start gap-4 rounded-2xl border border-border px-6 py-10">
          <p className="font-medium text-foreground">{strings.error}</p>
          <Button variant="outline" className="rounded-full" onClick={browser.retry}>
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
        <div className="flex flex-col items-start gap-4 rounded-2xl border border-dashed border-input px-6 py-10">
          <p className="font-medium text-foreground">{strings.empty}</p>
          {browser.hasActiveFilters && (
            <Button variant="outline" className="rounded-full" onClick={browser.clear}>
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
            <div className="flex justify-center">
              <Button
                variant="outline"
                size="lg"
                className="h-11 rounded-full px-6"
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
