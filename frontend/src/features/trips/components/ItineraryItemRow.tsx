"use client";

import { useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import {
  ArrowDown,
  ArrowRightLeft,
  ArrowUp,
  BedDouble,
  Bus,
  Clock,
  ExternalLink,
  GripVertical,
  Hourglass,
  Lock,
  LockOpen,
  MoreHorizontal,
  MoveRight,
  NotebookPen,
  Star,
  Trash2,
  TriangleAlert,
  UtensilsCrossed,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { CategoryIcon } from "@/features/places/components/CategoryIcon";
import { t } from "@/i18n/translate";
import { formatDuration, formatNumber, formatVndShort } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { TLocale } from "@/i18n/config";
import Link from "next/link";
import { StayPicks } from "@/features/stays/components/StayPicks";
import type { TStay } from "@/features/stays/types";
import { TransportIcon } from "@/features/transport/components/TransportIcon";
import { formatClock } from "../format";
import { itemTitle, violationMessage, type TTripStrings } from "../strings";
import type { TItineraryItem, TViolation } from "../types";

export type TItemActions = {
  toggleLock: () => void;
  editTime: () => void;
  swap: () => void;
  remove: () => void;
  moveTo: (day: number) => void;
  moveUp?: () => void;
  moveDown?: () => void;
};

type ItineraryItemRowProps = {
  lang: TLocale;
  item: TItineraryItem;
  dayCount: number;
  dayIndex: number;
  destinationName: string;
  violations: TViolation[];
  actions: TItemActions;
  disabled: boolean;
  /** Link to the trip's transport page, shown on arrival/departure items without a chosen transport. */
  transportHref?: string;
  /** The stay block (Epic 4): link to the stay page, and the top picks to choose from on check-in. */
  stay?: TStayBlock;
  strings: TTripStrings;
};

export type TStayBlock = { href: string; top: TStay[]; choose: (stayId: string) => void; choosing: boolean };

/** Arrival / departure with the chosen intercity transport and the transfer (E3-S1/S5). */
function TransportDetails({ item, href, strings: s }: { item: TItineraryItem; href?: string; strings: TTripStrings }) {
  const tr = item.transport;
  const ts = s.transport;
  if (!tr) {
    return href ? (
      <Link href={href} className="text-xs font-semibold text-primary hover:text-primary/80">
        {ts.item.choose} →
      </Link>
    ) : (
      <p className="text-xs text-muted-foreground">{s.items.transportTbd}</p>
    );
  }
  const arrive = item.kind === "arrive";
  const head = [tr.title || ts.modes[tr.mode], tr.providers.slice(0, 2).join(", ")].filter(Boolean).join(" · ");
  const when = arrive
    ? `${t(tr.day_offset > 0 ? ts.item.departsDayBefore : ts.item.departs, { time: tr.depart_time })}, ${t(ts.item.arrives, { time: tr.arrive_time })}`
    : t(ts.item.departs, { time: tr.depart_time });
  const transfer =
    tr.transfer && tr.point
      ? t(arrive ? ts.item.transfer : ts.item.transferBack, {
          point: tr.point.name,
          mode: ts.transferModes[tr.transfer.mode].toLowerCase(),
          duration: formatDuration(s.units, tr.transfer.minutes),
          lead: formatDuration(s.units, tr.boarding_lead_min),
        })
      : null;
  return (
    <div className="mt-0.5 flex flex-col gap-0.5 text-xs leading-relaxed text-muted-foreground">
      <span className="flex items-start gap-1.5 font-medium text-foreground">
        <TransportIcon mode={tr.mode} className="mt-0.5 size-3.5 shrink-0" />
        {head}
      </span>
      <span className="font-mono tabular-nums">{when}</span>
      {transfer && <span>{transfer}</span>}
      {href && (
        <Link href={href} className="w-fit font-semibold text-primary hover:text-primary/80">
          {ts.trip.summaryChange}
        </Link>
      )}
    </div>
  );
}

function ItemIcon({ item }: { item: TItineraryItem }) {
  const className = "size-4 text-primary";
  if (item.type === "activity" && item.place) return <CategoryIcon category={item.place.category} className={className} />;
  if (item.type === "meal") return <UtensilsCrossed className={className} aria-hidden />;
  if (item.type === "transport") return <Bus className="size-4 text-monsoon" aria-hidden />;
  if (item.type === "accommodation") return <BedDouble className="size-4 text-pine" aria-hidden />;
  if (item.type === "free_time") return <Hourglass className={className} aria-hidden />;
  return <NotebookPen className={className} aria-hidden />;
}

function costLabel(item: TItineraryItem): string | null {
  const { min, max } = item.cost.per_person;
  if (max === 0) return null;
  return min === max ? formatVndShort(min) : `${formatVndShort(min)}–${formatVndShort(max)}`;
}

export function ItineraryItemRow({
  lang,
  item,
  dayCount,
  dayIndex,
  destinationName,
  violations,
  actions,
  disabled,
  transportHref,
  stay,
  strings: s,
}: ItineraryItemRowProps) {
  const isSystem = item.type === "transport";
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: item.id,
    disabled: disabled || isSystem,
  });
  const style = { transform: CSS.Transform.toString(transform), transition };
  const title = itemTitle(item, s, destinationName);
  const cost = costLabel(item);
  const canSwap = (item.type === "activity" || item.type === "meal") && Boolean(item.place);
  const hasError = violations.some((v) => v.severity === "error");
  const subtitle =
    item.type === "accommodation" && !item.stay && !stay
      ? s.items.stayTbd
      : item.place && !item.place.available
          ? s.items.unavailable
          : null;

  return (
    <li
      ref={setNodeRef}
      style={style}
      id={`item-${item.id}`}
      className={cn("relative grid grid-cols-[3.25rem_minmax(0,1fr)] gap-3 sm:grid-cols-[4rem_minmax(0,1fr)]", isDragging && "z-10 opacity-80")}
    >
      <div className="flex flex-col items-end pt-3.5 font-mono text-xs tabular-nums">
        <span className="font-semibold text-foreground">{formatClock(item.start_min)}</span>
        <span className="text-muted-foreground">{formatClock(item.end_min)}</span>
      </div>

      <div
        className={cn(
          "group flex flex-col gap-2 rounded-2xl border bg-card p-3.5 sm:p-4",
          hasError ? "border-destructive/40" : violations.length ? "border-ochre/50" : "border-border",
          isSystem && "border-dashed bg-card/60",
        )}
      >
        <div className="flex items-start gap-2.5">
          <span className="mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-lg bg-muted" aria-hidden>
            <ItemIcon item={item} />
          </span>
          <div className="min-w-0 flex-1">
            <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm leading-snug font-semibold text-foreground sm:text-base">
              <span className="min-w-0 break-words">{title}</span>
              {item.locked && (
                <span className="inline-flex items-center gap-1 rounded-md bg-secondary px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-secondary-foreground">
                  <Lock className="size-3" aria-hidden />
                  {s.locked}
                </span>
              )}
            </p>
            {subtitle && <p className="text-xs text-muted-foreground">{subtitle}</p>}
            {isSystem && <TransportDetails item={item} href={transportHref} strings={s} />}
            {item.type === "accommodation" && item.stay && (
              <p className="mt-0.5 flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
                <span className="font-medium text-foreground">{item.stay.name}</span>
                {item.stay.area && <span>{item.stay.area.name}</span>}
                {stay && (
                  <Link href={stay.href} className="font-semibold text-primary hover:text-primary/80">
                    {s.stay.trip.change}
                  </Link>
                )}
              </p>
            )}
            {item.type === "accommodation" && !item.stay && stay && item.kind === "check_in" && stay.top.length > 0 && (
              <StayPicks stays={stay.top} lang={lang} href={stay.href} disabled={stay.choosing || disabled} onChoose={stay.choose} strings={s.stay} />
            )}
            {item.type === "accommodation" && !item.stay && stay && (item.kind !== "check_in" || stay.top.length === 0) && (
              <Link href={stay.href} className="text-xs font-semibold text-primary hover:text-primary/80">
                {s.stay.trip.summaryChoose} →
              </Link>
            )}
            {item.note && <p className="mt-1 text-sm leading-relaxed text-muted-foreground">{item.note}</p>}
          </div>

          {!isSystem && (
            <div className="flex shrink-0 items-center gap-0.5">
              <button
                type="button"
                {...attributes}
                {...listeners}
                disabled={disabled}
                aria-label={s.actions.dragHandle}
                className="hidden size-8 cursor-grab touch-none items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none active:cursor-grabbing sm:inline-flex"
              >
                <GripVertical className="size-4" />
              </button>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" size="icon" className="size-8 rounded-lg" disabled={disabled} aria-label={s.actions.more}>
                    <MoreHorizontal />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="w-56">
                  <DropdownMenuItem onSelect={actions.toggleLock}>
                    {item.locked ? <LockOpen /> : <Lock />}
                    {item.locked ? s.actions.unlock : s.actions.lock}
                  </DropdownMenuItem>
                  <DropdownMenuItem onSelect={actions.editTime}>
                    <Clock />
                    {s.actions.editTime}
                  </DropdownMenuItem>
                  {canSwap && (
                    <DropdownMenuItem onSelect={actions.swap}>
                      <ArrowRightLeft />
                      {s.actions.swap}
                    </DropdownMenuItem>
                  )}
                  {actions.moveUp && (
                    <DropdownMenuItem onSelect={actions.moveUp}>
                      <ArrowUp />
                      {s.actions.moveUp}
                    </DropdownMenuItem>
                  )}
                  {actions.moveDown && (
                    <DropdownMenuItem onSelect={actions.moveDown}>
                      <ArrowDown />
                      {s.actions.moveDown}
                    </DropdownMenuItem>
                  )}
                  {item.type !== "accommodation" &&
                    Array.from({ length: dayCount }, (_, d) => d)
                      .filter((d) => d !== dayIndex)
                      .map((d) => (
                        <DropdownMenuItem key={d} onSelect={() => actions.moveTo(d)}>
                          <MoveRight />
                          {t(s.actions.moveTo, { n: d + 1 })}
                        </DropdownMenuItem>
                      ))}
                  <DropdownMenuSeparator />
                  <DropdownMenuItem variant="destructive" onSelect={actions.remove}>
                    <Trash2 />
                    {s.actions.remove}
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          )}
        </div>

        {(cost || item.place?.rating || item.navigate_url) && (
          <div className="ticket-divider flex flex-wrap items-center gap-x-4 gap-y-1.5 pt-2 font-mono text-xs tabular-nums text-muted-foreground">
            <span className="inline-flex items-center gap-1">
              <Clock className="size-3.5" aria-hidden />
              {formatDuration(s.units, item.end_min - item.start_min)}
            </span>
            {cost && <span>{cost}{s.perPerson}</span>}
            {item.place?.rating != null && (
              <span className="inline-flex items-center gap-1">
                <Star className="size-3.5 fill-ochre text-ochre" aria-hidden />
                {formatNumber(lang, item.place.rating, 1)}
                {item.place.rating_count != null && ` (${formatNumber(lang, item.place.rating_count)})`}
              </span>
            )}
            {item.navigate_url && (
              <a
                href={item.navigate_url}
                target="_blank"
                rel="noopener noreferrer"
                className="ml-auto inline-flex items-center gap-1 font-sans font-semibold text-primary hover:text-primary/80"
              >
                <ExternalLink className="size-3.5" aria-hidden />
                {s.actions.navigate}
              </a>
            )}
          </div>
        )}

        {violations.length > 0 && (
          <ul className="flex flex-col gap-1">
            {violations.map((v, i) => (
              <li
                key={`${v.code}-${i}`}
                className={cn(
                  "flex items-start gap-1.5 rounded-lg px-2 py-1.5 text-xs font-medium",
                  v.severity === "error" ? "bg-destructive/8 text-destructive" : "bg-ochre-soft text-foreground",
                )}
              >
                <TriangleAlert className="mt-px size-3.5 shrink-0" aria-hidden />
                {violationMessage(v, s)}
              </li>
            ))}
          </ul>
        )}
      </div>
    </li>
  );
}
