import type { Metadata } from "next";
import { Suspense } from "react";
import { notFound } from "next/navigation";
import { IBM_Plex_Sans_Arabic } from "next/font/google";
import Link from "next/link";
import { CopyrightYear } from "@/components/copyright-year";
import "../globals.css";
import { dirFor, isLocale, locales } from "@/i18n/config";
import { getDictionary } from "@/i18n/dictionaries";
import { siteUrl } from "@/lib/site";
import { SiteHeader } from "@/components/site-header";
import { PublicOnly, SiteMain } from "@/components/site-chrome";
import { ThemeInitScript } from "@/components/theme-init-script";

// IBM Plex Sans Arabic is licensed under the SIL Open Font License 1.1.
const plex = IBM_Plex_Sans_Arabic({
  subsets: ["arabic", "latin"],
  weight: ["400", "500", "700"],
  display: "swap",
  variable: "--font-plex",
});

export function generateStaticParams() {
  return locales.map((locale) => ({ locale }));
}

export async function generateMetadata({ params }: LayoutProps<"/[locale]">): Promise<Metadata> {
  const { locale } = await params;
  if (!isLocale(locale)) return {};
  const t = getDictionary(locale);
  return {
    metadataBase: new URL(siteUrl),
    title: { default: t.brand + " | " + (locale === "ar" ? "FURSA" : "فرصة"), template: "%s | " + t.brand },
    description: t.tagline,
    alternates: { canonical: "/" + locale, languages: { ar: "/ar", en: "/en", "x-default": "/" } },
    openGraph: { siteName: t.brand, locale: locale === "ar" ? "ar_LB" : "en_US", type: "website", images: [{ url: "/brand/og.png", width: 1200, height: 630 }] },
  };
}

export default async function LocaleLayout({ children, params }: LayoutProps<"/[locale]">) {
  const { locale } = await params;
  if (!isLocale(locale)) notFound();
  const t = getDictionary(locale);
  return (
    // data-theme is set by themeInitScript before hydration, so the server
    // markup intentionally differs on that one attribute.
    <html lang={locale} dir={dirFor(locale)} className={plex.variable} data-scroll-behavior="smooth" suppressHydrationWarning>
      <head>
        <ThemeInitScript />
      </head>
      <body>
        <a href="#main" className="skip-link">{t.nav.skip}</a>
        <PublicOnly><Suspense fallback={<div className="header-placeholder" />}><SiteHeader locale={locale} /></Suspense></PublicOnly>
        <SiteMain>{children}</SiteMain>
        <PublicOnly>
        <footer className="site-footer">
          <div className="shell footer-content">
            <div>
              <Link href={"/" + locale} className="footer-brand">{t.brand}</Link>
              <p className="footer-copy">© <CopyrightYear /> {t.brand}. {t.footer.rights}</p>
              <a className="footer-attribution" href="https://www.openstreetmap.org/copyright">{t.footer.osm}</a>
            </div>
            <div className="footer-links">
              <Link href={"/" + locale + "/sources"}>{t.nav.sources}</Link>
              <Link href={"/" + locale + "/methodology"}>{t.nav.methodology}</Link>
              <Link href={"/" + locale + "/privacy"}>{t.nav.privacy}</Link>
              <Link href={"/" + locale + "/terms"}>{t.nav.terms}</Link>
            </div>
          </div>
        </footer>
        </PublicOnly>
      </body>
    </html>
  );
}
