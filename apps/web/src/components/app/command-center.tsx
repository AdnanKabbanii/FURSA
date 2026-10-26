"use client";

import Link from "next/link";
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { AE, LB, SA } from "country-flag-icons/react/3x2";
import { siClaude, siOpenstreetmap } from "simple-icons";
import { Bank, Briefcase, ChatsCircle, ClipboardText, Cpu, Flask, FolderOpen, Signpost, Sparkle, Target } from "@phosphor-icons/react/dist/ssr";
import { getAppDictionary, type AppDictionary } from "@/i18n/app-dictionary";
import type { Locale } from "@/i18n/config";
import { api } from "@/lib/client-api";
import { modelNames } from "@/lib/models";
import { formatDate, useMe } from "./app-shell";
import "./command-center.css";

// ---------- data from GET /api/v1/dashboard ----------

type Market = { country_code: string; label_en: string; label_ar: string; coverage_status: string; facts: number; projects: number };
type Source = { id: string; name_en: string; name_ar: string; provider: string; license: string | null; facts: number; last_run_at: string | null; terms_url: string | null };
type Model = { key: string; provider: string; roles: string[]; primary: boolean; runs: number };
type Week = { week_start: string; evidence: number; decisions: number; ai_runs: number };
type Dash = {
  markets: Market[];
  sources: Source[];
  evidence: { total: number; by_type: Record<string, number> };
  ai: { models: Model[]; runs_total: number };
  outputs: {
    idea_batches: number; starters: number; starters_adopted: number; projects_active: number; projects_archived: number;
    assumptions: Record<string, number>; experiments: Record<string, number>; decisions: Record<string, number>; assessments: Record<string, number>;
  };
  weekly: Week[];
};

// ---------- visual vocabulary ----------

const flags: Record<string, typeof LB> = { LB, SA, AE };

// Sources whose terms do not allow their logo get a neutral icon instead
// (ILO forbids logo use; the World Bank forbids implied endorsement).
function SourceMark({ id }: { id: string }) {
  if (id === "osm_overpass") return <BrandSvg path={siOpenstreetmap.path} color={`#${siOpenstreetmap.hex}`} label="OpenStreetMap" />;
  if (id === "worldbank_wdi") return <Bank weight="duotone" aria-hidden="true" />;
  if (id === "ilostat") return <Briefcase weight="duotone" aria-hidden="true" />;
  return <Target weight="duotone" aria-hidden="true" />;
}

function BrandSvg({ path, color, label }: { path: string; color: string; label: string }) {
  return (
    <svg viewBox="0 0 24 24" role="img" aria-label={label} className="cc-brand">
      <path d={path} fill={color} />
    </svg>
  );
}

function ModelMark({ provider }: { provider: string }) {
  // OpenAI's logo is not available under an open licence, so its models use a
  // neutral chip with the provider name.
  if (provider === "anthropic") return <BrandSvg path={siClaude.path} color={`#${siClaude.hex}`} label="Claude" />;
  return <Cpu weight="duotone" aria-hidden="true" />;
}


// Semantic order and tone for status segments.
const tones: Record<string, string> = {
  supported: "good", proceed: "good", completed: "good", sufficient: "good",
  testing: "info", running: "info", partial: "info", investigate: "info", revise: "info",
  untested: "muted", planned: "muted", unclear: "warn", insufficient: "warn",
  contradicted: "bad", stop: "bad", cancelled: "muted", failed: "bad",
};
const statusOrder = ["supported", "proceed", "completed", "sufficient", "testing", "running", "partial", "investigate", "revise", "untested", "planned", "unclear", "insufficient", "contradicted", "stop", "cancelled", "failed"];

type NodeId = string;
type FlowLink = { id: string; from: NodeId; to: NodeId; value: number; side: "in" | "out" };

function sum(r: Record<string, number>) {
  return Object.values(r).reduce((a, b) => a + b, 0);
}

function usePrefersReducedMotion() {
  const [reduced, setReduced] = useState(false);
  useEffect(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => setReduced(mq.matches);
    update();
    mq.addEventListener("change", update);
    return () => mq.removeEventListener("change", update);
  }, []);
  return reduced;
}

