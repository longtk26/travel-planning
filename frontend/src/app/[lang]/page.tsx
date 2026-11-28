import { Suspense } from "react";
import { connection } from "next/server";
import { Container } from "@/components/layout/Container";
import { DestinationExplorer, DestinationExplorerSkeleton } from "@/features/destinations/components/DestinationExplorer";
import { fetchDestinations } from "@/features/destinations/api/destinations-api";
import type { TLocale } from "@/i18n/config";
import { getDictionary, type TDictionary } from "@/i18n/get-dictionary";

export default async function HomePage({ params }: PageProps<"/[lang]">) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);

  return (
    <Container className="flex flex-col gap-12 pt-14 pb-8 sm:pt-20">
      <div className="flex max-w-2xl flex-col gap-4">
        <h1 className="text-4xl font-bold tracking-tight text-foreground sm:text-5xl lg:text-6xl">{dict.home.title}</h1>
        <p className="max-w-[52ch] text-lg text-muted-foreground">{dict.home.subtitle}</p>
      </div>
      <Suspense fallback={<DestinationExplorerSkeleton />}>
        <Destinations lang={lang} dict={dict} />
      </Suspense>
    </Container>
  );
}

async function Destinations({ lang, dict }: { lang: TLocale; dict: TDictionary }) {
  await connection(); // Live data: render at request time, never during `next build`.
  const { items } = await fetchDestinations(lang, "");
  return (
    <DestinationExplorer
      lang={lang}
      initialItems={items}
      strings={{
        searchLabel: dict.home.searchLabel,
        searchPlaceholder: dict.home.searchPlaceholder,
        comingSoon: dict.home.comingSoon,
        bestTime: dict.home.bestTime,
        noResults: dict.home.noResults,
        noResultsHint: dict.home.noResultsHint,
        explore: dict.home.explore,
        allDestinations: dict.home.allDestinations,
        placeCount: dict.home.placeCount,
        placesUpdating: dict.home.placesUpdating,
      }}
    />
  );
}
