// Decorative, original artwork for the landing page. Pure SVG animated by
// landing.css; every piece is aria-hidden and carries no data or claims.

// A seamless sine-like ribbon: period 600, drawn over 2400 so a -600px
// translate loops without a seam.
function wave(y: number, amp: number, phase = 0) {
  let d = `M${-600 + phase} ${y}`;
  for (let x = -600 + phase; x < 2400; x += 600) {
    d += ` C${x + 150} ${y - amp} ${x + 150} ${y - amp} ${x + 300} ${y} S${x + 450} ${y + amp} ${x + 600} ${y}`;
  }
  return d;
}

export function SilkBackdrop() {
  const ribbons = [
    { y: 190, amp: 70, w: 70, o: 0.16, cls: "s1" },
    { y: 210, amp: 90, w: 2, o: 0.55, cls: "s2" },
    { y: 230, amp: 60, w: 34, o: 0.22, cls: "s3" },
    { y: 250, amp: 100, w: 1.4, o: 0.4, cls: "s4" },
    { y: 270, amp: 80, w: 1, o: 0.35, cls: "s5" },
  ];
  return (
    <svg className="l-silk" viewBox="0 0 1200 400" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <defs>
        <linearGradient id="silk-g" x1="0" x2="1">
          <stop offset="0" stopColor="var(--l-accent)" stopOpacity="0" />
          <stop offset=".45" stopColor="var(--l-accent)" />
          <stop offset="1" stopColor="var(--l-neon)" stopOpacity=".2" />
        </linearGradient>
      </defs>
      {ribbons.map((r) => (
        <path key={r.cls} className={"l-silk-" + r.cls} d={wave(r.y, r.amp)} stroke="url(#silk-g)" strokeWidth={r.w} strokeOpacity={r.o} fill="none" strokeLinecap="round" />
      ))}
    </svg>
  );
}

export function StepArt({ index, outcomes }: { index: number; outcomes: string[] }) {
  if (index === 0) {
    return (
      <svg className="l-art l-art-radar" viewBox="0 0 400 260" aria-hidden="true">
        <defs>
          <linearGradient id="radar-g" x1="0" y1="0" x2="1" y2="0">
            <stop offset="0" stopColor="var(--l-neon)" stopOpacity="0" />
            <stop offset="1" stopColor="var(--l-neon)" stopOpacity=".55" />
          </linearGradient>
        </defs>
        <g transform="translate(200 130)">
          {[36, 72, 108].map((r) => <circle key={r} r={r} className="l-art-line" />)}
          <path d="M-118 0H118M0 -118V118" className="l-art-line l-art-faint" />
          <g className="l-radar-sweep"><path d="M0 0L108 0A108 108 0 0 0 76.4 -76.4Z" fill="url(#radar-g)" /></g>
          {[[48, -40], [-62, -22], [24, 64], [-30, 58], [82, 30]].map(([x, y], i) => (
            <g key={i} className="l-blip" style={{ "--i": i } as React.CSSProperties} transform={`translate(${x} ${y})`}>
              <circle r="9" className="l-blip-ring" />
              <circle r="3.5" className="l-blip-dot" />
            </g>
          ))}
        </g>
      </svg>
    );
  }
  if (index === 1) {
    return (
      <svg className="l-art l-art-evidence" viewBox="0 0 400 260" aria-hidden="true">
        <g className="l-ev-claim">
          <rect x="34" y="96" width="120" height="68" rx="12" className="l-art-card l-art-card-strong" />
          <rect x="50" y="114" width="70" height="7" rx="3.5" className="l-art-bar l-art-bar-strong" />
          <rect x="50" y="130" width="88" height="6" rx="3" className="l-art-bar" />
          <rect x="50" y="143" width="54" height="6" rx="3" className="l-art-bar" />
        </g>
        {[40, 110, 180].map((y, i) => (
          <g key={y} className="l-ev-card" style={{ "--i": i } as React.CSSProperties}>
            <path d={`M154 130 C200 130 200 ${y + 22} 236 ${y + 22}`} className="l-ev-link" />
            <rect x="236" y={y} width="132" height="44" rx="10" className="l-art-card" />
            <circle cx="256" cy={y + 22} r="7" className={i === 2 ? "l-ev-against" : "l-ev-for"} />
            <rect x="272" y={y + 14} width="76" height="6" rx="3" className="l-art-bar" />
            <rect x="272" y={y + 25} width="50" height="5" rx="2.5" className="l-art-bar l-art-faint" />
          </g>
        ))}
      </svg>
    );
  }
  if (index === 2) {
    return (
      <svg className="l-art l-art-validate" viewBox="0 0 400 260" aria-hidden="true">
        <g transform="translate(118 130)">
          <circle r="66" className="l-art-line" />
          <circle r="66" className="l-val-ring" pathLength={100} transform="rotate(-90)" />
          <path d="M-22 2 L-6 18 L26 -16" className="l-val-tick" pathLength={100} />
        </g>
        {[78, 122, 166].map((y, i) => (
          <g key={y} className="l-val-row" style={{ "--i": i } as React.CSSProperties}>
            <rect x="220" y={y - 15} width="150" height="30" rx="8" className="l-art-card" />
            <rect x="231" y={y - 7} width="14" height="14" rx="4" className="l-val-box" />
            <path d={`M234 ${y} l3 3 l5 -6`} className="l-val-check" pathLength={100} />
            <rect x="254" y={y - 3} width={i === 1 ? 70 : 92} height="6" rx="3" className="l-art-bar" />
          </g>
        ))}
      </svg>
    );
  }
  return (
    <div className="l-art l-art-decide" aria-hidden="true">
      <svg viewBox="0 0 400 260">
        <circle cx="52" cy="130" r="10" className="l-dec-node l-dec-start" />
        {["M62 130 C150 130 170 58 262 58", "M62 130 H262", "M62 130 C150 130 170 202 262 202"].map((d, i) => (
          <g key={i}>
            <path d={d} className="l-art-line" />
            <path d={d} className="l-dec-comet" pathLength={100} style={{ "--i": i } as React.CSSProperties} />
            <circle cx="268" cy={[58, 130, 202][i]} r="6" className="l-dec-node" />
          </g>
        ))}
      </svg>
      <ul className="l-dec-labels">
        {outcomes.map((o) => <li key={o}>{o}</li>)}
      </ul>
    </div>
  );
}

