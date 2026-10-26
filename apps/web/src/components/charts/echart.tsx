"use client";

import { useEffect, useRef } from "react";
import * as echarts from "echarts/core";
import { BarChart, LineChart, PieChart } from "echarts/charts";
import { GridComponent, TooltipComponent } from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";

// Only the pieces the public pages draw, so the bundle stays small.
echarts.use([LineChart, BarChart, PieChart, GridComponent, TooltipComponent, CanvasRenderer]);

export type ChartTheme = {
  accent: string; ink: string; muted: string; line: string; surface: string; font: string; reduce: boolean;
};

// Colours come from the page's CSS tokens, so charts follow the theme and
// the brand accent without their own palette.
function readTheme(el: HTMLElement): ChartTheme {
  const css = getComputedStyle(el);
  const v = (name: string) => css.getPropertyValue(name).trim();
  return {
    accent: v("--brand"), ink: v("--ink"), muted: v("--muted"), line: v("--line"), surface: v("--surface"),
    font: getComputedStyle(document.body).fontFamily,
    reduce: window.matchMedia("(prefers-reduced-motion: reduce)").matches,
  };
}

// Appends a two-digit alpha to a #rrggbb token.
export const alpha = (hex: string, a: number) => hex + Math.round(a * 255).toString(16).padStart(2, "0");

export function tooltipStyle(t: ChartTheme) {
  return {
    backgroundColor: alpha(t.surface, 0.92), borderColor: t.line, borderWidth: 1, padding: [10, 14],
    textStyle: { color: t.ink, fontFamily: t.font, fontSize: 13 },
    extraCssText: "border-radius:12px;backdrop-filter:blur(12px);box-shadow:0 18px 40px -18px #000c;",
  };
}

// Mounts an ECharts instance that builds its option from the current theme,
// starts animating once it scrolls into view and rebuilds on theme changes.
export function EChart({ build, label, className }: { build: (t: ChartTheme) => echarts.EChartsCoreOption; label: string; className?: string }) {
  const ref = useRef<HTMLDivElement>(null);
  const buildRef = useRef(build);
  useEffect(() => { buildRef.current = build; });

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    let chart: echarts.ECharts | null = null;
    const render = () => {
      chart ??= echarts.init(el, undefined, { renderer: "canvas" });
      chart.setOption(buildRef.current(readTheme(el)), true);
    };
    const io = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting)) { render(); io.disconnect(); }
    }, { rootMargin: "0px 0px -10% 0px" });
    io.observe(el);
    const ro = new ResizeObserver(() => chart?.resize());
    ro.observe(el);
    const themeWatch = new MutationObserver(() => chart && render());
    themeWatch.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
    const media = window.matchMedia("(prefers-color-scheme: dark)");
    const onMedia = () => chart && render();
    media.addEventListener("change", onMedia);
    return () => {
      io.disconnect(); ro.disconnect(); themeWatch.disconnect();
      media.removeEventListener("change", onMedia);
      chart?.dispose();
    };
  }, []);

  return <div ref={ref} className={"echart " + (className ?? "")} role="img" aria-label={label} dir="ltr" />;
}
