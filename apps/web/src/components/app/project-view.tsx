"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState, type FormEvent, type ReactNode } from "react";
import { getAppDictionary, type AppDictionary } from "@/i18n/app-dictionary";
import type { Locale } from "@/i18n/config";
import { api, type ApiError, type Assumption, type Decision, type Evidence, type Experiment, type Project } from "@/lib/client-api";
import { formatDate, useMe } from "./app-shell";
import { AssessmentPanel } from "./assessment-panel";
import { Icon, type IconName } from "@/components/icon";
import { ProjectFields, countryOf } from "./project-fields";
import "./project-view.css";
import { ErrorNote, Select, TextArea, TextInput, invalidField } from "./form";

type Tab = "overview" | "evidence" | "assumptions" | "experiments" | "decisions" | "assessments";
const tabs: Tab[] = ["overview", "evidence", "assumptions", "experiments", "decisions", "assessments"];

const tabIcons: Record<Tab, IconName> = {
  overview: "layers", evidence: "document", assumptions: "question", experiments: "flask", decisions: "signpost", assessments: "sparkle",
};

export function ProjectView() {
  const { locale, reload } = useMe();
  const t = getAppDictionary(locale);
  const id = useSearchParams().get("id") ?? "";
  const [project, setProject] = useState<Project | null>(null);
  const [missing, setMissing] = useState(false);
  const [tab, setTab] = useState<Tab>("overview");
  const [editing, setEditing] = useState(false);
  const { busy, setBusy, error, setError } = useForm();
  const { counts, report } = useStepCounts(id);

  useEffect(() => {
    let alive = true;
    api<Project>(`/projects/${id}`).then((r) => {
      if (!alive) return;
      if (r.ok) setProject(r.data);
      else if (r.status === 404) setMissing(true);
    });
    return () => { alive = false; };
  }, [id]);

  if (missing) return <div className="empty-state"><p>{t.errors.NOT_FOUND}</p><Link className="button button-secondary" href={`/${locale}/app`}>{t.app.nav.projects}</Link></div>;
  if (!project) return <p className="loading-state">{t.app.loading}</p>;
  const readOnly = project.status !== "active";
  const country = countryOf(project.country_code);
  const nav: StepNav = { counts, report, onOpen: setTab };

  async function toggleArchive(p: Project) {
    setBusy(true);
    const r = await api<Project>(`/projects/${p.id}/${p.status === "active" ? "archive" : "resume"}`, { method: "POST" });
    setBusy(false);
    if (!r.ok) return setError(r.error);
    setError(null);
    setEditing(false);
    setProject(r.data);
    await reload();
  }

  return (
    <div className="pv">
      <Link href={`/${locale}/app`} className="np-back"><Icon name="arrowBack" className="directional-icon" />{t.app.nav.projects}</Link>

      <header className="pv-hero">
        <div className="pv-hero-main">
          <p className="pv-kicker">{t.project.buyer}</p>
          <h1 className="pv-title" dir="auto">{project.buyer_segment}</h1>
          <div className="pv-tags">
            <span className="pv-tag pv-status" data-status={project.status}><span className="pv-dot" aria-hidden="true" />{readOnly ? t.app.archived : t.app.active}</span>
            <span className="pv-tag">{country && <country.Flag className="pv-flag" aria-hidden="true" />}{country ? (locale === "ar" ? country.ar : country.en) : project.country_code}</span>
            <span className="pv-tag"><Icon name="clock" />{t.project.updated} <bdi>{formatDate(project.updated_at, locale)}</bdi></span>
          </div>
        </div>
        <div className="pv-hero-actions">
          {!readOnly && !editing && (
            <button type="button" className="pv-action" onClick={() => { setTab("overview"); setEditing(true); }}><Icon name="edit" />{t.project.edit}</button>
          )}
          <button type="button" className="pv-action" onClick={() => toggleArchive(project)} disabled={busy}>
            <Icon name={readOnly ? "restore" : "archive"} />{readOnly ? t.project.resume : t.project.archive}
          </button>
        </div>
      </header>
      {!editing && <ErrorNote error={error} t={t} />}
      {readOnly && <p className="notice notice-caution" role="status">{t.project.archivedNote}</p>}

      <div className="pv-tabs" role="tablist" aria-label={t.app.nav.projects}>
        {tabs.map((k) => (
          <button key={k} role="tab" type="button" id={`tab-${k}`} aria-selected={tab === k} aria-controls={`panel-${k}`} className="pv-tab" onClick={() => setTab(k)}>
            <Icon name={tabIcons[k]} />{t.project.tabs[k]}
          </button>
        ))}
      </div>
      <div role="tabpanel" id={`panel-${tab}`} aria-labelledby={`tab-${tab}`} className="tab-panel">
        {tab === "overview" && <Overview project={project} onChange={setProject} editing={editing} setEditing={setEditing} counts={counts} onOpen={setTab} t={t} />}
        {tab === "evidence" && <EvidenceTab projectId={project.id} readOnly={readOnly} nav={nav} t={t} locale={locale} />}
        {tab === "assumptions" && <AssumptionsTab projectId={project.id} readOnly={readOnly} nav={nav} t={t} />}
        {tab === "experiments" && <ExperimentsTab projectId={project.id} readOnly={readOnly} nav={nav} t={t} />}
        {tab === "decisions" && <DecisionsTab projectId={project.id} nav={nav} t={t} locale={locale} />}
        {tab === "assessments" && <div className="ps"><AssessmentPanel projectId={project.id} readOnly={readOnly} inputs={steps.map((k) => ({ icon: tabIcons[k], label: t.project.tabs[k], count: counts[k] }))} /></div>}
      </div>
    </div>
  );
}

