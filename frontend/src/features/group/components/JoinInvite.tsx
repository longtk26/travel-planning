"use client";

import Link from "next/link";
import { CalendarDays, Hourglass, Users } from "lucide-react";
import { Button } from "@/components/ui/button";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { SignInButton } from "@/features/auth/components/SignInButton";
import { useMe } from "@/features/auth/hooks/use-me";
import { formatTripDates } from "@/features/trips/format";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { useJoin } from "../hooks/use-join";
import type { TJoinStrings } from "../strings";

type JoinInviteProps = { lang: TLocale; code: string; strings: TJoinStrings };

/** E5-S2: a friend opens the invite link from Zalo/Messenger, signs in with Google and joins (or claims a name). */
export function JoinInvite({ lang, code, strings: s }: JoinInviteProps) {
  const j = useJoin(code, lang);
  const { user, isLoading: meLoading } = useMe();
  const p = j.preview;

  if (j.isLoading || meLoading) return <div className="mx-auto h-72 max-w-xl animate-pulse rounded-2xl bg-muted" aria-hidden />;
  if (!p) {
    return (
      <div className="mx-auto max-w-xl rounded-2xl border border-border bg-card p-6 text-sm text-foreground">{s.invalid}</div>
    );
  }
  const tripHref = routes.trip(lang, p.trip.id);

  return (
    <section className="mx-auto flex max-w-xl flex-col gap-5 rounded-2xl border border-border bg-card p-6 shadow-2xs">
      <span className="font-mono text-xs font-medium tracking-wider uppercase text-primary">{s.eyebrow}</span>
      <div className="flex flex-col gap-2">
        <h1 className="font-display text-3xl font-semibold tracking-tight text-foreground">{t(s.title, { name: p.group_name })}</h1>
        <p className="text-sm text-muted-foreground">{t(s.by, { owner: p.owner_name, destination: p.trip.destination.name })}</p>
      </div>
      <ul className="flex flex-wrap gap-2">
        <li className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-background px-2.5 py-1 font-mono text-xs tabular-nums text-foreground">
          <CalendarDays className="size-3.5 text-primary" aria-hidden />
          {formatTripDates(lang, p.trip.start_date, p.trip.days)}
        </li>
        <li className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-background px-2.5 py-1 font-mono text-xs tabular-nums text-foreground">
          <Users className="size-3.5 text-primary" aria-hidden />
          {t(s.members, { count: p.member_count })}
        </li>
      </ul>

      {p.already_member ? (
        <div className="flex flex-col items-start gap-3">
          <p className="text-sm text-foreground">{s.already}</p>
          <Button asChild className="h-11 rounded-xl px-5 font-semibold">
            <Link href={tripHref}>{s.openTrip}</Link>
          </Button>
        </div>
      ) : p.pending_claim ? (
        <p className="flex items-start gap-2 rounded-xl bg-ochre-soft px-3.5 py-2.5 text-sm text-foreground">
          <Hourglass className="mt-0.5 size-4 shrink-0 text-ochre" aria-hidden />
          {s.pending}
        </p>
      ) : !p.valid ? (
        <p className="rounded-xl bg-muted px-3.5 py-2.5 text-sm text-foreground">{p.reason === "full" ? s.full : s.expired}</p>
      ) : !user ? (
        <div className="flex flex-col items-start gap-2">
          <SignInButton label={s.signIn} />
          <p className="text-xs text-muted-foreground">{s.auth.privacyNote}</p>
        </div>
      ) : (
        <div className="flex flex-col gap-4">
          {p.guests.length > 0 && (
            <div className="flex flex-col gap-2">
              <span className="text-sm font-semibold text-foreground">{s.claimTitle}</span>
              <span className="text-xs leading-relaxed text-muted-foreground">{s.claimHint}</span>
              <RadioGroup value={j.claim} onValueChange={j.setClaim} className="flex flex-col gap-2">
                {[...p.guests, { id: "", name: s.notMe }].map((g) => (
                  <label key={g.id || "none"} className="flex items-center gap-2 rounded-lg border border-border px-3 py-2 text-sm text-foreground">
                    <RadioGroupItem value={g.id} />
                    {g.name}
                  </label>
                ))}
              </RadioGroup>
            </div>
          )}
          <Button className="h-11 w-fit rounded-xl px-5 font-semibold" onClick={() => j.join.mutate()} disabled={j.join.isPending}>
            {j.join.isPending ? s.joining : s.join}
          </Button>
        </div>
      )}
    </section>
  );
}
