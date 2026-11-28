import { Star } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { cn } from "@/lib/utils";

type RatingLineProps = {
  lang: TLocale;
  rating: number | null;
  count: number | null;
  provider: string | null;
  reviewsLabel: string;
  className?: string;
};

/** Google rating with its required attribution. Renders nothing without Google data. */
export function RatingLine({ lang, rating, count, provider, reviewsLabel, className }: RatingLineProps) {
  if (rating === null || provider === null) return null;
  return (
    <p className={cn("flex flex-wrap items-center gap-x-1.5 text-sm text-muted-foreground", className)}>
      <Star className="size-3.5 fill-ochre text-ochre" aria-hidden />
      <span className="font-mono text-xs font-semibold tabular-nums text-foreground sm:text-sm">
        {formatNumber(lang, rating, 1)}
      </span>
      {count !== null && (
        <span className="text-xs tabular-nums">({t(reviewsLabel, { count: formatNumber(lang, count) })})</span>
      )}
      <span className="font-mono text-[0.68rem] text-muted-foreground/80">· {provider}</span>
    </p>
  );
}
