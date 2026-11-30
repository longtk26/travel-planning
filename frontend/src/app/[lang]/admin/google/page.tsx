import { GoogleReport } from "@/features/admin/components/GoogleReport";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

export default async function AdminGooglePage({ params }: PageProps<"/[lang]/admin/google">) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);
  return <GoogleReport lang={lang} strings={dict.admin} />;
}
