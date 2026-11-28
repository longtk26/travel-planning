"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { TLocale } from "@/i18n/config";
import { switchLocalePath } from "@/i18n/routes";
import { cn } from "@/lib/utils";

type LanguageSwitchProps = {
  lang: TLocale;
  label: string;
  ariaLabel: string;
};

/** Segmented VI | EN switcher preserving the current route across locales. */
export function LanguageSwitch({ lang, label, ariaLabel }: LanguageSwitchProps) {
  const pathname = usePathname();
  const target: TLocale = lang === "vi" ? "en" : "vi";
  return (
    <LanguageSwitchLink
      href={switchLocalePath(pathname, target)}
      currentLang={lang}
      lang={target}
      label={label}
      ariaLabel={ariaLabel}
    />
  );
}

type LanguageSwitchLinkProps = {
  href: string;
  currentLang?: TLocale;
  lang: TLocale;
  label: string;
  ariaLabel: string;
};

export function LanguageSwitchLink({ href, currentLang, lang, ariaLabel }: LanguageSwitchLinkProps) {
  const active = currentLang ?? (lang === "vi" ? "en" : "vi");
  return (
    <Link
      href={href}
      hrefLang={lang}
      aria-label={ariaLabel}
      className="inline-flex h-8 items-center rounded-lg border border-border bg-card/80 p-0.5 font-mono text-xs font-medium transition-colors hover:border-input focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
    >
      <span
        className={cn(
          "rounded-md px-2 py-1 transition-colors",
          active === "vi" ? "bg-foreground text-background" : "text-muted-foreground",
        )}
      >
        VI
      </span>
      <span
        className={cn(
          "rounded-md px-2 py-1 transition-colors",
          active === "en" ? "bg-foreground text-background" : "text-muted-foreground",
        )}
      >
        EN
      </span>
    </Link>
  );
}
