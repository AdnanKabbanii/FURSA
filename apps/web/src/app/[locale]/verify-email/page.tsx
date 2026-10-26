import type { Metadata } from "next";
import { Suspense } from "react";
import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { VerifyEmail } from "@/components/app/auth-forms";
import { AuthShell } from "@/components/landing/page-shell";

export async function generateMetadata({ params }: PageProps<"/[locale]/verify-email">): Promise<Metadata> {
  const { locale } = await params;
  if (!isLocale(locale)) return {};
  return { title: getAppDictionary(locale).auth.verifyTitle, robots: { index: false } };
}

export default async function Page({ params }: PageProps<"/[locale]/verify-email">) {
  const { locale } = await params;
  if (!isLocale(locale)) notFound();
  return (
    <AuthShell locale={locale}>
      <Suspense fallback={<div className="auth-card" aria-busy="true" />}>
        <VerifyEmail locale={locale} />
      </Suspense>
    </AuthShell>
  );
}
