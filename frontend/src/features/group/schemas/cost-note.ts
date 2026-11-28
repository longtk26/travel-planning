import { z } from "zod";
import { costCategories } from "../types";

/** The cost-note form (E5-S8). Amounts are whole VND. */
export const costNoteSchema = z
  .object({
    where: z.enum(["place", "other"]),
    placeKey: z.string(), // "<day index>|<place id>"
    title: z.string().trim().max(200),
    amount: z.number({ error: "amount" }).int().min(1).max(10_000_000_000),
    category: z.enum(costCategories),
    spentOn: z.string().regex(/^\d{4}-\d{2}-\d{2}$/),
    paidBy: z.string(), // "" = not recorded
    splitMode: z.enum(["equal", "exact"]),
    participants: z.array(z.string()),
    shares: z.record(z.string(), z.number().int().min(0)),
    note: z.string().trim().max(500),
  })
  .superRefine((v, ctx) => {
    if (v.where === "place" && !v.placeKey) ctx.addIssue({ code: "custom", path: ["placeKey"], message: "place" });
    if (v.where === "other" && !v.title) ctx.addIssue({ code: "custom", path: ["title"], message: "title" });
    if (v.splitMode === "equal" && v.participants.length === 0) ctx.addIssue({ code: "custom", path: ["participants"], message: "participants" });
    if (v.splitMode === "exact") {
      const sum = Object.values(v.shares).reduce((a, b) => a + (b || 0), 0);
      if (sum !== v.amount) ctx.addIssue({ code: "custom", path: ["shares"], message: "sum" });
    }
  });

export type TCostNoteValues = z.infer<typeof costNoteSchema>;
