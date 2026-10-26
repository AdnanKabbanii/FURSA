import type { Metadata } from "next";
import type { CSSProperties } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { isLocale, type Locale } from "@/i18n/config";
import { getDictionary } from "@/i18n/dictionaries";
import { ApiNotFound, type IndicatorSeries, type MarketContext } from "@/lib/api";
import { marketContext } from "@/lib/data";
import { formatCount, formatDate, formatValue } from "@/lib/format";
import { siteUrl } from "@/lib/site";
import { TrendChart, RankingBars } from "@/components/charts/charts";
import { PageHero, PageShell } from "@/components/landing/page-shell";
import { Icon } from "@/components/icon";

const countries = ["LB", "SA", "AE"];

export function generateStaticParams() { return countries.map((country) => ({ country })); }

async function load(country: string): Promise<MarketContext | null> {
  try { return await marketContext(country.toUpperCase()); }
  catch (e) { if (e instanceof ApiNotFound) return null; throw e; }
}

export async function generateMetadata({ params }: PageProps<"/[locale]/markets/[country]">): Promise<Metadata> {
  const { locale, country } = await params;
  if (!isLocale(locale) || !countries.includes(country)) return {};
  const t = getDictionary(locale);
  return {
    title: t.market.contextLabel + ": " + t.countries[country],
    description: t.market.notDemand,
    alternates: { canonical: "/" + locale + "/markets/" + country, languages: { ar: "/ar/markets/" + country, en: "/en/markets/" + country } },
  };
}

function MarketHeader({ locale, country }: { locale: Locale; country: string }) {
  const t = getDictionary(locale);
  return (
    <div className="pg-topline l-in" style={{ "--d": 0 } as CSSProperties}>
      <Link href={"/" + locale + "#coverage"} className="pg-back"><Icon name="arrow" className="directional-icon pg-back-icon" />{t.market.back}</Link>
      <nav className="pg-segment" aria-label={t.nav.markets}>
        {countries.map((code) => <Link key={code} href={"/" + locale + "/markets/" + code} aria-current={country === code ? "page" : undefined}>{t.countries[code]}</Link>)}
      </nav>
    </div>
  );
}

export default async function MarketPage({ params }: PageProps<"/[locale]/markets/[country]">) {
  const { locale, country } = await params;
  if (!isLocale(locale) || !countries.includes(country)) notFound();
  const t = getDictionary(locale);
  let ctx: MarketContext | null;
  try { ctx = await load(country); }
  catch {
    return (
      <PageShell locale={locale}>
        <PageHero top={<MarketHeader locale={locale} country={country} />} title={t.countries[country]} />
        <div className="l-shell pg-body">
          <section role="status" className="l-glass pg-empty"><h2>{t.market.contextLabel}</h2><p>{t.errors.unavailable}</p><a href={"/" + locale + "/markets/" + country} className="l-btn l-btn-ghost">{t.market.retry}</a></section>
        </div>
      </PageShell>
    );
  }
  if (!ctx) notFound();

  const name = locale === "ar" ? ctx.market.label_ar : ctx.market.label_en;
  const indicators = ctx.indicators ?? [];
  const pois = ctx.mapped_poi ?? [];
  const sources = ctx.sources ?? [];
  const sourceNames = new Map(sources.map((s) => [s.id, locale === "ar" ? s.name_ar : s.name_en]));
  const byCategory = new Map<string, IndicatorSeries[]>();
  for (const ind of indicators) byCategory.set(ind.category, [...(byCategory.get(ind.category) ?? []), ind]);
  const categoryName = (category: string) => t.market.categories[category as keyof typeof t.market.categories] ?? category;
  // One headline figure per category, in the API's order.
  const headline = [...byCategory.values()].map((list) => list.find((i) => i.latest)).filter((i): i is IndicatorSeries => !!i).slice(0, 4);
  const poiName = (c: string) => t.market.poi[c] ?? c;

  return (
    <PageShell locale={locale}>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: jsonLd(ctx, locale) }} />
      <PageHero
        top={<MarketHeader locale={locale} country={country} />}
        eyebrow={<><span className="l-eyebrow-chip"><span className="l-pulse-dot" />{t.coverage[ctx.market.coverage_status]}</span>{t.market.contextLabel}</>}
        title={name}
        lead={<p role="note" className="pg-note"><Icon name="info" />{t.market.notDemand}</p>}
      >
        {headline.length > 0 && (
          <dl className="pg-kpis">
            {headline.map((ind) => (
              <div key={ind.id} className="l-glass pg-kpi">
                <dt>{locale === "ar" ? ind.label_ar : ind.label_en}</dt>
                <dd><bdi>{formatValue(ind.latest!.value, ind.unit, locale) ?? t.market.noValue}</bdi><span><bdi>{ind.latest!.period}</bdi></span></dd>
              </div>
            ))}
          </dl>
        )}
      </PageHero>

      <div className="l-shell pg-body">
        {(byCategory.size > 0 || pois.length > 0 || sources.length > 0) && (
          <nav className="pg-chips" aria-label={t.market.contextLabel}>
            {[...byCategory.keys()].map((category) => <a key={category} href={"#cat-" + category}>{categoryName(category)}</a>)}
            {pois.length > 0 && <a href="#mapped">{t.market.categories.mapped_supply}</a>}
            {sources.length > 0 && <a href="#sources">{t.market.sourcesTitle}</a>}
          </nav>
        )}

        {indicators.length === 0 && <section className="l-glass pg-empty"><h2>{t.market.noData}</h2><p>{t.market.noDataNote}</p><Link href={"/" + locale + "/sources"} className="l-link">{t.nav.sources}<Icon name="arrow" className="directional-icon" /></Link></section>}

        {[...byCategory].map(([category, list]) => (
          <section key={category} aria-labelledby={"cat-" + category} className="pg-section">
            <h2 id={"cat-" + category} className="pg-h2" data-reveal>{categoryName(category)}</h2>
            <ul className="pg-indicators">{list.map((ind, i) => <IndicatorCard key={ind.id} ind={ind} index={i} locale={locale} sourceName={sourceNames.get(ind.source_id) ?? ind.source_id} />)}</ul>
          </section>
        ))}

        {pois.length > 0 && (
          <section aria-labelledby="mapped" className="pg-section">
            <div className="l-glass pg-mapped" data-reveal>
              <div className="pg-mapped-copy">
                <h2 id="mapped" className="pg-h2">{t.market.mappedTitle}</h2>
                <p>{t.market.mappedNote}</p>
                <p className="pg-fine">{t.market.snapshot}: <bdi>{formatDate(pois[0].snapshot_at, locale)}</bdi><br /><a className="l-link-inline" href="https://www.openstreetmap.org/copyright">© OpenStreetMap contributors</a> (ODbL)</p>
              </div>
              <div>
                <RankingBars items={pois.map((p) => ({ name: poiName(p.category), count: p.count }))} locale={locale} label={t.market.mappedTitle} />
                <details className="pg-table-toggle">
                  <summary>{t.market.asTable}<span className="l-plus" aria-hidden="true" /></summary>
                  <table className="data-table"><tbody>{pois.map((p) => <tr key={p.category}><th scope="row">{poiName(p.category)}</th><td><bdi>{formatCount(p.count, locale)}</bdi></td></tr>)}</tbody></table>
                </details>
              </div>
            </div>
          </section>
        )}

        {sources.length > 0 && (
          <section aria-labelledby="sources" className="pg-section">
            <h2 id="sources" className="pg-h2" data-reveal>{t.market.sourcesTitle}</h2>
            <ul className="pg-source-list">
              {sources.map((s, i) => (
                <li key={s.id} className="l-glass" data-reveal style={{ "--i": i } as CSSProperties}>
                  <span className="pg-source-name">{locale === "ar" ? s.attribution_ar ?? s.name_ar : s.attribution_en ?? s.name_en}</span>
                  <span className="pg-source-meta">
                    {s.license && <span>{t.market.license}: <bdi>{s.license}</bdi></span>}
                    {s.terms_url && <a className="l-link-inline" href={s.terms_url}>{t.market.terms}</a>}
                  </span>
                </li>
              ))}
            </ul>
          </section>
        )}
      </div>
    </PageShell>
  );
}

