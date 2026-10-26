import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { getLegal } from "@/i18n/legal";
import { LegalPage } from "@/components/landing/legal-page";

export async function generateMetadata({ params }: PageProps<"/[locale]/terms">): Promise<Metadata> {
  const { locale } = await params;
  if (!isLocale(locale)) return {};
  const page = getLegal(locale).terms;
  return { title: page.title, description: page.lead, alternates: { canonical: "/" + locale + "/terms", languages: { ar: "/ar/terms", en: "/en/terms" } } };
}

export default async function Page({ params }: PageProps<"/[locale]/terms">) {
  const { locale } = await params;
  if (!isLocale(locale)) notFound();
  return <LegalPage locale={locale} doc="terms" />;
}
