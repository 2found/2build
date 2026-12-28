/* Where everything on the floor stands: any number of stages, any width. Pure. */
import type { Facts, Gate, RoomFacts, Stage, Ticket } from './state';

const KIND: Record<string, string> = { intake: 'intake', brief: 'brief', design: 'design', plan: 'plan', build: 'build', assemble: 'join', review: 'inspect', qa: 'test', release: 'ship' };
const WEIGHT: Record<string, number> = { intake: 1.2, build: 2.2, ship: 1.4 };
const WALL = 8;

/** Which machine a stage gets; a stage nobody drew gets the generic room. */
export const kindOf = (stage: string): string => KIND[stage] ?? 'generic';
/** Box of a package by ticket size; a Team phase has its own. */
const SIZE: Record<string, [number, number]> = { XS: [20, 17], S: [24, 20], M: [29, 24], L: [35, 28], XL: [40, 31] };
export const boxSize = (size?: string, pack?: number): [number, number] => (pack ? [44, 34] : SIZE[size ?? 'S'] ?? SIZE.S);

export const beltH = (rootW: number) => (rootW < 620 ? 20 : 24);

interface Rect { x: number; y: number; w: number; h: number; row: number }
export type RoomCell = Rect & { type: 'room'; stage: Stage };
export type GateCell = Rect & { type: 'gate'; stage: Stage; gate: Gate; first: boolean; alone: boolean };
export interface Layout { cells: (RoomCell | GateCell)[]; rows: number; H: number; slab: number; roofH: number; bottom: number }

interface Item { stage: Stage; u: number; gates: Gate[] }

/** Cut `items` into exactly `rows` runs that all fit `width`, the widest run as narrow as it can be. */
function split(items: Item[], rows: number, need: (a: Item[]) => number, width: number): Item[][] | null {
  const n = items.length, memo = new Map<number, number>();
  const worst = (from: number, left: number): number => {
    if (left === 1) return need(items.slice(from));
    const key = from * (rows + 1) + left;
    let best = memo.get(key);
    if (best !== undefined) return best;
    best = Infinity;
    for (let i = from + 1; i <= n - left + 1; i++) best = Math.min(best, Math.max(need(items.slice(from, i)), worst(i, left - 1)));
    memo.set(key, best);
    return best;
  };
  const max = worst(0, rows);
  if (max > width) return null;
  const out: Item[][] = [];
  let from = 0;
  for (let left = rows; left > 1; left--) {
    let i = from + 1;
    while (need(items.slice(from, i)) > max || worst(i, left - 1) > max) i++;
    out.push(items.slice(from, i));
    from = i;
  }
  out.push(items.slice(from));
  return out;
}

/** `width` is the building's, `height` the visible body's: a wide scene fills it, a tower scrolls. */
export function layout(stages: Stage[], gates: Gate[], width: number, height: number): Layout {
  /* a gate that shares its stage shows its own name, which needs the width */
  const shared = gates.some((g, i) => gates.findIndex(o => o.after === g.after) !== i);
  const um = width < 480 ? 112 : 126, gateW = width < 480 && !shared ? 62 : 76;
  const items: Item[] = stages.map(s => ({ stage: s, u: WEIGHT[kindOf(s.id)] ?? 1, gates: gates.filter(g => g.after === s.id) }));
  const need = (a: Item[]) => a.reduce((n, i) => n + i.u * um + WALL + i.gates.length * (gateW + WALL), WALL);
  let best: Item[][] | null = null;
  for (let rows = 1; rows <= items.length && !best; rows++) best = split(items, rows, need, width);
  const lines = best ?? items.map(i => [i]);
  const nr = lines.length || 1;
  const slab = width < 480 ? 18 : 22, roofH = width < 480 ? 74 : 104;
  const H = width < 480 ? 158 : width < 620 ? 178 : Math.round(Math.max(190, Math.min(252, (height - 40 - 138 - roofH) / nr - slab)));
  const cells: Layout['cells'] = [];
  let y = roofH;
  lines.forEach((line, row) => {
    const fixed = line.reduce((n, i) => n + WALL + i.gates.length * (gateW + WALL), WALL);
    const unit = (width - fixed) / line.reduce((n, i) => n + i.u, 0);
    let x = WALL;
    for (const i of line) {
      const w = i.u * unit;
      cells.push({ type: 'room', stage: i.stage, x, y, w, h: H, row });
      x += w + WALL;
      for (const gate of i.gates) { cells.push({ type: 'gate', gate, first: gate === i.gates[0], alone: i.gates.length === 1, stage: i.stage, x, y, w: gateW, h: H, row }); x += gateW + WALL; }
    }
    y += H + slab;
  });
  return { cells, rows: nr, H, slab, roofH, bottom: y };
}

