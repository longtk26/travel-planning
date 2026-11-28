"use client";

import { useState } from "react";
import { Check, Plus, Search, Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { CategoryIcon } from "@/features/places/components/CategoryIcon";
import { placeCategories, type TPlaceCard, type TPlaceCategory } from "@/features/places/types";
import { useIsMobile } from "@/hooks/use-is-mobile";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatDuration, formatNumber } from "@/lib/format";
import { cn } from "@/lib/utils";
import { usePlaceSearch } from "../hooks/use-place-search";
import type { TTripStrings } from "../strings";

type AddPlaceSheetProps = {
  lang: TLocale;
  destinationSlug: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  dayCount: number;
  day: number;
  onDayChange: (day: number) => void;
  inTrip: Set<string>;
  onAdd: (place: TPlaceCard) => void;
  strings: TTripStrings;
};

/** Add a place from the catalogue (E2-S6): search by name, filter by category, pick the day. */
export function AddPlaceSheet({
  lang,
  destinationSlug,
  open,
  onOpenChange,
  dayCount,
  day,
  onDayChange,
  inTrip,
  onAdd,
  strings: s,
}: AddPlaceSheetProps) {
  const isMobile = useIsMobile();
  const [category, setCategory] = useState<TPlaceCategory | null>(null);
  const { query, setQuery, places, isLoading } = usePlaceSearch(destinationSlug, lang, category);

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent
        side={isMobile ? "bottom" : "right"}
        className={cn(
          "gap-0",
          isMobile
            ? "max-h-[88dvh] rounded-t-2xl border-t border-border pb-[env(safe-area-inset-bottom)]"
            : "w-full sm:max-w-md",
        )}
      >
        {isMobile && (
          <div className="flex justify-center pt-2.5 pb-0.5" aria-hidden>
            <span className="h-1 w-10 rounded-full bg-border" />
          </div>
        )}
        <SheetHeader className="border-b border-border">
          <SheetTitle className="font-display text-xl">{s.addPlace.title}</SheetTitle>
          <SheetDescription className="sr-only">{s.addPlace.search}</SheetDescription>
          <div className="flex flex-col gap-3 pt-2">
            <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
              <span>{s.addPlace.toDay}</span>
              <ToggleGroup
                type="single"
                value={String(day)}
                onValueChange={(v) => v && onDayChange(Number(v))}
                variant="outline"
                size="sm"
                className="flex-wrap"
              >
                {Array.from({ length: dayCount }, (_, d) => (
                  <ToggleGroupItem
                    key={d}
                    value={String(d)}
                    className="h-8 rounded-lg px-2.5 font-mono text-xs data-[state=on]:bg-foreground data-[state=on]:text-background"
                  >
                    {t(s.dayTab, { n: d + 1 })}
                  </ToggleGroupItem>
                ))}
              </ToggleGroup>
            </div>
            <div className="relative">
              <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
              <Input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder={s.addPlace.search}
                aria-label={s.addPlace.search}
                className="h-11 rounded-xl bg-card pl-9"
              />
            </div>
            <div className="-mx-4 flex gap-1.5 overflow-x-auto px-4 pb-1">
              {[null, ...placeCategories].map((c) => (
                <button
                  key={c ?? "all"}
                  type="button"
                  onClick={() => setCategory(c)}
                  aria-pressed={category === c}
                  className={cn(
                    "inline-flex h-8 shrink-0 items-center rounded-lg border px-2.5 text-xs font-medium transition-colors",
                    category === c ? "border-foreground bg-foreground text-background" : "border-border bg-card text-muted-foreground hover:text-foreground",
                  )}
                >
                  {c ? s.categories[c] : s.addPlace.all}
                </button>
              ))}
            </div>
          </div>
        </SheetHeader>

        <ul className="flex flex-col divide-y divide-dashed divide-border overflow-y-auto px-4">
          {isLoading && places.length === 0 ? (
            [0, 1, 2, 3].map((i) => <li key={i} className="my-3 h-14 animate-pulse rounded-lg bg-muted" aria-hidden />)
          ) : places.length === 0 ? (
            <li className="py-6 text-sm text-muted-foreground">{s.addPlace.empty}</li>
          ) : (
            places.map((place) => {
              const already = inTrip.has(place.id);
              return (
                <li key={place.id} className="flex items-center gap-3 py-3">
                  <CategoryIcon category={place.category} className="size-4 shrink-0 text-primary" />
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-semibold text-foreground">{place.name}</p>
                    <p className="flex flex-wrap gap-x-3 font-mono text-xs tabular-nums text-muted-foreground">
                      <span className="font-sans">{s.categories[place.category]}</span>
                      {place.rating != null && (
                        <span className="inline-flex items-center gap-1">
                          <Star className="size-3 fill-ochre text-ochre" aria-hidden />
                          {formatNumber(lang, place.rating, 1)}
                        </span>
                      )}
                      {place.suggested_duration_min != null && <span>{formatDuration(s.units, place.suggested_duration_min)}</span>}
                    </p>
                  </div>
                  <Button
                    size="sm"
                    variant={already ? "ghost" : "outline"}
                    className="h-8 shrink-0 rounded-lg"
                    disabled={already}
                    onClick={() => onAdd(place)}
                    aria-label={already ? s.addPlace.inTrip : `${s.addPlace.add}: ${place.name}`}
                  >
                    {already ? <Check data-icon="inline-start" /> : <Plus data-icon="inline-start" />}
                    {already ? s.addPlace.inTrip : s.addPlace.add}
                  </Button>
                </li>
              );
            })
          )}
        </ul>
        {places.some((p) => p.rating != null) && (
          <p className="border-t border-border px-4 py-3 text-xs text-muted-foreground">{t(s.attribution, { provider: "Google Maps" })}</p>
        )}
      </SheetContent>
    </Sheet>
  );
}
