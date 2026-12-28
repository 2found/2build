/* Factory art. Every drawing takes its colours from --fx-* variables, so one
   set of shapes serves day, night and a host's own theme. Outline = --fx-ink. */
import { memo, type SVGProps } from 'react';
import { boxSize } from './layout';

type Stroke = SVGProps<SVGElement>;
export const S = { stroke: 'var(--fx-ink)', strokeWidth: 2, strokeLinejoin: 'round', strokeLinecap: 'round' } as const;
export const s1 = { stroke: 'var(--fx-ink)', strokeWidth: 1.5, strokeLinejoin: 'round', strokeLinecap: 'round' } as const;
export const NOS = { stroke: 'none' } as const;
export const line = (width: number, stroke = 'var(--fx-ink)') => ({ stroke, strokeWidth: width, strokeLinecap: 'round' }) as const;
export const M1 = 'var(--fx-m1)', M2 = 'var(--fx-m2)', M3 = 'var(--fx-m3)', PAPER = 'var(--fx-paper)', GL = 'var(--fx-glass)', TEAL = 'var(--fx-teal)', KR = 'var(--fx-kraft)', DK = 'var(--fx-dark)';

export const r = (x: number, y: number, w: number, h: number, f: string, rx = 2, st: Stroke = S) =>
  <rect x={x} y={y} width={w} height={h} rx={rx} fill={f} {...(st as SVGProps<SVGRectElement>)} />;
export const c = (x: number, y: number, rad: number, f: string, st: Stroke = S) =>
  <circle cx={x} cy={y} r={rad} fill={f} {...(st as SVGProps<SVGCircleElement>)} />;
export const p = (d: string, f = 'none', st: Stroke = S) =>
  <path d={d} fill={f} {...(st as SVGProps<SVGPathElement>)} />;

/* ── packages: the box is as big as the ticket ── */
export function PackageBox({ size, state, pack }: { size?: string; state: string; pack?: number }) {
  const [w, h] = boxSize(size, pack);
  const tape = state === 'stuck' ? 'var(--fx-red)' : state === 'gate' ? 'var(--fx-amber)' : 'var(--fx-tape)';
  return (
    <svg width={w} height={h} viewBox={`0 0 ${w} ${h}`} aria-hidden="true" focusable="false">
      {r(1, 1, w - 2, h - 2, state === 'paused' ? M1 : KR, 2)}
      {pack ? <>
        {p(`M1 ${h / 2}h${w - 2}`)}
        <path d={`M12 1v${h - 2}M${w - 12} 1v${h - 2}`} stroke={tape} strokeWidth="4" />
        {r(15, h / 2 - 7, 14, 14, PAPER, 1.5, s1)}
        <text x="22" y={h / 2 + 4.5} textAnchor="middle" fontSize="12" fontWeight="700" fill="var(--fx-paper-ink)" fontFamily="ui-monospace,Menlo,monospace">{pack}</text>
      </> : <>
        <rect x={w / 2 - 3} y="2" width="6" height={h - 4} fill={tape} />
        {r(w - 11, h - 9, 7, 4.6, PAPER, .8, NOS)}
      </>}
      {state === 'stuck' && !pack && <path d={`M2 ${h / 2}h${w - 4}`} stroke="var(--fx-red)" strokeWidth="5" />}
      {state === 'paused' && <path d={`M${w / 2 - 3} ${h / 2 - 4}v8M${w / 2 + 3} ${h / 2 - 4}v8`} {...line(2.4)} />}
    </svg>
  );
}

