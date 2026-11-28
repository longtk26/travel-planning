import type { Metadata } from "next";
import { Suspense } from "react";
import { Container } from "@/components/layout/Container";
import { CostsPage } from "@/features/group/components/CostsPage";
import { costStrings } from "@/features/group/strings";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

type Props = PageProps<"/[lang]/trips/[tripId]/costs">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang } = await params;
  const dict = await getDictionary(lang as TLocale);
  return { title: dict.costs.metaTitle, robots: { index: false, follow: false } };
}

export default function TripCostsPage(props: Props) {
  return (
    <Container className="pt-8 sm:pt-12">
      <Suspense fallback={null}>
        <Costs {...props} />
      </Suspense>
    </Container>
  );
}

/** Loads in the browser: the session cookie identifies the member. */
async function Costs({ params }: Props) {
  const { lang: rawLang, tripId } = await params;
  const lang = rawLang as TLocale;
  const dict = await getDictionary(lang);
  return <CostsPage lang={lang} tripId={tripId} strings={costStrings(dict)} />;
}
