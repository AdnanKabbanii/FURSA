"use client";

import { useEffect, useRef } from "react";
import { siApple, siGoogle, siOpenstreetmap, siUnitednations, siWikimediafoundation } from "simple-icons";
import { readAccent, watchTheme } from "./canvas-color";

// Decorative research pipeline for the hero: approved registry sources feed an
// AI synthesis core which resolves into the three things FURSA produces.
// It carries no data and no claims (the DEMO tag says so). Marks come from the
// pinned simple-icons set; sources it has no mark for get a dashed monogram
// until official logo files are supplied. Reduced motion draws one still frame.
// Hovering or focusing a chip lights its path.

type Flow = { sources: { name: string; note: string }[]; hub: string; outputs: string[] };

const SOURCE_MARKS: ({ mono: string } | { path: string })[] = [
  { mono: "WB" }, { mono: "IMF" }, { mono: "ILO" },
  { path: siUnitednations.path }, { path: siOpenstreetmap.path }, { path: siWikimediafoundation.path },
  { path: siGoogle.path }, { path: siApple.path },
];
const OUTPUT_ICONS = [
  "M4 20V10M10 20V4M16 20v-7M22 20H2",
  "M9 11l2 2 4-4M5 4h14a1 1 0 011 1v14a1 1 0 01-1 1H5a1 1 0 01-1-1V5a1 1 0 011-1z",
  "M9 3h6M10 3v6L4.5 19a1.5 1.5 0 001.3 2.2h12.4a1.5 1.5 0 001.3-2.2L14 9V3",
];

const TAU = Math.PI * 2;
const PTS = 36;

type Edge = {
  el: HTMLElement; kind: "src" | "out"; x0: number; y0: number; x1: number; y1: number;
  c1x: number; c1y: number; c2x: number; c2y: number; pts: [number, number][];
  sp: number; off: number; n: number; h: number; delay: number;
};

const bezier = (e: Edge, t: number): [number, number] => {
  const u = 1 - t;
  return [
    u * u * u * e.x0 + 3 * u * u * t * e.c1x + 3 * u * t * t * e.c2x + t * t * t * e.x1,
    u * u * u * e.y0 + 3 * u * u * t * e.c1y + 3 * u * t * t * e.c2y + t * t * t * e.y1,
  ];
};

