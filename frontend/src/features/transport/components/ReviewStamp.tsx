import { BadgeCheck, CircleAlert } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { verifiedLabel } from "../format";
import type { TTransportStrings } from "../strings";

/** Curated data older than 90 days (or never checked) is shown as indicative (E3-S1). */
export function ReviewStamp({
  needsReview,
  verifiedAt,
  lang,
  strings: s,
}: {
  needsReview: boolean;
  verifiedAt: string | null;
  lang: TLocale;
  strings: TTransportStrings;
}) {
  if (needsReview) {
    return (
      <span className="inline-flex items-center gap-1 rounded-md bg-ochre-soft px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-foreground">
        <CircleAlert className="size-3 text-ochre" aria-hidden />
        {s.needsReview}
      </span>
    );
  }
  return (
    <span className="inline-flex items-center gap-1 rounded-md bg-pine-soft px-1.5 py-0.5 font-mono text-[0.65rem] font-medium text-pine-foreground">
      <BadgeCheck className="size-3 text-pine" aria-hidden />
      {verifiedLabel(s, lang, verifiedAt)}
    </span>
  );
}