function useForm() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  return { busy, setBusy, error, setError };
}

function useList<T>(path: string, key: string) {
  const [items, setItems] = useState<T[] | null>(null);
  const reload = useCallback(async () => {
    const r = await api<Record<string, T[]>>(path);
    if (r.ok) setItems(r.data[key]);
  }, [path, key]);
  useEffect(() => {
    let alive = true;
    api<Record<string, T[]>>(path).then((r) => {
      if (alive && r.ok) setItems(r.data[key]);
    });
    return () => { alive = false; };
  }, [path, key]);
  return { items, reload };
}

const steps = ["evidence", "assumptions", "experiments", "decisions"] as const;

function Overview({ project, onChange, editing, setEditing, counts, onOpen, t }: {
  project: Project; onChange: (p: Project) => void; editing: boolean; setEditing: (v: boolean) => void; counts: StepCounts; onOpen: (tab: Tab) => void; t: AppDictionary;
}) {
  const { locale } = useMe();
  const { busy, setBusy, error, setError } = useForm();

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setBusy(true);
    const r = await api<Project>(`/projects/${project.id}`, { method: "PATCH", body: { idea: f.get("idea"), buyer_segment: f.get("buyer"), country_code: f.get("country"), version: project.version } });
    setBusy(false);
    if (!r.ok) return setError(r.error);
    setError(null);
    onChange(r.data);
    setEditing(false);
  }

  if (editing) {
    return (
      <form className="np-card pv-edit" onSubmit={save} noValidate>
        <ProjectFields t={t} locale={locale} bad={invalidField(error)} idea={project.idea} buyer={project.buyer_segment} country={project.country_code} />
        <ErrorNote error={error} t={t} />
        <div className="np-actions">
          <button type="button" className="button button-secondary" onClick={() => { setError(null); setEditing(false); }}>{t.project.cancel}</button>
          <button className="button button-primary np-submit" disabled={busy}>{busy ? t.auth.working : t.project.save}</button>
        </div>
      </form>
    );
  }

  return (
    <div className="pv-overview">
      <section className="pv-card pv-idea">
        <h2 className="pv-card-title"><span className="pv-card-icon"><Icon name="idea" weight="fill" /></span>{t.project.idea}</h2>
        <p className="pv-idea-text" dir="auto">{project.idea}</p>
      </section>

      <section className="pv-next">
        <div className="pv-next-head">
          <h2 className="pv-card-title">{t.project.nextSteps}</h2>
          <p className="np-hint">{t.project.nextLead}</p>
        </div>
        <ol className="pv-steps">
          {steps.map((k, i) => (
            <li key={k}>
              <button type="button" className="pv-step" onClick={() => onOpen(k)}>
                <span className="pv-step-top">
                  <span className="pv-step-icon"><Icon name={tabIcons[k]} /></span>
                  <span className="pv-step-count"><bdi>{counts[k] === null ? "–" : new Intl.NumberFormat(locale).format(counts[k])}</bdi></span>
                </span>
                <span className="pv-step-title"><span className="pv-step-n">{i + 1}</span>{t.project.tabs[k]}</span>
                <span className="pv-step-text">{t.project.steps[k]}</span>
                <Icon name="arrow" className="directional-icon pv-step-go" />
              </button>
            </li>
          ))}
        </ol>
      </section>
    </div>
  );
}

