"use client";

import { useState } from "react";
import Link from "next/link";
import {
  CalendarDays,
  CircleCheck,
  History,
  Info,
  MoreHorizontal,
  NotebookPen,
  Plus,
  RefreshCw,
  Settings2,
  TriangleAlert,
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
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { StayDetailSheet } from "@/features/stays/components/StayDetailSheet";
import { StaySummary } from "@/features/stays/components/StaySummary";
import { useQuickStay } from "@/features/stays/hooks/use-quick-stay";
import type { TStay } from "@/features/stays/types";
import { TransportSummary } from "@/features/transport/components/TransportSummary";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatVndShort } from "@/lib/format";
import { cn } from "@/lib/utils";
import { addDays, durationLabel, formatDate, formatTripDates } from "../format";
import { useTripPlanner } from "../hooks/use-trip-planner";
import { noticeMessage, type TTripStrings } from "../strings";
import type { TItineraryItem } from "../types";
import { AddPlaceSheet } from "./AddPlaceSheet";
import { CostSummary } from "./CostSummary";
import { DayTimeline } from "./DayTimeline";
import { GeneratingPanel } from "./GeneratingPanel";
import { CustomItemDialog, EditTimeDialog, SwapDialog } from "./ItemDialogs";
import { PlaceDetailSheet, type TPlaceInspection } from "./PlaceDetailSheet";
import { ReviewPanel } from "./ReviewPanel";
import { TripSettingsDialog } from "./TripSettingsDialog";
import { TripWorkspaceHeader } from "./TripWorkspaceHeader";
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
  const [inspectedPlace, setInspectedPlace] = useState<TPlaceInspection | null>(null);
  const [inspectedStay, setInspectedStay] = useState<TStay | null>(null);
  const [summaryOpen, setSummaryOpen] = useState(false);
  const [confirmRegen, setConfirmRegen] = useState(false);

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
  // Group members may only look unless the owner lets everyone edit (Epic 5).
  const canEdit = detail.access?.can_edit ?? true;
  const busy = planner.isBusy || !canEdit;
  const day = days[planner.activeDay];
  const destinationName = trip.destination.name;
  const destinationSlug = lang === "en" ? trip.destination.slug_en : trip.destination.slug;
  // Legs are booked in an app when the group gets around by ride-hailing (E3-S4).
  const rideApps = detail.transport.local_mode === "ride_hailing" ? detail.transport.ride_apps : [];
  const stayBlock = detail.stay.available
    ? {
        href: routes.tripStay(lang, tripId),
        top: detail.stay.top,
        selected: detail.stay.selected,
        booked: detail.stay.booked,
        choose: (id: string) => quickStay.mutate(id),
        choosing: quickStay.isPending,
        inspect: (st: TStay) => setInspectedStay(st),
      }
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
    setSummaryOpen(false);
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

  // The last step is the cost estimate, which there is none of abroad.
  const generatingStrings = cost ? s : { ...s, progress: s.progress.slice(0, -1) };

  const perPersonShort =
    cost === null
      ? null
      : cost.per_person.min === cost.per_person.max
      ? formatVndShort(cost.per_person.min)
      : `${formatVndShort(cost.per_person.min)}–${formatVndShort(cost.per_person.max)}`;

  const stayMessageContext = {
    people: trip.party_size,
    from: trip.start_date,
    to: addDays(trip.start_date, trip.nights),
  };

  const headerActions = (
    <>
      {hasPlan && (
        <Button
          variant="outline"
          size="sm"
          className="h-9 rounded-lg"
          onClick={planner.undo}
          disabled={!planner.canUndo || busy}
        >
          <Undo2 data-icon="inline-start" />
          {s.actions.undo}
        </Button>
      )}

      {/* Laptop / tablet inline tools */}
      <div className="hidden items-center gap-2 md:flex">
        {hasPlan && (
          <Button variant="outline" size="sm" className="h-9 rounded-lg" onClick={() => planner.setPanel("history")}>
            <History data-icon="inline-start" />
            {s.actions.history}
          </Button>
        )}
        <Button variant="outline" size="sm" className="h-9 rounded-lg" onClick={() => planner.setPanel("settings")} disabled={busy}>
          <Settings2 data-icon="inline-start" />
          {s.actions.settings}
        </Button>
        {hasPlan && (
          <Button size="sm" className="h-9 rounded-lg font-semibold" disabled={busy} onClick={() => setConfirmRegen(true)}>
            <RefreshCw data-icon="inline-start" />
            {s.actions.regenerate}
          </Button>
        )}
      </div>

      {/* Mobile compact overflow menu so the header never wraps into 3 rows */}
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button variant="outline" size="sm" className="h-9 rounded-lg md:hidden" disabled={busy}>
            <MoreHorizontal data-icon="inline-start" />
            {s.actions.more}
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-52">
          <DropdownMenuItem onSelect={() => planner.setPanel("settings")}>
            <Settings2 />
            {s.actions.settings}
          </DropdownMenuItem>
          {hasPlan && (
            <>
              <DropdownMenuItem onSelect={() => planner.setPanel("history")}>
                <History />
                {s.actions.history}
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem onSelect={() => setConfirmRegen(true)}>
                <RefreshCw />
                {s.actions.regenerate}
              </DropdownMenuItem>
            </>
          )}
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  );

  return (
    <div className="flex flex-col gap-6 sm:gap-8">
      <div className="flex flex-col gap-3">
        <TripWorkspaceHeader
          lang={lang}
          tripId={trip.id}
          activeTab="itinerary"
          destination={trip.destination}
          title={t(s.title, { name: destinationName, days: durationLabel(s.plan.presetLabel, s.plan.dayTrip, trip.days, trip.nights) })}
          chips={chips}
          showStayTab={detail.stay.available}
          actions={headerActions}
          strings={s.workspace}
        />

        {trip.generated_source && hasPlan && (
          <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <Info className="size-3.5 shrink-0" aria-hidden />
            {s.sources[trip.generated_source]}
          </p>
        )}
        {!canEdit && (
          <p className="flex items-center gap-1.5 rounded-xl border border-border bg-muted px-3.5 py-2.5 text-sm text-foreground">
            <Info className="size-4 shrink-0 text-muted-foreground" aria-hidden />
            {s.group.viewOnly}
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
      </div>

      {!hasPlan || generatingAll ? (
        <GeneratingPanel generating={planner.generate.isPending} onGenerate={() => planner.runGenerate(undefined)} strings={generatingStrings} />
      ) : (
        <>
          {/* Mobile operational summary strip: validation + per-person budget in one tap without scrolling to the bottom */}
          <div className={cn("grid gap-2 lg:hidden", perPersonShort && "grid-cols-2")}>
            <button
              type="button"
              onClick={() => setSummaryOpen(true)}
              className={cn(
                "flex min-h-11 items-center gap-2 rounded-xl border px-3 py-2 text-left text-xs font-semibold transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
                violations.length > 0
                  ? "border-ochre/50 bg-ochre-soft/75 text-foreground"
                  : "border-pine/30 bg-pine-soft/75 text-pine-foreground",
              )}
            >
              {violations.length > 0 ? (
                <TriangleAlert className="size-4 shrink-0 text-ochre" aria-hidden />
              ) : (
                <CircleCheck className="size-4 shrink-0 text-pine" aria-hidden />
              )}
              <span className="truncate">
                {violations.length > 0 ? t(s.workspace.issuesCount, { count: violations.length }) : s.workspace.allChecksPass}
              </span>
            </button>

            {perPersonShort && (
              <button
                type="button"
                onClick={() => setSummaryOpen(true)}
                className="flex min-h-11 items-center justify-between gap-2 rounded-xl border border-border bg-card px-3 py-2 text-left transition-colors hover:border-primary/40 focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
              >
                <span className="flex min-w-0 items-center gap-1.5">
                  <Wallet className="size-4 shrink-0 text-pine" aria-hidden />
                  <span className="truncate font-mono text-xs font-semibold tabular-nums text-foreground">
                    {perPersonShort}
                    <span className="font-sans font-normal text-muted-foreground">{s.perPerson}</span>
                  </span>
                </span>
              </button>
            )}
          </div>

          <div className="grid gap-8 lg:grid-cols-[minmax(0,1.6fr)_minmax(0,0.9fr)] lg:items-start lg:gap-10">
            <Tabs value={String(planner.activeDay)} onValueChange={(v) => planner.setActiveDay(Number(v))} className="flex flex-col gap-5">
              {/* Sticky horizontal day rail on mobile; inline flex bar on desktop */}
              <div className="sticky top-14 z-20 -mx-4 flex flex-col gap-2.5 border-y border-border bg-background/92 px-4 py-2.5 backdrop-blur-md sm:top-16 sm:mx-0 sm:rounded-2xl sm:border sm:px-3 lg:static lg:flex-row lg:items-center lg:justify-between lg:border-0 lg:bg-transparent lg:p-0 lg:backdrop-blur-none">
                <TabsList className="flex h-auto w-full flex-nowrap justify-start gap-1 overflow-x-auto rounded-xl bg-muted p-1 no-scrollbar group-data-horizontal/tabs:h-auto lg:w-auto lg:flex-wrap">
                  {days.map((d) => (
                    <TabsTrigger
                      key={d.index}
                      value={String(d.index)}
                      className="flex h-auto min-w-[4.75rem] flex-none flex-col items-start gap-0.5 rounded-lg px-3 py-1.5 data-active:bg-card"
                    >
                      <span className="text-sm leading-tight font-semibold">{t(s.dayTab, { n: d.index + 1 })}</span>
                      <span className="font-mono text-[0.68rem] leading-tight text-muted-foreground tabular-nums">
                        {formatDate(lang, d.date)}
                      </span>
                    </TabsTrigger>
                  ))}
                </TabsList>

                <div className="grid grid-cols-2 gap-2 lg:flex lg:shrink-0">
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
                    <GeneratingPanel generating onGenerate={() => undefined} strings={generatingStrings} />
                  ) : (
                    <DayTimeline
                      lang={lang}
                      day={d}
                      dayCount={days.length}
                      destinationName={destinationName}
                      violations={violations}
                      disabled={busy}
                      actionsFor={actionsFor(d.index)}
                      onInspectPlace={setInspectedPlace}
                      onReorder={(from, to) => planner.editor.reorder(d.index, from, to)}
                      onRegenerateDay={() => planner.runGenerate(d.index)}
                      rideApps={rideApps}
                      transportHref={trip.destination.requested ? null : routes.tripTransport(lang, tripId)}
                      stay={stayBlock}
                      strings={s}
                    />
                  )}
                </TabsContent>
              ))}
            </Tabs>

            <aside id="trip-summary" className="flex flex-col gap-4 lg:sticky lg:top-24">
              <ReviewPanel days={days} violations={violations} onJump={jump} strings={s} />
              {!trip.destination.requested && <TransportSummary detail={detail} lang={lang} strings={s.transport} />}
              <StaySummary detail={detail} lang={lang} strings={s.stay} onInspectStay={setInspectedStay} />
              {cost && <CostSummary cost={cost} strings={s} />}
              {detail.attribution && (
                <p className="text-xs text-muted-foreground">{t(s.attribution, { provider: detail.attribution.provider })}</p>
              )}
              <p className="text-xs leading-relaxed text-muted-foreground">{s.privacy}</p>
            </aside>
          </div>
        </>
      )}

      {/* Mobile Overview Bottom Sheet (Review + Budget + Transport + Stay) */}
      <Sheet open={summaryOpen} onOpenChange={setSummaryOpen}>
        <SheetContent
          side="bottom"
          className="max-h-[88dvh] gap-0 rounded-t-2xl border-t border-border bg-background p-0 pb-[env(safe-area-inset-bottom)]"
        >
          <div className="flex justify-center pt-2.5 pb-1" aria-hidden>
            <span className="h-1 w-10 rounded-full bg-border" />
          </div>
          <SheetHeader className="border-b border-border px-5 pt-2 pb-3 pr-12 text-left">
            <SheetTitle className="font-display text-xl">{s.workspace.summaryTitle}</SheetTitle>
            <SheetDescription className="sr-only">{s.workspace.summary}</SheetDescription>
          </SheetHeader>
          <div className="flex flex-1 flex-col gap-4 overflow-y-auto px-4 py-4">
            <ReviewPanel days={days} violations={violations} onJump={jump} strings={s} />
            {cost && <CostSummary cost={cost} strings={s} />}
            <StaySummary
              detail={detail}
              lang={lang}
              strings={s.stay}
              onInspectStay={(st) => {
                setSummaryOpen(false);
                setInspectedStay(st);
              }}
            />
            {!trip.destination.requested && <TransportSummary detail={detail} lang={lang} strings={s.transport} />}
          </div>
        </SheetContent>
      </Sheet>

      {/* Regenerate confirmation (shared by desktop button and mobile overflow menu) */}
      <AlertDialog open={confirmRegen} onOpenChange={setConfirmRegen}>
        <AlertDialogContent className="rounded-2xl">
          <AlertDialogHeader>
            <AlertDialogTitle>{s.actions.regenerateTitle}</AlertDialogTitle>
            <AlertDialogDescription>{s.actions.regenerateHint}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel className="rounded-xl">{s.actions.cancel}</AlertDialogCancel>
            <AlertDialogAction
              className="rounded-xl"
              onClick={() => {
                setConfirmRegen(false);
                planner.runGenerate(undefined);
              }}
            >
              {s.actions.confirm}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <PlaceDetailSheet
        lang={lang}
        destinationSlug={destinationSlug}
        selection={inspectedPlace}
        rideApps={rideApps}
        disabled={busy}
        onClose={() => setInspectedPlace(null)}
        onEditTime={() => {
          if (inspectedPlace) planner.setEditing({ day: inspectedPlace.dayIndex, item: inspectedPlace.item });
        }}
        onSwap={() => {
          if (inspectedPlace) planner.setSwapping({ day: inspectedPlace.dayIndex, item: inspectedPlace.item });
        }}
        strings={s}
      />

      <StayDetailSheet
        stay={inspectedStay}
        lang={lang}
        nights={trip.nights}
        message={stayMessageContext}
        chosen={Boolean(inspectedStay && detail.stay.selected?.id === inspectedStay.id)}
        choosing={quickStay.isPending}
        manageHref={routes.tripStay(lang, tripId)}
        onChoose={(id) => quickStay.mutate(id)}
        onClose={() => setInspectedStay(null)}
        strings={s.stay}
        copyLabel={s.placeSheet.copyAddress}
        addressCopiedLabel={s.placeSheet.addressCopied}
      />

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
    <div className="flex flex-col gap-6 sm:gap-8" aria-hidden>
      <div className="flex flex-col gap-3">
        <div className="h-4 w-24 animate-pulse rounded-md bg-muted" />
        <div className="h-11 w-2/3 animate-pulse rounded-xl bg-muted" />
        <div className="h-10 w-full animate-pulse rounded-xl bg-muted sm:w-80" />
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
