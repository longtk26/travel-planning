import { Suspense } from "react";
import Link from "next/link";
import { Compass, Route } from "lucide-react";
import { BrandWordmark } from "@/components/BrandMark";
import { Container } from "@/components/layout/Container";
import { LanguageSwitch, LanguageSwitchLink } from "@/components/LanguageSwitch";
import { ThemeToggle } from "@/components/ThemeToggle";
import type { TLocale } from "@/i18n/config";
import type { TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";

type SiteHeaderProps = { lang: TLocale; dict: TDictionary };

export function SiteHeader({ lang, dict }: SiteHeaderProps) {
  return (
    <header className="sticky top-0 z-30 border-b border-border/80 bg-background/85 backdrop-blur-md">
      <Container className="flex h-16 items-center justify-between gap-4">
        <Link
          href={routes.home(lang)}
          className="rounded-lg transition-opacity hover:opacity-90 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          <BrandWordmark brand={dict.brand} tagline={dict.brandTagline} />
        </Link>

        <nav aria-label="Main" className="hidden items-center gap-1 md:flex">
          <Link
            href={routes.home(lang)}
            className="inline-flex h-9 items-center gap-1.5 rounded-lg px-3 text-sm font-medium text-foreground transition-colors hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            <Compass className="size-4 text-primary" aria-hidden />
            {dict.nav.explore}
          </Link>
          <Link
            href={routes.trips(lang)}
            className="inline-flex h-9 items-center gap-1.5 rounded-lg px-3 text-sm font-medium text-foreground transition-colors hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            <Route className="size-4 text-primary" aria-hidden />
            {dict.nav.myTrips}
          </Link>
        </nav>

        <div className="flex items-center gap-2">
          <Link
            href={routes.trips(lang)}
            aria-label={dict.nav.myTrips}
            className="inline-flex size-9 items-center justify-center rounded-lg text-foreground transition-colors hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none md:hidden"
          >
            <Route className="size-4 text-primary" aria-hidden />
          </Link>
          <ThemeToggle labels={dict.theme} className="hidden sm:inline-flex" />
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
        </div>
      </Container>
    </header>
  );
}