type StepKey = (typeof steps)[number];
type StepCounts = Record<StepKey, number | null>;
type StepNav = { counts: StepCounts; report: (k: StepKey, n: number) => void; onOpen: (tab: Tab) => void };

// useStepCounts loads how many records each workflow step holds. Step tabs
// report fresh counts after adding or deleting, so the overview and the
// step track stay current without refetching.
function useStepCounts(projectId: string) {
  const [counts, setCounts] = useState<StepCounts>({ evidence: null, assumptions: null, experiments: null, decisions: null });
  const report = useCallback((k: StepKey, n: number) => setCounts((c) => (c[k] === n ? c : { ...c, [k]: n })), []);
  useEffect(() => {
    let alive = true;
    for (const k of steps) {
      api<Record<string, unknown[]>>(`/projects/${projectId}/${k}`).then((r) => {
        if (alive && r.ok) report(k, r.data[k]?.length ?? 0);
      });
    }
    return () => { alive = false; };
  }, [projectId, report]);
  return { counts, report };
}

// useReportCount keeps the parent's step count in sync with a loaded list.
function useReportCount(k: StepKey, items: unknown[] | null, report: StepNav["report"]) {
  useEffect(() => { if (items) report(k, items.length); }, [k, items, report]);
}

type Check = { label: string; done: boolean; progress?: string };

// StepFrame wraps one workflow step: where it sits in the journey, a
// checklist derived from the step's own records, and links to its neighbours.
function StepFrame({ k, nav, checks, t, children }: { k: StepKey; nav: StepNav; checks: Check[]; t: AppDictionary; children: ReactNode }) {
  const i = steps.indexOf(k);
  const prev = steps[i - 1];
  const next: Tab = steps[i + 1] ?? "assessments";
  const done = checks.filter((c) => c.done).length;
  return (
    <div className="ps">
      <header className="ps-head">
        <div className="ps-intro">
          <p className="ps-kicker">{t.project.stepOf.replace("{n}", String(i + 1)).replace("{total}", String(steps.length))}</p>
          <h2 className="ps-title"><span className="pv-card-icon"><Icon name={tabIcons[k]} /></span>{t[k].title}</h2>
          <p className="ps-lead">{t[k].lead}</p>
          <ol className="ps-track" aria-hidden="true">
            {steps.map((s, j) => <li key={s} data-state={j === i ? "current" : (nav.counts[s] ?? 0) > 0 ? "done" : undefined} />)}
          </ol>
        </div>
        <div className="ps-checks">
          <p className="ps-checks-title">{t.project.checklist}<bdi className="ps-checks-count" data-done={done === checks.length || undefined}>{done}/{checks.length}</bdi></p>
          <ul>
            {checks.map((c) => (
              <li key={c.label} data-done={c.done || undefined}>
                <span className="ps-check-mark">{c.done && <Icon name="checkCircle" weight="fill" />}</span>
                <span className="ps-check-label">{c.label}</span>
                {c.progress && <bdi className="ps-check-progress">{c.progress}</bdi>}
              </li>
            ))}
          </ul>
        </div>
      </header>

      {children}

      <nav className="ps-nav">
        {prev ? (
          <button type="button" className="ps-nav-btn" onClick={() => nav.onOpen(prev)}>
            <Icon name="arrowBack" className="directional-icon" /><span><small>{t.project.previous}</small>{t.project.tabs[prev]}</span>
          </button>
        ) : <button type="button" className="ps-nav-btn" onClick={() => nav.onOpen("overview")}>
            <Icon name="arrowBack" className="directional-icon" /><span><small>{t.project.previous}</small>{t.project.tabs.overview}</span>
          </button>}
        <button type="button" className="ps-nav-btn ps-nav-next" onClick={() => nav.onOpen(next)}>
          <span><small>{t.project.next}</small>{t.project.tabs[next]}</span><Icon name="arrow" className="directional-icon" />
        </button>
      </nav>
    </div>
  );
}

