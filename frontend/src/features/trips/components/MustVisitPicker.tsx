"use client";

import { Check, Plus, Search, X } from "lucide-react";
import { Input } from "@/components/ui/input";
import { CategoryIcon } from "@/features/places/components/CategoryIcon";
import type { TPlaceCategory } from "@/features/places/types";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";
import { usePlaceSearch } from "../hooks/use-place-search";

type TPicked = { id: string; name: string };

export type TMustVisitStrings = {
  search: string;
  noResults: string;
  selected: string;
  categories: Record<TPlaceCategory, string>;
};

type MustVisitPickerProps = {
  destinationSlug: string;
  lang: string;
  value: TPicked[];
  onChange: (next: TPicked[]) => void;
  strings: TMustVisitStrings;
};

const maxPicks = 10;

export function MustVisitPicker({ destinationSlug, lang, value, onChange, strings }: MustVisitPickerProps) {
  const { query, setQuery, places, isLoading } = usePlaceSearch(destinationSlug, lang);
  const pickedIds = new Set(value.map((p) => p.id));

  function toggle(place: TPicked) {
    if (pickedIds.has(place.id)) onChange(value.filter((p) => p.id !== place.id));
    else if (value.length < maxPicks) onChange([...value, place]);
  }

  return (
    <div className="flex flex-col gap-3">
      {value.length > 0 && (
        <ul className="flex flex-wrap gap-2" aria-label={t(strings.selected, { count: value.length })}>
          {value.map((p) => (
            <li key={p.id}>
              <button
                type="button"
                onClick={() => toggle(p)}
                className="inline-flex items-center gap-1.5 rounded-lg border border-primary/40 bg-secondary px-2.5 py-1 text-xs font-medium text-secondary-foreground transition-colors hover:bg-secondary/70"
              >
                {p.name}
                <X className="size-3.5" aria-hidden />
              </button>
            </li>
          ))}
        </ul>
      )}

      <div className="relative">
        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
        <Input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder={strings.search}
          className="h-11 rounded-xl bg-card pl-9"
          aria-label={strings.search}
        />
      </div>

      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <span className="font-mono tabular-nums">{t(strings.selected, { count: value.length })}</span>
      </div>

      <ul className="flex max-h-72 flex-col divide-y divide-dashed divide-border overflow-y-auto rounded-xl border border-border bg-card">
        {isLoading && places.length === 0 ? (
          Array.from({ length: 4 }, (_, i) => (
            <li key={i} className="h-12 animate-pulse bg-muted/50" aria-hidden />
          ))
        ) : places.length === 0 ? (
          <li className="p-4 text-sm text-muted-foreground">{strings.noResults}</li>
        ) : (
          places.map((place) => {
            const picked = pickedIds.has(place.id);
            const disabled = !picked && value.length >= maxPicks;
            return (
              <li key={place.id}>
                <button
                  type="button"
                  onClick={() => toggle({ id: place.id, name: place.name })}
                  disabled={disabled}
                  aria-pressed={picked}
                  className={cn(
                    "flex w-full items-center gap-3 px-3.5 py-2.5 text-left text-sm transition-colors hover:bg-muted/60 disabled:opacity-50",
                    picked && "bg-secondary/50",
                  )}
                >
                  <CategoryIcon category={place.category} className="size-4 shrink-0 text-primary" />
                  <span className="min-w-0 flex-1">
                    <span className="block truncate font-medium text-foreground">{place.name}</span>
                    <span className="block text-xs text-muted-foreground">
                      {strings.categories[place.category]}
                      {place.area ? ` · ${place.area}` : ""}
                    </span>
                  </span>
                  {picked ? (
                    <Check className="size-4 shrink-0 text-primary" aria-hidden />
                  ) : (
                    <Plus className="size-4 shrink-0 text-muted-foreground" aria-hidden />
                  )}
                </button>
              </li>
            );
          })
        )}
      </ul>
    </div>
  );
}