// Counts up to a value once on first render; instant when motion is reduced.
function CountUp({ value, reduced, locale }: { value: number; reduced: boolean; locale: Locale }) {
  const [shown, setShown] = useState(reduced ? value : 0);
  useEffect(() => {
    if (reduced) {
      const id = requestAnimationFrame(() => setShown(value));
      return () => cancelAnimationFrame(id);
    }
    let raf = 0;
    const start = performance.now();
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / 900);
      setShown(Math.round(value * (1 - Math.pow(1 - t, 3))));
      if (t < 1) raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  }, [value, reduced]);
  return <bdi>{new Intl.NumberFormat(locale === "ar" ? "ar-u-nu-latn" : "en-US").format(shown)}</bdi>;
}

// ---------- main component ----------

export function CommandCenter() {
  const { me, locale } = useMe();
  const t = getAppDictionary(locale);
  const reduced = usePrefersReducedMotion();
  const [data, setData] = useState<Dash | null>(null);
  const [selected, setSelected] = useState<NodeId>("next");
  const [hovered, setHovered] = useState<NodeId | null>(null);

  useEffect(() => {
    let alive = true;
    api<Dash>("/dashboard").then((r) => {
      if (alive && r.ok) setData(r.data);
    });
    return () => { alive = false; };
  }, [me.workspace.id]);

  const links = useMemo<FlowLink[]>(() => {
    if (!data) return [];
    const o = data.outputs;
    const ins: FlowLink[] = [
      ...data.markets.map((m) => ({ id: "l-m-" + m.country_code, from: "market:" + m.country_code, to: "core", value: m.facts, side: "in" as const })),
      ...data.sources.filter((s) => s.facts > 0).map((s) => ({ id: "l-s-" + s.id, from: "source:" + s.id, to: "core", value: s.facts, side: "in" as const })),
      { id: "l-ev", from: "evidence", to: "core", value: data.evidence.total, side: "in" },
    ];
    const outs: FlowLink[] = [
      { id: "l-o-starters", from: "core", to: "out:starters", value: o.starters, side: "out" },
      { id: "l-o-projects", from: "core", to: "out:projects", value: o.projects_active + o.projects_archived, side: "out" },
      { id: "l-o-assumptions", from: "core", to: "out:assumptions", value: sum(o.assumptions), side: "out" },
      { id: "l-o-experiments", from: "core", to: "out:experiments", value: sum(o.experiments), side: "out" },
      { id: "l-o-decisions", from: "core", to: "out:decisions", value: sum(o.decisions), side: "out" },
      { id: "l-o-assessments", from: "core", to: "out:assessments", value: sum(o.assessments), side: "out" },
    ];
    return [...ins, ...outs];
  }, [data]);

  if (!data) return <div className="cc cc-loading" aria-busy="true"><p className="loading-state">{t.app.loading}</p></div>;

  const o = data.outputs;
  const nodeProps = (id: NodeId) => ({
    id,
    active: selected === id,
    lit: hovered === id || selected === id,
    onSelect: () => setSelected(id),
    onHover: (on: boolean) => setHovered(on ? id : null),
  });

  return (
    <section className="cc" aria-labelledby="cc-title" data-reduced={reduced || undefined}>
      <header className="cc-head">
        <div>
          <h1 id="cc-title">{t.cc.title}</h1>
          <p>{t.cc.lead}</p>
        </div>
      </header>

      <div className="cc-stage-wrap">
        <FlowStage links={links} hovered={hovered} selected={selected} reduced={reduced}>
          <div className="cc-col cc-in" aria-label={t.cc.inputs}>
            <p className="cc-col-label">{t.cc.inputs}</p>
            <div className="cc-group">
              <p className="cc-group-label">{t.cc.markets}</p>
              {data.markets.map((m) => {
                const Flag = flags[m.country_code];
                return (
                  <FlowNode key={m.country_code} {...nodeProps("market:" + m.country_code)} dim={m.facts === 0}
                    icon={Flag ? <Flag title={locale === "ar" ? m.label_ar : m.label_en} className="cc-flag" /> : null}
                    title={locale === "ar" ? m.label_ar : m.label_en}
                    meta={<><CountUp value={m.facts} reduced={reduced} locale={locale} /> {t.cc.facts}</>}
                    badge={m.coverage_status === "pilot" ? t.cc.pilot : t.cc.discovery} />
                );
              })}
            </div>
            <div className="cc-group">
              <p className="cc-group-label">{t.cc.sources}</p>
              {data.sources.filter((s) => s.facts > 0).map((s) => (
                <FlowNode key={s.id} {...nodeProps("source:" + s.id)} icon={<SourceMark id={s.id} />}
                  title={locale === "ar" ? s.name_ar : s.name_en}
                  meta={<><CountUp value={s.facts} reduced={reduced} locale={locale} /> {t.cc.facts}</>} />
              ))}
            </div>
            <div className="cc-group">
              <FlowNode {...nodeProps("evidence")} dim={data.evidence.total === 0} icon={<ChatsCircle weight="duotone" aria-hidden="true" />}
                title={t.cc.yourEvidence}
                meta={data.evidence.total ? <><CountUp value={data.evidence.total} reduced={reduced} locale={locale} /> {t.cc.entries}</> : t.cc.nothingYet} />
            </div>
          </div>

          <div className="cc-col cc-mid">
            <button type="button" data-node="core" className={"cc-core" + (selected === "core" ? " is-active" : "")}
              onClick={() => setSelected("core")} onMouseEnter={() => setHovered("core")} onMouseLeave={() => setHovered(null)}
              aria-pressed={selected === "core"}>
              <span className="cc-ring cc-ring-a" aria-hidden="true" />
              <span className="cc-ring cc-ring-b" aria-hidden="true" />
              <svg className="cc-dots" viewBox="0 0 200 200" aria-hidden="true">
                <circle cx="100" cy="100" r="88" />
              </svg>
              <span className="cc-orb" aria-hidden="true" />
              <span className="cc-core-text">
                <strong>{t.cc.engine}</strong>
                <span><CountUp value={data.ai.runs_total} reduced={reduced} locale={locale} /></span>
                <small>{t.cc.aiRuns}</small>
              </span>
            </button>
            <ul className="cc-models">
              {data.ai.models.filter((m) => m.primary || m.provider === "anthropic").slice(0, 3).map((m) => (
                <li key={m.key} className="cc-model">
                  <ModelMark provider={m.provider} />
                  <span>
                    <strong>{modelNames[m.key] ?? m.key}</strong>
                    <small>{roleLabel(m, t)}</small>
                  </span>
                </li>
              ))}
            </ul>
          </div>

          <div className="cc-col cc-out" aria-label={t.cc.outputs}>
            <p className="cc-col-label">{t.cc.outputs}</p>
            <FlowNode {...nodeProps("out:starters")} dim={o.starters === 0} icon={<Sparkle weight="duotone" aria-hidden="true" />}
              title={t.cc.starters}
              meta={o.starters ? <><CountUp value={o.starters} reduced={reduced} locale={locale} /> · <bdi>{o.starters_adopted}</bdi> {t.cc.adopted}</> : t.cc.nothingYet} />
            <FlowNode {...nodeProps("out:projects")} dim={o.projects_active + o.projects_archived === 0} icon={<FolderOpen weight="duotone" aria-hidden="true" />}
              title={t.cc.projects}
              meta={<><CountUp value={o.projects_active} reduced={reduced} locale={locale} /> {t.cc.active}{o.projects_archived ? <> · <bdi>{o.projects_archived}</bdi> {t.cc.archived}</> : null}</>} />
            <StatusNode {...nodeProps("out:assumptions")} icon={<Target weight="duotone" aria-hidden="true" />} title={t.cc.assumptions} counts={o.assumptions} t={t} reduced={reduced} locale={locale} />
            <StatusNode {...nodeProps("out:experiments")} icon={<Flask weight="duotone" aria-hidden="true" />} title={t.cc.experiments} counts={o.experiments} t={t} reduced={reduced} locale={locale} />
            <StatusNode {...nodeProps("out:decisions")} icon={<Signpost weight="duotone" aria-hidden="true" />} title={t.cc.decisions} counts={o.decisions} t={t} reduced={reduced} locale={locale} />
            <StatusNode {...nodeProps("out:assessments")} icon={<ClipboardText weight="duotone" aria-hidden="true" />} title={t.cc.assessments} counts={o.assessments} t={t} reduced={reduced} locale={locale} />
          </div>
        </FlowStage>

        <aside className="cc-panel" aria-live="polite">
          <Panel id={selected} data={data} t={t} locale={locale} onClear={() => setSelected("next")} />
          <div className="cc-key">
            <h3>{t.cc.key.title}</h3>
            <ul>
              <li><span className="cc-key-line" aria-hidden="true" />{t.cc.key.flow}</li>
              <li><span className="cc-key-line is-empty" aria-hidden="true" />{t.cc.key.empty}</li>
              {(["good", "info", "muted", "warn", "bad"] as const).map((k) => (
                <li key={k}><span className={"cc-dot tone-" + k} aria-hidden="true" />{t.cc.key[k]}</li>
              ))}
            </ul>
          </div>
          {reduced && <p className="cc-reduced">{t.cc.reduced}</p>}
        </aside>
      </div>

      <Kpis data={data} t={t} locale={locale} reduced={reduced} />
    </section>
  );
}

