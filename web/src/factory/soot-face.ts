/* The websites' own Soots: a ball of fur with arms and legs. The app and the logo have a newer, smooth
 * face (desktop/src/modules/soots/soot-face.ts); the two are separate on purpose (owner, 2026-12-27).
 * 2found.dev keeps a copy of this file. */
/* Copied from 2agent, web/lib/soots/soot-face.ts, unchanged below this line. What 2factory adds is in Worker.tsx. */
/** A Soot's face, drawn from its id. The same id always gives the same face,
 * so a Soot is recognisable everywhere Nest shows it, and no image is stored.
 * Original design (BRANDING.md §17): a soft ball of fine fur, lit from the
 * upper left, with big bright eyes, on a light plate tinted by the id. It is
 * meant to be adorable: eyes large and low, looking up, a small mouth, rosy
 * cheeks; never spikes, glares or teeth. Fur, eyes and the rest of the face
 * each come from their own random stream, so tuning one never reshuffles the
 * others. All hairs of one tone are one path: a list of faces stays cheap.
 * Shapes are in a 100×100 box; colours are tokens from the site's stylesheet. */

export type FaceTag = "path" | "circle" | "ellipse";
export interface FacePart { tag: FaceTag; attrs: Record<string, string | number> }
export interface SootFace {
  /** The light on the ball: a round spot that fades out at r, painted over body[0], the ball. */
  glow: { cx: number; cy: number; r: number };
  /** The ball and the dark hairs around its edge. */
  body: FacePart[];
  /** Hairs the light catches, drawn over the glow. */
  fur: FacePart[];
  /** Eye whites; blink as one group. */
  eyes: FacePart[];
  /** Pupils and their glints; look around as one group. */
  pupils: FacePart[];
  /** Blush and mouth. */
  features: FacePart[];
  traits: { fur: FurStyle; eyes: EyeStyle; mouth: MouthStyle; blush: boolean };
}
/** "small" (a list row's 14–30px) keeps only what reads there: a bigger ball,
 * bigger eyes, fewer and thicker hairs. */
export type FaceDetail = "full" | "small";

type FurStyle = "plush" | "fluffy" | "shaggy" | "swirl";
type EyeStyle = "round" | "tall" | "big" | "happy" | "content";
type MouthStyle = "smile" | "cat" | "o" | "open" | "tiny";

const INK = "var(--soot-ink)";
const FUR = "var(--soot-fur)";
const EYE = "var(--soot-eye)";
const BLUSH = "var(--soot-blush)";

function hash(text: string): number {
  let h = 0x811c9dc5;
  for (const char of text) h = Math.imul(h ^ char.codePointAt(0)!, 0x01000193);
  return h >>> 0;
}
/** mulberry32: small, fast and identical on every engine. */
function stream(seed: string) {
  let a = hash(seed);
  const next = () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
  return {
    range: (min: number, max: number) => min + next() * (max - min),
    chance: (p: number) => next() < p,
    pick<T extends string>(weights: Record<T, number>): T {
      const entries = Object.entries(weights) as [T, number][];
      let roll = next() * entries.reduce((sum, [, w]) => sum + w, 0);
      for (const [key, w] of entries) if ((roll -= w) < 0) return key;
      return entries[entries.length - 1][0];
    },
  };
}
type Rand = ReturnType<typeof stream>;

const n = (value: number) => Math.round(value * 10) / 10;
const stroke = (d: string, width: number, color = EYE): FacePart =>
  ({ tag: "path", attrs: { d, fill: "none", stroke: color, "stroke-width": n(width), "stroke-linecap": "round", "stroke-linejoin": "round" } });
const dot = (cx: number, cy: number, r: number, color = EYE): FacePart =>
  ({ tag: "circle", attrs: { cx: n(cx), cy: n(cy), r: n(r), fill: color } });
/** How each coat grows: hairs at the edge, their length, how far they lean and how unruly they are. */
const COAT: Record<FurStyle, { hairs: number; length: number; lean: number; stray: number }> = {
  plush: { hairs: 170, length: 3.6, lean: .25, stray: .9 },
  fluffy: { hairs: 160, length: 5, lean: .1, stray: 1.1 },
  shaggy: { hairs: 140, length: 6, lean: .3, stray: 1.3 },
  swirl: { hairs: 165, length: 5, lean: .9, stray: .5 },
};

/** The ball at an angle: not quite round, a ball somebody made. */
const ball = (phase: number, wide: number) => (a: number) => 1 + .022 * Math.sin(2 * a + phase) + .016 * Math.sin(3 * a + phase * 2.1) + wide * Math.cos(2 * a);

