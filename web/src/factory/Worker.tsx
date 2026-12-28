/* One worker: the owner's Soot (soot-face.ts), with what a floor needs to say
   about it. Its face comes from the session's id. The state is in the eyes and
   the pose, the kind of work is in its hands. Parts that move are layers of
   their own, so moving one never paints the fur again. */
import { memo, useId, useMemo, type ReactNode } from 'react';
import { Sprite } from './art';
import { sootFace, sootLimbs, type FaceDetail, type FacePart, type SootFace } from './soot-face';
import type { WState } from './state';

/** Closed eyes mean quiet here, so an id whose own eyes smile shut takes its next face. */
function faceOf(seed: string, detail: FaceDetail): SootFace {
  for (let next = seed; ; next += '+') {
    const face = sootFace(next, detail);
    if (face.traits.eyes !== 'happy' && face.traits.eyes !== 'content') return face;
  }
}

const props = (attrs: FacePart['attrs']) =>
  Object.fromEntries(Object.entries(attrs).map(([key, value]) => [key.replace(/-(\w)/g, (_, c: string) => c.toUpperCase()), value]));
const Parts = ({ parts }: { parts: FacePart[] }) => <>{parts.map((p, i) => <p.tag key={i} {...props(p.attrs)} />)}</>;

/** The ball and its hair: hundreds of strokes, drawn once for a face. */
const Fur = memo(function Fur({ face }: { face: SootFace }) {
  const light = useId(), { cx, cy, r } = face.glow;
  return <>
    <radialGradient id={light} cx={cx} cy={cy} r={r} gradientUnits="userSpaceOnUse"><stop className="fx-soot-lit" offset="0" /><stop className="fx-soot-lit" offset="1" stopOpacity="0" /></radialGradient>
    <g className="fx-soot-rim"><Parts parts={face.body} /></g>
    <Parts parts={face.body} />
    <path d={face.body[0].attrs.d as string} fill={`url(#${light})`} />
    <Parts parts={face.fur} />
  </>;
});

const line = (d: string, width: number) => <path d={d} fill="none" stroke="var(--soot-eye)" strokeWidth={width} strokeLinecap="round" />;

/** The eyes of a state. An unknown worker has none: only the question. */
function Eyes({ face, state, look, small }: { face: SootFace; state: WState; look: readonly [number, number]; small?: boolean }) {
  if (state === 'acting') return <><Parts parts={face.eyes} /><g transform={`translate(${look.join()})`}><Parts parts={face.pupils} /></g></>;
  if (state === 'unknown') return <path className="fx-soot-ask" d="M40.500 45c0-6 4-9.500 9.700-9.500s9.600 3.500 9.600 9c0 6.500-9.300 6.500-9.300 14M50.500 68.500v.1" />;
  const width = small ? 4.6 : 3.4;
  return <>{face.eyes.map((eye, i) => {
    const x = Number(eye.attrs.cx), y = Number(eye.attrs.cy), r = Number(eye.attrs.rx) * .72;
    return <g key={i}>{state === 'quiet'
      ? line(`M${x - r} ${y}Q${x} ${y + r * 1.15} ${x + r} ${y}`, width)
      : line(`M${x - r} ${y - r}l${r * 2} ${r * 2}M${x + r} ${y - r}l${-r * 2} ${r * 2}`, width * 1.15)}</g>;
  })}</>;
}

/* What is in its hands. `arms`: left and right, over the fur and over what is held.
   `held` stays still, `moved` goes with the right hand. `look`: where the pupils go. */
interface Pose { arms: readonly [string, string]; look: readonly [number, number]; held?: string; moved?: string; both?: boolean }
const DOWN = 'M21 62Q12 68 15 76', HOLD = ['M24 68Q17 82 28 87', 'M76 68Q83 82 72 87'] as const;
const AT_WORK: Record<string, Pose> = {
  edit: { arms: [DOWN, 'M80 58Q93 66 81 68'], look: [2, 2], moved: 'edit' },
  run: { arms: ['M24 68Q17 82 28 86', 'M79 60Q92 68 75 67'], look: [2, .8], held: 'run-box', moved: 'run-lever' },
  test: { arms: [DOWN, 'M79 62Q92 78 86 66'], look: [2.2, -.6], moved: 'test' },
  read: { arms: HOLD, look: [0, 2.4], held: 'read', both: true },
  browse: { arms: HOLD, look: [.4, 2], held: 'browse', both: true },
  think: { arms: [DOWN, 'M78 66Q90 86 63 76'], look: [2.2, -2.4] },
  upkeep: { arms: [DOWN, 'M78 58Q93 58 91 68'], look: [1.6, 1.6], moved: 'broom' },
};
const REST: Pose = { arms: [DOWN, 'M79 62Q88 68 85 76'], look: [0, 0] };
const STUCK: Pose = { arms: ['M22 66Q14 74 20 80', 'M78 62Q91 62 83 51'], look: [0, 0], held: 'stuck' };

