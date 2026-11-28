import { stayStrings } from "@/features/stays/strings";
import { transportStrings } from "@/features/transport/strings";
import type { TDictionary } from "@/i18n/get-dictionary";
import { t } from "@/i18n/translate";
import { formatDuration } from "@/lib/format";
import { formatClock } from "./format";
import type { TItineraryItem, TNotice, TViolation } from "./types";

/** The dictionary slice the trip page needs (passed to client components as plain props). */
export function tripStrings(dict: TDictionary) {
  return {
    ...dict.trip,
    categories: dict.categories,
    units: dict.units,
    reviews: dict.places.reviews,
    freePrice: dict.places.free,
    emptyCta: dict.trips.emptyCta,
    placeFacts: {
      openNow: dict.place.openNow,
      closedNow: dict.place.closedNow,
      today: dict.place.today,
      duration: dict.place.duration,
      bestTimeOfDay: dict.place.bestTimeOfDay,
      ticket: dict.place.ticket,
      avgSpend: dict.place.avgSpend,
      priceLevel: dict.place.priceLevel,
      editorNote: dict.place.editorNote,
      timeOfDay: dict.timeOfDay,
      priceLevels: dict.priceLevels,
    },
    transport: transportStrings(dict),
    stay: stayStrings(dict),
    group: { viewOnly: dict.group.viewOnly, openGroup: dict.group.openGroup, openCosts: dict.group.openCosts, membersCount: dict.group.membersCount },
    plan: {
      budgets: dict.plan.budgets,
      paces: dict.plan.paces,
      origins: dict.plan.origins,
      presetLabel: dict.plan.presetLabel,
      dayTrip: dict.plan.dayTrip,
      people: dict.plan.people,
      partySize: dict.plan.partySize,
      budget: dict.plan.budget,
      pace: dict.plan.pace,
      origin: dict.plan.origin,
      startDate: dict.plan.startDate,
      arriveTime: dict.plan.arriveTime,
      departTime: dict.plan.departTime,
      errors: dict.plan.errors,
    },
  };
}

export type TTripStrings = ReturnType<typeof tripStrings>;

const mealKinds = ["breakfast", "lunch", "dinner"] as const;
type TMealKind = (typeof mealKinds)[number];

function isMealKind(kind: string | undefined): kind is TMealKind {
  return mealKinds.includes(kind as TMealKind);
}

/** What a timeline row is called: the place, the traveller's title, or a system label. */
export function itemTitle(item: TItineraryItem, s: TTripStrings, destinationName: string): string {
  if (item.place?.available && item.place.name) return item.place.name;
  if (item.title) return item.title;
  switch (item.type) {
    case "transport":
      return item.kind === "depart" ? s.items.depart : t(s.items.arrive, { destination: destinationName });
    case "accommodation":
      return item.kind === "check_out" ? s.items.check_out : s.items.check_in;
    case "meal":
      if (isMealKind(item.kind)) return item.place ? s.items[item.kind] : t(s.items.mealNearby, { meal: s.items[item.kind] });
      return s.items.lunch;
    case "free_time":
      return s.items.free_time;
    default:
      return item.place ? s.items.unavailable : "";
  }
}

function mealName(s: TTripStrings, kind?: string): string {
  return isMealKind(kind) ? s.items[kind].toLowerCase() : "";
}

export function violationMessage(v: TViolation, s: TTripStrings): string {
  const p = v.params ?? {};
  const dur = (m: number) => formatDuration(s.units, m);
  const template = (s.violations as Record<string, string>)[v.code];
  if (!template) return v.code;
  const meal = mealName(s, v.kind);
  return t(template, {
    minutes: p.overlap_min ?? 0,
    needed: dur(p.needed_min ?? 0),
    gap: dur(Math.max(0, p.gap_min ?? 0)),
    meal: v.code === "meal_outside_window" ? meal.charAt(0).toUpperCase() + meal.slice(1) : meal,
    start: formatClock(p.window_start ?? 0),
    end: formatClock(p.window_end ?? 0),
    span: dur(p.span_min ?? 0),
    max: dur(p.max_min ?? 0),
    time: formatClock(p.arrive_min ?? p.depart_min ?? p.check_in_min ?? p.check_out_min ?? 0),
  });
}

export function noticeMessage(n: TNotice, s: TTripStrings): string {
  return t(s.notices[n.code], { name: n.place_name ?? "" });
}
