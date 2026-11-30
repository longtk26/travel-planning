import type { Metadata } from "next";
import { Suspense } from "react";
import { Container } from "@/components/layout/Container";
import { AdminGate } from "@/features/admin/components/AdminGate";
import { AdminNav } from "@/features/admin/components/AdminNav";
import type { TLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/get-dictionary";

export async function generateMetadata({ params }: LayoutProps<"/[lang]/admin">): Promise<Metadata> {
  const { lang } = await params;
  const dict = await getDictionary(lang as TLocale);
  return { title: dict.admin.title, robots: { index: false, follow: false } };
}

export default async function AdminLayout({ children, params }: LayoutProps<"/[lang]/admin">) {
  const lang = (await params).lang as TLocale;
  const dict = await getDictionary(lang);
  return (
    <Container className="flex flex-col gap-6 pt-8 sm:pt-12">
      <h1 className="font-display text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">{dict.admin.title}</h1>
      <AdminGate strings={dict.admin} signIn={dict.auth.signIn}>
        {/* Reads the current path: request time only. */}
        <Suspense fallback={<div className="h-10" aria-hidden />}>
          <AdminNav lang={lang} labels={dict.admin.sections} />
        </Suspense>
        {children}
      </AdminGate>
    </Container>
  );
}
