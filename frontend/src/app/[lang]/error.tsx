"use client";

import { useParams } from "next/navigation";
import { RotateCcw } from "lucide-react";
import { BrandMark } from "@/components/BrandMark";
import { Container } from "@/components/layout/Container";
import { Button } from "@/components/ui/button";
import en from "@/i18n/dictionaries/en.json";
import vi from "@/i18n/dictionaries/vi.json";

export default function ErrorPage({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  const params = useParams<{ lang?: string }>();
  const strings = (params.lang === "en" ? en : vi).error;

  return (
    <Container size="sm" className="py-20">
      <div className="flex flex-col items-start gap-5 rounded-2xl border border-border bg-card p-8 sm:p-10">
        <div className="flex items-center gap-3">
          <BrandMark />
          <span className="font-mono text-xs font-semibold tracking-[0.14em] uppercase text-destructive">
            500 · ERROR
          </span>
        </div>
        <h1 className="font-display text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
          {strings.title}
        </h1>
        <p className="max-w-[46ch] text-base leading-relaxed text-muted-foreground">{strings.body}</p>
        <Button size="lg" className="mt-1 h-11 rounded-xl px-5 font-semibold" onClick={reset}>
          <RotateCcw data-icon="inline-start" />
          {strings.retry}
        </Button>
      </div>
    </Container>
  );
}
