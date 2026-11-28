import type { Metadata } from "next";
import { Suspense } from "react";
import Link from "next/link";
import { notFound, permanentRedirect } from "next/navigation";
import { connection } from "next/server";
import { ArrowLeft, Route } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { Button } from "@/components/ui/button";
import { fetchDestinationOverview } from "@/features/destinations/api/destinations-api";
import { fetchTransportGuide } from "@/features/transport/api/transport-api";
import { IntercityOptionCard } from "@/features/transport/components/IntercityOptionCard";
import { LocalPrices, ProfileFacts } from "@/features/transport/components/LocalPrices";
import { RentalDirectory } from "@/features/transport/components/RentalDirectory";
import { RideApps } from "@/features/transport/components/RideApps";
import { TransferList } from "@/features/transport/components/TransferList";
import { transportStrings } from "@/features/transport/strings";
import type { TOrigin } from "@/features/transport/types";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";

type Props = PageProps<"/[lang]/[destination]/transport">;

const origins: TOrigin[] = ["hcm", "hanoi"];

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang, destination } = await params;
  const [overview, dict] = await Promise.all([fetchDestinationOverview(destination, lang), getDictionary(lang as TLocale)]);
  if (!overview) return {};
  return {
    title: t(dict.transport.metaTitle, { name: overview.name }),
    description: t(dict.transport.metaDescription, { name: overview.name }),
    alternates: {
      canonical: routes.transport(lang as TLocale, overview.seo.canonical_slug),
      languages: {
        vi: routes.transport("vi", overview.seo.alternates.vi),
        en: routes.transport("en", overview.seo.alternates.en),
      },
    },
  };
}

export default function TransportPage(props: Props) {
  return (
    <Suspense fallback={<GuideSkeleton />}>
      <Guide {...props} />
    </Suspense>
  );
}

function SectionTitle({ id, eyebrow, title }: { id: string; eyebrow: string; title: string }) {
  return (
    <div id={id} className="flex scroll-mt-24 flex-col gap-1">
      <span className="font-mono text-xs font-medium tracking-wider uppercase text-monsoon">{eyebrow}</span>
      <h2 className="font-display text-2xl font-semibold tracking-tight text-foreground sm:text-3xl">{title}</h2>
    </div>
  );
}