function StepEmpty({ icon, text }: { icon: IconName; text: string }) {
  return (
    <div className="ps-empty">
      <span className="ps-empty-icon"><Icon name={icon} /></span>
      <p>{text}</p>
    </div>
  );
}

function FormTitle({ icon, children }: { icon: IconName; children: ReactNode }) {
  return <h3 className="ps-form-title"><Icon name={icon} />{children}</h3>;
}

function EvidenceTab({ projectId, readOnly, nav, t, locale }: { projectId: string; readOnly: boolean; nav: StepNav; t: AppDictionary; locale: Locale }) {
  const { items, reload } = useList<Evidence>(`/projects/${projectId}/evidence`, "evidence");
  const { busy, setBusy, error, setError } = useForm();
  const today = new Date().toISOString().slice(0, 10);
  useReportCount("evidence", items, nav.report);

  async function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const f = new FormData(form);
    setBusy(true);
    const label = String(f.get("business") || "").trim();
    const r = await api(`/projects/${projectId}/evidence`, { method: "POST", body: {
      source_type: f.get("type"), observed_on: f.get("observed"), country_code: f.get("country"),
      business_label: label || null, summary: f.get("summary"), rights_ack: f.get("rights") === "on",
    } });
    setBusy(false);
    if (!r.ok) return setError(r.error);
    setError(null);
    form.reset();
    await reload();
  }

  async function remove(id: string) {
    const r = await api(`/projects/${projectId}/evidence/${id}`, { method: "DELETE" });
    if (r.ok) await reload();
  }

  // Notes sharing a business label are one source (METHODOLOGY.md, independence key).
  const list = items ?? [];
  const labels = new Set(list.filter((e) => e.business_label).map((e) => e.business_label!.trim().toLowerCase()));
  const sources = labels.size + list.filter((e) => !e.business_label).length;
  const checks: Check[] = [
    { label: t.evidence.checks.interview, done: list.some((e) => e.source_type === "interview") },
    { label: t.evidence.checks.independent, done: sources >= 3, progress: `${Math.min(sources, 3)}/3` },
  ];

  const bad = invalidField(error);
  return (
    <StepFrame k="evidence" nav={nav} checks={checks} t={t}>
      <div className="ps-grid">
        <section className="ps-list">
          {items === null ? <p className="loading-state">{t.app.loading}</p> : items.length === 0 ? <StepEmpty icon="document" text={t.evidence.empty} /> : (
            <ul className="item-list">
              {items.map((e) => (
                <li key={e.id} className="item">
                  <div className="item-top">
                    <span className="badge">{t.evidence.types[e.source_type]}</span>
                    <span className="item-meta"><bdi>{formatDate(e.observed_on, locale)}</bdi> · {e.country_code}{e.business_label ? ` · ${e.business_label}` : ""}</span>
                  </div>
                  <p className="prose" dir="auto">{e.summary}</p>
                  {!readOnly && <button type="button" className="text-button" onClick={() => remove(e.id)}>{t.evidence.delete}</button>}
                </li>
              ))}
            </ul>
          )}
        </section>
        {!readOnly && (
          <form className="ps-form form-stack" onSubmit={add} noValidate>
            <FormTitle icon="edit">{t.evidence.add}</FormTitle>
            <div className="field-row">
              <Select label={t.evidence.type} name="type" options={Object.entries(t.evidence.types)} />
              <Select label={t.evidence.country} name="country" options={[["LB", "LB"], ["SA", "SA"], ["AE", "AE"]]} />
            </div>
            <TextInput label={t.evidence.observedOn} name="observed" type="date" max={today} defaultValue={today} required error={bad === "observed_on"} />
            <TextInput label={t.evidence.business} name="business" maxLength={100} hint={t.evidence.businessHint} />
            <TextArea label={t.evidence.summary} name="summary" rows={5} maxLength={10000} required hint={t.evidence.summaryHint} error={bad === "summary"} />
            <label className={"check" + (bad === "rights_ack" ? " field-error" : "")}><input type="checkbox" name="rights" /> <span>{t.evidence.rights}</span></label>
            <ErrorNote error={error} t={t} />
            <button className="button button-primary" disabled={busy}>{t.evidence.add}</button>
          </form>
        )}
      </div>
    </StepFrame>
  );
}

