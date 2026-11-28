"use client";

import { Input } from "@/components/ui/input";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { formatDate } from "@/features/trips/format";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { departureDate, dayOffsetLabel } from "../format";
import type { TTransportStrings } from "../strings";
import type { TDeparture, TIntercityOption } from "../types";

const stampClass =
  "h-9 rounded-lg border-border bg-card px-2.5 font-mono text-xs tabular-nums data-[state=on]:border-foreground data-[state=on]:bg-foreground data-[state=on]:text-background";

function arrival(time: string, duration: number): { time: string; offset: number } {
  const [h, m] = time.split(":").map(Number);
  const total = h * 60 + m + duration;
  const mins = total % 1440;
  return { time: `${String(Math.floor(mins / 60)).padStart(2, "0")}:${String(mins % 60).padStart(2, "0")}`, offset: Math.floor(total / 1440) };
}

type DeparturePickerProps = {
  option: TIntercityOption;
  direction: "outbound" | "return";
  value: string | null; // selected departure on this route
  onChange: (time: string | null) => void;
  /** Trip day the route serves: day 1 for the outbound, the last day for the return. */
  tripDate: string;
  lang: TLocale;
  strings: TTransportStrings;
};

/** Pick a typical departure (or the traveller's own time) on one route and see when it arrives. */
export function DeparturePicker({ option, direction, value, onChange, tripDate, lang, strings: s }: DeparturePickerProps) {
  const list: TDeparture[] = direction === "outbound" ? option.departures_out : option.departures_back;
  const typical = list.some((d) => d.time === value);
  const result = value ? arrival(value, option.duration_min) : null;

  return (
    <div className="flex flex-col gap-2.5 rounded-xl bg-muted/50 p-3">
      <span className="font-mono text-[0.68rem] font-medium tracking-[0.1em] uppercase text-muted-foreground">{s.trip.departureTime}</span>
      <div className="flex flex-wrap items-center gap-2">
        <ToggleGroup
          type="single"
          variant="outline"
          value={typical ? (value ?? "") : ""}
          onValueChange={(v) => onChange(v || null)}
          className="flex flex-wrap justify-start"
        >
          {list.map((d) => (
            <ToggleGroupItem key={d.time} value={d.time} className={stampClass}>
              {d.time}
              {direction === "outbound" && d.day_offset > 0 && <span className="text-monsoon">↺</span>}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        <label className="flex items-center gap-1.5 text-xs text-muted-foreground">
          {s.trip.ownTime}
          <Input
            type="time"
            value={value && !typical ? value : ""}
            onChange={(e) => onChange(e.target.value || null)}
            className="h-9 w-28 rounded-lg bg-card font-mono text-xs tabular-nums"
          />
        </label>
      </div>
      {result && value && (
        <p className="font-mono text-xs tabular-nums text-foreground">
          {direction === "outbound" && result.offset > 0
            ? t(result.offset === 1 ? s.trip.leavesDayBefore : s.trip.leavesDaysBefore, {
                date: formatDate(lang, departureDate(tripDate, result.offset)),
              })
            : formatDate(lang, tripDate)}{" "}
          {value} →{" "}
          {t(result.offset > 0 && direction === "return" ? s.trip.arrivesNextDay : s.trip.arrives, { time: result.time })}
          {direction === "return" && result.offset > 1 && ` ${dayOffsetLabel(s, result.offset)}`}
        </p>
      )}
    </div>
  );
}
