"use client";

import type { ReactNode } from "react";
import { Clock, Copy, MapPin, MessageCircle, Phone, Sparkles, Star } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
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

type StayCardProps = {
  stay: TStay;
  lang: TLocale;
  strings: TStayStrings;
  /** Vietnamese strings, to offer English readers a Vietnamese booking request. */
  stringsVi?: TStayStrings;
  nights: number;
  message: TStayMessageContext;
  selected?: boolean;
  /** The room split the traveller picked (trip page); the recommended one otherwise. */
  optionCode?: string;
  action?: ReactNode;
  children?: ReactNode;
};

async function copy(text: string, s: TStayStrings) {
  try {
    await navigator.clipboard.writeText(text);
    toast.success(s.actions.copied);
  } catch {
    toast.error(s.actions.copyFailed);
  }
}

const linkClass = "h-9 rounded-lg px-3 text-sm";

/** A place to stay (E4-S2): rating, estimated price, room split for the group (E4-S3) and how to book (E4-S4). */
export function StayCard({ stay: st, lang, strings: s, stringsVi, nights, message, selected = false, optionCode, action, children }: StayCardProps) {
  const option = st.room_options.find((o) => o.code === optionCode) ?? st.room_options.find((o) => o.recommended);
  const text = stayMessage(s, option, message);
  const textVi = stringsVi && lang === "en" ? stayMessage(stringsVi, option, message) : undefined;
  return (
    <article className={cn("flex flex-col gap-3 rounded-2xl border bg-card p-4", selected ? "border-foreground shadow-2xs" : "border-border")}>
      <header className="flex items-start gap-3">
        <span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-pine-soft" aria-hidden>
          <StayTypeIcon type={st.type} className="size-5" />
        </span>
        <div className="min-w-0 flex-1">
          <h3 className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm leading-snug font-semibold text-foreground sm:text-base">
            <span className="break-words">{st.name}</span>
            {st.recommended && (
              <span className="inline-flex items-center gap-1 rounded-md bg-secondary px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-secondary-foreground">
                <Sparkles className="size-3" aria-hidden />
                {s.recommended}
              </span>
            )}
          </h3>
          <p className="flex flex-wrap items-center gap-x-3 gap-y-0.5 text-xs text-muted-foreground">
            <span>{s.types[st.type]}</span>
            {st.area && (
              <span className="inline-flex items-center gap-1">
                <MapPin className="size-3" aria-hidden />
                {st.area.name}
              </span>
            )}
            {st.rating != null && (
              <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                <Star className="size-3.5 fill-ochre text-ochre" aria-hidden />
                {formatNumber(lang, st.rating, 1)}
                {st.rating_count != null && ` · ${t(s.reviews, { count: formatNumber(lang, st.rating_count) })}`}
              </span>
            )}
          </p>
        </div>
        {action && <div className="shrink-0">{action}</div>}
      </header>

      {st.reasons.length > 0 && (
        <ul className="flex flex-wrap gap-1.5 text-[0.7rem]">
          {st.reasons.map((r) => (
            <li key={r} className="rounded-md bg-pine-soft px-1.5 py-0.5 font-medium text-pine-foreground">
              {(s.reasons as Record<string, string>)[r] ?? r}
            </li>
          ))}
        </ul>
      )}

      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <span className="font-mono text-sm font-semibold tabular-nums text-foreground">
          {range(st.price_per_night)}
          <span className="ml-1 text-xs font-normal text-muted-foreground">{s.perNightUnit[st.unit_kind]}</span>
        </span>
        {st.price_estimated && (
          <span className="rounded-md bg-ochre-soft px-1.5 py-0.5 font-mono text-[0.65rem] text-foreground" title={s.estimated}>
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

      <p className="flex items-center gap-1 text-xs text-muted-foreground">
        <Clock className="size-3.5 shrink-0" aria-hidden />
        {t(s.checkInOut, { in: st.check_in, out: st.check_out })}
      </p>

      {st.address && (
        <p className="flex items-start gap-1.5 text-xs leading-relaxed text-muted-foreground">
          <MapPin className="mt-0.5 size-3.5 shrink-0 text-primary/80" aria-hidden />
          <span>{st.address}</span>
        </p>
      )}

      {children}

      <div className="ticket-divider flex flex-col gap-2.5 pt-3">
        {st.booking.length > 0 && (
          <div className="flex flex-col gap-1.5">
            <span className="font-mono text-[0.68rem] font-medium tracking-[0.08em] uppercase text-muted-foreground">
              {s.trip.bookOnline}
            </span>
            <BookingLinks links={st.booking} labels={s.book} hint={s.bookHint} />
          </div>
        )}
        <div className="flex flex-wrap gap-1.5">
          {st.dial && (
            <Button asChild variant="ghost" className={linkClass}>
              <a href={`tel:${st.dial}`}>
                <Phone data-icon="inline-start" />
                {s.actions.call}
                <span className="font-mono text-xs tabular-nums text-muted-foreground">{st.phone}</span>
              </a>
            </Button>
          )}
          {st.zalo_url && (
            <Button asChild variant="ghost" className={linkClass}>
              <a href={st.zalo_url} target="_blank" rel="noopener noreferrer">
                <MessageCircle data-icon="inline-start" />
                {s.actions.zalo}
              </a>
            </Button>
          )}
          {(st.dial || st.zalo_url) && (
            <Button variant="ghost" className={linkClass} onClick={() => void copy(text, s)}>
              <Copy data-icon="inline-start" />
              {s.actions.copy}
            </Button>
          )}
          {textVi && (st.dial || st.zalo_url) && (
            <Button variant="ghost" className={linkClass} onClick={() => void copy(textVi, s)}>
              <Copy data-icon="inline-start" />
              {s.actions.copyVi}
            </Button>
          )}
          {st.maps_url && (
            <Button asChild variant="ghost" className={linkClass}>
              <a href={st.maps_url} target="_blank" rel="noopener noreferrer">
                <MapPin data-icon="inline-start" />
                {s.photosOnMaps}
              </a>
            </Button>
          )}
        </div>
      </div>
    </article>
  );
}