function coat(rand: Rand, cx: number, cy: number, radius: number, style: FurStyle, small: boolean): Pick<SootFace, "body" | "fur"> {
  const { hairs, length, lean, stray } = COAT[style];
  const edge = ball(rand.range(0, Math.PI * 2), rand.range(-.01, .035));
  const point = (r: number, a: number) => [cx + r * edge(a) * Math.cos(a), cy + r * edge(a) * Math.sin(a)] as const;
  const hair = (r: number, a: number, l: number) => {
    const [x, y] = point(r, a), way = a + lean + rand.range(-stray, stray) * .5;
    return `M${n(x)} ${n(y)}Q${n(x + l * .5 * Math.cos(way - .35))} ${n(y + l * .5 * Math.sin(way - .35))} ${n(x + l * Math.cos(way))} ${n(y + l * Math.sin(way) + l * .1)}`;
  };
  let shape = "";
  for (let i = 0; i < 36; i++) { const [x, y] = point(radius, i / 18 * Math.PI); shape += `${i ? "L" : "M"}${n(x)} ${n(y)}`; }
  const count = small ? Math.round(hairs * .42) : hairs;
  let dark = "";
  for (let i = 0; i < count; i++) dark += hair(radius * rand.range(.9, .99), (i + rand.range(0, 1)) / count * Math.PI * 2, length * rand.range(.65, 1.2) * (small ? .8 : 1));
  // Three tones of lit hair: the further round to the light, the brighter.
  const lit = ["", "", ""];
  if (!small) for (let row = 0; row < 12; row++) {
    const at = 1 - row * .08, ring = Math.round(52 * at);
    for (let i = 0; i < ring; i++) {
      const a = (i + rand.range(0, 1)) / ring * Math.PI * 2, x = at * Math.cos(a), y = at * Math.sin(a);
      const light = -.45 * x - .68 * y + .42 * Math.sqrt(Math.max(0, 1 - x * x - y * y)) + rand.range(-.08, .08);
      if (light > .28) lit[light > .72 ? 2 : light > .5 ? 1 : 0] += hair(radius * at * .98, a, 4 * rand.range(.6, 1.1));
    }
  }
  return {
    body: [{ tag: "path", attrs: { d: `${shape}Z`, fill: INK } }, stroke(dark, small ? 2.6 : 1.3, INK)],
    fur: lit.flatMap((d, i) => d ? [{ ...stroke(d, .9, FUR), attrs: { ...stroke(d, .9, FUR).attrs, opacity: [.4, .7, 1][i] } }] : []),
  };
}

/** What a Soot with a body does with its arms. "walk" carries like "carry"; its legs are the stylesheet's to move. */
export type SootPose = "stand" | "wave" | "hold" | "carry" | "walk";
export interface SootLimbs {
  /** Left and right leg, each a line and its foot. Drawn behind the ball. */
  legs: [FacePart[], FacePart[]];
  /** Left and right arm. Drawn over the fur and under the face, or over what the Soot holds. */
  arms: [FacePart, FacePart];
}
const ARMS: Record<SootPose, [left: string, right: string]> = {
  stand: ["M21 62Q12 68 15 76", "M79 62Q88 68 85 76"],
  wave: ["M21 62Q12 68 15 76", "M78 52Q92 46 91 32"],
  hold: ["M24 70Q22 86 37 89", "M76 70Q78 86 63 89"],
  carry: ["M22 44Q10 26 33 12", "M78 44Q90 26 67 12"],
  walk: ["M22 44Q10 26 33 12", "M78 44Q90 26 67 12"],
};
/** Arms and legs for a face, the same for every Soot. A face has none unless the
 * caller draws these with it. They reach below the face's box: 100×108. */
export function sootLimbs(pose: SootPose = "stand"): SootLimbs {
  const limb = (d: string) => stroke(d, 5.2, INK);
  const leg = (x: number, foot: number): FacePart[] => [limb(`M${x} 82V101`), { tag: "ellipse", attrs: { cx: foot, cy: 103, rx: 6.4, ry: 3.6, fill: INK } }];
  return { legs: [leg(41, 39.5), leg(59, 60.5)], arms: [limb(ARMS[pose][0]), limb(ARMS[pose][1])] };
}

