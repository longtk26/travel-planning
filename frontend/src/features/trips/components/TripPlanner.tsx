"use client";

import Link from "next/link";
import {
  ArrowLeft,
  BedDouble,
  Route,
  CalendarDays,
  History,
  Info,
  NotebookPen,
  Plus,
  RefreshCw,
  Settings2,
  Undo2,
  Users,
  Wallet,
} from "lucide-react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { durationLabel, formatDate, formatTripDates } from "../format";
import { useTripPlanner } from "../hooks/use-trip-planner";
import { noticeMessage, type TTripStrings } from "../strings";
import type { TItineraryItem } from "../types";
import { AddPlaceSheet } from "./AddPlaceSheet";
import { StaySummary } from "@/features/stays/components/StaySummary";
import { useQuickStay } from "@/features/stays/hooks/use-quick-stay";
import { TransportSummary } from "@/features/transport/components/TransportSummary";
import { CostSummary } from "./CostSummary";
import { DayTimeline } from "./DayTimeline";
import { GeneratingPanel } from "./GeneratingPanel";
import { CustomItemDialog, EditTimeDialog, SwapDialog } from "./ItemDialogs";
import { ReviewPanel } from "./ReviewPanel";
import { TripSettingsDialog } from "./TripSettingsDialog";
import { VersionHistorySheet } from "./VersionHistorySheet";

type TripPlannerProps = {
  lang: TLocale;
  tripId: string;
  autoGenerate: boolean;
  addPlaceId: string | null;
  strings: TTripStrings;
};

