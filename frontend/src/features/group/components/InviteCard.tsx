"use client";

import { useState } from "react";
import { QRCodeSVG } from "qrcode.react";
import { Copy, Link2, Link2Off, QrCode, RefreshCw } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { formatDate } from "@/features/trips/format";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import type { TGroupStrings } from "../strings";
import type { TGroup } from "../types";

type InviteCardProps = {
  lang: TLocale;
  invite: TGroup["invite"];
  disabled: boolean;
  onRegenerate: () => void;
  onRevoke: () => void;
  strings: TGroupStrings;
};

/** E5-S1: the invite link and its QR code (owner only); regenerate or turn it off. */
export function InviteCard({ lang, invite, disabled, onRegenerate, onRevoke, strings: s }: InviteCardProps) {
  const [qr, setQr] = useState(false);
  const url = invite && typeof window !== "undefined" ? `${window.location.origin}${routes.join(lang, invite.code)}` : "";

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      toast.success(s.copied);
    } catch {
      toast.error(s.error);
    }
  }

  return (
    <section className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-5" aria-labelledby="invite-title">
      <h2 id="invite-title" className="flex items-center gap-2 font-mono text-xs font-semibold tracking-[0.14em] uppercase text-muted-foreground">
        <Link2 className="size-4 text-primary" aria-hidden />
        {s.invite}
      </h2>
      {invite ? (
        <>
          <p className="text-sm text-muted-foreground">{s.inviteHint}</p>
          <div className="rounded-xl border border-dashed border-border bg-background px-3 py-2 font-mono text-xs break-all text-foreground">{url}</div>
          <p className="text-xs text-muted-foreground">
            {invite.valid ? t(s.inviteExpires, { date: formatDate(lang, invite.expires_at.slice(0, 10)) }) : s.inviteExpired}
          </p>
          <div className="flex flex-wrap gap-2">
            <Button className="h-10 rounded-xl px-4 font-semibold" onClick={() => void copy()} disabled={!invite.valid}>
              <Copy data-icon="inline-start" />
              {s.copyLink}
            </Button>
            <Button variant="outline" className="h-10 rounded-xl px-3" onClick={() => setQr(true)} disabled={!invite.valid}>
              <QrCode data-icon="inline-start" />
              {s.showQr}
            </Button>
            <Button variant="ghost" className="h-10 rounded-xl px-3" onClick={onRegenerate} disabled={disabled}>
              <RefreshCw data-icon="inline-start" />
              {s.regenerate}
            </Button>
            <Button variant="ghost" className="h-10 rounded-xl px-3" onClick={onRevoke} disabled={disabled}>
              <Link2Off data-icon="inline-start" />
              {s.revoke}
            </Button>
          </div>
        </>
      ) : (
        <div className="flex flex-col items-start gap-2">
          <p className="text-sm text-muted-foreground">{s.inviteRevoked}</p>
          <Button className="h-10 rounded-xl px-4 font-semibold" onClick={onRegenerate} disabled={disabled}>
            <RefreshCw data-icon="inline-start" />
            {s.regenerate}
          </Button>
        </div>
      )}
      <Dialog open={qr} onOpenChange={setQr}>
        <DialogContent className="rounded-2xl sm:max-w-sm">
          <DialogHeader>
            <DialogTitle>{s.invite}</DialogTitle>
          </DialogHeader>
          <div className="flex justify-center rounded-xl bg-white p-4">
            <QRCodeSVG value={url} size={224} marginSize={1} />
          </div>
        </DialogContent>
      </Dialog>
    </section>
  );
}
