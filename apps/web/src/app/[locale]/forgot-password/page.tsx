import type { Metadata } from "next";
import { Suspense } from "react";
import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { ForgotForm } from "@/components/app/auth-forms";
import { AuthShell } from "@/components/landing/page-shell";

export async function generateMetadata({ params }: PageProps<"/[locale]/forgot-password">): Promise<Metadata> {
  const { locale } = await params;
  if (!isLocale(locale)) return {};
  return { title: getAppDictionary(locale).auth.forgotTitle, robots: { index: false } };
}

export default async function Page({ params }: PageProps<"/[locale]/forgot-password">) {
  const { locale } = await params;
  if (!isLocale(locale)) notFound();
  return (
    <AuthShell locale={locale}>
      <Suspense fallback={<div className="auth-card" aria-busy="true" />}>
        <ForgotForm locale={locale} />
      </Suspense>
    </AuthShell>
  );
}
