"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { TLocale } from "@/i18n/config";
import { routes, type TAdminSection } from "@/i18n/routes";
import { cn } from "@/lib/utils";
import type { TAdminStrings } from "../strings";

const sections: TAdminSection[] = ["overview", "google", "users", "activity", "system"];

export function AdminNav({ lang, labels }: { lang: TLocale; labels: TAdminStrings["sections"] }) {
  const pathname = usePathname();
  return (
    <nav aria-label={labels.label} className="-mx-4 flex gap-1.5 overflow-x-auto px-4 pb-1 sm:mx-0 sm:px-0">
      {sections.map((section) => {
        const href = routes.admin(lang, section);
        const active = pathname === href;
        return (
          <Link
            key={section}
            href={href}
            aria-current={active ? "page" : undefined}
            className={cn(
              "inline-flex h-10 shrink-0 items-center rounded-lg border px-3.5 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
              active ? "border-foreground bg-foreground text-background" : "border-border bg-card text-foreground hover:border-input hover:bg-muted",
            )}
          >
            {labels[section]}
          </Link>
        );
      })}
    </nav>
  );
}
