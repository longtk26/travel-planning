import { addDays, formatDate } from "@/features/trips/format";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatVnd } from "@/lib/format";
import type { TTransportStrings } from "./strings";
import type { TPriceRange, TProvider, TRentalContext, TRentalType } from "./types";

/** "250.000 ₫ – 350.000 ₫", a single amount when both ends match, "Free" for zero. */
export function formatRange(min: number, max: number, free?: string): string {
  if (max === 0 && free) return free;
  return min === max ? formatVnd(min) : `${formatVnd(min)} – ${formatVnd(max)}`;
}

export function formatPriceRange(r: TPriceRange, free?: string): string {
  return formatRange(r.min, r.max, free);
}

/** Date the outbound leaves the origin: the trip start minus the nights spent travelling. */
export function departureDate(startIso: string, dayOffset: number): string {
  return addDays(startIso, -dayOffset);
}

export function dayOffsetLabel(s: TTransportStrings, offset: number): string {
  if (offset <= 0) return "";
  return offset === 1 ? s.nextDay : t(s.plusDays, { n: offset });
}

/** dd/MM, the format Vietnamese shops expect in a message. */
function shortDate(iso: string): string {
  const [, m, d] = iso.split("-");
  return `${d}/${m}`;
}

/**
 * Pre-filled rental request (E3-S3), e.g. "Hi, I'd like to rent 2 scooters in Đà Lạt from 14/12 to 15/12 for 4 people…".
 * `s` decides the language; foreign travellers can also copy the Vietnamese version.
 */
export function rentalMessage(s: TTransportStrings, type: TRentalType, ctx: TRentalContext): string {
  const vehicles = t(s.message.vehicles[type], {
    count: ctx.motorbikes ?? 1,
    vehicle: s.vehicles[ctx.carVehicle ?? "car_7"],
  });
  if (ctx.from && ctx.to && ctx.people) {
    return t(s.message.rent, {
      vehicles,
      destination: ctx.destination,
      from: shortDate(ctx.from),
      to: shortDate(ctx.to),
      people: ctx.people,
    });
  }
  return t(s.message.rentGeneric, { vehicles, destination: ctx.destination });
}

export function rentalType(p: TProvider): TRentalType | null {
  return p.type === "motorbike_rental" || p.type === "car_with_driver" || p.type === "car_rental" ? p.type : null;
}

export function verifiedLabel(s: TTransportStrings, lang: TLocale, verifiedAt: string | null): string {
  return verifiedAt ? t(s.verifiedOn, { date: formatDate(lang, verifiedAt) }) : s.needsReview;
}
