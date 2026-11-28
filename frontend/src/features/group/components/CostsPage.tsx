"use client";

import { useState } from "react";
import Link from "next/link";
import { Plus, Users } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { SignInButton } from "@/features/auth/components/SignInButton";
import { useMe } from "@/features/auth/hooks/use-me";
import { TripWorkspaceHeader } from "@/features/trips/components/TripWorkspaceHeader";
import type { TLocale } from "@/i18n/config";
import { routes } from "@/i18n/routes";
import { useCosts } from "../hooks/use-costs";
import { useSettle } from "../hooks/use-settle";
import type { TCostStrings } from "../strings";
import type { TCostNote } from "../types";
import { BillsView } from "./BillsView";
import { ConfirmDialog, type TConfirm } from "./ConfirmDialog";
import { CostNoteDialog } from "./CostNoteDialog";
import { CostNotesList } from "./CostNotesList";
import { SettleView } from "./SettleView";

type CostsPageProps = { lang: TLocale; tripId: string; strings: TCostStrings };

/** Group costs (E5-S8), member bills (E5-S9) and settling up (Epic 7). */
export function CostsPage({ lang, tripId, strings: s }: CostsPageProps) {
  const c = useCosts(tripId, lang, { saved: s.saved, deleted: s.deleted, error: s.error });
  const { user } = useMe();
  const [editing, setEditing] = useState<TCostNote | null>(null);
  const [open, setOpen] = useState(false);
  const [confirm, setConfirm] = useState<TConfirm>(null);
  const [tab, setTab] = useState("notes");
  const settle = useSettle(tripId, lang, { saved: s.saved, error: s.error, qrUnreadable: s.settle.qrUnreadable });

  if (c.isLoading) return <div className="h-96 animate-pulse rounded-2xl bg-muted" aria-hidden />;
  if (c.notGroup) {
    return (
      <div className="mx-auto flex max-w-xl flex-col items-start gap-3 rounded-2xl border border-border bg-card p-6">
        <p className="text-sm text-foreground">{s.notGroup}</p>
        <Button asChild className="h-11 rounded-xl px-5 font-semibold">
          <Link href={routes.tripGroup(lang, tripId)}>
            <Users data-icon="inline-start" />
            {s.createGroup}
          </Link>
        </Button>
      </div>
    );
  }
  if (!c.costs) {
    return (
      <div className="mx-auto flex max-w-xl flex-col items-start gap-3 rounded-2xl border border-border bg-card p-6">
        <h1 className="font-display text-2xl font-semibold text-foreground">{s.notFound}</h1>
        <p className="text-sm leading-relaxed text-muted-foreground">{s.notFoundHint}</p>
        {!user && <SignInButton label={s.auth.signIn} />}
      </div>
    );
  }
  const costs = c.costs;

  return (
    <div className="flex flex-col gap-8 pb-10">
      <TripWorkspaceHeader
        lang={lang}
        tripId={tripId}
        activeTab="costs"
        destination={costs.trip.destination}
        title={s.title}
        subtitle={s.subtitle}
        showStayTab={costs.trip.nights > 0}
        actions={
          costs.me_id ? (
            <Button
              className="h-9 rounded-lg px-3 font-semibold"
              onClick={() => {
                setEditing(null);
                setOpen(true);
              }}
            >
              <Plus data-icon="inline-start" />
              {s.add}
            </Button>
          ) : undefined
        }
        strings={s.workspace}
      />

      <Tabs value={tab} onValueChange={setTab} className="flex flex-col gap-5">
        <TabsList className="grid w-full grid-cols-3 rounded-xl bg-muted p-1 sm:flex sm:w-fit">
          <TabsTrigger value="notes" className="rounded-lg px-2 data-active:bg-card sm:px-4">
            {s.notes}
          </TabsTrigger>
          <TabsTrigger value="bills" className="rounded-lg px-2 data-active:bg-card sm:px-4">
            {s.bills}
          </TabsTrigger>
          <TabsTrigger value="settle" className="gap-1.5 rounded-lg px-2 data-active:bg-card sm:px-4">
            {s.settle.tab}
            {costs.settle.length > 0 && (
              <span className="rounded-full bg-primary px-1.5 font-mono text-[0.65rem] font-semibold text-primary-foreground">{costs.settle.length}</span>
            )}
          </TabsTrigger>
        </TabsList>
        <TabsContent value="notes" className="mt-0">
          <CostNotesList
            costs={costs}
            lang={lang}
            onEdit={(n) => {
              setEditing(n);
              setOpen(true);
            }}
            onDelete={(n) => setConfirm({ title: s.deleteConfirm, action: s.delete, onConfirm: () => c.remove.mutate(n.id) })}
            strings={s}
          />
        </TabsContent>
        <TabsContent value="bills" className="mt-0">
          <BillsView costs={costs} strings={s} onSettle={() => setTab("settle")} />
        </TabsContent>
        <TabsContent value="settle" className="mt-0">
          <SettleView costs={costs} lang={lang} settle={settle} onConfirm={setConfirm} strings={s} />
        </TabsContent>
      </Tabs>

      <CostNoteDialog
        open={open}
        note={editing}
        costs={costs}
        lang={lang}
        saving={c.save.isPending}
        onClose={() => setOpen(false)}
        onSave={(body) => c.save.mutate({ id: editing?.id, body }, { onSuccess: () => setOpen(false) })}
        strings={s}
      />
      <ConfirmDialog confirm={confirm} onClose={() => setConfirm(null)} cancel={s.cancel} />
    </div>
  );
}
