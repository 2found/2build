/* The rendered pictures (web/art) as elements, and the small line icons. */
import { memo } from 'react';
import { boxSize } from './layout';

/** One picture of sprites.css. It fills its place in a positioned box of the picture's frame. */
export const Sprite = ({ name }: { name: string }) => <b className={`fx-s fx-s-${name}`} />;

/* ── packages: the box is as big as the ticket ── */
const LOOK: Record<string, string> = { stuck: 'box-red', gate: 'box-amber', paused: 'box-paused' };
export function PackageBox({ size, state, pack }: { size?: string; state: string; pack?: number }) {
  const [w, h] = boxSize(size, pack);
  /* a picture's frame is a fifth wider than the box in it, and leaves room for its lid */
  return (
    <span className="fx-box" style={{ width: w, height: h }}>
      <i style={pack ? { width: w * 1.3, height: h * 1.32 } : { width: w * 1.2, height: h * 1.45 }}><Sprite name={pack ? (state === 'gate' ? 'pack-amber' : 'pack') : LOOK[state] ?? 'box'} /></i>
      {pack && <em>{pack}</em>}
    </span>
  );
}

/** Rows of small boxes, one box a ticket: each row is one element with a repeated picture. */
export function Load({ n, cols, rows, box: [w, h], x, y }: { n: number; cols: number; rows: number; box: [number, number]; x: number; y: (row: number) => number }) {
  return <>{[...Array(rows).keys()].filter(i => n > i * cols).map(i => (
    <i key={i} className="fx-load fx-s-load" style={{ left: x, bottom: y(i), width: Math.min(cols, n - i * cols) * w, height: h, backgroundSize: `${w}px 100%` }} />
  ))}</>;
}

/* the waiting racks: three shelves, two boxes high */
const SHELF = [.065, .378, .692];
export const Rack = memo(function Rack({ n, width, height }: { n: number; width: number; height: number }) {
  const g = Math.max(.66, height / 182), w = 19 * g, h = 17 * g, inner = width * .84, cols = Math.max(1, Math.floor(inner / w));
  return (
    <span className="fx-rack fx-s-rack" style={{ width, height }}>
      <Load n={n} cols={cols} rows={6} box={[w, h]} x={(width - cols * w) / 2} y={row => height * SHELF[Math.floor(row / 2)] + (row % 2) * h * .86} />
    </span>
  );
});

/* ── the 2factory wordmark, one shape in one colour: the roof and the dashboard's top bar ── */
const WORDMARK = 'M60 29.5L60 30.5L33.33 50.5L60 50.5L60 62L4 62L4 55.25L37 30.5L4 30.5C4 14.76 16.54 2 32 2C47.14 2 59.47 14.22 59.98 29.5ZM127.2 20L140.2 20L140.2 62L127.2 62L127.2 60.52C124.33 61.91 121.11 62.7 117.7 62.7C105.72 62.7 96 52.98 96 41C96 29.02 105.72 19.3 117.7 19.3C121.11 19.3 124.33 20.09 127.2 21.48ZM261 41C261 52.98 251.28 62.7 239.3 62.7C227.32 62.7 217.6 52.98 217.6 41C217.6 29.02 227.32 19.3 239.3 19.3C251.28 19.3 261 29.02 261 41ZM333.5 20L348.1 20L323.46 76L308.86 76L317.5 56.36L317.5 56.36L301.5 20L316.1 20L324.8 39.77ZM63.5 20L69.54 20C70.21 9.01 79.34 0.3 90.5 0.3C92.95 0.3 95.31 0.72 97.5 1.49L97.5 16.84C96.14 14.01 93.51 12.1 90.5 12.1C86.47 12.1 83.13 15.53 82.58 20L92.5 20L92.5 31.5L82.5 31.5L82.5 62L69.5 62L69.5 31.5L63.5 31.5ZM174.45 45.92L184.61 53.54C180.68 59.08 174.21 62.7 166.9 62.7C154.92 62.7 145.2 52.98 145.2 41C145.2 29.02 154.92 19.3 166.9 19.3C174.21 19.3 180.68 22.92 184.61 28.46L174.45 36.08C172.95 33.11 170.13 31.1 166.9 31.1C162.1 31.1 158.2 35.53 158.2 41C158.2 46.47 162.1 50.9 166.9 50.9C170.13 50.9 172.95 48.89 174.45 45.92ZM194.1 16L207.1 6.25L207.1 20L215.1 20L215.1 31.5L207.1 31.5L207.1 62L194.1 62L194.1 31.5L187.1 31.5L187.1 20L194.1 20ZM266 20L278.87 20C280.5 19.54 282.22 19.3 284 19.3C290.22 19.3 295.73 22.28 299.2 26.9L289.09 34.48C288.03 32.45 286.15 31.1 284 31.1C281.91 31.1 280.07 32.38 279 34.32L279 62L266 62ZM126.4 41C126.4 35.53 122.5 31.1 117.7 31.1C112.9 31.1 109 35.53 109 41C109 46.47 112.9 50.9 117.7 50.9C122.5 50.9 126.4 46.47 126.4 41ZM248 41C248 35.53 244.1 31.1 239.3 31.1C234.5 31.1 230.6 35.53 230.6 41C230.6 46.47 234.5 50.9 239.3 50.9C244.1 50.9 248 46.47 248 41Z';

export const Sign = memo(function Sign({ height }: { height?: number }) {
  return <svg height={height} viewBox="4 0 344.1 76" role="img" aria-label="2factory" fill="currentColor"><path d={WORDMARK} /></svg>;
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