/** Tickets held at this doorway. One that names no gate of its own waits at the stage's first. */
export function waitingAt(c: GateCell, tickets: Ticket[], gates: Gate[]): Ticket[] {
  const named = (k: Ticket) => gates.some(g => g.id === k.gate && g.after === c.stage.id);
  return tickets.filter(k => k.state === 'gate' && (k.gate === c.gate.id || (c.first && !named(k))));
}

/** Tickets that stand in the room itself: nobody works them and no doorway holds them. Stuck ones first. */
export function piled(f: RoomFacts, gated: boolean, workerOf: Facts['workerOf'], room: string): Ticket[] {
  return f.tickets
    .filter(k => workerOf.get(k.id)?.stage !== room && k.state !== 'done' && !(gated && k.state === 'gate'))
    .sort((a, b) => Number(b.state === 'stuck') - Number(a.state === 'stuck'));
}

/** Waiting packages stand two abreast, or one in a very narrow room. */
const abreast = (c: RoomCell) => (c.w < 130 ? 1 : 2);

export interface CrewPlan { n: number; more: number; qw: number; s: number; ranks: { n: number; slot: number; up: number }[] }

/** A worker's frame is 100 by 108 at size 1; standing side by side each takes this much of the width. */
const BODY = 72;
/** Where a label sits above a worker, standing or sitting: from the top of its frame. */
export const HEAD = [8, 14] as const;

/** How many workers the room shows, how big, and in how many ranks. */
export function crewPlan(c: RoomCell, workers: number, queued: number): CrewPlan {
  const qw = kindOf(c.stage.id) === 'intake' || !queued ? 0 : Math.min(abreast(c), Math.ceil(queued / 2)) * 34 + 6;
  const avail = c.w - qw - 18, n = workers;
  /* in a narrow room a worker is smaller, so it does not hide its machine */
  const max = Math.min(1, c.h / 222) * (c.h > 170 && c.w < 170 ? .92 : 1);
  if (!n) return { n: 0, more: 0, qw, s: max, ranks: [] };
  for (const s of [max, max * .84]) if (n * BODY * s <= avail) return { n, more: 0, qw, s, ranks: [{ n, slot: Math.min(avail / n, n === 1 ? 88 : 118), up: 0 }] };
  /* more people than the floor holds: the back rank stands on a platform */
  const s = max * .68, slot = BODY * s, per = Math.max(1, Math.floor(avail / slot));
  if (n <= per) return { n, more: 0, qw, s, ranks: [{ n, slot, up: 0 }] };
  if (c.h >= 190) {
    const vis = Math.min(n, per * 2), front = Math.ceil(vis / 2);
    if (vis === n || per > 2) return { n: vis, more: n - vis, qw, s, ranks: [{ n: front, slot, up: 0 }, { n: vis - front, slot, up: Math.round(98 * s + 22) }] };
  }
  const vis = Math.max(1, Math.floor((avail - 30) / slot));
  return { n: vis, more: n - vis, qw, s, ranks: [{ n: vis, slot, up: 0 }] };
}

export interface Post { x: number; slot: number; up: number }

/** Where each visible worker stands: left of its slot, slot width, height above the belt.
    Right of the middle, because the machine stands left. */
export function posts(c: RoomCell, plan: CrewPlan): Post[] {
  const right = kindOf(c.stage.id) === 'ship' ? 1 : c.w < 170 ? .69 : plan.ranks[0]?.n > 1 ? .5 : .62, out: Post[] = [];
  for (const r of plan.ranks) {
    const wide = r.n * r.slot, last = c.w - 12 - wide - (plan.more ? 30 : 0);
    const start = Math.min(last, Math.max(plan.qw + 6, c.w * right - wide / 2));
    for (let i = 0; i < r.n; i++) out.push({ x: start + i * r.slot, slot: r.slot, up: r.up });
  }
  return out;
}

