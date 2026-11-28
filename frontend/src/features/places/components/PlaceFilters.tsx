"use client";

import { Check, LocateFixed } from "lucide-react";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { t, tagLabel } from "@/i18n/translate";
import { formatVndShort } from "@/lib/format";
import { cn } from "@/lib/utils";
import { popularTags, priceOptions } from "../filters";
import { placeCategories, type TPlaceFilters, type TPlaceSort } from "../types";
import { CategoryIcon } from "./CategoryIcon";

export type TFilterStrings = {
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
  strings: TFilterStrings;
  onChange: (patch: Partial<TPlaceFilters>) => void;
  onToggleTag: (tag: string) => void;
  onSort: (sort: TPlaceSort) => void;
};

const chip =
  "inline-flex h-9 shrink-0 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium transition-colors focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none";
const chipOff = "border-border bg-card text-foreground hover:border-input hover:bg-muted";
const chipOn = "border-primary bg-primary text-primary-foreground";

export function PlaceFilters({ filters, strings, onChange, onToggleTag, onSort }: PlaceFiltersProps) {
  const priceValue = filters.priceMax === null ? "any" : String(filters.priceMax);

  return (
    <div className="flex flex-col gap-5">
      <fieldset className="flex flex-col gap-2">
        <legend className="mb-2 text-sm font-medium text-muted-foreground">{strings.category}</legend>
        <div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 sm:mx-0 sm:flex-wrap sm:px-0">
          <button
            type="button"
            aria-pressed={filters.category === null}
            onClick={() => onChange({ category: null })}
            className={cn(chip, filters.category === null ? chipOn : chipOff)}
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
                className={cn(chip, active ? chipOn : chipOff)}
              >
                <CategoryIcon category={category} className="size-4" />
                {strings.categories[category]}
              </button>
            );
          })}
        </div>
      </fieldset>

      <fieldset className="flex flex-col gap-2">
        <legend className="mb-2 text-sm font-medium text-muted-foreground">{strings.tags}</legend>
        <div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 sm:mx-0 sm:flex-wrap sm:px-0">
          {popularTags.map((tag) => {
            const active = filters.tags.includes(tag);
            return (
              <button
                key={tag}
                type="button"
                aria-pressed={active}
                onClick={() => onToggleTag(tag)}
                className={cn(chip, "h-8 px-3", active ? "border-primary bg-secondary text-secondary-foreground" : chipOff)}
              >
                {active && <Check className="size-3.5" aria-hidden />}
                {tagLabel(strings.tagLabels, tag)}
              </button>
            );
          })}
        </div>
      </fieldset>

      <div className="flex flex-wrap items-end gap-x-6 gap-y-4">
        <label className="flex h-9 items-center gap-3 text-sm font-medium text-foreground">
          <Switch checked={filters.openNow} onCheckedChange={(openNow) => onChange({ openNow })} />
          {strings.openNow}
        </label>

        <div className="flex flex-col gap-1.5">
          <span id="price-label" className="text-sm font-medium text-muted-foreground">
            {strings.price}
          </span>
          <Select
            value={priceValue}
            onValueChange={(value) => onChange({ priceMax: value === "any" ? null : Number(value) })}
          >
            <SelectTrigger aria-labelledby="price-label" className="h-9 min-w-40 rounded-full bg-card px-4">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="any">{strings.priceAny}</SelectItem>
              {priceOptions.map((amount) => (
                <SelectItem key={amount} value={String(amount)}>
                  {amount === 0 ? strings.priceFree : t(strings.priceUpTo, { amount: formatVndShort(amount) })}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <div className="flex flex-col gap-1.5">
          <span id="sort-label" className="text-sm font-medium text-muted-foreground">
            {strings.sort}
          </span>
          <Select value={filters.sort} onValueChange={(value) => onSort(value as TPlaceSort)}>
            <SelectTrigger aria-labelledby="sort-label" className="h-9 min-w-40 rounded-full bg-card px-4">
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
    </div>
  );
}
