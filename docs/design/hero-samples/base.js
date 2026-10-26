// Demo chrome (theme + language toggles) and a small canvas runner shared by the samples.
const COPY = {
  en: { dir: "ltr", pilot: "Lebanon pilot", preview: "Early research preview", top: "Know the market.", pre: "Then test the ", hl: "idea", post: ".",
    lead: "A clear starting point for your next business. Explore source-linked market context for Lebanon, Saudi Arabia and the UAE, then test your idea in a private validation workspace.",
    cta: "Start free", ghost: "Explore Lebanon", trust: ["Source-linked market context", "Arabic and English", "Private by default", "No card needed"] },
  ar: { dir: "rtl", pilot: "تجربة لبنان", preview: "معاينة بحثية أولية", top: "افهم السوق.", pre: "ثم اختبر ", hl: "فكرتك", post: ".",
    lead: "نقطة بداية واضحة لمشروعك القادم. استكشف سياق السوق في لبنان والسعودية والإمارات، مع مصادر يمكنك مراجعتها، ثم اختبر فكرتك في مساحة عمل خاصة.",
    cta: "ابدأ مجاناً", ghost: "استكشف سوق لبنان", trust: ["سياق سوق مرتبط بمصادره", "العربية والإنجليزية", "خاص افتراضياً", "لا حاجة إلى بطاقة"] },
};
const store = { get: (k) => { try { return localStorage.getItem(k); } catch { return null; } }, set: (k, v) => { try { localStorage.setItem(k, v); } catch {} } };
const root = document.documentElement;
const ARROW = '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>';

function renderCopy(lang) {
  const c = COPY[lang];
  root.lang = lang; root.dir = c.dir;
  document.querySelector(".content").innerHTML = `
    <p class="eyebrow"><span class="chip"><span class="dot"></span>${c.pilot}</span>${c.preview}</p>
    <h1>${c.top}<br>${c.pre}<em>${c.hl}</em>${c.post}</h1>
    <p class="lead">${c.lead}</p>
    <div class="actions"><a class="btn primary" href="#">${c.cta}<span class="arr">${ARROW}</span></a><a class="btn" href="#">${c.ghost}</a></div>
    <ul class="trust">${c.trust.map((t) => `<li>${t}</li>`).join("")}</ul>`;
  document.querySelectorAll("[data-lang]").forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.lang === lang)));
  window.dispatchEvent(new Event("hero:resize"));
}
function setTheme(t) {
  root.dataset.theme = t; store.set("hero-theme", t);
  document.querySelectorAll("[data-theme-set]").forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.themeSet === t)));
  window.dispatchEvent(new Event("hero:theme"));
}
document.querySelectorAll("[data-lang]").forEach((b) => b.addEventListener("click", () => { store.set("hero-lang", b.dataset.lang); renderCopy(b.dataset.lang); }));
document.querySelectorAll("[data-theme-set]").forEach((b) => b.addEventListener("click", () => setTheme(b.dataset.themeSet)));
setTheme(store.get("hero-theme") || "dark");
renderCopy(store.get("hero-lang") || "en");

// Canvas runner: handles DPR, resize, pointer (normalised to canvas), pause when hidden/offscreen,
// reduced motion (renders a single still frame), and the theme colour.
window.heroCanvas = function (canvas, draw, opts = {}) {
  const ctx = canvas.getContext("2d");
  const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const s = { w: 0, h: 0, dpr: 1, t: 0, dt: 0, mx: 0.5, my: 0.5, px: 0.5, py: 0.5, rgb: "201,214,227", dark: true, tx: -1, ty: -1, pointerIn: false };
  const readTheme = () => { s.rgb = getComputedStyle(root).getPropertyValue("--rgb").trim() || s.rgb; s.dark = root.dataset.theme !== "light"; };
  const resize = () => {
    const r = canvas.getBoundingClientRect(); s.dpr = Math.min(devicePixelRatio || 1, opts.maxDpr || 2);
    s.w = r.width; s.h = r.height; canvas.width = Math.round(r.width * s.dpr); canvas.height = Math.round(r.height * s.dpr);
    ctx.setTransform(s.dpr, 0, 0, s.dpr, 0, 0); opts.onResize && opts.onResize(s, ctx);
  };
  addEventListener("resize", resize); addEventListener("hero:resize", resize);
  addEventListener("hero:theme", () => { readTheme(); if (reduce) draw(ctx, s); });
  addEventListener("pointermove", (e) => { const r = canvas.getBoundingClientRect(); s.tx = (e.clientX - r.left) / r.width; s.ty = (e.clientY - r.top) / r.height; s.pointerIn = true; }, { passive: true });
  document.addEventListener("pointerleave", () => { s.pointerIn = false; });
  readTheme(); resize();
  let raf = 0, last = performance.now(), visible = true;
  new IntersectionObserver(([e]) => { visible = e.isIntersecting; }).observe(canvas);
  const frame = (now) => {
    raf = requestAnimationFrame(frame);
    if (!visible || document.hidden) { last = now; return; }
    s.dt = Math.min(0.05, (now - last) / 1000); last = now; s.t += s.dt;
    if (s.tx >= 0) { s.px += (s.tx - s.px) * 0.07; s.py += (s.ty - s.py) * 0.07; s.mx = s.px; s.my = s.py; }
    draw(ctx, s);
  };
  if (reduce) { s.t = opts.stillTime ?? 4; draw(ctx, s); } else raf = requestAnimationFrame(frame);
};

// Sample switcher, built from one list so every page stays in sync.
(function () {
  const pages = [["1-contour", "1 Contour"], ["2-constellation", "2 Constellation"], ["3-aurora", "3 Aurora"], ["4-heatgrid", "4 Heat grid"], ["5-flow", "5 Flow"], ["6-horizon", "6 Horizon"], ["7-radar", "7 Radar"], ["8-ridges", "8 Ridges"], ["9-dataflow", "9 Data flow"]];
  const nav = document.querySelector(".demo-nav"); if (!nav) return;
  const here = location.pathname.split("/").pop();
  for (const [f, label] of pages) { const a = document.createElement("a"); a.href = f + ".html"; a.textContent = label; if (here === f + ".html") a.setAttribute("aria-current", "page"); nav.append(a); }
})();
