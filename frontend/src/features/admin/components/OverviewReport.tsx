"use client";

import Link from "next/link";
import { ArrowRight, CircleCheck, OctagonAlert, TriangleAlert } from "lucide-react";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { fetchOverview } from "../api/admin-api";
import { formatDateTime, labelOf } from "../format";
import { useAdminReport } from "../hooks/use-admin-report";
import type { TAdminProps } from "../strings";
import type { TAlert, TAlertCode } from "../types";
import { GoogleLimits } from "./GoogleLimits";
import { Report, Section, Stats } from "./Report";

const alertSection: Record<TAlertCode, "google" | "activity" | "system"> = {
  google_disabled: "google",
  google_monthly_limit: "google",
  google_no_cap: "google",
  google_near_limit: "google",
  google_daily_limit: "google",
  google_near_daily_limit: "google",
  google_own_limit: "google",
  google_failures: "google",
  server_errors: "system",
  queue_stuck: "activity",
  requests_failed: "activity",
  request_cap: "activity",
  request_cap_near: "activity",
  expired_snapshots: "system",
  stale_destinations: "system",
  needs_review: "system",
};

export function OverviewReport({ lang, strings: s }: TAdminProps) {
  const query = useAdminReport("overview", {}, fetchOverview);
  return (
    <Report query={query} strings={s}>
      {(data) => (
        <>
          <Section title={s.overview.alerts} hint={t(s.overview.checkedAt, { time: formatDateTime(lang, data.checked_at) })}>
            {data.alerts.length === 0 ? (
              <p className="flex items-center gap-2 rounded-2xl border border-border bg-card p-4 text-sm text-foreground">
                <CircleCheck className="size-4 shrink-0 text-pine" aria-hidden />
                {s.overview.allGood}
              </p>
            ) : (
              <ul className="flex flex-col gap-2">
                {data.alerts.map((alert, i) => (
                  <AlertRow key={`${alert.code}-${i}`} alert={alert} lang={lang} strings={s} />
                ))}
              </ul>
            )}
          </Section>

          <Stats
            items={[
              {
                label: s.overview.users,
                value: formatNumber(lang, data.users.total),
                note: t(s.overview.newUsers, { count: formatNumber(lang, data.users.new_7d) }),
              },
              {
                label: s.overview.activeToday,
                value: formatNumber(lang, data.users.active_today),
                note: t(s.overview.active7d, { count: formatNumber(lang, data.users.active_7d) }),
              },
              { label: s.overview.trips, value: formatNumber(lang, data.trips_7d), note: s.range[7] },
              {
                label: s.overview.requests,
                value: formatNumber(lang, data.requests_24h),
                note: t(s.overview.errors, { count: formatNumber(lang, data.server_errors_24h) }),
              },
            ]}
          />

          <Section title={s.google.limitsTitle}>
            <GoogleLimits lang={lang} strings={s} report={data.google} />
          </Section>
        </>
      )}
    </Report>
  );
}

function AlertRow({ alert, lang, strings: s }: TAdminProps & { alert: TAlert }) {
  const Icon = alert.level === "critical" ? OctagonAlert : TriangleAlert;
  const values: Record<string, string> = {};
  for (const [key, value] of Object.entries(alert.params)) {
    values[key] =
      key === "reset_at"
        ? formatDateTime(lang, String(value))
        : key === "sku"
          ? labelOf(s.sku, String(value))
          : key === "family"
            ? labelOf(s.family, String(value))
            : typeof value === "number"
              ? formatNumber(lang, value)
              : String(value);
  }
  return (
    <li className="flex items-start gap-3 rounded-2xl border border-border bg-card p-4">
      <Icon className={`mt-0.5 size-4 shrink-0 ${alert.level === "critical" ? "text-destructive" : "text-ochre"}`} aria-hidden />
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-xs font-medium text-muted-foreground">{s.level[alert.level]}</span>
        <span className="text-sm text-foreground">{t(s.alert[alert.code], values)}</span>
      </div>
      <Link
        href={routes.admin(lang, alertSection[alert.code])}
        className="inline-flex h-10 shrink-0 items-center gap-1 rounded-lg px-2 text-sm font-medium text-primary hover:underline focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
      >
        {s.overview.details}
        <ArrowRight className="size-3.5" aria-hidden />
      </Link>
    </li>
  );
}
