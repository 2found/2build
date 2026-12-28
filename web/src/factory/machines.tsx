/* The machine of each room: 220 × 150 (build is 320 wide), stands on y=150, hangs from y=0. */
import { memo, type ReactNode } from 'react';
import { DK, GL, KR, M1, M2, M3, PAPER, S, TEAL, NOS, c, line, p, r, s1 } from './art';

const legs = (x: number, w: number, y = 118) => p(`M${x + 6} ${y}v32M${x + w - 6} ${y}v32`, 'none', line(5));
const eye = (width: number) => line(width, 'var(--fx-eye)');
const DIALS = [0, 45, 90, 135, 180, 225, 270, 315];

const MACHINES: Record<string, () => ReactNode> = {
  brief: () => <>
    {r(38, 8, 104, 14, M2, 7)}{p('M58 15v50h64V15z', PAPER)}{p('M68 28h44M68 36h44M68 44h30M68 52h38', 'none', s1)}
    {r(30, 62, 120, 34, M1, 5)}{r(44, 70, 48, 16, DK, 3)}{p('M50 78h14', 'none', eye(2.4))}{c(108, 78, 5, TEAL)}{c(126, 78, 5, M3)}{r(38, 96, 104, 10, M2, 2)}{legs(38, 104, 106)}
    {r(168, 40, 30, 38, PAPER, 2)}{p('M174 50h18M174 57h18M174 64h10', 'none', s1)}{p('M183 40v-6')}
  </>,
  design: () => <>
    {p('M66 150L88 40M148 150L126 40', 'none', line(5))}{p('M44 22l122-8 8 78-122 8z', PAPER)}
    {p('M58 34l40-3 2 24-40 3zM106 30l46-3M107 38l38-2M108 46l42-3M61 68l96-6M62 78l70-5', 'none', s1)}{p('M70 52l10-12 7 7 5-5 6 8z', TEAL, s1)}
    {p('M186 0v20l-22 16', 'none', line(3.5))}{p('M154 30l18 14-20 12z', M2)}{r(14, 44, 16, 16, KR, 2)}{r(14, 66, 16, 16, TEAL, 2)}{r(14, 88, 16, 16, M3, 2)}
  </>,
  plan: () => <>
    {r(24, 6, 172, 90, M2, 4)}{r(32, 14, 156, 74, 'var(--fx-blue)', 2)}
    <g stroke="var(--fx-blue-line)" strokeWidth="1" opacity=".5"><path d="M32 32h156M32 50h156M32 68h156M58 14v74M84 14v74M110 14v74M136 14v74M162 14v74" /></g>
    <g fill="none" stroke="var(--fx-blue-line)" strokeWidth="2">
      <rect x="42" y="42" width="26" height="16" rx="2" /><rect x="92" y="22" width="26" height="16" rx="2" /><rect x="92" y="62" width="26" height="16" rx="2" /><rect x="146" y="42" width="26" height="16" rx="2" />
      <path d="M68 50h10V30h14M78 50v20h14M118 30h14v20h14M118 70h14V50" />
    </g>
    {p('M50 96v54M170 96v54', 'none', line(5))}<g className="fx-slide">{r(120, 2, 16, 12, TEAL, 2)}</g>
  </>,
  build: () => <>
    {r(10, 0, 300, 9, M2, 0)}
    <g className="fx-slide">
      {r(150, 6, 34, 12, M1, 3)}{p('M167 18v20', 'none', line(7))}{p('M167 38l-20 20 12 22', 'none', line(10))}{p('M167 38l-20 20 12 22', 'none', line(5.5, TEAL))}
      {c(167, 38, 7, M3)}{c(147, 58, 6, M3)}{p('M153 80h12l4 12M157 80l-6 12', 'none', line(3.5))}
    </g>
    {r(16, 30, 92, 60, M3, 3)}
    <g fill="var(--fx-ink)" opacity=".28">{[38, 82].flatMap(y => [24, 40, 56, 72, 88, 100].filter(x => y === 38 || x < 100).map(x => <circle key={`${x}:${y}`} cx={x} cy={y} r="1.4" />))}</g>
    {p('M30 46v28M26 46h8', 'none', line(4))}{r(44, 44, 16, 9, M2, 2)}{p('M52 53v22', 'none', line(4, KR))}{p('M70 46l10 28 4-2-8-28z', TEAL)}{c(97, 56, 7, 'none', line(4))}
    <g className="fx-spin" style={{ transformOrigin: '246px 60px' }}>
      {c(246, 60, 22, M1)}{DIALS.map(a => <rect key={a} x="241" y="32" width="10" height="9" rx="1.5" fill={M1} {...S} transform={`rotate(${a} 246 60)`} />)}
      {c(246, 60, 16, M1, NOS)}{c(246, 60, 7, DK)}
    </g>
    {r(238, 88, 16, 62, M2, 2)}
  </>,
  join: () => <>
    {r(22, 26, 22, 124, M1, 3)}{r(136, 26, 22, 124, M1, 3)}{r(14, 8, 152, 26, M1, 5)}{r(66, 14, 48, 13, DK, 3)}
    {p('M74 20.5h32', 'none', { ...eye(2.4), strokeDasharray: '5 4' })}
    <g className="fx-spin" style={{ transformOrigin: '90px 58px' }}>{c(90, 58, 20, TEAL)}{c(90, 58, 12, M3)}{c(90, 58, 4, DK)}{p('M90 46v6M90 64v6M78 58h6M96 58h6')}</g>
    {p('M106 70l24 80', 'none', line(3, TEAL))}
    <g fill={DK}><path d="M24 60l18-10v8L24 68zM24 80l18-10v8L24 88zM138 60l18-10v8l-18 10zM138 80l18-10v8l-18 10z" /></g>
  </>,
  inspect: () => <>
    {p('M30 150V18q0-12 12-12h50', 'none', line(9))}{p('M30 150V18q0-12 12-12h50', 'none', line(5, M1))}{r(86, 0, 26, 14, M2, 3)}
    {p('M99 14v12')}{c(99, 58, 34, M2)}{c(99, 58, 26, GL)}
    <path d="M84 50q6-12 18-12" fill="none" stroke={PAPER} strokeWidth="4" strokeLinecap="round" opacity=".7" />
    <path className="fx-beam" d="M80 90l-16 60h70l-16-60z" fill="var(--fx-eye)" opacity=".22" />
    {r(148, 30, 48, 58, M1, 4)}{r(154, 36, 36, 24, DK, 2)}{p('M159 42h22M159 48h26M159 54h14', 'none', eye(2))}{c(162, 74, 5, TEAL)}{c(180, 74, 5, M3)}{p('M172 88v62', 'none', line(5))}
  </>,
  test: () => <>
    {r(30, 34, 130, 116, M1, 8)}{p('M52 150V84q0-10 10-10h66q10 0 10 10v66z', DK)}
    <g fill={TEAL} {...s1}>{[60, 74, 88, 102, 116].map(x => <path key={x} d={`M${x} 76h12v40h-12z`} />)}</g>
    {r(56, 6, 78, 28, M2, 5)}{c(72, 20, 7, 'var(--fx-lamp-a)')}{c(95, 20, 7, 'var(--fx-lamp-b)')}{c(118, 20, 7, 'var(--fx-lamp-c)')}
    {c(48, 56, 12, PAPER)}<g className="fx-needle" style={{ transformOrigin: '48px 58px' }}>{p('M48 58l6-8')}</g>
    {r(74, 48, 70, 14, DK, 3)}{p('M80 55h8M92 55h8M104 55h8M116 55h8', 'none', eye(3))}{r(176, 60, 22, 90, M3, 4)}{p('M181 74h12M181 84h12M181 94h12', 'none', s1)}
  </>,
  generic: () => <>
    {r(46, 46, 116, 58, M1, 6)}{r(58, 56, 56, 34, DK, 3)}{p('M65 66h28M65 74h40M65 82h18', 'none', eye(2.4))}{c(132, 66, 6, TEAL)}{c(148, 66, 6, M3)}{r(126, 80, 28, 8, M2, 2)}
    {r(54, 104, 100, 10, M2, 2)}{legs(54, 100, 114)}{p('M80 46V28h48v18', 'none', line(5))}{r(92, 14, 24, 14, TEAL, 3)}
  </>,
};

