import { describe, expect, it } from 'vitest';
import { fixture, SCENARIOS } from './fixtures';
import { crewPlan, layout, packages, posts, waitingAt, type GateCell, type RoomCell } from './layout';
import { facts, type Gate, type Stage } from './state';

const stages = (n: number): Stage[] => {
  const base = fixture('busy').factory.stages;
  return Array.from({ length: n }, (_, i) => (i < base.length ? base[i] : { id: `extra-${i}`, label: `Extra ${i}`, next: [] }));
};
const GATES: Gate[] = fixture('busy').factory.gates;
/* the building's width when the unit is 390, 900 and 1440 wide, and the body's height there */
const WIDTHS = [[366, 660], [868, 760], [1036, 804]] as const;

describe('layout', () => {
  for (const n of [3, 9, 14]) {
    it.each(WIDTHS)(`${n} stages fit ${'%i'} wide, in order and without overlap`, (width, height) => {
      const list = stages(n), l = layout(list, GATES, width, height);
      expect(l.cells.filter(c => c.type === 'room').map(c => c.stage.id)).toEqual(list.map(s => s.id));
      expect(l.cells.filter(c => c.type === 'gate')).toHaveLength(GATES.filter(g => list.some(s => s.id === g.after)).length);
      for (const c of l.cells) {
        expect(c.x).toBeGreaterThanOrEqual(0);
        expect(c.x + c.w).toBeLessThanOrEqual(width);
        expect(c.h).toBeGreaterThanOrEqual(158);
      }
      for (let i = 1; i < l.cells.length; i++) {
        const a = l.cells[i - 1], b = l.cells[i];
        if (a.row === b.row) expect(b.x).toBeGreaterThanOrEqual(a.x + a.w);
        else expect(b.y).toBeGreaterThanOrEqual(a.y + a.h);
      }
      expect(l.bottom).toBe(l.roofH + l.rows * (l.H + l.slab));
    });
  }

  /* the room plate has the room less 44 px, and wraps a name onto a second line inside that */
  it('never makes a room too narrow for its plate', () => {
    for (const n of [3, 9, 14]) for (const [width, height] of WIDTHS)
      for (const c of layout(stages(n), GATES, width, height).cells.filter(c => c.type === 'room')) expect(c.w).toBeGreaterThanOrEqual(108);
  });

  it('gives the default factory 2 floors on a desktop, 3 in a 900 px tab, a tower on a phone', () => {
    const rows = WIDTHS.map(([w, h]) => layout(stages(9), GATES, w, h).rows);
    expect(rows).toEqual([5, 3, 2]);
  });

  it('keeps the gate beside the stage it follows', () => {
    const cells = layout(stages(9), GATES, 366, 660).cells;
    for (const [i, c] of cells.entries()) if (c.type === 'gate') expect([cells[i - 1].stage.id, cells[i - 1].row]).toEqual([c.gate.after, c.row]);
  });

  it('copes with a factory of no stages and one of very many', () => {
    expect(layout([], [], 1000, 700).cells).toEqual([]);
    expect(layout(stages(40), GATES, 1036, 804).cells.filter(c => c.type === 'room')).toHaveLength(40);
  });
});

describe('crewPlan', () => {
  const room = layout(stages(9), GATES, 1036, 804).cells.find(c => c.stage.id === 'build') as RoomCell;

  it('counts everyone it cannot draw', () => {
    for (const n of [0, 1, 3, 9, 20, 60]) {
      const plan = crewPlan(room, n, 2);
      expect(plan.n + plan.more).toBe(n);
      expect(plan.ranks.reduce((sum, r) => sum + r.n, 0)).toBe(plan.n);
    }
    expect(crewPlan(room, 60, 2).more).toBeGreaterThan(0);
  });
});

describe('two gates after one stage', () => {
  const base = fixture('busy'), last = base.factory.gates.at(-1)!;
  const push = { id: 'push-go', after: last.after, label: 'Push go' };
  const gates = [...base.factory.gates, push];
  const [a, b, c] = base.tickets.map((k, i) => ({ ...k, stage: last.after, state: 'gate' as const, gate: [push.id, last.id, undefined][i] }));
  const l = layout(base.factory.stages, gates, 1036, 804);
  const cell = (id: string) => l.cells.find(x => x.type === 'gate' && x.gate.id === id) as GateCell;

  it('draws both, and each holds its own tickets', () => {
    expect(waitingAt(cell('push-go'), [a, b, c], gates)).toEqual([a]);
    expect(waitingAt(cell(last.id), [a, b, c], gates)).toEqual([b, c]);
    const { packs } = packages(l, facts({ ...base, factory: { ...base.factory, gates }, tickets: [a, b, c], workers: [] }), 1440);
    const at = (id: string) => packs.find(p => p.ticket.id === id)!.x;
    expect(at(a.id)).toBeGreaterThanOrEqual(cell('push-go').x);
    expect(at(b.id)).toBeLessThan(cell('push-go').x);
  });
});

describe('a lone worker', () => {
  it.each(WIDTHS)('stands right of its machine with its package beside its legs, %i wide', (width, height) => {
    const snap = fixture('busy'), l = layout(snap.factory.stages, snap.factory.gates, width, height), f = facts(snap);
    const { packs } = packages(l, f, width);
    for (const c of l.cells) {
      const crew = c.type === 'room' ? f.rooms.get(c.stage.id)!.workers : [];
      if (c.type !== 'room' || crew.length !== 1) continue;
      const plan = crewPlan(c, 1, 0), [at] = posts(c, plan), middle = at.x + at.slot / 2;
      expect(middle, c.stage.id).toBeGreaterThan(c.w / 2);
      const pack = packs.find(p => p.ticket.id === crew[0].ticket);
      if (pack && f.ticket.get(pack.ticket.id)!.state !== 'gate') expect(pack.x + pack.w, c.stage.id).toBeLessThanOrEqual(c.x + middle - 16 * plan.s);
    }
  });
});

describe('packages', () => {
  it.each(SCENARIOS)('%s draws each ticket at most once, gate tickets at their doorway', name => {
    const snap = fixture(name), l = layout(snap.factory.stages, snap.factory.gates, 1036, 804);
    const { packs } = packages(l, facts(snap), 1440);
    expect(new Set(packs.map(p => p.ticket.id)).size).toBe(packs.length);
    for (const p of packs.filter(p => p.ticket.state === 'gate')) {
      const gate = l.cells.find(c => c.type === 'gate' && c.stage.id === p.ticket.stage)!;
      expect(p.x).toBeGreaterThanOrEqual(gate.x);
      expect(p.x + p.w).toBeLessThanOrEqual(gate.x + gate.w + 1);
    }
  });
});
