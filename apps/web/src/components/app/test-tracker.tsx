"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { getAppDictionary, type AppDictionary } from "@/i18n/app-dictionary";
import type { Locale } from "@/i18n/config";
import { api, type ApiError, type Assumption, type ContactStage, type Experiment, type TestContact, type TestView } from "@/lib/client-api";
import { Icon } from "@/components/icon";
import { formatDate, useMe } from "./app-shell";
import { DictationButton } from "./dictation";
import { ErrorNote } from "./form";
import "./test-tracker.css";

const fill = (s: string, vars: Record<string, string | number>) => s.replace(/\{(\w+)\}/g, (_, k) => String(vars[k] ?? ""));
const stageOrder: ContactStage[] = ["contacted", "replied", "interested", "paid", "declined"];
const ackKey = "fursa-notes-ack";

// Progress against the target the founder set before starting.
function progress(v: TestView) {
  const x = v.experiment;
  const k = x.target_successes ?? 0;
  const n = x.target_contacts ?? 0;
  const contacted = v.contacts.length;
  const paid = v.stages.paid ?? 0;
  const open = v.contacts.filter((c) => c.stage !== "paid" && c.stage !== "declined").length;
  const daysLeft = Math.max(1, v.days - v.day + 1);
  const needPerDay = n > contacted ? Math.ceil((n - contacted) / daysLeft) : 0;
  const reached = k > 0 && paid >= k;
  // Paid so far, plus everyone still open, plus people not yet contacted.
  const outOfReach = k > 0 && paid + open + Math.max(0, n - contacted) < k;
  // Pace counts finished days only, so day 1 is never "behind".
  const expected = Math.floor((n * Math.max(0, v.day - 1)) / v.days);
  return { k, n, contacted, paid, needPerDay, reached, outOfReach, onPace: n === 0 || contacted >= expected };
}

