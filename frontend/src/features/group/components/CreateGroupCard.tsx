"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Users } from "lucide-react";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SignInButton } from "@/features/auth/components/SignInButton";
import { useMe } from "@/features/auth/hooks/use-me";
import type { TGroupStrings } from "../strings";

const schema = z.object({ name: z.string().trim().min(1).max(100) });
type TCreateGroupValues = z.infer<typeof schema>;

type CreateGroupCardProps = {
  defaultName: string;
  creating: boolean;
  onCreate: (name: string) => void;
  strings: TGroupStrings;
};

/** E5-S1: turn the trip into a group trip (Google account required). */
export function CreateGroupCard({ defaultName, creating, onCreate, strings: s }: CreateGroupCardProps) {
  const { user, isLoading } = useMe();
  const form = useForm<TCreateGroupValues>({ resolver: zodResolver(schema), defaultValues: { name: defaultName } });

  return (
    <section className="mx-auto flex max-w-xl flex-col gap-4 rounded-2xl border border-border bg-card p-6">
      <span className="flex size-11 items-center justify-center rounded-xl bg-secondary" aria-hidden>
        <Users className="size-5 text-primary" />
      </span>
      <h1 className="font-display text-3xl font-semibold tracking-tight text-foreground">{s.createTitle}</h1>
      <p className="text-sm leading-relaxed text-muted-foreground">{s.createHint}</p>
      {isLoading ? null : !user ? (
        <div className="flex flex-col items-start gap-2">
          <p className="text-sm text-foreground">{s.signInToCreate}</p>
          <SignInButton label={s.auth.signIn} />
          <p className="text-xs text-muted-foreground">{s.auth.privacyNote}</p>
        </div>
      ) : (
        <form onSubmit={form.handleSubmit((v) => onCreate(v.name))} className="flex flex-col gap-3">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="group-name">{s.createName}</Label>
            <Input id="group-name" placeholder={s.createNamePlaceholder} className="h-11 rounded-xl" {...form.register("name")} />
          </div>
          <Button type="submit" className="h-11 w-fit rounded-xl px-5 font-semibold" disabled={creating}>
            {creating ? s.creating : s.create}
          </Button>
        </form>
      )}
    </section>
  );
}
