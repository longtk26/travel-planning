"use client";

import { useState, type FormEvent } from "react";
import { Search } from "lucide-react";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { initials } from "@/features/auth/components/AccountMenu";
import { t } from "@/i18n/translate";
import { formatNumber } from "@/lib/format";
import { fetchUsers } from "../api/admin-api";
import { formatDate, formatDateTime } from "../format";
import { useAdminReport } from "../hooks/use-admin-report";
import type { TAdminProps } from "../strings";
import type { TDays, TUserSort } from "../types";
import { DailyBars } from "./DailyBars";
import { DaysFilter, Empty, Panel, Report, Section, Stats } from "./Report";

const sorts: TUserSort[] = ["last_seen", "created", "trips", "google"];

export function UsersReport({ lang, strings: s }: TAdminProps) {
  const [days, setDays] = useState<TDays>(30);
  const [sort, setSort] = useState<TUserSort>("last_seen");
  const [text, setText] = useState("");
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const params = { q, sort, days, page };
  const query = useAdminReport("users", params, (signal) => fetchUsers(params, signal));

  function onSearch(e: FormEvent) {
    e.preventDefault();
    setQ(text.trim());
    setPage(1);
  }

  return (
    <Report query={query} strings={s} filters={<DaysFilter value={days} onChange={setDays} strings={s} />}>
      {(data) => {
        const pages = Math.max(1, Math.ceil(data.total / data.page_size));
        return (
          <>
            <Stats
              items={[
                { label: s.users.total, value: formatNumber(lang, data.stats.total) },
                { label: s.users.activeToday, value: formatNumber(lang, data.stats.active_today) },
                {
                  label: s.users.active7d,
                  value: formatNumber(lang, data.stats.active_7d),
                  note: t(s.users.active30d, { count: formatNumber(lang, data.stats.active_30d) }),
                },
                {
                  label: s.users.new7d,
                  value: formatNumber(lang, data.stats.new_7d),
                  note: t(s.users.new30d, { count: formatNumber(lang, data.stats.new_30d) }),
                },
              ]}
            />
            <div className="grid gap-3 lg:grid-cols-2">
              <DailyBars lang={lang} strings={s} title={s.users.newByDay} bars={data.new_by_day.map((d) => ({ day: d.day, value: d.count }))} />
              <DailyBars lang={lang} strings={s} title={s.users.activeByDay} headline="today" bars={data.active_by_day.map((d) => ({ day: d.day, value: d.count }))} />
            </div>

            <Section title={s.users.list} hint={s.users.listHint}>
              <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <form role="search" onSubmit={onSearch} className="flex gap-2">
                  <label htmlFor="admin-user-search" className="sr-only">
                    {s.users.search}
                  </label>
                  <Input
                    id="admin-user-search"
                    type="search"
                    maxLength={100}
                    value={text}
                    onChange={(e) => setText(e.target.value)}
                    placeholder={s.users.search}
                    className="h-10 rounded-xl bg-card sm:w-72"
                  />
                  <Button type="submit" variant="outline" className="h-10 rounded-xl px-3" aria-label={s.users.search}>
                    <Search />
                  </Button>
                </form>
                <Select
                  value={sort}
                  onValueChange={(v) => {
                    setSort(v as TUserSort);
                    setPage(1);
                  }}
                >
                  <SelectTrigger aria-label={s.users.sortLabel} className="h-10 rounded-xl bg-card">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {sorts.map((value) => (
                      <SelectItem key={value} value={value}>
                        {s.users.sort[value]}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              {data.items.length === 0 ? (
                <Empty>{s.users.none}</Empty>
              ) : (
                <Panel className="p-0 sm:p-0">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>{s.users.user}</TableHead>
                        <TableHead>{s.users.lastSeen}</TableHead>
                        <TableHead>{s.users.created}</TableHead>
                        <TableHead className="h-auto py-2 text-right whitespace-normal">{s.users.sessions}</TableHead>
                        <TableHead className="h-auto py-2 text-right whitespace-normal">{s.users.trips}</TableHead>
                        <TableHead className="h-auto py-2 text-right whitespace-normal">{s.users.groups}</TableHead>
                        <TableHead className="h-auto py-2 text-right whitespace-normal">{s.users.requested}</TableHead>
                        <TableHead className="h-auto py-2 text-right whitespace-normal">{s.users.googleCalls}</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {data.items.map((u) => (
                        <TableRow key={u.id}>
                          <TableCell>
                            <span className="flex items-center gap-2.5">
                              <Avatar className="size-8">
                                {u.avatar_url && <AvatarImage src={u.avatar_url} alt="" referrerPolicy="no-referrer" />}
                                <AvatarFallback className="bg-secondary text-xs font-semibold text-secondary-foreground">{initials(u.name)}</AvatarFallback>
                              </Avatar>
                              <span className="flex min-w-0 flex-col">
                                <span className="font-medium text-foreground">
                                  {u.name}
                                  {u.is_admin && <span className="ml-2 text-xs font-normal text-muted-foreground">{s.users.admin}</span>}
                                </span>
                                <span className="text-xs text-muted-foreground">{u.email}</span>
                              </span>
                            </span>
                          </TableCell>
                          <TableCell className="tabular-nums">{u.last_seen_at ? formatDateTime(lang, u.last_seen_at) : s.users.never}</TableCell>
                          <TableCell className="tabular-nums">{formatDate(lang, u.created_at)}</TableCell>
                          {[u.sessions, u.trips, u.groups, u.requested, u.google_calls].map((n, i) => (
                            <TableCell key={i} className="text-right tabular-nums">
                              {formatNumber(lang, n)}
                            </TableCell>
                          ))}
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </Panel>
              )}
              <div className="flex flex-wrap items-center justify-between gap-3 text-sm text-muted-foreground">
                <span aria-live="polite">{t(s.users.count, { count: formatNumber(lang, data.total), page: data.page, pages })}</span>
                {pages > 1 && (
                  <span className="flex gap-2">
                    <Button variant="outline" className="h-10 rounded-xl" disabled={page <= 1} onClick={() => setPage(page - 1)}>
                      {s.users.previous}
                    </Button>
                    <Button variant="outline" className="h-10 rounded-xl" disabled={page >= pages} onClick={() => setPage(page + 1)}>
                      {s.users.next}
                    </Button>
                  </span>
                )}
              </div>
            </Section>
          </>
        );
      }}
    </Report>
  );
}