export function TestTracker() {
  const { locale, reload } = useMe();
  const t = getAppDictionary(locale);
  const id = useSearchParams().get("id") ?? "";
  const [view, setView] = useState<TestView | null | undefined>(undefined);
  const [deciding, setDeciding] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [next, setNext] = useState<{ assumption: Assumption | null } | null>(null);

  const load = useCallback(async () => {
    const r = await api<TestView>(`/tests/${id}`);
    setView(r.ok ? r.data : null);
  }, [id]);

  useEffect(() => {
    let alive = true;
    api<TestView>(`/tests/${id}`).then((r) => alive && setView(r.ok ? r.data : null));
    return () => { alive = false; };
  }, [id]);

  if (view === undefined) return <p className="loading-state">{t.app.loading}</p>;
  if (!view) {
    return <div className="tt-missing"><p>{t.test.notFound}</p><Link className="text-link" href={`/${locale}/app`}>{t.test.backToday}</Link></div>;
  }
  const T = t.test;
  const x = view.experiment;
  const running = x.status === "running";
  const p = progress(view);

  // Every action reloads the whole view: it is one small request and keeps
  // counts, pace and the scoreboard consistent.
  async function act(path: string, method: "POST" | "PATCH" | "PUT" | "DELETE", body?: unknown) {
    setError(null);
    const r = await api(path, { method, body });
    if (!r.ok) {
      setError(r.error);
      return false;
    }
    await load();
    return true;
  }

  return (
    <article className="tt">
      <nav className="tt-nav">
        <Link href={`/${locale}/app`} className="tt-back"><Icon name="arrowBack" className="directional-icon" />{t.today.title}</Link>
        <Link href={`/${locale}/app/project?id=${view.project.id}`} className="tt-back">{T.openProject}</Link>
      </nav>

      <header className="tt-head">
        <p className="tt-kicker">{T.kicker} · {running ? fill(T.day, { n: Math.min(view.day, view.days), total: view.days }) : T.completed}</p>
        <h1 dir="auto">{view.project.title}</h1>
        <div className="tt-test">
          <p><span>{T.testing}</span><bdi dir="auto">{view.assumption ?? x.hypothesis}</bdi></p>
          <p><span>{T.target}</span><bdi dir="auto">{x.success_threshold}</bdi></p>
        </div>
        {running && <DayBar day={view.day} days={view.days} />}
        <div className="tt-meters">
          {p.k > 0 && <Meter label={fill(T.paidOf, { paid: p.paid, k: p.k })} value={p.paid} max={p.k} strong />}
          {p.n > 0 && <Meter label={fill(T.contactedOf, { c: p.contacted, n: p.n })} value={p.contacted} max={p.n} />}
        </div>
        {running && (
          <p className="tt-status" data-tone={p.reached ? "good" : p.outOfReach ? "warn" : p.onPace ? "ok" : "warn"}>
            {p.reached ? T.reached : p.outOfReach ? T.outOfReach : p.n > 0 && p.contacted >= p.n ? T.paceDone : p.onPace ? T.paceOn : fill(T.paceBehind, { n: p.needPerDay, total: p.n })}
          </p>
        )}
        {running && (
          <div className="tt-head-actions">
            <button type="button" className="button button-primary" onClick={() => setDeciding(true)}>{T.decideNow}</button>
            {x.ends_on && (
              <button type="button" className="button button-secondary" onClick={() => downloadIcs(x, view.project.title, T, locale)}>
                <Icon name="clock" />{T.calendar}
              </button>
            )}
            {x.ends_on && <span className="tt-ends">{fill(T.ends, { date: formatDate(x.ends_on, locale) })}</span>}
          </div>
        )}
        <ErrorNote error={error} t={t} />
      </header>

      {view.decision && !next && (
        <p className="tt-decided">{fill(T.decided, { date: formatDate(view.decision.decided_at, locale), decision: T.options[view.decision.decision]?.t ?? view.decision.decision })} — <bdi dir="auto">{view.decision.rationale}</bdi></p>
      )}

      {deciding && running && (
        <Decide view={view} p={p} t={t} onCancel={() => setDeciding(false)} onDone={async (res) => {
          setDeciding(false);
          setNext({ assumption: res.next_assumption });
          await load();
          void reload();
        }} />
      )}
      {next && view.decision && <Next view={view} decision={view.decision.decision} assumption={next.assumption} t={t} locale={locale} />}

      <div className="tt-grid">
        <div className="tt-main">
          <Scoreboard view={view} running={running} t={t} act={act} />
          <Notes view={view} running={running} t={t} locale={locale} act={act} />
        </div>
        <aside className="tt-side">
          {x.steps && x.steps.length > 0 && (
            <section className="tt-card" aria-labelledby="tt-steps">
              <h2 id="tt-steps">{T.steps}</h2>
              <ol className="tt-steps">
                {x.steps.map((s, i) => (
                  <li key={i}>
                    <label>
                      <input type="checkbox" checked={s.done} disabled={!running}
                        onChange={(e) => void act(`/tests/${id}/steps/${i}`, "PUT", { done: e.target.checked })} />
                      <span dir="auto">{s.text}</span>
                    </label>
                  </li>
                ))}
              </ol>
            </section>
          )}
          {x.first_message && <MessageCard text={x.first_message} t={t} />}
        </aside>
      </div>
    </article>
  );
}

function DayBar({ day, days }: { day: number; days: number }) {
  return (
    <ol className="tt-days" aria-hidden="true">
      {Array.from({ length: days }, (_, i) => <li key={i} data-state={i + 1 < day ? "past" : i + 1 === day ? "today" : "future"} />)}
    </ol>
  );
}

function Meter({ label, value, max, strong }: { label: string; value: number; max: number; strong?: boolean }) {
  return (
    <div className={"tt-meter" + (strong ? " is-strong" : "")}>
      <span className="tt-meter-label">{label}</span>
      <span className="tt-meter-bar" role="progressbar" aria-valuemin={0} aria-valuemax={max} aria-valuenow={Math.min(value, max)} aria-label={label}>
        <span style={{ inlineSize: `${Math.min(100, (value / Math.max(1, max)) * 100)}%` }} />
      </span>
    </div>
  );
}

type Act = (path: string, method: "POST" | "PATCH" | "PUT" | "DELETE", body?: unknown) => Promise<boolean>;

