"use client";

import { History } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { intlLocale, type TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { useVersions } from "../hooks/use-trip";
import type { TTripStrings } from "../strings";

type VersionHistorySheetProps = {
  lang: TLocale;
  tripId: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onRestore: (version: number) => void;
  disabled: boolean;
  strings: TTripStrings;
};

/** Version history (E2-S6): the last 20 versions, any of which can be restored as a new version. */
export function VersionHistorySheet({ lang, tripId, open, onOpenChange, onRestore, disabled, strings: s }: VersionHistorySheetProps) {
  const { data, isPending } = useVersions(tripId, open);
  const when = new Intl.DateTimeFormat(intlLocale[lang], { dateStyle: "short", timeStyle: "short" });

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full gap-0 sm:max-w-md">
        <SheetHeader className="border-b border-border">
          <SheetTitle className="flex items-center gap-2 font-display text-xl">
            <History className="size-5 text-primary" aria-hidden />
            {s.history.title}
          </SheetTitle>
          <SheetDescription>{s.history.hint}</SheetDescription>
        </SheetHeader>
        <ol className="flex flex-col divide-y divide-dashed divide-border overflow-y-auto px-4">
          {isPending
            ? [0, 1, 2].map((i) => <li key={i} className="my-3 h-12 animate-pulse rounded-lg bg-muted" aria-hidden />)
            : data?.items.map((v) => (
                <li key={v.version} className="flex items-center justify-between gap-3 py-3">
                  <div className="flex flex-col gap-0.5">
                    <span className="text-sm font-semibold text-foreground">
                      <span className="font-mono text-xs text-muted-foreground tabular-nums">v{v.version}</span>{" "}
                      {s.history.reasons[v.reason]}
                    </span>
                    <span className="font-mono text-xs tabular-nums text-muted-foreground">
                      {when.format(new Date(v.created_at))} · {t(s.history.items, { count: v.item_count })}
                    </span>
                  </div>
                  {v.current ? (
                    <span className="rounded-md bg-pine-soft px-2 py-0.5 text-xs font-semibold text-pine-foreground">
                      {s.history.current}
                    </span>
                  ) : (
                    <Button
                      variant="outline"
                      size="sm"
                      className="h-8 rounded-lg"
                      disabled={disabled}
                      onClick={() => {
                        onRestore(v.version);
                        onOpenChange(false);
                      }}
                    >
                      {s.history.restore}
                    </Button>
                  )}
                </li>
              ))}
        </ol>
      </SheetContent>
    </Sheet>
  );
}