function roleLabel(m: Model, t: AppDictionary) {
  // Writing is the role people notice, so it wins when a model does both.
  if (m.roles.some((r) => r === "ideas" || r === "synthesize")) return t.cc.writes;
  if (m.roles.some((r) => r === "check" || r === "ideas_check")) return t.cc.checks;
  if (m.roles.every((r) => r.endsWith("_fallback"))) return t.cc.backup;
  return t.cc.translates;
}

// ---------- nodes ----------

type NodeBase = { id: NodeId; active: boolean; lit: boolean; onSelect: () => void; onHover: (on: boolean) => void; dim?: boolean };

function FlowNode({ id, active, lit, onSelect, onHover, dim, icon, title, meta, badge, children }: NodeBase & {
  icon: ReactNode; title: string; meta: ReactNode; badge?: string; children?: ReactNode;
}) {
  return (
    <button type="button" data-node={id} className={"cc-node" + (active ? " is-active" : "") + (lit ? " is-lit" : "") + (dim ? " is-dim" : "")}
      aria-pressed={active} onClick={onSelect} onMouseEnter={() => onHover(true)} onMouseLeave={() => onHover(false)}
      onFocus={() => onHover(true)} onBlur={() => onHover(false)}>
      <span className="cc-node-icon">{icon}</span>
      <span className="cc-node-body">
        <span className="cc-node-title">{title}{badge && <span className="cc-node-badge">{badge}</span>}</span>
        <span className="cc-node-meta">{meta}</span>
        {children}
      </span>
    </button>
  );
}

