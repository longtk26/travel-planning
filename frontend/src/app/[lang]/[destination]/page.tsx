import type { Metadata } from "next";
import { Suspense, type ReactNode } from "react";
import Link from "next/link";
import { notFound, permanentRedirect, redirect } from "next/navigation";
import { ArrowRight, BedDouble, BusFront, CalendarDays, CloudRain, Compass, MapPin, Route, Sparkles, Wallet } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { Button } from "@/components/ui/button";
import { fetchDestinationOverview } from "@/features/destinations/api/destinations-api";
import { getDestinationArt } from "@/features/destinations/art";
import { DestinationVisual } from "@/features/destinations/components/DestinationVisual";
import { PreparingDestination } from "@/features/destinations/components/PreparingDestination";
import { RememberDestination } from "@/features/destinations/components/RememberDestination";
import { WeatherStrip } from "@/features/destinations/components/WeatherStrip";
import { formatCoordinates, locationLabel } from "@/features/destinations/format";
import type { TDestinationOverview } from "@/features/destinations/types";
import { PlaceCard } from "@/features/places/components/PlaceCard";
import { placeCardStrings } from "@/features/places/strings";
import type { TLocale } from "@/i18n/config";
import { getDictionary, type TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatMonthRange, formatNumber, formatVnd, monthName } from "@/lib/format";

type Params = PageProps<"/[lang]/[destination]">["params"];
type SearchParams = PageProps<"/[lang]/[destination]">["searchParams"];

export async function generateMetadata({ params }: { params: Params }): Promise<Metadata> {
  const { lang, destination } = await params;
  const overview = await fetchDestinationOverview(destination, lang);
  if (!overview) return {};
  return {
    title: overview.seo.title,
    description: overview.seo.description,
    alternates: {
      canonical: routes.destination(lang as TLocale, overview.seo.canonical_slug),
      languages: {
        vi: routes.destination("vi", overview.seo.alternates.vi),
        en: routes.destination("en", overview.seo.alternates.en),
      },
    },
    openGraph: overview.hero_image_url ? { images: [overview.hero_image_url] } : undefined,
  };
}

export default function DestinationPage({ params, searchParams }: { params: Params; searchParams: SearchParams }) {
  return (
    <Suspense fallback={<OverviewSkeleton />}>
      <Overview params={params} searchParams={searchParams} />
    </Suspense>
  );
}