export interface Pack { ticket: Ticket; x: number; y: number; w: number; h: number; size?: string; row: number }
export interface Plus { key: string; x: number; y: number; n: number }

/** Every package drawn on the floor. They live in one layer, so a move can cross rooms. */
export function packages(l: Layout, facts: Facts, rootW: number): { packs: Pack[]; pluses: Plus[] } {
  const packs: Pack[] = [], pluses: Plus[] = [], seen = new Set<string>(), bh = beltH(rootW);
  const gates = l.cells.flatMap(c => (c.type === 'gate' ? [c.gate] : []));
  const gated = new Set(l.cells.filter(c => c.type === 'gate').map(c => c.stage.id));
  const put = (ticket: Ticket, cx: number, bottom: number, row: number, size = ticket.size): number => {
    if (seen.has(ticket.id)) return 0;
    seen.add(ticket.id);
    const [w, h] = boxSize(size, ticket.pack);
    packs.push({ ticket, x: cx - w / 2, y: bottom - h, w, h, size, row });
    return h;
  };
  for (const c of l.cells) {
    const top = c.y + c.h - bh + 5, f = facts.rooms.get(c.stage.id)!;
    if (c.type === 'gate') {
      const waiting = waitingAt(c, f.tickets, gates), high = [0, 0];
      waiting.slice(0, 4).forEach((k, i) => {
        const col = i % 2;
        high[col] += put(k, c.x + (waiting.length === 1 ? c.w / 2 - 12 : 19 + col * 32), top - high[col], c.row);
      });
      continue;
    }
    const rest = piled(f, gated.has(c.stage.id), facts.workerOf, c.stage.id);
    const plan = crewPlan(c, f.workers.length, rest.length), at = posts(c, plan), intake = kindOf(c.stage.id) === 'intake';
    f.workers.slice(0, plan.n).forEach((w, i) => {
      const k = w.ticket === null ? undefined : facts.ticket.get(w.ticket);
      if (!k || k.stage !== c.stage.id || (k.state === 'gate' && gated.has(c.stage.id))) return;
      /* beside the worker, not over its legs */
      const a = at[i], size = plan.s < .7 ? 'XS' : k.size, reach = (w.stuck ? 28 : a.slot >= 84 ? 24 : 17) * plan.s;
      put(k, c.x + Math.max(boxSize(size, k.pack)[0] / 2 + 3, a.x + a.slot / 2 - reach - boxSize(size, k.pack)[0] / 2), a.up ? top - a.up - 5 : top, c.row, size);
    });
    const x0 = intake ? c.w - 72 : 20, high = [0, 0], cols = intake ? 2 : abreast(c), cap = intake ? 2 : cols * 2;
    rest.slice(0, cap).forEach((k, i) => {
      const col = i % cols;
      high[col] += put(k, c.x + x0 + col * 34, top - high[col], c.row);
    });
    if (rest.length > cap && !intake) pluses.push({ key: c.stage.id, x: c.x + 8, y: top - Math.max(...high) - 24, n: rest.length - cap });
  }
  return { packs, pluses };
}

export interface Spot { x: number; y: number; row: number }

/** The way a package takes: along its belt, down the return belts, to its new place. */
export function ridePath(l: Layout, from: Spot, to: Spot): [number, number][] {
  const pts: [number, number][] = [[from.x, from.y]];
  const right = Math.max(...l.cells.map(c => c.x + c.w)) - 30;
  if (to.row > from.row) {
    for (let r = from.row; r < to.row; r++) {
      const slabY = l.roofH + (r + 1) * l.H + r * l.slab - 8;
      pts.push([right, from.y], [right, slabY], [10, slabY], [10, to.row === r + 1 ? to.y : slabY + l.H]);
    }
  } else pts.push([(from.x + to.x) / 2, Math.min(from.y, to.y) - 6]);
  pts.push([to.x, to.y]);
  return pts;
}
