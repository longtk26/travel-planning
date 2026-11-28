import type { Metadata } from "next";
import { Suspense } from "react";
import { Container } from "@/components/layout/Container";
import { GroupPage } from "@/features/group/components/GroupPage";
import { groupStrings } from "@/features/group/strings";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

type Props = PageProps<"/[lang]/trips/[tripId]/group">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang } = await params;
  const dict = await getDictionary(lang as TLocale);
  return { title: dict.group.metaTitle, robots: { index: false, follow: false } };
}

export default function TripGroupPage(props: Props) {
  return (
    <Container className="pt-8 sm:pt-12">
      <Suspense fallback={null}>
        <Group {...props} />
      </Suspense>
    </Container>
  );
}

/** Loads in the browser: the session cookie identifies the member. */
async function Group({ params }: Props) {
  const { lang: rawLang, tripId } = await params;
  const lang = rawLang as TLocale;
  const dict = await getDictionary(lang);
  return <GroupPage lang={lang} tripId={tripId} strings={groupStrings(dict)} />;
}
