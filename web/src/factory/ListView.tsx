/* The full text equivalent of the floor: every ticket, by stage. */
import { useState } from 'react';
import { Icon } from './art';
import { Age, joined, queuedWords, useFx, workerName, workerWords } from './context';
import { Doing } from './Crew';
import { kindOf } from './layout';
import { byTicketState, type Ticket, type Worker } from './state';

const STATE_ICON: Record<Ticket['state'], string> = { stuck: 'stuck', gate: 'gate', running: 'play', waiting: 'quiet', paused: 'pause', done: 'ok' };

export function StateTag({ ticket }: { ticket: Ticket }) {
  const { t } = useFx();
  const { state } = ticket;
  return <span className={`fx-tag is-${state}`}><Icon name={STATE_ICON[state]} size={13} />{queuedWords(ticket, t) || t(`st_${state}`)}</span>;
}

export function WorkerLine({ w }: { w: Worker }) {
  const { t, now } = useFx();
  const words = workerWords(w, now, t);
  return <span className={`fx-inl is-${words.state}`}><Icon name={words.icon} size={13} /><Doing w={w} /></span>;
}

function Group({ name, tickets, limit }: { name: string; tickets: Ticket[]; limit: number }) {
  const { t, facts, open } = useFx();
  const [all, setAll] = useState(false);
  return (
    <tbody>
      <tr className="fx-gr"><th colSpan={4} scope="rowgroup">{name}<b>{tickets.length}</b></th></tr>
      {(all ? tickets : tickets.slice(0, limit)).map(k => {
        const w = facts.workerOf.get(k.id);
        return (
          <tr key={k.id} data-ticket={k.id} onClick={() => open({ ticket: k.id })}>
            <td><button type="button" title={joined(k.group, t.l(k.title))}>{t.l(k.title)}</button><small>{joined(k.group, k.ref ?? k.id)}</small></td>
            <td><StateTag ticket={k} /></td>
            <td>{w ? <WorkerLine w={w} /> : '–'}</td>
            <td className="fx-num">{k.since ? <Age since={k.since} /> : '–'}</td>
          </tr>
        );
      })}
      {tickets.length > limit && !all && (
        <tr className="fx-rest">
          <td colSpan={4}>{t('upTo', { a: limit, b: tickets.length })} · <button type="button" className="fx-link" onClick={() => setAll(true)}>{t('showRows', { n: tickets.length })}</button></td>
        </tr>
      )}
    </tbody>
  );
}

export function ListView() {
  const { t, snapshot, facts, open } = useFx();
  const groups = snapshot.factory.stages
    .map(s => ({ id: s.id, name: t.l(s.label), tickets: [...facts.rooms.get(s.id)!.tickets].sort(byTicketState), limit: ['intake', 'ship'].includes(kindOf(s.id)) ? 4 : 12 }))
    .filter(g => g.tickets.length);
  if (facts.stray.length) {
    groups.unshift({ id: ' stray', name: facts.stray.length === 1 ? t('stray1') : t('stray', { n: facts.stray.length }), tickets: facts.stray, limit: 12 });
  }
  const loose = snapshot.workers.filter(w => w.ticket === null);
  return (
    <div className="fx-page">
      {!groups.length && <div className="fx-blank"><h2>{t('emptyT')}</h2><p>{t('emptyB')}</p></div>}
      <table className="fx-table">
        <thead><tr><th>{t('ticket')}</th><th>{t('state')}</th><th>{t('activity')}</th><th>{t('updated')}</th></tr></thead>
        {groups.map(g => <Group key={g.id} name={g.name} tickets={g.tickets} limit={g.limit} />)}
        {loose.length > 0 && (
          <tbody>
            <tr className="fx-gr"><th colSpan={4} scope="rowgroup">{t('noTickets')}<b>{loose.length}</b></th></tr>
            {loose.map(w => (
              <tr key={w.id} data-worker={w.id} onClick={() => open({ worker: w.id })}>
                <td><button type="button">{workerName(w, undefined, t)}</button><small>{joined(w.group, w.id)}</small></td>
                <td />
                <td><WorkerLine w={w} /></td>
                <td />
              </tr>
            ))}
          </tbody>
        )}
      </table>
    </div>
  );
}
