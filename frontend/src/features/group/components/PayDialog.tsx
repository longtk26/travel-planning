"use client";

import { QRCodeSVG } from "qrcode.react";
import { Check, Copy, HandCoins } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { t } from "@/i18n/translate";
import { formatVnd } from "@/lib/format";
import type { useSettle } from "../hooks/use-settle";
import type { TCostStrings } from "../strings";
import type { TMember, TPayout, TSettleTransfer } from "../types";

type PayDialogProps = {
  transfer: TSettleTransfer | null;
  members: Map<string, TMember>;
  payouts: Map<string, TPayout>;
  meId: string;
  onClose: () => void;
  settle: ReturnType<typeof useSettle>;
  strings: TCostStrings;
};

function CopyRow({ label, value, display, copyLabel, copied }: { label: string; value: string; display?: string; copyLabel: string; copied: string }) {
  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      toast.success(copied);
    } catch {
      // Clipboard blocked: the value stays visible to copy by hand.
    }
  }
  return (
    <div className="flex items-center justify-between gap-3 py-2">
      <div className="flex min-w-0 flex-col">
        <span className="text-xs text-muted-foreground">{label}</span>
        <span className="truncate font-mono text-sm font-medium tabular-nums text-foreground">{display ?? value}</span>
      </div>
      <Button type="button" variant="ghost" size="icon" className="size-10 shrink-0 rounded-xl" onClick={() => void copy()} aria-label={copyLabel}>
        <Copy />
      </Button>
    </div>
  );
}

/**
 * E7-S5: one transfer to make. The receiver's bank QR is redrawn with the amount and memo, so the payer's banking app
 * opens filled in; an uploaded image (e-wallet) is shown as is. The payer then records it; the receiver confirms.
 */
export function PayDialog({ transfer, members, payouts, meId, onClose, settle, strings: s }: PayDialogProps) {
  const ss = s.settle;
  if (!transfer) return null;
  const from = members.get(transfer.from_member_id);
  const to = members.get(transfer.to_member_id);
  const payout = payouts.get(transfer.to_member_id);
  const amount = formatVnd(transfer.amount_vnd);
  const iAmReceiver = transfer.to_member_id === meId;
  const iAmPayer = transfer.from_member_id === meId;
  const copy = (label: string) => t(ss.copy, { label: label.toLowerCase() });

  function record() {
    if (!transfer) return;
    settle.record(
      { from_member_id: transfer.from_member_id, to_member_id: transfer.to_member_id, amount_vnd: transfer.amount_vnd, note: "" },
      iAmReceiver ? ss.recordedToast : t(ss.sentToast, { name: to?.name ?? "" }),
      onClose,
    );
  }

  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="flex max-h-[90dvh] flex-col gap-0 overflow-hidden rounded-2xl p-0 sm:max-w-md">
        <DialogHeader className="border-b border-border px-5 pt-5 pb-3 pr-12">
          <DialogTitle>{t(ss.payTitle, { from: from?.name ?? "?", to: to?.name ?? "?" })}</DialogTitle>
          <DialogDescription className="font-mono text-2xl font-semibold tabular-nums text-foreground">{amount}</DialogDescription>
        </DialogHeader>
        <div className="flex min-h-0 flex-col gap-4 overflow-y-auto overscroll-contain px-5 py-4">
          {transfer.qr ? (
            <>
              <div className="mx-auto rounded-2xl bg-white p-3 shadow-2xs ring-1 ring-border">
                <QRCodeSVG value={transfer.qr} size={220} marginSize={1} title={t(ss.payTitle, { from: from?.name ?? "", to: to?.name ?? "" })} />
              </div>
              <p className="text-center text-sm text-muted-foreground">{ss.scanHint}</p>
            </>
          ) : transfer.image_url ? (
            <>
              {/* Personal data served to members only; never optimised or cached by next/image. */}
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={transfer.image_url} alt="" className="mx-auto max-h-72 rounded-2xl bg-white object-contain ring-1 ring-border" />
              <p className="rounded-xl bg-ochre-soft px-3.5 py-2.5 text-sm text-foreground">{t(ss.imageHint, { name: to?.name ?? "", amount })}</p>
            </>
          ) : (
            <p className="rounded-xl bg-muted px-3.5 py-3 text-sm text-muted-foreground">{t(ss.noPayout, { name: to?.name ?? "" })}</p>
          )}

          <div className="divide-y divide-border rounded-xl border border-border px-4">
            {payout?.kind === "bank" && (
              <>
                <div className="flex flex-col py-2">
                  <span className="text-xs text-muted-foreground">{ss.bank}</span>
                  <span className="text-sm font-medium text-foreground">
                    {payout.bank_name}
                    {payout.account_name && <span className="text-muted-foreground"> · {payout.account_name}</span>}
                  </span>
                </div>
                <CopyRow label={ss.account} value={payout.account_number ?? ""} copyLabel={copy(ss.account)} copied={ss.copiedValue} />
              </>
            )}
            <CopyRow label={ss.amount} value={String(transfer.amount_vnd)} display={amount} copyLabel={copy(ss.amount)} copied={ss.copiedValue} />
            <CopyRow label={ss.memo} value={transfer.memo} copyLabel={copy(ss.memo)} copied={ss.copiedValue} />
          </div>
        </div>
        {transfer.can_record && (
          <div className="flex justify-end gap-2 border-t border-border px-5 py-3">
            <Button variant="ghost" className="h-11 rounded-xl" onClick={onClose}>
              {s.cancel}
            </Button>
            <Button className="h-11 rounded-xl px-5 font-semibold" disabled={settle.busy} onClick={record}>
              {iAmReceiver ? <HandCoins data-icon="inline-start" /> : <Check data-icon="inline-start" />}
              {iAmReceiver ? ss.gotCash : iAmPayer ? ss.iSent : ss.markSent}
            </Button>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