function StatusNode(props: NodeBase & { icon: ReactNode; title: string; counts: Record<string, number>; t: AppDictionary; reduced: boolean; locale: Locale }) {
  const { counts, t, reduced, locale, ...rest } = props;
  const total = sum(counts);
  const parts = statusOrder.filter((k) => counts[k]).map((k) => ({ k, n: counts[k] }));
  return (
    <FlowNode {...rest} dim={total === 0} meta={total ? <CountUp value={total} reduced={reduced} locale={locale} /> : t.cc.nothingYet}>
      {total > 0 && (
        <span className="cc-bar" aria-hidden="true">
          {parts.map((p) => <span key={p.k} className={"tone-" + (tones[p.k] ?? "muted")} style={{ flexGrow: p.n }} />)}
        </span>
      )}
    </FlowNode>
  );
}

// ---------- flows ----------

type Geo = { id: string; d: string; width: number; value: number; side: "in" | "out"; from: string; to: string };

function FlowStage({ links, hovered, selected, reduced, children }: { links: FlowLink[]; hovered: NodeId | null; selected: NodeId; reduced: boolean; children: ReactNode }) {
  const stage = useRef<HTMLDivElement>(null);
  const [geo, setGeo] = useState<Geo[]>([]);
  const [size, setSize] = useState({ w: 0, h: 0 });

  const measure = useCallback(() => {
    const root = stage.current;
    if (!root) return;
    const box = root.getBoundingClientRect();
    const core = root.querySelector<HTMLElement>('[data-node="core"]');
    if (!core || box.width === 0) return;
    const c = core.getBoundingClientRect();
    const cx = c.left + c.width / 2 - box.left;
    const cy = c.top + c.height / 2 - box.top;
    const radius = c.width / 2;
    const out: Geo[] = [];
    const bySide = { in: links.filter((l) => l.side === "in"), out: links.filter((l) => l.side === "out") };
    for (const side of ["in", "out"] as const) {
      const list = bySide[side];
      list.forEach((l, i) => {
        const el = root.querySelector<HTMLElement>(`[data-node="${side === "in" ? l.from : l.to}"]`);
        if (!el) return;
        const r = el.getBoundingClientRect();
        const nodeCenterX = r.left + r.width / 2 - box.left;
        const ny = r.top + r.height / 2 - box.top;
        const nodeIsLeft = nodeCenterX < cx;
        const nx = nodeIsLeft ? r.right - box.left : r.left - box.left;
        // Fan the curves across the core's facing edge.
        const spread = list.length > 1 ? (i / (list.length - 1) - 0.5) * radius * 1.1 : 0;
        const ky = cy + spread;
        const kx = cx + (nodeIsLeft ? -1 : 1) * Math.sqrt(Math.max(0, radius * radius - spread * spread)) * 0.92;
        const [x1, y1, x2, y2] = side === "in" ? [nx, ny, kx, ky] : [kx, ky, nx, ny];
        const dx = (x2 - x1) * 0.55;
        const d = `M${x1.toFixed(1)},${y1.toFixed(1)} C${(x1 + dx).toFixed(1)},${y1.toFixed(1)} ${(x2 - dx).toFixed(1)},${y2.toFixed(1)} ${x2.toFixed(1)},${y2.toFixed(1)}`;
        const width = l.value > 0 ? Math.min(6, 1.4 + Math.log2(l.value + 1) * 0.7) : 1;
        out.push({ id: l.id, d, width, value: l.value, side, from: l.from, to: l.to });
      });
    }
    setGeo(out);
    setSize({ w: box.width, h: box.height });
  }, [links]);

  useLayoutEffect(() => {
    measure();
    const root = stage.current;
    if (!root) return;
    const ro = new ResizeObserver(() => measure());
    ro.observe(root);
    // Fonts and count-up text can shift layout shortly after mount.
    const late = window.setTimeout(measure, 400);
    return () => { ro.disconnect(); window.clearTimeout(late); };
  }, [measure]);

  const focus = hovered ?? (selected !== "next" ? selected : null);
  return (
    <div className="cc-stage" ref={stage}>
      <svg className="cc-wires" width={size.w} height={size.h} viewBox={`0 0 ${size.w || 1} ${size.h || 1}`} aria-hidden="true">
        <defs>
          <filter id="cc-glow" x="-20%" y="-20%" width="140%" height="140%">
            <feGaussianBlur stdDeviation="3.2" result="b" />
            <feMerge><feMergeNode in="b" /><feMergeNode in="SourceGraphic" /></feMerge>
          </filter>
        </defs>
        {geo.map((g) => {
          const isFocus = focus !== null && (g.from === focus || g.to === focus || focus === "core");
          const faded = focus !== null && !isFocus;
          return (
            <g key={g.id} className={"cc-wire" + (g.value === 0 ? " is-empty" : "") + (isFocus ? " is-focus" : "") + (faded ? " is-faded" : "")}>
              <path id={g.id} d={g.d} className="cc-wire-base" style={{ strokeWidth: g.width }} />
              {g.value > 0 && <path d={g.d} className="cc-wire-flow" style={{ strokeWidth: Math.max(1.2, g.width * 0.6) }} filter="url(#cc-glow)" />}
              {g.value > 0 && !reduced && Array.from({ length: Math.min(3, 1 + Math.floor(Math.log10(g.value + 1))) }).map((_, i) => (
                <circle key={i} r={Math.max(1.8, g.width * 0.45)} className="cc-spark" filter="url(#cc-glow)">
                  <animateMotion dur={`${3.4 + (g.id.length % 5) * 0.35}s`} begin={`${i * 1.15 + (g.id.length % 7) * 0.2}s`} repeatCount="indefinite" calcMode="spline" keyTimes="0;1" keySplines="0.4 0 0.2 1">
                    <mpath href={`#${g.id}`} />
                  </animateMotion>
                </circle>
              ))}
            </g>
          );
        })}
      </svg>
      {children}
    </div>
  );
}

