"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { otherLocale, type Locale } from "@/i18n/config";
import { getDictionary } from "@/i18n/dictionaries";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { BrandMark, Icon } from "./icon";
import { ThemeToggle } from "./theme-toggle";
import "./site-header.css";

export function SiteHeader({ locale }: { locale: Locale }) {
  const pathname = usePathname();
  const t = getDictionary(locale);
  const ta = getAppDictionary(locale);
  const other = otherLocale(locale);
  const switchedPath = pathname.replace(/^\/(ar|en)(?=\/|$)/, "/" + other);
  const links = [
    { href: "/" + locale + "/markets/LB", label: t.nav.markets, active: pathname.includes("/markets/") },
    { href: "/" + locale + "/sources", label: t.nav.sources, active: pathname.endsWith("/sources") },
    { href: "/" + locale + "/methodology", label: t.nav.methodology, active: pathname.endsWith("/methodology") },
    { href: "/" + locale + "/pricing", label: ta.app.nav.pricing, active: pathname.endsWith("/pricing") },
  ];
  // Only decides which link to show; the API decides what the user may see.
  const [signedIn, setSignedIn] = useState<boolean | null>(null);
  useEffect(() => {
    fetch("/api/v1/me", { credentials: "same-origin", cache: "no-store" })
      .then((r) => setSignedIn(r.ok))
      .catch(() => setSignedIn(false));
  }, [pathname]);

  // The menu belongs to the page it was opened on, so navigating closes it.
  const [menuPath, setMenuPath] = useState<string | null>(null);
  const open = menuPath === pathname;
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") setMenuPath(null); };
    document.documentElement.dataset.menu = "open";
    window.addEventListener("keydown", onKey);
    return () => { delete document.documentElement.dataset.menu; window.removeEventListener("keydown", onKey); };
  }, [open]);

  // Glass once the page moves; tucked away while reading downwards.
  const header = useRef<HTMLElement>(null);
  useEffect(() => {
    let last = window.scrollY;
    let frame = 0;
    const sync = () => {
      frame = 0;
      const el = header.current;
      if (!el) return;
      const y = window.scrollY;
      el.dataset.scrolled = String(y > 16);
      if (Math.abs(y - last) > 4) el.dataset.dir = y > last && y > 240 ? "down" : "up";
      last = y;
    };
    const onScroll = () => { if (!frame) frame = requestAnimationFrame(sync); };
    sync();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => { window.removeEventListener("scroll", onScroll); cancelAnimationFrame(frame); };
  }, []);

  // A pill slides under the hovered link and rests on the current page.
  const nav = useRef<HTMLDivElement>(null);
  const [pill, setPill] = useState<{ x: number; w: number } | null>(null);
  const moveTo = (el: HTMLElement | null | undefined) => setPill(el ? { x: el.offsetLeft, w: el.offsetWidth } : null);
  const rest = () => moveTo(nav.current?.querySelector<HTMLElement>("[aria-current='page']"));
  useLayoutEffect(() => {
    const settle = () => {
      const el = nav.current?.querySelector<HTMLElement>("[aria-current='page']");
      setPill(el ? { x: el.offsetLeft, w: el.offsetWidth } : null);
    };
    settle();
    window.addEventListener("resize", settle);
    return () => window.removeEventListener("resize", settle);
  }, [pathname, locale]);

  const cta = signedIn !== null && (
    <Link href={"/" + locale + (signedIn ? "/app" : "/login")} className="hdr-cta">
      {signedIn ? ta.app.nav.openApp : ta.app.nav.signIn}
      <span className="hdr-cta-chip"><Icon name="arrow" className="directional-icon" /></span>
    </Link>
  );
  const language = (
    <Link href={switchedPath} hrefLang={other} lang={other} className="hdr-lang">
      <Icon name="globe" />{t.nav.switchLanguage}
    </Link>
  );

  return (
    <header ref={header} className="site-header" data-open={open}>
      <div className="hdr-bar">
        <Link href={"/" + locale} className="hdr-brand" aria-label={t.brand + " — " + t.nav.home}>
          <span className="hdr-mark"><BrandMark /></span>
          <span className="hdr-name">{t.brand}<span className="hdr-caption">{t.nav.caption}</span></span>
        </Link>
        <nav className="hdr-nav" aria-label={t.nav.label}>
          <div ref={nav} className="hdr-links" onMouseLeave={rest}>
            <span className="hdr-pill" aria-hidden="true" data-visible={pill !== null} style={pill ? { translate: pill.x + "px 0", width: pill.w } : undefined} />
            {links.map((link) => (
              <Link key={link.href} href={link.href} className="hdr-link" aria-current={link.active ? "page" : undefined}
                onMouseEnter={(e) => moveTo(e.currentTarget)} onFocus={(e) => moveTo(e.currentTarget)} onBlur={rest}>
                {link.label}
              </Link>
            ))}
          </div>
        </nav>
        <div className="hdr-actions">
          {language}
          <ThemeToggle toDark={t.nav.toDark} toLight={t.nav.toLight} />
          {cta}
          <button type="button" className="hdr-menu" aria-expanded={open} aria-controls="site-menu"
            aria-label={open ? t.nav.closeMenu : t.nav.menu} onClick={() => setMenuPath(open ? null : pathname)}>
            <span /><span />
          </button>
        </div>
      </div>
      <div id="site-menu" className="hdr-sheet" inert={!open} data-lenis-prevent>
        <nav aria-label={t.nav.label}>
          <ul>
            {[{ href: "/" + locale, label: t.nav.home, active: pathname === "/" + locale }, ...links].map((link, i) => (
              <li key={link.href} style={{ "--i": i } as React.CSSProperties}>
                <Link href={link.href} aria-current={link.active ? "page" : undefined} onClick={() => setMenuPath(null)}>
                  {link.label}<Icon name="arrow" className="directional-icon" />
                </Link>
              </li>
            ))}
          </ul>
        </nav>
        <div className="hdr-sheet-actions">{language}<ThemeToggle toDark={t.nav.toDark} toLight={t.nav.toLight} />{cta}</div>
      </div>
    </header>
  );
}
