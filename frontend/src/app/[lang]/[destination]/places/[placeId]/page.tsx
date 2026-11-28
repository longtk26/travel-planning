import type { Metadata } from "next";
import { Suspense, type ReactNode } from "react";
import Link from "next/link";
import { notFound, permanentRedirect } from "next/navigation";
import { ArrowLeft, Clock, ExternalLink, MapPin, Plus, Sun, Ticket, Wallet } from "lucide-react";
import { Container } from "@/components/layout/Container";
import { Button } from "@/components/ui/button";
import { fetchPlaceDetail } from "@/features/places/api/places-api";
import { CategoryIcon } from "@/features/places/components/CategoryIcon";
import { MapEmbed } from "@/features/places/components/MapEmbed";
import { PlacePhotos } from "@/features/places/components/PlacePhotos";
import { RatingLine } from "@/features/places/components/RatingLine";
import type { TPlaceDetail } from "@/features/places/types";
import type { TLocale } from "@/i18n/config";
import { getDictionary, type TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { t, tagLabel } from "@/i18n/translate";
import { formatDuration, formatVnd } from "@/lib/format";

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

  return (
    <Container className="flex flex-col gap-10 pt-10 sm:pt-14">
      <Link
        href={routes.places(lang, destination)}
        className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-4" aria-hidden />
        {t(dict.place.back, { name: place.destination.name })}
      </Link>

      <div className="grid gap-10 lg:grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)] lg:gap-14">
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

        <div className="flex flex-col gap-6">
          <div className="flex flex-col gap-3">
            <p className="flex items-center gap-2 text-sm text-muted-foreground">
              <CategoryIcon category={place.category} className="size-4" />
              {dict.categories[place.category]}
              {place.area && (
                <>
                  <span aria-hidden>·</span>
                  <span>{place.area}</span>
                </>
              )}
            </p>
            <h1 className="text-4xl font-bold tracking-tight text-foreground sm:text-5xl">{place.name}</h1>
            <RatingLine
              lang={lang}
              rating={place.rating}
              count={place.user_rating_count}
              provider={place.attribution?.provider ?? null}
              reviewsLabel={dict.places.reviews}
              className="text-base"
            />
          </div>

          {place.editorial_note && (
            <figure className="rounded-2xl bg-secondary px-5 py-4 text-secondary-foreground">
              <figcaption className="mb-1 text-sm font-semibold">{dict.place.editorNote}</figcaption>
              <blockquote className="leading-relaxed">{place.editorial_note}</blockquote>
            </figure>
          )}

          <Facts place={place} dict={dict} />

          {place.tags.length > 0 && (
            <ul className="flex flex-wrap gap-2">
              {place.tags.map((tag) => (
                <li key={tag} className="rounded-full border border-border px-3 py-1 text-sm text-muted-foreground">
                  {tagLabel(dict.tags, tag)}
                </li>
              ))}
            </ul>
          )}

          <div className="flex flex-wrap gap-3 pt-1">
            {place.google_maps_url && (
              <Button asChild variant="outline" size="lg" className="h-11 rounded-full px-5">
                <a href={place.google_maps_url} target="_blank" rel="noopener noreferrer">
                  <ExternalLink data-icon="inline-start" />
                  {dict.place.openInMaps}
                </a>
              </Button>
            )}
            <Button size="lg" className="h-11 rounded-full px-5" disabled>
              <Plus data-icon="inline-start" />
              {dict.place.addToTrip}
              <span className="rounded-full bg-primary-foreground/15 px-2 py-0.5 text-xs">{dict.place.soon}</span>
            </Button>
          </div>
        </div>
      </div>

      <div className="grid gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)] lg:gap-14">
        <OpeningHours place={place} dict={dict} />
        {place.google_place_id && (
          <section className="flex flex-col gap-3">
            {place.address && (
              <p className="flex gap-2 text-muted-foreground">
                <MapPin className="mt-0.5 size-4 shrink-0" aria-hidden />
                {place.address}
              </p>
            )}
            <MapEmbed googlePlaceId={place.google_place_id} title={`${dict.place.map}: ${place.name}`} lang={lang} />
          </section>
        )}
      </div>

      {place.attribution && (
        <p className="text-xs text-muted-foreground">{t(dict.attribution.source, { provider: place.attribution.provider })}</p>
      )}
    </Container>
  );
}

