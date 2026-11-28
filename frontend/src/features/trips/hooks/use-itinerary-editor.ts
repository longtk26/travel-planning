import type { TItineraryDay, TItineraryItem, TSaveItem, TTripDetail } from "../types";

type TSaveFn = (
  body: { base_version: number; days: { items: TSaveItem[] }[]; reflow_days?: number[] },
  onSuccess?: () => void,
) => void;

export function toSaveItem(item: TItineraryItem): TSaveItem {
  return {
    id: item.id,
    type: item.type,
    kind: item.kind || undefined,
    start_min: item.start_min,
    end_min: item.end_min,
    place_id: item.place?.id ?? null,
    title: item.title,
    note_vi: item.note_vi,
    note_en: item.note_en,
    lat: item.location?.lat ?? null,
    lng: item.location?.lng ?? null,
    cost_min_vnd: item.cost_min_vnd,
    cost_max_vnd: item.cost_max_vnd,
    locked: item.locked,
  };
}

/** Index where a new stop goes: after the last activity/custom item of the day, else before the departure. */
function insertIndex(day: TItineraryDay): number {
  let last = -1;
  day.items.forEach((item, i) => {
    if (item.type === "activity" || item.type === "custom" || item.type === "free_time") last = i;
  });
  if (last >= 0) return last + 1;
  const depart = day.items.findIndex((i) => i.type === "transport" && i.kind === "depart");
  return depart >= 0 ? depart : day.items.length;
}

/**
 * Editing operations (E2-S6). Each builds the whole itinerary from the current detail and saves it as a new
 * version; the server validates, re-times reflowed days and returns violations as warnings.
 */
export function useItineraryEditor(detail: TTripDetail | undefined, save: TSaveFn) {
  function commit(mutate: (days: TSaveItem[][]) => void, reflowDays: number[] = [], onSuccess?: () => void) {
    if (!detail) return;
    const days = detail.days.map((d) => d.items.map(toSaveItem));
    mutate(days);
    save(
      {
        base_version: detail.trip.itinerary_version,
        days: days.map((items) => ({ items })),
        reflow_days: reflowDays.length ? reflowDays : undefined,
      },
      onSuccess,
    );
  }

  function findIndex(days: TSaveItem[][], day: number, itemId: string) {
    return days[day].findIndex((i) => i.id === itemId);
  }

  return {
    remove(day: number, itemId: string) {
      commit((days) => {
        days[day] = days[day].filter((i) => i.id !== itemId);
      });
    },
    toggleLock(day: number, itemId: string) {
      commit((days) => {
        const item = days[day][findIndex(days, day, itemId)];
        if (item) item.locked = !item.locked;
      });
    },
    reorder(day: number, from: number, to: number) {
      if (from === to) return;
      commit(
        (days) => {
          const [moved] = days[day].splice(from, 1);
          days[day].splice(to, 0, moved);
        },
        [day],
      );
    },
    moveToDay(fromDay: number, itemId: string, toDay: number) {
      if (!detail) return;
      const target = detail.days[toDay];
      commit(
        (days) => {
          const index = findIndex(days, fromDay, itemId);
          if (index < 0) return;
          const [moved] = days[fromDay].splice(index, 1);
          moved.locked = false;
          days[toDay].splice(insertIndex(target), 0, moved);
        },
        [toDay],
      );
    },
    setTime(day: number, itemId: string, startMin: number, durationMin: number, shiftLater: boolean) {
      commit((days) => {
        const item = days[day][findIndex(days, day, itemId)];
        if (!item) return;
        item.start_min = startMin;
        item.end_min = Math.min(startMin + durationMin, 24 * 60);
        days[day].sort((a, b) => a.start_min - b.start_min);
        if (!shiftLater) return;
        // Push later items forward just enough to clear overlaps (fixed items stay; the validator flags travel).
        let end = item.end_min;
        for (const next of days[day].slice(days[day].indexOf(item) + 1)) {
          const fixed = next.locked || next.type === "transport";
          if (!fixed && next.start_min < end) {
            const duration = next.end_min - next.start_min;
            next.start_min = end;
            next.end_min = Math.min(end + duration, 24 * 60);
          }
          end = Math.max(end, next.end_min);
        }
      });
    },
    addPlace(day: number, place: { id: string; durationMin: number }, onSuccess?: () => void) {
      if (!detail) return;
      const target = detail.days[day];
      const index = insertIndex(target);
      const prev = target.items[index - 1];
      const start = prev ? prev.end_min : target.start_min;
      commit(
        (days) => {
          days[day].splice(index, 0, {
            type: "activity",
            start_min: start,
            end_min: Math.min(start + place.durationMin, 24 * 60),
            place_id: place.id,
            locked: false,
          });
        },
        [day],
        onSuccess,
      );
    },
    addCustom(day: number, item: { title: string; startMin: number; endMin: number; note: string; costVnd: number | null }) {
      commit((days) => {
        days[day].push({
          type: "custom",
          title: item.title,
          start_min: item.startMin,
          end_min: item.endMin,
          note_vi: item.note,
          note_en: item.note,
          cost_min_vnd: item.costVnd,
          cost_max_vnd: item.costVnd,
          locked: false,
        });
        days[day].sort((a, b) => a.start_min - b.start_min);
      });
    },
    swap(day: number, itemId: string, placeId: string) {
      commit((days) => {
        const item = days[day][findIndex(days, day, itemId)];
        if (!item) return;
        item.place_id = placeId;
        item.note_vi = "";
        item.note_en = "";
      });
    },
  };
}