async function Guide({ params, searchParams }: Props) {
  await connection();
  const [{ lang: rawLang, destination }, query] = await Promise.all([params, searchParams]);
  const lang = rawLang as TLocale;
  const requested = typeof query.from === "string" && origins.includes(query.from as TOrigin) ? (query.from as TOrigin) : null;

  const [overview, dict, dictVi] = await Promise.all([
    fetchDestinationOverview(destination, lang),
    getDictionary(lang),
    getDictionary("vi"),
  ]);
  if (!overview) notFound();
  const slug = overview.seo.canonical_slug;
  if (destination !== slug) permanentRedirect(routes.transport(lang, slug, requested ? `from=${requested}` : ""));

  let guide = await fetchTransportGuide(slug, requested ?? "hcm", lang);
  if (!guide) notFound();
  if (!guide.origins.includes(guide.origin as TOrigin) && guide.origins.length > 0) {
    const first = origins.find((o) => guide!.origins.includes(o)) ?? guide.origins[0];
    guide = (await fetchTransportGuide(slug, first, lang)) ?? guide;
  }
  const s = transportStrings(dict);
  const name = overview.name;
  const usedPoints = new Set(guide.intercity.map((o) => o.arrival_point?.id));
  const points = guide.arrival_points.filter((p) => usedPoints.has(p.id) && p.transfers.length > 0);

  const anchors = [
    { href: "#intercity", label: s.sections.intercity },
    ...(points.length ? [{ href: "#arrival", label: s.sections.arrival }] : []),
    { href: "#local", label: s.sections.local },
    { href: "#rentals", label: s.sections.rentals },
  ];

  return (
    <Container className="flex flex-col gap-12 pt-8 pb-8 sm:pt-12">
      <header className="flex flex-col gap-4">
        <Link
          href={routes.destination(lang, slug)}
          className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {name}
        </Link>
        <span className="font-mono text-xs font-medium tracking-wider uppercase text-primary">{s.eyebrow}</span>
        <h1 className="font-display text-4xl font-semibold tracking-tight text-foreground sm:text-5xl">{t(s.title, { name })}</h1>
        <p className="max-w-[60ch] text-lg leading-relaxed text-muted-foreground">{s.subtitle}</p>
        <nav aria-label={s.eyebrow} className="flex flex-wrap gap-2 pt-1">
          {anchors.map((a) => (
            <a
              key={a.href}
              href={a.href}
              className="rounded-lg border border-border bg-card px-3 py-1.5 text-sm font-medium text-foreground transition-colors hover:border-foreground/40"
            >
              {a.label}
            </a>
          ))}
        </nav>
      </header>

      <section className="flex flex-col gap-5">
        <SectionTitle id="intercity" eyebrow={s.sections.intercity} title={s.origins[(guide.origin as TOrigin) ?? "hcm"] ?? s.sections.intercity} />
        {guide.origins.length > 1 && (
          <div className="flex flex-wrap gap-2">
            {origins.filter((o) => guide.origins.includes(o)).map((o) => (
              <Link
                key={o}
                href={`${routes.transport(lang, slug, `from=${o}`)}#intercity`}
                scroll={false}
                aria-current={o === guide.origin ? "page" : undefined}
                className={cn(
                  "inline-flex h-9 items-center rounded-lg border px-3 text-sm font-medium transition-colors",
                  o === guide.origin ? "border-foreground bg-foreground text-background" : "border-border bg-card text-foreground hover:border-foreground/40",
                )}
              >
                {s.origins[o]}
              </Link>
            ))}
          </div>
        )}
        {guide.intercity.length === 0 ? (
          <p className="rounded-2xl border border-dashed border-border bg-card p-5 text-sm text-muted-foreground">{s.noRoutes}</p>
        ) : (
          <div className="grid gap-4 lg:grid-cols-2">
            {guide.intercity.map((o) => (
              <IntercityOptionCard key={o.id} option={o} lang={lang} destinationName={name} strings={s} />
            ))}
          </div>
        )}
      </section>

      {points.length > 0 && (
        <section className="flex flex-col gap-5">
          <SectionTitle id="arrival" eyebrow={s.sections.arrival} title={s.sections.arrival} />
          <div className="grid gap-4 md:grid-cols-2">
            {points.map((p) => (
              <div key={p.id} className="flex flex-col gap-3">
                <h3 className="text-base font-semibold text-foreground">
                  {p.name}
                  <span className="ml-2 font-mono text-xs font-normal text-muted-foreground">{s.pointKinds[p.kind]}</span>
                </h3>
                <TransferList transfers={p.transfers} strings={s} />
              </div>
            ))}
          </div>
        </section>
      )}

      <section className="flex flex-col gap-5">
        <SectionTitle id="local" eyebrow={s.sections.local} title={s.sections.local} />
        <ProfileFacts guide={guide} lang={lang} strings={s} />
        <LocalPrices options={guide.local} strings={s} />
        <div className="flex flex-col gap-2">
          <h3 className="text-base font-semibold text-foreground">{s.sections.apps}</h3>
          <RideApps apps={guide.ride_apps} taxis={guide.taxis} strings={s} />
        </div>
      </section>

      <section className="flex flex-col gap-5">
        <SectionTitle id="rentals" eyebrow={s.sections.rentals} title={s.sections.rentals} />
        <RentalDirectory
          rentals={guide.rentals}
          lang={lang}
          context={{ destination: name }}
          strings={s}
          stringsVi={transportStrings(dictVi)}
          attribution={guide.attribution?.provider ?? null}
        />
      </section>

      <div className="flex flex-col items-start gap-3 rounded-2xl border border-border bg-card p-5 sm:flex-row sm:items-center sm:justify-between">
        <p className="text-sm leading-relaxed text-muted-foreground">{dict.destination.planTripHint}</p>
        <Button asChild className="h-11 rounded-xl px-5 font-semibold">
          <Link href={routes.plan(lang, slug)}>
            <Route data-icon="inline-start" />
            {s.planCta}
          </Link>
        </Button>
      </div>
    </Container>
  );
}

function GuideSkeleton() {
  return (
    <Container className="flex flex-col gap-6 pt-8 sm:pt-12" aria-hidden>
      <div className="h-4 w-24 animate-pulse rounded-md bg-muted" />
      <div className="h-12 w-2/3 animate-pulse rounded-xl bg-muted" />
      <div className="grid gap-4 lg:grid-cols-2">
        {[0, 1, 2, 3].map((i) => (
          <div key={i} className="h-56 animate-pulse rounded-2xl bg-muted" />
        ))}
      </div>
    </Container>
  );
}
