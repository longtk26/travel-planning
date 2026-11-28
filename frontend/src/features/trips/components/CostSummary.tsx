import { Wallet } from "lucide-react";
import { t } from "@/i18n/translate";
import { formatVnd } from "@/lib/format";
import type { TTripStrings } from "../strings";
import type { TCostBreakdown, TPriceRange } from "../types";

function range(r: TPriceRange): string {
  return r.min === r.max ? formatVnd(r.min) : `${formatVnd(r.min)} – ${formatVnd(r.max)}`;
}

/** Trip cost estimate (E2-S8): per person first, then the group total and the breakdown. */
export function CostSummary({ cost, strings: s }: { cost: TCostBreakdown; strings: TTripStrings }) {
  const c = s.cost;
  return (
    <section aria-labelledby="cost-title" className="flex flex-col gap-4 rounded-2xl border border-border bg-card p-5 shadow-2xs">
      <div className="flex items-center justify-between gap-2">
        <h2 id="cost-title" className="font-mono text-xs font-semibold tracking-[0.14em] uppercase text-muted-foreground">
          {c.title}
        </h2>
        <Wallet className="size-4 text-pine" aria-hidden />
      </div>

      <div className="flex flex-col gap-1">
        <span className="text-xs text-muted-foreground">{c.perPerson}</span>
        <span className="font-mono text-xl font-semibold tabular-nums text-foreground">{range(cost.per_person)}</span>
        <span className="font-mono text-xs tabular-nums text-muted-foreground">
          {t(c.total, { count: cost.party_size })}: {range(cost.total)}
        </span>
      </div>

      <dl className="ticket-divider flex flex-col gap-2.5 pt-4 text-sm">
        {cost.lines.map((line) => (
          <div key={line.category} className="flex items-baseline justify-between gap-3">
            <dt className="text-muted-foreground">
              {c.categories[line.category]}
              {line.category === "accommodation" && cost.nights > 0 && (
                <span className="block text-xs text-muted-foreground/80">
                  {t(c.rooms, { rooms: cost.rooms, nights: cost.nights })}
                </span>
              )}
            </dt>
            <dd className="shrink-0 text-right font-mono text-xs font-medium tabular-nums text-foreground">
              {line.included ? range(line.per_person) : <span className="text-muted-foreground">{c.notIncluded}</span>}
            </dd>
          </div>
        ))}
      </dl>

      {cost.suggested_contribution_vnd > 0 && (
        <div className="ticket-divider flex flex-col gap-1 pt-4">
          <span className="text-sm font-semibold text-foreground">
            {t(c.contribution, { amount: formatVnd(cost.suggested_contribution_vnd) })}
          </span>
          <span className="text-xs text-muted-foreground">{c.contributionHint}</span>
        </div>
      )}

      <ul className="flex flex-col gap-1 text-xs leading-relaxed text-muted-foreground">
        {cost.notes.map((note) => (
          <li key={note}>{(c.notes as Record<string, string>)[note] ?? note}</li>
        ))}
      </ul>
    </section>
  );
}
