import { z } from "zod";
import { interests } from "../types";
import { parseClock } from "../format";

export const durationPresets = ["1", "2", "3", "4", "custom"] as const;
export type TDurationPreset = (typeof durationPresets)[number];

/** Days and nights for each preset: 1 day, 2D1N, 3D2N, 4D3N. */
export const presetDuration: Record<Exclude<TDurationPreset, "custom">, { days: number; nights: number }> = {
  "1": { days: 1, nights: 0 },
  "2": { days: 2, nights: 1 },
  "3": { days: 3, nights: 2 },
  "4": { days: 4, nights: 3 },
};

export type TTripSetupMessages = {
  startDate: string;
  partySize: string;
  days: string;
  nights: string;
  times: string;
};

/** Wizard schema (E2-S1). `today` is the trip timezone's date (YYYY-MM-DD) for the "not in the past" rule. */
export function tripSetupSchema(messages: TTripSetupMessages, today: string) {
  return z
    .object({
      startDate: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, messages.startDate),
      preset: z.enum(durationPresets),
      days: z.number().int().min(1, messages.days).max(10, messages.days),
      nights: z.number().int().min(0, messages.nights).max(10, messages.nights),
      arriveTime: z.string(),
      departTime: z.string(),
      originCity: z.enum(["hcm", "hanoi", "other"]),
      partySize: z.number().int().min(1, messages.partySize).max(30, messages.partySize),
      budgetLevel: z.enum(["budget", "mid", "premium"]),
      pace: z.enum(["relaxed", "balanced", "packed"]),
      interests: z.array(z.enum(interests)),
      mustVisit: z.array(z.object({ id: z.string(), name: z.string() })).max(10),
    })
    .superRefine((value, ctx) => {
      if (value.startDate < today) {
        ctx.addIssue({ code: "custom", path: ["startDate"], message: messages.startDate });
      }
      if (value.nights > value.days) {
        ctx.addIssue({ code: "custom", path: ["nights"], message: messages.nights });
      }
      const arrive = parseClock(value.arriveTime);
      const depart = parseClock(value.departTime);
      if (arrive === null || depart === null || (value.days === 1 && depart - arrive < 240)) {
        ctx.addIssue({ code: "custom", path: ["departTime"], message: messages.times });
      }
    });
}

export type TTripSetupValues = z.infer<ReturnType<typeof tripSetupSchema>>;

export const tripSetupSteps = [
  ["startDate", "preset", "days", "nights", "arriveTime", "departTime"],
  ["originCity", "partySize"],
  ["budgetLevel", "pace"],
  ["interests", "mustVisit"],
] as const satisfies readonly (readonly (keyof TTripSetupValues)[])[];
