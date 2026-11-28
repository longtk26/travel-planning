"use client";

import { Copy, ExternalLink, MapPin, MessageCircle, Phone, Ticket } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import type { TTransportStrings } from "../strings";
import type { TProvider } from "../types";

type ProviderActionsProps = {
  provider: TProvider;
  /** Pre-filled request; `messageVi` adds a "copy in Vietnamese" button for English readers. */
  message?: string;
  messageVi?: string;
  strings: TTransportStrings;
};

async function copy(text: string, s: TTransportStrings) {
  try {
    await navigator.clipboard.writeText(text);
    toast.success(s.actions.copied);
  } catch {
    toast.error(s.actions.copyFailed);
  }
}

const linkClass = "h-9 rounded-lg px-3 text-sm";

/** One-tap contact (E3-S3): call, Zalo, booking site, map, and the copied request. */
export function ProviderActions({ provider: p, message, messageVi, strings: s }: ProviderActionsProps) {
  const booking = p.booking_url || p.website;
  return (
    <div className="flex flex-wrap gap-2">
      {p.dial && (
        <Button asChild variant="outline" className={linkClass}>
          <a href={`tel:${p.dial}`}>
            <Phone data-icon="inline-start" />
            {s.actions.call}
            <span className="font-mono text-xs tabular-nums text-muted-foreground">{p.phone}</span>
          </a>
        </Button>
      )}
      {p.zalo_url && (
        <Button asChild variant="outline" className={linkClass}>
          <a href={p.zalo_url} target="_blank" rel="noopener noreferrer">
            <MessageCircle data-icon="inline-start" />
            {s.actions.zalo}
          </a>
        </Button>
      )}
      {booking && (
        <Button asChild variant="outline" className={linkClass}>
          <a href={booking} target="_blank" rel="noopener noreferrer">
            {p.booking_url ? <Ticket data-icon="inline-start" /> : <ExternalLink data-icon="inline-start" />}
            {p.booking_url ? s.actions.book : s.actions.website}
          </a>
        </Button>
      )}
      {p.maps_url && (
        <Button asChild variant="ghost" className={linkClass}>
          <a href={p.maps_url} target="_blank" rel="noopener noreferrer">
            <MapPin data-icon="inline-start" />
            {s.actions.maps}
          </a>
        </Button>
      )}
      {message && (
        <Button variant="ghost" className={linkClass} onClick={() => void copy(message, s)}>
          <Copy data-icon="inline-start" />
          {s.actions.copy}
        </Button>
      )}
      {messageVi && messageVi !== message && (
        <Button variant="ghost" className={linkClass} onClick={() => void copy(messageVi, s)}>
          <Copy data-icon="inline-start" />
          {s.actions.copyVi}
        </Button>
      )}
    </div>
  );
}
