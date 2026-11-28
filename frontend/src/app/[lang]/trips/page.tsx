import type { Metadata } from "next";
import { Suspense } from "react";
import { Container } from "@/components/layout/Container";
import { MyTrips } from "@/features/trips/components/MyTrips";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

type Props = PageProps<"/[lang]/trips">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang } = await params;
  const dict = await getDictionary(lang as TLocale);
  return { title: dict.trips.title, robots: { index: false } };
}

export default function TripsPage(props: Props) {
  return (
    <Container className="flex flex-col gap-8 pt-8 sm:pt-12">
      <Suspense fallback={null}>
        <Trips {...props} />
      </Suspense>
    </Container>
  );
}

async function Trips({ params }: Props) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);
  return (
    <>
      <div className="flex flex-col gap-2">
        <h1 className="font-display text-4xl font-semibold tracking-tight text-foreground sm:text-5xl">{dict.trips.title}</h1>
        <p className="text-base text-muted-foreground">{dict.trips.subtitle}</p>
      </div>
      <MyTrips
        lang={lang}
        strings={dict.trips}
        people={dict.trip.people}
        loadError={dict.trip.loadError}
        retry={dict.trip.retry}
        signIn={dict.auth.signIn}
      />
    </>
  );
}
