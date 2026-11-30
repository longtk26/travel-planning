"use client";

import { useState } from "react";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { fetchGoogleUsage } from "../api/admin-api";
import { formatDateTime, labelOf, lastDays } from "../format";
import { useAdminReport } from "../hooks/use-admin-report";
import type { TAdminProps } from "../strings";
import type { TDays } from "../types";
import { DailyBars } from "./DailyBars";
import { GoogleLimits } from "./GoogleLimits";
import { DaysFilter, Empty, Panel, Report, Section } from "./Report";

export function GoogleReport({ lang, strings: s }: TAdminProps) {
  const [days, setDays] = useState<TDays>(30);
  const query = useAdminReport("google", { days }, (signal) => fetchGoogleUsage(days, signal));
  return (
    <Report query={query} strings={s} filters={<DaysFilter value={days} onChange={setDays} strings={s} />}>
      {(data) => (
        <>
          <Section title={s.google.limitsTitle} hint={s.google.limitsHint}>
            <GoogleLimits lang={lang} strings={s} report={data.report} />
          </Section>

          <Section title={s.google.history} hint={s.google.historyHint}>
            <div className="grid gap-3 lg:grid-cols-2">
              {data.report.skus.map(({ sku }) => {
                const byDay = new Map(data.history.filter((h) => h.sku === sku).map((h) => [h.day, h]));
                return (
                  <DailyBars
                    key={sku}
                    lang={lang}
                    strings={s}
                    title={labelOf(s.sku, sku)}
                    bars={lastDays(data.report.billing_day, days).map((day) => {
                      const h = byDay.get(day);
                      return {
                        day,
                        value: h?.calls ?? 0,
                        note: h?.refused ? t(s.google.refused, { count: formatNumber(lang, h.refused) }) : undefined,
                      };
                    })}
                  />
                );
              })}
            </div>
          </Section>

          <Section title={s.google.purposes} hint={s.google.purposesHint}>
            {data.purposes.length === 0 ? (
              <Empty>{s.empty}</Empty>
            ) : (
              <Panel className="p-0 sm:p-0">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{s.google.purpose}</TableHead>
                      <TableHead>{s.google.api}</TableHead>
                      <TableHead className="text-right">{s.google.calls}</TableHead>
                      <TableHead className="text-right">{s.google.failed}</TableHead>
                      <TableHead className="text-right">{s.avgMs}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.purposes.map((p) => (
                      <TableRow key={`${p.purpose}-${p.sku}`}>
                        <TableCell>{labelOf(s.purpose, p.purpose)}</TableCell>
                        <TableCell className="text-muted-foreground">{labelOf(s.sku, p.sku)}</TableCell>
                        <TableCell className="text-right tabular-nums">{formatNumber(lang, p.calls)}</TableCell>
                        <TableCell className="text-right tabular-nums">{formatNumber(lang, p.failed)}</TableCell>
                        <TableCell className="text-right tabular-nums">{formatNumber(lang, p.avg_ms)}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </Panel>
            )}
          </Section>

          <Section title={s.google.users} hint={s.google.usersHint}>
            {data.users.length === 0 ? (
              <Empty>{s.empty}</Empty>
            ) : (
              <Panel className="p-0 sm:p-0">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{s.users.user}</TableHead>
                      <TableHead className="text-right">{s.google.calls}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.users.map((u) => (
                      <TableRow key={u.id}>
                        <TableCell>
                          {u.name} <span className="text-muted-foreground">{u.email}</span>
                        </TableCell>
                        <TableCell className="text-right tabular-nums">{formatNumber(lang, u.calls)}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </Panel>
            )}
          </Section>

          <Section title={s.google.failures} hint={s.google.failuresHint}>
            {data.failures.length === 0 ? (
              <Empty>{s.google.noFailures}</Empty>
            ) : (
              <Panel className="p-0 sm:p-0">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{s.google.error}</TableHead>
                      <TableHead>{s.google.purpose}</TableHead>
                      <TableHead>{s.google.api}</TableHead>
                      <TableHead className="text-right">{s.google.count}</TableHead>
                      <TableHead className="text-right">{s.google.lastAt}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.failures.map((f) => (
                      <TableRow key={[f.sku, f.purpose, f.outcome, f.error_code].join()}>
                        <TableCell>
                          <code className="font-mono text-xs">{f.error_code}</code>
                          {f.outcome === "limited" && <span className="ml-2 text-xs text-muted-foreground">{s.google.ownLimit}</span>}
                        </TableCell>
                        <TableCell>{labelOf(s.purpose, f.purpose)}</TableCell>
                        <TableCell className="text-muted-foreground">{labelOf(s.sku, f.sku)}</TableCell>
                        <TableCell className="text-right tabular-nums">{formatNumber(lang, f.count)}</TableCell>
                        <TableCell className="text-right tabular-nums">{formatDateTime(lang, f.last_at)}</TableCell>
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
