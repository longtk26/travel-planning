"use client";

import Link from "next/link";
import { Check, Clock, Copy, MapPin, MessageCircle, Navigation, Phone, Star } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { useIsMobile } from "@/hooks/use-is-mobile";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatNumber, formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";
import { roomOptionLabel, stayMessage } from "../format";
import type { TStayStrings } from "../strings";
import type { TPriceRange, TStay, TStayMessageContext } from "../types";
import { BookingLinks } from "./BookingLinks";
import { StayTypeIcon } from "./StayTypeIcon";

function range(r: TPriceRange): string {
  return r.min === r.max ? formatVnd(r.min) : `${formatVnd(r.min)} – ${formatVnd(r.max)}`;
}

type StayDetailSheetProps = {
  stay: TStay | null;
  lang: TLocale;
  nights: number;
  message: TStayMessageContext;
  chosen: boolean;
  choosing?: boolean;
  manageHref: string;
  onChoose?: (stayId: string) => void;
  onClose: () => void;
  strings: TStayStrings;
  copyLabel: string;
  addressCopiedLabel: string;
};

/**
 * Quick Stay Detail Sheet opened directly from the itinerary (StayPicks, Check-in row, StaySummary).
 * Gives travellers rating, address, Google Maps directions, and direct Booking.com/Agoda/Traveloka links.
 */
