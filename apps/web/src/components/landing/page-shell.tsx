import type { CSSProperties, ReactNode } from "react";
import { LandingMotion } from "./landing-motion";
import "../../app/[locale]/landing.css";
import "../../app/[locale]/public.css";

// Every public page shares the landing theme: tokens, smooth scroll,
// reveal-on-scroll and the floating header over a spotlight hero.
export function PageShell({ locale, className = "", children }: { locale: string; className?: string; children: ReactNode }) {
  return (
    <div className={"landing pg " + className}>
      <LandingMotion locale={locale} />
      {children}
    </div>
  );
}

// Sign-in, sign-up and token pages: one glass card on the spotlight.
export function AuthShell({ locale, children }: { locale: string; children: ReactNode }) {
  return (
    <PageShell locale={locale} className="pg-auth">
      <div className="pg-hero-bg" aria-hidden="true"><div className="l-spot" /><div className="l-spot-core" /></div>
      <div className="auth-page">{children}</div>
    </PageShell>
  );
}

export function PageHero({ eyebrow, title, lead, children, top }: { eyebrow?: ReactNode; title: string; lead?: ReactNode; children?: ReactNode; top?: ReactNode }) {
  return (
    <header className="pg-hero" data-progress="exit">
      <div className="pg-hero-bg" aria-hidden="true"><div className="l-spot" /><div className="l-spot-core" /></div>
      <div className="l-shell pg-hero-inner">
        {top}
        {eyebrow && <p className="l-eyebrow l-in" style={{ "--d": 0 } as CSSProperties}>{eyebrow}</p>}
        <h1 className="pg-title"><span className="l-line"><span className="l-line-inner" style={{ "--d": 1 } as CSSProperties}>{title}</span></span></h1>
        {lead && <div className="pg-lead l-in" style={{ "--d": 3 } as CSSProperties}>{lead}</div>}
        {children && <div className="l-in" style={{ "--d": 4 } as CSSProperties}>{children}</div>}
      </div>
    </header>
  );
}
