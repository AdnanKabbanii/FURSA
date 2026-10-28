"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { api, type ApiError, type ContextFact, type IdeaBatch, type Project } from "@/lib/client-api";
import { modelName } from "@/lib/models";
import { Icon } from "@/components/icon";
import { formatDate, useMe } from "./app-shell";
import { ErrorNote } from "./form";
import { ModelMark } from "./model-mark";
import { SourceMark } from "./source-mark";
import "./idea-workbench.css";

const fill = (s: string, vars: Record<string, string | number>) => s.replace(/\{(\w+)\}/g, (_, k) => String(vars[k] ?? ""));
const countryNames: Record<string, [string, string]> = { LB: ["Lebanon", "لبنان"], SA: ["Saudi Arabia", "السعودية"], AE: ["the UAE", "الإمارات"] };
const providerOf = (key: string) => (key.startsWith("claude") ? "anthropic" : "openai");

// Units come from the indicator registry; show them the way people read them.
function factValue(f: ContextFact) {
  if (f.unit === "percent") return `${f.value}%`;
  if (f.unit === "usd") return `US$${f.value}`;
  if (f.unit === "per_100_people") return `${f.value} / 100`;
  return f.value;
}

// One starting point with everything a founder needs to act on it: the plan,
// a two-week test, a first message, and the references behind it (market
// figures with their sources, and which AI wrote and checked it).
export function IdeaWorkbench() {
  const { locale, reload } = useMe();
  const t = getAppDictionary(locale);
  const w = t.discover.wb;
  const ar = locale === "ar";
  const params = useSearchParams();
  const router = useRouter();
  const batchId = params.get("batch") ?? "";
  const index = Number(params.get("i") ?? "0");
  const [batch, setBatch] = useState<IdeaBatch | null | undefined>(undefined);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    let alive = true;
    api<IdeaBatch>(`/idea-starters/${batchId}`).then((r) => alive && setBatch(r.ok ? r.data : null));
    return () => { alive = false; };
  }, [batchId]);

  if (batch === undefined) return <p className="loading-state">{t.app.loading}</p>;
  const result = batch?.result;
  const s = result?.starters[index];
  if (!batch || !result || !s) {
    return (
      <div className="wb-missing">
        <p>{w.notFound}</p>
        <Link className="text-link" href={`/${locale}/app/discover`}>{w.back}</Link>
      </div>
    );
  }

  const pick = (a?: string, e?: string) => (ar ? a : e) ?? "";
  const list = (a?: string[], e?: string[]) => (ar ? a : e) ?? [];
  const facts = new Map(result.facts.map((f) => [f.id, f]));
  const cited = s.context_fact_ids.map((id) => facts.get(id)).filter((f): f is ContextFact => !!f);
  const steps = list(s.steps_ar, s.steps_en);
  const channels = list(s.channels_ar, s.channels_en);
  const alternatives = list(s.alternatives_ar, s.alternatives_en);
  const message = pick(s.first_message_ar, s.first_message_en);
  const review = result.reviews?.[index];
  const engine = result.engine;
  const country = countryNames[batch.profile.country_code]?.[ar ? 1 : 0] ?? batch.profile.country_code;
  const total = result.starters.length;
  const sources = [...new Map(cited.map((f) => [f.source_id, f.source_name])).entries()];

  async function adopt() {
    setBusy(true);
    setError(null);
    const res = await api<Project & { experiment_id: string | null }>(`/idea-starters/${batchId}/adopt`, { method: "POST", body: { index, locale } });
    setBusy(false);
    if (!res.ok) return setError(res.error);
    await reload();
    // Adopting starts the two-week test; open its tracker.
    router.push(res.data.experiment_id ? `/${locale}/app/test?id=${res.data.experiment_id}` : `/${locale}/app/project?id=${res.data.id}`);
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(message);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1800);
    } catch {
      // Clipboard can be blocked; the text stays selectable.
    }
  }

  return (
    <article className="wb">
      <nav className="wb-nav" aria-label={w.back}>
        <Link href={`/${locale}/app/discover`} className="wb-back"><Icon name="arrowBack" className="directional-icon" />{w.back}</Link>
        {total > 1 && (
          <ol className="wb-switch">
            {result.starters.map((_, i) => (
              <li key={i}>
                <Link href={`/${locale}/app/discover/idea?batch=${batchId}&i=${i}`} aria-current={i === index ? "page" : undefined}
                  aria-label={fill(w.ideaOf, { n: i + 1, total })}><bdi>{i + 1}</bdi></Link>
              </li>
            ))}
          </ol>
        )}
      </nav>

      <header className="wb-head">
        <p className="wb-kicker">{fill(w.ideaOf, { n: index + 1, total })} · <bdi>{formatDate(batch.created_at, locale)}</bdi></p>
        <h1>{pick(s.title_ar, s.title_en)}</h1>
        <p className="wb-lead">{pick(s.problem_ar, s.problem_en)}</p>
        <dl className="wb-brief">
          <div><dt>{w.forWho}</dt><dd>{pick(s.buyer_ar, s.buyer_en)}</dd></div>
          <div><dt>{w.whyYou}</dt><dd>{pick(s.fit_ar, s.fit_en)}</dd></div>
        </dl>
        <div className="wb-actions">
          <button type="button" className="button button-primary" onClick={adopt} disabled={busy}>
            {busy ? t.auth.working : <><Icon name="rocket" />{w.startTest}</>}
          </button>
        </div>
        <ErrorNote error={error} t={t} />
      </header>

      <div className="wb-grid">
        <div className="wb-main">
          <section className="wb-section" aria-labelledby="wb-test">
            <h2 id="wb-test">{w.test}</h2>
            {steps.length > 0 ? (
              <ol className="wb-steps">{steps.map((step, i) => <li key={i}><span className="wb-step-n" aria-hidden="true"><bdi>{i + 1}</bdi></span><span>{step}</span></li>)}</ol>
            ) : <p>{pick(s.first_test_ar, s.first_test_en)}</p>}
            <p className="wb-success"><span>{w.successMeans}</span>{pick(s.success_threshold_ar, s.success_threshold_en)}</p>
          </section>

          {message && (
            <section className="wb-section" aria-labelledby="wb-msg">
              <div className="wb-section-head">
                <h2 id="wb-msg">{w.message}</h2>
                <button type="button" className="wb-copy" onClick={copy}><Icon name={copied ? "check" : "document"} />{copied ? w.copied : w.copy}</button>
              </div>
              <blockquote className="wb-message">{message}</blockquote>
            </section>
          )}

          {(channels.length > 0 || alternatives.length > 0) && (
            <div className="wb-pair">
              {channels.length > 0 && (
                <section className="wb-section" aria-labelledby="wb-ch">
                  <h2 id="wb-ch">{w.channels}</h2>
                  <ul className="wb-list">{channels.map((c, i) => <li key={i}>{c}</li>)}</ul>
                </section>
              )}
              {alternatives.length > 0 && (
                <section className="wb-section" aria-labelledby="wb-alt">
                  <h2 id="wb-alt">{w.today}</h2>
                  <ul className="wb-list">{alternatives.map((c, i) => <li key={i}>{c}</li>)}</ul>
                </section>
              )}
            </div>
          )}

          <section className="wb-section" aria-labelledby="wb-risk">
            <h2 id="wb-risk">{w.risk}</h2>
            <p className="wb-risk">{pick(s.riskiest_assumption_ar, s.riskiest_assumption_en)}</p>
            <h3>{w.unknowns}</h3>
            <ul className="wb-list">{list(s.unknowns_ar, s.unknowns_en).map((u, i) => <li key={i}>{u}</li>)}</ul>
          </section>

          {steps.length === 0 && <p className="wb-older">{w.older}</p>}
        </div>

        <aside className="wb-side">
          <section className="wb-card" aria-labelledby="wb-ref">
            <h2 id="wb-ref">{w.references}</h2>
            <h3>{w.figures}</h3>
            {cited.length ? (
              <ul className="wb-figures">
                {cited.map((f) => (
                  <li key={f.id}>
                    <span className="wb-fig-icon"><SourceMark id={f.source_id} /></span>
                    <span className="wb-fig-text">
                      <span className="wb-fig-label">{ar ? f.label_ar : f.label_en}</span>
                      <span className="wb-fig-value"><bdi>{factValue(f)}</bdi></span>
                      <span className="wb-fig-meta"><bdi>{f.period}</bdi> · <span dir="ltr">{f.source_name}</span></span>
                    </span>
                  </li>
                ))}
              </ul>
            ) : <p className="wb-muted">{w.noFigures}</p>}
            <p className="wb-muted">{fill(w.basedOn, { n: result.facts.length, country })}</p>
            {sources.length > 0 || result.facts.length > 0 ? <Link className="text-link" href={`/${locale}/sources`}>{w.sourcesLink}</Link> : null}
          </section>

          <section className="wb-card" aria-labelledby="wb-ai">
            <h2 id="wb-ai">{w.ai}</h2>
            <dl className="wb-ai">
              {engine?.writer && (
                <div><dt>{w.writtenBy}</dt><dd><ModelMark provider={providerOf(engine.writer)} />{modelName(engine.writer)}</dd></div>
              )}
              {(review?.model || engine?.checker) && (
                <div><dt>{w.checkedBy}</dt><dd><ModelMark provider={providerOf(review?.model || engine!.checker)} />{modelName(review?.model || engine!.checker)}</dd></div>
              )}
              {review?.reason && <div className="wb-ai-note"><dt>{w.checkNote}</dt><dd dir="ltr" lang="en">{review.reason}</dd></div>}
              <div><dt>{w.generated}</dt><dd><bdi>{formatDate(batch.created_at, locale, true)}</bdi></dd></div>
              {engine?.prompt_version && <div><dt>{w.promptVersion}</dt><dd><code dir="ltr">{engine.prompt_version}</code></dd></div>}
            </dl>
            <p className="wb-status">{w.notValidated}</p>
          </section>
        </aside>
      </div>
    </article>
  );
}
