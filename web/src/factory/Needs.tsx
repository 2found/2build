/* "Needs you" comes first: one button per item, named by the act. */
import { useState } from 'react';
import { Icon } from './art';
import { Age, Oops, useFx } from './context';
import type { Need } from './state';

export function Needs({ width }: { width: number }) {
  const { t, snapshot, live, can, actions, open } = useFx();
  const [all, setAll] = useState(false);
  const needs = snapshot.needs;
  const limit = width < 620 ? 3 : width < 1000 ? 4 : 5;
  /* no "Show all" for the sake of one item */
  const cap = width >= 620 && needs.length === limit + 1 ? limit + 1 : limit;
  const goes = can('open_need') || can('open_ticket');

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
    if (can('open_need')) void actions.run(`need:${n.id}`, 'open_need', { need: n.id, ticket: n.ticket, kind: n.kind });
    else if (can('open_ticket')) void actions.run(`need:${n.id}`, 'open_ticket', { ticket: n.ticket });
    else open({ ticket: n.ticket, need: n.id }, from);
  };

  return (
    <section className="fx-card fx-needs" aria-label={t('needs')}>
      <h2>{t('needs')}<b>{needs.length}</b></h2>
      <ul>
        {(all ? needs : needs.slice(0, cap)).map((n, i) => (
          <li key={n.id}>
            <button type="button" className={`fx-need is-${n.kind}`} data-need={n.id} onClick={e => go(n, e.currentTarget)}>
              <span className="fx-need-ic"><Icon name={n.kind} /></span>
              <span className="fx-need-t">
                <strong title={t.l(n.title)}>{t.l(n.title)}</strong>
                <small>{t(`k_${n.kind}`)}{n.since && <> · <Age since={n.since} /></>}</small>
              </span>
              <span className={`fx-go${i === 0 ? ' is-main' : ''}`}>{goes ? t(`b_${n.kind}`) : t('see')}</span>
            </button>
            <Oops k={`need:${n.id}`} />
          </li>
        ))}
      </ul>
      {needs.length > cap && (
        <button type="button" className="fx-more" aria-expanded={all} onClick={() => setAll(!all)}>
          {all ? t('fewer') : t('all', { n: needs.length })}
        </button>
      )}
    </section>
  );
}
