"use client";

import { useState } from "react";
import { ArrowRight, CircleCheck, Clock, Plus, ShieldCheck, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { useSettle } from "../hooks/use-settle";
import type { TCostStrings } from "../strings";
import type { TCosts, TSettleTransfer } from "../types";
import type { TConfirm } from "./ConfirmDialog";
import { MemberAvatar } from "./MemberAvatar";
import { PayDialog } from "./PayDialog";
import { PayoutCard } from "./PayoutCard";
import { RecordPaymentDialog } from "./RecordPaymentDialog";

type SettleViewProps = {
  costs: TCosts;
  lang: TLocale;
  settle: ReturnType<typeof useSettle>;
  onConfirm: (c: TConfirm) => void;
  strings: TCostStrings;
};

/**
 * Epic 7: settle up. Transfers left to make (each opens a QR with the amount filled in), where I get paid back, and
 * the payments already made. Nobody's money goes through the app.
 */
export function SettleView({ costs, lang, settle, onConfirm, strings: s }: SettleViewProps) {
  const ss = s.settle;
  const [paying, setPaying] = useState<TSettleTransfer | null>(null);
  const [recording, setRecording] = useState(false);
  const members = new Map(costs.members.map((m) => [m.id, m]));
  const payouts = new Map(costs.payouts.map((p) => [p.member_id, p]));
  const joined = costs.members.filter((m) => m.status === "joined");
  const me = costs.me_id ? members.get(costs.me_id) : undefined;
  const guests = costs.can_manage ? joined.filter((m) => m.is_guest) : [];
  const treasurer = joined.find((m) => m.role === "treasurer") ?? joined.find((m) => m.role === "owner");
  const name = (id: string) => members.get(id)?.name ?? "?";

  return (
    <div className="flex flex-col gap-6">
      {costs.settled ? (
        <p className="flex items-start gap-3 rounded-2xl bg-pine-soft px-4 py-3.5 text-sm font-medium text-pine-foreground">
          <CircleCheck className="mt-0.5 size-5 shrink-0" aria-hidden />
          {ss.done}
        </p>
      ) : (
        <p className="flex items-start gap-3 text-sm leading-relaxed text-muted-foreground">
          <ShieldCheck className="mt-0.5 size-4 shrink-0 text-pine" aria-hidden />
          {ss.hint}
        </p>
      )}

      {!costs.settled && (
        <section className="flex flex-col gap-3" aria-labelledby="settle-title">
          <h2 id="settle-title" className="font-display text-xl font-semibold tracking-tight text-foreground">
            {costs.settle.length ? t(ss.left, { count: costs.settle.length }) : ss.toMake}
          </h2>
          {costs.settle.length === 0 ? (
            <p className="text-sm text-muted-foreground">{ss.nothing}</p>
          ) : (
            <ul className="flex flex-col gap-2">
              {costs.settle.map((tr) => {
                const from = members.get(tr.from_member_id);
                const to = members.get(tr.to_member_id);
                const mine = tr.from_member_id === costs.me_id;
                const involved = mine || tr.to_member_id === costs.me_id;
                return (
                  <li
                    key={`${tr.from_member_id}-${tr.to_member_id}`}
                    className={cn(
                      "flex flex-wrap items-center gap-x-3 gap-y-2 rounded-2xl border bg-card px-4 py-3",
                      involved ? "border-foreground/80 shadow-2xs" : "border-border",
                    )}
                  >
                    <span className="flex w-full min-w-0 items-center gap-2 text-sm sm:w-auto sm:flex-1">
                      {from && <MemberAvatar member={from} className="size-8" />}
                      <span className="truncate font-medium text-foreground">{from?.name}</span>
                      <ArrowRight className="size-4 shrink-0 text-muted-foreground" aria-hidden />
                      {to && <MemberAvatar member={to} className="size-8" />}
                      <span className="truncate font-medium text-foreground">{to?.name}</span>
                    </span>
                    <span className="flex-1 font-mono text-base font-semibold tabular-nums text-foreground sm:flex-none">{formatVnd(tr.amount_vnd)}</span>
                    {costs.me_id && (
                      <Button
                        variant={mine ? "default" : "outline"}
                        className="h-10 rounded-xl px-4 font-semibold"
                        onClick={() => setPaying(tr)}
                      >
                        {mine ? ss.pay : ss.view}
                      </Button>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      )}

      {me && !costs.settled && (
        <div className="grid gap-4 md:grid-cols-2">
          <PayoutCard member={me} payout={payouts.get(me.id)} mine lang={lang} settle={settle} strings={s} />
          {guests.map((g) => (
            <PayoutCard key={g.id} member={g} payout={payouts.get(g.id)} mine={false} lang={lang} settle={settle} strings={s} />
          ))}
        </div>
      )}

      <section className="flex flex-col gap-3" aria-labelledby="payments-title">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 id="payments-title" className="font-display text-xl font-semibold tracking-tight text-foreground">
            {ss.payments}
          </h2>
          {costs.me_id && (
            <Button variant="outline" className="h-10 rounded-xl px-4" onClick={() => setRecording(true)}>
              <Plus data-icon="inline-start" />
              {ss.record}
            </Button>
          )}
        </div>
        {costs.payments.length === 0 ? (
          <p className="text-sm text-muted-foreground">{ss.recordHint}</p>
        ) : (
          <ul className="flex flex-col divide-y divide-border rounded-2xl border border-border bg-card">
            {[...costs.payments].reverse().map((p) => (
              <li key={p.id} className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3 text-sm">
                <span className="flex w-full min-w-0 flex-col gap-0.5 sm:w-auto sm:flex-1">
                  <span className="truncate text-foreground">
                    <span className="font-medium">{name(p.from_member_id)}</span>
                    <ArrowRight className="mx-1.5 inline size-3.5 text-muted-foreground" aria-hidden />
                    <span className="font-medium">{name(p.to_member_id)}</span>
                  </span>
                  {p.note && <span className="truncate text-xs text-muted-foreground">{p.note}</span>}
                </span>
                <span className="flex-1 font-mono font-semibold tabular-nums text-foreground sm:flex-none">{formatVnd(p.amount_vnd)}</span>
                <span
                  className={cn(
                    "inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-semibold",
                    p.status === "confirmed" ? "bg-pine-soft text-pine-foreground" : "bg-ochre-soft text-foreground",
                  )}
                >
                  {p.status === "confirmed" ? <CircleCheck className="size-3.5" aria-hidden /> : <Clock className="size-3.5" aria-hidden />}
                  {p.status === "confirmed" ? ss.confirmed : ss.pending}
                </span>
                {(p.can_confirm || p.can_delete) && (
                  <span className="flex gap-1">
                    {p.can_confirm && (
                      <Button className="h-9 rounded-lg px-3 font-semibold" disabled={settle.busy} onClick={() => settle.confirm(p.id, ss.confirmedToast)}>
                        {ss.confirm}
                      </Button>
                    )}
                    {p.can_delete && (
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-9 rounded-lg text-muted-foreground hover:text-destructive"
                        aria-label={ss.remove}
                        onClick={() => onConfirm({ title: ss.removeConfirm, action: ss.remove, onConfirm: () => settle.removePayment(p.id, ss.removedToast) })}
                      >
                        <Trash2 />
                      </Button>
                    )}
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>

      <PayDialog transfer={paying} members={members} payouts={payouts} meId={costs.me_id} onClose={() => setPaying(null)} settle={settle} strings={s} />
      <RecordPaymentDialog
        open={recording}
        members={joined}
        meId={costs.me_id}
        defaultTo={treasurer?.id ?? ""}
        onClose={() => setRecording(false)}
        settle={settle}
        strings={s}
      />
    </div>
  );
}
