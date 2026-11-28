"use client";

import Link from "next/link";
import { ArrowLeft, CalendarDays, Info, Users, X } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { formatTripDates } from "@/features/trips/format";
import type { TTripTransport } from "@/features/trips/types";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { useTransportDraft } from "../hooks/use-transport-draft";
import { useTripTransport } from "../hooks/use-trip-transport";
import type { TTransportStrings } from "../strings";
import type { TIntercityOption, TRentalType } from "../types";
import { DeparturePicker } from "./DeparturePicker";
import { IntercityOptionCard } from "./IntercityOptionCard";
import { LocalEstimateCards } from "./LocalEstimateCards";
import { ProfileFacts } from "./LocalPrices";
import { RentalDirectory } from "./RentalDirectory";
import { RideApps } from "./RideApps";
import { TransferList } from "./TransferList";

type TCommonStrings = { notFound: string; notFoundHint: string; loadError: string; retry: string; people: string };

type TripTransportPlannerProps = {
  lang: TLocale;
  tripId: string;
  strings: TTransportStrings;
  stringsVi: TTransportStrings;
  common: TCommonStrings;
};

/** The trip's transport page (E3-S1/S2/S3/S5). It loads in the browser, which holds the trip's edit cookie. */
export function TripTransportPlanner({ lang, tripId, strings: s, stringsVi, common }: TripTransportPlannerProps) {
  const transport = useTripTransport(tripId, lang);
  if (transport.isLoading) return <PlannerSkeleton />;
  if (transport.notFound) {
    return (
      <div className="mx-auto flex max-w-xl flex-col gap-3 rounded-2xl border border-border bg-card p-6">
        <h1 className="font-display text-2xl font-semibold text-foreground">{common.notFound}</h1>
        <p className="text-sm text-muted-foreground">{common.notFoundHint}</p>
      </div>
    );
  }
  if (!transport.data) {
    return (
      <div className="flex flex-col items-start gap-3 rounded-2xl border border-border bg-card p-6">
        <p className="text-sm text-muted-foreground">{common.loadError}</p>
        <Button variant="outline" onClick={transport.retry} className="rounded-xl">
          {common.retry}
        </Button>
      </div>
    );
  }
  // Remount after each save so the saved choice becomes the form's baseline.
  return (
    <TransportForm
      key={transport.data.trip.updated_at}
      data={transport.data}
      lang={lang}
      save={transport.save}
      strings={s}
      stringsVi={stringsVi}
      common={common}
    />
  );
}

type TransportFormProps = {
  data: TTripTransport;
  lang: TLocale;
  save: ReturnType<typeof useTripTransport>["save"];
  strings: TTransportStrings;
  stringsVi: TTransportStrings;
  common: TCommonStrings;
};

