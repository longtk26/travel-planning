"use client";

import { LogIn } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { signInHref } from "../api/auth-api";

type SignInButtonProps = {
  label: string;
  /** Where to come back after Google; defaults to the current page. */
  next?: string;
  className?: string;
  variant?: "default" | "outline";
};

/** A plain link to the API's Google sign-in (a full page navigation, so the session cookie is set by the API). */
export function SignInButton({ label, next, className, variant = "default" }: SignInButtonProps) {
  function href() {
    if (next) return signInHref(next);
    if (typeof window === "undefined") return signInHref("/");
    return signInHref(window.location.pathname + window.location.search);
  }
  return (
    <Button asChild variant={variant} className={cn("h-11 rounded-xl px-5 font-semibold", className)}>
      <a href={href()} onClick={(e) => (e.currentTarget.href = href())}>
        <LogIn data-icon="inline-start" />
        {label}
      </a>
    </Button>
  );
}