// ---------- side panel ----------

function Panel({ id, data, t, locale, onClear }: { id: NodeId; data: Dash; t: AppDictionary; locale: Locale; onClear: () => void }) {
  const ar = locale === "ar";
  const o = data.outputs;
  if (id === "next") {
    const step = !o.projects_active && !o.projects_archived ? "start"
      : !data.evidence.total ? "evidence"
      : !sum(o.assumptions) ? "assumptions"
      : !sum(o.experiments) ? "experiment"
      : !sum(o.decisions) ? "decision" : "done";
    const href = step === "start" ? `/${locale}/app/discover` : "#projects-title";
    return (
      <div className="cc-panel-body">
        <p className="cc-panel-kicker">{t.cc.next.title}</p>
        <p className="cc-panel-lead">{t.cc.next[step]}</p>
        <Link href={href} className="button button-primary">{step === "start" ? t.cc.next.ctaStart : t.cc.next.ctaProjects}</Link>
      </div>
    );
  }
  const close = <button type="button" className="text-button" onClick={onClear}>{t.cc.back}</button>;
  if (id.startsWith("market:")) {
    const m = data.markets.find((x) => "market:" + x.country_code === id);
    if (!m) return null;
    const Flag = flags[m.country_code];
    return (
      <div className="cc-panel-body">
        <div className="cc-panel-head">{Flag && <Flag className="cc-flag-lg" title={ar ? m.label_ar : m.label_en} />}<h3>{ar ? m.label_ar : m.label_en}</h3></div>
        <span className="badge badge-positive">{m.coverage_status === "pilot" ? t.cc.pilot : t.cc.discovery}</span>
        <dl className="cc-dl">
          <div><dt>{t.cc.kpiFacts}</dt><dd><bdi>{m.facts}</bdi></dd></div>
          <div><dt>{t.cc.projects}</dt><dd><bdi>{m.projects}</bdi></dd></div>
        </dl>
        <Link className="text-link" href={`/${locale}/markets/${m.country_code}`}>{t.cc.open}</Link>
        {close}
      </div>
    );
  }
  if (id.startsWith("source:")) {
    const s = data.sources.find((x) => "source:" + x.id === id);
    if (!s) return null;
    const noLogo = s.id === "worldbank_wdi" || s.id === "ilostat";
    return (
      <div className="cc-panel-body">
        <div className="cc-panel-head"><span className="cc-panel-icon"><SourceMark id={s.id} /></span><h3>{ar ? s.name_ar : s.name_en}</h3></div>
        <p className="cc-panel-provider" dir="ltr">{s.provider}</p>
        <dl className="cc-dl">
          <div><dt>{t.cc.kpiFacts}</dt><dd><bdi>{s.facts}</bdi></dd></div>
          {s.license && <div><dt>{t.cc.licence}</dt><dd><bdi>{s.license}</bdi></dd></div>}
          {s.last_run_at && <div><dt>{t.cc.lastUpdated}</dt><dd><bdi>{formatDate(s.last_run_at, locale)}</bdi></dd></div>}
        </dl>
        {noLogo && <p className="field-hint">{t.cc.whyNoLogo}</p>}
        <Link className="text-link" href={`/${locale}/sources`}>{t.cc.open}</Link>
        {close}
      </div>
    );
  }
  if (id === "evidence") {
    return (
      <div className="cc-panel-body">
        <div className="cc-panel-head"><span className="cc-panel-icon"><ChatsCircle weight="duotone" /></span><h3>{t.cc.yourEvidence}</h3></div>
        <dl className="cc-dl">
          {Object.entries(t.cc.evidenceTypes).map(([k, label]) => <div key={k}><dt>{label}</dt><dd><bdi>{data.evidence.by_type[k] ?? 0}</bdi></dd></div>)}
        </dl>
        <Link className="text-link" href={`/${locale}/app`}>{t.cc.open}</Link>
        {close}
      </div>
    );
  }
  if (id === "core") {
    return (
      <div className="cc-panel-body">
        <div className="cc-panel-head"><span className="cc-panel-icon"><Cpu weight="duotone" /></span><h3>{t.cc.engine}</h3></div>
        <ul className="cc-model-list">
          {data.ai.models.map((m) => (
            <li key={m.key}>
              <ModelMark provider={m.provider} />
              <span><strong>{modelNames[m.key] ?? m.key}</strong><small>{roleLabel(m, t)}{m.provider === "openai" ? " · OpenAI" : " · Anthropic"}</small></span>
              <bdi className="cc-runs">{m.runs}</bdi>
            </li>
          ))}
        </ul>
        {close}
      </div>
    );
  }
  const key = id.replace("out:", "") as "starters" | "projects" | "assumptions" | "experiments" | "decisions" | "assessments";
  const titles = { starters: t.cc.starters, projects: t.cc.projects, assumptions: t.cc.assumptions, experiments: t.cc.experiments, decisions: t.cc.decisions, assessments: t.cc.assessments };
  const counts: Record<string, number> | null = key === "assumptions" || key === "experiments" || key === "decisions" || key === "assessments" ? o[key] : null;
  const href = key === "starters" ? `/${locale}/app/discover` : `/${locale}/app`;
  return (
    <div className="cc-panel-body">
      <h3>{titles[key]}</h3>
      {counts ? (
        Object.keys(counts).length === 0 ? <p className="field-hint">{t.cc.nothingYet}</p> : (
          <ul className="cc-legend">
            {statusOrder.filter((k) => counts[k]).map((k) => (
              <li key={k}><span className={"cc-dot tone-" + (tones[k] ?? "muted")} aria-hidden="true" />{t.cc.status[k] ?? k}<bdi>{counts[k]}</bdi></li>
            ))}
          </ul>
        )
      ) : key === "starters" ? (
        <dl className="cc-dl"><div><dt>{t.cc.starters}</dt><dd><bdi>{o.starters}</bdi></dd></div><div><dt>{t.cc.adopted}</dt><dd><bdi>{o.starters_adopted}</bdi></dd></div></dl>
      ) : (
        <dl className="cc-dl"><div><dt>{t.cc.active}</dt><dd><bdi>{o.projects_active}</bdi></dd></div><div><dt>{t.cc.archived}</dt><dd><bdi>{o.projects_archived}</bdi></dd></div></dl>
      )}
      <Link className="text-link" href={href}>{t.cc.open}</Link>
      {close}
    </div>
  );
}

