"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { LoaderCircle, RotateCw, Search, TriangleAlert } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { apiGet } from "@/lib/api-client";
import { googleLimitMessage, type TGoogleLimitStrings } from "@/lib/google-limit";
import { requestDestination } from "../api/destinations-api";
import { locationLabel } from "../format";
import type { TDestinationOverview, TPrepState } from "../types";
import { DestinationVisual } from "./DestinationVisual";

export type TPreparingStrings = {
  preparingTitle: string;
  preparingHint: string;
  failedQuota: string;
  failedNoPlaces: string;
  failedError: string;
  retry: string;
  searchElsewhere: string;
};

type PreparingDestinationProps = {
  lang: TLocale;
  overview: TDestinationOverview;
  then: "places" | "plan" | null;
  strings: TPreparingStrings;
  googleLimit: TGoogleLimitStrings;
};

const POLL_MS = 4000;

/**
 * A destination requested by a traveller while the API prepares it in the background (about a minute): polls, then
 * goes on to the page they asked for (places or planning), or shows the destination once ready.
 */
export function PreparingDestination({ lang, overview, then, strings: s, googleLimit }: PreparingDestinationProps) {
  const router = useRouter();
  const slug = overview.seo.canonical_slug;
  const [state, setState] = useState<TPrepState>(overview.prep_state);
  const [error, setError] = useState(overview.prep_error ?? "");
  const [limit, setLimit] = useState<string | null>(null);
  const [retrying, setRetrying] = useState(false);

  useEffect(() => {
    if (state !== "queued" && state !== "running") return;
    const id = window.setInterval(async () => {
      try {
        const next = await apiGet<TDestinationOverview>(`/api/v1/destinations/${encodeURIComponent(slug)}?lang=${lang}`);
        if (next.prep_state === "ready") {
          window.clearInterval(id);
          if (then === "plan") router.replace(routes.plan(lang, slug));
          else if (then === "places") router.replace(routes.places(lang, slug));
          else router.refresh();
          return;
        }
        setState(next.prep_state);
        setError(next.prep_error ?? "");
      } catch {
        // Network hiccup: the next tick tries again.
      }
    }, POLL_MS);
    return () => window.clearInterval(id);
  }, [state, slug, lang, then, router]);

  async function retry() {
    if (!overview.place_id) return;
    setRetrying(true);
    try {
      const r = await requestDestination(overview.place_id, lang);
      setState(r.prep_state);
      setError("");
      setLimit(null);
    } catch (e) {
      setLimit(googleLimitMessage(e, lang, googleLimit));
      setError("error");
    } finally {
      setRetrying(false);
    }
  }

  const failed = state === "failed";
  const message = limit ? limit : error === "quota" ? s.failedQuota : error === "no_places" ? s.failedNoPlaces : s.failedError;

  return (
    <div className="grid items-center gap-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] lg:gap-12">
      <div className="flex flex-col gap-5" aria-live="polite">
        <span className="w-fit rounded-lg border border-border bg-card px-2.5 py-1 text-xs font-medium text-muted-foreground">
          {locationLabel(lang, overview) || overview.name}
        </span>
        <h1 className="font-display text-4xl leading-tight font-semibold tracking-tight text-foreground sm:text-5xl">
          {failed ? overview.name : t(s.preparingTitle, { name: overview.name })}
        </h1>
        {failed ? (
          <p className="flex items-start gap-2 text-base leading-relaxed text-foreground">
            <TriangleAlert className="mt-1 size-4 shrink-0 text-destructive" aria-hidden />
            {message}
          </p>
        ) : (
          <p className="flex items-start gap-2 text-base leading-relaxed text-muted-foreground">
            <LoaderCircle className="mt-1 size-4 shrink-0 animate-spin text-primary" aria-hidden />
            {s.preparingHint}
          </p>
        )}
        <div className="flex flex-wrap gap-2">
          {failed && error !== "no_places" && overview.place_id && (
            <Button className="h-11 rounded-xl px-5 font-semibold" onClick={() => void retry()} disabled={retrying}>
              <RotateCw data-icon="inline-start" className={retrying ? "animate-spin" : undefined} />
              {s.retry}
            </Button>
          )}
          <Button asChild variant="outline" className="h-11 rounded-xl px-5">
            <Link href={routes.home(lang)}>
              <Search data-icon="inline-start" />
              {s.searchElsewhere}
            </Link>
          </Button>
        </div>
      </div>
      <div className="rounded-2xl border border-border bg-card p-2.5 shadow-2xs">
        <DestinationVisual name={overview.name} slug={overview.slug} imageUrl="" className="aspect-4/3" />
      </div>
    </div>
  );
}
