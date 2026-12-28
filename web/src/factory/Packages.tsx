/* Tickets as packages, in one layer so a move can cross rooms. A package rides
   once, when its ticket's stage changed between two snapshots. */
import { useLayoutEffect, useRef } from 'react';
import { PackageBox } from './art';
import { joined, queuedWords, useFx } from './context';
import { packages, ridePath, type Layout, type Spot } from './layout';
import { workerState } from './state';

function ride(node: HTMLElement, path: [number, number][]) {
  let length = 0;
  const at = path.map((p, i) => (i ? (length += Math.hypot(p[0] - path[i - 1][0], p[1] - path[i - 1][1])) : 0));
  node.getAnimations?.().forEach(a => a.cancel());
  node.classList.add('is-riding');
  const run = node.animate(
    path.map((p, i) => ({ transform: `translate(${p[0]}px,${p[1]}px)`, offset: length ? at[i] / length : 1 })),
    { duration: Math.min(5200, 700 + length * 2.2), easing: 'linear' },
  );
  run.onfinish = () => node.classList.remove('is-riding');
}

export function Packages({ plan, width }: { plan: Layout; width: number }) {
  const { t, store, facts, now, live, open } = useFx();
  const { packs, pluses } = packages(plan, facts, width);
  const nodes = useRef(new Map<string, HTMLElement>());
  const last = useRef<{ seq: number; spots: Map<string, Spot & { stage: string }> } | null>(null);
  const seq = store.get().seq;

  useLayoutEffect(() => {
    const before = last.current;
    const spots = new Map(packs.map(k => [k.ticket.id, { x: k.x, y: k.y, row: k.row, stage: k.ticket.stage }]));
    last.current = { seq, spots };
    if (!live || !store.get().shown) {
      /* only the ones on their way: asking an element for its animations makes a hidden page render */
      for (const node of nodes.current.values()) {
        if (!node.classList.contains('is-riding')) continue;
        node.getAnimations?.().forEach(a => a.cancel());
        node.classList.remove('is-riding');
      }
      return;
    }
    if (!before || before.seq === seq) return;
    const still = typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
    for (const [id, node] of nodes.current) {
      node.classList.remove('is-moved');
      const from = before.spots.get(id), to = spots.get(id);
      if (!from || !to || from.stage === to.stage) continue;
      /* under reduced motion the new place is marked instead */
      if (still || !node.animate) node.classList.add('is-moved');
      else ride(node, ridePath(plan, from, to));
    }
  });

  /* a package in a room with its light out is dark too */
  const dark = (stage: string) => facts.rooms.get(stage)!.workers.every(w => workerState(w, now) === 'unknown');

  return (
    <div className="fx-pks" aria-hidden="true">
      {packs.map(k => (
        <div key={k.ticket.id} className={`fx-pk is-${k.ticket.state}${k.ticket.state !== 'gate' && dark(k.ticket.stage) ? ' is-dark' : ''}`} data-ticket={k.ticket.id} title={joined(k.ticket.group, t.l(k.ticket.title), queuedWords(k.ticket, t))}
          style={{ transform: `translate(${k.x.toFixed(1)}px,${k.y.toFixed(1)}px)` }} onClick={() => open({ ticket: k.ticket.id })}
          ref={node => { if (!node) return; nodes.current.set(k.ticket.id, node); return () => { nodes.current.delete(k.ticket.id); }; }}>
          <PackageBox size={k.size} state={k.ticket.state} pack={k.ticket.pack} />
        </div>
      ))}
      {pluses.map(p => <span key={p.key} className="fx-plus" style={{ left: p.x, top: p.y }}>+{p.n}</span>)}
    </div>
  );
}