async function Overview({ params, searchParams }: { params: Params; searchParams: SearchParams }) {
  const { lang: rawLang, destination } = await params;
  const lang = rawLang as TLocale;
  const [overview, dict] = await Promise.all([fetchDestinationOverview(destination, lang), getDictionary(lang)]);
  if (!overview) notFound();
  const thenParam = (await searchParams).then;
  const then = thenParam === "places" || thenParam === "plan" ? thenParam : null;
  // One URL per language for SEO: /da-lat (vi) and /en/dalat (en).
  if (destination !== overview.seo.canonical_slug) {
    const query = then ? `?then=${then}` : "";
    permanentRedirect(routes.destination(lang, overview.seo.canonical_slug) + query);
  }

  const slug = overview.seo.canonical_slug;
  const requested = overview.origin === "requested";
  // Asked for from the homepage finder: once prepared, go straight to what the traveller chose.
  if (then && overview.prep_state === "ready") {
    redirect(then === "plan" ? routes.plan(lang, slug) : routes.places(lang, slug));
  }
  if (requested && overview.prep_state !== "ready") {
    return (
      <Container className="pt-8 sm:pt-12">
        <RememberDestination slug={slug} />
        <PreparingDestination lang={lang} overview={overview} then={then} strings={dict.destination.requested} googleLimit={dict.googleLimit} />
      </Container>
    );
  }
  const currentMonth = new Date().getMonth() + 1;
  const inSeason = overview.best_months.includes(currentMonth);
  const currentWeather = overview.typical_weather.find((w) => w.month === currentMonth) ?? null;
  const art = getDestinationArt(overview.slug);
  const location = locationLabel(lang, overview);

  const facts: { icon: ReactNode; label: string; value: string; hint?: string }[] = [];
  if (overview.best_months.length > 0) {
    facts.push({
      icon: <CalendarDays className="size-4 text-primary" />,
      label: dict.destination.bestTime,
      value: formatMonthRange(lang, overview.best_months),
    });
  }
  if (overview.budget_per_person_per_day.max_vnd > 0) {
    facts.push({
      icon: <Wallet className="size-4 text-primary" />,
      label: dict.destination.budget,
      value: `${formatVnd(overview.budget_per_person_per_day.min_vnd)} – ${formatVnd(overview.budget_per_person_per_day.max_vnd)}`,
      hint: dict.destination.budgetHint,
    });
  }
  if (currentWeather) {
    facts.push({
      icon: <CloudRain className="size-4 text-monsoon" />,
      label: t(dict.destination.thisMonthWeather, { month: monthName(lang, currentMonth, "long") }),
      value: `${Math.round(currentWeather.temp_min_c)}–${Math.round(currentWeather.temp_max_c)}°C · ${formatNumber(lang, currentWeather.rainfall_mm)} mm`,
    });
  }
  if (overview.place_count > 0) {
    facts.push({
      icon: <Compass className="size-4 text-pine" />,
      label: dict.destination.seePlaces,
      value: t(dict.destination.placeCount, { count: formatNumber(lang, overview.place_count) }),
    });
  }

  const anchors: { href: string; label: string }[] = [
    ...(overview.intro ? [{ href: "#overview", label: dict.destination.overview }] : []),
    ...(overview.typical_weather.length > 0 ? [{ href: "#weather", label: dict.destination.weather }] : []),
    { href: "#top-places", label: dict.destination.topPlaces },
    ...(overview.top_areas.length > 0 ? [{ href: "#areas", label: dict.destination.areas }] : []),
  ];

  return (
    <div className="flex flex-col gap-16 pt-8 sm:pt-12">
      {requested && <RememberDestination slug={slug} />}
      {/* Magazine cover hero */}
      <Container className="flex flex-col gap-8">
        <div className="grid items-center gap-8 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,1.1fr)] lg:gap-12">
          <div className="flex flex-col gap-5">
            <div className="flex flex-wrap items-center gap-2">
              {location && (
                <span className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-card px-2.5 py-1 text-xs font-medium text-muted-foreground">
                  <MapPin className="size-3.5 text-primary" aria-hidden />
                  {location}
                </span>
              )}
              <span className="font-mono text-xs tracking-wider uppercase text-muted-foreground/80">
                {requested
                  ? formatCoordinates(overview.center.lat, overview.center.lng)
                  : art.coords}
              </span>
              {inSeason && (
                <span className="inline-flex items-center gap-1.5 rounded-lg bg-pine-soft px-2.5 py-1 text-xs font-semibold text-pine-foreground">
                  <Sparkles className="size-3.5 text-pine" aria-hidden />
                  {dict.destination.inSeason}
                </span>
              )}
              {requested && (
                <span
                  title={dict.destination.requested.badgeHint}
                  className="inline-flex items-center gap-1.5 rounded-lg bg-muted px-2.5 py-1 text-xs font-medium text-muted-foreground"
                >
                  <Sparkles className="size-3.5" aria-hidden />
                  {dict.destination.requested.badge}
                </span>
              )}
            </div>

            <h1 className="font-display text-5xl leading-[1.04] font-semibold tracking-tight text-foreground sm:text-6xl">
              {overview.name}
            </h1>

            <p className="max-w-[50ch] text-lg leading-relaxed text-muted-foreground sm:text-xl">
              {overview.tagline}
            </p>

            <div className="flex flex-col gap-2.5 pt-1 sm:flex-row sm:flex-wrap sm:items-center sm:gap-3">
              <Button asChild size="lg" className="h-11 w-full rounded-xl px-5 text-sm font-semibold sm:w-auto">
                <Link href={routes.plan(lang, slug)}>
                  <Route data-icon="inline-start" />
                  {dict.destination.planTrip}
                </Link>
              </Button>
              <div className={requested ? "flex" : "grid grid-cols-3 gap-2 sm:flex sm:flex-wrap sm:items-center"}>
                <Button asChild variant="outline" size="lg" className="h-11 rounded-xl px-3 text-xs font-semibold sm:px-5 sm:text-sm">
                  <Link href={routes.places(lang, slug)}>
                    <Compass data-icon="inline-start" className="hidden text-primary sm:inline" />
                    <span className="truncate">{dict.destination.seePlaces}</span>
                  </Link>
                </Button>
                {!requested && (
                  <>
                    <Button asChild variant="outline" size="lg" className="h-11 rounded-xl px-3 text-xs font-semibold sm:border-transparent sm:bg-transparent sm:px-4 sm:text-sm sm:shadow-none">
                      <Link href={routes.transport(lang, slug)} title={dict.transport.seeTransportHint}>
                        <BusFront data-icon="inline-start" className="shrink-0 text-monsoon" />
                        <span className="truncate">{dict.transport.eyebrow}</span>
                      </Link>
                    </Button>
                    <Button asChild variant="outline" size="lg" className="h-11 rounded-xl px-3 text-xs font-semibold sm:border-transparent sm:bg-transparent sm:px-4 sm:text-sm sm:shadow-none">
                      <Link href={routes.stays(lang, slug)}>
                        <BedDouble data-icon="inline-start" className="shrink-0 text-pine" />
                        <span className="truncate">{dict.stay.seeStays}</span>
                      </Link>
                    </Button>
                  </>
                )}
              </div>
            </div>
          </div>

          <div className="rounded-2xl border border-border bg-card p-2.5 shadow-2xs">
            <DestinationVisual
              name={overview.name}
              slug={overview.slug}
              imageUrl={overview.hero_image_url}
              priority
              className="aspect-4/3 lg:aspect-5/4"
            />
          </div>
        </div>

        {/* Ticket-stub At-a-Glance Dossier Strip */}
        {facts.length > 0 && (
          <dl className="grid divide-y divide-dashed divide-border rounded-2xl border border-border bg-card sm:grid-cols-2 sm:divide-y-0 lg:grid-cols-4 lg:divide-x">
            {facts.map((fact) => (
              <div key={fact.label} className="flex flex-col gap-1.5 p-5">
                <dt className="flex items-center gap-2 text-xs font-medium text-muted-foreground">
                  <span aria-hidden>{fact.icon}</span>
                  {fact.label}
                </dt>
                <dd className="font-mono text-sm font-semibold tabular-nums text-foreground sm:text-base">
                  {fact.value}
                </dd>
                {fact.hint && <dd className="text-xs text-muted-foreground">{fact.hint}</dd>}
              </div>
            ))}
          </dl>
        )}

        {/* Section jump nav */}
        {anchors.length > 1 && (
          <nav aria-label={overview.name} className="-mx-4 flex gap-2 overflow-x-auto border-b border-border px-4 pb-4 sm:mx-0 sm:px-0">
            {anchors.map((item) => (
              <a
                key={item.href}
                href={item.href}
                className="inline-flex h-8 shrink-0 items-center rounded-lg border border-border bg-card px-3 text-xs font-medium text-muted-foreground transition-colors hover:border-primary/40 hover:text-foreground"
              >
                {item.label}
              </a>
            ))}
          </nav>
        )}
      </Container>

      {/* Editorial overview + itinerary preview */}
      {overview.intro && (
        <Container id="overview" className="scroll-mt-24 grid gap-8 lg:grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)] lg:items-start lg:gap-14">
          <div className="flex flex-col gap-3">
            <span className="font-mono text-xs font-medium tracking-wider uppercase text-primary">
              {dict.destination.overview}
            </span>
            <p className="max-w-[64ch] text-base leading-relaxed text-foreground sm:text-lg">{overview.intro}</p>
          </div>

          <aside className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-5 shadow-2xs">
            <span className="font-display text-lg font-semibold text-foreground">{dict.destination.planTrip}</span>
            <p className="text-sm leading-relaxed text-muted-foreground">{dict.destination.planTripHint}</p>
            <div className="ticket-divider pt-3">
              <Link
                href={routes.plan(lang, slug)}
                className="inline-flex items-center gap-1.5 text-sm font-semibold text-primary transition-colors hover:text-primary/80"
              >
                {dict.destination.planTripCta}
                <ArrowRight className="size-4" aria-hidden />
              </Link>
            </div>
          </aside>
        </Container>
      )}

      {/* Weather strip */}
      {overview.typical_weather.length > 0 && (
        <Container id="weather" className="scroll-mt-24 flex flex-col gap-6">
          <SectionHeading title={dict.destination.weather} hint={dict.destination.weatherHint} />
          <WeatherStrip
            lang={lang}
            weather={overview.typical_weather}
            bestMonths={overview.best_months}
            rainLabel={dict.destination.rain}
            currentMonth={currentMonth}
          />
        </Container>
      )}

      <TopPlaces lang={lang} slug={slug} overview={overview} dict={dict} />

      {/* Neighborhoods / Areas */}
      {overview.top_areas.length > 0 && (
        <Container id="areas" className="scroll-mt-24 flex flex-col gap-6">
          <SectionHeading title={dict.destination.areas} />
          <dl className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {overview.top_areas.map((area, index) => (
              <div
                key={area.name}
                className="flex flex-col gap-2 rounded-2xl border border-border bg-card p-5"
              >
                <span className="font-mono text-xs font-medium text-primary tabular-nums">
                  {String(index + 1).padStart(2, "0")}
                </span>
                <dt className="font-display text-xl font-semibold text-foreground">{area.name}</dt>
                <dd className="text-sm leading-relaxed text-muted-foreground">{area.description}</dd>
              </div>
            ))}
          </dl>
        </Container>
      )}
    </div>
  );
}

