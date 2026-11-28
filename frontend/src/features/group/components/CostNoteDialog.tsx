"use client";

import type { ReactNode } from "react";
import { Controller } from "react-hook-form";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectGroup, SelectItem, SelectLabel, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";
import { useCostForm } from "../hooks/use-cost-form";
import type { TCostStrings } from "../strings";
import { costCategories, type TCostNote, type TCostNoteInput, type TCosts } from "../types";

const stampClass =
  "h-9 rounded-lg border-border bg-card px-3 text-sm font-medium data-[state=on]:border-foreground data-[state=on]:bg-foreground data-[state=on]:text-background";

type CostNoteDialogProps = {
  open: boolean;
  note: TCostNote | null;
  costs: TCosts;
  lang: TLocale;
  saving: boolean;
  onClose: () => void;
  onSave: (body: TCostNoteInput) => void;
  strings: TCostStrings;
};

function Field({ label, htmlFor, children }: { label: string; htmlFor?: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={htmlFor}>{label}</Label>
      {children}
    </div>
  );
}

/** E5-S8: note a cost at a place of the trip (or elsewhere), split equally or by exact amounts. */
export function CostNoteDialog({ open, note, costs, lang, saving, onClose, onSave, strings: s }: CostNoteDialogProps) {
  const { form, values, assigned, toBody } = useCostForm(costs, note, open);
  const members = costs.members.filter((m) => m.status === "joined");
  const allIds = members.map((m) => m.id);
  const days = [...new Set(costs.places.map((p) => p.day_index))];
  const amount = values.amount || 0;
  const perHead = values.participants?.length ? Math.floor(amount / values.participants.length) : 0;
  const errors = form.formState.errors;

  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="flex max-h-[90dvh] flex-col gap-0 overflow-hidden rounded-2xl p-0 sm:max-w-lg">
        <DialogHeader className="border-b border-border px-5 pt-5 pb-3 pr-12">
          <DialogTitle>{note ? s.edit : s.add}</DialogTitle>
        </DialogHeader>
        <form onSubmit={form.handleSubmit((v) => onSave(toBody(v, lang)))} className="flex min-h-0 flex-1 flex-col">
          <div className="flex min-h-0 flex-col gap-4 overflow-y-auto overscroll-contain px-5 py-4">
            <Field label={s.where}>
              <Controller
                control={form.control}
                name="where"
                render={({ field }) => (
                  <ToggleGroup
                    type="single"
                    variant="outline"
                    value={field.value}
                    onValueChange={(v) => {
                      if (!v) return;
                      field.onChange(v);
                      // Back to an equal split with nobody ticked: start from everyone again.
                      if (v === "equal" && !form.getValues("participants")?.length) form.setValue("participants", allIds);
                    }}
                    className="justify-start"
                  >
                    {costs.places.length > 0 && (
                      <ToggleGroupItem value="place" className={stampClass}>
                        {s.wherePlace}
                      </ToggleGroupItem>
                    )}
                    <ToggleGroupItem value="other" className={stampClass}>
                      {s.whereOther}
                    </ToggleGroupItem>
                  </ToggleGroup>
                )}
              />
              {values.where === "place" && (
                <Controller
                  control={form.control}
                  name="placeKey"
                  render={({ field }) => (
                    <Select value={field.value} onValueChange={field.onChange}>
                      <SelectTrigger className={cn("w-full rounded-xl data-[size=default]:h-11", errors.placeKey && "border-destructive")}>
                        <SelectValue placeholder={s.chooseplace} />
                      </SelectTrigger>
                      <SelectContent>
                        {days.map((d) => (
                          <SelectGroup key={d}>
                            <SelectLabel>{t(s.day, { n: d + 1 })}</SelectLabel>
                            {costs.places
                              .filter((p) => p.day_index === d)
                              .map((p) => (
                                <SelectItem key={`${d}|${p.place_id}`} value={`${d}|${p.place_id}`}>
                                  {p.name}
                                </SelectItem>
                              ))}
                          </SelectGroup>
                        ))}
                      </SelectContent>
                    </Select>
                  )}
                />
              )}
            </Field>

            <Field label={s.titleLabel} htmlFor="cost-title">
              <Input
                id="cost-title"
                placeholder={s.titlePlaceholder}
                className={cn("h-11 rounded-xl", errors.title && "border-destructive")}
                {...form.register("title")}
              />
            </Field>

            <div className="grid grid-cols-2 gap-3">
              <Field label={s.amount} htmlFor="cost-amount">
                <Input
                  id="cost-amount"
                  inputMode="numeric"
                  placeholder="150000"
                  className={cn("h-11 rounded-xl font-mono tabular-nums", errors.amount && "border-destructive")}
                  {...form.register("amount", { setValueAs: (v: string) => Number(String(v).replace(/\D/g, "")) })}
                />
              </Field>
              <Field label={s.date} htmlFor="cost-date">
                <Input id="cost-date" type="date" className="h-11 rounded-xl font-mono" {...form.register("spentOn")} />
              </Field>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <Field label={s.category}>
                <Controller
                  control={form.control}
                  name="category"
                  render={({ field }) => (
                    <Select value={field.value} onValueChange={field.onChange}>
                      <SelectTrigger className="w-full rounded-xl data-[size=default]:h-11">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {costCategories.map((c) => (
                          <SelectItem key={c} value={c}>
                            {s.categories[c]}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  )}
                />
              </Field>
              <Field label={s.paidBy}>
                <Controller
                  control={form.control}
                  name="paidBy"
                  render={({ field }) => (
                    <Select value={field.value || "none"} onValueChange={(v) => field.onChange(v === "none" ? "" : v)}>
                      <SelectTrigger className="w-full rounded-xl data-[size=default]:h-11">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {members.map((m) => (
                          <SelectItem key={m.id} value={m.id}>
                            {m.name}
                          </SelectItem>
                        ))}
                        <SelectItem value="none">{s.paidByNone}</SelectItem>
                      </SelectContent>
                    </Select>
                  )}
                />
              </Field>
            </div>

            <Field label={s.split}>
              <Controller
                control={form.control}
                name="splitMode"
                render={({ field }) => (
                  <ToggleGroup
                    type="single"
                    variant="outline"
                    value={field.value}
                    onValueChange={(v) => {
                      if (!v) return;
                      field.onChange(v);
                      // Back to an equal split with nobody ticked: start from everyone again.
                      if (v === "equal" && !form.getValues("participants")?.length) form.setValue("participants", allIds);
                    }}
                    className="justify-start"
                  >
                    <ToggleGroupItem value="equal" className={stampClass}>
                      {s.splitEqual}
                    </ToggleGroupItem>
                    <ToggleGroupItem value="exact" className={stampClass}>
                      {s.splitExact}
                    </ToggleGroupItem>
                  </ToggleGroup>
                )}
              />
              {values.splitMode === "equal" ? (
                <Controller
                  control={form.control}
                  name="participants"
                  render={({ field }) => (
                    <ul className={cn("flex flex-col gap-1.5 rounded-xl border p-2", errors.participants ? "border-destructive" : "border-border")}>
                      <li className="border-b border-dashed border-border pb-1.5">
                        <label className="flex items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-sm font-medium">
                          <span className="flex items-center gap-2">
                            <Checkbox
                              checked={allIds.every((id) => field.value.includes(id))}
                              onCheckedChange={(c) => field.onChange(c ? allIds : [])}
                            />
                            {s.everyone}
                          </span>
                          <span className="font-mono text-xs tabular-nums text-muted-foreground">
                            {allIds.filter((id) => field.value.includes(id)).length}/{allIds.length}
                          </span>
                        </label>
                      </li>
                      {members.map((m) => {
                        const on = field.value.includes(m.id);
                        return (
                          <li key={m.id}>
                            <label className="flex items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-sm">
                              <span className="flex items-center gap-2">
                                <Checkbox
                                  checked={on}
                                  onCheckedChange={(c) => field.onChange(c ? [...field.value, m.id] : field.value.filter((id) => id !== m.id))}
                                />
                                {m.name}
                              </span>
                              {on && amount > 0 && <span className="font-mono text-xs tabular-nums text-muted-foreground">{formatVnd(perHead)}</span>}
                            </label>
                          </li>
                        );
                      })}
                    </ul>
                  )}
                />
              ) : (
                <div className={cn("flex flex-col gap-1.5 rounded-xl border p-2", errors.shares ? "border-destructive" : "border-border")}>
                  {members.map((m) => (
                    <label key={m.id} className="flex items-center justify-between gap-3 px-2 text-sm">
                      <span className="truncate">{m.name}</span>
                      <Input
                        inputMode="numeric"
                        placeholder="0"
                        className="h-9 w-36 rounded-lg text-right font-mono tabular-nums"
                        {...form.register(`shares.${m.id}`, { setValueAs: (v: string) => Number(String(v ?? "").replace(/\D/g, "")) })}
                      />
                    </label>
                  ))}
                  <span className={cn("px-2 text-right font-mono text-xs tabular-nums", assigned === amount ? "text-pine" : "text-destructive")}>
                    {assigned <= amount ? t(s.remaining, { amount: formatVnd(amount - assigned) }) : t(s.over, { amount: formatVnd(assigned - amount) })}
                  </span>
                </div>
              )}
            </Field>

            <Field label={s.note} htmlFor="cost-note">
              <Textarea id="cost-note" rows={2} className="rounded-xl" {...form.register("note")} />
            </Field>
          </div>
          <div className="flex justify-end gap-2 border-t border-border px-5 py-3">
            <Button type="button" variant="ghost" className="h-11 rounded-xl" onClick={onClose}>
              {s.cancel}
            </Button>
            <Button type="submit" className="h-11 rounded-xl px-5 font-semibold" disabled={saving}>
              {saving ? s.saving : s.save}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
