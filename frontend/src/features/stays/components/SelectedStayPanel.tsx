"use client";

import { useState } from "react";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Button } from "@/components/ui/button";
import { formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";
import { roomOptionLabel } from "../format";
import type { TStayStrings } from "../strings";
import type { TRoomOptionCode, TSaveStay, TStay } from "../types";

type SelectedStayPanelProps = {
  stay: TStay;
  initial: { room_option: string; booked: boolean; actual_total_vnd: number | null };
  saving: boolean;
  onSave: (body: Omit<TSaveStay, "lang">) => void;
  strings: TStayStrings;
};

/** The chosen stay's room split (E4-S3) and "booked" with the price paid (E4-S4). */
export function SelectedStayPanel({ stay, initial, saving, onSave, strings: s }: SelectedStayPanelProps) {
  const recommended = stay.room_options.find((o) => o.recommended)?.code ?? "";
  const [option, setOption] = useState<string>(initial.room_option || recommended);
  const [booked, setBooked] = useState(initial.booked);
  const [actual, setActual] = useState(initial.actual_total_vnd ? String(initial.actual_total_vnd) : "");
  const actualValue = Number(actual.replace(/\D/g, ""));

  function save() {
    onSave({
      accommodation_id: stay.id,
      room_option: (option === recommended && !initial.room_option ? "" : option) as TRoomOptionCode | "",
      booked,
      actual_total_vnd: booked && actualValue > 0 ? actualValue : null,
    });
  }

  return (
    <div className="flex flex-col gap-4 rounded-xl bg-muted/50 p-3">
      <fieldset className="flex flex-col gap-2">
        <legend className="mb-1 font-mono text-[0.68rem] font-medium tracking-[0.1em] uppercase text-muted-foreground">{s.trip.roomSplit}</legend>
        {stay.room_options.map((o) => (
          <label
            key={o.code}
            className={cn(
              "flex cursor-pointer items-center justify-between gap-3 rounded-lg border bg-card px-3 py-2 text-sm",
              option === o.code ? "border-foreground" : "border-border",
            )}
          >
            <span className="flex items-center gap-2">
              <input type="radio" name="room-option" value={o.code} checked={option === o.code} onChange={() => setOption(o.code)} className="accent-primary" />
              {roomOptionLabel(o, s)}
            </span>
            <span className="font-mono text-xs tabular-nums text-muted-foreground">
              {formatVnd(o.per_person.min)}–{formatVnd(o.per_person.max)}
              {s.perPerson}
            </span>
          </label>
        ))}
      </fieldset>
      <div className="flex flex-col gap-2">
        <label className="flex items-center gap-2 text-sm font-medium text-foreground">
          <Switch checked={booked} onCheckedChange={setBooked} />
          {s.trip.booked}
        </label>
        {booked && (
          <div className="flex flex-col gap-1">
            <Label htmlFor="actual-price" className="text-xs text-muted-foreground">
              {s.trip.actualPrice}
            </Label>
            <Input
              id="actual-price"
              inputMode="numeric"
              value={actual}
              onChange={(e) => setActual(e.target.value)}
              placeholder="1.200.000"
              className="h-10 w-48 rounded-lg bg-card font-mono tabular-nums"
            />
            <span className="text-xs text-muted-foreground">{s.trip.bookedHint}</span>
          </div>
        )}
      </div>
      <Button className="h-10 w-fit rounded-xl px-5 font-semibold" onClick={save} disabled={saving}>
        {saving ? s.trip.saving : s.trip.save}
      </Button>
    </div>
  );
}
