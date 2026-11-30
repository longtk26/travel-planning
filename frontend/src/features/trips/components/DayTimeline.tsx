"use client";

import { Fragment } from "react";
import {
  closestCenter,
  DndContext,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  type DragEndEvent,
} from "@dnd-kit/core";
import { SortableContext, sortableKeyboardCoordinates, verticalListSortingStrategy } from "@dnd-kit/sortable";
import { Bike, Car, ExternalLink, Footprints, Map, RefreshCw, Smartphone } from "lucide-react";
import { useOpenApp } from "@/features/transport/hooks/use-open-app";
import type { TProvider } from "@/features/transport/types";
import { Button } from "@/components/ui/button";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatDistance, formatDuration, formatVndShort } from "@/lib/format";
import { formatDate } from "../format";
import { itemTitle, violationMessage, type TTripStrings } from "../strings";
import type { TItineraryDay, TItineraryItem, TTravelLeg, TViolation } from "../types";
import { ItineraryItemRow, type TItemActions, type TStayBlock } from "./ItineraryItemRow";
import type { TPlaceInspection } from "./PlaceDetailSheet";

const embedKey = process.env.NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY;
const minGapToShow = 45;

type DayTimelineProps = {
  lang: TLocale;
  day: TItineraryDay;
  dayCount: number;
  destinationName: string;
  violations: TViolation[];
  disabled: boolean;
  actionsFor: (item: TItineraryItem) => TItemActions;
  onInspectPlace: (inspection: TPlaceInspection) => void;
  onReorder: (from: number, to: number) => void;
  onRegenerateDay: () => void;
  /** Ride-hailing apps to book legs with (when the trip gets around by ride-hailing or taxi). */
  rideApps: TProvider[];
  /** Where to choose transport; null = none for this destination (prepared on request: places only). */
  transportHref: string | null;
  stay?: TStayBlock;
  strings: TTripStrings;
};

const modeIcon = { walk: Footprints, motorbike: Bike, car: Car };

type LegRowProps = { leg: TTravelLeg; lang: TLocale; rideApps: TProvider[]; dropOff: string; strings: TTripStrings };

/** Move to the next stop; ridden legs can be booked in a ride-hailing app with an estimated fare (E3-S4). */
function LegRow({ leg, lang, rideApps, dropOff, strings: s }: LegRowProps) {
  const Icon = modeIcon[leg.mode];
  const openApp = useOpenApp();
  const bookable = leg.mode !== "walk" && rideApps.length > 0;
  return (
    <li aria-hidden={false} className="grid grid-cols-[3rem_minmax(0,1fr)] gap-2.5 sm:grid-cols-[4rem_minmax(0,1fr)] sm:gap-3">
      <span />
      <span className="flex flex-wrap items-center gap-x-2 gap-y-1.5 border-l border-dashed border-border py-2 pl-4 font-mono text-xs tabular-nums text-muted-foreground">
        <Icon className="size-3.5 text-monsoon" aria-hidden />
        {t(s.leg, { mode: s.modes[leg.mode], minutes: leg.minutes, distance: formatDistance(lang, leg.distance_m) })}
        {leg.cost_max_vnd > 0 && (
          <span title={s.transport.fareDisclaimer}>
            · ≈ {formatVndShort(leg.cost_min_vnd)}–{formatVndShort(leg.cost_max_vnd)}
          </span>
        )}
        {bookable && (
          <span className="flex flex-wrap items-center gap-1.5 font-sans">
            {rideApps.map((app) => (
              <button
                key={app.id}
                type="button"
                onClick={() => openApp(app, dropOff)}
                aria-label={t(s.transport.openApp, { app: app.name })}
                className="inline-flex h-8 items-center gap-1 rounded-lg border border-border bg-card px-2.5 text-xs font-semibold text-foreground transition-colors hover:border-foreground/40 focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none sm:h-7 sm:px-2 sm:text-[0.72rem]"
              >
                <Smartphone className="size-3 text-monsoon" aria-hidden />
                {app.name}
              </button>
            ))}
          </span>
        )}
      </span>
    </li>
  );
}

function GapRow({ minutes, strings: s }: { minutes: number; strings: TTripStrings }) {
  return (
    <li className="grid grid-cols-[3rem_minmax(0,1fr)] gap-2.5 sm:grid-cols-[4rem_minmax(0,1fr)] sm:gap-3">
      <span />
      <span className="rounded-xl border border-dashed border-border bg-muted/40 px-3 py-1.5 text-xs text-muted-foreground">
        {t(s.free, { duration: formatDuration(s.units, minutes) })}
      </span>
    </li>
  );
}

/** Google Maps directions through the day's places: a free deep link, plus the embed when a browser key is set. */
function dayRoute(day: TItineraryDay) {
  const stops = day.items.filter((i) => i.place?.google_place_id && i.place.available).map((i) => i.place!);
  if (stops.length < 2) return null;
  const origin = stops[0];
  const destination = stops[stops.length - 1];
  const middle = stops.slice(1, -1).slice(0, 8);
  const link = new URLSearchParams({
    api: "1",
    origin: origin.name,
    origin_place_id: origin.google_place_id!,
    destination: destination.name,
    destination_place_id: destination.google_place_id!,
  });
  if (middle.length) {
    link.set("waypoints", middle.map((p) => p.name).join("|"));
    link.set("waypoint_place_ids", middle.map((p) => p.google_place_id).join("|"));
  }
  const embed = embedKey
    ? `https://www.google.com/maps/embed/v1/directions?${new URLSearchParams({
        key: embedKey,
        origin: `place_id:${origin.google_place_id}`,
        destination: `place_id:${destination.google_place_id}`,
        ...(middle.length ? { waypoints: middle.map((p) => `place_id:${p.google_place_id}`).join("|") } : {}),
        mode: "driving",
        region: "VN", // abroad too: it decides how Google draws disputed borders
      })}`
    : null;
  return { link: `https://www.google.com/maps/dir/?${link}`, embed };
}

