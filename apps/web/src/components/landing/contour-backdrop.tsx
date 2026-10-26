"use client";

import { useEffect, useRef } from "react";
import { readAccent, watchTheme } from "./canvas-color";

// Decorative terrain for the hero: contour lines traced over a slowly drifting
// field (marching squares). Purely visual, so it carries no data and no claims.
// The server markup is an empty canvas; without JS the glow layers still show.
// Reduced motion draws a single still frame. Drawing pauses when the hero is
// off screen or the tab is hidden.

const CELL = 14;
const LEVELS = 15;
// Marching-squares edges: 0 top, 1 right, 2 bottom, 3 left.
const SEGMENTS: Record<number, number[][]> = {
  1: [[3, 2]], 2: [[2, 1]], 3: [[3, 1]], 4: [[0, 1]], 5: [[0, 3], [2, 1]], 6: [[0, 2]], 7: [[0, 3]],
  8: [[0, 3]], 9: [[0, 2]], 10: [[0, 1], [3, 2]], 11: [[0, 1]], 12: [[3, 1]], 13: [[2, 1]], 14: [[3, 2]],
};

export function ContourBackdrop() {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = ref.current;
    const ctx = canvas?.getContext("2d");
    if (!canvas || !ctx) return;
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

    let w = 0, h = 0, cols = 0, rows = 0, cw = 0, ch = 0;
    let field = new Float32Array(0);
    let rgb = "201,214,227";
    let mx = 0.5, my = 0.5, tx = 0.5, ty = 0.5, pointerIn = false;
    let time = reduce ? 4 : 0;
    let visible = true;
    let frame = 0;
    let last = performance.now();

    const readColor = () => { rgb = readAccent(canvas); };
    const resize = () => {
      const r = canvas.getBoundingClientRect();
      const dpr = Math.min(window.devicePixelRatio || 1, 1.5);
      w = r.width; h = r.height;
      canvas.width = Math.round(w * dpr); canvas.height = Math.round(h * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      cols = Math.max(1, Math.ceil(w / CELL)); rows = Math.max(1, Math.ceil(h / CELL));
      cw = w / cols; ch = h / rows;
      field = new Float32Array((cols + 1) * (rows + 1));
      draw();
    };

    const draw = () => {
      const t = time * 0.12;
      const stride = cols + 1;
      for (let j = 0; j <= rows; j++) {
        for (let i = 0; i <= cols; i++) {
          const x = (i / cols) * 3.2, y = (j / rows) * 2.2;
          let v = Math.sin(x * 1.7 + t * 1.1) * 0.5 + Math.sin(y * 2.3 - t * 0.9 + x * 0.6) * 0.45
            + Math.sin((x + y) * 2.9 + t * 1.6) * 0.28 + Math.sin(x * 4.1 - y * 1.3 - t * 1.9) * 0.14;
          const dx = i / cols - mx, dy = (j / rows - my) * (h / w);
          v += 1.15 * Math.exp(-(dx * dx + dy * dy) * 38) * (pointerIn ? 1 : 0.35);
          field[j * stride + i] = v;
        }
      }
      ctx.clearRect(0, 0, w, h);
      ctx.lineCap = "round";
      for (let k = 0; k < LEVELS; k++) {
        const level = -1.1 + k * (2.6 / LEVELS), major = k % 4 === 0;
        ctx.strokeStyle = `rgba(${rgb},${major ? 0.7 : 0.32})`;
        ctx.lineWidth = major ? 1.4 : 0.9;
        ctx.beginPath();
        for (let j = 0; j < rows; j++) {
          for (let i = 0; i < cols; i++) {
            const a = field[j * stride + i], b = field[j * stride + i + 1];
            const c = field[(j + 1) * stride + i + 1], d = field[(j + 1) * stride + i];
            const idx = (a > level ? 8 : 0) | (b > level ? 4 : 0) | (c > level ? 2 : 0) | (d > level ? 1 : 0);
            const segs = SEGMENTS[idx];
            if (!segs) continue;
            const x0 = i * cw, y0 = j * ch;
            const point = (edge: number): [number, number] =>
              edge === 0 ? [x0 + cw * (level - a) / (b - a), y0]
              : edge === 1 ? [x0 + cw, y0 + ch * (level - b) / (c - b)]
              : edge === 2 ? [x0 + cw * (level - d) / (c - d), y0 + ch]
              : [x0, y0 + ch * (level - a) / (d - a)];
            for (const [e1, e2] of segs) {
              const p = point(e1), q = point(e2);
              ctx.moveTo(p[0], p[1]); ctx.lineTo(q[0], q[1]);
            }
          }
        }
        ctx.stroke();
      }
    };

    const loop = (now: number) => {
      frame = requestAnimationFrame(loop);
      if (!visible || document.hidden) { last = now; return; }
      time += Math.min(0.05, (now - last) / 1000); last = now;
      mx += (tx - mx) * 0.07; my += (ty - my) * 0.07;
      draw();
    };

    const onPointer = (event: PointerEvent) => {
      if (event.pointerType !== "mouse") return;
      const r = canvas.getBoundingClientRect();
      tx = (event.clientX - r.left) / r.width; ty = (event.clientY - r.top) / r.height;
      pointerIn = event.clientY >= r.top && event.clientY <= r.bottom;
    };

    readColor();
    resize();
    const resizeObserver = new ResizeObserver(resize);
    resizeObserver.observe(canvas);
    const intersection = new IntersectionObserver(([entry]) => { visible = entry.isIntersecting; });
    intersection.observe(canvas);
    const stopTheme = watchTheme(() => { readColor(); if (reduce) draw(); });
    if (!reduce) {
      window.addEventListener("pointermove", onPointer, { passive: true });
      frame = requestAnimationFrame(loop);
    }

    return () => {
      cancelAnimationFrame(frame);
      resizeObserver.disconnect(); intersection.disconnect(); stopTheme();
      window.removeEventListener("pointermove", onPointer);
    };
  }, []);

  return <canvas ref={ref} className="l-contour" />;
}
