"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { api, newIdempotencyKey, type ApiError, type AssessmentSummary, type Job } from "@/lib/client-api";
import { formatDate, useMe } from "./app-shell";
import { ErrorNote } from "./form";
import { Icon, type IconName } from "@/components/icon";

type Claim = { text_ar: string; class: string; evidence_ids: string[] };
type Result = {
  status: string;
  evidence_status?: string;
  assessment_ar?: { summary_ar: string; claims: Claim[]; contradictions_ar: string[]; unknowns_ar: string[]; next_experiment: { success_threshold_ar: string; rationale_ar: string } };
  assessment_en?: { summary_en: string; claims_en: string[]; contradictions_en: string[]; unknowns_en: string[]; success_threshold_en: string; rationale_en: string };
  removed_claims?: unknown[];
};

// inputs lists what the assessment will read (step name and record count),
// shown so the founder sees the run is only as good as the steps before it.
export function AssessmentPanel({ projectId, readOnly, inputs }: { projectId: string; readOnly: boolean; inputs?: { icon: IconName; label: string; count: number | null }[] }) {
  const { me, locale, reload } = useMe();
  const t = getAppDictionary(locale);
  const [history, setHistory] = useState<AssessmentSummary[] | null>(null);
  const [job, setJob] = useState<Job | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [openId, setOpenId] = useState<string | null>(null);
  // One key per deliberate click: a network retry reuses it, so the server
  // returns the same job instead of using quota again.
  const keyRef = useRef<string | null>(null);

  const loadHistory = useCallback(async () => {
    const r = await api<{ assessments: AssessmentSummary[] }>(`/projects/${projectId}/assessments`);
    if (r.ok) setHistory(r.data.assessments);
  }, [projectId]);
  useEffect(() => {
    let alive = true;
    api<{ assessments: AssessmentSummary[] }>(`/projects/${projectId}/assessments`).then((r) => {
      if (alive && r.ok) setHistory(r.data.assessments);
    });
    return () => { alive = false; };
  }, [projectId]);

  // Poll with backoff while the job is queued or running.
  useEffect(() => {
    if (!job || (job.state !== "queued" && job.state !== "running")) return;
    let delay = 1500;
    let timer: ReturnType<typeof setTimeout>;
    let stopped = false;
    const tick = async () => {
      const r = await api<Job>(`/jobs/${job.id}`);
      if (stopped) return;
      if (r.ok && r.data.state !== job.state) setJob(r.data);
      if (r.ok && (r.data.state === "queued" || r.data.state === "running")) {
        delay = Math.min(delay * 1.4, 8000);
        timer = setTimeout(tick, delay);
      } else {
        await Promise.all([loadHistory(), reload()]);
        if (r.ok && r.data.assessment_id) setOpenId(r.data.assessment_id);
      }
    };
    timer = setTimeout(tick, delay);
    return () => { stopped = true; clearTimeout(timer); };
  }, [job, loadHistory, reload]);

  async function run() {
    keyRef.current ??= newIdempotencyKey();
    setError(null);
    const r = await api<{ job: Job }>(`/projects/${projectId}/assessments`, { method: "POST", idempotencyKey: keyRef.current });
    if (!r.ok) {
      if (r.error.code !== "network") keyRef.current = null;
      return setError(r.error);
    }
    keyRef.current = null;
    setJob(r.data.job);
    await reload();
  }

  async function cancel() {
    if (!job) return;
    const r = await api<Job>(`/jobs/${job.id}/cancel`, { method: "POST" });
    if (r.ok) setJob(r.data);
  }

  const u = me.usage;
  const included = u.assessments_limit > 0;
  const busy = job?.state === "queued" || job?.state === "running";
  return (
    <>
    <header className="ps-head">
      <div className="ps-intro">
        <p className="ps-kicker">{t.project.finalCheck}</p>
        <h2 className="ps-title"><span className="pv-card-icon"><Icon name="sparkle" /></span>{t.assessment.title}</h2>
        <p className="ps-lead">{t.assessment.lead}</p>
      </div>
      {inputs && (
        <div className="ps-checks">
          <p className="ps-checks-title">{t.project.usesSteps}</p>
          <ul className="ps-inputs">
            {inputs.map((x) => (
              <li key={x.label}><Icon name={x.icon} /><span className="ps-check-label">{x.label}</span><bdi className="ps-check-progress">{x.count ?? "–"}</bdi></li>
            ))}
          </ul>
        </div>
      )}
    </header>
    <div className="ps-grid">
      <section className="ps-list">
        {openId && <AssessmentResult id={openId} />}
        <h3 className="ps-form-title">{t.assessment.history}</h3>
        {history === null ? <p className="loading-state">{t.app.loading}</p> : history.length === 0 ? (
          <div className="ps-empty"><span className="ps-empty-icon"><Icon name="sparkle" /></span><p>{t.assessment.none}</p></div>
        ) : (
          <ul className="item-list">
            {history.map((h) => (
              <li key={h.id} className="item item-row">
                <span className={"badge" + (h.status === "completed" ? " badge-positive" : " badge-caution")}>{h.status === "completed" ? t.assessment.completed : t.assessment.failed.split(".")[0]}</span>
                {h.evidence_status && <span className="item-meta">{t.assessment.evidenceStatus[h.evidence_status]}</span>}
                <span className="item-meta"><bdi>{formatDate(h.created_at, locale, true)}</bdi></span>
                {h.status === "completed" && <button type="button" className="text-button" onClick={() => setOpenId(h.id)}>{t.assessment.open}</button>}
              </li>
            ))}
          </ul>
        )}
      </section>
      <aside className="ps-form form-stack">
        {!included ? (
          <>
            <p>{t.assessment.upgrade}</p>
            <Link className="text-link" href={`/${locale}/pricing`}>{t.app.nav.pricing}</Link>
          </>
        ) : (
          <>
            <p className="field-hint">{t.assessment.scope}</p>
            <p className="usage-line">{t.app.assessments}: <bdi>{u.assessments_committed + u.assessments_reserved} / {u.assessments_limit}</bdi></p>
            {job && (
              <p role="status" className={"job-state job-" + job.state}>
                {job.state === "queued" ? t.assessment.queued : job.state === "running" ? t.assessment.running : job.state === "completed" ? t.assessment.completed : job.state === "failed" ? t.assessment.failed : t.assessment.cancelled}
              </p>
            )}
            <ErrorNote error={error} t={t} />
            {busy
              ? <button type="button" className="button button-secondary" onClick={cancel}>{t.assessment.cancel}</button>
              : <button type="button" className="button button-primary" onClick={run} disabled={readOnly}>{t.assessment.run}</button>}
          </>
        )}
      </aside>
    </div>
    </>
  );
}

