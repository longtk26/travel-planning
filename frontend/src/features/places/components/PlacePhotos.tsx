"use client";

import { useState } from "react";
import { ImageOff, Images } from "lucide-react";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";
import type { TPhoto, TPlaceCategory } from "../types";
import { CategoryIcon } from "./CategoryIcon";

type PlacePhotosProps = {
  name: string;
  category: TPlaceCategory;
  photos: TPhoto[];
  strings: { morePhotos: string; photoBy: string; noPhoto: string; photoUnavailable: string };
};

/**
 * Every Google photo shown is a billable call (monthly free cap), so only the first photo loads
 * with the page; the rest load when the visitor asks for them.
 */
export function PlacePhotos({ name, category, photos, strings }: PlacePhotosProps) {
  const [showAll, setShowAll] = useState(false);
  const [failed, setFailed] = useState<Set<number>>(new Set());

  if (photos.length === 0) {
    return (
      <div className="relative flex aspect-16/10 flex-col items-center justify-center gap-3 overflow-hidden rounded-2xl border border-border bg-surface text-surface-foreground">
        <div
          aria-hidden
          className="pointer-events-none absolute inset-3 rounded-xl border border-dashed border-surface-foreground/20"
        />
        <CategoryIcon category={category} className="size-10 opacity-85" />
        <span className="font-mono text-xs tracking-wider uppercase opacity-80">{strings.noPhoto}</span>
      </div>
    );
  }

  const [lead, ...rest] = photos;
  const markFailed = (index: number) => setFailed((prev) => new Set(prev).add(index));

  return (
    <div className="flex flex-col gap-4">
      <PhotoFrame
        photo={lead}
        index={0}
        alt={name}
        failed={failed.has(0)}
        onError={() => markFailed(0)}
        photoBy={strings.photoBy}
        unavailable={strings.photoUnavailable}
        lead
      />

      {showAll && rest.length > 0 && (
        <div className="grid gap-4 sm:grid-cols-2">
          {rest.map((photo, offset) => {
            const index = offset + 1;
            return (
              <PhotoFrame
                key={photo.url}
                photo={photo}
                index={index}
                alt=""
                failed={failed.has(index)}
                onError={() => markFailed(index)}
                photoBy={strings.photoBy}
                unavailable={strings.photoUnavailable}
              />
            );
          })}
        </div>
      )}

      {!showAll && rest.length > 0 && (
        <button
          type="button"
          onClick={() => setShowAll(true)}
          className="inline-flex h-10 w-fit items-center gap-2 rounded-xl border border-border bg-card px-4 text-sm font-medium text-foreground transition-colors hover:border-primary/40 hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          <Images className="size-4 text-primary" aria-hidden />
          {t(strings.morePhotos, { count: rest.length })}
        </button>
      )}
    </div>
  );
}

type PhotoFrameProps = {
  photo: TPhoto;
  index: number;
  alt: string;
  failed: boolean;
  onError: () => void;
  photoBy: string;
  unavailable: string;
  lead?: boolean;
};

function PhotoFrame({ photo, index, alt, failed, onError, photoBy, unavailable, lead = false }: PhotoFrameProps) {
  return (
    <figure className="flex flex-col gap-2 rounded-2xl border border-border bg-card p-2">
      {failed ? (
        <div className="flex aspect-4/3 flex-col items-center justify-center gap-2 rounded-xl bg-muted text-muted-foreground">
          <ImageOff className="size-8" aria-hidden />
          <span className="text-sm">{unavailable}</span>
        </div>
      ) : (
        // Google photo URLs are short-lived redirects that must not be cached or re-hosted,
        // so next/image optimisation is deliberately not used here.
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={photo.url}
          alt={alt}
          width={photo.width_px || undefined}
          height={photo.height_px || undefined}
          loading={index === 0 ? "eager" : "lazy"}
          onError={onError}
          className={cn(
            "w-full rounded-xl bg-muted object-cover",
            lead ? "aspect-16/10" : "aspect-4/3",
          )}
        />
      )}
      {photo.author_attributions.length > 0 && (
        <figcaption className="px-1.5 pb-0.5 text-xs text-muted-foreground">
          {photoBy}{" "}
          {photo.author_attributions.map((author, i) => (
            <span key={author.uri || author.display_name}>
              {i > 0 && ", "}
              {author.uri ? (
                <a href={author.uri} target="_blank" rel="noopener noreferrer" className="underline hover:text-foreground">
                  {author.display_name}
                </a>
              ) : (
                author.display_name
              )}
            </span>
          ))}
        </figcaption>
      )}
    </figure>
  );
}
