"use client";

import Link from "next/link";
import {
  ArrowRightLeft,
  Bike,
  Car,
  ChevronDown,
  Clock,
  Copy,
  ExternalLink,
  Footprints,
  MapPin,
  Navigation,
  Smartphone,
  Star,
  Sun,
  Ticket,
  Wallet,
} from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { CategoryIcon } from "@/features/places/components/CategoryIcon";
import { usePlaceDetail } from "@/features/places/hooks/use-place-detail";
import { useOpenApp } from "@/features/transport/hooks/use-open-app";
import type { TProvider } from "@/features/transport/types";
import { useIsMobile } from "@/hooks/use-is-mobile";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatDistance, formatDuration, formatNumber, formatVnd, formatVndShort } from "@/lib/format";
import { cn } from "@/lib/utils";
import { formatClock } from "../format";
import type { TTripStrings } from "../strings";
import type { TItineraryItem, TTravelLeg } from "../types";

export type TPlaceInspection = {
  item: TItineraryItem;
  dayIndex: number;
  prevTitle?: string;
  incomingLeg?: TTravelLeg | null;
};

type PlaceDetailSheetProps = {
  lang: TLocale;
  destinationSlug: string;
  selection: TPlaceInspection | null;
  rideApps: TProvider[];
  disabled: boolean;
  onClose: () => void;
  onSwap: () => void;
  onEditTime: () => void;
  strings: TTripStrings;
};

const modeIcon = { walk: Footprints, motorbike: Bike, car: Car };

