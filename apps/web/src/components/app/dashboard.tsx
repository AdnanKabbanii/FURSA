"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { api, type ApiError, type Project } from "@/lib/client-api";
import { formatDate, UsageCard, useMe } from "./app-shell";
import { CommandCenter } from "./command-center";
import { TodayPanel } from "./today-panel";
import { IdeaSpark } from "./idea-spark";
import { Icon } from "@/components/icon";
import { ErrorNote, invalidField } from "./form";
import { ProjectFields } from "./project-fields";

export function Dashboard() {
  const { locale, me } = useMe();
  const t = getAppDictionary(locale);
  const [projects, setProjects] = useState<Project[] | null>(null);
  const [hasTests, setHasTests] = useState(false);

  useEffect(() => {
    void api<{ projects: Project[] }>("/projects").then((r) => r.ok && setProjects(r.data.projects));
  }, [me.workspace.id]);

  const atCap = me.usage.active_projects >= me.usage.active_projects_limit;
  return (
    <>
    {/* Running tests come first; a new workspace starts with the guided idea flow. */}
    <TodayPanel onLoaded={setHasTests} />
    {projects?.length === 0 && !hasTests && <StartHere />}
    <CommandCenter />
    <div className="app-grid">
      <section aria-labelledby="projects-title">
        {projects?.length !== 0 && <div className="entry-grid">
          <Link href={`/${locale}/app/discover`} className="entry-card">
            <strong>{t.app.entryFind}</strong>
            <span>{t.app.entryFindNote}</span>
          </Link>
          <Link href={`/${locale}/app/projects/new`} className="entry-card" aria-disabled={atCap || undefined}>
            <strong>{t.app.entryIdea}</strong>
            <span>{t.app.entryIdeaNote}</span>
          </Link>
        </div>}
        <div className="section-heading">
          <h2 id="projects-title" className="section-title">{t.app.projectsTitle}</h2>
          <Link href={`/${locale}/app/projects/new`} className="button button-primary" aria-disabled={atCap || undefined}>{t.app.newProject}</Link>
        </div>
        {atCap && <p className="field-hint">{t.errors.ACTIVE_PROJECT_LIMIT}</p>}
        {projects === null ? <p className="loading-state">{t.app.loading}</p> : projects.length === 0 ? (
          <div className="empty-state"><p>{t.app.noProjects}</p></div>
        ) : (
          <ul className="project-list">
            {projects.map((p) => (
              <li key={p.id}>
                <Link href={`/${locale}/app/project?id=${p.id}`} className="project-card">
                  <div className="project-card-top">
                    <span className="country-code">{p.country_code}</span>
                    <span className={"badge" + (p.status === "active" ? " badge-positive" : "")}>{p.status === "active" ? t.app.active : t.app.archived}</span>
                  </div>
                  <p className="project-idea">{p.idea}</p>
                  <p className="project-meta">{p.buyer_segment} · <bdi>{formatDate(p.updated_at, locale)}</bdi></p>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </section>
      <UsageCard />
    </div>
    </>
  );
}

function StartHere() {
  const { locale } = useMe();
  const t = getAppDictionary(locale);
  return (
    <section className="start-here" aria-labelledby="start-title">
      <div className="start-art"><IdeaSpark size={180} /></div>
      <div className="start-body">
        <p className="start-kicker">{t.start.kicker} · <span>{t.start.minutes}</span></p>
        <h2 id="start-title">{t.start.title}</h2>
        <p className="start-lead">{t.start.lead}</p>
        <ol className="start-steps">
          {t.start.steps.map((s, i) => <li key={i} style={{ "--i": i } as React.CSSProperties}><span><bdi>{i + 1}</bdi></span>{s}</li>)}
        </ol>
        <div className="start-actions">
          <Link href={`/${locale}/app/discover`} className="button button-primary start-cta"><Icon name="idea" weight="fill" />{t.start.cta}<Icon name="arrow" className="directional-icon" /></Link>
          <Link href={`/${locale}/app/projects/new`} className="button button-secondary">{t.start.own}</Link>
        </div>
      </div>
    </section>
  );
}

export function NewProject() {
  const { locale, reload } = useMe();
  const t = getAppDictionary(locale);
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setBusy(true);
    const res = await api<Project>("/projects", { method: "POST", body: { idea: f.get("idea"), buyer_segment: f.get("buyer"), country_code: f.get("country") } });
    setBusy(false);
    if (!res.ok) return setError(res.error);
    await reload();
    router.push(`/${locale}/app/project?id=${res.data.id}`);
  }

  const bad = invalidField(error);
  return (
    <div className="np">
      <Link href={`/${locale}/app`} className="np-back"><Icon name="arrowBack" className="directional-icon" />{t.app.nav.projects}</Link>
      <header className="np-head">
        <span className="np-mark"><Icon name="idea" weight="fill" /></span>
        <h1 className="np-title">{t.project.newTitle}</h1>
        <p className="np-lead">{t.project.newLead}</p>
      </header>

      <form className="np-card" onSubmit={submit} noValidate>
        <ProjectFields t={t} locale={locale} bad={bad} />

        <ErrorNote error={error} t={t} />
        <div className="np-actions">
          <Link href={`/${locale}/app`} className="button button-secondary">{t.project.cancel}</Link>
          <button className="button button-primary np-submit" disabled={busy}>
            {busy ? t.auth.working : t.project.create}
            {!busy && <Icon name="arrow" className="directional-icon" />}
          </button>
        </div>
      </form>
    </div>
  );
}
