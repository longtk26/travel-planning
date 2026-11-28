import { CircleCheck, TriangleAlert } from "lucide-react";
import { t } from "@/i18n/translate";
import { formatClock } from "../format";
import { violationMessage, type TTripStrings } from "../strings";
import type { TItineraryDay, TViolation } from "../types";

type ReviewPanelProps = {
  days: TItineraryDay[];
  violations: TViolation[];
  onJump: (dayIndex: number, itemId?: string) => void;
  strings: TTripStrings;
};

/** Validator results (E2-S4/S6): shown as warnings the traveller may keep, each linking to its item. */
export function ReviewPanel({ days, violations, onJump, strings: s }: ReviewPanelProps) {
  if (violations.length === 0) {
    return (
      <p className="flex items-start gap-2 rounded-2xl border border-pine/30 bg-pine-soft px-4 py-3 text-sm text-pine-foreground">
        <CircleCheck className="mt-0.5 size-4 shrink-0 text-pine" aria-hidden />
        {s.allGood}
      </p>
    );
  }
  return (
    <section aria-labelledby="review-title" className="flex flex-col gap-3 rounded-2xl border border-ochre/50 bg-ochre-soft/60 p-4">
      <h2 id="review-title" className="flex items-center gap-2 text-sm font-semibold text-foreground">
        <TriangleAlert className="size-4 text-ochre" aria-hidden />
        {t(s.violationsTitle, { count: violations.length })}
      </h2>
      <ul className="flex flex-col gap-1.5">
        {violations.map((v, i) => {
          const item = days[v.day_index]?.items.find((it) => it.id === v.item_id);
          return (
            <li key={`${v.code}-${v.item_id ?? v.day_index}-${i}`}>
              <button
                type="button"
                onClick={() => onJump(v.day_index, v.item_id)}
                className="flex w-full items-start gap-2 rounded-lg px-2 py-1.5 text-left text-xs transition-colors hover:bg-card/70"
              >
                <span className="shrink-0 font-mono font-semibold tabular-nums text-foreground">
                  {t(s.dayTab, { n: v.day_index + 1 })}
                  {item ? ` · ${formatClock(item.start_min)}` : ""}
                </span>
                <span className="text-muted-foreground">{violationMessage(v, s)}</span>
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
