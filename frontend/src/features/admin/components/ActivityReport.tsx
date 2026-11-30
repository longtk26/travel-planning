"use client";

import { useState } from "react";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { fetchActivity } from "../api/admin-api";
import { labelOf } from "../format";
import { useAdminReport } from "../hooks/use-admin-report";
import type { TAdminProps } from "../strings";
import type { TDays } from "../types";
import { DailyBars } from "./DailyBars";
import { LimitMeter } from "./LimitMeter";
import { DaysFilter, Empty, Panel, Report, Section, Stats } from "./Report";

export function ActivityReport({ lang, strings: s }: TAdminProps) {
  const [days, setDays] = useState<TDays>(30);
  const query = useAdminReport("activity", { days }, (signal) => fetchActivity(days, signal));
  const n = (value: number) => formatNumber(lang, value);
  return (
    <Report query={query} strings={s} filters={<DaysFilter value={days} onChange={setDays} strings={s} />}>
      {(data) => (
        <>
          <Stats
            items={[
              { label: s.activity.trips, value: n(data.trips.created), note: t(s.activity.anonymous, { count: n(data.trips.anonymous) }) },
              { label: s.activity.groups, value: n(data.trips.groups) },
              { label: s.activity.costNotes, value: n(data.trips.cost_notes) },
              { label: s.activity.payments, value: n(data.trips.payments) },
            ]}
          />
          <DailyBars lang={lang} strings={s} title={s.activity.tripsByDay} bars={data.trips_by_day.map((d) => ({ day: d.day, value: d.count }))} />

          <Section title={s.activity.requests} hint={s.activity.requestsHint}>
            <div className="grid gap-3 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
              <LimitMeter lang={lang} strings={s} label={s.activity.requestCap} used={data.queue.this_month} limit={data.queue.monthly_cap} />
              <Stats
                items={[
                  { label: s.activity.queued, value: n(data.queue.queued) },
                  { label: s.activity.running, value: n(data.queue.running) },
                  { label: s.activity.ready, value: n(data.queue.ready) },
                  { label: s.activity.failed, value: n(data.queue.failed) },
                ]}
              />
            </div>
          </Section>

          <Section title={s.activity.destinations}>
            {data.destinations.length === 0 ? (
              <Empty>{s.empty}</Empty>
            ) : (
              <Panel className="p-0 sm:p-0">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{s.activity.destination}</TableHead>
                      <TableHead className="text-right">{s.activity.trips}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.destinations.map((d, i) => (
                      <TableRow key={`${d.name}-${i}`}>
                        <TableCell>
                          {d.name}
                          {d.requested && <span className="ml-2 text-xs text-muted-foreground">{s.activity.requested}</span>}
                        </TableCell>
                        <TableCell className="text-right tabular-nums">{n(d.trips)}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </Panel>
            )}
          </Section>

          <Section title={s.activity.generations} hint={s.activity.generationsHint}>
            {data.generations.length === 0 ? (
              <Empty>{s.empty}</Empty>
            ) : (
              <Panel className="p-0 sm:p-0">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>{s.activity.planner}</TableHead>
                      <TableHead className="text-right">{s.activity.attempts}</TableHead>
                      <TableHead className="text-right">{s.activity.accepted}</TableHead>
                      <TableHead className="text-right">{s.avgMs}</TableHead>
                      <TableHead className="text-right">{s.activity.tokens}</TableHead>
                      <TableHead className="text-right">{s.activity.cost}</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.generations.map((g) => (
                      <TableRow key={g.source}>
                        <TableCell>{labelOf(s.planner, g.source)}</TableCell>
                        <TableCell className="text-right tabular-nums">{n(g.attempts)}</TableCell>
                        <TableCell className="text-right tabular-nums">{n(g.accepted)}</TableCell>
                        <TableCell className="text-right tabular-nums">{n(g.avg_ms)}</TableCell>
                        <TableCell className="text-right tabular-nums">{n(g.input_tokens + g.output_tokens)}</TableCell>
                        <TableCell className="text-right tabular-nums">${formatNumber(lang, g.cost_usd, 2)}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </Panel>
            )}
          </Section>

          <Section title={s.activity.clicks}>
            {data.clicks.length === 0 ? <Empty>{s.empty}</Empty> : <Stats items={data.clicks.map((c) => ({ label: labelOf(s.channel, c.name), value: n(c.count) }))} />}
          </Section>
        </>
      )}
    </Report>
  );
}
