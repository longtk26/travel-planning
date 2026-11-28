"use client";

import { useParams } from "next/navigation";
import { RotateCcw } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { Button } from "@/components/ui/button";
import en from "@/i18n/dictionaries/en.json";
import vi from "@/i18n/dictionaries/vi.json";

export default function ErrorPage({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  const params = useParams<{ lang?: string }>();
  const strings = (params.lang === "en" ? en : vi).error;

  return (
    <Container size="sm" className="flex flex-col items-start gap-4 py-24">
      <h1 className="text-4xl font-bold tracking-tight text-foreground">{strings.title}</h1>
      <p className="text-lg text-muted-foreground">{strings.body}</p>
      <Button size="lg" className="mt-2 h-11 rounded-full px-5" onClick={reset}>
        <RotateCcw data-icon="inline-start" />
        {strings.retry}
      </Button>
    </Container>
  );
}
