"use client";

import Lenis from "lenis";
import { useLayoutEffect } from "react";

// One small engine for the landing page. The markup is server-rendered and
// fully readable without it; this only adds motion on top:
//   [data-reveal]            gets data-inview once it enters the viewport
//   [data-progress="exit"]   --p goes 0 -> 1 while the element scrolls out the top
//   [data-progress="through"] --p goes 0 -> 1 from entering at the bottom to leaving at the top
//   [data-progress="pin"]    --p over the sticky range; children [data-step-index] get data-active
//   [data-count]             counts up to its value once revealed
//   .l-glass                 --mx/--my follow the pointer for the hover light
// Reduced motion: no smoothing, no counting, no parallax; steps swap instantly.
// Without this script the steps render as a plain stacked list.

const clamp = (v: number) => (v < 0 ? 0 : v > 1 ? 1 : v);
const easeOutExpo = (t: number) => (t === 1 ? 1 : 1 - Math.pow(2, -10 * t));

export function LandingMotion({ locale }: { locale: string }) {
  useLayoutEffect(() => {
    const root = document.querySelector<HTMLElement>(".landing");
    if (!root) return;
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    root.dataset.motion = reduce ? "reduced" : "on";
    const numberFormat = new Intl.NumberFormat(locale === "ar" ? "ar-u-nu-latn" : "en-US");

    const lenis = reduce ? null : new Lenis({ lerp: 0.09, anchors: true, stopInertiaOnNavigate: true });

    // Reveals and counters.
    const counters = new Map<HTMLElement, number>();
    root.querySelectorAll<HTMLElement>("[data-count]").forEach((el) => {
      const target = Number(el.dataset.count);
      if (!reduce && Number.isFinite(target)) {
        counters.set(el, target);
        el.textContent = numberFormat.format(0);
      }
    });
    const countUp = (el: HTMLElement, target: number) => {
      const start = performance.now();
      const tick = (now: number) => {
        const t = clamp((now - start) / 1600);
        el.textContent = numberFormat.format(Math.round(target * easeOutExpo(t)));
        if (t < 1) requestAnimationFrame(tick);
      };
      requestAnimationFrame(tick);
    };
    const io = new IntersectionObserver((entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue;
        const el = entry.target as HTMLElement;
        el.dataset.inview = "";
        io.unobserve(el);
        el.querySelectorAll<HTMLElement>("[data-count]").forEach((c) => {
          const target = counters.get(c);
          if (target !== undefined) { counters.delete(c); countUp(c, target); }
        });
      }
    }, { rootMargin: "0px 0px -8% 0px", threshold: 0.12 });
    root.querySelectorAll("[data-reveal]").forEach((el) => io.observe(el));

    // Scroll-linked progress.
    const tracked = Array.from(root.querySelectorAll<HTMLElement>("[data-progress]"));
    const pins = tracked.filter((el) => el.dataset.progress === "pin");
    const stepItems = new Map(pins.map((pin) => [pin, Array.from(pin.querySelectorAll<HTMLElement>("[data-step-index]"))]));
    let lastY = -1;
    let lastH = -1;
    const update = (force = false) => {
      const y = window.scrollY;
      const vh = window.innerHeight;
      if (!force && y === lastY && vh === lastH) return;
      lastY = y;
      lastH = vh;
      for (const el of tracked) {
        const r = el.getBoundingClientRect();
        if (r.bottom < -vh || r.top > vh * 2) continue;
        const mode = el.dataset.progress;
        let p: number;
        if (mode === "exit") p = clamp(-r.top / Math.max(1, r.height));
        else if (mode === "pin") p = clamp(-r.top / Math.max(1, r.height - vh));
        else p = clamp((vh - r.top) / (vh + r.height));
        el.style.setProperty("--p", p.toFixed(4));
        const items = stepItems.get(el);
        if (items && items.length) {
          const n = new Set(items.map((i) => i.dataset.stepIndex)).size;
          const active = Math.min(n - 1, Math.floor(p * n));
          el.dataset.step = String(active);
          for (const item of items) {
            const i = Number(item.dataset.stepIndex);
            item.dataset.active = String(i === active);
            item.style.setProperty("--fill", clamp(p * n - i).toFixed(3));
          }
        }
      }
    };

    // Step buttons jump to the middle of their slice of the pinned range.
    const onClick = (event: MouseEvent) => {
      const button = (event.target as HTMLElement).closest<HTMLElement>("[data-step-go]");
      if (!button) return;
      const pin = button.closest<HTMLElement>("[data-progress='pin']");
      if (!pin) return;
      const n = Number(pin.dataset.steps) || 1;
      const i = Number(button.dataset.stepGo);
      const range = pin.offsetHeight - window.innerHeight;
      const top = pin.getBoundingClientRect().top + window.scrollY + range * ((i + 0.5) / n);
      if (lenis) lenis.scrollTo(top, { duration: 1.1 });
      else window.scrollTo({ top });
    };
    root.addEventListener("click", onClick);

    // Pointer light on glass cards and a soft parallax target for the hero.
    const hero = root.querySelector<HTMLElement>(".l-hero");
    let px = 0, py = 0, tx = 0, ty = 0;
    const onPointer = (event: PointerEvent) => {
      if (event.pointerType !== "mouse") return;
      const card = (event.target as HTMLElement).closest<HTMLElement>(".l-glass, [data-glow]");
      if (card) {
        const r = card.getBoundingClientRect();
        card.style.setProperty("--mx", (event.clientX - r.left).toFixed(0) + "px");
        card.style.setProperty("--my", (event.clientY - r.top).toFixed(0) + "px");
      }
      tx = (event.clientX / window.innerWidth) * 2 - 1;
      ty = (event.clientY / window.innerHeight) * 2 - 1;
    };
    if (!reduce) root.addEventListener("pointermove", onPointer, { passive: true });

    let frame = 0;
    const loop = (time: number) => {
      lenis?.raf(time);
      update();
      if (hero && (Math.abs(tx - px) > 0.001 || Math.abs(ty - py) > 0.001)) {
        px += (tx - px) * 0.06;
        py += (ty - py) * 0.06;
        hero.style.setProperty("--px", px.toFixed(4));
        hero.style.setProperty("--py", py.toFixed(4));
      }
      frame = requestAnimationFrame(loop);
    };
    update(true);
    frame = requestAnimationFrame(loop);
    const onResize = () => update(true);
    window.addEventListener("resize", onResize);

    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("resize", onResize);
      root.removeEventListener("click", onClick);
      root.removeEventListener("pointermove", onPointer);
      io.disconnect();
      lenis?.destroy();
      delete root.dataset.motion;
    };
  }, [locale]);
  return null;
}
