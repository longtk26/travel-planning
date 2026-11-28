"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Crown, MoreHorizontal, UserPlus, Wallet } from "lucide-react";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { t } from "@/i18n/translate";
import { cn } from "@/lib/utils";
import type { TGroupStrings } from "../strings";
import type { TMember } from "../types";
import { MemberAvatar } from "./MemberAvatar";

const memberSchema = z.object({ email: z.email().max(320) });
type TMemberValues = z.infer<typeof memberSchema>;

export type TMemberActions = {
  makeTreasurer: (m: TMember) => void;
  makeMember: (m: TMember) => void;
  makeOwner: (m: TMember) => void;
  remove: (m: TMember) => void;
  leave: (m: TMember) => void;
  approve: (m: TMember) => void;
  reject: (m: TMember) => void;
  addMember: (email: string) => void;
};

type MemberListProps = {
  members: TMember[];
  canManage: boolean;
  disabled: boolean;
  actions: TMemberActions;
  strings: TGroupStrings;
};

const roleTone: Record<TMember["role"], string> = {
  owner: "bg-secondary text-secondary-foreground",
  treasurer: "bg-pine-soft text-pine-foreground",
  member: "bg-muted text-muted-foreground",
};

/** E5-S3/S4: members with their codes and roles; the owner manages roles, guests and claims. */
export function MemberList({ members, canManage, disabled, actions, strings: s }: MemberListProps) {
  const joined = members.filter((m) => m.status === "joined");
  const left = members.filter((m) => m.status === "left");
  const form = useForm<TMemberValues>({ resolver: zodResolver(memberSchema), defaultValues: { email: "" } });

  function row(m: TMember) {
    const self = m.is_me;
    const manageable = canManage && m.role !== "owner" && m.status === "joined";
    return (
      <li key={m.id} className={cn("flex flex-col gap-2 rounded-xl px-2 py-2", m.status === "left" && "opacity-60")}>
        <div className="flex items-center gap-3">
          <MemberAvatar member={m} />
          <div className="flex min-w-0 flex-1 flex-col">
            <span className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-sm font-semibold text-foreground">
              <span className="truncate">{m.name}</span>
              {self && <span className="text-xs font-normal text-muted-foreground">({s.you})</span>}
              <span className={cn("rounded-md px-1.5 py-0.5 font-mono text-[0.65rem] font-medium", roleTone[m.role])}>
                {m.role === "owner" && <Crown className="mr-0.5 inline size-3" aria-hidden />}
                {m.role === "treasurer" && <Wallet className="mr-0.5 inline size-3" aria-hidden />}
                {s.roles[m.role]}
              </span>
              {m.is_guest && <span className="rounded-md bg-muted px-1.5 py-0.5 font-mono text-[0.65rem] text-muted-foreground">{s.guest}</span>}
              {m.status === "left" && <span className="font-mono text-[0.65rem] text-muted-foreground">{s.left}</span>}
            </span>
            <span className="truncate font-mono text-xs tabular-nums text-muted-foreground">
              {m.code}
              {m.email && ` · ${m.email}`}
            </span>
          </div>
          {(manageable || (self && m.role !== "owner" && m.status === "joined")) && (
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon" className="size-8 rounded-lg" disabled={disabled} aria-label={s.settings}>
                  <MoreHorizontal />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-56">
                {manageable && !m.is_guest && m.role !== "treasurer" && (
                  <DropdownMenuItem onSelect={() => actions.makeTreasurer(m)}>{s.makeTreasurer}</DropdownMenuItem>
                )}
                {manageable && m.role === "treasurer" && <DropdownMenuItem onSelect={() => actions.makeMember(m)}>{s.makeMember}</DropdownMenuItem>}
                {manageable && !m.is_guest && <DropdownMenuItem onSelect={() => actions.makeOwner(m)}>{s.makeOwner}</DropdownMenuItem>}
                {manageable && !self && (
                  <>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem variant="destructive" onSelect={() => actions.remove(m)}>
                      {s.remove}
                    </DropdownMenuItem>
                  </>
                )}
                {self && (
                  <DropdownMenuItem variant="destructive" onSelect={() => actions.leave(m)}>
                    {s.leave}
                  </DropdownMenuItem>
                )}
              </DropdownMenuContent>
            </DropdownMenu>
          )}
        </div>
        {canManage && m.claim_name && (
          <div className="ml-12 flex flex-wrap items-center gap-2 rounded-lg bg-ochre-soft px-3 py-2 text-xs text-foreground">
            <span className="flex-1">{t(s.claimRequest, { name: m.claim_name })}</span>
            <Button size="sm" className="h-7 rounded-lg" disabled={disabled} onClick={() => actions.approve(m)}>
              {s.approve}
            </Button>
            <Button size="sm" variant="ghost" className="h-7 rounded-lg" disabled={disabled} onClick={() => actions.reject(m)}>
              {s.reject}
            </Button>
          </div>
        )}
      </li>
    );
  }

  return (
    <section className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-5" aria-labelledby="members-title">
      <div className="flex items-baseline justify-between gap-2">
        <h2 id="members-title" className="font-display text-xl font-semibold tracking-tight text-foreground">
          {s.members}
        </h2>
        <span className="font-mono text-xs text-muted-foreground">{t(s.membersCount, { count: joined.length })}</span>
      </div>
      <ul className="flex flex-col gap-0.5">{[...joined, ...left].map(row)}</ul>
      {canManage && (
        <form
          onSubmit={form.handleSubmit((v) => {
            actions.addMember(v.email.trim().toLowerCase());
            form.reset();
          })}
          className="ticket-divider flex flex-col gap-2 pt-4"
        >
          <span className="text-sm font-semibold text-foreground">{s.addGuest}</span>
          <span className="text-xs text-muted-foreground">{s.addGuestHint}</span>
          <div className="flex flex-wrap gap-2">
            <Input
              type="email"
              inputMode="email"
              autoComplete="off"
              placeholder={s.guestEmail}
              aria-invalid={Boolean(form.formState.errors.email)}
              className="h-10 min-w-48 flex-1 rounded-xl"
              {...form.register("email")}
            />
            <Button type="submit" variant="outline" className="h-10 rounded-xl px-4" disabled={disabled}>
              <UserPlus data-icon="inline-start" />
              {s.add}
            </Button>
          </div>
          {form.formState.errors.email && <span className="text-xs text-destructive">{s.emailInvalid}</span>}
        </form>
      )}
    </section>
  );
}