function IndicatorCard({ ind, index, locale, sourceName }: { ind: IndicatorSeries; index: number; locale: Locale; sourceName: string }) {
  const t = getDictionary(locale);
  const latest = ind.latest ? formatValue(ind.latest.value, ind.unit, locale) : null;
  const label = locale === "ar" ? ind.label_ar : ind.label_en;
  return (
    <li className="l-glass pg-indicator" data-reveal style={{ "--i": index % 2 } as CSSProperties}>
      <h3>{label}</h3>
      <p className="pg-value">{latest !== null ? <bdi>{latest}</bdi> : <span className="pg-novalue">{t.market.noValue}</span>}</p>
      {ind.latest && <p className="pg-period">{t.market.period}: <bdi>{ind.latest.period}</bdi></p>}
      <TrendChart points={ind.series} unit={ind.unit} locale={locale} label={t.market.history + ": " + label} projectionLabel={t.market.projection} />
      <p className="pg-ind-source">{t.market.source}: <a className="l-link-inline" href={ind.source_url}>{sourceName}</a></p>
      <details className="pg-details">
        <summary>{t.market.caveat}<span className="l-plus" aria-hidden="true" /></summary>
        <p>{locale === "ar" ? ind.caveat_ar : ind.caveat_en}</p>
        {ind.upstream && <p dir="ltr" lang="en">{ind.upstream}</p>}
        <p>{t.market.retrieved}: <bdi>{formatDate(ind.retrieved_at, locale)}</bdi></p>
      </details>
    </li>
  );
}

function jsonLd(ctx: MarketContext, locale: Locale): string {
  const name = locale === "ar" ? ctx.market.label_ar : ctx.market.label_en;
  return JSON.stringify({
    "@context": "https://schema.org", "@type": "Dataset",
    name: getDictionary(locale).market.contextLabel + ": " + name,
    description: getDictionary(locale).market.notDemand,
    inLanguage: locale, url: siteUrl + "/" + locale + "/markets/" + ctx.market.country_code,
    spatialCoverage: { "@type": "Country", name: ctx.market.label_en },
    isBasedOn: (ctx.sources ?? []).map((s) => ({ "@type": "Dataset", name: s.name_en, publisher: s.provider, license: s.terms_url ?? undefined })),
    variableMeasured: (ctx.indicators ?? []).map((i) => i.label_en),
  }).replace(/</g, "\\u003c");
}
