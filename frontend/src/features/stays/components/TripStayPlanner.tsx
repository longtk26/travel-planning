"use client";

import Link from "next/link";
import { ArrowLeft, CalendarDays, Info, Users, X } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { addDays, formatTripDates } from "@/features/trips/format";
import { generateItinerary } from "@/features/trips/api/trips-api";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";
import { useTripStay } from "../hooks/use-trip-stay";
import type { TStayStrings } from "../strings";
import { stayTypes, type TSaveStay, type TStay } from "../types";
import { AreaCards } from "./AreaCards";
import { SelectedStayPanel } from "./SelectedStayPanel";
import { StayCard } from "./StayCard";

type TCommonStrings = { notFound: string; notFoundHint: string; loadError: string; retry: string; people: string };

type TripStayPlannerProps = {
  lang: TLocale;
  tripId: string;
  strings: TStayStrings;
  stringsVi: TStayStrings;
  common: TCommonStrings;
};

const stampClass = (active: boolean) =>
  cn(
    "inline-flex h-9 items-center rounded-lg border px-3 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
    active ? "border-foreground bg-foreground text-background" : "border-border bg-card text-foreground hover:border-foreground/40",
  );

/** The trip's "where to stay" page (E4-S1/S2/S3/S4). It loads in the browser, which holds the trip's edit cookie. */
export function TripStayPlanner({ lang, tripId, strings: s, stringsVi, common }: TripStayPlannerProps) {
  const stay = useTripStay(tripId, lang);
  const data = stay.data;

  if (stay.isLoading) return <div className="h-96 animate-pulse rounded-2xl bg-muted" aria-hidden />;
  if (stay.notFound) {
    return (
      <div className="mx-auto flex max-w-xl flex-col gap-3 rounded-2xl border border-border bg-card p-6">
        <h1 className="font-display text-2xl font-semibold text-foreground">{common.notFound}</h1>
        <p className="text-sm text-muted-foreground">{common.notFoundHint}</p>
      </div>
    );
  }
  if (!data) {
    return (
      <div className="flex flex-col items-start gap-3 rounded-2xl border border-border bg-card p-6">
        <p className="text-sm text-muted-foreground">{common.loadError}</p>
        <Button variant="outline" onClick={stay.retry} className="rounded-xl">
          {common.retry}
        </Button>
      </div>
    );
  }

  const { trip, recommendation: rec, selected } = data;
  const nights = trip.nights;
  const message = { people: trip.party_size, from: trip.start_date, to: addDays(trip.start_date, nights) };

  function save(body: Omit<TSaveStay, "lang">, label = s.trip.saved) {
    stay.save.mutate(
      { ...body, lang },
      {
        onSuccess: (next) => {
          if (next.overfull_days.length > 0) {
            const days = next.overfull_days.map((d) => d + 1).join(", ");
            toast.warning(t(s.trip.overfull, { days }), {
              duration: 10000,
              action: {
                label: t(s.trip.regenerate, { n: next.overfull_days[0] + 1 }),
                onClick: () => {
                  void generateItinerary(tripId, lang, next.overfull_days[0]).then(() => {
                    window.location.href = routes.trip(lang, tripId);
                  });
                },
              },
            });
          } else {
            toast.success(label);
          }
        },
        onError: (error) => toast.error(error.message || s.trip.saveError),
      },
    );
  }

  function choose(st: TStay) {
    save({ accommodation_id: st.id, room_option: "", booked: false, actual_total_vnd: null });
  }

  return (
    <div className="flex flex-col gap-10 pb-10">
      <header className="flex flex-col gap-4">
        <Link
          href={routes.trip(lang, trip.id)}
          className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {s.trip.backToTrip}
        </Link>
        <span className="font-mono text-xs font-medium tracking-wider uppercase text-primary">
          {s.trip.eyebrow} · {trip.destination.name}
        </span>
        <h1 className="font-display text-4xl font-semibold tracking-tight text-foreground sm:text-5xl">{s.trip.title}</h1>
        <p className="max-w-[62ch] text-base leading-relaxed text-muted-foreground">{s.trip.subtitle}</p>
        <ul className="flex flex-wrap gap-2">
          {[
            { icon: <CalendarDays className="size-3.5 text-primary" />, text: formatTripDates(lang, trip.start_date, trip.days) },
            { icon: <Users className="size-3.5 text-primary" />, text: t(common.people, { count: trip.party_size }) },
          ].map((chip) => (
            <li key={chip.text} className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-card px-2.5 py-1 font-mono text-xs tabular-nums text-foreground">
              {chip.icon}
              {chip.text}
            </li>
          ))}
        </ul>
        {nights === 0 && (
          <p className="flex items-start gap-2 rounded-xl border border-border bg-muted px-3.5 py-2.5 text-sm text-foreground">
            <Info className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
            {s.trip.dayTrip}
          </p>
        )}
      </header>

      {selected && (
        <section className="flex flex-col gap-3" aria-labelledby="selected-title">
          <div className="flex items-center justify-between gap-3">
            <h2 id="selected-title" className="font-display text-2xl font-semibold tracking-tight text-foreground">
              {s.trip.yourStay}
            </h2>
            <Button
              variant="ghost"
              size="sm"
              className="h-8 rounded-lg"
              disabled={stay.save.isPending}
              onClick={() => save({ accommodation_id: null, room_option: "", booked: false, actual_total_vnd: null })}
            >
              <X data-icon="inline-start" />
              {s.trip.clear}
            </Button>
          </div>
          <StayCard stay={selected} lang={lang} strings={s} stringsVi={stringsVi} nights={nights} message={message} selected optionCode={trip.stay.room_option}>
            <SelectedStayPanel
              key={`${selected.id}-${trip.updated_at}`}
              stay={selected}
              initial={trip.stay}
              saving={stay.save.isPending}
              onSave={(body) => save(body)}
              strings={s}
            />
          </StayCard>
        </section>
      )}

      {nights > 0 && rec.areas.length > 0 && (
        <section className="flex flex-col gap-4" aria-labelledby="areas-title">
          <div className="flex flex-col gap-1">
            <h2 id="areas-title" className="font-display text-2xl font-semibold tracking-tight text-foreground">
              {s.areas}
            </h2>
            <p className="text-sm text-muted-foreground">{s.areasHint}</p>
          </div>
          <AreaCards areas={rec.areas} strings={s} selected={stay.area} onSelect={stay.setArea} />
        </section>
      )}

      {nights > 0 && (
        <section className="flex flex-col gap-4" aria-labelledby="stays-title">
          <div className="flex flex-wrap items-end justify-between gap-3">
            <h2 id="stays-title" className="font-display text-2xl font-semibold tracking-tight text-foreground">
              {s.places}
            </h2>
            <span className="font-mono text-xs text-muted-foreground">{t(s.placesCount, { count: rec.total })}</span>
          </div>
          <div className="flex flex-wrap gap-2">
            <button type="button" className={stampClass(stay.type === "")} onClick={() => stay.setType("")}>
              {s.filters.all}
            </button>
            {stayTypes.map((type) => (
              <button key={type} type="button" className={stampClass(stay.type === type)} aria-pressed={stay.type === type} onClick={() => stay.setType(type)}>
                {s.types[type]}
              </button>
            ))}
          </div>
          {rec.stays.length === 0 ? (
            <p className="rounded-2xl border border-dashed border-border bg-card p-5 text-sm text-muted-foreground">
              {stay.type || stay.area ? s.noStaysFiltered : s.noStays}
            </p>
          ) : (
            <div className={cn("grid gap-4 lg:grid-cols-2", stay.isFetching && "opacity-70")}>
              {rec.stays.map((st) => {
                const isChosen = selected?.id === st.id;
                return (
                  <StayCard
                    key={st.id}
                    stay={st}
                    lang={lang}
                    strings={s}
                    stringsVi={stringsVi}
                    nights={nights}
                    message={message}
                    selected={isChosen}
                    action={
                      <Button
                        size="sm"
                        variant={isChosen ? "secondary" : "default"}
                        className="h-9 rounded-lg px-3 font-semibold"
                        disabled={isChosen || stay.save.isPending}
                        onClick={() => choose(st)}
                      >
                        {isChosen ? s.trip.chosen : s.trip.choose}
                      </Button>
                    }
                  />
                );
              })}
            </div>
          )}
          <p className="text-xs text-muted-foreground">
            {s.estimated}
            {rec.attribution && ` ${t(s.attribution, { provider: rec.attribution.provider })}`}
          </p>
        </section>
      )}
    </div>
  );
}
