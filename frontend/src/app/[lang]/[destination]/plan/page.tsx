import type { Metadata } from "next";
import { Suspense } from "react";
import Link from "next/link";
import { notFound, permanentRedirect } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { fetchDestinationOverview } from "@/features/destinations/api/destinations-api";
import { RememberDestination } from "@/features/destinations/components/RememberDestination";
import { TripSetupWizard } from "@/features/trips/components/TripSetupWizard";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";

type Props = PageProps<"/[lang]/[destination]/plan">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang, destination } = await params;
  const [overview, dict] = await Promise.all([fetchDestinationOverview(destination, lang), getDictionary(lang as TLocale)]);
  if (!overview) return {};
  return {
    title: t(dict.plan.metaTitle, { name: overview.name }),
    robots: { index: false },
  };
}

export default function PlanPage(props: Props) {
  return (
    <Suspense fallback={<PlanSkeleton />}>
      <Plan {...props} />
    </Suspense>
  );
}

async function Plan({ params }: Props) {
  const { lang: rawLang, destination } = await params;
  const lang = rawLang as TLocale;
  const [overview, dict] = await Promise.all([fetchDestinationOverview(destination, lang), getDictionary(lang)]);
  if (!overview) notFound();
  const slug = overview.seo.canonical_slug;
  if (destination !== slug) permanentRedirect(routes.plan(lang, slug));

  return (
    <Container className="flex flex-col gap-8 pt-8 pb-4 sm:pt-12">
      {overview.origin === "requested" && <RememberDestination slug={slug} />}
      <div className="flex flex-col gap-4">
        <Link
          href={routes.destination(lang, slug)}
          className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {t(dict.plan.back, { name: overview.name })}
        </Link>
        <h1 className="font-display text-4xl font-semibold tracking-tight text-foreground sm:text-5xl">
          {t(dict.plan.title, { name: overview.name })}
        </h1>
        <p className="max-w-[60ch] text-base leading-relaxed text-muted-foreground sm:text-lg">{dict.plan.subtitle}</p>
      </div>
      <TripSetupWizard
        lang={lang}
        destination={{ slug, name: overview.name }}
        strings={{ ...dict.plan, categories: dict.categories }}
      />
    </Container>
  );
}

function PlanSkeleton() {
  return (
    <Container className="flex flex-col gap-8 pt-8 sm:pt-12" aria-hidden>
      <div className="h-4 w-32 animate-pulse rounded-md bg-muted" />
      <div className="h-12 w-2/3 animate-pulse rounded-xl bg-muted" />
      <div className="grid gap-8 lg:grid-cols-[minmax(0,1.5fr)_minmax(0,0.85fr)]">
        <div className="h-96 animate-pulse rounded-2xl bg-muted" />
        <div className="h-64 animate-pulse rounded-2xl bg-muted" />
      </div>
    </Container>
  );
}
