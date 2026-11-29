import Link from "next/link";
import { BrandWordmark } from "@/components/BrandMark";
import { Container } from "@/components/layout/Container";
import { ThemeToggle } from "@/components/ThemeToggle";
import type { TLocale } from "@/i18n/config";
import type { TDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";

type SiteFooterProps = { lang: TLocale; dict: TDictionary };

const popularLinks: { vi: string; en: string; slugVi: string; slugEn: string }[] = [
  { vi: "Hà Nội", en: "Hanoi", slugVi: "ha-noi", slugEn: "hanoi" },
  { vi: "Đà Lạt", en: "Da Lat", slugVi: "da-lat", slugEn: "dalat" },
  { vi: "Đà Nẵng", en: "Da Nang", slugVi: "da-nang", slugEn: "da-nang" },
  { vi: "Hội An", en: "Hoi An", slugVi: "hoi-an", slugEn: "hoi-an" },
  { vi: "Phú Quốc", en: "Phu Quoc", slugVi: "phu-quoc", slugEn: "phu-quoc" },
  { vi: "Sa Pa", en: "Sa Pa", slugVi: "sa-pa", slugEn: "sapa" },
];

export function SiteFooter({ lang, dict }: SiteFooterProps) {
  return (
    <footer className="mt-20 border-t border-border bg-muted/55 pb-[calc(4.5rem+env(safe-area-inset-bottom))] md:mt-24 md:pb-0">
      <Container className="flex flex-col gap-10 py-12">
        <div className="grid gap-8 md:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)] md:items-start">
          <div className="flex flex-col gap-3">
            <Link href={routes.home(lang)} className="w-fit rounded-lg focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none">
              <BrandWordmark brand={dict.brand} tagline={dict.brandTagline} compact />
            </Link>
          </div>

          <div className="flex flex-col gap-3">
            <p className="font-mono text-xs font-medium tracking-wider uppercase text-muted-foreground">
              {dict.footer.popularTitle}
            </p>
            <ul className="flex flex-wrap gap-2">
              {popularLinks.map((item) => (
                <li key={item.slugVi}>
                  <Link
                    href={routes.destination(lang, lang === "en" ? item.slugEn : item.slugVi)}
                    className="inline-flex rounded-lg border border-border bg-card px-3 py-1.5 text-sm font-medium text-foreground transition-colors hover:border-primary/40 hover:text-primary focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
                  >
                    {lang === "en" ? item.en : item.vi}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        </div>

        <div className="ticket-divider flex flex-col gap-3 pt-6 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
          <span className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <span>{dict.footer.data}</span>
            <Link href={routes.credits(lang)} className="underline-offset-2 hover:text-foreground hover:underline">
              {dict.footer.photoCredits}
            </Link>
          </span>
          <div className="flex items-center gap-3">
            <ThemeToggle labels={dict.theme} />
          </div>
        </div>
      </Container>
    </footer>
  );
}
