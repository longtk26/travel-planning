"use client";

import { useRef } from "react";
import Link from "next/link";
import { LoaderCircle, MapPin, TriangleAlert, X } from "lucide-react";
import { toast } from "sonner";
import type { TLocale } from "@/i18n/config";
import type { TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { locationLabel } from "../format";
import { useMyDestinations } from "../hooks/use-my-destinations";
import type { TMyDestination } from "../types";

type MyDestinationsProps = {
  lang: TLocale;
  strings: TDictionary["home"]["mine"];
  placeCount: string;
  placesUpdating: string;
};

/**
 * "Điểm đến của bạn": the requested destinations the signed-in traveller asked for or opened. They are not in the grid
 * below (no photo, season, stays or transport), so this is the way back to them. Nothing is shown without any.
 */
export function MyDestinations({ lang, strings: s, placeCount, placesUpdating }: MyDestinationsProps) {
  const { items, forget, restore } = useMyDestinations(lang);
  const heading = useRef<HTMLHeadingElement>(null);

  function onForget(d: TMyDestination) {
    heading.current?.focus(); // the pressed button goes away
    forget.mutate(d.slug, {
      onError: () => toast.error(t(s.forgetError, { name: d.name })),
    });
    toast(t(s.forgotten, { name: d.name }), {
      id: `forgotten-${d.id}`,
      action: {
        label: s.undo,
        onClick: () => restore.mutate(d.slug, { onError: () => toast.error(s.undoError) }),
      },
    });
  }

  if (items.length === 0) return null;

  return (
    <section aria-labelledby="my-destinations" className="flex flex-col gap-3">
      <h2 id="my-destinations" ref={heading} tabIndex={-1} className="font-display text-xl font-semibold tracking-tight text-foreground outline-none">
        {s.title}
      </h2>
      <ul className="-mx-4 flex snap-x gap-3 overflow-x-auto scroll-px-4 px-4 pb-1 sm:mx-0 sm:grid sm:grid-cols-2 sm:overflow-visible sm:px-0 sm:pb-0 lg:grid-cols-4">
        {items.map((d) => {
          const location = locationLabel(lang, d);
          return (
            <li
              key={d.id}
              className="relative flex w-60 shrink-0 snap-start items-start gap-2 rounded-2xl border border-border bg-card p-3.5 pr-12 transition-colors focus-within:border-primary/40 hover:border-primary/40 sm:w-auto"
            >
              <MapPin className="mt-1 size-4 shrink-0 text-primary" aria-hidden />
              <div className="flex min-w-0 flex-col gap-0.5">
                {/* No prefetch: only opening a destination may lead to a Google refresh of its places. */}
                <Link
                  href={routes.destination(lang, lang === "en" ? d.slug_en : d.slug)}
                  prefetch={false}
                  className="truncate font-semibold text-foreground after:absolute after:inset-0 after:rounded-2xl focus-visible:outline-none focus-visible:after:ring-3 focus-visible:after:ring-ring/50"
                >
                  {d.name}
                </Link>
                {location && location !== d.name && <span className="truncate text-xs text-muted-foreground">{location}</span>}
                <Status lang={lang} destination={d} strings={s} placeCount={placeCount} placesUpdating={placesUpdating} />
              </div>
              <button
                type="button"
                aria-label={t(s.forget, { name: d.name })}
                title={t(s.forget, { name: d.name })}
                onClick={() => onForget(d)}
                className="absolute top-1 right-1 inline-flex size-10 items-center justify-center rounded-xl text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
              >
                <X className="size-4" aria-hidden />
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}

function Status({ lang, destination: d, strings: s, placeCount, placesUpdating }: MyDestinationsProps & { destination: TMyDestination }) {
  if (d.prep_state === "queued" || d.prep_state === "running") {
    return (
      <span className="flex items-center gap-1.5 text-xs text-foreground">
        <LoaderCircle className="size-3 shrink-0 animate-spin text-primary motion-reduce:animate-none" aria-hidden />
        {s.preparing}
      </span>
    );
  }
  if (d.prep_state === "failed") {
    return (
      <span className="flex items-center gap-1.5 text-xs text-foreground">
        <TriangleAlert className="size-3 shrink-0 text-destructive" aria-hidden />
        {s.failed}
      </span>
    );
  }
  return (
    <span className="font-mono text-xs text-foreground tabular-nums">
      {d.place_count > 0 ? t(placeCount, { count: formatNumber(lang, d.place_count) }) : placesUpdating}
    </span>
  );
}
