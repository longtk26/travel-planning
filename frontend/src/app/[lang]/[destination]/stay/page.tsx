import type { Metadata } from "next";
import { Suspense, type ReactNode } from "react";
import Link from "next/link";
import { notFound, permanentRedirect } from "next/navigation";
import { connection } from "next/server";
import { ArrowLeft } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { fetchDestinationOverview } from "@/features/destinations/api/destinations-api";
import { fetchDestinationStays, type TStayFilters } from "@/features/stays/api/stays-api";
import { AreaCards } from "@/features/stays/components/AreaCards";
import { StayCard } from "@/features/stays/components/StayCard";
import { stayStrings } from "@/features/stays/strings";
import { stayTypes } from "@/features/stays/types";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";

type Props = PageProps<"/[lang]/[destination]/stay">;

const budgets = ["budget", "mid", "premium"] as const;
const parties = [2, 4, 6, 10];

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang, destination } = await params;
  const [overview, dict] = await Promise.all([fetchDestinationOverview(destination, lang), getDictionary(lang as TLocale)]);
  if (!overview) return {};
  return {
    title: t(dict.stay.metaTitle, { name: overview.name }),
    description: t(dict.stay.metaDescription, { name: overview.name }),
    alternates: {
      canonical: routes.stays(lang as TLocale, overview.seo.canonical_slug),
      languages: { vi: routes.stays("vi", overview.seo.alternates.vi), en: routes.stays("en", overview.seo.alternates.en) },
    },
  };
}

export default function StaysPage(props: Props) {
  return (
    <Suspense fallback={<StaysSkeleton />}>
      <Stays {...props} />
    </Suspense>
  );
}

function one(v: string | string[] | undefined): string | undefined {
  return typeof v === "string" && v ? v : undefined;
}

function filtersFrom(query: Record<string, string | string[] | undefined>): TStayFilters {
  const type = one(query.type);
  const budget = one(query.budget);
  const party = Number(one(query.party));
  return {
    type: type && (stayTypes as string[]).includes(type) ? type : undefined,
    area: one(query.area)?.slice(0, 60),
    budget: budget && (budgets as readonly string[]).includes(budget) ? budget : undefined,
    party: Number.isInteger(party) && party >= 1 && party <= 30 ? party : undefined,
  };
}

function toQuery(f: TStayFilters): string {
  const p = new URLSearchParams();
  if (f.type) p.set("type", f.type);
  if (f.area) p.set("area", f.area);
  if (f.budget) p.set("budget", f.budget);
  if (f.party) p.set("party", String(f.party));
  return p.toString();
}

function Chip({ href, active, children }: { href: string; active: boolean; children: ReactNode }) {
  return (
    <Link
      href={href}
      scroll={false}
      aria-current={active ? "true" : undefined}
      className={cn(
        "inline-flex h-10 shrink-0 items-center rounded-lg border px-3 text-sm font-medium transition-colors sm:h-9",
        active ? "border-foreground bg-foreground text-background" : "border-border bg-card text-foreground hover:border-foreground/40",
      )}
    >
      {children}
    </Link>
  );
}

