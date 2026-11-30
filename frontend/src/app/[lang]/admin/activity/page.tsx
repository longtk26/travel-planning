import { ActivityReport } from "@/features/admin/components/ActivityReport";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

export default async function AdminActivityPage({ params }: PageProps<"/[lang]/admin/activity">) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);
  return <ActivityReport lang={lang} strings={dict.admin} />;
}
