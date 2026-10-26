"use client";

import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import type { AppDictionary } from "@/i18n/app-dictionary";
import type { Locale } from "@/i18n/config";
import type { IdeaProgress } from "@/lib/client-api";
import { Icon } from "@/components/icon";
import { modelName } from "@/lib/models";
import { IdeaSpark } from "./idea-spark";
import { ModelMark } from "./model-mark";
import { SourceMark } from "./source-mark";
import "./idea-live.css";

const stageOrder = ["reading", "drafting", "checking", "finishing"] as const;
const fill = (s: string, vars: Record<string, string | number>) => s.replace(/\{(\w+)\}/g, (_, k) => String(vars[k] ?? ""));

// Live view of a running idea batch. Everything shown comes from the
// pipeline's real progress: the approved sources and figures it reads, the
// drafts the model wrote, and each draft's check result.
export function IdeaLive({ t, locale, progress, startedAt }: { t: AppDictionary; locale: Locale; progress: IdeaProgress | null; startedAt: string | null }) {
  const w = t.discover.wizard;
  const L = w.live;
  const ar = locale === "ar";
  const stage = progress?.stage ?? "reading";
  const sources = progress?.sources ?? [];
  const drafts = progress?.drafts ?? [];
  const reading = stage === "reading" || stage === "drafting";
  const secs = useElapsed(startedAt);
  const fact = useTicker(progress?.sample_facts.length ?? 0, 1800);
  const sample = progress?.sample_facts[fact];
  const currentStep = stage === "repairing" ? 2 : stageOrder.indexOf(stage as (typeof stageOrder)[number]);

  return (
    <section className="live" aria-labelledby="live-title">
      <header className="live-head">
        <h1 id="live-title">{w.genTitle}</h1>
        <p className="live-stage" role="status" aria-live="polite">
          <span className="live-pulse" aria-hidden="true" />{L.stages[stage]}
          <bdi className="live-secs">{fill(w.seconds, { n: secs })}</bdi>
        </p>
      </header>

      <Stage active={reading ? "in" : "out"} sourceCount={sources.length} draftCount={3}>
        <div className="live-col live-src">
          <p className="live-col-label">{L.sources}</p>
          {sources.map((s, i) => (
            <div key={s.id} className="live-chip" data-src={i} data-on={reading || undefined} style={{ "--i": i } as React.CSSProperties}>
              <span className="live-chip-icon"><SourceMark id={s.id} /></span>
              <span className="live-chip-text">
                <strong>{ar ? s.name_ar : s.name_en}</strong>
                <small><bdi>{fill(L.figures, { n: s.facts })}</bdi></small>
              </span>
            </div>
          ))}
        </div>

        <div className="live-core" data-core>
          <IdeaSpark active size={168} />
          {progress && <p className="live-total">{fill(L.totalFigures, { n: progress.fact_count, country: L.countries[progress.country] ?? progress.country })}</p>}
          {progress?.models?.length ? (
            <ul className="live-models" aria-label={L.models}>
              {progress.models.map((m) => {
                const state = modelState(m.role, stage);
                return (
                  <li key={m.role} className="live-model" data-state={state}>
                    <span className="live-model-icon"><ModelMark provider={m.provider} /></span>
                    <span className="live-model-text">
                      <strong>{modelName(m.key)}</strong>
                      <small>{m.role === "writer" ? L.writer : L.checker} · {state === "working" ? L.working : state === "done" ? L.done : L.waiting}</small>
                    </span>
                  </li>
                );
              })}
            </ul>
          ) : null}
        </div>

        <ol className="live-col live-out">
          <li className="live-col-label" aria-hidden="true">{L.drafts}</li>
          {[0, 1, 2].map((i) => {
            const d = drafts[i];
            return (
              <li key={i} className="live-draft" data-draft={i} data-state={d?.state ?? "pending"}>
                <span className="live-num" aria-hidden="true"><bdi>{i + 1}</bdi></span>
                <span className="live-draft-body">
                  {d ? <Typed key={d.title_en} text={ar ? d.title_ar : d.title_en} /> : <span className="live-skel" aria-label={L.writing}><span /><span /></span>}
                  <span className="live-badge">
                    {!d ? L.writing
                      : d.state === "checking" ? <><span className="live-spin" aria-hidden="true" />{L.checkingBadge}</>
                      : d.state === "passed" ? <><Icon name="checkCircle" weight="fill" />{L.passed}</>
                      : <><Icon name="info" weight="fill" />{L.dropped}</>}
                  </span>
                </span>
              </li>
            );
          })}
        </ol>
      </Stage>

      {sample && (
        <p key={sample.id} className="live-fact">
          <span className="live-fact-kicker">{L.reading}</span>
          <span>{ar ? sample.label_ar : sample.label_en}</span>
          <bdi className="live-fact-value">{sample.value}{sample.unit === "%" ? "%" : ""}</bdi>
          <span className="live-fact-meta"><bdi>{sample.period}</bdi> · <span dir="ltr">{sample.source_name}</span></span>
        </p>
      )}

      <ol className="live-steps">
        {stageOrder.map((k, i) => (
          <li key={k} data-state={i < currentStep ? "done" : i === currentStep ? "current" : "todo"}>
            <span className="live-step-dot" aria-hidden="true">{i < currentStep ? <Icon name="check" weight="bold" /> : null}</span>
            {k === "checking" && stage === "repairing" ? L.stages.repairing : L.stages[k]}
          </li>
        ))}
      </ol>
      <p className="live-note">{L.leaveNote}</p>
    </section>
  );
}

