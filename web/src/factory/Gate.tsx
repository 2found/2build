/* A doorway where a person is asked: amber with the barrier down while somebody waits. */
import { Icon } from './art';
import { useFx } from './context';
import { beltH, waitingAt, type GateCell } from './layout';

export function Gate({ cell, width, tabStop, onFocus }: { cell: GateCell; width: number; tabStop: boolean; onFocus: () => void }) {
  const { t, facts, snapshot, open } = useFx();
  const waiting = waitingAt(cell, facts.rooms.get(cell.stage.id)!.tickets, snapshot.factory.gates);
  const n = waiting.length;
  return (
    <li className={`fx-gate${n ? ' is-on' : ''}`} data-gate={cell.gate.id} style={{ left: cell.x, top: cell.y, width: cell.w, height: cell.h }}>
      <div className="fx-wall" />
      {/* focusable while empty, so the arrows can walk every doorway */}
      <button type="button" className="fx-gatebtn" data-rove={`gate:${cell.gate.id}`} tabIndex={tabStop ? 0 : -1} aria-disabled={!n}
        aria-label={`${t.l(cell.gate.label)}: ${n ? t('waiting', { n }) : t('gateEmpty')}`} onFocus={onFocus}
        onClick={e => { if (n) open(n === 1 ? { ticket: waiting[0].id } : { room: cell.stage.id }, e.currentTarget); }}>
        <span className="fx-you"><Icon name="mine" size={22} /></span>
        <span className={cell.alone ? 'fx-gate-t' : 'fx-gate-t is-named'}>{cell.alone ? t('gate') : t.l(cell.gate.label)}</span>
        {n > 0 && <b>{n}</b>}
      </button>
      <div className="fx-boom"><i /></div>
      <div className="fx-belt" style={{ height: beltH(width) }} />
    </li>
  );
}
