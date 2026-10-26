import type { Metadata } from "next";
import type { CSSProperties } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/dictionaries";
import { formatCount } from "@/lib/format";
import { Icon, type IconName } from "@/components/icon";
import { PageHero, PageShell } from "@/components/landing/page-shell";

export async function generateMetadata({ params }: PageProps<"/[locale]/methodology">): Promise<Metadata> {
  const { locale } = await params;
  if (!isLocale(locale)) return {};
  const t = getDictionary(locale);
  return { title: t.methodology.title, description: t.methodology.lead, alternates: { canonical: "/" + locale + "/methodology", languages: { ar: "/ar/methodology", en: "/en/methodology" } } };
}

const icons: IconName[] = ["document", "info", "globe", "compass", "check", "layers"];

export default async function MethodologyPage({ params }: PageProps<"/[locale]/methodology">) {
  const { locale } = await params;
  if (!isLocale(locale)) notFound();
  const t = getDictionary(locale);
  return (
    <PageShell locale={locale}>
      <PageHero
        eyebrow={<span className="l-eyebrow-chip"><span className="l-pulse-dot" />{t.nav.methodology}</span>}
        title={t.methodology.title}
        lead={<p>{t.methodology.lead}</p>}
      />
      <div className="l-shell pg-body">
        <ol className="pg-rules">
          {t.methodology.points.map((p, i) => (
            <li key={p} className="l-glass pg-rule" data-reveal style={{ "--i": i % 3 } as CSSProperties}>
              <div className="pg-rule-top">
                <span className="pg-rule-icon"><Icon name={icons[i]} /></span>
                <bdi className="pg-rule-num">{formatCount(i + 1, locale).padStart(2, "0")}</bdi>
              </div>
              <h2>{t.methodology.pointTitles[i]}</h2>
              <p>{p}</p>
            </li>
          ))}
        </ol>
        <section className="l-glass pg-cta" data-reveal>
          <p>{t.methodology.cta}</p>
          <Link href={"/" + locale + "/sources"} className="l-btn l-btn-primary">{t.nav.sources}<span className="l-btn-chip"><Icon name="arrow" className="directional-icon" /></span></Link>
        </section>
      </div>
    </PageShell>
  );
}