function Facts({ place, dict }: { place: TPlaceDetail; dict: TDictionary }) {
  const facts: { icon: ReactNode; label: string; value: string }[] = [];
  if (place.suggested_duration_min !== null) {
    facts.push({ icon: <Clock className="size-4" />, label: dict.place.duration, value: formatDuration(dict.units, place.suggested_duration_min) });
  }
  if (place.best_time_of_day) {
    const key = place.best_time_of_day as keyof TDictionary["timeOfDay"];
    facts.push({ icon: <Sun className="size-4" />, label: dict.place.bestTimeOfDay, value: dict.timeOfDay[key] ?? place.best_time_of_day });
  }
  if (place.ticket_price_vnd !== null) {
    facts.push({
      icon: <Ticket className="size-4" />,
      label: dict.place.ticket,
      value: place.ticket_price_vnd === 0 ? dict.places.free : formatVnd(place.ticket_price_vnd),
    });
  }
  if (place.avg_spend_vnd !== null) {
    facts.push({ icon: <Wallet className="size-4" />, label: dict.place.avgSpend, value: formatVnd(place.avg_spend_vnd) });
  } else if (place.price_level) {
    const key = place.price_level as keyof TDictionary["priceLevels"];
    facts.push({ icon: <Wallet className="size-4" />, label: dict.place.priceLevel, value: dict.priceLevels[key] ?? place.price_level });
  }
  if (facts.length === 0) return null;

  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-5 border-y border-border py-5">
      {facts.map((fact) => (
        <div key={fact.label} className="flex flex-col gap-1">
          <dt className="flex items-center gap-1.5 text-sm text-muted-foreground">
            <span aria-hidden>{fact.icon}</span>
            {fact.label}
          </dt>
          <dd className="font-semibold tabular-nums text-foreground">{fact.value}</dd>
        </div>
      ))}
    </dl>
  );
}

function OpeningHours({ place, dict }: { place: TPlaceDetail; dict: TDictionary }) {
  const hours = place.opening_hours;
  return (
    <section className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <h2 className="text-2xl font-bold tracking-tight text-foreground">{dict.place.openingHours}</h2>
        {typeof hours?.open_now === "boolean" && (
          <span className={hours.open_now ? "rounded-full bg-secondary px-2.5 py-0.5 text-sm font-medium text-secondary-foreground" : "rounded-full bg-muted px-2.5 py-0.5 text-sm font-medium text-muted-foreground"}>
            {hours.open_now ? dict.place.openNow : dict.place.closedNow}
          </span>
        )}
      </div>
      {hours && hours.weekday_descriptions.length > 0 ? (
        <ul className="flex flex-col gap-1.5 text-foreground tabular-nums">
          {hours.weekday_descriptions.map((line) => (
            <li key={line}>{line}</li>
          ))}
        </ul>
      ) : (
        <p className="text-muted-foreground">{dict.place.unknown}</p>
      )}
    </section>
  );
}

function DetailSkeleton() {
  return (
    <Container className="grid gap-10 pt-16 lg:grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)] lg:gap-14" aria-hidden>
      <div className="aspect-4/3 animate-pulse rounded-2xl bg-muted" />
      <div className="flex flex-col gap-4 pt-4">
        <div className="h-4 w-32 animate-pulse rounded-full bg-muted" />
        <div className="h-12 w-3/4 animate-pulse rounded-2xl bg-muted" />
        <div className="h-5 w-40 animate-pulse rounded-full bg-muted" />
        <div className="mt-4 h-24 animate-pulse rounded-2xl bg-muted" />
      </div>
    </Container>
  );
}
