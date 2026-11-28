"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { CalendarDays, Receipt, Settings2, Users } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { SignInButton } from "@/features/auth/components/SignInButton";
import { useMe } from "@/features/auth/hooks/use-me";
import { TripWorkspaceHeader } from "@/features/trips/components/TripWorkspaceHeader";
import { formatTripDates } from "@/features/trips/format";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { t } from "@/i18n/translate";
import { ApiError } from "@/lib/api-client";
import { removeMember } from "../api/group-api";
import { useGroup } from "../hooks/use-group";
import type { TGroupStrings } from "../strings";
import type { TGroup, TMember } from "../types";
import { ActivityFeed } from "./ActivityFeed";
import { ConfirmDialog, type TConfirm } from "./ConfirmDialog";
import { CreateGroupCard } from "./CreateGroupCard";
import { InviteCard } from "./InviteCard";
import { MemberList, type TMemberActions } from "./MemberList";

type GroupPageProps = { lang: TLocale; tripId: string; strings: TGroupStrings };

/** The trip's group (Epic 5): members and roles, invite link, settings and activity. */
export function GroupPage({ lang, tripId, strings: s }: GroupPageProps) {
  const g = useGroup(tripId, lang, { saved: s.saved, error: s.error });
  const { user } = useMe();
  const router = useRouter();
  const [confirm, setConfirm] = useState<TConfirm>(null);

  if (g.isLoading) return <div className="h-96 animate-pulse rounded-2xl bg-muted" aria-hidden />;
  if (g.notGroup) {
    return <CreateGroupCard defaultName="" creating={g.create.isPending} onCreate={(name) => g.create.mutate(name)} strings={s} />;
  }
  if (!g.group) {
    return (
      <div className="mx-auto flex max-w-xl flex-col items-start gap-3 rounded-2xl border border-border bg-card p-6">
        <h1 className="font-display text-2xl font-semibold text-foreground">{s.notFound}</h1>
        <p className="text-sm leading-relaxed text-muted-foreground">{s.notFoundHint}</p>
        {!user && <SignInButton label={s.auth.signIn} />}
      </div>
    );
  }
  const group: TGroup = g.group;
  const { api } = g;

  const actions: TMemberActions = {
    makeTreasurer: (m) => g.act(() => api.changeRole(tripId, m.id, "treasurer", lang)),
    makeMember: (m) => g.act(() => api.changeRole(tripId, m.id, "member", lang)),
    makeOwner: (m) =>
      setConfirm({
        title: s.makeOwner,
        body: t(s.makeOwnerConfirm, { name: m.name }),
        action: s.confirm,
        onConfirm: () => g.act(() => api.transferOwnership(tripId, m.id, lang)),
      }),
    remove: (m) =>
      setConfirm({
        title: t(s.removeConfirm, { name: m.name }),
        action: s.remove,
        onConfirm: () =>
          g.act(() => api.removeMember(tripId, m.id, false, lang), {
            onError: (e) => {
              if (!(e instanceof ApiError && e.status === 409)) return false;
              setConfirm({
                title: s.remove,
                body: t(s.removeHasCosts, { name: m.name }),
                action: s.remove,
                onConfirm: () => g.act(() => api.removeMember(tripId, m.id, true, lang)),
              });
              return true;
            },
          }),
      }),
    leave: (m: TMember) =>
      setConfirm({
        title: s.leave,
        body: s.leaveConfirm,
        action: s.leave,
        onConfirm: () =>
          void removeMember(tripId, m.id, true, lang)
            .then(() => router.push(routes.trips(lang)))
            .catch((e: Error) => toast.error(e.message || s.error)),
      }),
    approve: (m) => g.act(() => api.resolveClaim(tripId, m.id, true, lang)),
    reject: (m) => g.act(() => api.resolveClaim(tripId, m.id, false, lang)),
    addMember: (email) => g.act(() => api.addMember(tripId, email, lang)),
  };

  return (
    <div className="flex flex-col gap-8 pb-10">
      <TripWorkspaceHeader
        lang={lang}
        tripId={tripId}
        activeTab="group"
        destination={group.trip.destination}
        title={group.name}
        chips={[
          { icon: <CalendarDays className="size-3.5 text-primary" />, text: formatTripDates(lang, group.trip.start_date, group.trip.days) },
          { icon: <Users className="size-3.5 text-primary" />, text: t(s.membersCount, { count: group.members.filter((m) => m.status === "joined").length }) },
        ]}
        showStayTab={group.trip.nights > 0}
        actions={
          <Button asChild className="h-9 rounded-lg px-3 font-semibold">
            <Link href={routes.tripCosts(lang, tripId)}>
              <Receipt data-icon="inline-start" />
              {s.openCosts}
            </Link>
          </Button>
        }
        strings={s.workspace}
      />

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)] lg:items-start">
        <MemberList members={group.members} canManage={group.can_manage} disabled={g.busy} actions={actions} strings={s} />
        <div className="flex flex-col gap-6">
          {group.can_manage && (
            <InviteCard
              lang={lang}
              invite={group.invite}
              disabled={g.busy}
              onRegenerate={() => g.act(() => api.inviteAction(tripId, "regenerate", lang))}
              onRevoke={() => g.act(() => api.inviteAction(tripId, "revoke", lang))}
              strings={s}
            />
          )}
          {group.can_manage && <GroupSettings key={group.name + group.edit_permission} group={group} g={g} tripId={tripId} lang={lang} strings={s} />}
          <ActivityFeed items={group.activity} lang={lang} strings={s} />
        </div>
      </div>
      <ConfirmDialog confirm={confirm} onClose={() => setConfirm(null)} cancel={s.cancel} />
    </div>
  );
}

