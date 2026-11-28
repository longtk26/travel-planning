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
      <div className="flex aspect-4/3 flex-col items-center justify-center gap-3 rounded-2xl bg-surface text-surface-foreground">
        <CategoryIcon category={category} className="size-10 opacity-80" />
        <span className="text-sm opacity-80">{strings.noPhoto}</span>
      </div>
    );
  }

  const visible = showAll ? photos : photos.slice(0, 1);
  const markFailed = (index: number) => setFailed((prev) => new Set(prev).add(index));

  return (
    <div className="flex flex-col gap-4">
      {visible.map((photo, index) => (
        <figure key={photo.url} className="flex flex-col gap-2">
          {failed.has(index) ? (
            <div className="flex aspect-4/3 flex-col items-center justify-center gap-2 rounded-2xl bg-muted text-muted-foreground">
              <ImageOff className="size-8" aria-hidden />
              <span className="text-sm">{strings.photoUnavailable}</span>
            </div>
          ) : (
            // Google photo URLs are short-lived redirects that must not be cached or re-hosted,
            // so next/image optimisation is deliberately not used here.
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={photo.url}
              alt={index === 0 ? name : ""}
              width={photo.width_px || undefined}
              height={photo.height_px || undefined}
              loading={index === 0 ? "eager" : "lazy"}
              onError={() => markFailed(index)}
              className={cn("aspect-4/3 w-full rounded-2xl bg-muted object-cover")}
            />
          )}
          {photo.author_attributions.length > 0 && (
            <figcaption className="text-xs text-muted-foreground">
              {strings.photoBy}{" "}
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
      ))}
      {!showAll && photos.length > 1 && (
        <button
          type="button"
          onClick={() => setShowAll(true)}
          className="inline-flex h-10 w-fit items-center gap-2 rounded-full border border-border px-4 text-sm font-medium text-foreground transition-colors hover:border-input hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          <Images className="size-4" aria-hidden />
          {t(strings.morePhotos, { count: photos.length - 1 })}
        </button>
      )}
    </div>
  );
}
