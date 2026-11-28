"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, Plus, Route } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { fetchMyTrips } from "../api/trips-api";
import { tripKeys } from "../query-keys";
import { formatTripDates } from "../format";

export type TAddToTripStrings = {
  addToTrip: string;
  addToTripHint: string;
  noTripYet: string;
  startTrip: string;
};

type AddToTripProps = {
  lang: TLocale;
  placeId: string;
  destination: { id: string; slug: string; name: string };
  strings: TAddToTripStrings;
};

/** "Add to my trip" on a place page (E1-S7): pick one of this browser's trips to the destination. */
export function AddToTrip({ lang, placeId, destination, strings }: AddToTripProps) {
  const { data, isPending } = useQuery({
    queryKey: tripKeys.mine(lang),
    queryFn: ({ signal }) => fetchMyTrips(lang, signal),
  });
  const trips = (data?.items ?? []).filter((trip) => trip.destination.id === destination.id);

  return (
    <div className="flex flex-col gap-2.5 rounded-xl border border-dashed border-border bg-muted/45 p-4">
      <span className="inline-flex items-center gap-1.5 text-sm font-semibold text-foreground">
        <Plus className="size-4 text-primary" aria-hidden />
        {strings.addToTrip}
      </span>
      {isPending ? (
        <div className="h-9 animate-pulse rounded-lg bg-muted" aria-hidden />
      ) : trips.length > 0 ? (
        <>
          <p className="text-xs text-muted-foreground">{t(strings.addToTripHint, { name: destination.name })}</p>
          <ul className="flex flex-col gap-1.5">
            {trips.map((trip) => (
              <li key={trip.id}>
                <Link
                  href={routes.trip(lang, trip.id, `add=${placeId}`)}
                  className="flex items-center justify-between gap-2 rounded-lg border border-border bg-card px-3 py-2 text-sm transition-colors hover:border-primary/40"
                >
                  <span className="inline-flex items-center gap-2 font-medium text-foreground">
                    <Route className="size-3.5 text-primary" aria-hidden />
                    <span className="font-mono text-xs tabular-nums">{formatTripDates(lang, trip.start_date, trip.days)}</span>
                  </span>
                  <ArrowRight className="size-4 text-muted-foreground" aria-hidden />
                </Link>
              </li>
            ))}
          </ul>
        </>
      ) : (
        <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
          <span>{strings.noTripYet}</span>
          <Link href={routes.plan(lang, destination.slug)} className="font-semibold text-primary hover:text-primary/80">
            {strings.startTrip}
          </Link>
        </div>
      )}
    </div>
  );
}
