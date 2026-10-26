import type { Metadata } from "next";
import { Suspense } from "react";
import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { ResetForm } from "@/components/app/auth-forms";
import { AuthShell } from "@/components/landing/page-shell";

export async function generateMetadata({ params }: PageProps<"/[locale]/reset-password">): Promise<Metadata> {
  const { locale } = await params;
  if (!isLocale(locale)) return {};
  return { title: getAppDictionary(locale).auth.resetTitle, robots: { index: false } };
}

export default async function Page({ params }: PageProps<"/[locale]/reset-password">) {
  const { locale } = await params;
  if (!isLocale(locale)) notFound();
  return (
    <AuthShell locale={locale}>
      <Suspense fallback={<div className="auth-card" aria-busy="true" />}>
        <ResetForm locale={locale} />
      </Suspense>
    </AuthShell>
  );
}