function Scoreboard({ view, running, t, act }: { view: TestView; running: boolean; t: AppDictionary; act: Act }) {
  const T = t.test;
  const [label, setLabel] = useState("");
  const [channel, setChannel] = useState("");
  const id = view.experiment.id;

  async function add(e: FormEvent) {
    e.preventDefault();
    if (!label.trim()) return;
    if (await act(`/tests/${id}/contacts`, "POST", { label, channel: channel || null })) {
      setLabel("");
    }
  }

  const counts = stageOrder.map((s) => ({ s, n: view.stages[s] ?? 0 }));
  return (
    <section className="tt-section" aria-labelledby="tt-board">
      <div className="tt-section-head">
        <h2 id="tt-board">{T.scoreboard}</h2>
        <ul className="tt-counts">{counts.map(({ s, n }) => <li key={s} data-stage={s}><bdi>{n}</bdi> {T.stages[s]}</li>)}</ul>
      </div>
      {running && (
        <form className="tt-add" onSubmit={add}>
          <input className="input" value={label} onChange={(e) => setLabel(e.target.value)} placeholder={T.labelPh} maxLength={80} aria-label={T.labelPh} />
          <input className="input" value={channel} onChange={(e) => setChannel(e.target.value)} placeholder={T.channelPh} maxLength={60} aria-label={T.channelPh} />
          <button className="button button-primary" disabled={!label.trim()}>{T.addPerson}</button>
        </form>
      )}
      {running && <p className="tt-hint">{T.privacy}</p>}
      {view.contacts.length === 0 ? <p className="tt-empty">{T.noContacts}</p> : (
        <ul className="tt-people">
          {view.contacts.map((c) => <Person key={c.id} c={c} running={running} t={t} act={act} testId={id} />)}
        </ul>
      )}
    </section>
  );
}

function Person({ c, running, t, act, testId }: { c: TestContact; running: boolean; t: AppDictionary; act: Act; testId: string }) {
  const T = t.test;
  return (
    <li className="tt-person" data-stage={c.stage}>
      <div className="tt-person-id">
        <strong dir="auto">{c.label}</strong>
        {c.channel && <small>{c.channel}</small>}
        {c.notes > 0 && <small><Icon name="document" /><bdi>{c.notes}</bdi></small>}
      </div>
      <div className="tt-stages" role="radiogroup" aria-label={c.label}>
        {stageOrder.map((s) => (
          <button key={s} type="button" role="radio" aria-checked={c.stage === s} data-stage={s} disabled={!running}
            onClick={() => c.stage !== s && void act(`/tests/${testId}/contacts/${c.id}`, "PATCH", { stage: s })}>
            {T.stages[s]}
          </button>
        ))}
      </div>
      {running && (
        <button type="button" className="tt-remove" aria-label={`${T.remove}: ${c.label}`} onClick={() => void act(`/tests/${testId}/contacts/${c.id}`, "DELETE")}>
          {T.remove}
        </button>
      )}
    </li>
  );
}

