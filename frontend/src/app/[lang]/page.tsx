import { Suspense } from "react";
import { connection } from "next/server";
import Link from "next/link";
import { ArrowUpRight, Sparkles } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { DestinationExplorer, DestinationExplorerSkeleton } from "@/features/destinations/components/DestinationExplorer";
import { fetchDestinations } from "@/features/destinations/api/destinations-api";
import type { TDestinationCard } from "@/features/destinations/types";
import type { TLocale } from "@/i18n/config";
import { getDictionary, type TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatNumber, monthName } from "@/lib/format";

export default async function HomePage({ params }: PageProps<"/[lang]">) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);

  return (
    <Container className="flex flex-col gap-12 pt-10 pb-8 sm:pt-14">
      <Suspense fallback={<HomeContentSkeleton dict={dict} />}>
        <HomeContent lang={lang} dict={dict} />
      </Suspense>
    </Container>
  );
}

async function HomeContent({ lang, dict }: { lang: TLocale; dict: TDictionary }) {
  await connection(); // Live data: render at request time, never during `next build`.
  const { items } = await fetchDestinations(lang, "");
  const currentMonth = new Date().getMonth() + 1;
  const published = items.filter((d) => d.status === "published");
  const inSeason = published.filter((d) => d.best_months.includes(currentMonth));
  const currentMonthLabel = monthName(lang, currentMonth, "long");

  return (
    <>
      <section className="grid gap-8 border-b border-border pb-10 lg:grid-cols-[minmax(0,1.45fr)_minmax(0,1fr)] lg:items-end lg:gap-12">
        <div className="flex flex-col gap-5">
          <div className="flex flex-wrap items-center gap-2.5">
            <span className="inline-flex items-center gap-2 rounded-lg border border-border bg-card px-2.5 py-1 font-mono text-xs font-medium tracking-wider uppercase text-muted-foreground">
              <span className="size-1.5 rounded-full bg-primary" aria-hidden />
              {dict.home.eyebrow}
            </span>
            <span className="font-mono text-xs text-muted-foreground tabular-nums">
              {t(dict.home.destinationCount, { count: formatNumber(lang, published.length) })}
            </span>
          </div>

          <h1 className="font-display text-4xl leading-[1.06] font-semibold tracking-tight text-foreground sm:text-5xl lg:text-6xl">
            {dict.home.title}
          </h1>

          <p className="max-w-[54ch] text-base leading-relaxed text-muted-foreground sm:text-lg">
            {dict.home.subtitle}
          </p>
        </div>

        {/* Seasonal field-guide ticket card */}
        {inSeason.length > 0 && (
          <SeasonalSpotlight
            lang={lang}
            monthLabel={currentMonthLabel}
            destinations={inSeason}
            dict={dict}
          />
        )}
      </section>

      <DestinationExplorer
        lang={lang}
        initialItems={items}
        currentMonth={currentMonth}
        strings={{
          searchLabel: dict.home.searchLabel,
          searchPlaceholder: dict.home.searchPlaceholder,
          clearSearch: dict.home.clearSearch,
          comingSoon: dict.home.comingSoon,
          bestTime: dict.home.bestTime,
          noResults: dict.home.noResults,
          noResultsHint: dict.home.noResultsHint,
          explore: dict.home.explore,
          allDestinations: dict.home.allDestinations,
          placeCount: dict.home.placeCount,
          placesUpdating: dict.home.placesUpdating,
          featuredLabel: dict.home.featuredLabel,
          inSeasonBadge: dict.home.inSeasonBadge,
          filterAll: dict.home.filterAll,
          filterSeason: dict.home.filterSeason,
          regionNorth: dict.home.regionNorth,
          regionCentral: dict.home.regionCentral,
          regionSouth: dict.home.regionSouth,
        }}
      />
    </>
  );
}

function SeasonalSpotlight({
  lang,
  monthLabel,
  destinations,
  dict,
}: {
  lang: TLocale;
  monthLabel: string;
  destinations: TDestinationCard[];
  dict: TDictionary;
}) {
  return (
    <aside className="rounded-2xl border border-border bg-card p-5 shadow-2xs">
      <div className="flex items-center justify-between gap-2">
        <span className="inline-flex items-center gap-1.5 rounded-md bg-pine-soft px-2 py-0.5 text-xs font-semibold text-pine-foreground">
          <Sparkles className="size-3.5 text-pine" aria-hidden />
          {t(dict.home.seasonCardTitle, { month: monthLabel })}
        </span>
        <span className="font-mono text-xs text-muted-foreground tabular-nums">
          {formatNumber(lang, destinations.length)}
        </span>
      </div>

      <p className="mt-2.5 text-sm text-muted-foreground">
        {t(dict.home.seasonCardSubtitle, { count: formatNumber(lang, destinations.length) })}
      </p>

      <ul className="ticket-divider mt-4 flex flex-wrap gap-1.5 pt-3.5">
        {destinations.slice(0, 6).map((destination) => (
          <li key={destination.id}>
            <Link
              href={routes.destination(lang, lang === "en" ? destination.slug_en : destination.slug)}
              className="group inline-flex items-center gap-1 rounded-lg border border-border bg-background px-2.5 py-1 text-xs font-medium text-foreground transition-colors hover:border-primary/40 hover:text-primary focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
            >
              {destination.name}
              <ArrowUpRight className="size-3 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:text-primary" aria-hidden />
            </Link>
          </li>
        ))}
      </ul>
    </aside>
  );
}

function HomeContentSkeleton({ dict }: { dict: TDictionary }) {
  return (
    <>
      <section className="grid gap-8 border-b border-border pb-10 lg:grid-cols-[minmax(0,1.45fr)_minmax(0,1fr)] lg:items-end lg:gap-12">
        <div className="flex flex-col gap-5">
          <span className="inline-flex w-fit items-center gap-2 rounded-lg border border-border bg-card px-2.5 py-1 font-mono text-xs font-medium tracking-wider uppercase text-muted-foreground">
            <span className="size-1.5 rounded-full bg-primary" aria-hidden />
            {dict.home.eyebrow}
          </span>
          <h1 className="font-display text-4xl leading-[1.06] font-semibold tracking-tight text-foreground sm:text-5xl lg:text-6xl">
            {dict.home.title}
          </h1>
          <p className="max-w-[54ch] text-base leading-relaxed text-muted-foreground sm:text-lg">
            {dict.home.subtitle}
          </p>
        </div>
        <div className="h-36 animate-pulse rounded-2xl bg-muted" aria-hidden />
      </section>
      <DestinationExplorerSkeleton />
    </>
  );
}
