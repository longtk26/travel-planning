"use client";

import { useState } from "react";
import { Check, LocateFixed, SlidersHorizontal, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import {
  Sheet,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { Switch } from "@/components/ui/switch";
import { useIsMobile } from "@/hooks/use-is-mobile";
import { t, tagLabel } from "@/i18n/translate";
import { formatVndShort } from "@/lib/format";
import { cn } from "@/lib/utils";
import { popularTags, priceOptions } from "../filters";
import { placeCategories, type TPlaceFilters, type TPlaceSort } from "../types";
import { CategoryIcon } from "./CategoryIcon";

export type TFilterStrings = {
  moreFilters: string;
  applyFilters: string;
  resetAll: string;
  activeFilters: string;
  category: string;
  allCategories: string;
  tags: string;
  openNow: string;
  price: string;
  priceAny: string;
  priceFree: string;
  priceUpTo: string;
  sort: string;
  sortScore: string;
  sortPrice: string;
  sortDistance: string;
  categories: Record<string, string>;
  tagLabels: Record<string, string>;
};

type PlaceFiltersProps = {
  filters: TPlaceFilters;
  total: number;
  strings: TFilterStrings;
  onChange: (patch: Partial<TPlaceFilters>) => void;
  onToggleTag: (tag: string) => void;
  onSort: (sort: TPlaceSort) => void;
  onClear: () => void;
};

const tabBase =
  "inline-flex h-9 shrink-0 items-center gap-1.5 rounded-lg border px-3 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none";
const tabOff = "border-border bg-card text-foreground hover:border-input hover:bg-muted";
const tabOn = "border-foreground bg-foreground text-background";

export function PlaceFilters({ filters, total, strings, onChange, onToggleTag, onSort, onClear }: PlaceFiltersProps) {
  const isMobile = useIsMobile();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const priceValue = filters.priceMax === null ? "any" : String(filters.priceMax);
  const drawerActiveCount = filters.tags.length + (filters.priceMax !== null ? 1 : 0);
  const hasSecondaryActive = drawerActiveCount > 0 || filters.openNow;

  return (
    <div className="sticky top-14 z-20 -mx-4 flex flex-col gap-2 border-y border-border bg-background/92 px-4 py-2 backdrop-blur-md sm:top-16 sm:mx-0 sm:gap-3 sm:rounded-2xl sm:border sm:px-4 sm:py-3">
      <div className="flex flex-col gap-2 sm:gap-3 lg:flex-row lg:items-center lg:justify-between">
        {/* Category stamp rail */}
        <div
          role="group"
          aria-label={strings.category}
          className="-mx-4 flex items-center gap-1.5 overflow-x-auto px-4 no-scrollbar sm:mx-0 sm:px-0 lg:flex-wrap"
        >
          <button
            type="button"
            aria-pressed={filters.category === null}
            onClick={() => onChange({ category: null })}
            className={cn(tabBase, filters.category === null ? tabOn : tabOff)}
          >
            {strings.allCategories}
          </button>
          {placeCategories.map((category) => {
            const active = filters.category === category;
            return (
              <button
                key={category}
                type="button"
                aria-pressed={active}
                onClick={() => onChange({ category: active ? null : category })}
                className={cn(tabBase, active ? tabOn : tabOff)}
              >
                <CategoryIcon category={category} className="size-3.5" />
                {strings.categories[category]}
              </button>
            );
          })}
        </div>

        {/* Compact controls: Open Now + Filters Sheet + Sort */}
        <div className="flex flex-wrap items-center gap-2 lg:shrink-0">
          <label className="inline-flex h-9 cursor-pointer items-center gap-2 rounded-lg border border-border bg-card px-3 text-sm font-medium text-foreground transition-colors hover:border-input">
            <Switch checked={filters.openNow} onCheckedChange={(openNow) => onChange({ openNow })} />
            <span className="whitespace-nowrap">{strings.openNow}</span>
          </label>

          <Sheet open={drawerOpen} onOpenChange={setDrawerOpen}>
            <SheetTrigger asChild>
              <button
                type="button"
                className={cn(
                  tabBase,
                  drawerActiveCount > 0
                    ? "border-primary bg-secondary text-secondary-foreground"
                    : tabOff,
                )}
              >
                <SlidersHorizontal className="size-3.5" aria-hidden />
                {strings.moreFilters}
                {drawerActiveCount > 0 && (
                  <span className="inline-flex size-5 items-center justify-center rounded-md bg-primary font-mono text-[0.7rem] font-semibold text-primary-foreground">
                    {drawerActiveCount}
                  </span>
                )}
              </button>
            </SheetTrigger>
            <SheetContent
              side={isMobile ? "bottom" : "right"}
              className={cn(
                "border-border bg-background p-0",
                isMobile
                  ? "max-h-[85dvh] rounded-t-2xl pb-[env(safe-area-inset-bottom)]"
                  : "w-full max-w-md",
              )}
            >
              {isMobile && (
                <div className="flex justify-center pt-2.5 pb-0.5" aria-hidden>
                  <span className="h-1 w-10 rounded-full bg-border" />
                </div>
              )}
              <SheetHeader className="border-b border-border px-5 py-4">
                <SheetTitle className="font-display text-xl font-semibold">{strings.moreFilters}</SheetTitle>
              </SheetHeader>

              <div className="flex flex-1 flex-col gap-6 overflow-y-auto px-5 py-5">
                {/* Price ceiling */}
                <fieldset className="flex flex-col gap-2.5">
                  <legend className="font-mono text-xs font-medium tracking-wider uppercase text-muted-foreground">
                    {strings.price}
                  </legend>
                  <div className="grid grid-cols-2 gap-2">
                    <button
                      type="button"
                      aria-pressed={priceValue === "any"}
                      onClick={() => onChange({ priceMax: null })}
                      className={cn(
                        "h-9 rounded-lg border px-3 text-sm font-medium transition-colors",
                        priceValue === "any" ? tabOn : tabOff,
                      )}
                    >
                      {strings.priceAny}
                    </button>
                    {priceOptions.map((amount) => {
                      const active = filters.priceMax === amount;
                      return (
                        <button
                          key={amount}
                          type="button"
                          aria-pressed={active}
                          onClick={() => onChange({ priceMax: amount })}
                          className={cn(
                            "h-9 rounded-lg border px-3 font-mono text-xs font-medium transition-colors",
                            active ? tabOn : tabOff,
                          )}
                        >
                          {amount === 0 ? strings.priceFree : t(strings.priceUpTo, { amount: formatVndShort(amount) })}
                        </button>
                      );
                    })}
                  </div>
                </fieldset>

                {/* Good for tags */}
                <fieldset className="ticket-divider flex flex-col gap-3 pt-5">
                  <legend className="mb-2 font-mono text-xs font-medium tracking-wider uppercase text-muted-foreground">
                    {strings.tags}
                  </legend>
                  <div className="flex flex-wrap gap-2">
                    {popularTags.map((tag) => {
                      const active = filters.tags.includes(tag);
                      return (
                        <button
                          key={tag}
                          type="button"
                          aria-pressed={active}
                          onClick={() => onToggleTag(tag)}
                          className={cn(
                            "inline-flex h-8 items-center gap-1.5 rounded-lg border px-3 text-xs font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
                            active
                              ? "border-primary bg-secondary text-secondary-foreground"
                              : tabOff,
                          )}
                        >
                          {active && <Check className="size-3.5 text-primary" aria-hidden />}
                          {tagLabel(strings.tagLabels, tag)}
                        </button>
                      );
                    })}
                  </div>
                </fieldset>
              </div>

              <SheetFooter className="flex-row items-center justify-between gap-3 border-t border-border bg-card px-5 py-4">
                <Button
                  type="button"
                  variant="ghost"
                  className="rounded-lg text-muted-foreground"
                  onClick={onClear}
                >
                  {strings.resetAll}
                </Button>
                <Button
                  type="button"
                  className="flex-1 rounded-xl font-semibold"
                  onClick={() => setDrawerOpen(false)}
                >
                  {t(strings.applyFilters, { count: String(total) })}
                </Button>
              </SheetFooter>
            </SheetContent>
          </Sheet>

          <Select value={filters.sort} onValueChange={(value) => onSort(value as TPlaceSort)}>
            <SelectTrigger aria-label={strings.sort} className="h-9 min-w-36 rounded-lg border-border bg-card px-3 text-sm">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="score">{strings.sortScore}</SelectItem>
              <SelectItem value="price">{strings.sortPrice}</SelectItem>
              <SelectItem value="distance">
                <LocateFixed aria-hidden />
                {strings.sortDistance}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      {/* Active secondary filters bar */}
      {hasSecondaryActive && (
        <div className="ticket-divider flex flex-wrap items-center gap-1.5 pt-2.5">
          <span className="mr-1 font-mono text-[0.68rem] uppercase text-muted-foreground">
            {strings.activeFilters}:
          </span>
          {filters.openNow && (
            <button
              type="button"
              onClick={() => onChange({ openNow: false })}
              className="inline-flex items-center gap-1 rounded-md bg-pine-soft px-2 py-0.5 text-xs font-medium text-pine-foreground hover:opacity-85"
            >
              {strings.openNow}
              <X className="size-3" aria-hidden />
            </button>
          )}
          {filters.priceMax !== null && (
            <button
              type="button"
              onClick={() => onChange({ priceMax: null })}
              className="inline-flex items-center gap-1 rounded-md bg-secondary px-2 py-0.5 font-mono text-xs font-medium text-secondary-foreground hover:opacity-85"
            >
              {filters.priceMax === 0
                ? strings.priceFree
                : t(strings.priceUpTo, { amount: formatVndShort(filters.priceMax) })}
              <X className="size-3" aria-hidden />
            </button>
          )}
          {filters.tags.map((tag) => (
            <button
              key={tag}
              type="button"
              onClick={() => onToggleTag(tag)}
              className="inline-flex items-center gap-1 rounded-md bg-secondary px-2 py-0.5 text-xs font-medium text-secondary-foreground hover:opacity-85"
            >
              {tagLabel(strings.tagLabels, tag)}
              <X className="size-3" aria-hidden />
            </button>
          ))}
          <button
            type="button"
            onClick={onClear}
            className="ml-auto text-xs font-medium text-muted-foreground underline hover:text-foreground"
          >
            {strings.resetAll}
          </button>
        </div>
      )}
    </div>
  );
}