function Notes({ view, running, t, locale, act }: { view: TestView; running: boolean; t: AppDictionary; locale: Locale; act: Act }) {
  const T = t.test;
  const [text, setText] = useState("");
  const [contact, setContact] = useState("");
  const [ack, setAck] = useState(() => {
    try { return typeof window !== "undefined" && window.localStorage.getItem(ackKey) === "1"; } catch { return false; }
  });
  const labels = new Map(view.contacts.map((c) => [c.id, c.label]));

  async function save(e: FormEvent) {
    e.preventDefault();
    if (!text.trim() || !ack) return;
    if (await act(`/tests/${view.experiment.id}/notes`, "POST", { summary: text, contact_id: contact || null, rights_ack: true })) {
      setText("");
      try { window.localStorage.setItem(ackKey, "1"); } catch { /* storage may be blocked */ }
    }
  }

  return (
    <section className="tt-section" aria-labelledby="tt-notes">
      <h2 id="tt-notes">{T.notes}</h2>
      {running && (
        <form className="tt-note-form" onSubmit={save}>
          <div className="tt-note-head">
            <label className="visually-hidden" htmlFor="tt-note">{T.notes}</label>
            <select className="input" value={contact} onChange={(e) => setContact(e.target.value)} aria-label={T.noteFor}>
              <option value="">{T.noteFor}: {T.noteNobody}</option>
              {view.contacts.map((c) => <option key={c.id} value={c.id}>{T.noteFor}: {c.label}</option>)}
            </select>
            <DictationButton targetId="tt-note" />
          </div>
          <textarea id="tt-note" className="input tt-note" rows={3} value={text} onChange={(e) => setText(e.target.value)} placeholder={T.notePh} maxLength={10000} />
          <div className="tt-note-actions">
            <label className="tt-ack"><input type="checkbox" checked={ack} onChange={(e) => setAck(e.target.checked)} />{T.rightsAck}</label>
            <button className="button button-primary" disabled={!text.trim() || !ack}>{T.saveNote}</button>
          </div>
        </form>
      )}
      {view.notes.length === 0 ? <p className="tt-empty">{T.noNotes}</p> : (
        <ul className="tt-note-list">
          {view.notes.map((n) => (
            <li key={n.id}>
              <p dir="auto">{n.summary}</p>
              <small><bdi>{formatDate(n.created_at, locale, true)}</bdi>{n.contact_id && labels.get(n.contact_id) ? <> · {labels.get(n.contact_id)}</> : null}</small>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

function MessageCard({ text, t }: { text: string; t: AppDictionary }) {
  const [copied, setCopied] = useState(false);
  return (
    <section className="tt-card" aria-labelledby="tt-msg">
      <div className="tt-section-head">
        <h2 id="tt-msg">{t.test.message}</h2>
        <button type="button" className="tt-copy" onClick={async () => {
          try { await navigator.clipboard.writeText(text); setCopied(true); window.setTimeout(() => setCopied(false), 1600); } catch { /* blocked */ }
        }}><Icon name={copied ? "check" : "document"} />{copied ? t.test.copied : t.test.copy}</button>
      </div>
      <blockquote className="tt-message" dir="auto">{text}</blockquote>
    </section>
  );
}

// ---------- decision ----------

type DecideRes = { decision: { decision: string }; next_assumption: Assumption | null };

function Decide({ view, p, t, onCancel, onDone }: {
  view: TestView; p: ReturnType<typeof progress>; t: AppDictionary; onCancel: () => void; onDone: (r: DecideRes) => void;
}) {
  const T = t.test;
  const suggested = p.reached ? "proceed" : p.outOfReach ? "stop" : p.contacted < Math.max(3, Math.ceil(p.n / 2)) ? "investigate" : "revise";
  const [choice, setChoice] = useState<string>(suggested);
  const [why, setWhy] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    const r = await api<DecideRes>(`/tests/${view.experiment.id}/decide`, { method: "POST", body: { decision: choice, rationale: why } });
    setBusy(false);
    if (!r.ok) return setError(r.error);
    onDone(r.data);
  }

  return (
    <section className="tt-decide" aria-labelledby="tt-decide">
      <h2 id="tt-decide">{T.decideTitle}</h2>
      <p className="tt-decide-lead">{T.decideLead}</p>
      <p className="tt-result">{fill(T.resultLine, { paid: p.paid, contacted: p.contacted, target: view.experiment.success_threshold })}</p>
      <form onSubmit={submit} className="tt-decide-form">
        <fieldset>
          <legend>{T.choose}</legend>
          <div className="tt-options">
            {(["proceed", "revise", "stop", "investigate"] as const).map((k) => (
              <label key={k} className="tt-option" data-kind={k}>
                <input type="radio" name="decision" checked={choice === k} onChange={() => setChoice(k)} />
                <strong>{T.options[k].t}</strong>
                <span>{T.options[k].d}</span>
                {k === suggested && <em>{T.suggested}</em>}
              </label>
            ))}
          </div>
        </fieldset>
        <label className="tt-why">
          <span>{T.why}</span>
          <textarea id="tt-why" className="input" rows={3} value={why} onChange={(e) => setWhy(e.target.value)} placeholder={T.whyPh} maxLength={5000} required />
        </label>
        <ErrorNote error={error} t={t} />
        <div className="tt-decide-actions">
          <button type="button" className="button button-secondary" onClick={onCancel}>{t.cc.back}</button>
          <button className="button button-primary" disabled={busy || why.trim().length < 3}>{busy ? t.auth.working : T.record}</button>
        </div>
      </form>
    </section>
  );
}

function Next({ view, decision, assumption, t, locale }: { view: TestView; decision: string; assumption: Assumption | null; t: AppDictionary; locale: Locale }) {
  const T = t.test;
  const router = useRouter();
  const [method, setMethod] = useState("");
  const [threshold, setThreshold] = useState("");
  const [steps, setSteps] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const proceed = decision === "proceed";

  async function start(e: FormEvent) {
    e.preventDefault();
    if (!assumption) return;
    setBusy(true);
    const r = await api<Experiment>(`/projects/${view.project.id}/tests`, {
      method: "POST",
      body: { hypothesis: assumption.statement, method, success_threshold: threshold, assumption_id: assumption.id, steps: steps.split("\n").map((s) => s.trim()).filter(Boolean) },
    });
    setBusy(false);
    if (!r.ok) return setError(r.error);
    router.push(`/${locale}/app/test?id=${r.data.id}`);
  }

  return (
    <section className="tt-next" aria-labelledby="tt-next">
      <h2 id="tt-next">{T.nextTitle}</h2>
      {proceed && assumption && (
        <form className="tt-next-form" onSubmit={start}>
          <p className="tt-next-belief"><span>{T.nextBelief}</span><bdi dir="auto">{assumption.statement}</bdi></p>
          <label><span>{T.method}</span><input className="input" value={method} onChange={(e) => setMethod(e.target.value)} placeholder={T.methodPh} maxLength={500} required /></label>
          <label><span>{T.threshold}</span><input className="input" value={threshold} onChange={(e) => setThreshold(e.target.value)} placeholder={T.thresholdPh} maxLength={500} required /></label>
          <label><span>{T.stepsLabel}</span><textarea className="input" rows={3} value={steps} onChange={(e) => setSteps(e.target.value)} /></label>
          <ErrorNote error={error} t={t} />
          <button className="button button-primary" disabled={busy || method.trim().length < 2 || threshold.trim().length < 2}>{busy ? t.auth.working : T.startNext}</button>
        </form>
      )}
      {proceed && !assumption && <p>{T.nextNone}</p>}
      <div className="tt-next-links">
        {!proceed && <Link className="button button-primary" href={`/${locale}/app/discover`}>{T.newIdeas}</Link>}
        <Link className="button button-secondary" href={`/${locale}/app/project?id=${view.project.id}`}>{T.openProject}</Link>
        <Link className="text-link" href={`/${locale}/app`}>{T.backToday}</Link>
      </div>
    </section>
  );
}

// A calendar file for decision day: no account or provider needed.
function downloadIcs(x: Experiment, title: string, T: AppDictionary["test"], locale: Locale) {
  if (!x.ends_on) return;
  const day = x.ends_on.replaceAll("-", "");
  const next = new Date(x.ends_on + "T00:00:00Z");
  next.setUTCDate(next.getUTCDate() + 1);
  const end = next.toISOString().slice(0, 10).replaceAll("-", "");
  const url = `${window.location.origin}/${locale}/app/test?id=${x.id}`;
  const esc = (s: string) => s.replace(/[\\,;]/g, (m) => "\\" + m).replace(/\n/g, "\\n");
  const ics = [
    "BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//FURSA//Test//EN", "BEGIN:VEVENT",
    `UID:${x.id}@fursa`, `DTSTAMP:${new Date().toISOString().replace(/[-:]/g, "").slice(0, 15)}Z`,
    `DTSTART;VALUE=DATE:${day}`, `DTEND;VALUE=DATE:${end}`,
    `SUMMARY:${esc(fill(T.calendarTitle, { title }))}`, `DESCRIPTION:${esc(x.success_threshold + "\n" + url)}`, `URL:${url}`,
    "END:VEVENT", "END:VCALENDAR",
  ].join("\r\n");
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([ics], { type: "text/calendar" }));
  a.download = "fursa-decision-day.ics";
  a.click();
  URL.revokeObjectURL(a.href);
}