export function PrincipleArt({ index }: { index: number }) {
  if (index === 0) {
    return (
      <svg className="l-pa l-pa-link" viewBox="0 0 160 120" aria-hidden="true">
        <rect x="18" y="26" width="52" height="68" rx="8" className="l-art-card l-art-card-strong" />
        <rect x="28" y="40" width="30" height="5" rx="2.5" className="l-art-bar l-art-bar-strong" />
        <rect x="28" y="52" width="32" height="4" rx="2" className="l-art-bar" />
        <rect x="28" y="62" width="22" height="4" rx="2" className="l-art-bar" />
        {[30, 60, 90].map((y) => <path key={y} d={`M70 60 C100 60 100 ${y} 126 ${y}`} className="l-ev-link" />)}
        {[30, 60, 90].map((y) => <circle key={y} cx="132" cy={y} r="6" className="l-ev-for" />)}
      </svg>
    );
  }
  if (index === 1) {
    return (
      <svg className="l-pa l-pa-lang" viewBox="0 0 160 120" aria-hidden="true">
        <ellipse cx="80" cy="60" rx="58" ry="26" className="l-art-line" />
        <g className="l-pa-orbit">
          <g className="l-pa-glyph"><rect x="12" y="40" width="40" height="40" rx="10" className="l-art-card l-art-card-strong" /><text x="32" y="68" textAnchor="middle" className="l-pa-text" lang="ar">ع</text></g>
          <g className="l-pa-glyph"><rect x="108" y="40" width="40" height="40" rx="10" className="l-art-card l-art-card-strong" /><text x="128" y="67" textAnchor="middle" className="l-pa-text">A</text></g>
        </g>
        <circle cx="80" cy="60" r="5" className="l-blip-dot" />
      </svg>
    );
  }
  if (index === 2) {
    return (
      <svg className="l-pa l-pa-ai" viewBox="0 0 160 120" aria-hidden="true">
        <path d="M44 22h-12v12M116 22h12v12M44 98h-12v-12M116 98h12v-12" className="l-pa-brackets" />
        <path d="M80 30 C82 52 88 58 110 60 C88 62 82 68 80 90 C78 68 72 62 50 60 C72 58 78 52 80 30Z" className="l-pa-spark" />
      </svg>
    );
  }
  return (
    <svg className="l-pa l-pa-lock" viewBox="0 0 160 120" aria-hidden="true">
      <circle cx="80" cy="62" r="34" className="l-pa-pulse" />
      <circle cx="80" cy="62" r="34" className="l-pa-pulse l-pa-pulse-2" />
      <rect x="60" y="56" width="40" height="32" rx="8" className="l-art-card l-art-card-strong" />
      <path d="M68 56v-8a12 12 0 0 1 24 0v8" className="l-pa-shackle" />
      <circle cx="80" cy="71" r="4" className="l-blip-dot" />
    </svg>
  );
}
