"use client";

import { useEffect, useRef, useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useMutation } from "@tanstack/react-query";
import { Compass, LoaderCircle, MapPin, Route, Search, Sparkles, TriangleAlert } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SignInButton } from "@/features/auth/components/SignInButton";
import { useMe } from "@/features/auth/hooks/use-me";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { ApiError } from "@/lib/api-client";
import { googleLimitMessage, type TGoogleLimitStrings } from "@/lib/google-limit";
import { cn } from "@/lib/utils";
import { lookupDestination, requestDestination } from "../api/destinations-api";
import { isAbroad, locationLabel, zoomForRadius } from "../format";
import type { TDestinationCard, TDestinationLookup } from "../types";

/** Google Maps Embed API: free and unlimited; a browser key restricted to the Embed API and our referrers. */
const embedKey = process.env.NEXT_PUBLIC_GOOGLE_MAPS_EMBED_API_KEY;

export type TFinderStrings = {
  title: string;
  label: string;
  placeholder: string;
  search: string;
  searching: string;
  hint: string;
  seePlaces: string;
  plan: string;
  newTitle: string;
  newHint: string;
  signIn: string;
  notFound: string;
  tooBroad: string;
  mapUnavailable: string;
  capReached: string;
  userLimit: string;
  error: string;
  mapTitle: string;
  requested: string;
  abroadHint: string;
  chinaNote: string;
};

type DestinationFinderProps = { lang: TLocale; initialQuery: string; strings: TFinderStrings; googleLimit: TGoogleLimitStrings };

type Target = "places" | "plan";

/** Google is blocked in mainland China and knows few places there. */
const CHINA = "CN";

// region stays "VN" wherever the destination is: it decides how Google draws disputed borders, and our readers must
// see Vietnam's, never another country's.
function mapSrc(lang: TLocale, result: TDestinationLookup | null, selected: TDestinationCard | null): string {
  const base = { key: embedKey ?? "", language: lang, region: "VN" };
  // By coordinates, not by name: Google only pins a point (areas get an outline), and a name can mean the wrong area
  // ("Đà Lạt, Lâm Đồng" shows the whole province).
  const target = result?.area ?? selected;
  if (target) {
    const { lat, lng } = target.center;
    const zoom = String(zoomForRadius(target.radius_km, lat));
    return `https://www.google.com/maps/embed/v1/place?${new URLSearchParams({ ...base, q: `${lat},${lng}`, zoom })}`;
  }
  return `https://www.google.com/maps/embed/v1/view?${new URLSearchParams({ ...base, center: "16.2,106.4", zoom: "5" })}`;
}

/**
 * The homepage search ("where do you want to go?") with a map. Destinations in the notebook open directly; a place
 * that is not (looked up on Google by the API) can be prepared on request: places only, in about a minute.
 */
