import type { Metadata } from "next";
import { Suspense, type ReactNode } from "react";
import Link from "next/link";
import { notFound, permanentRedirect } from "next/navigation";
import { ArrowRight, CalendarDays, Wallet } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { Button } from "@/components/ui/button";
import { fetchDestinationOverview } from "@/features/destinations/api/destinations-api";
import { DestinationVisual } from "@/features/destinations/components/DestinationVisual";
import { WeatherStrip } from "@/features/destinations/components/WeatherStrip";
import type { TDestinationOverview } from "@/features/destinations/types";
import { PlaceCard } from "@/features/places/components/PlaceCard";
import { placeCardStrings } from "@/features/places/strings";
import type { TLocale } from "@/i18n/config";
import { getDictionary, type TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatMonthRange, formatNumber, formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";

type Params = PageProps<"/[lang]/[destination]">["params"];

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

export default function DestinationPage({ params }: { params: Params }) {
  return (
    <Suspense fallback={<OverviewSkeleton />}>
      <Overview params={params} />
    </Suspense>
  );
}

async function Overview({ params }: { params: Params }) {
  const { lang: rawLang, destination } = await params;
  const lang = rawLang as TLocale;
  const [overview, dict] = await Promise.all([fetchDestinationOverview(destination, lang), getDictionary(lang)]);
  if (!overview) notFound();
  // One URL per language for SEO: /da-lat (vi) and /en/dalat (en).
  if (destination !== overview.seo.canonical_slug) {
    permanentRedirect(routes.destination(lang, overview.seo.canonical_slug));
  }
  const slug = overview.seo.canonical_slug;

  return (
    <div className="flex flex-col gap-20 pt-10 sm:pt-14">
      <Container
        className={cn(
          "grid items-center gap-8",
          overview.hero_image_url && "lg:grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)] lg:gap-14",
        )}
      >
        <div className="flex max-w-3xl flex-col gap-5">
          <p className="text-sm text-muted-foreground">
            {overview.province}
            {overview.place_count > 0 && (
              <>
                <span aria-hidden> · </span>
                {t(dict.destination.placeCount, { count: formatNumber(lang, overview.place_count) })}
              </>
            )}
          </p>
          <h1 className="text-5xl font-bold tracking-tight text-foreground sm:text-6xl">{overview.name}</h1>
          <p className="text-xl text-muted-foreground">{overview.tagline}</p>
          <div className="flex flex-wrap gap-3 pt-2">
            <Button asChild size="lg" className="h-11 rounded-full px-5 text-base">
              <Link href={routes.places(lang, slug)}>
                {dict.destination.seePlaces}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
            <Button variant="outline" size="lg" className="h-11 rounded-full px-5 text-base" disabled>
              {dict.destination.planTrip}
              <span className="rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground">{dict.destination.soon}</span>
            </Button>
          </div>
        </div>
        {/* Without a curated hero image the header is text only (no placeholder panel repeating the name). */}
        {overview.hero_image_url && (
          <DestinationVisual name={overview.name} imageUrl={overview.hero_image_url} priority className="aspect-4/3 lg:aspect-5/4" />
        )}
      </Container>

      <Container className="grid gap-10 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)] lg:gap-16">
        {overview.intro && <p className="max-w-[65ch] text-lg leading-relaxed text-foreground">{overview.intro}</p>}
        <dl className="flex flex-col gap-6">
          {overview.best_months.length > 0 && (
            <Fact icon={<CalendarDays className="size-5" />} label={dict.destination.bestTime}>
              {formatMonthRange(lang, overview.best_months)}
            </Fact>
          )}
          {overview.budget_per_person_per_day.max_vnd > 0 && (
            <Fact icon={<Wallet className="size-5" />} label={dict.destination.budget} hint={dict.destination.budgetHint}>
              {formatVnd(overview.budget_per_person_per_day.min_vnd)} - {formatVnd(overview.budget_per_person_per_day.max_vnd)}
            </Fact>
          )}
        </dl>
      </Container>

      {overview.typical_weather.length > 0 && (
        <Container className="flex flex-col gap-6">
          <SectionHeading title={dict.destination.weather} hint={dict.destination.weatherHint} />
          <WeatherStrip
            lang={lang}
            weather={overview.typical_weather}
            bestMonths={overview.best_months}
            rainLabel={dict.destination.rain}
          />
        </Container>
      )}

      <TopPlaces lang={lang} slug={slug} overview={overview} dict={dict} />

      {overview.top_areas.length > 0 && (
        <Container className="flex flex-col gap-6">
          <SectionHeading title={dict.destination.areas} />
          <dl className="grid gap-x-12 gap-y-6 sm:grid-cols-2">
            {overview.top_areas.map((area) => (
              <div key={area.name} className="flex flex-col gap-1 border-t border-border pt-4">
                <dt className="font-semibold text-foreground">{area.name}</dt>
                <dd className="text-muted-foreground">{area.description}</dd>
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
    <section className="bg-muted/60 py-16">
      <Container className="flex flex-col gap-8">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <SectionHeading title={dict.destination.topPlaces} hint={dict.destination.topPlacesHint} />
          <Link href={routes.places(lang, slug)} className="inline-flex items-center gap-2 font-semibold text-primary hover:underline">
            {dict.destination.seeAll}
            <ArrowRight className="size-4" aria-hidden />
          </Link>
        </div>
        {overview.top_places.length === 0 ? (
          <p className="text-muted-foreground">{dict.destination.noTopPlaces}</p>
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
      <h2 className="text-2xl font-bold tracking-tight text-foreground sm:text-3xl">{title}</h2>
      {hint && <p className="text-muted-foreground">{hint}</p>}
    </div>
  );
}

function Fact({ icon, label, hint, children }: { icon: ReactNode; label: string; hint?: string; children: ReactNode }) {
  return (
    <div className="flex gap-4">
      <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-secondary text-secondary-foreground" aria-hidden>
        {icon}
      </span>
      <div className="flex flex-col gap-0.5">
        <dt className="text-sm text-muted-foreground">{label}</dt>
        <dd className="text-lg font-semibold tabular-nums text-foreground">{children}</dd>
        {hint && <dd className="text-sm text-muted-foreground">{hint}</dd>}
      </div>
    </div>
  );
}

function OverviewSkeleton() {
  return (
    <Container className="grid gap-8 pt-10 sm:pt-14 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)] lg:gap-14" aria-hidden>
      <div className="flex flex-col gap-4 pt-6">
        <div className="h-4 w-24 animate-pulse rounded-full bg-muted" />
        <div className="h-14 w-2/3 animate-pulse rounded-2xl bg-muted" />
        <div className="h-6 w-full animate-pulse rounded-full bg-muted" />
        <div className="mt-2 h-11 w-48 animate-pulse rounded-full bg-muted" />
      </div>
      <div className="aspect-4/3 animate-pulse rounded-2xl bg-muted lg:aspect-5/4" />
    </Container>
  );
}