function TopPlaces({ lang, slug, overview, dict }: { lang: TLocale; slug: string; overview: TDestinationOverview; dict: TDictionary }) {
  const strings = placeCardStrings(dict);
  return (
    <section id="top-places" className="scroll-mt-20 border-y border-border bg-muted/55 py-16">
      <Container className="flex flex-col gap-8">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <SectionHeading title={dict.destination.topPlaces} hint={dict.destination.topPlacesHint} />
          <Link
            href={routes.places(lang, slug)}
            className="inline-flex items-center gap-1.5 rounded-xl border border-border bg-card px-4 py-2 text-sm font-semibold text-primary transition-colors hover:border-primary/40 hover:bg-secondary/40"
          >
            {dict.destination.seeAll}
            <ArrowRight className="size-4" aria-hidden />
          </Link>
        </div>
        {overview.top_places.length === 0 ? (
          <p className="rounded-2xl border border-dashed border-border bg-card/60 p-8 text-sm text-muted-foreground">
            {dict.destination.noTopPlaces}
          </p>
        ) : (
          <ol className="grid gap-4 md:grid-cols-2">
            {overview.top_places.map((place, index) => (
              <li key={place.id}>
                <PlaceCard lang={lang} destinationSlug={slug} place={place} strings={strings} rank={index + 1} />
              </li>
            ))}
          </ol>
        )}
      </Container>
    </section>
  );
}

