"use client";

import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { AE, LB, SA } from "country-flag-icons/react/3x2";
import { getAppDictionary, type AppDictionary } from "@/i18n/app-dictionary";
import type { Locale } from "@/i18n/config";
import { api, newIdempotencyKey, type ApiError, type FounderProfile, type IdeaBatch } from "@/lib/client-api";
import { Icon, type IconName } from "@/components/icon";
import { formatDate, useMe } from "./app-shell";
import { ErrorNote, invalidField } from "./form";
import { IdeaLive } from "./idea-live";
import { IdeaSpark } from "./idea-spark";
import "./discover.css";

const skills: { id: string; icon: IconName }[] = [
  { id: "sales", icon: "skillSales" }, { id: "software", icon: "skillSoftware" }, { id: "design", icon: "skillDesign" },
  { id: "marketing", icon: "skillMarketing" }, { id: "operations", icon: "skillOperations" }, { id: "finance", icon: "skillFinance" },
  { id: "food", icon: "skillFood" }, { id: "education", icon: "skillEducation" }, { id: "logistics", icon: "skillLogistics" },
  { id: "languages", icon: "skillLanguages" }, { id: "crafts", icon: "skillCrafts" }, { id: "customer_service", icon: "skillCustomerService" },
];
const countries = [
  { code: "LB", Flag: LB, en: "Lebanon", ar: "لبنان", pilot: true },
  { code: "SA", Flag: SA, en: "Saudi Arabia", ar: "السعودية", pilot: false },
  { code: "AE", Flag: AE, en: "United Arab Emirates", ar: "الإمارات", pilot: false },
];
const hourOptions = [5, 10, 20, 40];
const stepKeys = ["market", "skills", "resources", "interests"] as const;
const stepIcons: IconName[] = ["mapPin", "skillSales", "wallet", "target"];

// Older profiles stored any number of hours; show the closest choice.
const nearestHours = (h: number) => hourOptions.reduce((best, o) => (Math.abs(o - h) < Math.abs(best - h) ? o : best));

type Answers = { country: string; skills: string[]; budget: string | null; hours: number | null; goal: string | null; interests: string };

function fromProfile(p: FounderProfile | null): Answers {
  return {
    country: p?.country_code ?? "LB",
    skills: p?.skills ?? [],
    budget: p?.budget_band ?? null,
    hours: p?.weekly_hours ? nearestHours(p.weekly_hours) : null,
    goal: p?.goal ?? null,
    interests: p?.interests ?? "",
  };
}

const fill = (s: string, vars: Record<string, string | number>) => s.replace(/\{(\w+)\}/g, (_, k) => String(vars[k] ?? ""));

