import type { Metadata } from "next";
import { Suspense, type ReactNode } from "react";
import Link from "next/link";
import { notFound, permanentRedirect } from "next/navigation";
import { ArrowLeft, Clock, ExternalLink, MapPin, Sun, Ticket, Wallet } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { Button } from "@/components/ui/button";
import { fetchPlaceDetail } from "@/features/places/api/places-api";
import { CategoryIcon } from "@/features/places/components/CategoryIcon";
import { MapEmbed } from "@/features/places/components/MapEmbed";
import { PlacePhotos } from "@/features/places/components/PlacePhotos";
import { RatingLine } from "@/features/places/components/RatingLine";
import type { TPlaceDetail } from "@/features/places/types";
import { AddToTrip } from "@/features/trips/components/AddToTrip";
import type { TLocale } from "@/i18n/config";
import { getDictionary, type TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t, tagLabel } from "@/i18n/translate";
import { formatDuration, formatVnd } from "@/lib/format";
import { cn } from "@/lib/utils";

type Props = PageProps<"/[lang]/[destination]/places/[placeId]">;

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { lang, placeId } = await params;
  const place = await fetchPlaceDetail(placeId, lang);
  if (!place) return {};
  return {
    title: `${place.name}, ${place.destination.name}`,
    description: place.editorial_note ?? undefined,
  };
}

export default function PlacePage(props: Props) {
  return (
    <Suspense fallback={<DetailSkeleton />}>
      <PlaceDetail {...props} />
    </Suspense>
  );
}

