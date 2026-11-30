import { UsersReport } from "@/features/admin/components/UsersReport";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

export default async function AdminUsersPage({ params }: PageProps<"/[lang]/admin/users">) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);
  return <UsersReport lang={lang} strings={dict.admin} />;
}
