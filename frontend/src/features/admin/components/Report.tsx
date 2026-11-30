"use client";

import type { ReactNode } from "react";
import type { UseQueryResult } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import type { TAdminStrings } from "../strings";
import type { TDays } from "../types";

type ReportProps<TData> = {
  query: UseQueryResult<TData>;
  strings: TAdminStrings;
  filters?: ReactNode;
  children: (data: TData) => ReactNode;
};

/** The frame of an admin page: filters in one row, then the report (dimmed while new numbers load). */
export function Report<TData>({ query, strings: s, filters, children }: ReportProps<TData>) {
  return (
    <div className="flex flex-col gap-6">
      {filters && <div className="flex flex-wrap items-center gap-3">{filters}</div>}
      {query.isError && (
        <div role="alert" className="flex flex-wrap items-center gap-3 rounded-2xl border border-border bg-card p-4 text-sm text-foreground">
          {s.loadError}
          <Button variant="outline" className="rounded-xl" onClick={() => void query.refetch()}>
            {s.retry}
          </Button>
        </div>
      )}
      {query.data ? (
        <div className={cn("flex flex-col gap-8 transition-opacity", query.isPlaceholderData && "opacity-60")} aria-busy={query.isPlaceholderData}>
          {children(query.data)}
        </div>
      ) : (
        !query.isError && <div className="h-80 animate-pulse rounded-2xl bg-muted" aria-hidden />
      )}
    </div>
  );
}

const ranges: TDays[] = [7, 30, 90];

export function DaysFilter({ value, onChange, strings: s }: { value: TDays; onChange: (days: TDays) => void; strings: TAdminStrings }) {
  return (
    <div role="group" aria-label={s.range.label} className="inline-flex rounded-lg border border-border bg-card p-0.5">
      {ranges.map((days) => (
        <button
          key={days}
          type="button"
          aria-pressed={days === value}
          onClick={() => onChange(days)}
          className={cn(
            "h-9 rounded-md px-3 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
            days === value ? "bg-foreground text-background" : "text-muted-foreground hover:text-foreground",
          )}
        >
          {s.range[days]}
        </button>
      ))}
    </div>
  );
}

export function Section({ title, hint, children }: { title: string; hint?: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-3">
      <div className="flex flex-col gap-1">
        <h2 className="font-display text-xl font-semibold tracking-tight text-foreground">{title}</h2>
        {hint && <p className="max-w-[75ch] text-sm text-muted-foreground">{hint}</p>}
      </div>
      {children}
    </section>
  );
}

export function Panel({ className, children }: { className?: string; children: ReactNode }) {
  return <div className={cn("min-w-0 rounded-2xl border border-border bg-card p-4 sm:p-5", className)}>{children}</div>;
}

export function Empty({ children }: { children: ReactNode }) {
  return <p className="rounded-2xl border border-dashed border-border bg-card/60 p-5 text-sm text-muted-foreground">{children}</p>;
}

export type TStat = { label: string; value: string; note?: string };

export function Stats({ items }: { items: TStat[] }) {
  return (
    <dl className="grid grid-cols-2 gap-3 lg:grid-cols-4">
      {items.map((item) => (
        <div key={item.label} className="flex min-w-0 flex-col gap-1 rounded-2xl border border-border bg-card p-4">
          <dt className="text-xs font-medium text-muted-foreground">{item.label}</dt>
          <dd className="text-2xl font-semibold text-foreground">{item.value}</dd>
          {item.note && <dd className="text-xs text-muted-foreground">{item.note}</dd>}
        </div>
      ))}
    </dl>
  );
}
