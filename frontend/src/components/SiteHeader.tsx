import { Suspense } from "react";
import Link from "next/link";
import { Compass, Route } from "lucide-react";
import { BrandWordmark } from "@/components/BrandMark";
import { Container } from "@/components/layout/Container";
import { LanguageSwitch, LanguageSwitchLink } from "@/components/LanguageSwitch";
import { DesktopModeNav } from "@/components/SiteNav";
import { ThemeToggle } from "@/components/ThemeToggle";
import { AccountMenu } from "@/features/auth/components/AccountMenu";
import type { TLocale } from "@/i18n/config";
import type { TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";

type SiteHeaderProps = { lang: TLocale; dict: TDictionary };

export function SiteHeader({ lang, dict }: SiteHeaderProps) {
  const navLabels = {
    explore: dict.nav.explore,
    myTrips: dict.nav.myTrips,
    modeLabel: dict.nav.modeLabel,
  };

  return (
    <header className="sticky top-0 z-30 border-b border-border/80 bg-background/85 backdrop-blur-md">
      <Container className="flex h-14 items-center justify-between gap-3 sm:h-16 sm:gap-4">
        <Link
          href={routes.home(lang)}
          className="rounded-lg transition-opacity hover:opacity-90 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          <BrandWordmark brand={dict.brand} tagline={dict.brandTagline} />
        </Link>

        <Suspense
          fallback={
            <nav aria-label={navLabels.modeLabel} className="hidden items-center gap-1 rounded-xl border border-border bg-muted/60 p-1 md:flex">
              <Link
                href={routes.home(lang)}
                className="inline-flex h-8 items-center gap-1.5 rounded-lg px-3.5 text-sm font-medium text-muted-foreground"
              >
                <Compass className="size-4" aria-hidden />
                {navLabels.explore}
              </Link>
              <Link
                href={routes.trips(lang)}
                className="inline-flex h-8 items-center gap-1.5 rounded-lg px-3.5 text-sm font-medium text-muted-foreground"
              >
                <Route className="size-4" aria-hidden />
                {navLabels.myTrips}
              </Link>
            </nav>
          }
        >
          <DesktopModeNav lang={lang} labels={navLabels} />
        </Suspense>

        <div className="flex items-center gap-1.5 sm:gap-2">
          <ThemeToggle labels={dict.theme} />
          {/* The switch reads the current path, which is only known at request time. */}
          <Suspense
            fallback={
              <LanguageSwitchLink
                href={routes.home(lang === "vi" ? "en" : "vi")}
                currentLang={lang}
                lang={lang === "vi" ? "en" : "vi"}
                label={dict.nav.switchLanguage}
                ariaLabel={dict.nav.switchLanguageLabel}
              />
            }
          >
            <LanguageSwitch lang={lang} label={dict.nav.switchLanguage} ariaLabel={dict.nav.switchLanguageLabel} />
          </Suspense>
          {/* Reads the current URL (sign-in return path, ?auth=failed): request time only. */}
          <Suspense fallback={<div className="size-8 rounded-full bg-muted" aria-hidden />}>
            <AccountMenu lang={lang} strings={dict.auth} />
          </Suspense>
        </div>
      </Container>
    </header>
  );
}