function AssumptionsTab({ projectId, readOnly, nav, t }: { projectId: string; readOnly: boolean; nav: StepNav; t: AppDictionary }) {
  const { items, reload } = useList<Assumption>(`/projects/${projectId}/assumptions`, "assumptions");
  const { busy, setBusy, error, setError } = useForm();
  useReportCount("assumptions", items, nav.report);

  async function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const f = new FormData(form);
    setBusy(true);
    const r = await api(`/projects/${projectId}/assumptions`, { method: "POST", body: { statement: f.get("statement"), risk: f.get("risk") } });
    setBusy(false);
    if (!r.ok) return setError(r.error);
    setError(null);
    form.reset();
    await reload();
  }

  async function update(a: Assumption, patch: Partial<Assumption>) {
    const r = await api(`/projects/${projectId}/assumptions/${a.id}`, { method: "PATCH", body: { statement: a.statement, risk: patch.risk ?? a.risk, status: patch.status ?? a.status } });
    if (!r.ok) setError(r.error);
    await reload();
  }

  const list = items ?? [];
  const checks: Check[] = [
    { label: t.assumptions.checks.write, done: list.length > 0 },
    { label: t.assumptions.checks.risk, done: list.some((a) => a.risk === "high") },
    { label: t.assumptions.checks.test, done: list.some((a) => a.status !== "untested") },
  ];

  return (
    <StepFrame k="assumptions" nav={nav} checks={checks} t={t}>
      <div className="ps-grid">
        <section className="ps-list">
          {items === null ? <p className="loading-state">{t.app.loading}</p> : items.length === 0 ? <StepEmpty icon="question" text={t.assumptions.empty} /> : (
            <ul className="item-list">
              {items.map((a) => (
                <li key={a.id} className="item" data-risk={a.risk}>
                  <p className="prose" dir="auto">{a.statement}</p>
                  <div className="inline-selects">
                    <Select label={t.assumptions.risk} value={a.risk} disabled={readOnly} onChange={(e) => update(a, { risk: e.target.value })} options={Object.entries(t.assumptions.risks)} />
                    <Select label={t.assumptions.status} value={a.status} disabled={readOnly} onChange={(e) => update(a, { status: e.target.value })} options={Object.entries(t.assumptions.statuses)} />
                  </div>
                </li>
              ))}
            </ul>
          )}
        </section>
        {!readOnly && (
          <form className="ps-form form-stack" onSubmit={add} noValidate>
            <FormTitle icon="edit">{t.assumptions.add}</FormTitle>
            <TextArea label={t.assumptions.statement} name="statement" rows={3} maxLength={1000} required error={invalidField(error) === "statement"} />
            <Select label={t.assumptions.risk} name="risk" defaultValue="high" options={Object.entries(t.assumptions.risks)} />
            <ErrorNote error={error} t={t} />
            <button className="button button-primary" disabled={busy}>{t.assumptions.add}</button>
          </form>
        )}
      </div>
    </StepFrame>
  );
}