const legs = sootLimbs('stand').legs.flat();
const limb = sootLimbs('stand').arms[0];
const Arm = ({ d }: { d: string }) => {
  const parts = [{ ...limb, attrs: { ...limb.attrs, d } }];
  return <><g className="fx-soot-rim"><Parts parts={parts} /></g><Parts parts={parts} /></>;
};
const Layer = ({ className, children }: { className?: string; children: ReactNode }) =>
  <svg className={className} viewBox="0 0 100 108" aria-hidden="true" focusable="false">{children}</svg>;
/* a tool's picture is 112 wide where the worker's is 100: some reach past the shoulder */
const Tool = ({ name }: { name: string }) => <i className="fx-soot-tool"><Sprite name={`t-${name}`} /></i>;

/** `kind`: the activity, or `upkeep` for whoever sweeps. The box it is put in gives its size. */
export const Worker = memo(function Worker({ seed, state, kind = '' }: { seed: string; state: WState; kind?: string }) {
  const face = useMemo(() => faceOf(seed, 'full'), [seed]);
  const upkeep = kind === 'upkeep' && state !== 'stuck';
  const pose = state === 'stuck' ? STUCK : upkeep || state === 'acting' ? AT_WORK[kind] ?? REST : REST;
  const [left, right] = pose.arms, inHand = !!(pose.held || pose.moved);
  return (
    <span className={`fx-soot is-${state}${state === 'acting' || upkeep ? ` do-${kind || 'none'}` : ''}`} aria-hidden="true">
      <i className="fx-soot-aura" /><i className="fx-soot-foot" />
      <span className="fx-soot-all">
        <Layer>
          {state !== 'stuck' && <><g className="fx-soot-rim"><Parts parts={legs} /></g><Parts parts={legs} /></>}
          <Fur face={face} />
          {state === 'stuck' && <g className="fx-soot-feet"><ellipse cx="37" cy="87" rx="8" ry="6" /><ellipse cx="63" cy="87" rx="8" ry="6" /></g>}
          {state !== 'unknown' && state !== 'stuck' && <g transform={`translate(${pose.look[0] * .8} ${pose.look[1] * .6})`}><Parts parts={face.features} /></g>}
          {state === 'stuck' && line('M44.500 73q2.700-3.600 5.500 0t5.500 0', 2.4)}
          {!pose.both && <Arm d={left} />}
          {!inHand && <Arm d={right} />}
        </Layer>
        <Layer className="fx-soot-eyes"><g transform={state === 'acting' ? `translate(${pose.look[0] * .8} ${pose.look[1] * .6})` : undefined}><Eyes face={face} state={state} look={pose.look} /></g></Layer>
        {pose.moved && <span className="fx-soot-hand"><Tool name={pose.moved} /><Layer><Arm d={right} /></Layer></span>}
        {pose.held && <Tool name={pose.held} />}
        {pose.held && !pose.moved && <Layer>{pose.both && <Arm d={left} />}<Arm d={right} /></Layer>}
      </span>
      {state === 'acting' && kind === 'think' && <span className="fx-soot-dots"><i /><i /><i /></span>}
    </span>
  );
});

/** The face alone, for a line of text. */
export const WorkerFace = memo(function WorkerFace({ seed, state }: { seed: string; state: WState }) {
  const face = useMemo(() => faceOf(seed, 'small'), [seed]);
  return (
    <svg className={`fx-soot-head is-${state}`} viewBox="8 11 84 84" aria-hidden="true" focusable="false">
      <Fur face={face} />
      {state === 'acting' && <Parts parts={face.features} />}
      <Eyes face={face} state={state} look={[0, 0]} small />
    </svg>
  );
});