export function StayDetailSheet({
  stay: st,
  lang,
  nights,
  message,
  chosen,
  choosing = false,
  manageHref,
  onChoose,
  onClose,
  strings: s,
  copyLabel,
  addressCopiedLabel,
}: StayDetailSheetProps) {
  const isMobile = useIsMobile();
  const option = st?.room_options.find((o) => o.recommended) ?? st?.room_options[0];
  const bookingText = st ? stayMessage(s, option, message) : "";

  async function copy(text: string, successMessage: string) {
    try {
      await navigator.clipboard.writeText(text);
      toast.success(successMessage);
    } catch {
      toast.error(s.actions.copyFailed);
    }
  }

  return (
    <Sheet open={st !== null} onOpenChange={(open) => !open && onClose()}>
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

        {st && (
          <>
            <SheetHeader className="border-b border-border px-5 pt-3 pb-4 pr-12 text-left">
              <div className="flex flex-wrap items-center gap-1.5">
                <span className="inline-flex items-center gap-1 rounded-md bg-pine-soft px-2 py-0.5 text-xs font-medium text-pine-foreground">
                  <StayTypeIcon type={st.type} className="size-3.5" />
                  {s.types[st.type]}
                </span>
                {chosen && (
                  <span className="inline-flex items-center gap-1 rounded-md bg-secondary px-2 py-0.5 text-xs font-semibold text-secondary-foreground">
                    <Check className="size-3" aria-hidden />
                    {s.trip.chosen}
                  </span>
                )}
              </div>

              <SheetTitle className="mt-1.5 font-display text-2xl leading-tight font-semibold text-foreground">
                {st.name}
              </SheetTitle>

              <SheetDescription asChild>
                <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                  {st.rating != null && (
                    <span className="inline-flex items-center gap-1 font-mono text-sm font-semibold tabular-nums text-foreground">
                      <Star className="size-3.5 fill-ochre text-ochre" aria-hidden />
                      {formatNumber(lang, st.rating, 1)}
                      {st.rating_count != null && (
                        <span className="font-sans text-xs font-normal text-muted-foreground">
                          · {t(s.reviews, { count: formatNumber(lang, st.rating_count) })}
                        </span>
                      )}
                    </span>
                  )}
                  {st.area && (
                    <span className="inline-flex items-center gap-1">
                      <MapPin className="size-3" aria-hidden />
                      {st.area.name}
                    </span>
                  )}
                </div>
              </SheetDescription>
            </SheetHeader>

            <div className="flex flex-1 flex-col gap-4 overflow-y-auto px-5 py-4">
              {/* Booking.com / Agoda / Traveloka links front and center */}
              {st.booking.length > 0 && (
                <section className="flex flex-col gap-2.5 rounded-2xl border border-border bg-card p-4">
                  <div className="flex flex-col gap-0.5">
                    <h3 className="font-mono text-[0.7rem] font-semibold tracking-[0.12em] uppercase text-muted-foreground">
                      {s.trip.bookOnline}
                    </h3>
                    <p className="text-xs text-muted-foreground">{s.bookHint}</p>
                  </div>
                  <BookingLinks links={st.booking} labels={s.book} hint={s.bookHint} />
                </section>
              )}

              {/* Price & Room split */}
              <section className="flex flex-col gap-2 rounded-2xl border border-border bg-card p-4">
                <div className="flex flex-wrap items-baseline justify-between gap-2">
                  <span className="font-mono text-base font-semibold tabular-nums text-foreground">
                    {range(st.price_per_night)}
                    <span className="ml-1 text-xs font-normal text-muted-foreground">{s.perNightUnit[st.unit_kind]}</span>
                  </span>
                  {st.price_estimated && (
                    <span className="rounded-md bg-ochre-soft px-1.5 py-0.5 font-mono text-[0.65rem] text-foreground">
                      {s.estimatedShort}
                    </span>
                  )}
                </div>
                {option && (
                  <p className="font-mono text-xs tabular-nums text-muted-foreground">
                    {roomOptionLabel(option, s)} · {range(option.per_person)}
                    {s.perPerson} · {t(s.total, { nights: Math.max(nights, 1), amount: range(option.total) })}
                  </p>
                )}
                <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
                  <Clock className="size-3.5" aria-hidden />
                  {t(s.checkInOut, { in: st.check_in, out: st.check_out })}
                </p>
              </section>

              {/* Address & Directions */}
              <section className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-4">
                {st.address && (
                  <div className="flex items-start justify-between gap-3">
                    <div className="flex min-w-0 items-start gap-2 text-sm text-foreground">
                      <MapPin className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
                      <div className="min-w-0">
                        <span className="block text-xs text-muted-foreground">{s.trip.address}</span>
                        <p className="leading-snug text-foreground">{st.address}</p>
                      </div>
                    </div>
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="h-9 shrink-0 rounded-lg px-2.5"
                      onClick={() => void copy(st.address, addressCopiedLabel)}
                    >
                      <Copy data-icon="inline-start" />
                      {copyLabel}
                    </Button>
                  </div>
                )}

                {st.maps_url && (
                  <Button asChild variant="outline" className="h-10 w-full rounded-xl font-semibold">
                    <a href={st.maps_url} target="_blank" rel="noopener noreferrer">
                      <Navigation data-icon="inline-start" className="text-primary" />
                      {s.trip.directions}
                    </a>
                  </Button>
                )}

                {(st.dial || st.zalo_url) && (
                  <div className="ticket-divider flex flex-wrap gap-2 pt-3">
                    {st.dial && (
                      <Button asChild variant="ghost" size="sm" className="h-9 rounded-lg">
                        <a href={`tel:${st.dial}`}>
                          <Phone data-icon="inline-start" />
                          {s.actions.call}
                        </a>
                      </Button>
                    )}
                    {st.zalo_url && (
                      <Button asChild variant="ghost" size="sm" className="h-9 rounded-lg">
                        <a href={st.zalo_url} target="_blank" rel="noopener noreferrer">
                          <MessageCircle data-icon="inline-start" />
                          {s.actions.zalo}
                        </a>
                      </Button>
                    )}
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      className="h-9 rounded-lg"
                      onClick={() => void copy(bookingText, s.actions.copied)}
                    >
                      <Copy data-icon="inline-start" />
                      {s.trip.copyMessage}
                    </Button>
                  </div>
                )}
              </section>

              <p className="text-xs text-muted-foreground">{s.estimated}</p>
            </div>

            <div className="flex flex-wrap items-center gap-2 border-t border-border bg-card px-5 py-3">
              {!chosen && onChoose && (
                <Button
                  type="button"
                  className="h-11 flex-1 rounded-xl font-semibold"
                  disabled={choosing}
                  onClick={() => {
                    onChoose(st.id);
                    onClose();
                  }}
                >
                  {s.trip.choose}
                </Button>
              )}
              <Button asChild variant={chosen ? "default" : "outline"} className="h-11 flex-1 rounded-xl font-semibold">
                <Link href={manageHref}>{chosen ? s.trip.manageStay : s.trip.seeAll}</Link>
              </Button>
            </div>
          </>
        )}
      </SheetContent>
    </Sheet>
  );
}
