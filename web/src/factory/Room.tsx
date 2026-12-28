/* One stage of the workflow: its machine, its light, and whoever stands in it. */
import { Icon, Rack } from './art';
import { joined, useFx, workerName, workerWords } from './context';
import { beltH, crewPlan, kindOf, piled, posts, type RoomCell } from './layout';
import { Machine } from './machines';
import { Robot } from './Robot';
import { lamp, workerState } from './state';

export function Room({ cell, gated, width, tabStop, onFocus }: { cell: RoomCell; gated: boolean; width: number; tabStop: boolean; onFocus: () => void }) {
  const { t, snapshot, facts, now, live, open } = useFx();
  const stage = cell.stage, kind = kindOf(stage.id), f = facts.rooms.get(stage.id)!, ship = kind === 'ship';
  const stuck = f.tickets.filter(k => k.state === 'stuck').length;
  const waiting = f.tickets.filter(k => k.state === 'waiting').length;
  /* a ticket held at the doorway stands there, not here; with no doorway it is here */
  const here = f.tickets.filter(k => k.state !== 'done' && !(gated && k.state === 'gate')).length;
  const shipped = snapshot.flow?.shipped.now ?? null;
  const plan = crewPlan(cell, f.workers.length, piled(f, gated, facts.workerOf, stage.id).length);
  const at = posts(cell, plan), deck = plan.ranks[1]?.up, bh = beltH(width), machineH = cell.h - bh - 34;
  const light = lamp(f.workers.map(w => workerState(w, now)), live);
  const name = [
    t.l(stage.label), t('here', { n: here }),
    f.workers.length ? t('workers', { n: f.workers.length }) : '',
    stuck ? t('stuckN', { n: stuck }) : '',
    ship && shipped !== null ? t('shipped7', { n: shipped }) : '',
  ].filter(Boolean).join(', ');

  return (
    <li className={`fx-room is-${light} k-${kind}${stuck ? ' has-stuck' : ''}${cell.w < 140 ? ' is-tight' : ''}${f.workers.some(w => w.stuck) ? ' is-told' : ''}`} data-stage={stage.id} style={{ left: cell.x, top: cell.y, width: cell.w, height: cell.h }}>
      <div className="fx-wall" />
      <div className="fx-cone" />
      {kind === 'intake'
        ? <div className="fx-rack" style={{ bottom: bh + 4, left: 12 }}><Rack n={Math.max(0, waiting - 2)} width={Math.floor(cell.w - 24)} height={Math.floor(machineH - 4)} /></div>
        : <div className={`fx-mach${ship ? ' is-ship' : ''}`} style={{ height: machineH, bottom: bh }}><Machine kind={kind} shipped={ship ? shipped ?? 0 : 0} /></div>}
      <div className="fx-lamp" />
      {!!deck && <div className="fx-deck" style={{ bottom: bh + deck - 7 }} />}
      {f.workers.slice(0, plan.n).map((w, i) => {
        const words = workerWords(w, now, t), { x, slot, up } = at[i], wide = slot >= 84;
        return (
          <div key={w.id} className={`fx-worker is-${words.state}`} data-worker={w.id} style={{ left: x, width: slot, bottom: bh + 1 + up }}
            onClick={() => open({ ticket: w.ticket! })}>
            <span className={`fx-act${wide ? '' : ' is-min'}`} title={joined(w.group, workerName(w, w.ticket === null ? undefined : facts.ticket.get(w.ticket), t), words.long)}>
              <Icon name={words.icon} size={12} />
              {wide && <span>{words.short}</span>}
            </span>
            <span className="fx-bot" style={{ width: 64 * plan.s, height: 96 * plan.s }}>
              <Robot role={w.role ?? stage.role} state={words.state} kind={w.activity?.kind} />
            </span>
          </div>
        );
      })}
      {plan.more > 0 && <span className="fx-plus" style={{ right: 6, bottom: bh + 20 }}>+{plan.more}</span>}
      <div className="fx-belt" style={{ height: bh }} />
      <button type="button" className="fx-plate" data-room={stage.id} data-rove={stage.id} tabIndex={tabStop ? 0 : -1} aria-label={name}
        onFocus={onFocus} onClick={e => open({ room: stage.id }, e.currentTarget)}>
        <span>{t.l(stage.label)}</span>
        {(!ship || here > 0) && <b>{here}</b>}
        {ship && shipped !== null && <b className="fx-done">{f.tickets.length > 0 && '· '}{t('doneN', { n: shipped })}</b>}
      </button>
      <span className={`fx-beacon${stuck ? ' is-on' : ''}`} title={stuck ? t('stuckN', { n: stuck }) : undefined}>{stuck > 0 && <em>{stuck}</em>}</span>
    </li>
  );
}