export function sootFace(seed: string, detail: FaceDetail = "full"): SootFace {
  const small = detail === "small";
  const shape = stream(`${seed}:fur`);
  const furStyle = shape.pick<FurStyle>({ plush: 3, fluffy: 3, shaggy: 2, swirl: 2 });
  const cx = 50, cy = small ? 52 : 53;
  const radius = (small ? 33 : 34) + shape.range(-1, 1);
  const { body, fur } = coat(shape, cx, cy, radius, furStyle, small);
  // A curl on the crown: one or two soft hairs.
  const curls = small ? 0 : Number(shape.pick({ 0: 5, 1: 4, 2: 2 } as Record<string, number>));
  const side = shape.chance(.5) ? 1 : -1;
  for (let i = 0; i < curls; i++) {
    const x = cx + (i - (curls - 1) / 2) * 7 + shape.range(-1.5, 1.5);
    const base = cy - radius, rise = shape.range(8, 11), lean = shape.range(4, 7) * side;
    body.push(stroke(`M${n(x)} ${n(base + 5)}Q${n(x - lean * .3)} ${n(base - rise)} ${n(x + lean)} ${n(base - rise * .75)}`, 2.6, INK));
  }

  const look = stream(`${seed}:eyes`);
  const eyeStyle = look.pick<EyeStyle>({ round: 4, tall: 5, big: 4, happy: 1.4, content: .8 });
  // Big eyes set low on the face, as on anything we find cute.
  const size = (eyeStyle === "big" ? look.range(11.5, 12.5) : look.range(9.8, 11.2)) * (small ? 1.1 : 1);
  const gap = Math.max(size * 1.06, look.range(11, 13) * (small ? 1.04 : 1));
  const eyeY = cy + (small ? 1 : .5) + look.range(-1, 1.2);
  // They look straight ahead or a little up, never sideways at you.
  const gx = look.range(-.55, .55), gy = -look.range(.1, .8);
  const eyes: FacePart[] = [], pupils: FacePart[] = [];
  for (const side of [-1, 1] as const) {
    const ex = cx + side * gap, ey = eyeY;
    if (eyeStyle === "happy") {
      eyes.push(stroke(`M${n(ex - size * .7)} ${n(ey + size * .2)}Q${n(ex)} ${n(ey - size * .95)} ${n(ex + size * .7)} ${n(ey + size * .2)}`, size * (small ? .5 : .38)));
      continue;
    }
    if (eyeStyle === "content") {
      eyes.push(stroke(`M${n(ex - size * .65)} ${n(ey - size * .15)}Q${n(ex)} ${n(ey + size * .75)} ${n(ex + size * .65)} ${n(ey - size * .15)}`, size * (small ? .5 : .36)));
      continue;
    }
    const rx = eyeStyle === "tall" ? size * .84 : size * .96, ry = eyeStyle === "tall" ? size * 1.16 : size * 1.04;
    eyes.push({ tag: "ellipse", attrs: { cx: n(ex), cy: n(ey), rx: n(rx), ry: n(ry), fill: EYE } });
    const p = Math.min(rx, ry) * (eyeStyle === "big" ? look.range(.7, .76) : look.range(.62, .72));
    const room = Math.min(rx, ry) - p - .8;
    const px = ex + gx * room, py = ey + gy * room;
    pupils.push(dot(px, py, p, INK));
    // Two glints: the sparkle that makes an eye look alive.
    pupils.push(dot(px - p * .32, py - p * .36, p * .36));
    if (!small) pupils.push(dot(px + p * .38, py + p * .34, p * .16));
  }

  const face = stream(`${seed}:face`);
  const features: FacePart[] = [];
  const blush = face.chance(.7);
  if (blush) {
    for (const side of [-1, 1]) {
      features.push({ tag: "ellipse", attrs: { cx: n(cx + side * (gap + size * .55)), cy: n(eyeY + size * 1.05), rx: n(size * .44), ry: n(size * .26), fill: BLUSH, opacity: .7 } });
    }
  }
  const below = eyeY + size * (eyeStyle === "happy" || eyeStyle === "content" ? .7 : 1.05);
  const mouth = face.pick<MouthStyle>(small
    ? { smile: 4, open: 3, o: 1, cat: 0, tiny: 0 }
    : { smile: 4, cat: 3, open: 3, o: 1, tiny: 2 });
  const my = below + 2.4;
  const line = small ? 3 : 2;
  const w = face.range(3, 4.2) * (small ? 1.3 : 1);
  if (mouth === "smile") features.push(stroke(`M${n(cx - w)} ${n(my)}Q${cx} ${n(my + w * .9)} ${n(cx + w)} ${n(my)}`, line));
  if (mouth === "tiny") features.push(stroke(`M${n(cx - w * .5)} ${n(my + .4)}Q${cx} ${n(my + w * .55)} ${n(cx + w * .5)} ${n(my + .4)}`, line));
  if (mouth === "cat") {
    const c = w * .8;
    features.push(stroke(`M${n(cx - c * 1.6)} ${n(my)}Q${n(cx - c * .8)} ${n(my + c * .9)} ${cx} ${n(my)}Q${n(cx + c * .8)} ${n(my + c * .9)} ${n(cx + c * 1.6)} ${n(my)}`, line * .9));
  }
  if (mouth === "open") {
    // A small happy "D", with a tongue when there is room for one.
    const h = w * 1.05;
    features.push({ tag: "path", attrs: { d: `M${n(cx - w)} ${n(my - .4)}Q${cx} ${n(my - 1)} ${n(cx + w)} ${n(my - .4)}Q${n(cx + w * .8)} ${n(my + h * 1.3)} ${cx} ${n(my + h * 1.3)}Q${n(cx - w * .8)} ${n(my + h * 1.3)} ${n(cx - w)} ${n(my - .4)}Z`, fill: EYE } });
    if (!small) features.push({ tag: "ellipse", attrs: { cx, cy: n(my + h * .95), rx: n(w * .5), ry: n(h * .32), fill: BLUSH } });
  }
  if (mouth === "o") features.push({ tag: "ellipse", attrs: { cx, cy: n(my + 1.2), rx: n(w * .42), ry: n(w * .52), fill: EYE } });
  return { glow: { cx: n(cx - radius * .32), cy: n(cy - radius * .5), r: n(radius * 1.05) }, body, fur, eyes, pupils, features, traits: { fur: furStyle, eyes: eyeStyle, mouth, blush } };
}
