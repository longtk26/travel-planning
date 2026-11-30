import { OverviewReport } from "@/features/admin/components/OverviewReport";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

export default async function AdminOverviewPage({ params }: PageProps<"/[lang]/admin">) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);
  return <OverviewReport lang={lang} strings={dict.admin} />;
}
