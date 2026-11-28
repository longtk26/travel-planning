"use client";

import { ExternalLink } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import type { TBookingChannel, TStay } from "../types";

const channelOrder: Record<TBookingChannel, number> = {
  booking: 0,
  agoda: 1,
  traveloka: 2,
};

type BookingLinksProps = {
  links: TStay["booking"];
  labels: Record<TBookingChannel, string>;
  hint?: string;
  size?: "compact" | "default";
  className?: string;
};

/**
 * Direct partner booking buttons (Booking.com, Agoda, Traveloka).
 * Orders Booking.com first so travellers immediately spot familiar channels.
 */
export function BookingLinks({ links, labels, hint, size = "default", className }: BookingLinksProps) {
  if (links.length === 0) return null;
  const sorted = [...links].sort((a, b) => (channelOrder[a.channel] ?? 9) - (channelOrder[b.channel] ?? 9));

  if (size === "compact") {
    return (
      <div className={cn("flex flex-wrap items-center gap-1.5", className)} title={hint}>
        {sorted.map((b, index) => (
          <a
            key={b.channel}
            href={b.url}
            target="_blank"
            rel="noopener noreferrer nofollow"
            className={cn(
              "inline-flex h-8 items-center gap-1 rounded-lg border px-2.5 text-xs font-semibold transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none sm:h-7 sm:px-2",
              index === 0
                ? "border-primary/40 bg-secondary text-secondary-foreground hover:border-primary/70"
                : "border-border bg-card text-foreground hover:border-foreground/40",
            )}
          >
            {labels[b.channel]}
            <ExternalLink className="size-3 opacity-80" aria-hidden />
          </a>
        ))}
      </div>
    );
  }

  return (
    <div className={cn("grid grid-cols-3 gap-2 sm:flex sm:flex-wrap", className)} title={hint}>
      {sorted.map((b, index) => (
        <Button
          key={b.channel}
          asChild
          variant={index === 0 ? "secondary" : "outline"}
          className={cn(
            "h-10 rounded-xl px-2.5 text-xs font-semibold sm:h-9 sm:px-3.5 sm:text-sm",
            index === 0 && "border border-primary/30 text-secondary-foreground",
          )}
        >
          <a href={b.url} target="_blank" rel="noopener noreferrer nofollow">
            <span className="truncate">{labels[b.channel]}</span>
            <ExternalLink className="size-3.5 shrink-0 opacity-80" aria-hidden />
          </a>
        </Button>
      ))}
    </div>
  );
}