// ---------- KPI strip ----------

function Kpis({ data, t, locale, reduced }: { data: Dash; t: AppDictionary; locale: Locale; reduced: boolean }) {
  const facts = data.markets.reduce((a, m) => a + m.facts, 0);
  const tiles = [
    { label: t.cc.kpiEvidence, value: data.evidence.total, series: data.weekly.map((w) => w.evidence) },
    { label: t.cc.kpiDecisions, value: sum(data.outputs.decisions), series: data.weekly.map((w) => w.decisions) },
    { label: t.cc.kpiAi, value: data.ai.runs_total, series: data.weekly.map((w) => w.ai_runs) },
  ];
  return (
    <div className="cc-kpis">
      {tiles.map((k) => (
        <div key={k.label} className="cc-kpi">
          <p className="cc-kpi-label">{k.label}</p>
          <p className="cc-kpi-value"><CountUp value={k.value} reduced={reduced} locale={locale} /></p>
          <Spark series={k.series} label={`${k.label}, ${t.cc.last8}`} />
          <p className="cc-kpi-foot">{t.cc.last8}</p>
        </div>
      ))}
      <div className="cc-kpi">
        <p className="cc-kpi-label">{t.cc.kpiFacts}</p>
        <p className="cc-kpi-value"><CountUp value={facts} reduced={reduced} locale={locale} /></p>
        <div className="cc-kpi-flags">
          {data.markets.map((m) => {
            const Flag = flags[m.country_code];
            return Flag ? <span key={m.country_code} title={locale === "ar" ? m.label_ar : m.label_en}><Flag className="cc-flag" /><bdi>{m.facts}</bdi></span> : null;
          })}
        </div>
      </div>
    </div>
  );
}

// SVG coordinates ignore text direction, so time runs left to right in both languages.
function Spark({ series, label }: { series: number[]; label: string }) {
  const w = 140;
  const h = 34;
  const max = Math.max(1, ...series);
  const pts = series.map((v, i) => [(i / Math.max(1, series.length - 1)) * w, h - 3 - (v / max) * (h - 8)] as const);
  const line = pts.map(([x, y], i) => `${i ? "L" : "M"}${x.toFixed(1)},${y.toFixed(1)}`).join(" ");
  const area = `${line} L${w},${h} L0,${h} Z`;
  const last = pts[pts.length - 1];
  return (
    <svg className="cc-spark-chart" viewBox={`0 0 ${w} ${h}`} role="img" aria-label={label} preserveAspectRatio="none">
      <path d={area} className="cc-spark-area" />
      <path d={line} className="cc-spark-line" />
      {last && <circle cx={last[0]} cy={last[1]} r="2.6" className="cc-spark-end" />}
    </svg>
  );
}
