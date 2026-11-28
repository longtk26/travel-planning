import type { Metadata } from "next";
import { Suspense } from "react";
import { Container } from "@/components/layout/Container";
import { TripPlanner } from "@/features/trips/components/TripPlanner";
import { tripStrings } from "@/features/trips/strings";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

type Props = PageProps<"/[lang]/trips/[tripId]">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang } = await params;
  const dict = await getDictionary(lang as TLocale);
  // Trips are private (edit-token cookie): never indexed.
  return { title: dict.trip.eyebrow, robots: { index: false, follow: false } };
}

export default function TripPage(props: Props) {
  return (
    <Container className="pt-8 sm:pt-12">
      <Suspense fallback={null}>
        <Trip {...props} />
      </Suspense>
    </Container>
  );
}

/**
 * The trip loads in the browser: its edit-token cookie is scoped to the trips API, so only the browser's
 * same-origin API calls carry it.
 */
async function Trip({ params, searchParams }: Props) {
  const [{ lang: rawLang, tripId }, query] = await Promise.all([params, searchParams]);
  const lang = rawLang as TLocale;
  const dict = await getDictionary(lang);
  const add = typeof query.add === "string" ? query.add : null;
  return (
    <TripPlanner
      lang={lang}
      tripId={tripId}
      autoGenerate={query.generate === "1"}
      addPlaceId={add}
      strings={tripStrings(dict)}
    />
  );
}