/** The truck is loaded with what shipped in the last 7 days. */
function truck(n: number) {
  const load = [...Array(Math.min(Math.max(n, 0), 12)).keys()];
  return <>
    {r(8, 0, 206, 12, M2, 0)}<g fill={DK} opacity=".35"><path d="M8 12h206v5H8zM8 20h206v3H8z" /></g>
    {r(16, 46, 98, 74, M3, 3)}{p('M22 52h86v62H22z', DK, NOS)}
    {load.map(i => (
      <g key={i}>
        {r(24 + (i % 4) * 21, 98 - Math.floor(i / 4) * 18, 19, 16, KR, 1.5, s1)}
        <rect x={31.5 + (i % 4) * 21} y={99 - Math.floor(i / 4) * 18} width="4" height="14" fill="var(--fx-tape)" />
      </g>
    ))}
    {p('M114 66h40q8 0 12 7l14 22q3 4 3 9v16h-69z', TEAL)}{p('M126 74h24q5 0 8 5l10 17h-42z', GL)}
    {r(12, 118, 174, 9, M2, 2)}<g>{c(44, 131, 16, DK)}{c(44, 131, 6, M3)}{c(150, 131, 16, DK)}{c(150, 131, 6, M3)}</g>{r(180, 104, 6, 8, 'var(--fx-lamp-on)', 1, s1)}
  </>;
}

export const Machine = memo(function Machine({ kind, shipped }: { kind: string; shipped: number }) {
  return (
    <svg className="fx-machine" viewBox={`0 0 ${kind === 'build' ? 320 : 220} 150`} preserveAspectRatio="xMidYMax meet" aria-hidden="true" focusable="false">
      {kind === 'ship' ? truck(shipped) : (MACHINES[kind] ?? MACHINES.generic)()}
    </svg>
  );
});
