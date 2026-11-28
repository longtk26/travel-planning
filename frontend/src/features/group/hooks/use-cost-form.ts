import { useEffect } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm, useWatch } from "react-hook-form";
import { todayInVietnam } from "@/features/trips/format";
import { costNoteSchema, type TCostNoteValues } from "../schemas/cost-note";
import type { TCostNote, TCostNoteInput, TCosts } from "../types";

function defaults(costs: TCosts, note: TCostNote | null): TCostNoteValues {
  const joined = costs.members.filter((m) => m.status === "joined").map((m) => m.id);
  if (note) {
    const shares: Record<string, number> = {};
    for (const s of note.shares) shares[s.member_id] = s.amount_vnd;
    return {
      where: note.place ? "place" : "other",
      placeKey: note.place ? `${note.day_index ?? ""}|${note.place.id}` : "",
      title: note.title,
      amount: note.amount_vnd,
      category: note.category,
      spentOn: note.spent_on,
      paidBy: note.paid_by ?? "",
      splitMode: note.split_mode,
      participants: note.split_mode === "equal" ? note.shares.map((s) => s.member_id) : joined,
      shares,
      note: note.note,
    };
  }
  const today = todayInVietnam();
  const end = new Date(Date.UTC(...(costs.trip.start_date.split("-").map(Number) as [number, number, number])));
  end.setUTCDate(end.getUTCDate() + costs.trip.days - 1);
  const inTrip = today >= costs.trip.start_date && today <= end.toISOString().slice(0, 10);
  return {
    where: costs.places.length > 0 ? "place" : "other",
    placeKey: "",
    title: "",
    amount: undefined as unknown as number, // empty field until typed
    category: "food",
    spentOn: inTrip ? today : costs.trip.start_date,
    paidBy: costs.me_id,
    splitMode: "equal",
    participants: joined,
    shares: {},
    note: "",
  };
}

/** Form state of the cost-note dialog: defaults from the note being edited (or a fresh one), and the API body. */
export function useCostForm(costs: TCosts, note: TCostNote | null, open: boolean) {
  const form = useForm<TCostNoteValues>({ resolver: zodResolver(costNoteSchema), defaultValues: defaults(costs, note) });
  useEffect(() => {
    if (open) form.reset(defaults(costs, note));
    // Reset only when the dialog opens for a note, not on every poll of the costs.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, note?.id]);

  const values = useWatch({ control: form.control });
  const assigned = Object.values(values.shares ?? {}).reduce<number>((a, b) => a + (b ?? 0), 0);

  function toBody(v: TCostNoteValues, lang: string): TCostNoteInput {
    const [day, place] = v.placeKey.split("|");
    return {
      day_index: v.where === "place" && day !== "" ? Number(day) : null,
      place_id: v.where === "place" ? place : null,
      title: v.where === "other" ? v.title : v.title,
      category: v.category,
      amount_vnd: v.amount,
      paid_by: v.paidBy || null,
      split_mode: v.splitMode,
      participants: v.splitMode === "equal" ? v.participants : [],
      shares: v.splitMode === "exact" ? Object.entries(v.shares).map(([member_id, amount_vnd]) => ({ member_id, amount_vnd: amount_vnd || 0 })) : [],
      spent_on: v.spentOn,
      note: v.note,
      lang,
    };
  }

  return { form, values, assigned, toBody };
}
