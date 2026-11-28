import Link from "next/link";
import { lang as rootLang } from "next/root-params";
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
    <Container size="sm" className="flex flex-col items-start gap-4 py-24">
      <h1 className="text-4xl font-bold tracking-tight text-foreground">{dict.notFound.title}</h1>
      <p className="text-lg text-muted-foreground">{dict.notFound.body}</p>
      <Button asChild size="lg" className="mt-2 h-11 rounded-full px-5">
        <Link href={routes.home(lang)}>{dict.notFound.home}</Link>
      </Button>
    </Container>
  );
}
