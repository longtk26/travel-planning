"use client";

import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { parseClock } from "../format";
import type { TTripStrings } from "../strings";
import type { TTrip, TUpdateTripInput } from "../types";

const settingsSchema = z
  .object({
    startDate: z.string().regex(/^\d{4}-\d{2}-\d{2}$/),
    partySize: z.number().int().min(1).max(30),
    budgetLevel: z.enum(["budget", "mid", "premium"]),
    pace: z.enum(["relaxed", "balanced", "packed"]),
    originCity: z.enum(["hcm", "hanoi", "other"]),
    arriveTime: z.string().refine((v) => parseClock(v) !== null),
    departTime: z.string().refine((v) => parseClock(v) !== null),
  });
type TSettingsValues = z.infer<typeof settingsSchema>;

type TripSettingsDialogProps = {
  trip: TTrip;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSave: (input: Omit<TUpdateTripInput, "lang">) => void;
  strings: TTripStrings;
};

function fromTrip(trip: TTrip): TSettingsValues {
  return {
    startDate: trip.start_date,
    partySize: trip.party_size,
    budgetLevel: trip.budget_level,
    pace: trip.pace,
    originCity: trip.origin_city,
    arriveTime: trip.arrive_time,
    departTime: trip.depart_time,
  };
}

/** Trip settings that can change after creation; costs and checks follow (the duration is fixed). */
export function TripSettingsDialog({ trip, open, onOpenChange, onSave, strings: s }: TripSettingsDialogProps) {
  const form = useForm<TSettingsValues>({ resolver: zodResolver(settingsSchema), defaultValues: fromTrip(trip) });
  useEffect(() => {
    if (open) form.reset(fromTrip(trip));
  }, [open, trip, form]);
  const p = s.plan;

  function selectField<TName extends "budgetLevel" | "pace" | "originCity">(name: TName, label: string, options: Record<string, string>) {
    return (
      <div className="flex flex-col gap-1.5">
        <Label>{label}</Label>
        <Controller
          control={form.control}
          name={name}
          render={({ field }) => (
            <Select value={field.value} onValueChange={field.onChange}>
              <SelectTrigger className="h-11 w-full rounded-xl">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {Object.entries(options).map(([value, text]) => (
                  <SelectItem key={value} value={value}>
                    {text}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
        />
      </div>
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="rounded-2xl sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{s.settings.title}</DialogTitle>
          <DialogDescription>{s.settings.hint}</DialogDescription>
        </DialogHeader>
        <form
          className="grid gap-4 sm:grid-cols-2"
          onSubmit={form.handleSubmit((v) => {
            const changed: Omit<TUpdateTripInput, "lang"> = {};
            if (v.startDate !== trip.start_date) changed.start_date = v.startDate;
            if (v.partySize !== trip.party_size) changed.party_size = v.partySize;
            if (v.budgetLevel !== trip.budget_level) changed.budget_level = v.budgetLevel;
            if (v.pace !== trip.pace) changed.pace = v.pace;
            if (v.originCity !== trip.origin_city) changed.origin_city = v.originCity;
            if (v.arriveTime !== trip.arrive_time) changed.arrive_time = v.arriveTime;
            if (v.departTime !== trip.depart_time) changed.depart_time = v.departTime;
            if (Object.keys(changed).length > 0) onSave(changed);
            onOpenChange(false);
          })}
        >
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="settings-date">{p.startDate}</Label>
            <Input id="settings-date" type="date" {...form.register("startDate")} className="h-11 rounded-xl font-mono" />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="settings-party">{p.partySize}</Label>
            <Input
              id="settings-party"
              type="number"
              min={1}
              max={30}
              {...form.register("partySize", { valueAsNumber: true })}
              className="h-11 rounded-xl font-mono tabular-nums"
            />
          </div>
          {selectField("budgetLevel", p.budget, p.budgets)}
          {selectField("pace", p.pace, p.paces)}
          {selectField("originCity", p.origin, p.origins)}
          <div className="grid grid-cols-2 gap-3 sm:col-span-2">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="settings-arrive">{p.arriveTime}</Label>
              <Input id="settings-arrive" type="time" {...form.register("arriveTime")} className="h-11 rounded-xl font-mono" />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="settings-depart">{p.departTime}</Label>
              <Input id="settings-depart" type="time" {...form.register("departTime")} className="h-11 rounded-xl font-mono" />
            </div>
          </div>
          <DialogFooter className="sm:col-span-2">
            <Button type="submit" className="h-11 rounded-xl px-5 font-semibold">
              {s.settings.save}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
