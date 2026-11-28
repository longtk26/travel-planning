import Link from "next/link";
import { ArrowRight, Route } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { TItemTransport, TTripDetail } from "@/features/trips/types";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import type { TTransportStrings } from "../strings";
import { TransportIcon } from "./TransportIcon";

function itemTransport(detail: TTripDetail, kind: "arrive" | "depart"): TItemTransport | null {
  for (const day of detail.days) {
    const item = day.items.find((i) => i.type === "transport" && i.kind === kind && i.transport);
    if (item?.transport) return item.transport;
  }
  return null;
}

/** Trip page card: the chosen transport at a glance, linking to the transport page (Epic 3). */
export function TransportSummary({ detail, lang, strings: s }: { detail: TTripDetail; lang: TLocale; strings: TTransportStrings }) {
  const outbound = itemTransport(detail, "arrive");
  const back = itemTransport(detail, "depart");
  const info = detail.transport;
  const empty = !outbound && !back && !info.local_chosen;
  const href = routes.tripTransport(lang, detail.trip.id);

  const lines = [
    outbound && { mode: outbound.mode, label: s.trip.outbound, text: `${s.modes[outbound.mode]} · ${outbound.depart_time} → ${outbound.arrive_time}` },
    back && { mode: back.mode, label: s.trip.return, text: `${s.modes[back.mode]} · ${back.depart_time}` },
  ].filter((l): l is { mode: TItemTransport["mode"]; label: string; text: string } => Boolean(l));

  return (
    <section aria-labelledby="transport-title" className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-5 shadow-2xs">
      <div className="flex items-center justify-between gap-2">
        <h2 id="transport-title" className="font-mono text-xs font-semibold tracking-[0.14em] uppercase text-muted-foreground">
          {s.trip.summaryTitle}
        </h2>
        <Route className="size-4 text-monsoon" aria-hidden />
      </div>
      {empty ? (
        <p className="text-sm leading-relaxed text-muted-foreground">{s.trip.summaryEmpty}</p>
      ) : (
        <ul className="flex flex-col gap-2 text-sm">
          {lines.map((l) => (
            <li key={l.label} className="flex items-start gap-2">
              <TransportIcon mode={l.mode} className="mt-0.5 shrink-0" />
              <span className="flex flex-col">
                <span className="text-xs text-muted-foreground">{l.label}</span>
                <span className="font-mono text-xs tabular-nums text-foreground">{l.text}</span>
              </span>
            </li>
          ))}
          <li className="flex items-start gap-2">
            <TransportIcon mode={info.local_mode} className="mt-0.5 shrink-0" />
            <span className="text-foreground">
              {info.local_chosen ? t(s.trip.summaryLocal, { mode: s.localModesShort[info.local_mode] }) : s.trip.summaryLocalDefault}
            </span>
          </li>
        </ul>
      )}
      <Button asChild variant={empty ? "default" : "outline"} className="h-10 w-full rounded-xl font-semibold">
        <Link href={href}>
          {empty ? s.trip.summaryEdit : s.trip.summaryChange}
          <ArrowRight data-icon="inline-end" />
        </Link>
      </Button>
    </section>
  );
}