export function DestinationFinder({ lang, initialQuery, strings: s, googleLimit }: DestinationFinderProps) {
  const router = useRouter();
  const { user, isLoading: meLoading } = useMe();
  const [query, setQuery] = useState(initialQuery);
  const [submitted, setSubmitted] = useState(initialQuery.trim());
  const [selectedSlug, setSelectedSlug] = useState<string | null>(null);
  const started = useRef(false);

  const lookup = useMutation({
    mutationFn: (q: string) => lookupDestination(q, lang),
    onSuccess: (r) => setSelectedSlug(r.destinations[0]?.slug ?? null),
  });
  const request = useMutation({
    mutationFn: ({ placeId }: { placeId: string; target: Target }) => requestDestination(placeId, lang),
    onSuccess: (r, { target }) => {
      const slug = lang === "en" ? r.slug_en : r.slug;
      router.push(`${routes.destination(lang, slug)}?then=${target}`);
    },
  });

  function run(q: string) {
    const trimmed = q.trim();
    if (trimmed.length < 2) return;
    setSubmitted(trimmed);
    request.reset();
    lookup.mutate(trimmed);
    // Keep the search in the URL: signing in with Google comes back here and repeats it.
    const url = new URL(window.location.href);
    url.searchParams.set("q", trimmed);
    window.history.replaceState(null, "", url);
  }

  // Back from Google sign-in (or a shared link) with ?q=: repeat that search once.
  useEffect(() => {
    if (started.current) return;
    started.current = true;
    if (initialQuery.trim().length >= 2) lookup.mutate(initialQuery.trim());
    // eslint-disable-next-line react-hooks/exhaustive-deps -- once, on arrival
  }, []);

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    run(query);
  }

  const result = lookup.data ?? null;
  const selected = result?.destinations.find((d) => d.slug === selectedSlug) ?? null;
  const areaLocation = result?.area ? locationLabel(lang, result.area) : "";
  const requestError = request.error instanceof ApiError ? request.error : null;

  return (
    <section
      aria-labelledby="finder-title"
      className={cn("grid overflow-hidden rounded-2xl border border-border bg-card shadow-2xs", embedKey && "lg:grid-cols-[minmax(0,1fr)_minmax(0,1.3fr)]")}
    >
      <div className="flex flex-col gap-4 p-5 sm:p-6">
        <h2 id="finder-title" className="font-display text-3xl leading-tight font-semibold tracking-tight text-foreground">
          {s.title}
        </h2>
        <form onSubmit={onSubmit} className="flex gap-2" role="search">
          <label htmlFor="finder-query" className="sr-only">
            {s.label}
          </label>
          <div className="relative flex-1">
            <Search className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
            <Input
              id="finder-query"
              type="search"
              autoComplete="off"
              enterKeyHint="search"
              maxLength={100}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={s.placeholder}
              className="h-11 rounded-xl bg-background pl-10 text-sm"
            />
          </div>
          <Button type="submit" className="h-11 rounded-xl px-5 font-semibold" disabled={lookup.isPending || query.trim().length < 2}>
            {lookup.isPending ? <LoaderCircle className="animate-spin" data-icon="inline-start" /> : null}
            {lookup.isPending ? s.searching : s.search}
          </Button>
        </form>

        <div aria-live="polite" className="flex flex-col gap-3">
          {!result && !lookup.isError && <p className="text-sm leading-relaxed text-muted-foreground">{s.hint}</p>}
          {lookup.isError && <p className="text-sm text-destructive">{googleLimitMessage(lookup.error, lang, googleLimit) ?? s.error}</p>}

          {result && result.destinations.length > 0 && (
            <ul className="flex flex-col gap-2">
              {result.destinations.map((d) => {
                const active = d.slug === (selected?.slug ?? "");
                const slug = lang === "en" ? d.slug_en : d.slug;
                const requested = d.origin === "requested";
                const location = locationLabel(lang, d);
                // A requested destination may still be preparing: its page waits, then goes on to the target.
                const href = (target: Target) =>
                  requested ? `${routes.destination(lang, slug)}?then=${target}` : target === "plan" ? routes.plan(lang, slug) : routes.places(lang, slug);
                return (
                  <li key={d.id}>
                    <div
                      className={cn(
                        "flex flex-col gap-3 rounded-xl border p-3.5 transition-colors",
                        active ? "border-foreground/70 bg-background" : "border-border hover:border-input",
                      )}
                    >
                      <button type="button" onClick={() => setSelectedSlug(d.slug)} className="flex items-start gap-2.5 text-left" aria-pressed={active}>
                        <MapPin className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
                        <span className="flex min-w-0 flex-col">
                          <span className="font-semibold text-foreground">{d.name}</span>
                          <span className="text-xs text-muted-foreground">
                            {[location, requested && s.requested].filter(Boolean).join(" · ")}
                          </span>
                        </span>
                      </button>
                      {active && d.country_code === CHINA && <ChinaNote text={s.chinaNote} />}
                      {active && <Actions seePlaces={s.seePlaces} plan={s.plan} placesHref={href("places")} planHref={href("plan")} />}
                    </div>
                  </li>
                );
              })}
            </ul>
          )}

          {result?.area && (
            <div className="flex flex-col gap-3 rounded-xl border border-foreground/70 bg-background p-3.5">
              <div className="flex items-start gap-2.5">
                <Sparkles className="mt-0.5 size-4 shrink-0 text-pine" aria-hidden />
                <span className="flex min-w-0 flex-col gap-1">
                  <span className="font-semibold text-foreground">
                    {result.area.name}
                    {areaLocation && areaLocation !== result.area.name && (
                      <span className="font-normal text-muted-foreground"> · {areaLocation}</span>
                    )}
                  </span>
                  <span className="text-xs font-medium tracking-wide text-pine-foreground uppercase">{s.newTitle}</span>
                  <span className="text-sm leading-relaxed text-muted-foreground">
                    {t(s.newHint, { name: result.area.name })}
                    {isAbroad(result.area) && ` ${s.abroadHint}`}
                  </span>
                </span>
              </div>
              {result.area.country_code === CHINA && <ChinaNote text={s.chinaNote} />}
              {!meLoading && !user ? (
                <SignInButton label={s.signIn} variant="outline" className="h-10 w-fit" />
              ) : (
                <div className="grid grid-cols-2 gap-2">
                  {(["places", "plan"] as const).map((target) => (
                    <Button
                      key={target}
                      variant={target === "plan" ? "default" : "outline"}
                      className="h-10 rounded-xl px-3 font-semibold"
                      disabled={request.isPending}
                      onClick={() => request.mutate({ placeId: result.area!.place_id, target })}
                    >
                      {request.isPending && request.variables?.target === target ? (
                        <LoaderCircle className="animate-spin" data-icon="inline-start" />
                      ) : target === "plan" ? (
                        <Route data-icon="inline-start" />
                      ) : (
                        <Compass data-icon="inline-start" />
                      )}
                      <span className="truncate">{target === "plan" ? s.plan : s.seePlaces}</span>
                    </Button>
                  ))}
                </div>
              )}
              {request.isError && (
                <p className="text-sm text-destructive">
                  {googleLimitMessage(requestError, lang, googleLimit) ??
                    (requestError?.code === "REQUEST_CAP" ? s.capReached : requestError?.code === "REQUEST_LIMIT" ? s.userLimit : s.error)}
                </p>
              )}
            </div>
          )}

          {result && !result.area && result.destinations.length === 0 && (
            <p className="text-sm leading-relaxed text-muted-foreground">
              {result.too_broad ? s.tooBroad : result.map_search ? t(s.notFound, { q: submitted }) : s.mapUnavailable}
            </p>
          )}
        </div>
      </div>

      {embedKey && (
        <iframe
          title={s.mapTitle}
          src={mapSrc(lang, result, selected)}
          loading="lazy"
          referrerPolicy="strict-origin-when-cross-origin"
          className="h-72 w-full border-0 bg-muted sm:h-80 lg:h-full lg:min-h-[22rem]"
        />
      )}
    </section>
  );
}

function ChinaNote({ text }: { text: string }) {
  return (
    <p className="flex items-start gap-2 rounded-xl bg-ochre-soft px-3 py-2 text-sm leading-relaxed text-foreground">
      <TriangleAlert className="mt-0.5 size-4 shrink-0 text-ochre" aria-hidden />
      {text}
    </p>
  );
}

function Actions({ seePlaces, plan, placesHref, planHref }: { seePlaces: string; plan: string; placesHref: string; planHref: string }) {
  return (
    <div className="grid grid-cols-2 gap-2">
      <Button asChild variant="outline" className="h-10 rounded-xl px-3 font-semibold">
        <Link href={placesHref}>
          <Compass data-icon="inline-start" />
          <span className="truncate">{seePlaces}</span>
        </Link>
      </Button>
      <Button asChild className="h-10 rounded-xl px-3 font-semibold">
        <Link href={planHref}>
          <Route data-icon="inline-start" />
          <span className="truncate">{plan}</span>
        </Link>
      </Button>
    </div>
  );
}
