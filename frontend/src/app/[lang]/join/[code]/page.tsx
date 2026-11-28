import type { Metadata } from "next";
import { Suspense } from "react";
import { Container } from "@/components/layout/Container";
import { JoinInvite } from "@/features/group/components/JoinInvite";
import { joinStrings } from "@/features/group/strings";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

type Props = PageProps<"/[lang]/join/[code]">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang } = await params;
  const dict = await getDictionary(lang as TLocale);
  return { title: dict.join.metaTitle, robots: { index: false, follow: false } };
}

export default function JoinPage(props: Props) {
  return (
    <Container className="pt-10 sm:pt-16">
      <Suspense fallback={null}>
        <Join {...props} />
      </Suspense>
    </Container>
  );
}

async function Join({ params }: Props) {
  const { lang: rawLang, code } = await params;
  const lang = rawLang as TLocale;
  const dict = await getDictionary(lang);
  return <JoinInvite lang={lang} code={code} strings={joinStrings(dict)} />;
}
