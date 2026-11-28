"use client";

import { useEffect } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { useSettle } from "../hooks/use-settle";
import type { TCostStrings } from "../strings";
import type { TMember } from "../types";

const schema = z
  .object({
    from_member_id: z.string().min(1),
    to_member_id: z.string().min(1),
    amount_vnd: z.number({ error: "amount" }).int().positive(),
    note: z.string().max(200),
  })
  .refine((v) => v.from_member_id !== v.to_member_id, { path: ["to_member_id"], message: "same" });
type TValues = z.infer<typeof schema>;

type RecordPaymentDialogProps = {
  open: boolean;
  members: TMember[];
  meId: string;
  defaultTo: string;
  onClose: () => void;
  settle: ReturnType<typeof useSettle>;
  strings: TCostStrings;
};

/** Money one member gave another outside the suggested transfers: e.g. cash handed to the treasurer before the trip. */
export function RecordPaymentDialog({ open, members, meId, defaultTo, onClose, settle, strings: s }: RecordPaymentDialogProps) {
  const ss = s.settle;
  const defaults = (): TValues => ({ from_member_id: meId, to_member_id: defaultTo === meId ? "" : defaultTo, amount_vnd: undefined as unknown as number, note: "" });
  const form = useForm<TValues>({ resolver: zodResolver(schema), defaultValues: defaults() });
  const errors = form.formState.errors;
  useEffect(() => {
    if (open) form.reset(defaults());
    // eslint-disable-next-line react-hooks/exhaustive-deps -- reset only when the dialog opens
  }, [open]);

  const memberSelect = (name: "from_member_id" | "to_member_id", label: string) => (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={`pay-${name}`}>{label}</Label>
      <Controller
        control={form.control}
        name={name}
        render={({ field }) => (
          <Select value={field.value} onValueChange={field.onChange}>
            <SelectTrigger id={`pay-${name}`} className="w-full rounded-xl data-[size=default]:h-11" aria-invalid={!!errors[name]}>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {members.map((m) => (
                <SelectItem key={m.id} value={m.id}>
                  {m.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
      />
    </div>
  );

  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="rounded-2xl sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{ss.record}</DialogTitle>
          <DialogDescription>{ss.recordHint}</DialogDescription>
        </DialogHeader>
        <form
          onSubmit={form.handleSubmit((v) => settle.record(v, ss.recordedToast, onClose))}
          className="flex flex-col gap-4"
        >
          <div className="grid grid-cols-2 gap-3">
            {memberSelect("from_member_id", ss.from)}
            {memberSelect("to_member_id", ss.to)}
          </div>
          {errors.to_member_id && <span className="-mt-2 text-xs text-destructive">{ss.samePerson}</span>}
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="pay-amount">{ss.amount} (₫)</Label>
            <Input
              id="pay-amount"
              inputMode="numeric"
              placeholder="500000"
              className="h-11 rounded-xl font-mono tabular-nums"
              aria-invalid={!!errors.amount_vnd}
              {...form.register("amount_vnd", { setValueAs: (v: string) => (String(v ?? "").replace(/\D/g, "") ? Number(String(v).replace(/\D/g, "")) : undefined) })}
            />
            {errors.amount_vnd && <span className="text-xs text-destructive">{ss.amountInvalid}</span>}
          </div>
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="pay-note">{ss.note}</Label>
            <Input id="pay-note" className="h-11 rounded-xl" {...form.register("note")} />
          </div>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="ghost" className="h-11 rounded-xl" onClick={onClose}>
              {s.cancel}
            </Button>
            <Button type="submit" className="h-11 rounded-xl px-5 font-semibold" disabled={settle.busy}>
              {s.save}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
