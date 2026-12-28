/* One stage of the workflow: its machine, its light, and whoever stands in it.
   The pictures are lit evenly; .fx-tone puts the room's light over them. */
import { Icon, Rack, Sprite } from './art';
import { joined, useFx, workerName, workerWords } from './context';
import { beltH, crewPlan, HEAD, kindOf, piled, posts, type RoomCell } from './layout';
import { Machine, MachineOn, place } from './machines';
import { lamp, workerState } from './state';
import { Worker } from './Worker';

export function Room({ cell, gated, width, tabStop, onFocus }: { cell: RoomCell; gated: boolean; width: number; tabStop: boolean; onFocus: () => void }) {
  const { t, snapshot, facts, now, live, open } = useFx();
  const stage = cell.stage, kind = kindOf(stage.id), f = facts.rooms.get(stage.id)!, ship = kind === 'ship';
  const stuck = f.tickets.filter(k => k.state === 'stuck').length;
  const waiting = f.tickets.filter(k => k.state === 'waiting').length;
  /* a ticket held at the doorway stands there, not here; with no doorway it is here */
  const here = f.tickets.filter(k => k.state !== 'done' && !(gated && k.state === 'gate')).length;
  const shipped = snapshot.flow?.shipped.now ?? null;
  const plan = crewPlan(cell, f.workers.length, piled(f, gated, facts.workerOf, stage.id).length);
  const at = posts(cell, plan), deck = plan.ranks[1]?.up, bh = beltH(width), high = cell.h - bh - (width < 620 ? 26 : 40);
  const light = lamp(f.workers.map(w => workerState(w, now)), live);
  const spot = { ...place(kind, cell.w, high), bottom: bh + 5 };
  const name = [
    t.l(stage.label), t('here', { n: here }),
    f.workers.length ? t('workers', { n: f.workers.length }) : '',
    stuck ? t('stuckN', { n: stuck }) : '',
    ship && shipped !== null ? t('shipped7', { n: shipped }) : '',
  ].filter(Boolean).join(', ');

  return (
    <li className={`fx-room is-${light} k-${kind}${stuck ? ' has-stuck' : ''}${cell.w < 140 ? ' is-tight' : ''}${f.workers.some(w => w.stuck) ? ' is-told' : ''}`} data-stage={stage.id} style={{ left: cell.x, top: cell.y, width: cell.w, height: cell.h }}>
      <div className="fx-wall fx-s-room" />
      <div className="fx-in-room">
        {kind === 'intake'
          ? <div className="fx-mach" style={{ left: 10, bottom: bh + 6 }}><Rack n={Math.max(0, waiting - 2)} width={cell.w - 20} height={high - 6} /></div>
          : <div className="fx-mach" style={spot}><Machine kind={kind} shipped={ship ? shipped ?? 0 : 0} /></div>}
        {!!deck && <div className="fx-deck" style={{ bottom: bh + deck - 7 }} />}
        <div className="fx-tone" />
        {stuck > 0 && <div className="fx-alarm" />}
        {light === 'lit' && <><div className="fx-cone" /><div className="fx-pool" />{kind !== 'intake' && <div className="fx-mach" style={spot}><MachineOn kind={kind} /></div>}</>}
        <div className="fx-belt fx-s-belt" style={{ height: bh }} />
      </div>
      <div className="fx-lamp" aria-hidden="true">{light === 'lit' && <i className="fx-halo" />}<Sprite name="lamp" />{light !== 'off' && <i className="fx-bulb" />}</div>
      {f.workers.slice(0, plan.n).map((w, i) => {
        const words = workerWords(w, now, t), { x, slot, up } = at[i], wide = slot >= 84;
        return (
          <div key={w.id} className={`fx-worker is-${words.state}`} data-worker={w.id} style={{ left: x, width: slot, bottom: bh - 1 + up, height: 108 * plan.s }}
            onClick={() => open({ ticket: w.ticket! })}>
            <span className="fx-bot" style={{ width: 100 * plan.s }}><Worker seed={w.id} state={words.state} kind={w.activity?.kind} /></span>
            <span className={`fx-act${wide ? '' : ' is-min'}`} style={{ bottom: (108 - HEAD[words.state === 'stuck' ? 1 : 0]) * plan.s }} title={joined(w.group, workerName(w, w.ticket === null ? undefined : facts.ticket.get(w.ticket), t), words.long)}>
              <Icon name={words.icon} size={12} />
              {wide && <span>{words.short}</span>}
            </span>
          </div>
        );
      })}
      {plan.more > 0 && <span className="fx-plus" style={{ right: 6, bottom: bh + 20 }}>+{plan.more}</span>}
      <button type="button" className="fx-plate" data-room={stage.id} data-rove={stage.id} tabIndex={tabStop ? 0 : -1} aria-label={name}
        onFocus={onFocus} onClick={e => open({ room: stage.id }, e.currentTarget)}>
        <span>{t.l(stage.label)}</span>
        {(!ship || here > 0) && <b>{here}</b>}
        {ship && shipped !== null && <b className="fx-done">{f.tickets.length > 0 && '· '}{t('doneN', { n: shipped })}</b>}
      </button>
      <span className={`fx-beacon${stuck ? ' is-on' : ''}`} title={stuck ? t('stuckN', { n: stuck }) : undefined}><Sprite name={stuck ? 'beacon-red' : 'beacon'} />{stuck > 0 && <em>{stuck}</em>}</span>
    </li>
  );
}
