"use client";

import { useEffect } from "react";
import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { ChartColumn, LogIn, LogOut, Route } from "lucide-react";
import { toast } from "sonner";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { TLocale } from "@/i18n/config";
import type { TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";
import { signInHref, signOut } from "../api/auth-api";
import { useMe } from "../hooks/use-me";

type AccountMenuProps = { lang: TLocale; strings: TDictionary["auth"] };

export function initials(name: string): string {
  return (
    name
      .split(/\s+/)
      .filter(Boolean)
      .slice(-2)
      .map((w) => w[0]?.toUpperCase())
      .join("") || "?"
  );
}

/** Header account control: "Sign in with Google", or the signed-in user's menu (Epic 5 / E8-S1). */
export function AccountMenu({ lang, strings: s }: AccountMenuProps) {
  const { me, user, isLoading } = useMe();
  const pathname = usePathname();
  const search = useSearchParams();
  const router = useRouter();
  const queryClient = useQueryClient();

  // Back from Google with ?auth=failed: say so once and clean the URL.
  useEffect(() => {
    if (search.get("auth") !== "failed") return;
    toast.error(s.failed);
    const params = new URLSearchParams(search.toString());
    params.delete("auth");
    router.replace(params.size ? `${pathname}?${params}` : pathname);
  }, [search, pathname, router, s.failed]);

  if (isLoading) return <div className="size-8 rounded-full bg-muted" aria-hidden />;

  if (!user) {
    const here = pathname + (search.size ? `?${search}` : "");
    if (me && !me.google_enabled) return null;
    return (
      <Button asChild variant="outline" size="sm" className="h-8 rounded-lg px-2.5">
        <a href={signInHref(here)} title={s.signIn}>
          <LogIn data-icon="inline-start" />
          <span className="hidden sm:inline">{s.signInShort}</span>
        </a>
      </Button>
    );
  }

  async function onSignOut() {
    try {
      await signOut();
      queryClient.clear();
      toast.success(s.signedOut);
      router.push(routes.home(lang));
      router.refresh();
    } catch {
      toast.error(s.failed);
    }
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <button
          type="button"
          aria-label={user.name}
          className="rounded-full focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          <Avatar className="size-8">
            {user.avatar_url && <AvatarImage src={user.avatar_url} alt="" referrerPolicy="no-referrer" />}
            <AvatarFallback className="bg-secondary text-xs font-semibold text-secondary-foreground">{initials(user.name)}</AvatarFallback>
          </Avatar>
        </button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-60">
        <DropdownMenuLabel className="flex flex-col gap-0.5">
          <span className="truncate text-sm font-semibold text-foreground">{user.name}</span>
          <span className="truncate text-xs font-normal text-muted-foreground">{user.email}</span>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem asChild>
          <Link href={routes.trips(lang)}>
            <Route />
            {s.myTrips}
          </Link>
        </DropdownMenuItem>
        {user.is_admin && (
          <DropdownMenuItem asChild>
            <Link href={routes.admin(lang)}>
              <ChartColumn />
              {s.admin}
            </Link>
          </DropdownMenuItem>
        )}
        <DropdownMenuItem onSelect={() => void onSignOut()}>
          <LogOut />
          {s.signOut}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
