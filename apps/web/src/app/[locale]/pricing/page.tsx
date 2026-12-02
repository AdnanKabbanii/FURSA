import type { Metadata } from "next";
import type { CSSProperties } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { plans } from "@/lib/data";
import { Icon } from "@/components/icon";
import { PageHero, PageShell } from "@/components/landing/page-shell";

export async function generateMetadata({ params }: PageProps<"/[locale]/pricing">): Promise<Metadata> {
  const { locale } = await params;
  if (!isLocale(locale)) return {};
  const t = getAppDictionary(locale).pricing;
  return { title: t.title, description: t.lead, alternates: { canonical: `/${locale}/pricing`, languages: { ar: "/ar/pricing", en: "/en/pricing" } } };
}

export default async function PricingPage({ params }: PageProps<"/[locale]/pricing">) {
  const { locale } = await params;
  if (!isLocale(locale)) notFound();
  const t = getAppDictionary(locale);
  const data = await plans().catch(() => null);
  const money = new Intl.NumberFormat(locale === "ar" ? "ar-u-nu-latn" : "en-US", { style: "currency", currency: "USD", currencyDisplay: locale === "ar" ? "name" : "symbol", maximumFractionDigits: 0 });
  return (
    <PageShell locale={locale}>
      <PageHero
        title={t.pricing.title}
        lead={<p>{t.pricing.lead}</p>}
      >
        <p className="pg-note" role="note"><Icon name="info" />{t.pricing.paymentsSoon}</p>
      </PageHero>
      <div className="l-shell pg-body">
        {!data ? <p className="l-glass pg-empty">{t.errors.generic}</p> : (
          <ul className="pg-plans">
            {data.plans.map((p, i) => (
              <li key={p.code} className={"l-glass pg-plan" + (p.code === "founder" ? " pg-plan-featured" : "")} data-reveal style={{ "--i": i } as CSSProperties}>
                <h2>{locale === "ar" ? p.name_ar : p.name_en}</h2>
                <p className="pg-price"><bdi>{money.format(p.price_usd_cents / 100)}</bdi>{p.price_usd_cents > 0 && <span>{t.pricing.perMonth}</span>}</p>
                {p.price_usd_cents > 0 && <p className="pg-fine">{t.pricing.priceCaption}</p>}
                <ul className="pg-features">
                  {/* "Label: number" avoids plural agreement, which differs sharply between Arabic and English. */}
                  <li><Icon name="check" /><span>{t.pricing.projects}: <bdi>{p.active_projects}</bdi></span></li>
                  <li><Icon name="check" /><span>{p.assessments_per_period > 0 ? <>{t.pricing.assessments}: <bdi>{p.assessments_per_period}</bdi></> : t.pricing.noAssessments}</span></li>
                  <li><Icon name="check" /><span>{t.pricing.ideas}: <bdi>{p.idea_batches_per_period}</bdi></span></li>
                  <li><Icon name="check" /><span>{t.pricing.seats}: <bdi>{p.seats}</bdi></span></li>
                  <li><Icon name="check" /><span>{p.full_library ? t.pricing.library : t.pricing.samples}</span></li>
                  <li><Icon name="check" /><span>{t.pricing.manual}</span></li>
                </ul>
                {p.code === "free" && (
                  <Link href={`/${locale}/signup`} className="l-btn l-btn-primary pg-plan-cta">
                    {t.pricing.startFree}<span className="l-btn-chip"><Icon name="arrow" className="directional-icon" /></span>
                  </Link>
                )}
              </li>
            ))}
          </ul>
        )}
        <p className="pg-fine pg-plans-note" data-reveal>{t.pricing.notes}</p>
      </div>
    </PageShell>
  );
}