type GroupSettingsProps = {
  group: TGroup;
  g: ReturnType<typeof useGroup>;
  tripId: string;
  lang: TLocale;
  strings: TGroupStrings;
};

/** E5-S5: rename the group and choose who may change the plan. */
function GroupSettings({ group, g, tripId, lang, strings: s }: GroupSettingsProps) {
  const [name, setName] = useState(group.name);
  return (
    <section className="flex flex-col gap-4 rounded-2xl border border-border bg-card p-5" aria-labelledby="settings-title">
      <h2 id="settings-title" className="flex items-center gap-2 font-mono text-xs font-semibold tracking-[0.14em] uppercase text-muted-foreground">
        <Settings2 className="size-4" aria-hidden />
        {s.settings}
      </h2>
      <form
        className="flex flex-col gap-1.5"
        onSubmit={(e) => {
          e.preventDefault();
          if (name.trim() && name.trim() !== group.name) g.act(() => g.api.updateGroup(tripId, { name: name.trim() }, lang));
        }}
      >
        <Label htmlFor="group-rename">{s.rename}</Label>
        <div className="flex gap-2">
          <Input id="group-rename" value={name} maxLength={100} onChange={(e) => setName(e.target.value)} className="h-10 rounded-xl" />
          <Button type="submit" variant="outline" className="h-10 rounded-xl px-4" disabled={g.busy || !name.trim() || name.trim() === group.name}>
            {s.save}
          </Button>
        </div>
      </form>
      <div className="flex flex-col gap-2">
        <span className="text-sm font-medium text-foreground">{s.editPermission}</span>
        <RadioGroup
          value={group.edit_permission}
          onValueChange={(v) => g.act(() => g.api.updateGroup(tripId, { edit_permission: v }, lang))}
          className="flex flex-col gap-2"
        >
          {(["owner", "members"] as const).map((v) => (
            <label key={v} className="flex items-center gap-2 text-sm text-foreground">
              <RadioGroupItem value={v} disabled={g.busy} />
              {v === "owner" ? s.editOwner : s.editMembers}
            </label>
          ))}
        </RadioGroup>
      </div>
    </section>
  );
}
