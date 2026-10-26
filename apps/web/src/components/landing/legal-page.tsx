import type { CSSProperties } from "react";
import Link from "next/link";
import type { Locale } from "@/i18n/config";
import { getDictionary } from "@/i18n/dictionaries";
import { getLegal } from "@/i18n/legal";
import { contactEmail, legalEntity } from "@/lib/site";
import { PageHero, PageShell } from "./page-shell";

export function LegalPage({ locale, doc }: { locale: Locale; doc: "privacy" | "terms" }) {
  const t = getDictionary(locale);
  const legal = getLegal(locale);
  const page = legal[doc];
  const other = doc === "privacy" ? "terms" : "privacy";
  return (
    <PageShell locale={locale}>
      <PageHero
        eyebrow={<span className="l-eyebrow-chip"><span className="l-pulse-dot" />{t.nav[doc]}</span>}
        title={page.title}
        lead={<p>{page.lead}</p>}
      />
      <div className="l-shell pg-body">
        <article className="l-glass pg-legal" data-reveal>
          <p className="pg-legal-meta">{legal.ui.updatedLabel}: <bdi>{page.updated}</bdi></p>
          {page.sections.map((s, i) => (
            <section key={s.title} className="pg-legal-section" style={{ "--i": i % 3 } as CSSProperties}>
              <h2>{s.title}</h2>
              {s.body.map((p) => <p key={p}>{p}</p>)}
            </section>
          ))}
          {(contactEmail || legalEntity) && (
            <section className="pg-legal-section">
              <h2>{legal.ui.contactTitle}</h2>
              {legalEntity && <p>{legal.ui.operator} <bdi>{legalEntity}</bdi></p>}
              {contactEmail && <p>{legal.ui.contactBody} <a href={"mailto:" + contactEmail} dir="ltr">{contactEmail}</a></p>}
            </section>
          )}
        </article>
        <p className="pg-legal-related">{legal.ui.related}: <Link href={"/" + locale + "/" + other}>{t.nav[other]}</Link></p>
      </div>
    </PageShell>
  );
}
