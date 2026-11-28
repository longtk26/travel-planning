import type { Metadata } from "next";
import { Suspense } from "react";
import Link from "next/link";
import { notFound, permanentRedirect } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { fetchDestinationOverview } from "@/features/destinations/api/destinations-api";
import { fetchPlaces } from "@/features/places/api/places-api";
import { PlaceBrowser } from "@/features/places/components/PlaceBrowser";
import { PlaceCardSkeleton } from "@/features/places/components/PlaceCard";
import { filtersFromSearchParams, filtersToSearchParams } from "@/features/places/filters";
import { placeCardStrings } from "@/features/places/strings";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";

type Props = PageProps<"/[lang]/[destination]/places">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang, destination } = await params;
  const [overview, dict] = await Promise.all([
    fetchDestinationOverview(destination, lang),
    getDictionary(lang as TLocale),
  ]);
  if (!overview) return {};
  return {
    title: t(dict.places.title, { name: overview.name }),
    alternates: {
      canonical: routes.places(lang as TLocale, overview.seo.canonical_slug),
      languages: {
        vi: routes.places("vi", overview.seo.alternates.vi),
        en: routes.places("en", overview.seo.alternates.en),
      },
    },
  };
}

export default function PlacesPage(props: Props) {
  return (
    <Suspense fallback={<BrowseSkeleton />}>
      <Browse {...props} />
    </Suspense>
  );
}

async function Browse({ params, searchParams }: Props) {
  const { lang: rawLang, destination } = await params;
  const lang = rawLang as TLocale;
  const filters = filtersFromSearchParams(await searchParams);

  const [overview, dict] = await Promise.all([fetchDestinationOverview(destination, lang), getDictionary(lang)]);
  if (!overview) notFound();
  const slug = overview.seo.canonical_slug;
  if (destination !== slug) {
    permanentRedirect(routes.places(lang, slug, filtersToSearchParams(filters).toString()));
  }
  const firstPage = await fetchPlaces(slug, filters, 1, lang);

  return (
    <Container className="flex flex-col gap-8 pt-10 sm:pt-14">
      <div className="flex flex-col gap-4">
        <Link
          href={routes.destination(lang, slug)}
          className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {overview.name}
        </Link>
        <h1 className="text-4xl font-bold tracking-tight text-foreground sm:text-5xl">
          {t(dict.places.title, { name: overview.name })}
        </h1>
      </div>
      <PlaceBrowser
        lang={lang}
        destinationSlug={slug}
        initialFilters={filters}
        initialPage={firstPage}
        strings={{
          count: dict.places.count,
          locating: dict.places.locating,
          locationDenied: dict.places.locationDenied,
          loadMore: dict.places.loadMore,
          loading: dict.places.loading,
          empty: dict.places.empty,
          clearFilters: dict.places.clearFilters,
          error: dict.places.error,
          retry: dict.places.retry,
          card: placeCardStrings(dict),
          filters: {
            category: dict.places.category,
            allCategories: dict.places.allCategories,
            tags: dict.places.tags,
            openNow: dict.places.openNow,
            price: dict.places.price,
            priceAny: dict.places.priceAny,
            priceFree: dict.places.priceFree,
            priceUpTo: dict.places.priceUpTo,
            sort: dict.places.sort,
            sortScore: dict.places.sortScore,
            sortPrice: dict.places.sortPrice,
            sortDistance: dict.places.sortDistance,
            categories: dict.categories,
            tagLabels: dict.tags,
          },
        }}
      />
    </Container>
  );
}

function BrowseSkeleton() {
  return (
    <Container className="flex flex-col gap-8 pt-10 sm:pt-14" aria-hidden>
      <div className="h-12 w-2/3 animate-pulse rounded-2xl bg-muted" />
      <div className="flex gap-2">
        {Array.from({ length: 6 }, (_, i) => (
          <div key={i} className="h-9 w-24 animate-pulse rounded-full bg-muted" />
        ))}
      </div>
      <ul className="grid gap-4 md:grid-cols-2">
        {Array.from({ length: 6 }, (_, i) => (
          <li key={i}>
            <PlaceCardSkeleton />
          </li>
        ))}
      </ul>
    </Container>
  );
}
