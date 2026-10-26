// Shared by the hero canvases: read the landing accent as an "r,g,b" triple and
// re-read it when the theme changes (explicit toggle or the OS preference).

export function parseColor(value: string): string {
  const hex = value.trim().replace("#", "");
  const full = hex.length === 3 ? hex.split("").map((c) => c + c).join("") : hex.slice(0, 6);
  const n = parseInt(full, 16);
  return Number.isNaN(n) ? "201,214,227" : `${(n >> 16) & 255},${(n >> 8) & 255},${n & 255}`;
}

export function readAccent(from: Element): string {
  const host = from.closest<HTMLElement>(".landing") ?? document.documentElement;
  return parseColor(getComputedStyle(host).getPropertyValue("--l-accent"));
}

export function watchTheme(onChange: () => void): () => void {
  const observer = new MutationObserver(onChange);
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
  const scheme = window.matchMedia("(prefers-color-scheme: dark)");
  scheme.addEventListener("change", onChange);
  return () => { observer.disconnect(); scheme.removeEventListener("change", onChange); };
}
