import Link from "next/link";
import type { CSSProperties } from "react";
import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/dictionaries";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { coverage, sourceRegistry } from "@/lib/data";
import { formatCount } from "@/lib/format";
import { BrandMark, Icon } from "@/components/icon";
import { ContourBackdrop } from "@/components/landing/contour-backdrop";
import { DataFlow } from "@/components/landing/data-flow";
import { LandingMotion } from "@/components/landing/landing-motion";
import { PrincipleArt, SilkBackdrop, StepArt } from "@/components/landing/art";
import "./landing.css";

const vars = (v: Record<string, string | number>) => v as CSSProperties;

export default async function Home({ params }: PageProps<"/[locale]">) {
  const { locale } = await params;
  if (!isLocale(locale)) notFound();
  const t = getDictionary(locale);
  const h = t.home;
  const ta = getAppDictionary(locale);
  const [cov, reg] = await Promise.all([coverage().catch(() => null), sourceRegistry().catch(() => null)]);
  // Product facts only, read live from the registry. Unknown stays unknown.
  const stats: (number | null)[] = [
    cov ? cov.markets.length : null,
    cov ? cov.markets.reduce((sum, m) => sum + (m.indicators_with_data ?? 0), 0) : null,
    reg ? reg.sources.filter((s) => s.status === "approved").length : null,
    2,
  ];
  const href = (path: string) => "/" + locale + path;

  return (
    <div className="landing">
      <LandingMotion locale={locale} />

      <section className="l-hero" data-progress="exit" aria-labelledby="intro">
        <div className="l-hero-bg" aria-hidden="true">
          <ContourBackdrop />
        </div>

        <div className="l-hero-content">
          <h1 id="intro" className="l-title">
            <span className="l-line"><span className="l-line-inner" style={vars({ "--d": 1 })}>{h.titleTop}</span></span>
            <span className="l-line"><span className="l-line-inner" style={vars({ "--d": 2 })}>{h.titleBottom[0]}<em className="l-hl">{h.titleBottom[1]}</em>{h.titleBottom[2]}</span></span>
          </h1>
          <p className="l-lead l-in" style={vars({ "--d": 4 })}>{h.lead}</p>
          <div className="l-actions l-in" style={vars({ "--d": 5 })}>
            <Link href={href("/signup")} className="l-btn l-btn-primary">
              {ta.pricing.startFree}
              <span className="l-btn-chip"><Icon name="arrow" className="directional-icon" /></span>
            </Link>
            <Link href={href("/markets/LB")} className="l-btn l-btn-ghost">{h.exploreLebanon}</Link>
          </div>
        </div>

        <DataFlow flow={h.flow} />
      </section>

      <section id="facts" className="l-stats" data-progress="through" data-glow aria-labelledby="stats-title">
        <div className="l-shell">
          <header className="l-heading" data-reveal>
            <h2 id="stats-title" className="l-h2">{h.statsTitle}</h2>
            <p>{h.statsNote}</p>
          </header>
          <dl className="l-stats-grid">
            <div className="l-beam" aria-hidden="true"><span /></div>
            {stats.map((value, i) => (
              <div key={h.statLabels[i]} className="l-stat" data-reveal style={vars({ "--i": i })}>
                <dt>{h.statLabels[i]}</dt>
                <dd><bdi className="l-stat-num" data-count={value ?? undefined}>{value === null ? "—" : formatCount(value, locale)}</bdi></dd>
              </div>
            ))}
          </dl>
          <p className="l-stats-foot" data-reveal>
            <Link href={href("/sources")} className="l-link">{h.checkSources}<Icon name="arrow" className="directional-icon" /></Link>
          </p>
        </div>
      </section>

      <section className="l-marquee" data-progress="through" aria-hidden="true">
        <p className="l-marquee-row l-marquee-fill"><span>{h.marquee[0]}</span><span>{h.marquee[0]}</span><span>{h.marquee[0]}</span></p>
        <p className="l-marquee-row l-marquee-outline"><span>{h.marquee[1]}</span><span>{h.marquee[1]}</span><span>{h.marquee[1]}</span></p>
      </section>

      <section className="l-steps" data-progress="pin" data-steps={h.loop.length} style={vars({ "--n": h.loop.length })} aria-labelledby="steps-title">
        <div className="l-steps-sticky">
          <div className="l-shell l-steps-inner">
            <header className="l-heading l-heading-center" data-reveal>
              <h2 id="steps-title" className="l-h2">{h.workflowLabel}</h2>
              <p>{h.workflowLead}</p>
            </header>
            <div className="l-stage l-corners" data-reveal>
              <SilkBackdrop />
              {h.loop.map((step, i) => (
                <div key={step} className="l-stage-panel" data-step-index={i}>
                  <StepArt index={i} outcomes={h.outcomes} />
                </div>
              ))}
            </div>
            <ol className="l-step-list">
              {h.loop.map((step, i) => (
                <li key={step} className="l-step" data-step-index={i}>
                  <button type="button" className="l-step-head" data-step-go={i}>
                    <span className="l-step-label">{h.step} <bdi>{formatCount(i + 1, locale)}</bdi></span>
                    <span className="l-step-bar" aria-hidden="true"><span /></span>
                    <span className="l-step-title">{step}</span>
                  </button>
                  <p className="l-step-note">{h.loopNotes[i]}</p>
                </li>
              ))}
            </ol>
          </div>
        </div>
      </section>

      <section className="l-principles" aria-labelledby="principles-title">
        <div className="l-shell">
          <header className="l-heading l-heading-center" data-reveal>
            <h2 id="principles-title" className="l-h2">{h.principlesTitle}</h2>
            <p>{h.principlesLead}</p>
          </header>
          <ul className="l-card-grid">
            {h.principles.map((p, i) => (
              <li key={p.title} className="l-glass l-principle" data-reveal style={vars({ "--i": i })}>
                <div className="l-principle-art"><PrincipleArt index={i} /></div>
                <h3>{p.title}</h3>
                <p>{p.body}</p>
              </li>
            ))}
          </ul>
        </div>
      </section>

      <section className="l-markets" data-progress="through" aria-labelledby="coverage">
        <div className="l-horizon" aria-hidden="true">
          <div className="l-planet" />
          <ul className="l-stars">{Array.from({ length: 24 }, (_, i) => <li key={i} style={vars({ "--i": i })} />)}</ul>
          <span className="l-shooting" /><span className="l-shooting l-shooting-2" />
        </div>
        <div className="l-shell l-markets-inner">
          <header className="l-heading l-heading-center" data-reveal>
            <h2 id="coverage" className="l-h2">{h.coverageTitle}</h2>
            <p>{h.coverageNote}</p>
          </header>
          {cov ? (
            <ul className="l-market-grid">
              {cov.markets.map((m, i) => (
                <li key={m.country_code} data-reveal style={vars({ "--i": i })}>
                  <Link href={href("/markets/" + m.country_code)} className="l-glass l-market">
                    <span className="l-market-top">
                      <span className="country-code">{m.country_code}</span>
                      <span className={"badge " + (m.coverage_status === "pilot" ? "badge-positive" : "")}>{t.coverage[m.coverage_status]}</span>
                    </span>
                    <span className="l-market-name">{locale === "ar" ? m.label_ar : m.label_en}</span>
                    <span className="l-market-count"><bdi>{formatCount(m.indicators_with_data ?? 0, locale)}</bdi> {h.indicatorsWithData}</span>
                    <span className="l-market-link">{h.viewMarket}<Icon name="arrow" className="directional-icon" /></span>
                  </Link>
                </li>
              ))}
            </ul>
          ) : <p role="status" className="empty-state">{t.errors.unavailable}</p>}
        </div>
      </section>

      <section className="l-cta" aria-labelledby="reports">
        <svg className="l-arcs" viewBox="0 0 800 800" aria-hidden="true">
          {[120, 190, 260, 330, 400].map((r, i) => <circle key={r} cx="400" cy="400" r={r} style={vars({ "--i": i })} />)}
        </svg>
        <div className="l-shell l-cta-inner">
          <div className="l-cta-tile" data-reveal><BrandMark /></div>
          <div data-reveal>
            <span className="badge">{h.reportsTitle} · {h.comingSoon}</span>
            <h2 id="reports" className="l-h2 l-cta-title">{h.ctaTitle}</h2>
            <p className="l-cta-copy">{h.reportsNone}</p>
          </div>
          <ul className="l-entrances" data-reveal>
            <li><Icon name="compass" />{h.findOpportunity}</li>
            <li><Icon name="document" />{h.haveIdea}</li>
          </ul>
          <div className="l-actions" data-reveal>
            <Link href={href("/signup")} className="l-btn l-btn-primary">
              {ta.pricing.startFree}
              <span className="l-btn-chip"><Icon name="arrow" className="directional-icon" /></span>
            </Link>
            <Link href={href("/pricing")} className="l-btn l-btn-ghost">{h.seePlans}</Link>
          </div>
        </div>
      </section>

      <section className="l-faq" aria-labelledby="faq-title">
        <div className="l-shell l-faq-inner l-corners">
          <header className="l-heading l-heading-center" data-reveal>
            <h2 id="faq-title" className="l-h2">{h.faqTitle}</h2>
          </header>
          <div className="l-faq-list">
            {h.faq.map((item, i) => (
              <details key={item.q} className="l-faq-item" data-reveal style={vars({ "--i": i })}>
                <summary><span>{item.q}</span><span className="l-plus" aria-hidden="true" /></summary>
                <p>{item.a}</p>
              </details>
            ))}
          </div>
          <p className="l-faq-more" data-reveal>
            <Link href={href("/methodology")} className="l-link">{h.howItWorks}<Icon name="arrow" className="directional-icon" /></Link>
          </p>
        </div>
      </section>

      <section className="l-outro" data-progress="through" aria-hidden="true">
        <p className="l-outro-word">
          {Array.from({ length: 4 }, (_, i) => <span key={i}><span lang="en">FURSA</span><i /><span lang="ar">فرصة</span><i /></span>)}
        </p>
      </section>
    </div>
  );
}
