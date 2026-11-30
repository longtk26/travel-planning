import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { formatDateTime, labelOf } from "../format";
import type { TAdminProps } from "../strings";
import type { TGoogleReport } from "../types";
import { LimitMeter } from "./LimitMeter";

/** Every Google limit with how much of it is used: the monthly caps per API, and the daily budgets they share. */
export function GoogleLimits({ lang, strings: s, report }: TAdminProps & { report: TGoogleReport }) {
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">
        {t(s.google.resets, { day: formatDateTime(lang, report.day_resets_at), month: formatDateTime(lang, report.month_resets_at) })}
      </p>
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        {report.skus.map((sku) => (
          <LimitMeter
            key={sku.sku}
            lang={lang}
            strings={s}
            label={labelOf(s.sku, sku.sku)}
            used={sku.month_calls}
            limit={sku.monthly_cap}
            blocked={sku.blocked_by !== ""}
            note={[
              t(s.google.today, { count: formatNumber(lang, sku.today_calls) }),
              sku.month_refused > 0 && t(s.google.refused, { count: formatNumber(lang, sku.month_refused) }),
              sku.blocked_by === "daily" && s.google.dailyReached,
            ]
              .filter(Boolean)
              .join(" · ")}
          />
        ))}
      </div>
      <h3 className="text-sm font-semibold text-foreground">{s.google.dailyTitle}</h3>
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        {report.daily_budgets.map((b) => (
          <LimitMeter key={b.family} lang={lang} strings={s} label={labelOf(s.family, b.family)} used={b.calls} limit={b.budget} />
        ))}
      </div>
    </div>
  );
}
