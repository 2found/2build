/* One robot: the role is read from its headgear, the state from its face. */
import { memo, type ReactNode } from 'react';
import { DK, GL, KR, M1, M2, M3, NOS, PAPER, TEAL, c, line, p, r, s1 } from './art';
import type { WState } from './state';

/* headgear: told apart by silhouette, never by colour */
const HATS: Record<string, () => ReactNode> = {
  build: () => <>{p('M13 14c0-9 8-13 19-13s19 4 19 13z', TEAL)}{r(9, 12, 46, 4.5, TEAL, 2)}{p('M28 2v9M36 2v9')}</>,
  review: () => <>{p('M46 12l6-6')}{c(54, 9, 7.5, GL)}{c(54, 9, 3, TEAL, s1)}</>,
  design: () => <>{p('M12 13C8 3 24-1 38 2c12 2 16 8 11 11z', TEAL)}{c(31, 1.5, 2, TEAL)}</>,
  plan: () => <>{p('M29 12V1l3-5 3 5v11z', KR)}{p('M29 2h6', 'none', s1)}{r(26, 9, 12, 4, TEAL, 1)}</>,
  brief: () => <>{r(8, 9.5, 48, 4, TEAL, 2)}{p('M18 9.5L20 0h24l2 9.5z', TEAL)}{r(38, 1, 6, 6, PAPER, 1, s1)}</>,
  qa: () => <>{p('M9 25C7 6 18 1 32 1s25 5 23 24')}{r(5, 19, 7, 13, TEAL, 3)}{r(52, 19, 7, 13, TEAL, 3)}</>,
  join: () => <>{p('M22 12V3M42 12V3')}{c(22, 2, 3.2, TEAL)}{c(42, 2, 3.2, TEAL)}</>,
  release: () => <>{p('M12 13c-2-9 4-12 20-12s22 3 20 12z', PAPER)}{r(9, 10, 46, 5, TEAL, 2)}{c(32, 6, 2.4, TEAL, s1)}</>,
  lead: () => <>{p('M11 13l4-11 10 5 7-8 7 8 10-5 4 11z', TEAL)}</>,
  upkeep: () => <>{p('M12 14c4-9 36-9 40 0z', TEAL)}{p('M52 13l7 4-7 1z', TEAL)}</>,
  generic: () => <>{p('M32 12V4')}{c(32, 3, 3, TEAL)}</>,
};

const FACE: Record<WState, ReactNode> = {
  acting: <g className="fx-eyes" fill="var(--fx-eye)"><rect x="23" y="20.5" width="5.5" height="9" rx="2.7" /><rect x="35.5" y="20.5" width="5.5" height="9" rx="2.7" /></g>,
  quiet: <g fill="var(--fx-eye)" opacity=".75"><rect x="22" y="25" width="7.5" height="2.6" rx="1.3" /><rect x="34.5" y="25" width="7.5" height="2.6" rx="1.3" /></g>,
  unknown: <path d="M28.6 23c0-2.2 1.6-3.2 3.4-3.2s3.4 1 3.4 3c0 2.2-3.3 2.1-3.3 4.4M32.1 30.4v.2" fill="none" stroke="var(--fx-eye-off)" strokeWidth="2.3" strokeLinecap="round" />,
  stuck: <path d="M23 21.5l6 7m0-7l-6 7M35 21.5l6 7m0-7l-6 7" fill="none" stroke="var(--fx-red-lit)" strokeWidth="2.4" strokeLinecap="round" />,
};

const TOOLS: Record<string, () => ReactNode> = {
  edit: () => <>{r(46, 47, 5, 15, KR, 1)}{r(40, 41, 17, 8, M2, 2)}</>,
  run: () => <>{r(47, 42, 4, 19, M3, 2)}{c(49, 41, 4.4, TEAL)}</>,
  test: () => <>{r(41, 42, 17, 20, PAPER, 2)}{p('M45 48l2 2 4-4M45 56l2 2 4-4', 'none', s1)}</>,
  read: () => <>{r(40, 44, 19, 17, PAPER, 2)}{p('M44 49h11M44 53h11M44 57h6', 'none', s1)}</>,
  browse: () => <>{r(39, 44, 21, 16, DK, 2)}{p('M39 49h21', 'none', s1)}{c(43, 46.6, .8, GL, NOS)}</>,
};

export const Robot = memo(function Robot({ role, state, kind }: { role?: string; state: WState; kind?: string }) {
  const tool = state === 'acting' || state === 'quiet' ? TOOLS[kind ?? ''] : undefined;
  const skin = state === 'unknown' ? 'var(--fx-robot-off)' : 'var(--fx-robot)';
  const arm = (d: string) => <>{p(d, 'none', line(7.5))}{p(d, 'none', line(4, skin))}</>;
  return (
    <svg className={`fx-robot is-${state} do-${kind || 'none'}`} viewBox="0 -6 64 96" aria-hidden="true" focusable="false">
      <g className="fx-rb-all">
        {r(13, 75, 38, 12, DK, 6)}{c(21, 81, 2.4, M1, NOS)}{c(32, 81, 2.4, M1, NOS)}{c(43, 81, 2.4, M1, NOS)}
        <g className="fx-rb-top">
          {arm('M12 52c-6 3-7 9-5 15')}
          {r(27, 38, 10, 9, M2, 1)}
          {p('M17 45h30c3 0 5 2 5 5l-2 19c0 4-3 7-7 7H21c-4 0-7-3-7-7l-2-19c0-3 2-5 5-5z', skin)}
          {r(24, 53, 16, 11, TEAL, 2.5)}{p('M27.5 58.5h9', 'none', line(2, 'var(--fx-robot)'))}
          <g className="fx-rb-head">
            {r(6.5, 21, 5, 10, M2, 2)}{r(52.5, 21, 5, 10, M2, 2)}
            {r(11, 12, 42, 28, skin, 9)}{r(16, 17, 32, 16.5, 'var(--fx-visor)', 6.5)}
            {FACE[state]}
            {(HATS[role ?? ''] ?? HATS.generic)()}
          </g>
          <g className="fx-rb-arm">{tool?.()}{arm('M51 52c5 3 4 8-2 11')}</g>
        </g>
      </g>
    </svg>
  );
});
