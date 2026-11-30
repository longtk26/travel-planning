"use client";

import { useState } from "react";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { fetchSystem } from "../api/admin-api";
import { formatBytes, formatDateTime } from "../format";
import { useAdminReport } from "../hooks/use-admin-report";
import type { TAdminProps } from "../strings";
import type { TDays } from "../types";
import { DailyBars } from "./DailyBars";
import { DaysFilter, Empty, Panel, Report, Section, Stats } from "./Report";

export function SystemReport({ lang, strings: s }: TAdminProps) {
  const [days, setDays] = useState<TDays>(30);
  const query = useAdminReport("system", { days }, (signal) => fetchSystem(days, signal));
  const n = (value: number) => formatNumber(lang, value);
  return (
    <Report query={query} strings={s} filters={<DaysFilter value={days} onChange={setDays} strings={s} />}>
      {(data) => (
        <>
          <div className="grid gap-3 lg:grid-cols-2">
            <DailyBars
              lang={lang}
              strings={s}
              title={s.system.requests}
              bars={data.traffic.map((d) => ({
                day: d.day,
                value: d.requests,
                note: d.client_errors > 0 ? t(s.system.clientErrorsNote, { count: n(d.client_errors) }) : undefined,
              }))}
            />
            <DailyBars
              lang={lang}
              strings={s}
              tone="destructive"
              title={s.system.serverErrors}
              bars={data.traffic.map((d) => ({ day: d.day, value: d.server_errors }))}
            />
          </div>

          <Section title={s.system.data} hint={s.system.dataHint}>
            <Stats
              items={[
                {
                  label: s.system.curated,
                  value: n(data.data.curated),
                  note: data.data.stale_curated > 0 ? t(s.system.stale, { count: n(data.data.stale_curated) }) : s.system.fresh,
                },
                { label: s.system.places, value: n(data.data.places), note: t(s.system.withGoogle, { count: n(data.data.places_with_google) }) },
                { label: s.system.expired, value: n(data.data.expired_snapshots) },
                { label: s.system.review, value: n(data.data.needs_review) },
                { label: s.system.database, value: formatBytes(lang, data.data.database_bytes) },
                { label: s.system.startedAt, value: formatDateTime(lang, data.started_at) },
              ]}
            />
          </Section>

          <Section title={s.system.routes} hint={s.system.routesHint}>
            {data.routes.length === 0 ? (
              <Empty>{s.empty}</Empty>
            ) : (
              <Panel className="p-0 sm:p-0">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{s.system.route}</TableHead>
                      <TableHead className="text-right">{s.system.count}</TableHead>
                      <TableHead className="text-right">4xx</TableHead>
                      <TableHead className="text-right">5xx</TableHead>
                      <TableHead className="text-right">{s.avgMs}</TableHead>
                      <TableHead className="text-right">{s.system.maxMs}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.routes.map((r) => (
                      <TableRow key={`${r.method} ${r.route}`}>
                        <TableCell className="font-mono text-xs">
                          {r.method} {r.route}
                        </TableCell>
                        {[r.requests, r.client_errors, r.server_errors, r.avg_ms, r.max_ms].map((value, i) => (
                          <TableCell key={i} className="text-right tabular-nums">
                            {n(value)}
                          </TableCell>
                        ))}
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </Panel>
            )}
          </Section>
        </>
      )}
    </Report>
  );
}
