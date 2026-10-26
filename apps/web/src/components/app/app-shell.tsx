"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import { otherLocale, type Locale } from "@/i18n/config";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { getDictionary } from "@/i18n/dictionaries";
import { BrandMark, Icon, type IconName } from "@/components/icon";
import { ThemeToggle } from "@/components/theme-toggle";
import { api, type Me } from "@/lib/client-api";
import "./app-shell.css";

type MeState = { me: Me; reload: () => Promise<void>; locale: Locale };

const MeContext = createContext<MeState | null>(null);

export function useMe(): MeState {
  const v = useContext(MeContext);
  if (!v) throw new Error("useMe outside AppShell");
  return v;
}

export function formatDate(iso: string, locale: Locale, withTime = false) {
  return new Intl.DateTimeFormat(locale === "ar" ? "ar-u-nu-latn" : "en-GB", {
    year: "numeric", month: "short", day: "numeric", ...(withTime ? { hour: "2-digit", minute: "2-digit" } : {}),
  }).format(new Date(iso));
}

export function AppShell({ locale, children }: { locale: Locale; children: ReactNode }) {
  const t = getAppDictionary(locale);
  const site = getDictionary(locale);
  const router = useRouter();
  const pathname = usePathname();
  const [me, setMe] = useState<Me | null>(null);
  const [resent, setResent] = useState(false);

  const reload = useCallback(async () => {
    const res = await api<Me>("/me");
    if (res.ok) return setMe(res.data);
    if (res.status === 401) router.replace(`/${locale}/login?next=${encodeURIComponent(pathname)}`);
  }, [locale, pathname, router]);

  useEffect(() => {
    let alive = true;
    api<Me>("/me").then((res) => {
      if (!alive) return;
      if (res.ok) setMe(res.data);
      else if (res.status === 401) router.replace(`/${locale}/login?next=${encodeURIComponent(pathname)}`);
    });
    return () => { alive = false; };
    // Load once per shell mount; later refreshes go through reload().
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function logout() {
    await api("/auth/logout", { method: "POST" });
    router.replace(`/${locale}/login`);
    router.refresh();
  }

  async function resend() {
    const res = await api("/auth/resend-verification", { method: "POST" });
    if (res.ok) setResent(true);
  }

  if (!me) return <p className="loading-state" role="status">{t.app.loading}</p>;
  const current = me.memberships.find((m) => m.id === me.workspace.id);
  const planName = locale === "ar" ? me.plan.name_ar : me.plan.name_en;
  const links: { href: string; label: string; icon: IconName; active: boolean }[] = [
    { href: `/${locale}/app`, label: t.app.nav.projects, icon: "folder", active: !pathname.includes("/settings") && !pathname.includes("/discover") },
    { href: `/${locale}/app/discover`, label: t.app.nav.discover, icon: "idea", active: pathname.includes("/discover") },
    { href: `/${locale}/app/settings`, label: t.app.nav.settings, icon: "settings", active: pathname.includes("/settings") },
  ];
  const other = otherLocale(locale);
  const switchedPath = pathname.replace(/^\/(ar|en)(?=\/|$)/, "/" + other);

  return (
    <MeContext.Provider value={{ me, reload, locale }}>
      <header className="app-header">
        <Link href={`/${locale}/app`} className="app-brand" aria-label={site.brand}>
          <span className="app-mark"><BrandMark /></span>
          <span className="app-brand-name">{site.brand}</span>
        </Link>
        <div className="app-workspace">
          <span className="app-workspace-name">{current?.name ?? t.app.workspace}</span>
          <span className="badge badge-positive">{planName}</span>
        </div>
        <nav className="app-tabs" aria-label={t.app.workspace}>
          {links.map((l) => (
            <Link key={l.href} href={l.href} className="app-tab" aria-current={l.active ? "page" : undefined}>
              <Icon name={l.icon} weight={l.active ? "fill" : "regular"} />{l.label}
            </Link>
          ))}
        </nav>
        <div className="app-actions">
          {/* Keeps the query string (for example ?id= on a project) when switching language. */}
          <a href={switchedPath} hrefLang={other} lang={other} className="app-icon-button app-lang"
            onClick={(e) => { e.preventDefault(); router.push(switchedPath + window.location.search); }}>
            <Icon name="globe" />{site.nav.switchLanguage}
          </a>
          <ThemeToggle toDark={site.nav.toDark} toLight={site.nav.toLight} />
          <span className="app-account" dir="ltr" title={me.user.email}>{me.user.email}</span>
          <button type="button" className="app-signout" onClick={logout}>
            <Icon name="signOut" className="directional-icon" /><span>{t.auth.logout}</span>
          </button>
        </div>
      </header>
      {!me.user.email_verified && (
        <div className="verify-banner" role="status">
          <span className="verify-banner-icon"><Icon name="mail" weight="fill" /></span>
          <p className="verify-banner-text">{t.app.verifyBanner}</p>
          {resent
            ? <span className="verify-banner-done"><Icon name="checkCircle" weight="fill" />{t.app.resent}</span>
            : <button type="button" className="verify-banner-action" onClick={resend}>{t.app.resend}</button>}
        </div>
      )}
      <div className="app-content">{children}</div>
      <footer className="app-footer">
        <a href="https://www.openstreetmap.org/copyright">{site.footer.osm}</a>
        <Link href={`/${locale}/privacy`}>{site.nav.privacy}</Link>
        <Link href={`/${locale}/terms`}>{site.nav.terms}</Link>
      </footer>
    </MeContext.Provider>
  );
}

export function UsageCard() {
  const { me, locale } = useMe();
  const t = getAppDictionary(locale);
  const u = me.usage;
  return (
    <aside className="usage-card" aria-label={t.app.usage}>
      <h2>{t.app.usage}</h2>
      <dl>
        <div><dt>{t.app.activeProjects}</dt><dd><bdi>{u.active_projects} / {u.active_projects_limit}</bdi></dd></div>
        <div>
          <dt>{t.app.assessments}</dt>
          <dd>{u.assessments_limit === 0 ? t.app.notIncluded : <bdi>{u.assessments_committed + u.assessments_reserved} / {u.assessments_limit}</bdi>}</dd>
        </div>
        {u.period_end && <div><dt>{t.app.resets}</dt><dd><bdi>{formatDate(u.period_end, locale, true)}</bdi></dd></div>}
        <div><dt>{t.app.ideas}</dt><dd>{u.idea_batches_limit === 0 ? t.app.notIncluded : <bdi>{u.idea_batches_used} / {u.idea_batches_limit}</bdi>}</dd></div>
        <div><dt>{t.app.seats}</dt><dd><bdi>{u.seats_used} / {u.seats_limit}</bdi></dd></div>
      </dl>
      <Link href={`/${locale}/pricing`} className="text-link">{t.app.nav.pricing}</Link>
    </aside>
  );
}