// Which model is busy at each stage: the writer drafts (and rewrites), the
// checker reviews; "reading" is before either has started.
function modelState(role: "writer" | "checker", stage: string): "working" | "waiting" | "done" {
  const writing = stage === "drafting" || stage === "repairing";
  if (role === "writer") return writing ? "working" : stage === "reading" ? "waiting" : "done";
  return stage === "checking" ? "working" : stage === "finishing" ? "done" : "waiting";
}

// Reveals a title a few characters at a time, like a stream.
function Typed({ text }: { text: string }) {
  const [n, setN] = useState(0);
  useEffect(() => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      const id = requestAnimationFrame(() => setN(text.length));
      return () => cancelAnimationFrame(id);
    }
    const id = window.setInterval(() => setN((v) => (v >= text.length ? v : v + 2)), 24);
    return () => window.clearInterval(id);
  }, [text]);
  return <strong className="live-title" aria-label={text}><span aria-hidden="true">{text.slice(0, n)}</span>{n < text.length && <span className="live-caret" aria-hidden="true" />}</strong>;
}

function useElapsed(startedAt: string | null) {
  const [secs, setSecs] = useState(0);
  useEffect(() => {
    const start = startedAt ? Date.parse(startedAt) : Date.now();
    const tick = () => setSecs(Math.max(0, Math.floor((Date.now() - start) / 1000)));
    tick();
    const id = window.setInterval(tick, 1000);
    return () => window.clearInterval(id);
  }, [startedAt]);
  return secs;
}

function useTicker(count: number, ms: number) {
  const [i, setI] = useState(0);
  useEffect(() => {
    if (count < 2) return;
    const id = window.setInterval(() => setI((v) => (v + 1) % count), ms);
    return () => window.clearInterval(id);
  }, [count, ms]);
  return count ? i % count : 0;
}

// Draws the flows: sources into the core while reading and drafting, the core
// out to the drafts while checking. Paths are measured from the real layout.
function Stage({ active, sourceCount, draftCount, children }: { active: "in" | "out"; sourceCount: number; draftCount: number; children: React.ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  const [paths, setPaths] = useState<{ id: string; d: string; dir: "in" | "out" }[]>([]);
  const [size, setSize] = useState({ w: 0, h: 0 });

  const measure = useCallback(() => {
    const root = ref.current;
    const core = root?.querySelector<HTMLElement>("[data-core] .idea-spark");
    if (!root || !core) return;
    const box = root.getBoundingClientRect();
    const c = core.getBoundingClientRect();
    const cx = c.left + c.width / 2 - box.left;
    const cy = c.top + c.height / 2 - box.top;
    const r = c.width * 0.36;
    const out: { id: string; d: string; dir: "in" | "out" }[] = [];
    const link = (el: HTMLElement, dir: "in" | "out", i: number, n: number) => {
      const e = el.getBoundingClientRect();
      const ex = e.left + e.width / 2 - box.left < cx ? e.right - box.left : e.left - box.left;
      const ey = e.top + e.height / 2 - box.top;
      const side = ex < cx ? -1 : 1;
      const spread = n > 1 ? (i / (n - 1) - 0.5) * r * 1.2 : 0;
      const kx = cx + side * Math.sqrt(Math.max(0, r * r - spread * spread));
      const ky = cy + spread;
      const [x1, y1, x2, y2] = dir === "in" ? [ex, ey, kx, ky] : [kx, ky, ex, ey];
      const dx = (x2 - x1) * 0.5;
      out.push({ id: `${dir}${i}`, dir, d: `M${x1.toFixed(1)},${y1.toFixed(1)} C${(x1 + dx).toFixed(1)},${y1.toFixed(1)} ${(x2 - dx).toFixed(1)},${y2.toFixed(1)} ${x2.toFixed(1)},${y2.toFixed(1)}` });
    };
    root.querySelectorAll<HTMLElement>("[data-src]").forEach((el, i, all) => link(el, "in", i, all.length));
    root.querySelectorAll<HTMLElement>("[data-draft]").forEach((el, i, all) => link(el, "out", i, all.length));
    setPaths(out);
    setSize({ w: box.width, h: box.height });
  }, []);

  useLayoutEffect(() => {
    measure();
    const ro = new ResizeObserver(measure);
    if (ref.current) ro.observe(ref.current);
    return () => ro.disconnect();
  }, [measure, sourceCount, draftCount]);

  return (
    <div className="live-stage-grid" ref={ref} data-active={active}>
      <svg className="live-wires" width={size.w} height={size.h} viewBox={`0 0 ${size.w || 1} ${size.h || 1}`} aria-hidden="true">
        {paths.map((p, i) => (
          <g key={p.id} className={"live-wire live-wire-" + p.dir}>
            <path id={"lw-" + p.id} d={p.d} className="live-wire-base" />
            <path d={p.d} className="live-wire-flow" />
            <circle r="2.4" className="live-spark">
              <animateMotion dur={`${2.2 + (i % 3) * 0.4}s`} begin={`${(i % 4) * 0.35}s`} repeatCount="indefinite">
                <mpath href={"#lw-" + p.id} />
              </animateMotion>
            </circle>
          </g>
        ))}
      </svg>
      {children}
    </div>
  );
}
