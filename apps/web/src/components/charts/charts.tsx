"use client";

import { EChart, alpha, tooltipStyle, type ChartTheme } from "./echart";
import { formatValue } from "@/lib/format";
import type { Locale } from "@/i18n/config";

type Point = { period: string; value: string | null; is_projection: boolean };
type Unit = "usd" | "percent" | "people" | "count" | "per_100_people";

const ease = "cubicOut" as const;
const anim = (t: ChartTheme, delay = 0) => ({ animation: !t.reduce, animationDuration: 1700, animationEasing: ease, animationDelay: delay });

// Time runs left to right in both languages. Missing values break the line;
// projected years use a dashed segment and are named in the tooltip.
export function TrendChart({ points, unit, locale, label, projectionLabel }: { points: Point[]; unit: Unit; locale: Locale; label: string; projectionLabel: string }) {
  const num = points.map((p) => (p.value === null || !Number.isFinite(Number(p.value)) ? null : Number(p.value)));
  const known = num.filter((v): v is number => v !== null);
  if (known.length < 2) return null;
  const periods = points.map((p) => p.period);
  const firstProj = points.findIndex((p, i) => p.is_projection && num[i] !== null);
  const actual = num.map((v, i) => (firstProj >= 0 && i > firstProj - 1 && points[i].is_projection ? null : v));
  const projected = firstProj < 0 ? null : num.map((v, i) => (i >= firstProj - 1 ? v : null));
  const first = periods[num.findIndex((v) => v !== null)];
  const last = periods[num.findLastIndex((v) => v !== null)];
  const fmt = (v: number) => formatValue(String(v), unit, locale) ?? "";

  const build = (t: ChartTheme) => {
    const line = (data: (number | null)[], dashed: boolean) => ({
      type: "line", data, smooth: 0.35, connectNulls: false, showSymbol: false, symbol: "circle", symbolSize: 9,
      lineStyle: { width: 2.4, color: t.accent, type: dashed ? [5, 5] : "solid", shadowBlur: 18, shadowColor: alpha(t.accent, 0.6) },
      itemStyle: { color: t.accent, borderColor: t.surface, borderWidth: 2 },
      emphasis: { focus: "none", scale: 1.4 },
      areaStyle: dashed ? undefined : {
        color: { type: "linear", x: 0, y: 0, x2: 0, y2: 1, colorStops: [{ offset: 0, color: alpha(t.accent, 0.32) }, { offset: 1, color: alpha(t.accent, 0) }] },
      },
      z: dashed ? 1 : 2,
    });
    return {
      ...anim(t),
      grid: { left: 6, right: 10, top: 14, bottom: 26, containLabel: true },
      tooltip: {
        trigger: "axis", ...tooltipStyle(t),
        axisPointer: { type: "line", lineStyle: { color: alpha(t.accent, 0.5), width: 1 } },
        formatter: (items: { dataIndex: number }[]) => {
          const i = items[0]?.dataIndex ?? 0;
          if (num[i] === null) return "";
          const tag = points[i].is_projection ? ` <span style="color:${t.muted}">· ${projectionLabel}</span>` : "";
          return `<div style="font-size:12px;color:${t.muted}">${periods[i]}${tag}</div><div style="font-size:17px;font-weight:500;margin-top:2px">${fmt(num[i])}</div>`;
        },
      },
      xAxis: {
        type: "category", data: periods, boundaryGap: false,
        axisLine: { lineStyle: { color: t.line } }, axisTick: { show: false },
        axisLabel: { color: t.muted, fontFamily: t.font, fontSize: 11, interval: Math.max(0, Math.ceil(periods.length / 5) - 1), hideOverlap: true },
      },
      yAxis: {
        type: "value", scale: true, splitNumber: 3,
        splitLine: { lineStyle: { color: t.line, type: [3, 4] } },
        axisLabel: { color: t.muted, fontFamily: t.font, fontSize: 11, formatter: (v: number) => new Intl.NumberFormat(locale === "ar" ? "ar-u-nu-latn" : "en-US", { notation: "compact", maximumFractionDigits: 1 }).format(v) },
      },
      series: projected ? [line(actual, false), line(projected, true)] : [line(actual, false)],
    };
  };
  return <EChart build={build} className="echart-trend" label={`${label} ${first}–${last}${projected ? " (" + projectionLabel + ")" : ""}`} />;
}