export function PlaceDetailSheet({
  lang,
  destinationSlug,
  selection,
  rideApps,
  disabled,
  onClose,
  onSwap,
  onEditTime,
  strings: s,
}: PlaceDetailSheetProps) {
  const isMobile = useIsMobile();
  const openApp = useOpenApp();
  const item = selection?.item ?? null;
  const place = item?.place ?? null;
  const { data: detail, isPending, isError } = usePlaceDetail(place?.available ? place.id : null, lang);

  const ps = s.placeSheet;
  const pf = s.placeFacts;
  const name = detail?.name ?? place?.name ?? item?.title ?? "";
  const rating = detail?.rating ?? place?.rating ?? null;
  const ratingCount = detail?.user_rating_count ?? place?.rating_count ?? null;
  const openNow = detail?.opening_hours?.open_now ?? null;
  const directionsUrl = item?.navigate_url || detail?.google_maps_url || null;
  const incomingLeg = selection?.incomingLeg ?? null;
  const canSwap = item ? (item.type === "activity" || item.type === "meal") && Boolean(place) : false;

  // Google Places weekday_descriptions starts on Monday (0 = Mon .. 6 = Sun).
  const todayIndex = (new Date().getDay() + 6) % 7;
  const weekdays = detail?.opening_hours?.weekday_descriptions ?? [];
  const todayLine = weekdays[todayIndex] ?? null;

  async function copyAddress(address: string) {
    try {
      await navigator.clipboard.writeText(address);
      toast.success(ps.addressCopied);
    } catch {
      toast.error(s.transport.actions.copyFailed);
    }
  }

  const facts: { icon: typeof Clock; label: string; value: string }[] = [];
  if (detail?.suggested_duration_min != null) {
    facts.push({ icon: Clock, label: pf.duration, value: formatDuration(s.units, detail.suggested_duration_min) });
  }
  if (detail?.best_time_of_day) {
    const key = detail.best_time_of_day as keyof typeof pf.timeOfDay;
    facts.push({ icon: Sun, label: pf.bestTimeOfDay, value: pf.timeOfDay[key] ?? detail.best_time_of_day });
  }
  if (detail?.ticket_price_vnd != null) {
    facts.push({
      icon: Ticket,
      label: pf.ticket,
      value: detail.ticket_price_vnd === 0 ? s.freePrice : formatVnd(detail.ticket_price_vnd),
    });
  }
  if (detail?.avg_spend_vnd != null) {
    facts.push({ icon: Wallet, label: pf.avgSpend, value: formatVnd(detail.avg_spend_vnd) });
  } else if (detail?.price_level) {
    const key = detail.price_level as keyof typeof pf.priceLevels;
    facts.push({ icon: Wallet, label: pf.priceLevel, value: pf.priceLevels[key] ?? detail.price_level });
  }

  const LegIcon = incomingLeg ? modeIcon[incomingLeg.mode] : null;
  const dropOffLabel = detail?.address ? `${name}, ${detail.address}` : name;

  return (
    <Sheet open={selection !== null} onOpenChange={(open) => !open && onClose()}>
      <SheetContent
        side={isMobile ? "bottom" : "right"}
        className={cn(
          "gap-0 bg-background p-0",
          isMobile
            ? "max-h-[88dvh] rounded-t-2xl border-t border-border pb-[env(safe-area-inset-bottom)]"
            : "w-full sm:max-w-md",
        )}
      >
        {isMobile && (
          <div className="flex justify-center pt-2.5 pb-1" aria-hidden>
            <span className="h-1 w-10 rounded-full bg-border" />
          </div>
        )}

        <SheetHeader className="border-b border-border px-5 pt-3 pb-4 pr-12 text-left">
          <div className="flex flex-wrap items-center gap-1.5">
            {place && (
              <span className="inline-flex items-center gap-1 rounded-md border border-border bg-card px-2 py-0.5 text-xs font-medium text-foreground">
                <CategoryIcon category={place.category} className="size-3.5 text-primary" />
                {s.categories[place.category]}
              </span>
            )}
            {item && (
              <span className="rounded-md bg-muted px-2 py-0.5 font-mono text-xs font-medium tabular-nums text-foreground">
                {formatClock(item.start_min)}–{formatClock(item.end_min)}
              </span>
            )}
            {typeof openNow === "boolean" && (
              <span
                className={cn(
                  "inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-semibold",
                  openNow ? "bg-pine-soft text-pine-foreground" : "bg-muted text-muted-foreground",
                )}
              >
                <span className={cn("size-1.5 rounded-full", openNow ? "bg-pine" : "bg-muted-foreground/60")} aria-hidden />
                {openNow ? pf.openNow : pf.closedNow}
              </span>
            )}
          </div>

          <SheetTitle className="mt-1.5 font-display text-2xl leading-tight font-semibold text-foreground">
            {name}
          </SheetTitle>

          <SheetDescription asChild>
            <div className="mt-1 flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-muted-foreground">
              {rating != null && (
                <span className="inline-flex items-center gap-1 font-mono text-sm font-semibold tabular-nums text-foreground">
                  <Star className="size-3.5 fill-ochre text-ochre" aria-hidden />
                  {formatNumber(lang, rating, 1)}
                  {ratingCount != null && (
                    <span className="font-sans text-xs font-normal text-muted-foreground">
                      · {t(s.reviews, { count: formatNumber(lang, ratingCount) })}
                    </span>
                  )}
                </span>
              )}
              {(detail?.area || place?.area) && (
                <span className="inline-flex items-center gap-1">
                  <MapPin className="size-3" aria-hidden />
                  {detail?.area ?? place?.area}
                </span>
              )}
            </div>
          </SheetDescription>
        </SheetHeader>

        <div className="flex flex-1 flex-col gap-4 overflow-y-auto px-5 py-4">
          {/* Address & How to get there — primary mobile utility */}
          <section className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-4">
            <h3 className="font-mono text-[0.7rem] font-semibold tracking-[0.12em] uppercase text-muted-foreground">
              {ps.howToGetThere}
            </h3>

            {incomingLeg && LegIcon && (
              <div className="flex items-start gap-2.5 rounded-xl bg-monsoon-soft/75 px-3 py-2.5 text-xs text-foreground">
                <LegIcon className="mt-0.5 size-4 shrink-0 text-monsoon" aria-hidden />
                <div className="flex flex-col gap-0.5">
                  {selection?.prevTitle && (
                    <span className="font-medium text-foreground">
                      {t(ps.fromPrevious, { place: selection.prevTitle })}
                    </span>
                  )}
                  <span className="font-mono tabular-nums text-muted-foreground">
                    {t(s.leg, {
                      mode: s.modes[incomingLeg.mode],
                      minutes: incomingLeg.minutes,
                      distance: formatDistance(lang, incomingLeg.distance_m),
                    })}
                    {incomingLeg.cost_max_vnd > 0 &&
                      ` · ≈ ${formatVndShort(incomingLeg.cost_min_vnd)}–${formatVndShort(incomingLeg.cost_max_vnd)}`}
                  </span>
                </div>
              </div>
            )}

            <div className="flex items-start justify-between gap-3">
              <div className="flex min-w-0 items-start gap-2 text-sm text-foreground">
                <MapPin className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
                <div className="min-w-0">
                  <span className="block text-xs text-muted-foreground">{ps.address}</span>
                  {isPending ? (
                    <span className="mt-1 block h-4 w-48 animate-pulse rounded bg-muted" />
                  ) : detail?.address ? (
                    <p className="leading-snug text-foreground">{detail.address}</p>
                  ) : (
                    <p className="text-xs text-muted-foreground">{ps.noAddress}</p>
                  )}
                </div>
              </div>
              {detail?.address && (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  className="h-9 shrink-0 rounded-lg px-2.5"
                  onClick={() => void copyAddress(detail.address!)}
                >
                  <Copy data-icon="inline-start" />
                  {ps.copyAddress}
                </Button>
              )}
            </div>

            {directionsUrl && (
              <Button asChild size="lg" className="h-11 w-full rounded-xl font-semibold">
                <a href={directionsUrl} target="_blank" rel="noopener noreferrer">
                  <Navigation data-icon="inline-start" />
                  {ps.openDirections}
                </a>
              </Button>
            )}

            {rideApps.length > 0 && (
              <div className="ticket-divider flex flex-col gap-2 pt-3">
                <span className="text-xs font-medium text-muted-foreground">{ps.hailRide}</span>
                <div className="flex flex-wrap gap-2">
                  {rideApps.map((app) => (
                    <Button
                      key={app.id}
                      type="button"
                      variant="outline"
                      size="sm"
                      className="h-9 rounded-lg px-3 font-semibold"
                      onClick={() => openApp(app, dropOffLabel)}
                    >
                      <Smartphone data-icon="inline-start" className="text-monsoon" />
                      {app.name}
                    </Button>
                  ))}
                </div>
              </div>
            )}
          </section>

          {isError && <p className="text-xs text-muted-foreground">{ps.loadError}</p>}

          {/* Quick facts */}
          {facts.length > 0 && (
            <dl className="grid grid-cols-2 gap-3 rounded-2xl border border-border bg-card p-4">
              {facts.map(({ icon: Icon, label, value }) => (
                <div key={label} className="flex flex-col gap-0.5">
                  <dt className="flex items-center gap-1.5 text-xs text-muted-foreground">
                    <Icon className="size-3.5 text-primary" aria-hidden />
                    {label}
                  </dt>
                  <dd className="font-mono text-sm font-semibold tabular-nums text-foreground">{value}</dd>
                </div>
              ))}
            </dl>
          )}

          {/* Opening hours */}
          {weekdays.length > 0 && (
            <section className="flex flex-col gap-2 rounded-2xl border border-border bg-card p-4">
              <div className="flex items-center justify-between gap-2">
                <h3 className="font-mono text-[0.7rem] font-semibold tracking-[0.12em] uppercase text-muted-foreground">
                  {ps.openingHours}
                </h3>
                {todayLine && (
                  <span className="rounded bg-secondary px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-secondary-foreground">
                    {pf.today}
                  </span>
                )}
              </div>
              {todayLine && <p className="font-mono text-xs font-semibold tabular-nums text-foreground">{todayLine}</p>}
              {weekdays.length > 1 && (
                <details className="group text-xs">
                  <summary className="flex cursor-pointer list-none items-center gap-1 font-medium text-primary hover:text-primary/80">
                    <ChevronDown className="size-3.5 transition-transform group-open:rotate-180" aria-hidden />
                    {ps.allHours}
                  </summary>
                  <ul className="mt-2 divide-y divide-dashed divide-border font-mono text-xs tabular-nums">
                    {weekdays.map((line, i) => (
                      <li
                        key={line}
                        className={cn("py-1.5", i === todayIndex ? "font-semibold text-foreground" : "text-muted-foreground")}
                      >
                        {line}
                      </li>
                    ))}
                  </ul>
                </details>
              )}
            </section>
          )}

          {/* Editorial field note or item note */}
          {(detail?.editorial_note || item?.note) && (
            <div className="rounded-2xl border border-border bg-muted/50 p-4">
              <span className="font-mono text-[0.7rem] font-semibold tracking-[0.12em] uppercase text-primary">
                {pf.editorNote}
              </span>
              <p className="mt-1 text-sm leading-relaxed text-foreground">{detail?.editorial_note || item?.note}</p>
            </div>
          )}

          {(detail?.attribution || rating != null) && (
            <p className="text-xs text-muted-foreground">
              {t(s.attribution, { provider: detail?.attribution?.provider ?? "Google Maps" })}
            </p>
          )}
        </div>

        {/* Sticky sheet footer actions */}
        <div className="flex flex-wrap items-center gap-2 border-t border-border bg-card px-5 py-3">
          <Button
            type="button"
            variant="outline"
            className="h-10 flex-1 rounded-xl font-semibold sm:flex-none"
            disabled={disabled}
            onClick={() => {
              onClose();
              onEditTime();
            }}
          >
            <Clock data-icon="inline-start" />
            {s.actions.editTime}
          </Button>
          {canSwap && (
            <Button
              type="button"
              variant="outline"
              className="h-10 flex-1 rounded-xl font-semibold sm:flex-none"
              disabled={disabled}
              onClick={() => {
                onClose();
                onSwap();
              }}
            >
              <ArrowRightLeft data-icon="inline-start" />
              {s.actions.swap}
            </Button>
          )}
          {place?.available && (
            <Button asChild variant="ghost" className="h-10 w-full rounded-xl text-primary sm:ml-auto sm:w-auto">
              <Link href={routes.place(lang, destinationSlug, place.id)}>
                {ps.fullGuide}
                <ExternalLink data-icon="inline-end" />
              </Link>
            </Button>
          )}
        </div>
      </SheetContent>
    </Sheet>
  );
}
