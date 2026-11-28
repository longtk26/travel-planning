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
      <Star className="size-4 fill-primary text-primary" aria-hidden />
      <span className="font-semibold tabular-nums text-foreground">{formatNumber(lang, rating, 1)}</span>
      {count !== null && <span className="tabular-nums">({t(reviewsLabel, { count: formatNumber(lang, count) })})</span>}
      <span className="text-xs">{provider}</span>
    </p>
  );
}
