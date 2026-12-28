/* "Needs you" comes first: one button per item, named by the act. */
import { useState } from 'react';
import { Icon } from './art';
import { Age, joined, Oops, useFx } from './context';
import { OLD_MS } from './contract';
import type { Need } from './state';

export function Needs({ width }: { width: number }) {
  const { t, snapshot, now, live, can, actions, open } = useFx();
  const [all, setAll] = useState(false);
  const [older, setOlder] = useState(false);
  const needs = snapshot.needs;
  const isOld = (n: Need) => !!n.since && now - Date.parse(n.since) > OLD_MS;
  const fresh = needs.filter(n => !isOld(n)), old = needs.filter(isOld);
  const limit = width < 620 ? 3 : width < 1000 ? 4 : 5;
  /* no "Show all" for the sake of one item */
  const cap = width >= 620 && fresh.length === limit + 1 ? limit + 1 : limit;
  const goes = can('open_need') || can('open_ticket');
  /* a question is answered in the session that asked it */
  const shows = (n: Need) => n.kind === 'ask' && can('open_session') && !!snapshot.workers.find(w => w.id === n.worker)?.reachable;

  if (snapshot.connection === 'loading') {
    return <section className="fx-card fx-needs"><h2>{t('needs')}</h2><ul>{[0, 1, 2].map(i => <li key={i} className="fx-sk" />)}</ul></section>;
  }
  if (!needs.length) {
    const first = !snapshot.tickets.length;
    return (
      <section className="fx-card fx-needs is-clear">
        <h2>{first ? t('emptyT') : t('none')}</h2>
        <p>{first ? t('emptyB') : t('noneSub')}</p>
        {first && can('create_ticket') && (
          <button type="button" className="fx-btn is-main" disabled={!live || actions.busy.has('create')} onClick={() => void actions.run('create', 'create_ticket', {})}>
            <Icon name="plus" />{t('create')}
          </button>
        )}
        <Oops k="create" />
      </section>
    );
  }

  const go = (n: Need, from: HTMLElement) => {
    if (n.kind === 'ask') {
      if (shows(n)) void actions.run(`need:${n.id}`, 'open_session', { worker: n.worker! });
      else open(n.ticket ? { ticket: n.ticket, need: n.id } : { worker: n.worker! }, from);
    } else if (!n.ticket) return;
    else if (can('open_need')) void actions.run(`need:${n.id}`, 'open_need', { need: n.id, ticket: n.ticket, kind: n.kind });
    else if (can('open_ticket')) void actions.run(`need:${n.id}`, 'open_ticket', { ticket: n.ticket });
    else open({ ticket: n.ticket, need: n.id }, from);
  };

  const row = (n: Need, first: boolean) => (
    <li key={n.id}>
      <button type="button" className={`fx-need is-${n.kind}`} data-need={n.id} onClick={e => go(n, e.currentTarget)}>
        <span className="fx-need-ic"><Icon name={n.kind} /></span>
        <span className="fx-need-t">
          <strong title={joined(n.group, t.l(n.title))}>{t.l(n.title)}</strong>
          <small>{n.group && `${n.group} · `}{t(`k_${n.kind}`)}{n.since && <> · <Age since={n.since} /></>}</small>
        </span>
        <span className={`fx-go${first ? ' is-main' : ''}`}>{(n.kind === 'ask' ? shows(n) : goes) ? t(`b_${n.kind}`) : t('see')}</span>
      </button>
      <Oops k={`need:${n.id}`} />
    </li>
  );

  return (
    <section className="fx-card fx-needs" aria-label={t('needs')}>
      <h2>{t('needs')}{fresh.length > 0 && <b>{fresh.length}</b>}</h2>
      <ul>{(all ? fresh : fresh.slice(0, cap)).map((n, i) => row(n, i === 0))}</ul>
      {fresh.length > cap && (
        <button type="button" className="fx-more" aria-expanded={all} onClick={() => setAll(!all)}>
          {all ? t('fewer') : t('all', { n: fresh.length })}
        </button>
      )}
      {old.length > 0 && (
        <button type="button" className="fx-more is-older" aria-expanded={older} onClick={() => setOlder(!older)}>
          {older ? t('hideOlder') : t('older', { n: old.length })}
        </button>
      )}
      {older && <ul>{old.map((n, i) => row(n, !fresh.length && i === 0))}</ul>}
    </section>
  );
}
