import { CloudRain, Footprints, TriangleAlert } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatMonthRange, formatVnd } from "@/lib/format";
import type { TTransportStrings } from "../strings";
import type { TGuide, TLocalMode, TLocalOption } from "../types";
import { TransportIcon } from "./TransportIcon";

const order: TLocalMode[] = ["motorbike_rental", "ride_hailing", "taxi", "car_with_driver"];

function unitPrice(o: TLocalOption, s: TTransportStrings): string {
  const range = o.price_min_vnd === o.price_max_vnd ? formatVnd(o.price_min_vnd) : `${formatVnd(o.price_min_vnd)} – ${formatVnd(o.price_max_vnd)}`;
  return `${range}${o.price_unit === "per_day" ? s.perDay : s.perKm}`;
}

/** Destination-level facts for getting around: warnings, rainy season, walkability. */
export function ProfileFacts({ guide, lang, strings: s }: { guide: TGuide; lang: TLocale; strings: TTransportStrings }) {
  const p = guide.profile;
  if (!p.note && p.warnings.length === 0 && p.rainy_months.length === 0 && !p.walkable_center) return null;
  return (
    <div className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-4 sm:p-5">
      {p.note && <p className="text-sm leading-relaxed text-foreground">{p.note}</p>}
      <ul className="flex flex-wrap gap-1.5 text-xs">
        {p.walkable_center && (
          <li className="inline-flex items-center gap-1 rounded-md bg-pine-soft px-2 py-0.5 font-medium text-pine-foreground">
            <Footprints className="size-3.5" aria-hidden />
            {s.walkable}
          </li>
        )}
        {p.rainy_months.length > 0 && (
          <li className="inline-flex items-center gap-1 rounded-md bg-monsoon-soft px-2 py-0.5 font-medium text-foreground">
            <CloudRain className="size-3.5 text-monsoon" aria-hidden />
            {t(s.rainyMonths, { months: formatMonthRange(lang, p.rainy_months) })}
          </li>
        )}
        {p.warnings.map((w) => (
          <li key={w} className="inline-flex items-center gap-1 rounded-md bg-ochre-soft px-2 py-0.5 font-medium text-foreground">
            <TriangleAlert className="size-3.5 text-ochre" aria-hidden />
            {(s.profileWarnings as Record<string, string>)[w] ?? w}
          </li>
        ))}
      </ul>
    </div>
  );
}

/** Per-unit local prices by mode (public guide; the trip page shows full-trip estimates instead). */
export function LocalPrices({ options, strings: s }: { options: TLocalOption[]; strings: TTransportStrings }) {
  const groups = order
    .map((mode) => ({ mode, items: options.filter((o) => o.mode === mode) }))
    .filter((g) => g.items.length > 0);
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {groups.map(({ mode, items }) => (
        <section key={mode} className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-4">
          <h3 className="flex items-center gap-2 text-sm font-semibold text-foreground">
            <TransportIcon mode={mode} />
            {s.localModes[mode]}
          </h3>
          <dl className="flex flex-col gap-1.5 text-sm">
            {items.map((o) => (
              <div key={o.vehicle} className="flex items-baseline justify-between gap-3">
                <dt className="text-muted-foreground">{s.vehicles[o.vehicle]}</dt>
                <dd className="text-right font-mono text-xs font-medium tabular-nums text-foreground">
                  {unitPrice(o, s)}
                  {o.min_fare_vnd > 0 && (
                    <span className="block text-muted-foreground">{t(s.minFare, { amount: formatVnd(o.min_fare_vnd) })}</span>
                  )}
                </dd>
              </div>
            ))}
          </dl>
          {items[0].requirements.length > 0 && (
            <ul className="flex flex-wrap gap-1.5 text-xs">
              {items[0].requirements.map((r) => (
                <li key={r} className="rounded-md bg-muted px-2 py-0.5 text-muted-foreground">
                  {(s.requirements as Record<string, string>)[r] ?? r}
                </li>
              ))}
            </ul>
          )}
          {!items.some((o) => o.curated) && <p className="text-xs text-muted-foreground">{s.nationalPrice}</p>}
        </section>
      ))}
    </div>
  );
}
