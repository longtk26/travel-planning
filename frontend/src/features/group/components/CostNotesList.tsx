"use client";

import { MapPin, MoreHorizontal, Pencil, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { addDays, formatDate } from "@/features/trips/format";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatVnd } from "@/lib/format";
import type { TCostStrings } from "../strings";
import type { TCostNote, TCosts } from "../types";

export function noteLabel(n: TCostNote, s: TCostStrings): string {
  if (n.place) return n.place.available ? n.place.name : n.title || s.placeGone;
  return n.title;
}

type CostNotesListProps = {
  costs: TCosts;
  lang: TLocale;
  onEdit: (n: TCostNote) => void;
  onDelete: (n: TCostNote) => void;
  strings: TCostStrings;
};

/** E5-S8: the notes, grouped by date (with the trip day when it falls in the trip). */
export function CostNotesList({ costs, lang, onEdit, onDelete, strings: s }: CostNotesListProps) {
  const names = new Map(costs.members.map((m) => [m.id, m.name]));
  const dates = [...new Set(costs.notes.map((n) => n.spent_on))].sort();
  const dayOf = (date: string) => {
    for (let d = 0; d < costs.trip.days; d++) if (addDays(costs.trip.start_date, d) === date) return d;
    return -1;
  };

  if (costs.notes.length === 0) {
    return <p className="rounded-2xl border border-dashed border-border bg-card p-6 text-sm text-muted-foreground">{s.empty}</p>;
  }
  return (
    <div className="flex flex-col gap-6">
      {dates.map((date) => {
        const d = dayOf(date);
        const notes = costs.notes.filter((n) => n.spent_on === date);
        const total = notes.reduce((a, n) => a + n.amount_vnd, 0);
        return (
          <section key={date} className="flex flex-col gap-2">
            <h3 className="flex items-baseline justify-between gap-2">
              <span className="font-display text-lg font-semibold text-foreground">
                {d >= 0 ? `${t(s.day, { n: d + 1 })} · ` : ""}
                {formatDate(lang, date)}
              </span>
              <span className="font-mono text-xs tabular-nums text-muted-foreground">{formatVnd(total)}</span>
            </h3>
            <ul className="flex flex-col gap-2">
              {notes.map((n) => (
                <li key={n.id} className="flex items-start gap-3 rounded-2xl border border-border bg-card p-3.5">
                  <div className="flex min-w-0 flex-1 flex-col gap-1">
                    <span className="flex items-center gap-1.5 text-sm font-semibold text-foreground">
                      {n.place && <MapPin className="size-3.5 shrink-0 text-primary" aria-hidden />}
                      <span className="truncate">{noteLabel(n, s)}</span>
                      <span className="rounded-md bg-muted px-1.5 py-0.5 text-[0.65rem] font-medium text-muted-foreground">{s.categories[n.category]}</span>
                    </span>
                    {n.place && n.title && <span className="text-xs text-muted-foreground">{n.title}</span>}
                    <span className="text-xs text-muted-foreground">
                      {n.paid_by ? t(s.paidByLine, { name: names.get(n.paid_by) ?? "?" }) : s.unknownPayer} ·{" "}
                      {n.split_mode === "equal" && n.shares.length === costs.members.filter((m) => m.status === "joined").length
                        ? s.everyone
                        : n.shares.map((sh) => `${names.get(sh.member_id) ?? "?"} ${formatVnd(sh.amount_vnd)}`).join(", ")}
                    </span>
                    {n.note && <span className="text-xs leading-relaxed text-muted-foreground">{n.note}</span>}
                  </div>
                  <span className="shrink-0 font-mono text-sm font-semibold tabular-nums text-foreground">{formatVnd(n.amount_vnd)}</span>
                  {n.can_edit && (
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon" className="size-8 shrink-0 rounded-lg" aria-label={s.edit}>
                          <MoreHorizontal />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end">
                        <DropdownMenuItem onSelect={() => onEdit(n)}>
                          <Pencil />
                          {s.edit}
                        </DropdownMenuItem>
                        <DropdownMenuItem variant="destructive" onSelect={() => onDelete(n)}>
                          <Trash2 />
                          {s.delete}
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  )}
                </li>
              ))}
            </ul>
          </section>
        );
      })}
    </div>
  );
}