async function Stays({ params, searchParams }: Props) {
  await connection();
  const [{ lang: rawLang, destination }, query] = await Promise.all([params, searchParams]);
  const lang = rawLang as TLocale;
  const filters = filtersFrom(query);
  const [overview, dict, dictVi] = await Promise.all([fetchDestinationOverview(destination, lang), getDictionary(lang), getDictionary("vi")]);
  if (!overview) notFound();
  const slug = overview.seo.canonical_slug;
  if (destination !== slug) permanentRedirect(routes.stays(lang, slug, toQuery(filters)));
  const data = await fetchDestinationStays(slug, filters, lang);
  if (!data) notFound();

  const s = stayStrings(dict);
  const sVi = stayStrings(dictVi);
  const party = filters.party ?? 2;
  const href = (patch: TStayFilters) => `${routes.stays(lang, slug, toQuery({ ...filters, ...patch }))}#places`;

  return (
    <Container className="flex flex-col gap-12 pt-8 pb-8 sm:pt-12">
      <header className="flex flex-col gap-4">
        <Link
          href={routes.destination(lang, slug)}
          className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {overview.name}
        </Link>
        <span className="font-mono text-xs font-medium tracking-wider uppercase text-primary">{s.eyebrow}</span>
        <h1 className="font-display text-4xl font-semibold tracking-tight text-foreground sm:text-5xl">{t(s.title, { name: overview.name })}</h1>
        <p className="max-w-[60ch] text-lg leading-relaxed text-muted-foreground">{s.subtitle}</p>
      </header>

      {data.areas.length > 0 && (
        <section className="flex flex-col gap-4" aria-labelledby="areas-title">
          <div className="flex flex-col gap-1">
            <h2 id="areas-title" className="font-display text-2xl font-semibold tracking-tight text-foreground sm:text-3xl">
              {s.areas}
            </h2>
            <p className="text-sm text-muted-foreground">{s.areasHint}</p>
          </div>
          <AreaCards
            areas={data.areas}
            strings={s}
            selected={filters.area}
            hrefFor={(code) => href({ area: filters.area === code ? undefined : code })}
          />
        </section>
      )}

      <section id="places" className="flex scroll-mt-24 flex-col gap-4" aria-labelledby="places-title">
        <div className="flex flex-wrap items-end justify-between gap-3">
          <h2 id="places-title" className="font-display text-2xl font-semibold tracking-tight text-foreground sm:text-3xl">
            {s.places}
          </h2>
          <span className="font-mono text-xs text-muted-foreground">{t(s.placesCount, { count: data.total })}</span>
        </div>
        <div className="flex flex-col gap-2">
          <div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 no-scrollbar sm:mx-0 sm:flex-wrap sm:px-0 sm:pb-0">
            <Chip href={href({ type: undefined })} active={!filters.type}>
              {s.filters.all}
            </Chip>
            {stayTypes.map((type) => (
              <Chip key={type} href={href({ type })} active={filters.type === type}>
                {s.types[type]}
              </Chip>
            ))}
          </div>
          <div className="-mx-4 flex items-center gap-2 overflow-x-auto px-4 pb-1 no-scrollbar sm:mx-0 sm:flex-wrap sm:px-0 sm:pb-0">
            {budgets.map((b) => (
              <Chip key={b} href={href({ budget: b })} active={(filters.budget ?? "mid") === b}>
                {s.budgets[b]}
              </Chip>
            ))}
            <span className="mx-1 h-5 w-px shrink-0 bg-border" aria-hidden />
            {parties.map((p) => (
              <Chip key={p} href={href({ party: p })} active={party === p}>
                {t(dict.plan.people, { count: p })}
              </Chip>
            ))}
          </div>
        </div>
        {data.stays.length === 0 ? (
          <p className="rounded-2xl border border-dashed border-border bg-card p-5 text-sm text-muted-foreground">
            {filters.type || filters.area ? s.noStaysFiltered : s.noStays}
          </p>
        ) : (
          <div className="grid gap-4 lg:grid-cols-2">
            {data.stays.map((st) => (
              <StayCard key={st.id} stay={st} lang={lang} strings={s} stringsVi={sVi} nights={1} message={{ people: party }} />
            ))}
          </div>
        )}
        <p className="text-xs text-muted-foreground">
          {s.estimated}
          {data.attribution && ` ${t(s.attribution, { provider: data.attribution.provider })}`}
        </p>
      </section>
    </Container>
  );
}

function StaysSkeleton() {
  return (
    <Container className="flex flex-col gap-6 pt-8 sm:pt-12" aria-hidden>
      <div className="h-4 w-24 animate-pulse rounded-md bg-muted" />
      <div className="h-12 w-2/3 animate-pulse rounded-xl bg-muted" />
      <div className="grid gap-4 lg:grid-cols-3">
        {[0, 1, 2].map((i) => (
          <div key={i} className="h-40 animate-pulse rounded-2xl bg-muted" />
        ))}
      </div>
    </Container>
  );
}
