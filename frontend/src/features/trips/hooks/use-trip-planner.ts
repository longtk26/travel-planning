import { useEffect, useMemo, useRef, useState } from "react";
import { toast } from "sonner";
import type { TPlaceCard } from "@/features/places/types";
import { t } from "@/i18n/translate";
import type { TTripStrings } from "../strings";
import type { TItineraryItem, TTripDetail } from "../types";
import { useItineraryEditor } from "./use-itinerary-editor";
import { useTrip } from "./use-trip";

type TPlannerOptions = { autoGenerate: boolean; addPlaceId: string | null };

/**
 * UI state of the trip page on top of `useTrip`: the active day, open dialogs, the add-place link from a place
 * page, and a session undo stack (each change remembers the version it replaced; undo restores it).
 */
export function useTripPlanner(tripId: string, lang: string, strings: TTripStrings, options: TPlannerOptions) {
  const trip = useTrip(tripId, lang, { saveError: strings.saveError, conflict: strings.conflict }, options.autoGenerate);
  const detail = trip.detail;
  const [activeDay, setActiveDay] = useState(0);
  const [undoStack, setUndoStack] = useState<number[]>([]);
  const [editing, setEditing] = useState<{ day: number; item: TItineraryItem } | null>(null);
  const [swapping, setSwapping] = useState<{ day: number; item: TItineraryItem } | null>(null);
  const [panel, setPanel] = useState<"history" | "add" | "custom" | "settings" | null>(null);

  // Remember the version each change replaces (undo itself is not recorded).
  function tracked<TArg>(run: (arg: TArg, opts: { onSuccess: () => void }) => void) {
    return (arg: TArg, after?: () => void) => {
      const base = detail?.trip.itinerary_version ?? 0;
      run(arg, {
        onSuccess: () => {
          if (base > 0) setUndoStack((s) => [...s.slice(-19), base]);
          after?.();
        },
      });
    };
  }

  const save = tracked(trip.save.mutate);
  const editor = useItineraryEditor(detail, save);
  const runGenerate = tracked<number | undefined>(trip.generate.mutate);
  const runRestore = tracked<number>(trip.restore.mutate);

  function undo() {
    const previous = undoStack[undoStack.length - 1];
    if (previous === undefined) return;
    trip.restore.mutate(previous, { onSuccess: () => setUndoStack((s) => s.slice(0, -1)) });
  }

  // Coming from a place page (?add=<placeId>): add it to the lightest day once the plan exists.
  const addHandled = useRef(false);
  useEffect(() => {
    if (!options.addPlaceId || addHandled.current || !detail || detail.trip.itinerary_version === 0) return;
    addHandled.current = true;
    window.history.replaceState(null, "", window.location.pathname);
    if (detail.days.some((d) => d.items.some((i) => i.place?.id === options.addPlaceId))) return;
    const lightest = lightestDay(detail);
    editor.addPlace(lightest, { id: options.addPlaceId, durationMin: 60 }, () => setActiveDay(lightest));
  }, [options.addPlaceId, detail, editor]);

  const inTrip = useMemo(
    () => new Set(detail?.days.flatMap((d) => d.items.map((i) => i.place?.id).filter((id): id is string => Boolean(id))) ?? []),
    [detail],
  );

  function addFromCatalog(place: TPlaceCard) {
    editor.addPlace(activeDay, { id: place.id, durationMin: place.suggested_duration_min ?? 60 }, () => {
      toast.success(t(strings.addPlace.added, { name: place.name }));
    });
  }

  return {
    ...trip,
    activeDay: Math.min(activeDay, Math.max((detail?.days.length ?? 1) - 1, 0)),
    setActiveDay,
    editor,
    runGenerate,
    runRestore,
    undo,
    canUndo: undoStack.length > 0,
    editing,
    setEditing,
    swapping,
    setSwapping,
    panel,
    setPanel,
    inTrip,
    addFromCatalog,
  };
}

function lightestDay(detail: TTripDetail): number {
  let best = 0;
  let fewest = Infinity;
  detail.days.forEach((d, i) => {
    const n = d.items.filter((it) => it.type === "activity").length;
    if (n < fewest) {
      best = i;
      fewest = n;
    }
  });
  return best;
}
