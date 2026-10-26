import type { Metadata } from "next";
import type { CSSProperties } from "react";
import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/dictionaries";
import { sourceRegistry } from "@/lib/data";
import { formatCount, formatDate } from "@/lib/format";
import { Icon } from "@/components/icon";
import { PageHero, PageShell } from "@/components/landing/page-shell";
import { StatusDonut } from "@/components/charts/charts";

export async function generateMetadata({ params }: PageProps<"/[locale]/sources">): Promise<Metadata> {
  const { locale } = await params;
  if (!isLocale(locale)) return {};
  const t = getDictionary(locale);
  return {
    title: t.sources.title, description: t.sources.lead,
    alternates: { canonical: "/" + locale + "/sources", languages: { ar: "/ar/sources", en: "/en/sources" } },
  };
}

// Display order: usable sources first, then the ones still in review, then the ones not used.
const order = ["approved", "restricted", "reviewing", "proposed", "expired", "revoked", "rejected"];
const tone = (status: string) => (status === "approved" ? "accent" : status === "restricted" ? "caution" : "muted") as "accent" | "caution" | "muted";

export default async function SourcesPage({ params }: PageProps<"/[locale]/sources">) {
  const { locale } = await params;
  if (!isLocale(locale)) notFound();
  const t = getDictionary(locale);
  const data = await sourceRegistry().catch(() => null);
  const sources = data ? [...data.sources].sort((a, b) => order.indexOf(a.status) - order.indexOf(b.status)) : [];
  const counts = new Map<string, number>();
  for (const s of sources) counts.set(s.status, (counts.get(s.status) ?? 0) + 1);
  const statusLabel = (s: string) => t.sources.status[s] ?? s;

  return (
    <PageShell locale={locale}>
      <PageHero
        eyebrow={<><span className="l-eyebrow-chip"><Icon name="layers" />{t.nav.sources}</span>{t.sources.registry}</>}
        title={t.sources.title}
        lead={<p>{t.sources.lead}</p>}
      />
      <div className="l-shell pg-body">
        {!data ? <p role="status" className="l-glass pg-empty">{t.errors.unavailable}</p> : (
          <>
            <section className="l-glass pg-registry" data-reveal aria-label={t.sources.statusChart}>
              <StatusDonut
                slices={[...counts].map(([status, value]) => ({ name: statusLabel(status), value, tone: tone(status) }))}
                total={formatCount(sources.length, locale)} totalLabel={t.sources.total} label={t.sources.statusChart}
              />
              <ul className="pg-legend">
                {[...counts].map(([status, value]) => (
                  <li key={status} data-tone={tone(status)}><span className="pg-legend-dot" aria-hidden="true" />{statusLabel(status)}<bdi>{formatCount(value, locale)}</bdi></li>
                ))}
              </ul>
            </section>
            <ul className="pg-sources">
              {sources.map((s, i) => (
                <li key={s.id} className="l-glass pg-source" data-tone={tone(s.status)} data-reveal style={{ "--i": i % 2 } as CSSProperties}>
                  <div className="pg-source-top">
                    <div>
                      <h2>{locale === "ar" ? s.name_ar : s.name_en}</h2>
                      <p className="pg-fine"><bdi lang="en">{s.provider}</bdi></p>
                    </div>
                    <span className="pg-status"><span className="pg-legend-dot" aria-hidden="true" />{statusLabel(s.status)}</span>
                  </div>
                  <p className="pg-licence">
                    {s.license && <>{t.market.license}: <bdi>{s.license}</bdi> </>}
                    {s.terms_url && <a className="l-link-inline" href={s.terms_url}>{t.market.terms}</a>}
                  </p>
                  <div className="pg-source-foot">
                    <p>{t.sources.lastRun}: {s.last_run_at ? <><bdi>{formatDate(s.last_run_at, locale)}</bdi>{s.last_run_status && <> — {t.sources.runStatus[s.last_run_status] ?? t.sources.never}</>}</> : t.sources.never}</p>
                    {s.ai_processing_allowed && <p className="pg-ai"><Icon name="check" />{t.sources.aiAllowed}</p>}
                  </div>
                </li>
              ))}
            </ul>
          </>
        )}
      </div>
    </PageShell>
  );
}