function TransportForm({ data, lang, save, strings: s, stringsVi, common }: TransportFormProps) {
  const draft = useTransportDraft(data);
  const { trip, guide, local } = data;
  const name = trip.destination.name;
  const outbound = guide.intercity.find((o) => o.id === draft.draft.outbound?.route_id);
  const point = outbound?.arrival_point;
  const selectedTransfer = draft.draft.arrival_transfer || point?.transfers[0]?.mode;
  const effectiveLocal = draft.draft.local_mode || trip.transport.effective_local_mode;
  const motorbikes = local.find((e) => e.mode === "motorbike_rental");
  const car = local.find((e) => e.mode === "car_with_driver");
  const rentalFilter: TRentalType | "all" =
    effectiveLocal === "motorbike_rental" || effectiveLocal === "car_with_driver" ? effectiveLocal : "all";
  const noRoutes = guide.intercity.length === 0;
  const km = local[0]?.km_per_day ?? 0;

  function onSave() {
    const before = trip.itinerary_version;
    save.mutate(draft.body(lang), {
      onSuccess: (next) => toast.success(next.trip.itinerary_version > before ? s.trip.savedRetimed : s.trip.saved),
      onError: (error) => toast.error(error.message || s.trip.saveError),
    });
  }

  function routeCards(direction: "outbound" | "return") {
    const chosen = direction === "outbound" ? draft.draft.outbound : draft.draft.return;
    const set = direction === "outbound" ? draft.setOutbound : draft.setReturn;
    const date = direction === "outbound" ? trip.start_date : trip.end_date;
    return (
      <div className="grid gap-4 lg:grid-cols-2">
        {guide.intercity.map((o: TIntercityOption) => (
          <IntercityOptionCard
            key={o.id}
            option={o}
            lang={lang}
            destinationName={name}
            strings={s}
            show="none"
            compact={direction === "return"}
            selected={chosen?.route_id === o.id}
          >
            <DeparturePicker
              option={o}
              direction={direction}
              value={chosen?.route_id === o.id ? chosen.depart_time : null}
              onChange={(time) => set(o.id, time)}
              tripDate={date}
              lang={lang}
              strings={s}
            />
          </IntercityOptionCard>
        ))}
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-12 pb-28">
      <header className="flex flex-col gap-4">
        <Link
          href={routes.trip(lang, trip.id)}
          className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {s.trip.backToTrip}
        </Link>
        <span className="font-mono text-xs font-medium tracking-wider uppercase text-primary">
          {s.trip.eyebrow} · {name}
        </span>
        <h1 className="font-display text-4xl font-semibold tracking-tight text-foreground sm:text-5xl">{s.trip.title}</h1>
        <p className="max-w-[62ch] text-base leading-relaxed text-muted-foreground">{s.trip.subtitle}</p>
        <ul className="flex flex-wrap gap-2">
          {[
            { icon: <CalendarDays className="size-3.5 text-primary" />, text: formatTripDates(lang, trip.start_date, trip.days) },
            { icon: <Users className="size-3.5 text-primary" />, text: t(common.people, { count: trip.party_size }) },
            ...(trip.origin_city !== "other" ? [{ icon: null, text: s.origins[trip.origin_city] }] : []),
          ].map((chip) => (
            <li
              key={chip.text}
              className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-card px-2.5 py-1 font-mono text-xs tabular-nums text-foreground"
            >
              {chip.icon}
              {chip.text}
            </li>
          ))}
        </ul>
        {noRoutes && (
          <p className="flex items-start gap-2 rounded-xl border border-border bg-monsoon-soft px-3.5 py-2.5 text-sm text-foreground">
            <Info className="mt-0.5 size-4 shrink-0 text-monsoon" aria-hidden />
            {s.trip.otherOrigin}
          </p>
        )}
      </header>

      {!noRoutes && (
        <section className="flex flex-col gap-5" aria-labelledby="outbound-title">
          <Heading id="outbound-title" title={s.trip.outbound} onClear={draft.draft.outbound ? () => draft.setOutbound("", null) : undefined} s={s} />
          {routeCards("outbound")}
        </section>
      )}

      {point && point.transfers.length > 0 && (
        <section className="flex flex-col gap-4" aria-labelledby="transfer-title">
          <div className="flex flex-col gap-1">
            <h2 id="transfer-title" className="font-display text-2xl font-semibold tracking-tight text-foreground">
              {t(s.trip.transferTitle, { point: point.name })}
            </h2>
            <p className="text-sm text-muted-foreground">{t(s.trip.transferHint, { kind: s.pointKinds[point.kind].toLowerCase() })}</p>
          </div>
          <TransferList transfers={point.transfers} strings={s} selected={selectedTransfer} onSelect={draft.setTransfer} />
        </section>
      )}

      {!noRoutes && (
        <section className="flex flex-col gap-5" aria-labelledby="return-title">
          <Heading id="return-title" title={s.trip.return} onClear={draft.draft.return ? () => draft.setReturn("", null) : undefined} s={s} />
          {routeCards("return")}
        </section>
      )}

      <section className="flex flex-col gap-5" aria-labelledby="local-title">
        <div className="flex flex-col gap-1">
          <h2 id="local-title" className="font-display text-2xl font-semibold tracking-tight text-foreground">
            {s.trip.local}
          </h2>
          <p className="text-sm text-muted-foreground">
            {t(s.trip.localHint, { people: trip.party_size, days: trip.days })}{" "}
            {local[0]?.estimated ? s.trip.fromPace : t(s.trip.fromItinerary, { km })}
          </p>
        </div>
        <ProfileFacts guide={guide} lang={lang} strings={s} />
        <LocalEstimateCards estimates={local} selected={draft.draft.local_mode} onSelect={draft.setLocal} strings={s} />
        <div className="flex flex-col gap-2">
          <h3 className="text-base font-semibold text-foreground">{s.sections.apps}</h3>
          <RideApps apps={guide.ride_apps} taxis={guide.taxis} strings={s} />
        </div>
      </section>

      <section className="flex flex-col gap-5" aria-labelledby="rentals-title">
        <div className="flex flex-col gap-1">
          <h2 id="rentals-title" className="font-display text-2xl font-semibold tracking-tight text-foreground">
            {s.trip.rentalsTitle}
          </h2>
          <p className="text-sm text-muted-foreground">{s.trip.rentalsHint}</p>
        </div>
        <RentalDirectory
          key={rentalFilter}
          rentals={guide.rentals}
          lang={lang}
          context={{
            destination: name,
            from: trip.start_date,
            to: trip.end_date,
            people: trip.party_size,
            motorbikes: motorbikes?.vehicles,
            carVehicle: car?.vehicle,
          }}
          strings={s}
          stringsVi={stringsVi}
          initialType={rentalFilter}
          attribution={guide.attribution?.provider ?? null}
        />
      </section>

      <div className="fixed inset-x-0 bottom-0 z-30 border-t border-border bg-background/90 backdrop-blur-md">
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-3 sm:px-6">
          <span className="text-sm text-muted-foreground">{draft.dirty ? s.trip.unsaved : ""}</span>
          <div className="flex items-center gap-2">
            {draft.dirty && (
              <Button variant="ghost" className="h-11 rounded-xl px-4" onClick={draft.reset} disabled={save.isPending}>
                {s.trip.discard}
              </Button>
            )}
            <Button className="h-11 rounded-xl px-5 font-semibold" onClick={onSave} disabled={!draft.dirty || save.isPending}>
              {save.isPending ? s.trip.saving : s.trip.save}
            </Button>
          </div>
        </div>
      </div>
    </div>
  );
}

function Heading({ id, title, onClear, s }: { id: string; title: string; onClear?: () => void; s: TTransportStrings }) {
  return (
    <div className="flex items-center justify-between gap-3">
      <h2 id={id} className="font-display text-2xl font-semibold tracking-tight text-foreground">
        {title}
      </h2>
      {onClear && (
        <Button variant="ghost" size="sm" className="h-8 rounded-lg" onClick={onClear}>
          <X data-icon="inline-start" />
          {s.trip.clear}
        </Button>
      )}
    </div>
  );
}

function PlannerSkeleton() {
  return (
    <div className="flex flex-col gap-6" aria-hidden>
      <div className="h-4 w-32 animate-pulse rounded-md bg-muted" />
      <div className="h-12 w-2/3 animate-pulse rounded-xl bg-muted" />
      <div className="grid gap-4 lg:grid-cols-2">
        {[0, 1, 2, 3].map((i) => (
          <div key={i} className="h-64 animate-pulse rounded-2xl bg-muted" />
        ))}
      </div>
    </div>
  );
}
