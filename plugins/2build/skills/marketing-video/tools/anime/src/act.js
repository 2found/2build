// act.js: what makes a posed figure act: each part of the body arrives in its own time, a big move leans back first and settles after,
// hands travel on arcs, and a figure that holds still still breathes, shifts its weight and looks about.
import { lerp, clamp, smooth, hash, noise1, EASE } from "./lib.js";
// seconds after the hips that a part starts, for a move of 0.4 s or more (a fast blow keeps them together)
export const LAG = { gaze: -0.1, head: -0.05, neck: -0.03, spine: 0.03, chest: 0.05, L: 0.06, Le: 0.06, R: 0.06, Re: 0.06, Lf: 0.11, Lp: 0.11, Rf: 0.11, Rp: 0.11, Lh: 0.13, Rh: 0.13 };
// the default ease: a lean back of 5%, the move, 4% past the pose, and back into it
export const act = (k) => (k <= 0 ? 0 : k < 0.2 ? -0.05 * Math.sin((k / 0.2) * Math.PI) : k < 0.72 ? 1.04 * EASE.io((k - 0.2) / 0.52) : lerp(1.04, 1, smooth(0.72, 1, k)));
// a hand goes round the shoulder, not through the chest: direction and reach are blended apart
function arc(a, b, k) {
  const l = (v) => Math.hypot(...v),
    m = a.map((v, i) => lerp(v / (l(a) || 1), b[i] / (l(b) || 1), k)),
    n = l(m);
  if (n < 0.25) return a.map((v, i) => lerp(v, b[i], k)); // straight through: no one side to go round
  return m.map((v) => (v / n) * lerp(l(a), l(b), k));
}
export function blendKeys(K, t, parts) {
  const o = {};
  for (const q of parts) {
    let v = K[0][1][q];
    for (let i = 1; i < K.length; i++) {
      const [t0, p, d = 0.4, e] = K[i],
        s = t - t0 - (LAG[q] || 0) * clamp(d / 0.4),
        k = d > 0 ? clamp(s / d) : s >= 0 ? 1 : 0;
      if (s <= 0) continue;
      const u = e ? EASE[e](k) : act(k);
      v = q === "L" || q === "R" ? arc(v, p[q], u) : v.map((x, j) => lerp(x, p[q][j], u));
    }
    o[q] = v;
  }
  return o;
}
// life: small, slow and never the same twice; k 0 for a statue, 1 for a person at rest, 2 for one who is tired or drunk
export function alive(p, t, seed = 1, k = 1) {
  if (!k) return p;
  const n = (s, f) => noise1(t * f + seed * 17.3 + s * 5.1) * k,
    add = (a, ...d) => a.map((v, i) => v + (d[i] || 0)),
    look = Math.floor(t / 1.1 + hash(seed)),
    dart = hash(look + seed * 3) > 0.55 ? (hash(look + seed) - 0.5) * 7 * k : 0;
  return {
    ...p,
    hips: add(p.hips, 0.012 * n(1, 0.32), 0.003 * n(2, 0.5), 0.006 * n(3, 0.3)),
    turn: add(p.turn, 0.5 * n(4, 0.4), 1.4 * n(5, 0.3), 0.8 * n(1, 0.32)),
    chest: add(p.chest, 0.9 * n(6, 0.5), 1.2 * n(5, 0.36), -1 * n(1, 0.32)),
    head: add(p.head, 1.4 * n(7, 0.45), 2.2 * n(8, 0.35), 1.2 * n(9, 0.3)),
    gaze: add(p.gaze, dart, dart * 0.2),
    L: add(p.L, 0.01 * n(10, 0.5), 0.012 * n(11, 0.45), 0.01 * n(12, 0.4)),
    R: add(p.R, 0.01 * n(13, 0.5), 0.012 * n(14, 0.45), 0.01 * n(15, 0.4)),
  };
}
// walk: legs, hips and arms over pose p; the root must travel 4 * stride / period metres a second so that no foot slides
export function walk(p, t, { period = 1.1, stride = 0.26, lift = 0.09, arms = 1 } = {}) {
  const c = (t / period) % 1,
    foot = (u) => ((u = ((u % 1) + 1) % 1) < 0.5 ? [lerp(stride, -stride, u * 2), 0, 0] : [lerp(-stride, stride, smooth(0, 1, u * 2 - 1)), Math.sin((u * 2 - 1) * Math.PI) * lift, Math.sin((u * 2 - 1) * Math.PI) * 24]),
    l = foot(c),
    r = foot(c + 0.5),
    w = Math.cos(c * Math.PI * 2);
  return {
    ...p,
    hips: [p.hips[0] + 0.014 * Math.sin(c * Math.PI * 2), p.hips[1] - 0.025 - 0.014 * Math.cos(c * Math.PI * 4), p.hips[2]],
    turn: [p.turn[0] + 2, p.turn[1] - 6 * w, p.turn[2]],
    chest: [p.chest[0], p.chest[1] + 9 * w, p.chest[2]],
    head: [p.head[0], p.head[1] - 3 * w, p.head[2]],
    Lt: [0.07, l[1], l[0]],
    Rt: [-0.07, r[1], r[0]],
    Ly: [6, l[2]],
    Ry: [-6, r[2]],
    L: [p.L[0], p.L[1], p.L[2] - 0.22 * w * arms],
    R: [p.R[0], p.R[1], p.R[2] + 0.22 * w * arms],
  };
}
