import { useId } from "react";
import "./idea-spark.css";

// The landing hero's synthesis core, drawn as SVG so it can sit anywhere in
// the app: three counter-rotating dotted rings, a tick ring, a pulsing glow
// and the inputs-to-insight glyph. Decorative only; it is not an icon.

const C = 100;
const R = 62;
const rings = ([[1, 48], [0.78, 36], [0.58, 26]] as const).map(([rf, n]) =>
  Array.from({ length: n }, (_, i) => {
    const a = (i / n) * Math.PI * 2;
    const f = (v: number) => Number(v.toFixed(2));
    return { x: f(C + Math.cos(a) * R * rf), y: f(C + Math.sin(a) * R * rf), o: f(0.35 + 0.45 * ((Math.sin(a * 3) + 1) / 2)) };
  }),
);
const ticks = Array.from({ length: 90 }, (_, i) => {
  const a = (i / 90) * Math.PI * 2;
  const r0 = R * 1.18;
  const l = i % 5 ? 3 : 7;
  const f = (n: number) => n.toFixed(2);
  return `M${f(C + Math.cos(a) * r0)} ${f(C + Math.sin(a) * r0)}L${f(C + Math.cos(a) * (r0 + l))} ${f(C + Math.sin(a) * (r0 + l))}`;
}).join("");

export function IdeaSpark({ active = false, size = 160 }: { active?: boolean; size?: number }) {
  // Unique ids keep gradients separate when several cores share a page.
  const id = useId();
  return (
    <svg className={"idea-spark" + (active ? " is-active" : "")} width={size} height={size} viewBox="0 0 200 200" aria-hidden="true">
      <defs>
        <radialGradient id={id + "glow"}>
          <stop offset="0%" stopColor="var(--brand)" stopOpacity=".5" />
          <stop offset="100%" stopColor="var(--brand)" stopOpacity="0" />
        </radialGradient>
      </defs>
      <circle className="idea-glow" cx={C} cy={C} r={R * 0.62} fill={`url(#${id}glow)`} />
      <circle className="idea-thin" cx={C} cy={C} r={R * 1.12} />
      <path className="idea-ticks" d={ticks} />
      {rings.map((dots, k) => (
        <g key={k} className={"idea-ring idea-ring-" + k}>
          {dots.map((d, i) => <circle key={i} cx={d.x} cy={d.y} r="1.5" opacity={d.o} />)}
        </g>
      ))}
      <g className="idea-core" transform="translate(72 72) scale(1.4)">
        <path d="M5 11l9 7.5M5 20h8M5 29l9-7.5" />
        <circle cx="18" cy="20" r="4.5" />
        <circle cx="18" cy="20" r="1.4" className="idea-core-dot" />
        <path d="M22 16.5 33 6M25.5 6H33v7.5" />
      </g>
    </svg>
  );
}