// Mapped places per category, largest first. The table beside it carries the
// same numbers for assistive tech and for copying.
export function RankingBars({ items, locale, label }: { items: { name: string; count: number }[]; locale: Locale; label: string }) {
  const rows = [...items].sort((a, b) => a.count - b.count);
  const rtl = locale === "ar";
  const nf = new Intl.NumberFormat(rtl ? "ar-u-nu-latn" : "en-US");
  const build = (t: ChartTheme) => ({
    ...anim(t),
    grid: { left: rtl ? 54 : 8, right: rtl ? 8 : 54, top: 4, bottom: 4, containLabel: true },
    tooltip: { trigger: "item", ...tooltipStyle(t), formatter: (p: { name: string; value: number }) => `${p.name}<br/><b style="font-size:16px">${nf.format(p.value)}</b>` },
    xAxis: { type: "value", inverse: rtl, show: false },
    yAxis: {
      type: "category", data: rows.map((r) => r.name), position: rtl ? "right" : "left",
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: t.muted, fontFamily: t.font, fontSize: 12, margin: 14 },
    },
    series: [{
      type: "bar", data: rows.map((r) => r.count), barWidth: 12, showBackground: true,
      backgroundStyle: { color: alpha(t.accent, 0.06), borderRadius: 99 },
      itemStyle: {
        borderRadius: 99, shadowBlur: 14, shadowColor: alpha(t.accent, 0.45),
        color: { type: "linear", x: rtl ? 1 : 0, y: 0, x2: rtl ? 0 : 1, y2: 0, colorStops: [{ offset: 0, color: alpha(t.accent, 0.35) }, { offset: 1, color: t.accent }] },
      },
      label: { show: true, position: rtl ? "left" : "right", color: t.ink, fontFamily: t.font, fontSize: 12, fontWeight: 500, formatter: (p: { value: number }) => nf.format(p.value) },
      animationDelay: (i: number) => (rows.length - i) * 70,
    }],
  });
  return <EChart build={build} className="echart-bars" label={label} />;
}

// Source registry by review status.
export function StatusDonut({ slices, total, totalLabel, label }: { slices: { name: string; value: number; tone: "accent" | "caution" | "muted" }[]; total: string; totalLabel: string; label: string }) {
  const build = (t: ChartTheme) => {
    const tone = (k: string, i: number) => (k === "accent" ? t.accent : k === "caution" ? getComputedStyle(document.documentElement).getPropertyValue("--caution").trim() : alpha(t.muted, 0.35 + 0.15 * (i % 3)));
    return {
      ...anim(t),
      tooltip: { trigger: "item", ...tooltipStyle(t), formatter: (p: { name: string; value: number }) => `${p.name}<br/><b style="font-size:16px">${p.value}</b>` },
      series: [{
        type: "pie", radius: ["68%", "86%"], padAngle: 3, startAngle: 90,
        itemStyle: { borderRadius: 8, shadowBlur: 16, shadowColor: alpha(t.accent, 0.25) },
        label: { show: false }, emphasis: { scale: true, scaleSize: 6 },
        data: slices.map((s, i) => ({ name: s.name, value: s.value, itemStyle: { color: tone(s.tone, i) } })),
        animationType: "expansion",
      }],
    };
  };
  return (
    <div className="donut">
      <EChart build={build} className="echart-donut" label={label} />
      <div className="donut-center" aria-hidden="true"><bdi>{total}</bdi><span>{totalLabel}</span></div>
    </div>
  );
}
