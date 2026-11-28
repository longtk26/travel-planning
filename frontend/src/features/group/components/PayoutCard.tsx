"use client";

import { useRef, useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { Keyboard, Landmark, LoaderCircle, QrCode, Trash2, Upload } from "lucide-react";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { formatDate } from "@/features/trips/format";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";
import { useBanks, type useSettle } from "../hooks/use-settle";
import type { TCostStrings } from "../strings";
import type { TMember, TPayout } from "../types";
import { MemberAvatar } from "./MemberAvatar";

const bankSchema = z.object({
  bank_bin: z.string().length(6),
  account_number: z
    .string()
    .transform((v) => v.replace(/\s/g, "").toUpperCase())
    .pipe(z.string().regex(/^[0-9A-Z]{6,19}$/)),
  account_name: z.string().max(100),
});
type TBankValues = z.input<typeof bankSchema>;

type PayoutCardProps = {
  member: TMember;
  payout: TPayout | undefined;
  mine: boolean;
  lang: TLocale;
  settle: ReturnType<typeof useSettle>;
  strings: TCostStrings;
};

/**
 * E7-S6: where a member is paid back, for this trip only. A bank QR is read in the browser; only bank + account are
 * kept. Shown for my own payout, and to the owner/treasurer for members without an account.
 */
export function PayoutCard({ member, payout, mine, lang, settle, strings: s }: PayoutCardProps) {
  const ss = s.settle;
  const fileRef = useRef<HTMLInputElement>(null);
  const [typing, setTyping] = useState(false);
  const uploading = settle.uploadingFor === member.id;

  function onFile(file: File | undefined) {
    if (fileRef.current) fileRef.current.value = "";
    if (file) settle.uploadQr(member.id, file, () => setTyping(false));
  }

  return (
    <section className={cn("flex flex-col gap-4 rounded-2xl border bg-card p-5", mine ? "border-foreground/80 shadow-2xs" : "border-border")}>
      <div className="flex items-center gap-3">
        {mine ? (
          <span className="grid size-9 place-items-center rounded-full bg-primary/10 text-primary">
            <Landmark className="size-4" aria-hidden />
          </span>
        ) : (
          <MemberAvatar member={member} />
        )}
        <h3 className="flex-1 text-sm font-semibold text-foreground">{mine ? ss.payoutTitle : t(ss.payoutOf, { name: member.name })}</h3>
      </div>

      {payout?.kind === "bank" && (
        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5 rounded-xl bg-muted/60 px-4 py-3 text-sm">
          <dt className="text-muted-foreground">{ss.bank}</dt>
          <dd className="font-medium text-foreground">{payout.bank_name}</dd>
          <dt className="text-muted-foreground">{ss.account}</dt>
          <dd className="font-mono tabular-nums text-foreground">{payout.account_number}</dd>
          {payout.account_name && (
            <>
              <dt className="text-muted-foreground">{ss.holder}</dt>
              <dd className="text-foreground">{payout.account_name}</dd>
            </>
          )}
        </dl>
      )}
      {payout?.kind === "image" && payout.image_url && (
        <div className="flex items-center gap-4 rounded-xl bg-muted/60 p-3">
          {/* Personal data served by the API to members only; never optimised or cached by next/image. */}
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src={payout.image_url} alt="" className="size-20 rounded-lg bg-white object-contain" />
          <span className="text-sm text-muted-foreground">{ss.qrImage}</span>
        </div>
      )}
      {!payout && (
        <p className="text-sm leading-relaxed text-muted-foreground">{mine ? ss.payoutHint : t(ss.payoutGuestHint, { name: member.name })}</p>
      )}
      {payout && (
        <p className="font-mono text-xs text-muted-foreground">{t(ss.expires, { date: formatDate(lang, payout.expires_at.slice(0, 10)) })}</p>
      )}

      <div className="flex flex-wrap gap-2">
        <input ref={fileRef} type="file" accept="image/*" className="sr-only" onChange={(e) => onFile(e.target.files?.[0])} />
        <Button
          variant={payout ? "outline" : "default"}
          className="h-11 rounded-xl px-4 font-semibold"
          disabled={settle.busy}
          onClick={() => fileRef.current?.click()}
        >
          {uploading ? (
            <LoaderCircle className="animate-spin" data-icon="inline-start" />
          ) : payout ? (
            <QrCode data-icon="inline-start" />
          ) : (
            <Upload data-icon="inline-start" />
          )}
          {uploading ? ss.uploading : payout ? ss.replaceQr : ss.uploadQr}
        </Button>
        <Button variant="ghost" className="h-11 rounded-xl px-3" onClick={() => setTyping((v) => !v)} aria-expanded={typing}>
          <Keyboard data-icon="inline-start" />
          {ss.typeAccount}
        </Button>
        {payout && (
          <Button
            variant="ghost"
            className="h-11 rounded-xl px-3 text-destructive hover:text-destructive"
            disabled={settle.busy}
            onClick={() => settle.removePayout(member.id, ss.payoutRemoved)}
          >
            <Trash2 data-icon="inline-start" />
            {ss.removePayout}
          </Button>
        )}
      </div>
      {typing && <BankForm payout={payout} onSave={(v) => settle.setBank(member.id, v, () => setTyping(false))} busy={settle.busy} strings={s} />}
    </section>
  );
}

function BankForm({ payout, onSave, busy, strings: s }: {
  payout: TPayout | undefined;
  onSave: (v: z.output<typeof bankSchema>) => void;
  busy: boolean;
  strings: TCostStrings;
}) {
  const ss = s.settle;
  const banks = useBanks(true);
  const form = useForm<TBankValues, unknown, z.output<typeof bankSchema>>({
    resolver: zodResolver(bankSchema),
    defaultValues: {
      bank_bin: payout?.bank_bin ?? "",
      account_number: payout?.account_number ?? "",
      account_name: payout?.account_name ?? "",
    },
  });
  const errors = form.formState.errors;

  return (
    <form onSubmit={form.handleSubmit(onSave)} className="ticket-divider flex flex-col gap-3 pt-4">
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="payout-bank">{ss.bank}</Label>
        <Controller
          control={form.control}
          name="bank_bin"
          render={({ field }) => (
            <Select value={field.value} onValueChange={field.onChange}>
              <SelectTrigger id="payout-bank" className="w-full rounded-xl data-[size=default]:h-11" aria-invalid={!!errors.bank_bin}>
                <SelectValue placeholder={ss.chooseBank} />
              </SelectTrigger>
              <SelectContent className="max-h-72">
                {(banks.data ?? []).map((b) => (
                  <SelectItem key={b.bin} value={b.bin}>
                    {b.short_name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
        />
        {errors.bank_bin && <span className="text-xs text-destructive">{ss.bankRequired}</span>}
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="payout-account">{ss.account}</Label>
          <Input id="payout-account" inputMode="numeric" autoComplete="off" className="h-11 rounded-xl font-mono tabular-nums"
            aria-invalid={!!errors.account_number} {...form.register("account_number")} />
          {errors.account_number && <span className="text-xs text-destructive">{ss.accountInvalid}</span>}
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="payout-holder">{ss.holder}</Label>
          <Input id="payout-holder" autoComplete="off" placeholder={ss.holderPlaceholder} className="h-11 rounded-xl uppercase"
            {...form.register("account_name")} />
        </div>
      </div>
      <Button type="submit" className="h-11 w-fit rounded-xl px-5 font-semibold" disabled={busy}>
        {s.save}
      </Button>
    </form>
  );
}