export function Discover() {
  const { me, locale, reload } = useMe();
  const t = getAppDictionary(locale);
  const [loaded, setLoaded] = useState(false);
  const [answers, setAnswers] = useState<Answers>(fromProfile(null));
  const [batches, setBatches] = useState<IdeaBatch[]>([]);
  const [mode, setMode] = useState<"wizard" | "generating" | "results">("wizard");
  const [error, setError] = useState<ApiError | null>(null);
  const [running, setRunning] = useState<IdeaBatch | null>(null);
  // One key per deliberate click so a network retry never spends twice.
  const keyRef = useRef<string | null>(null);

  useEffect(() => {
    let alive = true;
    Promise.all([api<{ profile: FounderProfile | null }>("/profile"), api<{ batches: IdeaBatch[] }>("/idea-starters")]).then(([p, b]) => {
      if (!alive) return;
      if (p.ok) setAnswers(fromProfile(p.data.profile));
      if (b.ok) {
        const live = b.data.batches.find((x) => x.status === "running");
        setBatches(b.data.batches.filter((x) => x.status === "completed"));
        // A batch keeps running if the page was closed; pick it up again.
        if (live) {
          setRunning(live);
          setMode("generating");
        } else if (b.data.batches.length) setMode("results");
      }
      setLoaded(true);
    });
    return () => { alive = false; };
  }, []);

  // Follow a running batch: about once a second while the tab is visible,
  // slower in the background. It stops as soon as the batch settles.
  const runningId = running?.status === "running" ? running.id : null;
  useEffect(() => {
    if (!runningId) return;
    let alive = true;
    let timer = 0;
    let misses = 0;
    const poll = async () => {
      const res = await api<IdeaBatch>(`/idea-starters/${runningId}`);
      if (!alive) return;
      if (res.ok) {
        misses = 0;
        setRunning(res.data);
        if (res.data.status !== "running") return settle(res.data);
      } else misses++;
      const wait = document.hidden ? 5000 : Math.min(1000 * 2 ** misses, 8000);
      timer = window.setTimeout(poll, wait);
    };
    timer = window.setTimeout(poll, 900);
    return () => { alive = false; window.clearTimeout(timer); };
    // settle only reads stable setters and props.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [runningId]);

  async function settle(batch: IdeaBatch) {
    keyRef.current = null;
    void reload();
    if (batch.status === "completed") {
      // Let the final check marks land before switching to the results.
      await new Promise((r) => setTimeout(r, 1400));
      setBatches((prev) => [batch, ...prev.filter((b) => b.id !== batch.id)]);
      setRunning(null);
      setMode("results");
      return;
    }
    setRunning(null);
    setError({ code: "IDEAS_FAILED", status: 502 });
    setMode(batches.length ? "results" : "wizard");
  }

  // Saves the answers (when given) and asks for a new batch of starters.
  async function generate(save: Answers | null) {
    setError(null);
    setMode("generating");
    if (save) {
      const body = {
        country_code: save.country, budget_band: save.budget, skills: save.skills,
        weekly_hours: save.hours, goal: save.goal, interests: save.interests.trim() || null,
      };
      const saved = await api<{ profile: FounderProfile }>("/profile", { method: "PUT", body });
      if (!saved.ok) {
        setMode("wizard");
        return setError(saved.error);
      }
    }
    keyRef.current ??= newIdempotencyKey();
    const res = await api<IdeaBatch>("/idea-starters", { method: "POST", idempotencyKey: keyRef.current });
    if (!res.ok) {
      if (res.error.code !== "network") keyRef.current = null;
      await reload();
      setMode(batches.length ? "results" : "wizard");
      return setError(res.error);
    }
    // The batch runs in the background; the effect above follows it.
    if (res.data.status === "running") return setRunning(res.data);
    await settle(res.data);
  }


  if (!loaded) return <p className="loading-state">{t.app.loading}</p>;
  const left = Math.max(0, me.usage.idea_batches_limit - me.usage.idea_batches_used);

  return (
    <div className="idea" data-mode={mode}>
      {mode === "wizard" && <Wizard t={t} locale={locale} initial={answers} left={left} limit={me.usage.idea_batches_limit} error={error}
        onDone={(a) => { setAnswers(a); void generate(a); }} />}
      {mode === "generating" && <IdeaLive t={t} locale={locale} progress={running?.progress ?? null} startedAt={running?.created_at ?? null} />}
      {mode === "results" && (
        <Results t={t} locale={locale} batches={batches} left={left} error={error}
          onMore={() => void generate(null)} onEdit={() => { setError(null); setMode("wizard"); }} />
      )}
    </div>
  );
}

// ---------- guided questions ----------

function Wizard({ t, locale, initial, left, limit, error, onDone }: {
  t: AppDictionary; locale: Locale; initial: Answers; left: number; limit: number; error: ApiError | null; onDone: (a: Answers) => void;
}) {
  const w = t.discover.wizard;
  const [a, setA] = useState<Answers>(initial);
  const [step, setStep] = useState(0);
  const [dir, setDir] = useState<"fwd" | "back">("fwd");
  const heading = useRef<HTMLHeadingElement>(null);
  const bad = invalidField(error);
  const last = step === stepKeys.length - 1;

  const card = useRef<HTMLFormElement>(null);
  const moved = useRef(false);
  // Moving between steps puts focus on the new question for screen readers,
  // and brings the card back into view on small screens.
  useEffect(() => {
    if (!moved.current) return;
    heading.current?.focus({ preventScroll: true });
    const el = card.current;
    const top = el?.getBoundingClientRect().top ?? 0;
    if (el && (top < 0 || top > window.innerHeight * 0.5)) {
      const smooth = !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      el.scrollIntoView({ behavior: smooth ? "smooth" : "auto", block: "start" });
    }
  }, [step]);

  const go = (to: number) => { moved.current = true; setDir(to > step ? "fwd" : "back"); setStep(to); };
  const set = <K extends keyof Answers>(k: K, v: Answers[K]) => setA((prev) => ({ ...prev, [k]: v }));
  const toggleSkill = (id: string) => set("skills", a.skills.includes(id) ? a.skills.filter((s) => s !== id) : [...a.skills, id]);

  return (
    <div className="wiz">
      <aside className="wiz-side">
        <IdeaSpark size={132} />
        <p className="wiz-kicker">{w.kicker}</p>
        <h1 className="wiz-title">{t.discover.title}</h1>
        <ol className="wiz-rail">
          {stepKeys.map((k, i) => (
            <li key={k} data-state={i < step ? "done" : i === step ? "current" : "todo"}>
              <button type="button" onClick={() => i < step && go(i)} disabled={i > step} aria-current={i === step ? "step" : undefined}>
                <span className="wiz-rail-dot">{i < step ? <Icon name="checkCircle" weight="fill" /> : <Icon name={stepIcons[i]} />}</span>
                <span>{w.steps[k]}</span>
              </button>
            </li>
          ))}
        </ol>
        <details className="wiz-how">
          <summary><Icon name="info" />{w.howTitle}</summary>
          <ol>{w.how.map((h, i) => <li key={i}>{h}</li>)}</ol>
        </details>
      </aside>

      <form ref={card} className="wiz-card" noValidate onSubmit={(e) => { e.preventDefault(); if (last) onDone(a); else go(step + 1); }}>
        <div className="wiz-progress" role="progressbar" aria-valuemin={1} aria-valuemax={stepKeys.length} aria-valuenow={step + 1}
          aria-valuetext={fill(w.stepOf, { n: step + 1, total: stepKeys.length })}>
          <span style={{ inlineSize: `${((step + 1) / stepKeys.length) * 100}%` }} />
        </div>
        <p className="wiz-step-of">{fill(w.stepOf, { n: step + 1, total: stepKeys.length })}</p>

        <div key={step} className="wiz-body" data-dir={dir}>
          {step === 0 && (
            <>
              <h2 ref={heading} tabIndex={-1}>{w.marketTitle}</h2>
              <p className="wiz-hint">{w.marketHint}</p>
              <div className="wiz-options wiz-countries" role="radiogroup" aria-label={w.marketTitle}>
                {countries.map(({ code, Flag, en, ar, pilot }) => (
                  <label key={code} className="wiz-option">
                    <input type="radio" name="country" value={code} checked={a.country === code} onChange={() => set("country", code)} />
                    <Flag className="wiz-flag" aria-hidden="true" />
                    <span className="wiz-option-text"><strong>{locale === "ar" ? ar : en}</strong>{pilot && <small>{w.pilot}</small>}</span>
                    <Icon name="checkCircle" weight="fill" className="wiz-tick" />
                  </label>
                ))}
              </div>
            </>
          )}

          {step === 1 && (
            <>
              <h2 ref={heading} tabIndex={-1}>{w.skillsTitle}</h2>
              <p className="wiz-hint">{w.skillsHint} <span className="wiz-count">{fill(w.selected, { n: a.skills.length })}</span></p>
              <fieldset className={"wiz-skills" + (bad === "skills" ? " field-error" : "")}>
                <legend className="visually-hidden">{w.skillsTitle}</legend>
                {skills.map(({ id, icon }, i) => (
                  <label key={id} className="wiz-skill" style={{ "--i": i } as React.CSSProperties}>
                    <input type="checkbox" checked={a.skills.includes(id)} onChange={() => toggleSkill(id)} />
                    <Icon name={icon} weight={a.skills.includes(id) ? "fill" : "regular"} />
                    <span>{t.discover.skillNames[id]}</span>
                  </label>
                ))}
              </fieldset>
            </>
          )}

          {step === 2 && (
            <>
              <h2 ref={heading} tabIndex={-1}>{w.resourcesTitle}</h2>
              <p className="wiz-hint">{w.resourcesHint}</p>
              <Choice label={t.discover.budget} icon="wallet" value={a.budget} onChange={(v) => set("budget", v)} notSure={t.discover.notSure}
                options={Object.entries(t.discover.budgets)} />
              <Choice label={w.timeTitle} icon="clock" value={a.hours === null ? null : String(a.hours)} onChange={(v) => set("hours", v === null ? null : Number(v))}
                notSure={t.discover.notSure} options={hourOptions.map((h) => [String(h), w.hoursOptions[String(h)]])} error={bad === "weekly_hours"} />
              <Choice label={t.discover.goal} icon="target" value={a.goal} onChange={(v) => set("goal", v)} notSure={t.discover.notSure}
                options={Object.entries(t.discover.goals)} />
            </>
          )}

          {step === 3 && (
            <>
              <h2 ref={heading} tabIndex={-1}>{w.interestsTitle}</h2>
              <p className="wiz-hint" id="interests-hint">{w.interestsHint}</p>
              <label className="visually-hidden" htmlFor="interests">{t.discover.interests}</label>
              <textarea id="interests" className={"wiz-textarea" + (bad === "interests" ? " field-error" : "")} maxLength={200} rows={3}
                aria-describedby="interests-hint" value={a.interests} onChange={(e) => set("interests", e.target.value)} />
              <p className="wiz-chars"><bdi>{a.interests.length}</bdi> / <bdi>200</bdi></p>
              <Review t={t} locale={locale} a={a} onEdit={go} />
              <p className="usage-line">{t.discover.remaining}: <bdi>{left} / {limit}</bdi></p>
              {left === 0 && <p className="field-hint">{w.noneLeft}</p>}
            </>
          )}
        </div>

        <ErrorNote error={error} t={t} />
        <div className="wiz-nav">
          {step > 0
            ? <button type="button" className="button button-secondary" onClick={() => go(step - 1)}><Icon name="arrowBack" className="directional-icon" />{w.back}</button>
            : <span />}
          <button className="button button-primary wiz-next" disabled={last && left === 0}>
            {last ? <><Icon name="sparkle" weight="fill" />{t.discover.saveAndGenerate}</> : <>{w.next}<Icon name="arrow" className="directional-icon" /></>}
          </button>
        </div>
      </form>
    </div>
  );
}

function Choice({ label, icon, value, onChange, notSure, options, error }: {
  label: string; icon: IconName; value: string | null; onChange: (v: string | null) => void; notSure: string; options: [string, string][]; error?: boolean;
}) {
  return (
    <fieldset className={"wiz-choice" + (error ? " field-error" : "")}>
      <legend><Icon name={icon} />{label}</legend>
      <div className="wiz-pills">
        {[...options, ["", notSure] as [string, string]].map(([v, text]) => {
          const checked = (value ?? "") === v;
          return (
            <label key={v || "none"} className={"wiz-pill" + (v === "" ? " is-unsure" : "")}>
              <input type="radio" name={label} checked={checked} onChange={() => onChange(v === "" ? null : v)} />
              <span>{text}</span>
            </label>
          );
        })}
      </div>
    </fieldset>
  );
}

function Review({ t, locale, a, onEdit }: { t: AppDictionary; locale: Locale; a: Answers; onEdit: (step: number) => void }) {
  const w = t.discover.wizard;
  const c = countries.find((x) => x.code === a.country);
  const rows: [string, string, number][] = [
    [w.steps.market, c ? (locale === "ar" ? c.ar : c.en) : a.country, 0],
    [w.steps.skills, a.skills.length ? a.skills.map((s) => t.discover.skillNames[s]).join(locale === "ar" ? "، " : ", ") : w.noneSelected, 1],
    [t.discover.budget, a.budget ? t.discover.budgets[a.budget] : t.discover.notSure, 2],
    [w.timeTitle, a.hours ? (w.hoursOptions[String(a.hours)] ?? String(a.hours)) : t.discover.notSure, 2],
    [t.discover.goal, a.goal ? t.discover.goals[a.goal] : t.discover.notSure, 2],
  ];
  return (
    <div className="wiz-review">
      <p className="wiz-review-title">{w.review}</p>
      <dl>
        {rows.map(([k, v, s]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
            <button type="button" className="text-button" onClick={() => onEdit(s)} aria-label={`${w.edit}: ${k}`}><Icon name="edit" /></button>
          </div>
        ))}
      </dl>
    </div>
  );
}

// ---------- results ----------

function Results({ t, locale, batches, left, error, onMore, onEdit }: {
  t: AppDictionary; locale: Locale; batches: IdeaBatch[]; left: number; error: ApiError | null; onMore: () => void; onEdit: () => void;
}) {
  const w = t.discover.wizard;
  const wb = t.discover.wb;
  const withResults = batches.filter((b) => b.result);
  const [latest, ...earlier] = withResults;
  return (
    <div className="res">
      <header className="res-top">
        <div className="res-title">
          <h1>{w.resultsTitle}</h1>
          <p>{wb.honest}{latest && <> · <bdi>{formatDate(latest.created_at, locale, true)}</bdi></>}</p>
        </div>
        <div className="res-actions">
          <button type="button" className="button button-secondary" onClick={onEdit}>{w.edit}</button>
          <button type="button" className="button button-primary" onClick={onMore} disabled={left === 0}>{t.discover.regenerate}</button>
          <span className="res-left">{fill(wb.left, { n: left })}</span>
        </div>
      </header>
      <ErrorNote error={error} t={t} />
      {latest && <IdeaRows batch={latest} t={t} locale={locale} />}
      {earlier.length > 0 && (
        <details className="earlier">
          <summary>{t.discover.previous} (<bdi>{earlier.length}</bdi>)</summary>
          {earlier.map((b) => (
            <div key={b.id} className="res-earlier">
              <p className="res-date"><bdi>{formatDate(b.created_at, locale, true)}</bdi></p>
              <IdeaRows batch={b} t={t} locale={locale} />
            </div>
          ))}
        </details>
      )}
      <p className="res-own"><Link className="text-link" href={`/${locale}/app/projects/new`}>{t.start.own}</Link></p>
    </div>
  );
}

// Each starting point is one row that opens its workbench.
function IdeaRows({ batch, t, locale }: { batch: IdeaBatch; t: AppDictionary; locale: Locale }) {
  const wb = t.discover.wb;
  const ar = locale === "ar";
  return (
    <ol className="idea-rows">
      {batch.result!.starters.map((s, i) => (
        <li key={i} style={{ "--i": i } as React.CSSProperties}>
          <Link className="idea-row" href={`/${locale}/app/discover/idea?batch=${batch.id}&i=${i}`}>
            <span className="idea-n" aria-hidden="true"><bdi>{String(i + 1).padStart(2, "0")}</bdi></span>
            <span className="idea-body">
              <span className="idea-title">{ar ? s.title_ar : s.title_en}</span>
              <span className="idea-problem">{ar ? s.problem_ar : s.problem_en}</span>
              <span className="idea-meta">
                <span><em>{wb.forWho}</em>{ar ? s.buyer_ar : s.buyer_en}</span>
                <span><em>{wb.success}</em>{ar ? s.success_threshold_ar : s.success_threshold_en}</span>
              </span>
            </span>
            <span className="idea-open">{wb.open}<Icon name="arrow" className="directional-icon" /></span>
          </Link>
        </li>
      ))}
    </ol>
  );
}