export function DayTimeline({
  lang,
  day,
  dayCount,
  destinationName,
  violations,
  disabled,
  actionsFor,
  onInspectPlace,
  onReorder,
  onRegenerateDay,
  rideApps,
  transportHref,
  stay,
  strings: s,
}: DayTimelineProps) {
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  );
  const route = dayRoute(day);
  const dayViolations = violations.filter((v) => v.day_index === day.index && !v.item_id);

  function onDragEnd(event: DragEndEvent) {
    const { active, over } = event;
    if (!over || active.id === over.id) return;
    const from = day.items.findIndex((i) => i.id === active.id);
    const to = day.items.findIndex((i) => i.id === over.id);
    if (from >= 0 && to >= 0 && day.items[to]?.type !== "transport") onReorder(from, to);
  }

  return (
    <section aria-labelledby={`day-${day.index}`} className="flex flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <h2 id={`day-${day.index}`} className="font-display text-2xl font-semibold tracking-tight text-foreground">
          {t(s.dayHeading, { n: day.index + 1, date: formatDate(lang, day.date, true) })}
        </h2>
        <div className="flex flex-wrap items-center gap-2">
          {route && (
            <Button asChild variant="outline" size="sm" className="h-8 rounded-lg">
              <a href={route.link} target="_blank" rel="noopener noreferrer">
                <Map data-icon="inline-start" />
                {s.actions.dayRoute}
              </a>
            </Button>
          )}
          <Button variant="outline" size="sm" className="h-8 rounded-lg" onClick={onRegenerateDay} disabled={disabled}>
            <RefreshCw data-icon="inline-start" />
            {s.actions.regenerateDay}
          </Button>
        </div>
      </div>

      {dayViolations.length > 0 && (
        <ul className="flex flex-col gap-1.5">
          {dayViolations.map((v, i) => (
            <li key={`${v.code}-${i}`} className="rounded-xl bg-ochre-soft px-3 py-2 text-xs font-medium text-foreground">
              {violationMessage(v, s)}
            </li>
          ))}
        </ul>
      )}

      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={onDragEnd}>
        <SortableContext items={day.items.map((i) => i.id)} strategy={verticalListSortingStrategy}>
          <ol className="flex flex-col gap-1">
            {day.items.map((item, index) => {
              const prev = day.items[index - 1];
              const next = day.items[index + 1];
              const gap = next ? next.start_min - item.end_min - (item.travel_to_next?.minutes ?? 0) : 0;
              const baseActions = actionsFor(item);
              const itemActions: TItemActions = {
                ...baseActions,
                moveUp: prev && prev.type !== "transport" ? () => onReorder(index, index - 1) : undefined,
                moveDown: next && next.type !== "transport" ? () => onReorder(index, index + 1) : undefined,
              };
              return (
                <Fragment key={item.id}>
                  <ItineraryItemRow
                    lang={lang}
                    item={item}
                    dayCount={dayCount}
                    dayIndex={day.index}
                    destinationName={destinationName}
                    violations={violations.filter((v) => v.item_id === item.id)}
                    actions={itemActions}
                    disabled={disabled}
                    onInspectPlace={
                      item.place?.available
                        ? () =>
                            onInspectPlace({
                              item,
                              dayIndex: day.index,
                              prevTitle: prev ? itemTitle(prev, s, destinationName) : undefined,
                              incomingLeg: prev?.travel_to_next ?? null,
                            })
                        : undefined
                    }
                    transportHref={transportHref}
                    stay={stay}
                    strings={s}
                  />
                  {item.travel_to_next && (
                    <LegRow
                      leg={item.travel_to_next}
                      lang={lang}
                      rideApps={rideApps}
                      dropOff={next ? itemTitle(next, s, destinationName) : ""}
                      strings={s}
                    />
                  )}
                  {gap >= minGapToShow && <GapRow minutes={gap} strings={s} />}
                </Fragment>
              );
            })}
          </ol>
        </SortableContext>
      </DndContext>

      {rideApps.length > 0 && day.items.some((i) => i.travel_to_next && i.travel_to_next.mode !== "walk") && (
        <p className="text-xs text-muted-foreground">{s.transport.fareDisclaimer}</p>
      )}

      {route?.embed && (
        <div className="overflow-hidden rounded-2xl border border-border bg-card p-2">
          <iframe
            title={s.actions.dayRoute}
            src={route.embed}
            loading="lazy"
            referrerPolicy="strict-origin-when-cross-origin"
            className="aspect-16/10 w-full rounded-xl bg-muted"
          />
        </div>
      )}
      {route && !route.embed && (
        <a
          href={route.link}
          target="_blank"
          rel="noopener noreferrer"
          className="inline-flex w-fit items-center gap-1.5 text-xs font-semibold text-primary hover:text-primary/80"
        >
          <ExternalLink className="size-3.5" aria-hidden />
          {s.actions.dayRoute}
        </a>
      )}
    </section>
  );
}
