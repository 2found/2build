/* "On shift": the workers in words, each with its face. */
import { Age, joined, useFx, workerName, workerWords } from './context';
import { WORKER_ORDER, workerState, type Worker } from './state';
import { WorkerFace } from './Worker';

/** state and age of one worker, in words */
export function Doing({ w }: { w: Worker }) {
  const { t, now } = useFx();
  const words = workerWords(w, now, t);
  return <>{words.long}{words.since && <> · <Age since={words.since} /></>}</>;
}

export function Crew() {
  const { t, snapshot, facts, now, open } = useFx();
  if (snapshot.connection === 'loading') return null;
  if (!snapshot.workers.length) {
    return snapshot.tickets.length
      ? <section className="fx-card fx-crewlist is-clear"><h2>{t('idle')}</h2><p>{t('idleSub')}</p></section>
      : null;
  }
  const sorted = [...snapshot.workers].sort((a, b) => WORKER_ORDER[workerState(a, now)] - WORKER_ORDER[workerState(b, now)]);
  return (
    <section className="fx-card fx-crewlist">
      <h2>{t('working')}<b>{sorted.length}</b></h2>
      <ul tabIndex={0} aria-label={t('working')}>
        {sorted.map(w => {
          const words = workerWords(w, now, t);
          const ticket = w.ticket === null ? undefined : facts.ticket.get(w.ticket);
          return (
            <li key={w.id}>
              <button type="button" data-worker={w.id} className={`is-${words.state}`} title={joined(ticket && w.group, workerName(w, ticket, t))}
                onClick={e => open(ticket ? { ticket: ticket.id } : { worker: w.id }, e.currentTarget)}>
                <span className="fx-face"><WorkerFace seed={w.id} state={words.state} /></span>
                <span className="fx-need-t">
                  <strong>{workerName(w, ticket, t)}</strong>
                  <small><Doing w={w} /></small>
                </span>
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
