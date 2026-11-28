import { Suspense } from "react";
import Link from "next/link";
import { Container } from "@/components/layout/Container";
import { LanguageSwitch, LanguageSwitchLink } from "@/components/LanguageSwitch";
import type { TLocale } from "@/i18n/config";
import type { TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";

type SiteHeaderProps = { lang: TLocale; dict: TDictionary };

export function SiteHeader({ lang, dict }: SiteHeaderProps) {
  return (
    <header className="sticky top-0 z-30 border-b border-border/70 bg-background/85 backdrop-blur-md">
      <Container className="flex h-16 items-center justify-between">
        <Link
          href={routes.home(lang)}
          className="text-lg font-bold tracking-tight text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none rounded-md"
        >
          {dict.brand}
        </Link>
        {/* The switch reads the current path, which is only known at request time. */}
        <Suspense
          fallback={
            <LanguageSwitchLink
              href={routes.home(lang === "vi" ? "en" : "vi")}
              lang={lang === "vi" ? "en" : "vi"}
              label={dict.nav.switchLanguage}
              ariaLabel={dict.nav.switchLanguageLabel}
            />
          }
        >
          <LanguageSwitch lang={lang} label={dict.nav.switchLanguage} ariaLabel={dict.nav.switchLanguageLabel} />
        </Suspense>
      </Container>
    </header>
  );
}
