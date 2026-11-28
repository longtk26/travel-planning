import { History } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { intlLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatVnd } from "@/lib/format";
import type { TGroupStrings } from "../strings";
import type { TActivity } from "../types";

function message(a: TActivity, s: TGroupStrings): string {
  const template = (s.acts as Record<string, string>)[a.kind];
  if (!template) return a.kind;
  const p = a.params;
  return t(template, {
    actor: a.actor,
    member: p.member ?? "",
    user: p.user ?? "",
    from: p.from ?? "",
    to: p.to ?? "",
    role: p.role ? (s.roles as Record<string, string>)[p.role]?.toLowerCase() ?? p.role : "",
    amount: p.amount ? formatVnd(Number(p.amount)) : "",
    where: p.title ? t(s.atPlace, { place: p.title }) : "",
  });
}

/** E5-S5: who changed what in the group. */
export function ActivityFeed({ items, lang, strings: s }: { items: TActivity[]; lang: TLocale; strings: TGroupStrings }) {
  const when = new Intl.DateTimeFormat(intlLocale[lang], { day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit", timeZone: "Asia/Ho_Chi_Minh" });
  return (
    <section className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-5" aria-labelledby="activity-title">
      <h2 id="activity-title" className="flex items-center gap-2 font-mono text-xs font-semibold tracking-[0.14em] uppercase text-muted-foreground">
        <History className="size-4" aria-hidden />
        {s.activity}
      </h2>
      {items.length === 0 ? (
        <p className="text-sm text-muted-foreground">{s.noActivity}</p>
      ) : (
        <ol className="flex flex-col gap-2">
          {items.map((a, i) => (
            <li key={`${a.created_at}-${i}`} className="flex flex-col gap-0.5 border-l border-dashed border-border pl-3 text-sm">
              <span className="text-foreground">{message(a, s)}</span>
              <span className="font-mono text-[0.7rem] tabular-nums text-muted-foreground">{when.format(new Date(a.created_at))}</span>
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}