async function PlaceDetail({ params }: Props) {
  const { lang: rawLang, destination, placeId } = await params;
  const lang = rawLang as TLocale;
  const [place, dict] = await Promise.all([fetchPlaceDetail(placeId, lang), getDictionary(lang)]);
  if (!place) notFound();
  // The detail API only returns the Vietnamese slug, so only Vietnamese URLs are normalised here.
  if (lang === "vi" && destination !== place.destination.slug) {
    permanentRedirect(routes.place(lang, place.destination.slug, place.id));
  }

  const openNow = place.opening_hours?.open_now;

  return (
    <Container className="flex flex-col gap-8 pt-8 sm:pt-12">
      {/* Breadcrumb */}
      <Link
        href={routes.places(lang, destination)}
        className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
      >
        <ArrowLeft className="size-4" aria-hidden />
        {t(dict.place.back, { name: place.destination.name })}
      </Link>

      {/* Editorial header */}
      <header className="flex flex-col gap-3 border-b border-border pb-6">
        <div className="flex flex-wrap items-center gap-2">
          <span className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-card px-2.5 py-1 text-xs font-medium text-foreground">
            <CategoryIcon category={place.category} className="size-3.5 text-primary" />
            {dict.categories[place.category]}
          </span>
          {place.area && (
            <span className="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground">
              <MapPin className="size-3.5" aria-hidden />
              {place.area}
            </span>
          )}
          {typeof openNow === "boolean" && (
            <span
              className={cn(
                "inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-semibold",
                openNow ? "bg-pine-soft text-pine-foreground" : "bg-muted text-muted-foreground",
              )}
            >
              <span
                aria-hidden
                className={cn("size-1.5 rounded-full", openNow ? "bg-pine" : "bg-muted-foreground/50")}
              />
              {openNow ? dict.place.openNow : dict.place.closedNow}
            </span>
          )}
        </div>

        <h1 className="font-display text-4xl leading-[1.08] font-semibold tracking-tight text-foreground sm:text-5xl">
          {place.name}
        </h1>

        <RatingLine
          lang={lang}
          rating={place.rating}
          count={place.user_rating_count}
          provider={place.attribution?.provider ?? null}
          reviewsLabel={dict.places.reviews}
          className="text-sm sm:text-base"
        />
      </header>

      {/* Main editorial column + sticky ticket-stub dossier */}
      <div className="grid gap-10 lg:grid-cols-[minmax(0,1.45fr)_minmax(0,0.9fr)] lg:items-start lg:gap-12">
        <div className="flex flex-col gap-8">
          <PlacePhotos
            name={place.name}
            category={place.category}
            photos={place.photos}
            strings={{
              morePhotos: dict.place.morePhotos,
              photoBy: dict.place.photoBy,
              noPhoto: dict.place.noPhoto,
              photoUnavailable: dict.place.photoUnavailable,
            }}
          />

          {/* Mobile Quick Actions & Address — keeps Directions + Add to trip above the fold on phones */}
          <div className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-4 lg:hidden">
            {place.address && (
              <p className="flex items-start gap-2 text-sm leading-snug text-foreground">
                <MapPin className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
                <span>{place.address}</span>
              </p>
            )}
            <div className="grid gap-2 sm:grid-cols-2">
              {place.google_maps_url && (
                <Button asChild size="lg" className="h-11 w-full rounded-xl font-semibold">
                  <a href={place.google_maps_url} target="_blank" rel="noopener noreferrer">
                    <ExternalLink data-icon="inline-start" />
                    {dict.place.openInMaps}
                  </a>
                </Button>
              )}
              <AddToTrip
                lang={lang}
                placeId={place.id}
                destination={place.destination}
                strings={{
                  addToTrip: dict.place.addToTrip,
                  addToTripHint: dict.place.addToTripHint,
                  noTripYet: dict.place.noTripYet,
                  startTrip: dict.place.startTrip,
                }}
              />
            </div>
          </div>

          {place.editorial_note && (
            <figure className="rounded-2xl border border-border border-l-4 border-l-primary bg-card p-5 sm:p-6">
              <figcaption className="mb-2 font-mono text-xs font-medium tracking-wider uppercase text-primary">
                {dict.place.editorNote}
              </figcaption>
              <blockquote className="text-base leading-relaxed text-foreground sm:text-lg">
                {place.editorial_note}
              </blockquote>
            </figure>
          )}

          {place.tags.length > 0 && (
            <ul className="flex flex-wrap gap-2">
              {place.tags.map((tag) => (
                <li
                  key={tag}
                  className="rounded-lg border border-border bg-card px-3 py-1 text-xs font-medium text-muted-foreground"
                >
                  {tagLabel(dict.tags, tag)}
                </li>
              ))}
            </ul>
          )}

          <OpeningHours place={place} dict={dict} />

          {place.google_place_id && (
            <section className="flex flex-col gap-3">
              <h2 className="font-display text-2xl font-semibold tracking-tight text-foreground">
                {dict.place.map}
              </h2>
              {place.address && (
                <p className="flex items-start gap-2 text-sm text-muted-foreground">
                  <MapPin className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
                  {place.address}
                </p>
              )}
              <MapEmbed googlePlaceId={place.google_place_id} title={`${dict.place.map}: ${place.name}`} lang={lang} />
            </section>
          )}
        </div>

        {/* Sticky Quick Dossier ticket card */}
        <aside className="flex flex-col gap-5 rounded-2xl border border-border bg-card p-6 shadow-2xs lg:sticky lg:top-24">
          <div className="flex items-center justify-between gap-2">
            <h2 className="font-mono text-xs font-semibold tracking-[0.14em] uppercase text-muted-foreground">
              {dict.place.quickFacts}
            </h2>
            <CategoryIcon category={place.category} className="size-4 text-primary" />
          </div>

          <Facts place={place} dict={dict} />

          {place.address && (
            <div className="ticket-divider hidden flex-col gap-1 pt-4 lg:flex">
              <span className="text-xs font-medium text-muted-foreground">{dict.place.address}</span>
              <p className="text-sm leading-relaxed text-foreground">{place.address}</p>
            </div>
          )}

          <div className="ticket-divider hidden flex-col gap-2.5 pt-4 lg:flex">
            {place.google_maps_url && (
              <Button asChild size="lg" className="h-11 w-full rounded-xl font-semibold">
                <a href={place.google_maps_url} target="_blank" rel="noopener noreferrer">
                  <ExternalLink data-icon="inline-start" />
                  {dict.place.openInMaps}
                </a>
              </Button>
            )}
            <AddToTrip
              lang={lang}
              placeId={place.id}
              destination={place.destination}
              strings={{
                addToTrip: dict.place.addToTrip,
                addToTripHint: dict.place.addToTripHint,
                noTripYet: dict.place.noTripYet,
                startTrip: dict.place.startTrip,
              }}
            />
          </div>
        </aside>
      </div>

      {place.attribution && (
        <p className="ticket-divider pt-6 text-xs text-muted-foreground">
          {t(dict.attribution.source, { provider: place.attribution.provider })}
        </p>
      )}
    </Container>
  );
}

