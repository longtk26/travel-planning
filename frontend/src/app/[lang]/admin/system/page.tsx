import { SystemReport } from "@/features/admin/components/SystemReport";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

export default async function AdminSystemPage({ params }: PageProps<"/[lang]/admin/system">) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);
  return <SystemReport lang={lang} strings={dict.admin} />;
}
