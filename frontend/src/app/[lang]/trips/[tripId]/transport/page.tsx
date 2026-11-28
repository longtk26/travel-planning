import type { Metadata } from "next";
import { Suspense } from "react";
import { Container } from "@/components/layout/Container";
import { TripTransportPlanner } from "@/features/transport/components/TripTransportPlanner";
import { transportStrings } from "@/features/transport/strings";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

type Props = PageProps<"/[lang]/trips/[tripId]/transport">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang } = await params;
  const dict = await getDictionary(lang as TLocale);
  // Trips are private (edit-token cookie): never indexed.
  return { title: dict.transport.trip.metaTitle, robots: { index: false, follow: false } };
}

export default function TripTransportPage(props: Props) {
  return (
    <Container className="pt-8 sm:pt-12">
      <Suspense fallback={null}>
        <TripTransport {...props} />
      </Suspense>
    </Container>
  );
}

async function TripTransport({ params }: Props) {
  const { lang: rawLang, tripId } = await params;
  const lang = rawLang as TLocale;
  const [dict, dictVi] = await Promise.all([getDictionary(lang), getDictionary("vi")]);
  return (
    <TripTransportPlanner
      lang={lang}
      tripId={tripId}
      strings={transportStrings(dict)}
      stringsVi={transportStrings(dictVi)}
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
