"use client";

import type { ReactNode } from "react";
import Link from "next/link";
import { ArrowLeft, BedDouble, CalendarDays, Compass, Receipt, Route, Users } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";

export type TTripWorkspaceTab = "itinerary" | "transport" | "stay" | "group" | "costs";

export type TWorkspaceStrings = {
  backToTrips: string;
  exploreDestination: string;
  tabs: Record<TTripWorkspaceTab, string>;
};

type TripWorkspaceHeaderProps = {
  lang: TLocale;
  tripId: string;
  activeTab: TTripWorkspaceTab;
  /** requested = a destination prepared on request: places only, so no transport or stay tabs. */
  destination: { name: string; slug: string; slug_en: string; requested?: boolean };
  title: string;
  subtitle?: string;
  chips?: { icon?: ReactNode; text: string }[];
  showStayTab?: boolean;
  actions?: ReactNode;
  strings: TWorkspaceStrings;
};

/**
 * Shared Trip Workspace chrome across Itinerary, Transport, Stay, Group and Costs.
 * Keeps users oriented inside their trip (back -> My trips, tabs -> trip sections)
 * while offering a clear, secondary escape hatch to explore the destination guide.
 */
export function TripWorkspaceHeader({
  lang,
  tripId,
  activeTab,
  destination,
  title,
  subtitle,
  chips = [],
  showStayTab = true,
  actions,
  strings,
}: TripWorkspaceHeaderProps) {
  const destinationSlug = lang === "en" ? destination.slug_en : destination.slug;
  const tabs: { id: TTripWorkspaceTab; href: string; label: string; icon: typeof CalendarDays }[] = [
    { id: "itinerary", href: routes.trip(lang, tripId), label: strings.tabs.itinerary, icon: CalendarDays },
    ...(destination.requested
      ? []
      : [{ id: "transport" as const, href: routes.tripTransport(lang, tripId), label: strings.tabs.transport, icon: Route }]),
    ...(showStayTab && !destination.requested
      ? [{ id: "stay" as const, href: routes.tripStay(lang, tripId), label: strings.tabs.stay, icon: BedDouble }]
      : []),
    { id: "group", href: routes.tripGroup(lang, tripId), label: strings.tabs.group, icon: Users },
    { id: "costs", href: routes.tripCosts(lang, tripId), label: strings.tabs.costs, icon: Receipt },
  ];

  return (
    <header className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Link
          href={routes.trips(lang)}
          className="inline-flex h-9 items-center gap-1.5 rounded-lg pr-2 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {strings.backToTrips}
        </Link>

        <Link
          href={routes.destination(lang, destinationSlug)}
          className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-card px-2.5 text-xs font-medium text-muted-foreground transition-colors hover:border-primary/40 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          <Compass className="size-3.5 text-primary" aria-hidden />
          {t(strings.exploreDestination, { name: destination.name })}
        </Link>
      </div>

      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between sm:gap-4">
        <div className="flex min-w-0 flex-col gap-2">
          <h1 className="font-display text-3xl leading-[1.08] font-semibold tracking-tight text-foreground sm:text-4xl lg:text-5xl">
            {title}
          </h1>
          {subtitle && <p className="max-w-[60ch] text-sm leading-relaxed text-muted-foreground sm:text-base">{subtitle}</p>}
          {chips.length > 0 && (
            <ul className="flex flex-wrap gap-1.5 pt-0.5 sm:gap-2">
              {chips.map((chip) => (
                <li
                  key={chip.text}
                  className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-card px-2.5 py-1 font-mono text-xs tabular-nums text-foreground"
                >
                  {chip.icon && <span aria-hidden>{chip.icon}</span>}
                  {chip.text}
                </li>
              ))}
            </ul>
          )}
        </div>

        {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
      </div>

      {/* Trip section switcher: full-width thumb-friendly rail on mobile, compact segmented strip on laptop */}
      <nav
        aria-label={title}
        className={cn(
          "grid gap-1 rounded-xl border border-border bg-muted/60 p-1 sm:inline-flex sm:w-fit",
          tabs.length === 5 ? "grid-cols-5" : tabs.length === 4 ? "grid-cols-4" : "grid-cols-3",
        )}
      >
        {tabs.map(({ id, href, label, icon: Icon }) => {
          const active = activeTab === id;
          return (
            <Link
              key={id}
              href={href}
              aria-current={active ? "page" : undefined}
              className={cn(
                // Phones: icon over label so five sections fit one thumb-friendly row.
                "inline-flex min-h-12 min-w-0 flex-col items-center justify-center gap-0.5 rounded-lg px-1 text-[0.68rem] font-semibold transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none sm:h-9 sm:min-h-0 sm:flex-row sm:gap-1.5 sm:px-4 sm:text-sm",
                active
                  ? "bg-card text-foreground shadow-2xs"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              <Icon className={cn("size-4 shrink-0", active ? "text-primary" : "text-muted-foreground")} aria-hidden />
              <span className="max-w-full truncate">{label}</span>
            </Link>
          );
        })}
      </nav>
    </header>
  );
}