/* the waiting racks: one small box per waiting ticket, three shelves */
export const Rack = memo(function Rack({ n, width, height }: { n: number; width: number; height: number }) {
  const cw = 15, ch = 13, cols = Math.max(0, Math.floor((width - 12) / cw)), per = 2; // two boxes high on a shelf
  const gap = (height - 6) / 3;
  const boxes: { x: number; y: number }[] = [];
  let left = Math.min(n, cols * 3 * per);
  for (let s = 2; s >= 0 && left > 0; s--) {
    const base = 6 + gap * (s + 1) - 5, here = Math.min(left, cols * per);
    left -= here;
    for (let i = 0; i < here; i++) boxes.push({ x: 7 + (i % cols) * cw, y: base - ch * (Math.floor(i / cols) + 1) });
  }
  return (
    <svg width={width} height={height} viewBox={`0 0 ${width} ${height}`} aria-hidden="true">
      {boxes.map(b => (
        <g key={`${b.x}:${b.y}`}>
          <rect x={b.x} y={b.y} width={cw - 2} height={ch - 1} rx="1.5" fill={KR} {...s1} />
          <rect x={b.x + 5} y={b.y + 1} width="3" height={ch - 3} fill="var(--fx-tape)" />
        </g>
      ))}
      {[0, 1, 2].map(s => <rect key={s} x="1" y={6 + gap * (s + 1) - 5} width={width - 2} height="5" fill={TEAL} {...s1} />)}
      <path d={`M3 4v${height - 4}M${width - 3} 4v${height - 4}`} stroke="var(--fx-ink)" strokeWidth="5" />
    </svg>
  );
});

/* ── roof sign: drawn letters, so no font has to travel with the page ── */
const GLYPH: Record<string, [number, string]> = { // 5 × 8 stroke letters, x-height 5 (baseline y=8)
  '2': [6, 'M.6 2.4C.6-.6 5.4-.6 5.4 2.4 5.4 4.6.6 6 .6 8h5'], f: [4.2, 'M4 .2C2 .2 1.6 1.2 1.6 2.4V8M.2 3.6h3.4'], a: [5.6, 'M5 3.2V8M5 5.6C5 3.6 4 3 2.8 3S.6 4 .6 5.6 1.6 8 2.8 8 5 7.4 5 5.6'],
  c: [5, 'M4.8 3.8C4.2 3.2 3.6 3 2.8 3 1.6 3 .6 4 .6 5.5S1.6 8 2.8 8c.8 0 1.4-.2 2-.8'], t: [4.2, 'M1.6 1v5.4C1.6 7.4 2.2 8 3.8 7.9M.2 3.2h3.6'], o: [5.8, 'M2.9 3C1.6 3 .6 4 .6 5.5S1.6 8 2.9 8s2.3-1 2.3-2.5S4.2 3 2.9 3z'],
  r: [4, 'M.8 3v5M.8 5.4C.8 3.8 1.8 3 3.6 3.1'], y: [5.2, 'M.4 3l2.2 5M4.8 3L2.4 8.6C2 9.8 1.4 10.2.4 10'],
};

export const Sign = memo(function Sign({ height }: { height: number }) {
  let x = 0;
  const letters = [...'2factory'].map((ch, i) => {
    const [w, d] = GLYPH[ch], at = x;
    x += w + .9;
    return <g key={i} transform={`translate(${at} 0)`}><path d={d} /></g>;
  });
  return (
    <svg className="fx-sign" height={height} viewBox={`-.9 -1.1 ${x + 2} 12.2`} role="img" aria-label="2factory">
      <g fill="none" strokeLinecap="round" strokeLinejoin="round">
        <g stroke="var(--fx-ink)" strokeWidth="2.5">{letters}</g>
        <g stroke="var(--fx-sign)" strokeWidth="1.35">{letters}</g>
      </g>
    </svg>
  );
});

/* saw-tooth roof with real glass; the glass is lit while anyone works */
export const Roof = memo(function Roof({ width, height }: { width: number; height: number }) {
  const n = Math.max(3, Math.round(width / 118)), tw = width / n, teeth = [...Array(n).keys()].map(i => i * tw);
  const d = `M0 ${height}` + teeth.map(x => `L${x} ${height - 40}L${x + 9} ${height - 40}L${x + 9} ${height - 44}L${x + tw * .34} 4L${x + tw} ${height - 40}`).join('') + `L${width} ${height}z`;
  return (
    <svg className="fx-roof" width={width} height={height} viewBox={`0 0 ${width} ${height}`} aria-hidden="true">
      <path d={d} fill="var(--fx-shell)" {...S} />
      {teeth.map(x => (
        <g key={x}>
          <path className="fx-glass" d={`M${x + 14} ${height - 38}L${x + tw * .34 - 1} 13V${height - 38}z`} {...s1} />
          <path d={`M${x + tw * .24} ${height - 38}V${(height - 38) * .52}`} {...s1} />
        </g>
      ))}
    </svg>
  );
});