function AssessmentResult({ id }: { id: string }) {
  const { locale } = useMe();
  const t = getAppDictionary(locale);
  const [result, setResult] = useState<Result | null>(null);

  useEffect(() => {
    void api<{ result: Result }>(`/assessments/${id}`).then((r) => r.ok && setResult(r.data.result));
  }, [id]);

  if (!result) return <p className="loading-state">{t.app.loading}</p>;
  const ar = result.assessment_ar;
  const en = result.assessment_en;
  if (!ar) return null;
  const isAr = locale === "ar" || !en;
  const summary = isAr ? ar.summary_ar : en!.summary_en;
  const claims = ar.claims.map((c, i) => ({ ...c, text: isAr ? c.text_ar : en!.claims_en[i] ?? c.text_ar }));
  const contradictions = isAr ? ar.contradictions_ar : en!.contradictions_en;
  const unknowns = isAr ? ar.unknowns_ar : en!.unknowns_en;

  return (
    <article className="result" lang={isAr ? "ar" : "en"} dir={isAr ? "rtl" : "ltr"}>
      <div className="item-top">
        <span className="badge badge-caution">{t.assessment.unreviewed}</span>
        {result.evidence_status && <span className="badge">{t.assessment.evidenceStatus[result.evidence_status]}</span>}
      </div>
      <h3>{t.assessment.summary}</h3>
      <p className="prose">{summary}</p>
      {claims.length > 0 && (
        <>
          <h3>{t.assessment.claims}</h3>
          <ul className="claim-list">
            {claims.map((c, i) => (
              <li key={i}><span className="badge">{t.assessment.classes[c.class]}</span> {c.text} {c.evidence_ids.length > 0 && <bdi className="claim-refs" dir="ltr">[{c.evidence_ids.join(", ")}]</bdi>}</li>
            ))}
          </ul>
        </>
      )}
      {contradictions.length > 0 && (<><h3>{t.assessment.contradictions}</h3><ul className="bullet-list">{contradictions.map((x, i) => <li key={i}>{x}</li>)}</ul></>)}
      {unknowns.length > 0 && (<><h3>{t.assessment.unknowns}</h3><ul className="bullet-list">{unknowns.map((x, i) => <li key={i}>{x}</li>)}</ul></>)}
      <h3>{t.assessment.experiment}</h3>
      <p className="prose">{isAr ? ar.next_experiment.success_threshold_ar : en!.success_threshold_en}</p>
      <p className="field-hint">{isAr ? ar.next_experiment.rationale_ar : en!.rationale_en}</p>
      {!!result.removed_claims?.length && <p className="field-hint"><bdi>{result.removed_claims.length}</bdi> {t.assessment.removed}</p>}
    </article>
  );
}
