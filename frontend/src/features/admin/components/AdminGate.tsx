"use client";

import type { ReactNode } from "react";
import { ShieldAlert } from "lucide-react";
import { SignInButton } from "@/features/auth/components/SignInButton";
import { useMe } from "@/features/auth/hooks/use-me";
import type { TAdminStrings } from "../strings";

type AdminGateProps = { strings: TAdminStrings; signIn: string; children: ReactNode };

/** Shows the admin pages to admins only. The API checks every request again: this is only what people see. */
export function AdminGate({ strings: s, signIn, children }: AdminGateProps) {
  const { user, isLoading } = useMe();
  if (isLoading) return <div className="h-64 animate-pulse rounded-2xl bg-muted" aria-hidden />;
  if (user?.is_admin) return children;
  return (
    <div className="flex flex-col items-start gap-4 rounded-2xl border border-border bg-card p-6 sm:p-8">
      <ShieldAlert className="size-6 text-primary" aria-hidden />
      <p className="text-base text-foreground">{user ? s.forbidden : s.needSignIn}</p>
      {!user && <SignInButton label={signIn} />}
    </div>
  );
}