/* ── small line icons (16 px grid) ── */
const IC: Record<string, string> = {
  gate: 'M2.5 14V5M13.5 14V5M2.5 7.5h11M5 7.5l2-2.5M9 7.5l2-2.5M1 14h14', stuck: 'M8 2l6.5 11.5h-13zM8 6.5v3.2M8 11.6v.1', decide: 'M8 2v12M3.5 4.5h9M3.5 4.5L1.5 9.5h4zM12.5 4.5l-2 5h4z', check: 'M2.5 3.5h11v10h-11zM2.5 6.5h11M5.5 2v2M10.5 2v2M6 10l1.5 1.5L10.5 9',
  take: 'M2.5 8.500l3.500 3.500 7.500-8',
  ask: 'M2 2.5h12v9H8.5L5 14.5v-3H2zM6.5 5.6a1.5 1.5 0 112 1.4c-.4.2-.5.5-.5.9M8 9.7v.1',
  mine: 'M8 8a2.7 2.7 0 100-5.4A2.7 2.7 0 008 8zM3 14c.4-3 2.4-4.2 5-4.2s4.6 1.2 5 4.2', edit: 'M3 13l.6-3L11 2.6l2.4 2.4L6 12.4z', run: 'M3 4.5l3.5 3.5L3 11.5M8.5 12H13', test: 'M2.5 4.5L4 6l2.5-3M2.5 10.5L4 12l2.5-3M9 5h4.5M9 11h4.5', read: 'M8 4C6.5 3 4.5 2.7 2 3v9.5c2.5-.3 4.5 0 6 1 1.5-1 3.5-1.3 6-1V3c-2.5-.3-4.5 0-6 1zM8 4v9.5',
  browse: 'M8 14A6 6 0 108 2a6 6 0 000 12zM2 8h12M8 2c2 2 2.5 4 2.5 6S10 12 8 14c-2-2-2.5-4-2.5-6S6 4 8 2z', think: 'M4 8h.1M8 8h.1M12 8h.1', quiet: 'M8 14A6 6 0 108 2a6 6 0 000 12zM8 4.5V8l2.3 1.5', unknown: 'M6 6c0-1.3.9-2 2-2s2 .7 2 1.9C10 7.3 8 7.4 8 9M8 11.7v.1',
  close: 'M3.5 3.5l9 9M12.5 3.5l-9 9', back: 'M10 3.5L5.5 8 10 12.5', plus: 'M8 3v10M3 8h10', ok: 'M3 8.5l3.2 3.2L13 4.8',
  floor: 'M2 14V7l4 2.5V7l4 2.5V3h4v11zM5 12h1M9 12h1', list: 'M5.5 4H14M5.5 8H14M5.5 12H14M2.3 4h.1M2.3 8h.1M2.3 12h.1', team: 'M5.5 7.5a2.2 2.2 0 100-4.4 2.2 2.2 0 000 4.4zM1.5 13c.3-2.6 1.9-3.7 4-3.7s3.7 1.1 4 3.7M10.5 3.3a2.2 2.2 0 010 4.2M11.5 9.5c1.7.3 2.8 1.5 3 3.5', setup: 'M2.5 4.5h6M12 4.5h1.5M2.5 11.5H4M7.5 11.5h6M10.2 6.3a1.8 1.8 0 100-3.6 1.8 1.8 0 000 3.6zM5.7 13.3a1.8 1.8 0 100-3.6 1.8 1.8 0 000 3.6z',
  pause: 'M5.5 3.5v9M10.5 3.5v9', play: 'M5 3l8 5-8 5z', off: 'M2.5 2.5l11 11M4 6.5V11h7M12.5 9.5V5H7',
};

export function Icon({ name, size = 16 }: { name: string; size?: number }) {
  return (
    <svg className="fx-ic" width={size} height={size} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
      <path d={IC[name] ?? IC.unknown} />
    </svg>
  );
}
