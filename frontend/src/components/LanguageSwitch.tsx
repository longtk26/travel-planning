"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Languages } from "lucide-react";
import type { TLocale } from "@/i18n/config";
import { switchLocalePath } from "@/i18n/routes";

type LanguageSwitchProps = {
  lang: TLocale;
  label: string;
  ariaLabel: string;
};

/** Links to the current page in the other language. */
export function LanguageSwitch({ lang, label, ariaLabel }: LanguageSwitchProps) {
  const pathname = usePathname();
  const target: TLocale = lang === "vi" ? "en" : "vi";
  return <LanguageSwitchLink href={switchLocalePath(pathname, target)} lang={target} label={label} ariaLabel={ariaLabel} />;
}

type LanguageSwitchLinkProps = {
  href: string;
  lang: TLocale;
  label: string;
  ariaLabel: string;
};

export function LanguageSwitchLink({ href, lang, label, ariaLabel }: LanguageSwitchLinkProps) {
  return (
    <Link
      href={href}
      hrefLang={lang}
      aria-label={ariaLabel}
      className="inline-flex h-9 items-center gap-2 rounded-full border border-border px-3.5 text-sm font-medium text-muted-foreground transition-colors hover:border-input hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
    >
      <Languages className="size-4" aria-hidden />
      {label}
    </Link>
  );
}
