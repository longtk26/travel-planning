import type { ReactNode } from "react";
import { Clock, MapPin } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatDuration } from "@/lib/format";
import { cn } from "@/lib/utils";
import { dayOffsetLabel, formatRange } from "../format";
import type { TTransportStrings } from "../strings";
import type { TDeparture, TIntercityOption } from "../types";
import { ProviderActions } from "./ProviderActions";
import { ReviewStamp } from "./ReviewStamp";
import { TransportIcon } from "./TransportIcon";

type IntercityOptionCardProps = {
  option: TIntercityOption;
  lang: TLocale;
  destinationName: string;
  strings: TTransportStrings;
  /** "both" lists departures each way (public guide); a trip shows one direction with its own picker. */
  show?: "both" | "none";
  selected?: boolean;
  /** Only the route, price and the picker (the return leg: operators were shown with the outbound). */
  compact?: boolean;
  children?: ReactNode;
};

function Departures({ label, list, s }: { label: string; list: TDeparture[]; s: TTransportStrings }) {
  if (list.length === 0) return null;
  return (
    <div className="flex flex-col gap-1.5">
      <span className="font-mono text-[0.68rem] font-medium tracking-[0.1em] uppercase text-muted-foreground">{label}</span>
      <ul className="flex flex-wrap gap-1.5">
        {list.map((d) => (
          <li
            key={d.time}
            className="rounded-md border border-border bg-background px-2 py-1 font-mono text-xs tabular-nums text-foreground"
          >
            {d.time}
            <span className="text-muted-foreground"> → {d.arrive_time}</span>
            {d.day_offset > 0 && <span className="ml-1 text-monsoon">{dayOffsetLabel(s, d.day_offset)}</span>}
          </li>
        ))}
      </ul>
    </div>
  );
}

/** One way to get to the destination (E3-S1): duration, departures, price, pros/cons and who to contact. */
export function IntercityOptionCard({
  option: o,
  lang,
  destinationName,
  strings: s,
  show = "both",
  selected = false,
  compact = false,
  children,
}: IntercityOptionCardProps) {
  return (
    <article
      className={cn(
        "flex flex-col gap-4 rounded-2xl border bg-card p-4 sm:p-5",
        selected ? "border-foreground shadow-2xs" : "border-border",
      )}
    >
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex min-w-0 items-start gap-3">
          <span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-monsoon-soft" aria-hidden>
            <TransportIcon mode={o.mode} className="size-5" />
          </span>
          <div className="min-w-0">
            <h3 className="text-base leading-snug font-semibold text-foreground">{o.title || s.modes[o.mode]}</h3>
            <p className="flex flex-wrap items-center gap-x-3 gap-y-0.5 font-mono text-xs tabular-nums text-muted-foreground">
              <span className="inline-flex items-center gap-1">
                <Clock className="size-3.5" aria-hidden />
                {formatDuration(s.units, o.duration_min)}
              </span>
              {o.arrival_point && (
                <span className="inline-flex items-center gap-1 font-sans">
                  <MapPin className="size-3.5" aria-hidden />
                  {s.arriveAt} {o.arrival_point.name}
                </span>
              )}
            </p>
          </div>
        </div>
        <div className="flex flex-col items-end gap-0.5 text-right">
          <span className="font-mono text-sm font-semibold tabular-nums text-foreground">
            {formatRange(o.price_min_vnd, o.price_max_vnd)}
          </span>
          <span className="text-xs text-muted-foreground">{s.onewayPerPerson}</span>
        </div>
      </header>

      {!compact && (o.pros.length > 0 || o.cons.length > 0) && (
        <ul className="flex flex-wrap gap-1.5 text-xs">
          {o.pros.map((p) => (
            <li key={p} className="rounded-md bg-pine-soft px-2 py-0.5 font-medium text-pine-foreground">
              + {(s.pros as Record<string, string>)[p] ?? p}
            </li>
          ))}
          {o.cons.map((c) => (
            <li key={c} className="rounded-md bg-muted px-2 py-0.5 font-medium text-muted-foreground">
              − {(s.cons as Record<string, string>)[c] ?? c}
            </li>
          ))}
        </ul>
      )}

      {show === "both" && (
        <div className="grid gap-3 sm:grid-cols-2">
          <Departures label={s.departures} list={o.departures_out} s={s} />
          <Departures label={t(s.departuresBack, { name: destinationName })} list={o.departures_back} s={s} />
        </div>
      )}

      {!compact && (o.pickup || o.note) && (
        <div className="flex flex-col gap-1 text-sm leading-relaxed text-muted-foreground">
          {o.pickup && (
            <p>
              <span className="font-medium text-foreground">{s.pickup}:</span> {o.pickup}
            </p>
          )}
          {o.note && <p>{o.note}</p>}
        </div>
      )}

      {children}

      {!compact && o.providers.length > 0 && (
        <div className="ticket-divider flex flex-col gap-3 pt-4">
          <span className="font-mono text-[0.68rem] font-medium tracking-[0.1em] uppercase text-muted-foreground">{s.operators}</span>
          <ul className="flex flex-col gap-3">
            {o.providers.map((p) => (
              <li key={p.id} className="flex flex-col gap-2">
                <span className="text-sm font-semibold text-foreground">{p.name}</span>
                <ProviderActions provider={p} strings={s} />
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className={compact ? "hidden" : undefined}>
        <ReviewStamp needsReview={o.needs_review} verifiedAt={o.verified_at} lang={lang} strings={s} />
      </div>
    </article>
  );
}
