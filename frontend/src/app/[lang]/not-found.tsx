import Link from "next/link";
import { lang as rootLang } from "next/root-params";
import { ArrowLeft } from "lucide-react";
import { BrandMark } from "@/components/BrandMark";
import { Container } from "@/components/layout/Container";
import { Button } from "@/components/ui/button";
import { isLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";
import { routes } from "@/i18n/routes";

export default async function NotFound() {
  const value = await rootLang();
  const lang = value && isLocale(value) ? value : "vi";
  const dict = await getDictionary(lang);

  return (
    <Container size="sm" className="py-20">
      <div className="flex flex-col items-start gap-5 rounded-2xl border border-border bg-card p-8 sm:p-10">
        <div className="flex items-center gap-3">
          <BrandMark />
          <span className="font-mono text-xs font-semibold tracking-[0.14em] uppercase text-primary">
            404 · NOT FOUND
          </span>
        </div>
        <h1 className="font-display text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
          {dict.notFound.title}
        </h1>
        <p className="max-w-[46ch] text-base leading-relaxed text-muted-foreground">{dict.notFound.body}</p>
        <Button asChild size="lg" className="mt-1 h-11 rounded-xl px-5 font-semibold">
          <Link href={routes.home(lang)}>
            <ArrowLeft data-icon="inline-start" />
            {dict.notFound.home}
          </Link>
        </Button>
      </div>
    </Container>
  );
}
