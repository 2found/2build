/* A gate where a person is asked: shut, amber and lit while somebody waits; else it stands open and dark. */
import { Icon, Sprite } from './art';
import { useFx } from './context';
import { beltH, waitingAt, type GateCell } from './layout';

export function Gate({ cell, width, tabStop, onFocus }: { cell: GateCell; width: number; tabStop: boolean; onFocus: () => void }) {
  const { t, facts, snapshot, open } = useFx();
  const waiting = waitingAt(cell, facts.rooms.get(cell.stage.id)!.tickets, snapshot.factory.gates);
  const n = waiting.length, bh = beltH(width), k = Math.min(cell.w / 76, (cell.h - bh - 68) / 118);
  const spot = { left: (cell.w - 76 * k) / 2, bottom: bh + 2, width: 76 * k, height: 124 * k };
  return (
    <li className={`fx-gate${n ? ' is-on' : ''}`} data-gate={cell.gate.id} style={{ left: cell.x, top: cell.y, width: cell.w, height: cell.h }}>
      <div className="fx-wall fx-s-room" />
      <div className="fx-in-room">
        <div className="fx-mach" style={spot}>
          <span className="fx-shade"><Sprite name="gate-sh" /></span>
          <Sprite name="gate" />
        </div>
        <div className="fx-tone" />
        <div className="fx-mach" style={spot}>
          {n > 0 && <Sprite name="gate-on" />}
          <i className="fx-leaf is-l"><Sprite name="gate-l" /></i><i className="fx-leaf is-r"><Sprite name="gate-r" /></i>
        </div>
        <div className="fx-belt fx-s-belt" style={{ height: bh }} />
      </div>
      {/* focusable while empty, so the arrows can walk every doorway */}
      <button type="button" className="fx-gatebtn" data-rove={`gate:${cell.gate.id}`} tabIndex={tabStop ? 0 : -1} aria-disabled={!n}
        aria-label={`${t.l(cell.gate.label)}: ${n ? t('waiting', { n }) : t('gateEmpty')}`} onFocus={onFocus}
        onClick={e => { if (n) open(n === 1 ? { ticket: waiting[0].id } : { room: cell.stage.id }, e.currentTarget); }}>
        <span className="fx-you"><Icon name="mine" size={20} /></span>
        <span className={cell.alone ? 'fx-gate-t' : 'fx-gate-t is-named'}>{cell.alone ? t('gate') : t.l(cell.gate.label)}</span>
        {n > 0 && <b>{n}</b>}
      </button>
    </li>
  );
}