export function DataFlow({ flow }: { flow: Flow }) {
  const rootRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const root = rootRef.current, canvas = canvasRef.current;
    const ctx = canvas?.getContext("2d");
    if (!root || !canvas || !ctx) return;
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

    let w = 0, h = 0, rgb = "201,214,227", edges: Edge[] = [];
    let hub = { x: 0, y: 0, R: 90 }, flash = 0, hot: HTMLElement | null = null;
    let time = reduce ? 3.2 : 0, visible = true, frame = 0, last = performance.now();

    const layout = () => {
      const fr = root.getBoundingClientRect(), hr = root.querySelector(".l-flow-hub")!.getBoundingClientRect();
      hub = { x: hr.left - fr.left + hr.width / 2, y: hr.top - fr.top + hr.height / 2, R: hr.width * 0.46 };
      edges = [];
      const build = (kind: "src" | "out") => {
        const chips = Array.from(root.querySelectorAll<HTMLElement>(`[data-flow-chip="${kind}"]`));
        chips.forEach((el, i) => {
          const r = el.getBoundingClientRect();
          const cx = r.left - fr.left + r.width / 2, cy = r.top - fr.top + r.height / 2;
          const sgn = cx < hub.x ? -1 : 1;
          const phi = (chips.length === 1 ? 0 : i / (chips.length - 1) - 0.5) * (kind === "src" ? 1.25 : 0.9);
          const hx = hub.x + sgn * hub.R * Math.cos(phi), hy = hub.y + hub.R * Math.sin(phi);
          const ax = sgn < 0 ? r.right - fr.left : r.left - fr.left;
          const [x0, y0, x1, y1] = kind === "src" ? [ax, cy, hx, hy] : [hx, hy, ax, cy];
          const dx = x1 - x0;
          const e: Edge = {
            el, kind, x0, y0, x1, y1, c1x: x0 + dx * 0.5, c1y: y0, c2x: x1 - dx * 0.5, c2y: y1, pts: [],
            sp: 0.07 + ((i * 37) % 10) * 0.007, off: (i * 0.173) % 1, n: kind === "src" ? 3 : 4, h: 0,
            delay: (kind === "src" ? i : 8 + i) * 0.07,
          };
          e.pts = Array.from({ length: PTS + 1 }, (_, k) => bezier(e, k / PTS));
          edges.push(e);
        });
      };
      build("src"); build("out");
    };

    const resize = () => {
      const r = canvas.getBoundingClientRect(), dpr = Math.min(window.devicePixelRatio || 1, 1.5);
      w = r.width; h = r.height;
      canvas.width = Math.round(w * dpr); canvas.height = Math.round(h * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      layout();
      if (reduce) draw(0);
    };

    const draw = (dt: number) => {
      ctx.clearRect(0, 0, w, h);
      if (!edges.length) return;
      const t = time;
      flash = Math.max(0, flash - dt * 1.8);
      ctx.lineCap = "round"; ctx.lineJoin = "round";
      for (const e of edges) {
        const hovered = hot === e.el;
        e.h += ((hovered ? 1 : 0) - e.h) * Math.min(1, dt * 10 || 1);
        const grow = reduce ? 1 : Math.min(1, Math.max(0, (t - 0.25 - e.delay) / 1.1));
        const eased = 1 - Math.pow(1 - grow, 3);
        const dim = hot && !hovered ? 0.35 : 1;
        const upto = Math.max(1, Math.round(PTS * eased));
        const path = () => { ctx.beginPath(); ctx.moveTo(e.pts[0][0], e.pts[0][1]); for (let k = 1; k <= upto; k++) ctx.lineTo(e.pts[k][0], e.pts[k][1]); };
        ctx.setLineDash([]); ctx.lineWidth = 7 + e.h * 5; ctx.strokeStyle = `rgba(${rgb},${(0.045 + e.h * 0.1) * dim})`; path(); ctx.stroke();
        ctx.lineWidth = 1; ctx.strokeStyle = `rgba(${rgb},${(0.2 + e.h * 0.5) * dim})`; path(); ctx.stroke();
        ctx.setLineDash([2, 11]); ctx.lineDashOffset = -t * 26; ctx.lineWidth = 1.6;
        ctx.strokeStyle = `rgba(${rgb},${(0.35 + e.h * 0.5) * dim})`; path(); ctx.stroke(); ctx.setLineDash([]);
        // particles ride the finished path
        let glow = 0;
        if (grow > 0.98) {
          for (let k = 0; k < e.n; k++) {
            const p = (e.off + k / e.n + t * e.sp * (1 + e.h * 1.2)) % 1;
            if (e.kind === "src" && p > 0.985) flash = Math.min(1, flash + 0.12);
            glow = Math.max(glow, e.kind === "src" ? Math.exp(-p * 9) : Math.exp(-(1 - p) * 9));
            const [x, y] = bezier(e, p), [tx, ty] = bezier(e, Math.max(0, p - 0.06));
            const fade = Math.min(1, p * 8, (1 - p) * 8) * (hot && !hovered ? 0.3 : 1);
            ctx.strokeStyle = `rgba(${rgb},${0.9 * fade})`; ctx.lineWidth = 2; ctx.beginPath(); ctx.moveTo(tx, ty); ctx.lineTo(x, y); ctx.stroke();
            ctx.fillStyle = `rgba(${rgb},${fade})`; ctx.beginPath(); ctx.arc(x, y, 2.2, 0, TAU); ctx.fill();
          }
        }
        e.el.style.setProperty("--a", (glow * dim).toFixed(2));
        e.el.style.setProperty("--h", e.h.toFixed(2));
      }
      // core: dotted rings turning in opposite directions, tick ring, pulsing glow
      for (const [rf, n, sp] of [[1, 48, 1], [0.78, 36, -1.3], [0.58, 26, 1.7]]) {
        for (let i = 0; i < n; i++) {
          const a = (i / n) * TAU + t * 0.25 * sp;
          ctx.fillStyle = `rgba(${rgb},${0.35 + 0.45 * ((Math.sin(a * 3 + t) + 1) / 2)})`;
          ctx.beginPath(); ctx.arc(hub.x + Math.cos(a) * hub.R * rf, hub.y + Math.sin(a) * hub.R * rf, 1.5, 0, TAU); ctx.fill();
        }
      }
      ctx.lineWidth = 1; ctx.strokeStyle = `rgba(${rgb},0.14)`; ctx.beginPath(); ctx.arc(hub.x, hub.y, hub.R * 1.12, 0, TAU); ctx.stroke();
      ctx.strokeStyle = `rgba(${rgb},0.2)`; ctx.beginPath();
      for (let i = 0; i < 90; i++) {
        const a = (i / 90) * TAU, r0 = hub.R * 1.18, l = i % 5 ? 3 : 7;
        ctx.moveTo(hub.x + Math.cos(a) * r0, hub.y + Math.sin(a) * r0); ctx.lineTo(hub.x + Math.cos(a) * (r0 + l), hub.y + Math.sin(a) * (r0 + l));
      }
      ctx.stroke();
      const cg = ctx.createRadialGradient(hub.x, hub.y, 0, hub.x, hub.y, hub.R * 0.55);
      cg.addColorStop(0, `rgba(${rgb},${0.38 + (0.5 + 0.5 * Math.sin(t * 1.6)) * 0.1 + flash * 0.3})`); cg.addColorStop(1, `rgba(${rgb},0)`);
      ctx.fillStyle = cg; ctx.beginPath(); ctx.arc(hub.x, hub.y, hub.R * 0.55, 0, TAU); ctx.fill();
    };

    const loop = (now: number) => {
      frame = requestAnimationFrame(loop);
      if (!visible || document.hidden) { last = now; return; }
      const dt = Math.min(0.05, (now - last) / 1000); last = now; time += dt;
      draw(dt);
    };

    const readColor = () => { rgb = readAccent(canvas); };
    const chips = Array.from(root.querySelectorAll<HTMLElement>("[data-flow-chip]"));
    const enter = (el: HTMLElement) => () => { hot = el; };
    const leave = () => { hot = null; };
    const handlers = chips.map((el) => [el, enter(el)] as const);
    for (const [el, onEnter] of handlers) { el.addEventListener("pointerenter", onEnter); el.addEventListener("pointerleave", leave); }

    readColor(); resize();
    const resizeObserver = new ResizeObserver(resize); resizeObserver.observe(canvas);
    const intersection = new IntersectionObserver(([entry]) => { visible = entry.isIntersecting; }); intersection.observe(canvas);
    const stopTheme = watchTheme(() => { readColor(); if (reduce) draw(0); });
    // Chips animate in by translate; measure again once they have settled and fonts are in.
    const settle = window.setTimeout(resize, 2600);
    document.fonts?.ready.then(resize);
    if (!reduce) frame = requestAnimationFrame(loop);

    return () => {
      cancelAnimationFrame(frame); window.clearTimeout(settle);
      resizeObserver.disconnect(); intersection.disconnect(); stopTheme();
      for (const [el, onEnter] of handlers) { el.removeEventListener("pointerenter", onEnter); el.removeEventListener("pointerleave", leave); }
    };
  }, []);

  return (
    <div className="l-flow-wrap l-in" style={{ "--d": 6 } as React.CSSProperties}>
      <div className="l-flow" ref={rootRef} aria-hidden="true">
        <canvas ref={canvasRef} className="l-flow-canvas" />
        <div className="l-flow-col l-flow-src">
          {flow.sources.map((s, i) => {
            const mark = SOURCE_MARKS[i];
            return (
              <div key={s.name} className="l-fchip" data-flow-chip="src" style={{ "--i": i } as React.CSSProperties}>
                {"mono" in mark
                  ? <span className="l-fmono">{mark.mono}</span>
                  : <svg className="l-fico" viewBox="0 0 24 24" fill="currentColor"><path d={mark.path} /></svg>}
                <span className="l-flabel">{s.name}<small>{s.note}</small></span>
              </div>
            );
          })}
        </div>
        <div className="l-flow-hub">
          <svg className="l-flow-core" viewBox="0 0 40 40" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
            <path d="M5 11l9 7.5M5 20h8M5 29l9-7.5" />
            <circle cx="18" cy="20" r="4.5" />
            <circle cx="18" cy="20" r="1.4" fill="currentColor" stroke="none" />
            <path d="M22 16.5 33 6M25.5 6H33v7.5" />
          </svg>
          <span className="l-flow-hublabel">{flow.hub}</span>
        </div>
        <div className="l-flow-col l-flow-out">
          {flow.outputs.map((label, i) => (
            <div key={label} className="l-fchip l-fchip-out" data-flow-chip="out" style={{ "--i": 8 + i } as React.CSSProperties}>
              <svg className="l-fico-out" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round"><path d={OUTPUT_ICONS[i]} /></svg>
              <span className="l-flabel">{label}</span>
              <svg className="l-ftick" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
