import { useId } from "react";

// Where the light sits in the 320×200 scene and which way the plate's shadow falls.
const SETUPS: Record<string, { lx: number; ly: number; dx: number; dy: number; stretch: number; label: string }> = {
  upper_right: { lx: 296, ly: 18, dx: -22, dy: 10, stretch: 1.1, label: "Đèn chéo từ trên bên phải, bóng đổ sang trái" },
  top: { lx: 160, ly: 4, dx: 0, dy: 6, stretch: 0.9, label: "Đèn ngay trên đầu, bóng gọn dưới đĩa" },
  side: { lx: 314, ly: 112, dx: -46, dy: 4, stretch: 1.5, label: "Đèn thấp bên hông, bóng dài sang trái" },
  window: { lx: 14, ly: 70, dx: 24, dy: 8, stretch: 1.2, label: "Cửa sổ lớn bên trái, sáng rộng và mềm" },
};
const NEUTRAL = { lx: 160, ly: 0, dx: 0, dy: 6, stretch: 1, label: "Ánh sáng đều" };

// warmth −2…2: cool blue → white → warm amber.
const TINTS = ["#bcd3ff", "#dde8ff", "#ffffff", "#ffe2b0", "#ffc172"];

/** Drawn, not generated: a plate lit the way the light settings describe, so picking a chip shows the idea at once. */
export function LightPreview({ light, warmth, intensity }: { light: string; warmth: number; intensity: number }) {
  const id = useId().replace(/:/g, "");
  const s = SETUPS[light] ?? NEUTRAL;
  const tint = TINTS[warmth + 2];
  const hard = (intensity + 2) / 4; // 0 = very soft, 1 = harsh
  const soft = light === "window" ? Math.max(0.6, 1 - hard) : 1 - hard; // a window never casts a hard edge
  const blur = 2 + soft * 12;
  const shadowOpacity = 0.25 + hard * 0.5;
  const glow = 0.35 + hard * 0.35;
  return (
    <figure className="grid gap-2">
      <svg viewBox="0 0 320 200" role="img" aria-label={`Minh hoạ ánh sáng: ${s.label}`} className="w-full overflow-hidden rounded-xl border border-line">
        <defs>
          <radialGradient id={`${id}l`} cx={s.lx / 320} cy={s.ly / 200} r={0.55 + soft * 0.45}>
            <stop offset="0" stopColor={tint} stopOpacity={glow} />
            <stop offset="1" stopColor={tint} stopOpacity="0" />
          </radialGradient>
          <linearGradient id={`${id}p`} x1={s.lx < 160 ? 0 : 1} y1={s.ly < 100 ? 0 : 0.5} x2={s.lx < 160 ? 1 : 0} y2="1">
            <stop offset="0" stopColor="#f4f1ea" />
            <stop offset="1" stopColor={`rgb(${150 - hard * 60},${146 - hard * 60},${140 - hard * 60})`} />
          </linearGradient>
          <linearGradient id={`${id}s`} x1={s.lx < 160 ? 0 : 1} y1="0" x2={s.lx < 160 ? 1 : 0} y2="1">
            <stop offset="0" stopColor="#ffb08a" />
            <stop offset="0.5" stopColor="#e2643c" />
            <stop offset="1" stopColor={`rgb(${150 - hard * 50},${50 - hard * 20},${30 - hard * 10})`} />
          </linearGradient>
          <filter id={`${id}b`} x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation={blur} /></filter>
        </defs>
        <rect width="320" height="200" fill="#2a2f30" />
        <rect width="320" height="200" fill={`url(#${id}l)`} />
        {light === "window" && (
          <g opacity={0.5 + glow / 2} fill={tint}>
            <rect x="0" y="22" width="14" height="40" rx="2" />
            <rect x="0" y="68" width="14" height="40" rx="2" />
          </g>
        )}
        {light in SETUPS && light !== "window" && (
          <g transform={`translate(${s.lx} ${s.ly})`} fill={tint}>
            <circle r="7" />
            <circle r="13" opacity="0.25" />
          </g>
        )}
        <ellipse cx={160 + s.dx} cy={136 + s.dy} rx={84 * s.stretch} ry={30} fill="#000" opacity={shadowOpacity} filter={`url(#${id}b)`} />
        <ellipse cx="160" cy="126" rx="84" ry="32" fill={`url(#${id}p)`} />
        <ellipse cx="160" cy="124" rx="66" ry="23" fill="none" stroke="#000" strokeOpacity={0.08 + hard * 0.1} />
        <path d="M112 128c4-26 52-38 86-20 10 5 16 12 18 18-12-8-30-12-48-10-22 2-40 8-56 12z" fill={`url(#${id}s)`} />
        <path d="M118 124c18-6 44-10 70-6" stroke="#fff" strokeOpacity={0.15 + hard * 0.35} strokeWidth="2" fill="none" strokeLinecap="round" />
        <circle cx="214" cy="120" r="9" fill="#f2a516" />
        <circle cx="214" cy="120" r="5.5" fill="#f7c95a" />
      </svg>
      <figcaption className="text-xs text-muted">{s.label}. Hình vẽ minh hoạ, không phải ảnh AI.</figcaption>
    </figure>
  );
}
