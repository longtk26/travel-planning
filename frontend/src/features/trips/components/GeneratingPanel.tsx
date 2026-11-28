"use client";

import { useEffect, useState } from "react";
import { Check, Loader2, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

type GeneratingPanelProps = {
  generating: boolean;
  onGenerate: () => void;
  strings: { draftTitle: string; draftHint: string; generate: string; generating: string; progress: string[] };
};

/**
 * Draft state and the progress indicator while the plan is built (E2-S3: under 20 s). Steps advance on a timer
 * because the API answers once; they describe what the pipeline does, not live progress.
 */
export function GeneratingPanel({ generating, onGenerate, strings }: GeneratingPanelProps) {
  const [step, setStep] = useState(0);

  useEffect(() => {
    if (!generating) return;
    const id = window.setInterval(() => setStep((s) => Math.min(s + 1, strings.progress.length - 1)), 2500);
    return () => {
      window.clearInterval(id);
      setStep(0);
    };
  }, [generating, strings.progress.length]);

  return (
    <section className="flex flex-col gap-5 rounded-2xl border border-border bg-card p-6 shadow-2xs sm:p-8" aria-live="polite">
      <div className="flex flex-col gap-2">
        <h2 className="font-display text-2xl font-semibold tracking-tight text-foreground">
          {generating ? strings.generating : strings.draftTitle}
        </h2>
        <p className="max-w-[56ch] text-sm leading-relaxed text-muted-foreground">{strings.draftHint}</p>
      </div>

      {generating ? (
        <ol className="ticket-divider flex flex-col gap-3 pt-5">
          {strings.progress.map((label, index) => {
            const done = index < step;
            const active = index === step;
            return (
              <li key={label} className={cn("flex items-center gap-3 text-sm", done || active ? "text-foreground" : "text-muted-foreground")}>
                <span
                  className={cn(
                    "flex size-6 items-center justify-center rounded-md border",
                    done ? "border-pine bg-pine-soft text-pine-foreground" : active ? "border-primary text-primary" : "border-border",
                  )}
                  aria-hidden
                >
                  {done ? <Check className="size-3.5" /> : active ? <Loader2 className="size-3.5 animate-spin motion-reduce:animate-none" /> : null}
                </span>
                {label}
              </li>
            );
          })}
        </ol>
      ) : (
        <Button size="lg" onClick={onGenerate} className="h-11 w-fit rounded-xl px-5 font-semibold">
          <Sparkles data-icon="inline-start" />
          {strings.generate}
        </Button>
      )}
    </section>
  );
}