function SectionHeading({ title, hint }: { title: string; hint?: string }) {
  return (
    <div className="flex flex-col gap-1.5">
      <h2 className="font-display text-2xl font-semibold tracking-tight text-foreground sm:text-3xl">{title}</h2>
      {hint && <p className="text-sm text-muted-foreground sm:text-base">{hint}</p>}
    </div>
  );
}

function OverviewSkeleton() {
  return (
    <Container className="flex flex-col gap-8 pt-8 sm:pt-12" aria-hidden>
      <div className="h-4 w-32 animate-pulse rounded-md bg-muted" />
      <div className="grid gap-8 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,1.1fr)] lg:gap-12">
        <div className="flex flex-col gap-4 pt-4">
          <div className="h-6 w-36 animate-pulse rounded-lg bg-muted" />
          <div className="h-14 w-2/3 animate-pulse rounded-xl bg-muted" />
          <div className="h-6 w-full animate-pulse rounded-lg bg-muted" />
          <div className="mt-2 h-11 w-44 animate-pulse rounded-xl bg-muted" />
        </div>
        <div className="aspect-4/3 animate-pulse rounded-2xl bg-muted lg:aspect-5/4" />
      </div>
      <div className="h-24 animate-pulse rounded-2xl bg-muted" />
    </Container>
  );
}