export function TripPlanner({ lang, tripId, autoGenerate, addPlaceId, strings: s }: TripPlannerProps) {
  const planner = useTripPlanner(tripId, lang, s, { autoGenerate, addPlaceId });
  const { detail } = planner;
  const quickStay = useQuickStay(tripId, lang, { saved: s.stay.trip.saved, error: s.stay.trip.saveError });

  if (planner.isLoading) return <PlannerSkeleton />;
  if (planner.notFound) {
    return (
      <div className="mx-auto flex max-w-xl flex-col items-start gap-3 rounded-2xl border border-border bg-card p-6">
        <h1 className="font-display text-2xl font-semibold text-foreground">{s.notFound}</h1>
        <p className="text-sm leading-relaxed text-muted-foreground">{s.notFoundHint}</p>
        <Button asChild className="mt-2 h-11 rounded-xl px-5 font-semibold">
          <Link href={routes.home(lang)}>{s.emptyCta}</Link>
        </Button>
      </div>
    );
  }
  if (!detail) {
    return (
      <div className="flex flex-col items-start gap-3 rounded-2xl border border-border bg-card p-6">
        <p className="text-sm text-muted-foreground">{s.loadError}</p>
        <Button variant="outline" onClick={() => planner.retry()} className="rounded-xl">
          {s.retry}
        </Button>
      </div>
    );
  }

  const { trip, days, violations, cost } = detail;
  const hasPlan = trip.itinerary_version > 0;
  const generatingAll = planner.generate.isPending && planner.generate.variables === undefined;
  const busy = planner.isBusy;
  const day = days[planner.activeDay];
  const destinationName = trip.destination.name;
  const destinationSlug = lang === "en" ? trip.destination.slug_en : trip.destination.slug;
  // Legs are booked in an app when the group gets around by ride-hailing (E3-S4).
  const rideApps = detail.transport.local_mode === "ride_hailing" ? detail.transport.ride_apps : [];
  const stayBlock = detail.stay.available
    ? { href: routes.tripStay(lang, tripId), top: detail.stay.top, choose: (id: string) => quickStay.mutate(id), choosing: quickStay.isPending }
    : undefined;

  function actionsFor(dayIndex: number) {
    return (item: TItineraryItem) => ({
      toggleLock: () => planner.editor.toggleLock(dayIndex, item.id),
      editTime: () => planner.setEditing({ day: dayIndex, item }),
      swap: () => planner.setSwapping({ day: dayIndex, item }),
      remove: () => planner.editor.remove(dayIndex, item.id),
      moveTo: (to: number) => planner.editor.moveToDay(dayIndex, item.id, to),
    });
  }

  function jump(dayIndex: number, itemId?: string) {
    planner.setActiveDay(dayIndex);
    if (itemId) {
      window.requestAnimationFrame(() =>
        document.getElementById(`item-${itemId}`)?.scrollIntoView({ behavior: "smooth", block: "center" }),
      );
    }
  }

  const chips = [
    { icon: <CalendarDays className="size-3.5 text-primary" />, text: formatTripDates(lang, trip.start_date, trip.days) },
    { icon: <Users className="size-3.5 text-primary" />, text: t(s.people, { count: trip.party_size }) },
    { icon: <Wallet className="size-3.5 text-pine" />, text: `${s.plan.budgets[trip.budget_level]} · ${s.plan.paces[trip.pace]}` },
  ];

  return (
    <div className="flex flex-col gap-8">
      <header className="flex flex-col gap-5">
        <Link
          href={routes.destination(lang, destinationSlug)}
          className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {destinationName}
        </Link>
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div className="flex flex-col gap-2">
            <span className="font-mono text-xs font-medium tracking-wider uppercase text-primary">{s.eyebrow}</span>
            <h1 className="font-display text-4xl font-semibold tracking-tight text-foreground sm:text-5xl">
              {t(s.title, { name: destinationName, days: durationLabel(s.plan.presetLabel, s.plan.dayTrip, trip.days, trip.nights) })}
            </h1>
            <ul className="flex flex-wrap gap-2 pt-1">
              {chips.map((chip) => (
                <li
                  key={chip.text}
                  className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-card px-2.5 py-1 font-mono text-xs tabular-nums text-foreground"
                >
                  <span aria-hidden>{chip.icon}</span>
                  {chip.text}
                </li>
              ))}
            </ul>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {hasPlan && (
              <>
                <Button variant="outline" size="sm" className="h-9 rounded-lg" onClick={planner.undo} disabled={!planner.canUndo || busy}>
                  <Undo2 data-icon="inline-start" />
                  {s.actions.undo}
                </Button>
                <Button variant="outline" size="sm" className="h-9 rounded-lg" onClick={() => planner.setPanel("history")}>
                  <History data-icon="inline-start" />
                  {s.actions.history}
                </Button>
              </>
            )}
            <Button asChild variant="outline" size="sm" className="h-9 rounded-lg">
              <Link href={routes.tripTransport(lang, tripId)}>
                <Route data-icon="inline-start" />
                {s.actions.transport}
              </Link>
            </Button>
            {detail.stay.available && (
              <Button asChild variant="outline" size="sm" className="h-9 rounded-lg">
                <Link href={routes.tripStay(lang, tripId)}>
                  <BedDouble data-icon="inline-start" />
                  {s.actions.stay}
                </Link>
              </Button>
            )}
            <Button variant="outline" size="sm" className="h-9 rounded-lg" onClick={() => planner.setPanel("settings")} disabled={busy}>
              <Settings2 data-icon="inline-start" />
              {s.actions.settings}
            </Button>
            {hasPlan && (
              <AlertDialog>
                <AlertDialogTrigger asChild>
                  <Button size="sm" className="h-9 rounded-lg font-semibold" disabled={busy}>
                    <RefreshCw data-icon="inline-start" />
                    {s.actions.regenerate}
                  </Button>
                </AlertDialogTrigger>
                <AlertDialogContent className="rounded-2xl">
                  <AlertDialogHeader>
                    <AlertDialogTitle>{s.actions.regenerateTitle}</AlertDialogTitle>
                    <AlertDialogDescription>{s.actions.regenerateHint}</AlertDialogDescription>
                  </AlertDialogHeader>
                  <AlertDialogFooter>
                    <AlertDialogCancel className="rounded-xl">{s.actions.cancel}</AlertDialogCancel>
                    <AlertDialogAction className="rounded-xl" onClick={() => planner.runGenerate(undefined)}>
                      {s.actions.confirm}
                    </AlertDialogAction>
                  </AlertDialogFooter>
                </AlertDialogContent>
              </AlertDialog>
            )}
          </div>
        </div>
        {trip.generated_source && hasPlan && (
          <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <Info className="size-3.5" aria-hidden />
            {s.sources[trip.generated_source]}
          </p>
        )}
        {trip.notices.length > 0 && (
          <ul className="flex flex-col gap-1.5">
            {trip.notices.map((n) => (
              <li key={`${n.code}-${n.place_id}`} className="rounded-xl border border-ochre/50 bg-ochre-soft px-3.5 py-2.5 text-sm text-foreground">
                {noticeMessage(n, s)}
              </li>
            ))}
          </ul>
        )}
      </header>

      {!hasPlan || generatingAll ? (
        <GeneratingPanel generating={planner.generate.isPending} onGenerate={() => planner.runGenerate(undefined)} strings={s} />
      ) : (
        <div className="grid gap-8 lg:grid-cols-[minmax(0,1.6fr)_minmax(0,0.9fr)] lg:items-start lg:gap-10">
          <Tabs value={String(planner.activeDay)} onValueChange={(v) => planner.setActiveDay(Number(v))} className="flex flex-col gap-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <TabsList className="h-auto flex-wrap justify-start gap-1 rounded-xl bg-muted p-1 group-data-horizontal/tabs:h-auto">
                {days.map((d) => (
                  <TabsTrigger
                    key={d.index}
                    value={String(d.index)}
                    className="flex h-auto flex-none flex-col items-start gap-0.5 rounded-lg px-3 py-1.5 data-active:bg-card"
                  >
                    <span className="text-sm leading-tight font-semibold">{t(s.dayTab, { n: d.index + 1 })}</span>
                    <span className="font-mono text-[0.68rem] leading-tight text-muted-foreground tabular-nums">{formatDate(lang, d.date)}</span>
                  </TabsTrigger>
                ))}
              </TabsList>
              <div className="flex flex-wrap gap-2">
                <Button variant="outline" size="sm" className="h-9 rounded-lg" onClick={() => planner.setPanel("add")} disabled={busy}>
                  <Plus data-icon="inline-start" />
                  {s.actions.addPlace}
                </Button>
                <Button variant="outline" size="sm" className="h-9 rounded-lg" onClick={() => planner.setPanel("custom")} disabled={busy}>
                  <NotebookPen data-icon="inline-start" />
                  {s.actions.addCustom}
                </Button>
              </div>
            </div>
            {days.map((d) => (
              <TabsContent key={d.index} value={String(d.index)} className="mt-0">
                {planner.generate.isPending && planner.generate.variables === d.index ? (
                  <GeneratingPanel generating onGenerate={() => undefined} strings={s} />
                ) : (
                  <DayTimeline
                    lang={lang}
                    day={d}
                    dayCount={days.length}
                    destinationName={destinationName}
                    violations={violations}
                    disabled={busy}
                    actionsFor={actionsFor(d.index)}
                    onReorder={(from, to) => planner.editor.reorder(d.index, from, to)}
                    onRegenerateDay={() => planner.runGenerate(d.index)}
                    rideApps={rideApps}
                    transportHref={routes.tripTransport(lang, tripId)}
                    stay={stayBlock}
                    strings={s}
                  />
                )}
              </TabsContent>
            ))}
          </Tabs>

          <aside className="flex flex-col gap-4 lg:sticky lg:top-24">
            <ReviewPanel days={days} violations={violations} onJump={jump} strings={s} />
            <TransportSummary detail={detail} lang={lang} strings={s.transport} />
            <StaySummary detail={detail} lang={lang} strings={s.stay} />
            <CostSummary cost={cost} strings={s} />
            {detail.attribution && (
              <p className="text-xs text-muted-foreground">{t(s.attribution, { provider: detail.attribution.provider })}</p>
            )}
            <p className="text-xs leading-relaxed text-muted-foreground">{s.privacy}</p>
          </aside>
        </div>
      )}

      <EditTimeDialog
        item={planner.editing?.item ?? null}
        onClose={() => planner.setEditing(null)}
        onSave={(start, duration, shift) =>
          planner.editing && planner.editor.setTime(planner.editing.day, planner.editing.item.id, start, duration, shift)
        }
        strings={s}
      />
      <SwapDialog
        lang={lang}
        tripId={tripId}
        item={planner.swapping?.item ?? null}
        onClose={() => planner.setSwapping(null)}
        onChoose={(placeId) => planner.swapping && planner.editor.swap(planner.swapping.day, planner.swapping.item.id, placeId)}
        strings={s}
      />
      <CustomItemDialog
        open={planner.panel === "custom"}
        defaultStart={day ? lastEnd(day.items, day.start_min) : 9 * 60}
        onClose={() => planner.setPanel(null)}
        onSave={(item) => planner.editor.addCustom(planner.activeDay, item)}
        strings={s}
      />
      <AddPlaceSheet
        lang={lang}
        destinationSlug={trip.destination.slug}
        open={planner.panel === "add"}
        onOpenChange={(open) => planner.setPanel(open ? "add" : null)}
        dayCount={days.length}
        day={planner.activeDay}
        onDayChange={planner.setActiveDay}
        inTrip={planner.inTrip}
        onAdd={planner.addFromCatalog}
        strings={s}
      />
      <VersionHistorySheet
        lang={lang}
        tripId={tripId}
        open={planner.panel === "history"}
        onOpenChange={(open) => planner.setPanel(open ? "history" : null)}
        onRestore={planner.runRestore}
        disabled={busy}
        strings={s}
      />
      <TripSettingsDialog
        trip={trip}
        open={planner.panel === "settings"}
        onOpenChange={(open) => planner.setPanel(open ? "settings" : null)}
        onSave={(input) => planner.update.mutate(input)}
        strings={s}
      />
    </div>
  );
}

/** End of the last activity before the departure: a sensible start for a new custom item. */
function lastEnd(items: TItineraryItem[], fallback: number): number {
  const stops = items.filter((i) => i.type !== "transport");
  return stops.length ? stops[stops.length - 1].end_min : fallback;
}

function PlannerSkeleton() {
  return (
    <div className="flex flex-col gap-8" aria-hidden>
      <div className="flex flex-col gap-3">
        <div className="h-4 w-24 animate-pulse rounded-md bg-muted" />
        <div className="h-12 w-2/3 animate-pulse rounded-xl bg-muted" />
        <div className="h-7 w-80 animate-pulse rounded-lg bg-muted" />
      </div>
      <div className="grid gap-8 lg:grid-cols-[minmax(0,1.6fr)_minmax(0,0.9fr)]">
        <div className="flex flex-col gap-3">
          {[0, 1, 2, 3].map((i) => (
            <div key={i} className="h-24 animate-pulse rounded-2xl bg-muted" />
          ))}
        </div>
        <div className="h-80 animate-pulse rounded-2xl bg-muted" />
      </div>
    </div>
  );
}
