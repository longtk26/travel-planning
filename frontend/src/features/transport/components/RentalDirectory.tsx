"use client";

import { useState } from "react";
import { BadgeCheck, Star, Truck } from "lucide-react";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { formatRange, rentalMessage, rentalType } from "../format";
import type { TTransportStrings } from "../strings";
import type { TProvider, TRentalContext, TRentalType } from "../types";
import { ProviderActions } from "./ProviderActions";
import { TransportIcon } from "./TransportIcon";

const types: TRentalType[] = ["motorbike_rental", "car_with_driver", "car_rental"];
const stampClass =
  "h-9 rounded-lg border-border bg-card px-3 text-sm font-medium data-[state=on]:border-foreground data-[state=on]:bg-foreground data-[state=on]:text-background";

type RentalDirectoryProps = {
  rentals: TProvider[];
  lang: TLocale;
  context: TRentalContext;
  strings: TTransportStrings;
  /** Vietnamese strings, to offer a Vietnamese copy of the message to English readers. */
  stringsVi?: TTransportStrings;
  initialType?: TRentalType | "all";
  attribution: string | null;
};

/** Rental provider directory (E3-S3): filter by type, ranked by review-weighted rating, one-tap contact. */
export function RentalDirectory({
  rentals,
  lang,
  context,
  strings: s,
  stringsVi,
  initialType = "all",
  attribution,
}: RentalDirectoryProps) {
  const present = types.filter((type) => rentals.some((r) => r.type === type));
  const [filter, setFilter] = useState<TRentalType | "all">(present.includes(initialType as TRentalType) ? initialType : "all");
  const shown = filter === "all" ? rentals : rentals.filter((r) => r.type === filter);

  if (rentals.length === 0) {
    return <p className="rounded-2xl border border-dashed border-border bg-card p-5 text-sm text-muted-foreground">{s.rentalEmpty}</p>;
  }

  return (
    <div className="flex flex-col gap-4">
      {present.length > 1 && (
        <ToggleGroup
          type="single"
          variant="outline"
          value={filter}
          onValueChange={(v) => v && setFilter(v as TRentalType | "all")}
          className="flex w-full flex-wrap justify-start"
        >
          <ToggleGroupItem value="all" className={stampClass}>
            {s.rentalTypes.all}
          </ToggleGroupItem>
          {present.map((type) => (
            <ToggleGroupItem key={type} value={type} className={stampClass}>
              {s.rentalTypes[type]}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
      )}

      <ul className="grid gap-3 md:grid-cols-2">
        {shown.map((p) => {
          const type = rentalType(p);
          const message = type ? rentalMessage(s, type, context) : undefined;
          const messageVi = type && stringsVi ? rentalMessage(stringsVi, type, context) : undefined;
          return (
            <li key={p.id} className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-4">
              <div className="flex items-start gap-3">
                <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-monsoon-soft" aria-hidden>
                  <TransportIcon mode={p.type} />
                </span>
                <div className="min-w-0 flex-1">
                  <h3 className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm leading-snug font-semibold text-foreground">
                    <span className="break-words">{p.name}</span>
                    {p.verified && (
                      <span className="inline-flex items-center gap-1 rounded-md bg-pine-soft px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-pine-foreground">
                        <BadgeCheck className="size-3 text-pine" aria-hidden />
                        {s.verified}
                      </span>
                    )}
                  </h3>
                  <p className="flex flex-wrap items-center gap-x-3 gap-y-0.5 text-xs text-muted-foreground">
                    <span>{type ? s.rentalTypes[type] : p.type}</span>
                    {p.rating != null && (
                      <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                        <Star className="size-3.5 fill-ochre text-ochre" aria-hidden />
                        {formatNumber(lang, p.rating, 1)}
                        {p.rating_count != null && ` · ${t(s.reviews, { count: formatNumber(lang, p.rating_count) })}`}
                      </span>
                    )}
                  </p>
                  {p.address && <p className="mt-1 text-xs leading-relaxed text-muted-foreground">{p.address}</p>}
                </div>
              </div>
              {(p.delivers_to_hotel || p.deposit || p.price_min_vnd != null) && (
                <ul className="flex flex-wrap gap-1.5 text-xs">
                  {p.price_min_vnd != null && p.price_max_vnd != null && (
                    <li className="rounded-md bg-muted px-2 py-0.5 font-mono tabular-nums text-foreground">
                      {formatRange(p.price_min_vnd, p.price_max_vnd)}
                      {p.price_unit === "per_day" ? s.perDay : ""}
                    </li>
                  )}
                  {p.delivers_to_hotel && (
                    <li className="inline-flex items-center gap-1 rounded-md bg-pine-soft px-2 py-0.5 text-pine-foreground">
                      <Truck className="size-3.5" aria-hidden />
                      {s.deliversToHotel}
                    </li>
                  )}
                  {p.deposit && <li className="rounded-md bg-muted px-2 py-0.5 text-muted-foreground">{t(s.deposit, { deposit: p.deposit })}</li>}
                </ul>
              )}
              <ProviderActions provider={p} message={message} messageVi={lang === "en" ? messageVi : undefined} strings={s} />
            </li>
          );
        })}
      </ul>
      {attribution && <p className="text-xs text-muted-foreground">{s.rentalsFromGoogle} · {attribution}</p>}
    </div>
  );
}
