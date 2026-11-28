"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { ArrowRight, Compass, Users } from "lucide-react";
import { Button } from "@/components/ui/button";
import { SignInButton } from "@/features/auth/components/SignInButton";
import { useMe } from "@/features/auth/hooks/use-me";
import type { TLocale } from "@/i18n/config";
import type { TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";
import { fetchMyTrips } from "../api/trips-api";
import { durationLabel, formatTripDates } from "../format";
import { tripKeys } from "../query-keys";

type MyTripsProps = {
  lang: TLocale;
  strings: TDictionary["trips"];
  people: string;
  loadError: string;
  retry: string;
  signIn: string;
};

/** The browser's anonymous trips, plus (signed in) the account's trips and the group trips it joined. */
export function MyTrips({ lang, strings: s, people, loadError, retry, signIn }: MyTripsProps) {
  const { user, isLoading: meLoading } = useMe();
  const { data, isPending, isError, refetch } = useQuery({
    queryKey: [...tripKeys.mine(lang), user?.id ?? "anonymous"],
    queryFn: ({ signal }) => fetchMyTrips(lang, signal),
  });

  if (isPending) {
    return (
      <div className="grid gap-4 sm:grid-cols-2" aria-hidden>
        {[0, 1].map((i) => (
          <div key={i} className="h-36 animate-pulse rounded-2xl bg-muted" />
        ))}
      </div>
    );
  }
  if (isError) {
    return (
      <div className="flex flex-col items-start gap-3 rounded-2xl border border-border bg-card p-6">
        <p className="text-sm text-muted-foreground">{loadError}</p>
        <Button variant="outline" onClick={() => refetch()} className="rounded-xl">
          {retry}
        </Button>
      </div>
    );
  }
  const trips = data?.items ?? [];
  const signInHint =
    !meLoading && !user ? (
      <div className="flex flex-col items-start gap-3 rounded-2xl border border-border bg-card p-5 sm:flex-row sm:items-center sm:justify-between">
        <p className="text-sm text-muted-foreground">{s.signInHint}</p>
        <SignInButton label={signIn} variant="outline" className="h-10 shrink-0" />
      </div>
    ) : null;
  if (trips.length === 0) {
    return (
      <div className="flex flex-col gap-4">
      {signInHint}
      <div className="flex flex-col items-start gap-3 rounded-2xl border border-dashed border-border bg-card/60 p-6">
        <p className="text-sm text-muted-foreground">{s.empty}</p>
        <Button asChild className="h-11 rounded-xl px-5 font-semibold">
          <Link href={routes.home(lang)}>
            <Compass data-icon="inline-start" />
            {s.emptyCta}
          </Link>
        </Button>
      </div>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
    {signInHint}
    <ul className="grid gap-4 sm:grid-cols-2">
      {trips.map((trip) => (
        <li key={trip.id}>
          <Link
            href={routes.trip(lang, trip.id)}
            className="group flex h-full flex-col gap-3 rounded-2xl border border-border bg-card p-5 transition-all hover:-translate-y-0.5 hover:border-primary/40 motion-reduce:hover:translate-y-0"
          >
            <div className="flex items-start justify-between gap-3">
              <span className="flex flex-col gap-1">
                <span className="font-display text-2xl font-semibold text-foreground">{trip.destination.name}</span>
                {trip.is_group && (
                  <span className="flex flex-wrap gap-1.5">
                    <span className="inline-flex w-fit items-center gap-1 rounded-md bg-secondary px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-secondary-foreground">
                      <Users className="size-3" aria-hidden />
                      {t(s.groupBadge, { count: trip.member_count })}
                    </span>
                    {trip.role === "member" && (
                      <span className="rounded-md bg-muted px-1.5 py-0.5 font-mono text-[0.65rem] text-muted-foreground">{s.memberBadge}</span>
                    )}
                  </span>
                )}
              </span>
              <span
                className={cn(
                  "rounded-md px-2 py-0.5 text-xs font-semibold",
                  trip.status === "planned" ? "bg-pine-soft text-pine-foreground" : "bg-muted text-muted-foreground",
                )}
              >
                {s.status[trip.status]}
              </span>
            </div>
            <div className="ticket-divider flex flex-wrap items-center justify-between gap-2 pt-3 font-mono text-xs tabular-nums text-muted-foreground">
              <span>
                {durationLabel(s.days, s.dayTrip, trip.days, trip.nights)} · {formatTripDates(lang, trip.start_date, trip.days)}
              </span>
              <span className="inline-flex items-center gap-1">
                <Users className="size-3.5" aria-hidden />
                {t(people, { count: trip.party_size })}
              </span>
            </div>
            <ArrowRight className="size-4 self-end text-primary transition-transform group-hover:translate-x-0.5" aria-hidden />
          </Link>
        </li>
      ))}
    </ul>
    </div>
  );
}