function Facts({ place, dict }: { place: TPlaceDetail; dict: TDictionary }) {
  const facts: { icon: ReactNode; label: string; value: string }[] = [];
  if (place.suggested_duration_min !== null) {
    facts.push({
      icon: <Clock className="size-4 text-primary" />,
      label: dict.place.duration,
      value: formatDuration(dict.units, place.suggested_duration_min),
    });
  }
  if (place.best_time_of_day) {
    const key = place.best_time_of_day as keyof TDictionary["timeOfDay"];
    facts.push({
      icon: <Sun className="size-4 text-ochre" />,
      label: dict.place.bestTimeOfDay,
      value: dict.timeOfDay[key] ?? place.best_time_of_day,
    });
  }
  if (place.ticket_price_vnd !== null) {
    facts.push({
      icon: <Ticket className="size-4 text-primary" />,
      label: dict.place.ticket,
      value: place.ticket_price_vnd === 0 ? dict.places.free : formatVnd(place.ticket_price_vnd),
    });
  }
  if (place.avg_spend_vnd !== null) {
    facts.push({
      icon: <Wallet className="size-4 text-pine" />,
      label: dict.place.avgSpend,
      value: formatVnd(place.avg_spend_vnd),
    });
  } else if (place.price_level) {
    const key = place.price_level as keyof TDictionary["priceLevels"];
    facts.push({
      icon: <Wallet className="size-4 text-pine" />,
      label: dict.place.priceLevel,
      value: dict.priceLevels[key] ?? place.price_level,
    });
  }
  if (facts.length === 0) return null;

  return (
    <dl className="ticket-divider grid grid-cols-2 gap-x-4 gap-y-5 pt-4">
      {facts.map((fact) => (
        <div key={fact.label} className="flex flex-col gap-1">
          <dt className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <span aria-hidden>{fact.icon}</span>
            {fact.label}
          </dt>
          <dd className="font-mono text-sm font-semibold tabular-nums text-foreground">{fact.value}</dd>
        </div>
      ))}
    </dl>
  );
}

function OpeningHours({ place, dict }: { place: TPlaceDetail; dict: TDictionary }) {
  const hours = place.opening_hours;
  // Google Places weekday_descriptions starts on Monday (index 0 = Monday .. 6 = Sunday).
  const todayIndex = (new Date().getDay() + 6) % 7;

  return (
    <section className="flex flex-col gap-4 rounded-2xl border border-border bg-card p-5 sm:p-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 className="font-display text-2xl font-semibold tracking-tight text-foreground">
          {dict.place.openingHours}
        </h2>
        {typeof hours?.open_now === "boolean" && (
          <span
            className={cn(
              "inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-semibold",
              hours.open_now ? "bg-pine-soft text-pine-foreground" : "bg-muted text-muted-foreground",
            )}
          >
            <span
              aria-hidden
              className={cn("size-1.5 rounded-full", hours.open_now ? "bg-pine" : "bg-muted-foreground/50")}
            />
            {hours.open_now ? dict.place.openNow : dict.place.closedNow}
          </span>
        )}
      </div>

      {hours && hours.weekday_descriptions.length > 0 ? (
        <ul className="divide-y divide-dashed divide-border text-sm tabular-nums">
          {hours.weekday_descriptions.map((line, index) => {
            const isToday = index === todayIndex;
            const sep = line.indexOf(":");
            const day = sep > -1 ? line.slice(0, sep) : line;
            const time = sep > -1 ? line.slice(sep + 1).trim() : "";

            return (
              <li
                key={line}
                className={cn(
                  "flex items-center justify-between gap-4 py-2.5",
                  isToday ? "font-semibold text-foreground" : "text-muted-foreground",
                )}
              >
                <span className="flex items-center gap-2">
                  {isToday && <span className="size-1.5 rounded-full bg-primary" aria-hidden />}
                  {day}
                  {isToday && (
                    <span className="rounded bg-secondary px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-secondary-foreground">
                      {dict.place.today}
                    </span>
                  )}
                </span>
                {time && <span className="font-mono text-xs sm:text-sm">{time}</span>}
              </li>
            );
          })}
        </ul>
      ) : (
        <p className="text-sm text-muted-foreground">{dict.place.unknown}</p>
      )}
    </section>
  );
}

function DetailSkeleton() {
  return (
    <Container className="flex flex-col gap-8 pt-8 sm:pt-12" aria-hidden>
      <div className="h-4 w-36 animate-pulse rounded-md bg-muted" />
      <div className="flex flex-col gap-3 border-b border-border pb-6">
        <div className="h-6 w-40 animate-pulse rounded-lg bg-muted" />
        <div className="h-12 w-2/3 animate-pulse rounded-xl bg-muted" />
        <div className="h-5 w-48 animate-pulse rounded-md bg-muted" />
      </div>
      <div className="grid gap-10 lg:grid-cols-[minmax(0,1.45fr)_minmax(0,0.9fr)] lg:gap-12">
        <div className="aspect-16/10 animate-pulse rounded-2xl bg-muted" />
        <div className="h-80 animate-pulse rounded-2xl bg-muted" />
      </div>
    </Container>
  );
}
