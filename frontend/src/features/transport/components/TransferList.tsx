import { Clock } from "lucide-react";
import { formatDuration } from "@/lib/format";
import { cn } from "@/lib/utils";
import { formatRange } from "../format";
import type { TTransportStrings } from "../strings";
import type { TTransfer, TTransferMode } from "../types";
import { TransportIcon } from "./TransportIcon";

type TransferListProps = {
  transfers: TTransfer[];
  strings: TTransportStrings;
  /** With onSelect the list becomes a single-choice picker (trip page). */
  selected?: TTransferMode;
  onSelect?: (mode: TTransferMode) => void;
};

/** Ways from an arrival point to town (E3-S5), with time and price. */
export function TransferList({ transfers, strings: s, selected, onSelect }: TransferListProps) {
  return (
    <ul className="flex flex-col gap-2" role={onSelect ? "radiogroup" : undefined}>
      {transfers.map((tr) => {
        const active = selected === tr.mode;
        const body = (
          <>
            <TransportIcon mode={tr.mode} className="mt-0.5 shrink-0" />
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="text-sm font-medium text-foreground">{s.transferModes[tr.mode]}</span>
              {tr.note && <span className="text-xs leading-relaxed text-muted-foreground">{tr.note}</span>}
            </span>
            <span className="flex shrink-0 flex-col items-end gap-0.5 font-mono text-xs tabular-nums">
              <span className="font-semibold text-foreground">{formatRange(tr.price_min_vnd, tr.price_max_vnd, s.free)}</span>
              {tr.price_max_vnd > 0 && (
                <span className="text-muted-foreground">{tr.price_unit === "per_vehicle" ? s.perVehicle : s.perPerson}</span>
              )}
              <span className="inline-flex items-center gap-1 text-muted-foreground">
                <Clock className="size-3" aria-hidden />
                {formatDuration(s.units, tr.minutes)}
              </span>
            </span>
          </>
        );
        return (
          <li key={tr.mode}>
            {onSelect ? (
              <button
                type="button"
                role="radio"
                aria-checked={active}
                onClick={() => onSelect(tr.mode)}
                className={cn(
                  "flex w-full items-start gap-3 rounded-xl border bg-card p-3 text-left transition-colors hover:border-foreground/40 focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
                  active ? "border-foreground" : "border-border",
                )}
              >
                {body}
              </button>
            ) : (
              <div className="flex items-start gap-3 rounded-xl border border-border bg-card p-3">{body}</div>
            )}
          </li>
        );
      })}
    </ul>
  );
}
