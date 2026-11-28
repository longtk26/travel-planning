"use client";

import { ArrowRight, Copy, Receipt } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { t } from "@/i18n/translate";
import { formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { TCostStrings } from "../strings";
import type { TCosts, TMemberBill } from "../types";
import { noteLabel } from "./CostNotesList";
import { MemberAvatar } from "./MemberAvatar";

function balanceText(b: TMemberBill, s: TCostStrings): string {
  if (b.balance_vnd > 0) return t(s.receive, { amount: formatVnd(b.balance_vnd) });
  if (b.balance_vnd < 0) return t(s.owe, { amount: formatVnd(-b.balance_vnd) });
  return s.settled;
}

/** E5-S9: every member's bill, the group total against the estimate, and the transfers that settle up. */
export function BillsView({ costs, strings: s }: { costs: TCosts; strings: TCostStrings }) {
  const members = new Map(costs.members.map((m) => [m.id, m]));
  const notes = new Map(costs.notes.map((n) => [n.id, n]));
  const bill = costs.bill;
  const joined = costs.members.filter((m) => m.status === "joined").length || 1;
  const bills = [...bill.members].sort((a, b) => Number(b.member_id === costs.me_id) - Number(a.member_id === costs.me_id));

  async function copyText() {
    const lines = [
      t(s.billText, { trip: costs.trip.destination.name }),
      `${s.total}: ${formatVnd(bill.total_vnd)}`,
      ...bill.members.map((b) =>
        t(s.billLine, {
          name: members.get(b.member_id)?.name ?? "?",
          share: formatVnd(b.share_vnd),
          paid: formatVnd(b.paid_vnd),
          balance: balanceText(b, s).toLowerCase(),
        }),
      ),
      ...(bill.transfers.length ? [`${s.transfers}:`] : []),
      ...bill.transfers.map(
        (tr) =>
          `• ${t(s.transfer, { from: members.get(tr.from_member_id)?.name ?? "?", to: members.get(tr.to_member_id)?.name ?? "?" })}: ${formatVnd(tr.amount_vnd)}`,
      ),
    ];
    try {
      await navigator.clipboard.writeText(lines.join("\n"));
      toast.success(s.copied);
    } catch {
      toast.error(s.error);
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <section className="flex flex-wrap items-end justify-between gap-4 rounded-2xl border border-border bg-card p-5 shadow-2xs">
        <div className="flex flex-col gap-1">
          <span className="font-mono text-xs font-semibold tracking-[0.14em] uppercase text-muted-foreground">{s.total}</span>
          <span className="font-mono text-2xl font-semibold tabular-nums text-foreground">{formatVnd(bill.total_vnd)}</span>
          <span className="text-xs text-muted-foreground">
            {t(s.perMember, { amount: formatVnd(Math.round(bill.total_vnd / joined)) })}
            {costs.estimate_per_person &&
              ` · ${t(s.estimate, { amount: `${formatVnd(costs.estimate_per_person.min)} – ${formatVnd(costs.estimate_per_person.max)}` })}`}
          </span>
        </div>
        <Button variant="outline" className="h-10 rounded-xl px-4" onClick={() => void copyText()}>
          <Copy data-icon="inline-start" />
          {s.copyBill}
        </Button>
      </section>

      {bill.untracked_vnd > 0 && (
        <p className="rounded-xl bg-ochre-soft px-3.5 py-2.5 text-sm text-foreground">{t(s.untracked, { amount: formatVnd(bill.untracked_vnd) })}</p>
      )}

      <section className="flex flex-col gap-3" aria-labelledby="transfers-title">
        <h2 id="transfers-title" className="font-display text-xl font-semibold tracking-tight text-foreground">
          {s.transfers}
        </h2>
        {bill.transfers.length === 0 ? (
          <p className="text-sm text-muted-foreground">{s.noTransfers}</p>
        ) : (
          <ul className="flex flex-col gap-2">
            {bill.transfers.map((tr, i) => (
              <li key={i} className="flex items-center gap-3 rounded-xl border border-border bg-card px-3.5 py-2.5 text-sm">
                <span className="font-medium text-foreground">{members.get(tr.from_member_id)?.name}</span>
                <ArrowRight className="size-4 text-muted-foreground" aria-hidden />
                <span className="flex-1 font-medium text-foreground">{members.get(tr.to_member_id)?.name}</span>
                <span className="font-mono font-semibold tabular-nums text-foreground">{formatVnd(tr.amount_vnd)}</span>
              </li>
            ))}
          </ul>
        )}
      </section>

      <ul className="grid gap-3 md:grid-cols-2">
        {bills.map((b) => {
          const m = members.get(b.member_id);
          if (!m) return null;
          const mine = b.member_id === costs.me_id;
          return (
            <li key={b.member_id} className={cn("flex flex-col gap-3 rounded-2xl border bg-card p-4", mine ? "border-foreground shadow-2xs" : "border-border")}>
              <div className="flex items-center gap-3">
                <MemberAvatar member={m} className="size-8" />
                <span className="flex-1 text-sm font-semibold text-foreground">
                  {mine ? s.myBill : m.name}
                  <span className="ml-2 font-mono text-xs font-normal text-muted-foreground">{m.code}</span>
                </span>
                <Receipt className="size-4 text-pine" aria-hidden />
              </div>
              <dl className="grid grid-cols-3 gap-2 text-xs">
                <div className="flex flex-col">
                  <dt className="text-muted-foreground">{mine ? s.share : s.memberShare}</dt>
                  <dd className="font-mono text-sm font-semibold tabular-nums text-foreground">{formatVnd(b.share_vnd)}</dd>
                </div>
                <div className="flex flex-col">
                  <dt className="text-muted-foreground">{s.paid}</dt>
                  <dd className="font-mono text-sm tabular-nums text-foreground">{formatVnd(b.paid_vnd)}</dd>
                </div>
                <div className="flex flex-col">
                  <dt className="text-muted-foreground">{s.balance}</dt>
                  <dd className={cn("font-mono text-sm font-semibold tabular-nums", b.balance_vnd > 0 ? "text-pine" : b.balance_vnd < 0 ? "text-destructive" : "text-muted-foreground")}>
                    {balanceText(b, s)}
                  </dd>
                </div>
              </dl>
              {b.lines.length > 0 && (
                <details className="ticket-divider pt-3 text-xs">
                  <summary className="cursor-pointer font-medium text-foreground">
                    {s.lines} ({b.lines.length})
                  </summary>
                  <ul className="mt-2 flex flex-col gap-1">
                    {b.lines.map((l) => {
                      const n = notes.get(l.note_id);
                      return (
                        <li key={l.note_id} className="flex justify-between gap-3 text-muted-foreground">
                          <span className="truncate">{n ? noteLabel(n, s) : "—"}</span>
                          <span className="font-mono tabular-nums text-foreground">{formatVnd(l.amount_vnd)}</span>
                        </li>
                      );
                    })}
                  </ul>
                </details>
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}
