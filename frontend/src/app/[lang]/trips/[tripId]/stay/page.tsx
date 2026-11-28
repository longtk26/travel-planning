import type { Metadata } from "next";
import { Suspense } from "react";
import { Container } from "@/components/layout/Container";
import { TripStayPlanner } from "@/features/stays/components/TripStayPlanner";
import { stayStrings } from "@/features/stays/strings";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

type Props = PageProps<"/[lang]/trips/[tripId]/stay">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang } = await params;
  const dict = await getDictionary(lang as TLocale);
  // Trips are private (edit-token cookie): never indexed.
  return { title: dict.stay.trip.metaTitle, robots: { index: false, follow: false } };
}

export default function TripStayPage(props: Props) {
  return (
    <Container className="pt-8 sm:pt-12">
      <Suspense fallback={null}>
        <TripStay {...props} />
      </Suspense>
    </Container>
  );
}

async function TripStay({ params }: Props) {
  const { lang: rawLang, tripId } = await params;
  const lang = rawLang as TLocale;
  const [dict, dictVi] = await Promise.all([getDictionary(lang), getDictionary("vi")]);
  return (
    <TripStayPlanner
      lang={lang}
      tripId={tripId}
      strings={stayStrings(dict)}
      stringsVi={stayStrings(dictVi)}
      common={{
        notFound: dict.trip.notFound,
        notFoundHint: dict.trip.notFoundHint,
        loadError: dict.trip.loadError,
        retry: dict.trip.retry,
        people: dict.trip.people,
      }}
      workspace={dict.trip.workspace}
    />
  );
}