function ExperimentsTab({ projectId, readOnly, nav, t }: { projectId: string; readOnly: boolean; nav: StepNav; t: AppDictionary }) {
  const { locale } = useMe();
  const { items, reload } = useList<Experiment>(`/projects/${projectId}/experiments`, "experiments");
  const { busy, setBusy, error, setError } = useForm();
  const [recording, setRecording] = useState<string | null>(null);
  useReportCount("experiments", items, nav.report);

  async function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const f = new FormData(form);
    setBusy(true);
    const r = await api(`/projects/${projectId}/experiments`, { method: "POST", body: {
      hypothesis: f.get("hypothesis"), method: f.get("method"), success_threshold: f.get("threshold"),
      starts_on: f.get("starts") || null, ends_on: f.get("ends") || null,
    } });
    setBusy(false);
    if (!r.ok) return setError(r.error);
    setError(null);
    form.reset();
    await reload();
  }

  async function record(x: Experiment, e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const r = await api(`/projects/${projectId}/experiments/${x.id}`, { method: "PATCH", body: {
      hypothesis: x.hypothesis, method: x.method, success_threshold: x.success_threshold, starts_on: x.starts_on, ends_on: x.ends_on,
      status: f.get("status"), result_summary: f.get("result") || null, limitations: f.get("limitations") || null,
    } });
    if (!r.ok) return setError(r.error);
    setRecording(null);
    await reload();
  }

  const list = items ?? [];
  const checks: Check[] = [
    { label: t.experiments.checks.plan, done: list.length > 0 },
    { label: t.experiments.checks.result, done: list.some((x) => !!x.result_summary) },
  ];

  const bad = invalidField(error);
  return (
    <StepFrame k="experiments" nav={nav} checks={checks} t={t}>
      <div className="ps-grid">
        <section className="ps-list">
          {items === null ? <p className="loading-state">{t.app.loading}</p> : items.length === 0 ? <StepEmpty icon="flask" text={t.experiments.empty} /> : (
            <ul className="item-list">
              {items.map((x) => (
                <li key={x.id} className="item">
                  <div className="item-top"><span className="badge">{t.experiments.statuses[x.status]}</span>{x.starts_on && <span className="item-meta"><bdi>{x.starts_on}{x.ends_on ? ` → ${x.ends_on}` : ""}</bdi></span>}
                    {(x.status === "running" || (x.steps && x.steps.length > 0)) && <Link className="text-link" href={`/${locale}/app/test?id=${x.id}`}>{t.today.open}</Link>}</div>
                  <dl className="ps-facts">
                    <div><dt>{t.experiments.hypothesis}</dt><dd dir="auto">{x.hypothesis}</dd></div>
                    <div><dt>{t.experiments.method}</dt><dd dir="auto">{x.method}</dd></div>
                    <div className="ps-fact-key"><dt>{t.experiments.threshold}</dt><dd dir="auto">{x.success_threshold}</dd></div>
                    {x.result_summary && <div><dt>{t.experiments.result}</dt><dd dir="auto">{x.result_summary}</dd></div>}
                    {x.limitations && <div><dt>{t.experiments.limitations}</dt><dd dir="auto">{x.limitations}</dd></div>}
                  </dl>
                  {!readOnly && (recording === x.id ? (
                    <form className="form-stack ps-inline-form" onSubmit={(e) => record(x, e)}>
                      <Select label={t.experiments.status} name="status" defaultValue={x.status === "planned" ? "completed" : x.status} options={Object.entries(t.experiments.statuses)} />
                      <TextArea label={t.experiments.result} name="result" rows={3} defaultValue={x.result_summary ?? ""} maxLength={5000} error={bad === "result_summary"} />
                      <TextArea label={t.experiments.limitations} name="limitations" rows={2} defaultValue={x.limitations ?? ""} maxLength={2000} />
                      <div className="form-actions">
                        <button className="button button-primary">{t.project.save}</button>
                        <button type="button" className="button button-secondary" onClick={() => setRecording(null)}>{t.project.cancel}</button>
                      </div>
                    </form>
                  ) : <button type="button" className="text-button" onClick={() => setRecording(x.id)}>{t.experiments.record}</button>)}
                </li>
              ))}
            </ul>
          )}
          <ErrorNote error={recording ? error : null} t={t} />
        </section>
        {!readOnly && (
          <form className="ps-form form-stack" onSubmit={add} noValidate>
            <FormTitle icon="flask">{t.experiments.add}</FormTitle>
            <TextArea label={t.experiments.hypothesis} name="hypothesis" rows={2} maxLength={1000} required error={bad === "hypothesis"} />
            <TextInput label={t.experiments.method} name="method" maxLength={500} required error={bad === "method"} />
            <TextInput label={t.experiments.threshold} name="threshold" maxLength={500} required hint={t.experiments.thresholdHint} error={bad === "success_threshold"} />
            <div className="field-row">
              <TextInput label={t.experiments.starts} name="starts" type="date" />
              <TextInput label={t.experiments.ends} name="ends" type="date" error={bad === "ends_on"} />
            </div>
            <ErrorNote error={recording ? null : error} t={t} />
            <button className="button button-primary" disabled={busy}>{t.experiments.add}</button>
          </form>
        )}
      </div>
    </StepFrame>
  );
}

