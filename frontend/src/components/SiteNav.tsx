"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Compass, Route } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { cn } from "@/lib/utils";

type TMode = "explore" | "trips";
type TCurrentMode = TMode | "admin"; // the admin pages are neither

function detectMode(pathname: string): TCurrentMode {
  const segments = pathname.split("/").filter(Boolean);
  const first = segments[0] === "en" || segments[0] === "vi" ? segments[1] : segments[0];
  if (first === "admin") return "admin";
  return first === "chuyen-di" || first === "trips" ? "trips" : "explore";
}

type NavProps = {
  lang: TLocale;
  labels: { explore: string; myTrips: string; modeLabel: string };
};

/** Desktop mode switcher inside SiteHeader: clearly shows Explore vs. My Trips. */
export function DesktopModeNav({ lang, labels }: NavProps) {
  const pathname = usePathname() ?? "/";
  const mode = detectMode(pathname);
  const items: { id: TMode; href: string; label: string; icon: typeof Compass }[] = [
    { id: "explore", href: routes.home(lang), label: labels.explore, icon: Compass },
    { id: "trips", href: routes.trips(lang), label: labels.myTrips, icon: Route },
  ];

  return (
    <nav aria-label={labels.modeLabel} className="hidden items-center gap-1 rounded-xl border border-border bg-muted/60 p-1 md:flex">
      {items.map(({ id, href, label, icon: Icon }) => {
        const active = mode === id;
        return (
          <Link
            key={id}
            href={href}
            aria-current={active ? "page" : undefined}
            className={cn(
              "inline-flex h-8 items-center gap-1.5 rounded-lg px-3.5 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
              active
                ? "bg-card text-foreground shadow-2xs"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            <Icon className={cn("size-4", active ? "text-primary" : "text-muted-foreground")} aria-hidden />
            {label}
          </Link>
        );
      })}
    </nav>
  );
}

/** Mobile thumb-zone bottom bar (< md) separating Explore and My Trips cleanly. */
export function MobileBottomNav({ lang, labels }: NavProps) {
  const pathname = usePathname() ?? "/";
  const mode = detectMode(pathname);
  const items: { id: TMode; href: string; label: string; icon: typeof Compass }[] = [
    { id: "explore", href: routes.home(lang), label: labels.explore, icon: Compass },
    { id: "trips", href: routes.trips(lang), label: labels.myTrips, icon: Route },
  ];

  return (
    <nav
      aria-label={labels.modeLabel}
      className="fixed inset-x-0 bottom-0 z-40 border-t border-border bg-background/95 backdrop-blur-md pb-[env(safe-area-inset-bottom)] md:hidden"
    >
      <div className="mx-auto grid h-16 max-w-md grid-cols-2 px-3">
        {items.map(({ id, href, label, icon: Icon }) => {
          const active = mode === id;
          return (
            <Link
              key={id}
              href={href}
              aria-current={active ? "page" : undefined}
              className={cn(
                "relative flex flex-col items-center justify-center gap-1 rounded-xl text-xs font-semibold transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
                active ? "text-primary" : "text-muted-foreground active:text-foreground",
              )}
            >
              {active && <span aria-hidden className="absolute top-0 h-0.5 w-10 rounded-full bg-primary" />}
              <span
                className={cn(
                  "flex h-7 w-12 items-center justify-center rounded-lg transition-colors",
                  active && "bg-secondary",
                )}
              >
                <Icon className="size-4.5" aria-hidden />
              </span>
              <span className="leading-none">{label}</span>
            </Link>
          );
        })}
      </div>
    </nav>
  );
}
