import { Ban, CircleCheck, TriangleAlert } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { TAdminStrings } from "../strings";

type LimitMeterProps = {
  lang: TLocale;
  label: string;
  used: number;
  /** 0 = no limit. */
  limit: number;
  /** Refused right now, even if this limit itself is not reached (e.g. the daily budget is). */
  blocked?: boolean;
  note?: string;
  strings: TAdminStrings;
};

const NEAR = 0.8;

export function LimitMeter({ lang, label, used, limit, blocked = false, note, strings: s }: LimitMeterProps) {
  const ratio = limit > 0 ? used / limit : 0;
  const state = blocked || (limit > 0 && ratio >= 1) ? "blocked" : limit === 0 ? "uncapped" : ratio >= NEAR ? "near" : "ok";
  const Icon = { blocked: Ban, uncapped: TriangleAlert, near: TriangleAlert, ok: CircleCheck }[state];
  return (
    <div className="flex min-w-0 flex-col gap-2 rounded-2xl border border-border bg-card p-4">
      <div className="flex items-start justify-between gap-3">
        <h3 className="text-sm font-semibold text-foreground">{label}</h3>
        <span className="inline-flex shrink-0 items-center gap-1 text-xs font-medium text-foreground">
          <Icon
            className={cn("size-3.5", { blocked: "text-destructive", uncapped: "text-destructive", near: "text-ochre", ok: "text-pine" }[state])}
            aria-hidden
          />
          {s.limit[state]}
        </span>
      </div>
      <p className="text-sm text-muted-foreground">
        <strong className="text-2xl font-semibold text-foreground">{formatNumber(lang, used)}</strong>
        {limit > 0 && ` / ${formatNumber(lang, limit)} (${formatNumber(lang, Math.floor(ratio * 100))}%)`}
      </p>
      {limit > 0 && (
        <div
          role="meter"
          aria-label={label}
          aria-valuemin={0}
          aria-valuemax={limit}
          aria-valuenow={Math.min(used, limit)}
          aria-valuetext={t(s.limit.of, { used: formatNumber(lang, used), limit: formatNumber(lang, limit) })}
          className="h-2 overflow-hidden rounded-full bg-muted"
        >
          <div
            className={cn("h-full rounded-full", state === "blocked" ? "bg-destructive" : state === "near" ? "bg-ochre" : "bg-primary")}
            style={{ width: `${Math.min(ratio, 1) * 100}%` }}
          />
        </div>
      )}
      {note && <p className="text-xs text-muted-foreground">{note}</p>}
    </div>
  );
}