function DecisionsTab({ projectId, nav, t, locale }: { projectId: string; nav: StepNav; t: AppDictionary; locale: Locale }) {
  const { items, reload } = useList<Decision>(`/projects/${projectId}/decisions`, "decisions");
  const { busy, setBusy, error, setError } = useForm();
  useReportCount("decisions", items, nav.report);

  async function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const f = new FormData(form);
    setBusy(true);
    const r = await api(`/projects/${projectId}/decisions`, { method: "POST", body: { decision: f.get("decision"), rationale: f.get("rationale"), next_review_on: f.get("review") || null } });
    setBusy(false);
    if (!r.ok) return setError(r.error);
    setError(null);
    form.reset();
    await reload();
  }

  const list = items ?? [];
  const checks: Check[] = [
    { label: t.decisions.checks.decide, done: list.length > 0 },
    { label: t.decisions.checks.review, done: list.some((d) => !!d.next_review_on) },
  ];

  return (
    <StepFrame k="decisions" nav={nav} checks={checks} t={t}>
      <div className="ps-grid">
        <section className="ps-list">
          {items === null ? <p className="loading-state">{t.app.loading}</p> : items.length === 0 ? <StepEmpty icon="signpost" text={t.decisions.empty} /> : (
            <ol className="item-list ps-timeline">
              {items.map((d) => (
                <li key={d.id} className="item" data-kind={d.decision}>
                  <div className="item-top"><span className={"badge" + (d.decision === "proceed" ? " badge-positive" : d.decision === "stop" ? " badge-caution" : "")}>{t.decisions.kinds[d.decision]}</span><span className="item-meta"><bdi>{formatDate(d.decided_at, locale)}</bdi></span></div>
                  <p className="prose" dir="auto">{d.rationale}</p>
                  {d.next_review_on && <p className="item-meta"><Icon name="clock" /> {t.decisions.nextReview}: <bdi>{d.next_review_on}</bdi></p>}
                </li>
              ))}
            </ol>
          )}
        </section>
        <form className="ps-form form-stack" onSubmit={add} noValidate>
          <FormTitle icon="signpost">{t.decisions.add}</FormTitle>
          <Select label={t.decisions.decision} name="decision" options={Object.entries(t.decisions.kinds)} />
          <TextArea label={t.decisions.rationale} name="rationale" rows={4} maxLength={5000} required error={invalidField(error) === "rationale"} />
          <TextInput label={t.decisions.nextReview} name="review" type="date" />
          <ErrorNote error={error} t={t} />
          <button className="button button-primary" disabled={busy}>{t.decisions.add}</button>
        </form>
      </div>
    </StepFrame>
  );
}
