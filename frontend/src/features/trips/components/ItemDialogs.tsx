"use client";

import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQuery } from "@tanstack/react-query";
import { z } from "zod";
import { MapPin, Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { CategoryIcon } from "@/features/places/components/CategoryIcon";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatDistance, formatNumber } from "@/lib/format";
import { fetchAlternatives } from "../api/trips-api";
import { formatClock, parseClock } from "../format";
import { tripKeys } from "../query-keys";
import type { TTripStrings } from "../strings";
import type { TItineraryItem } from "../types";

const clock = z.string().refine((v) => parseClock(v) !== null);

const editTimeSchema = z.object({
  start: clock,
  duration: z.number().int().min(5).max(16 * 60),
  shift: z.boolean(),
});
type TEditTimeValues = z.infer<typeof editTimeSchema>;

type EditTimeDialogProps = {
  item: TItineraryItem | null;
  onClose: () => void;
  onSave: (startMin: number, durationMin: number, shift: boolean) => void;
  strings: TTripStrings;
};

export function EditTimeDialog({ item, onClose, onSave, strings: s }: EditTimeDialogProps) {
  const form = useForm<TEditTimeValues>({
    resolver: zodResolver(editTimeSchema),
    defaultValues: { start: "09:00", duration: 60, shift: true },
  });
  useEffect(() => {
    if (item) form.reset({ start: formatClock(item.start_min), duration: item.end_min - item.start_min, shift: true });
  }, [item, form]);

  return (
    <Dialog open={item !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="rounded-2xl sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>{s.editTime.title}</DialogTitle>
        </DialogHeader>
        <form
          className="flex flex-col gap-4"
          onSubmit={form.handleSubmit((v) => {
            onSave(parseClock(v.start)!, v.duration, v.shift);
            onClose();
          })}
        >
          <div className="grid grid-cols-2 gap-3">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="edit-start">{s.editTime.start}</Label>
              <Input id="edit-start" type="time" {...form.register("start")} className="h-11 rounded-xl font-mono" />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="edit-duration">{s.editTime.duration}</Label>
              <Input
                id="edit-duration"
                type="number"
                min={5}
                step={5}
                {...form.register("duration", { valueAsNumber: true })}
                className="h-11 rounded-xl font-mono tabular-nums"
              />
            </div>
          </div>
          <label className="flex items-center justify-between gap-3 text-sm">
            {s.editTime.shift}
            <Controller
              control={form.control}
              name="shift"
              render={({ field }) => <Switch checked={field.value} onCheckedChange={field.onChange} />}
            />
          </label>
          <DialogFooter>
            <Button type="submit" className="h-11 rounded-xl px-5 font-semibold">
              {s.editTime.save}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

const customSchema = z
  .object({
    title: z.string().trim().min(1).max(200),
    start: clock,
    end: clock,
    note: z.string().max(500),
    cost: z.number().int().min(0).max(1_000_000_000).optional(),
  })
  .refine((v) => (parseClock(v.end) ?? 0) > (parseClock(v.start) ?? 0), { path: ["end"] });
type TCustomValues = z.infer<typeof customSchema>;

type CustomItemDialogProps = {
  open: boolean;
  defaultStart: number;
  onClose: () => void;
  onSave: (item: { title: string; startMin: number; endMin: number; note: string; costVnd: number | null }) => void;
  strings: TTripStrings;
};

export function CustomItemDialog({ open, defaultStart, onClose, onSave, strings: s }: CustomItemDialogProps) {
  const form = useForm<TCustomValues>({
    resolver: zodResolver(customSchema),
    defaultValues: { title: "", start: "15:00", end: "16:00", note: "" },
  });
  useEffect(() => {
    if (open) {
      form.reset({ title: "", start: formatClock(defaultStart), end: formatClock(Math.min(defaultStart + 60, 23 * 60 + 59)), note: "" });
    }
  }, [open, defaultStart, form]);
  const errors = form.formState.errors;

  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="rounded-2xl sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{s.custom.title}</DialogTitle>
        </DialogHeader>
        <form
          className="flex flex-col gap-4"
          onSubmit={form.handleSubmit((v) => {
            onSave({
              title: v.title.trim(),
              startMin: parseClock(v.start)!,
              endMin: parseClock(v.end)!,
              note: v.note.trim(),
              costVnd: v.cost !== undefined && !Number.isNaN(v.cost) ? v.cost : null,
            });
            onClose();
          })}
        >
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="custom-title">{s.custom.name}</Label>
            <Input
              id="custom-title"
              placeholder={s.custom.namePlaceholder}
              aria-invalid={Boolean(errors.title)}
              {...form.register("title")}
              className="h-11 rounded-xl"
            />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="custom-start">{s.custom.start}</Label>
              <Input id="custom-start" type="time" {...form.register("start")} className="h-11 rounded-xl font-mono" />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="custom-end">{s.custom.end}</Label>
              <Input
                id="custom-end"
                type="time"
                aria-invalid={Boolean(errors.end)}
                {...form.register("end")}
                className="h-11 rounded-xl font-mono"
              />
            </div>
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="custom-cost">{s.custom.costPerPerson}</Label>
            <Input
              id="custom-cost"
              type="number"
              min={0}
              step={1000}
              inputMode="numeric"
              {...form.register("cost", { setValueAs: (v) => (v === "" ? undefined : Number(v)) })}
              className="h-11 rounded-xl font-mono tabular-nums"
            />
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="custom-note">{s.custom.note}</Label>
            <Textarea id="custom-note" rows={2} {...form.register("note")} className="rounded-xl" />
          </div>
          <DialogFooter>
            <Button type="submit" className="h-11 rounded-xl px-5 font-semibold">
              {s.custom.save}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

type SwapDialogProps = {
  lang: TLocale;
  tripId: string;
  item: TItineraryItem | null;
  onClose: () => void;
  onChoose: (placeId: string) => void;
  strings: TTripStrings;
};

/** E2-S7 swap: three alternatives of the same kind, open in the slot, near the previous stop. */
export function SwapDialog({ lang, tripId, item, onClose, onChoose, strings: s }: SwapDialogProps) {
  const query = useQuery({
    queryKey: tripKeys.alternatives(tripId, item?.id ?? "", lang),
    queryFn: ({ signal }) => fetchAlternatives(tripId, item!.id, lang, signal),
    enabled: item !== null,
  });
  const suggestions = query.data?.items ?? [];

  return (
    <Dialog open={item !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="rounded-2xl sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{s.swap.title}</DialogTitle>
          <DialogDescription>{s.swap.hint}</DialogDescription>
        </DialogHeader>
        {query.isPending ? (
          <div className="flex flex-col gap-2" aria-hidden>
            {[0, 1, 2].map((i) => (
              <div key={i} className="h-16 animate-pulse rounded-xl bg-muted" />
            ))}
          </div>
        ) : suggestions.length === 0 ? (
          <p className="text-sm text-muted-foreground">{s.swap.empty}</p>
        ) : (
          <ul className="flex flex-col gap-2">
            {suggestions.map((p) => (
              <li key={p.id}>
                <button
                  type="button"
                  onClick={() => {
                    onChoose(p.id);
                    onClose();
                  }}
                  className="flex w-full items-start gap-3 rounded-xl border border-border bg-card p-3 text-left transition-colors hover:border-primary/40"
                >
                  <CategoryIcon category={p.category} className="mt-0.5 size-4 shrink-0 text-primary" />
                  <span className="min-w-0 flex-1">
                    <span className="block text-sm font-semibold text-foreground">{p.name}</span>
                    <span className="block text-xs text-muted-foreground">{p.note}</span>
                    <span className="mt-1 flex flex-wrap gap-x-3 font-mono text-xs tabular-nums text-muted-foreground">
                      {p.rating != null && (
                        <span className="inline-flex items-center gap-1">
                          <Star className="size-3 fill-ochre text-ochre" aria-hidden />
                          {formatNumber(lang, p.rating, 1)}
                          {p.rating_count != null && ` (${formatNumber(lang, p.rating_count)})`}
                        </span>
                      )}
                      {p.distance_m != null && (
                        <span className="inline-flex items-center gap-1">
                          <MapPin className="size-3" aria-hidden />
                          {t(s.swap.away, { distance: formatDistance(lang, p.distance_m) })}
                        </span>
                      )}
                    </span>
                  </span>
                  <span className="shrink-0 text-xs font-semibold text-primary">{s.swap.choose}</span>
                </button>
              </li>
            ))}
          </ul>
        )}
        {query.data && suggestions.some((p) => p.rating != null) && (
          <p className="text-xs text-muted-foreground">{t(s.attribution, { provider: "Google Maps" })}</p>
        )}
      </DialogContent>
    </Dialog>
  );
}
