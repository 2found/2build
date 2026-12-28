/* The line as the factory files describe it, what `bbs factory check` says, the roles and upkeep. */
import { Fragment } from 'react';
import { Icon } from './art';
import { Oops, useFx } from './context';
import { Robot } from './Robot';

export function Setup() {
  const { t, snapshot, live, can, actions } = useFx();
  const { factory, upkeep } = snapshot, problems = factory.check.problems;
  const off = !live;
  return (
    <div className="fx-page fx-setup">
      <section>
        <div className="fx-pagehead">
          <h2>{t('line')}</h2>
          <span className="fx-src">{factory.source ? <code>{factory.source}</code> : t('builtin')}</span>
        </div>
        <ol className="fx-line" tabIndex={0} aria-label={t('line')}>
          {factory.stages.map(s => {
            const gates = factory.gates.filter(g => g.after === s.id), back = factory.stages.find(x => x.id === s.fail);
            const role = factory.roles.find(r => r.id === s.role);
            return (
              <Fragment key={s.id}>
                <li className={problems.some(p => p.stage === s.id) ? 'is-bad' : undefined}>
                  <span className="fx-line-m"><Robot role={s.role} state="quiet" /></span>
                  <strong>{t.l(s.label)}</strong>
                  <small>{s.role ? t('by', { r: role ? t.l(role.label) : s.role }) : '–'}</small>
                  {back && <small className="fx-backs"><Icon name="back" size={12} />{t('branchTo', { s: t.l(back.label) })}</small>}
                </li>
                {gates.map(gate => <li key={gate.id} className="fx-line-g"><Icon name="gate" size={20} /><strong>{t.l(gate.label)}</strong><small>{t('person')}</small></li>)}
              </Fragment>
            );
          })}
        </ol>
      </section>
      <section className={`fx-check${problems.length ? ' is-bad' : ''}`}>
        <h2><Icon name={problems.length ? 'stuck' : 'ok'} size={18} />{problems.length === 0 ? t('ok') : problems.length === 1 ? t('bad1') : t('bad', { n: problems.length })}</h2>
        {problems.length ? (
          <ul>
            {problems.map((p, i) => {
              const said = t.problem(p), original = t.l(p.text);
              return (
                <li key={i}>
                  <code>{p.file}{p.line ? `:${p.line}` : ''}</code>
                  <strong>{p.stage ?? '–'}</strong>
                  <span>{said}{said !== original && <small>{original}</small>}</span>
                </li>
              );
            })}
          </ul>
        ) : <p>{t('noProblems')}</p>}
        <small>{t('checkAt', { t: t.clock(factory.check.at) })}</small>
      </section>
      <section>
        <h2>{t('roles')}</h2>
        <table className="fx-table fx-roles">
          <thead><tr><th>{t('role')}</th><th>{t('edits')}</th><th>{t('reviews')}</th><th>{t('never')}</th></tr></thead>
          <tbody>
            {factory.roles.map(r => (
              <tr key={r.id}>
                <td><span className="fx-role"><Robot role={r.id} state="quiet" /><strong>{t.l(r.label)}</strong></span></td>
                <td>{r.edits.length ? <code>{r.edits.join(', ')}</code> : '–'}</td>
                <td>{r.reviews ? <><Icon name="ok" /><span className="fx-vh">{t('yes')}</span></> : '–'}</td>
                <td>{r.never.length ? r.never.map(n => t.l(n)).join('; ') : '–'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
      {upkeep && (
        <section className="fx-upset">
          <div className="fx-pagehead">
            <h2>{t('upkeep')}</h2>
            <Oops k="upkeep_run" /><Oops k="upkeep" />
            {can('upkeep_run') && <button type="button" className="fx-btn" disabled={off || upkeep.running || actions.busy.has('upkeep_run')} onClick={() => void actions.run('upkeep_run', 'upkeep_run', {})}>{t('runNow')}</button>}
            {can('upkeep_set') && <button type="button" className="fx-btn" disabled={off || actions.busy.has('upkeep')} onClick={actions.setUpkeep}>{actions.upkeepOn ? t('turnOff') : t('turnOn')}</button>}
          </div>
          <p>{t('upWhat')}</p>
          {!upkeep.on && can('upkeep_set') && <p>{t('upWarn', { d: t.l(upkeep.schedule) })}</p>}
          <p className="fx-inl">
            <Icon name={upkeep.on ? 'ok' : 'pause'} size={14} />
            {upkeep.running ? t('upRunning') : upkeep.on ? <>{t('upOn', { d: t.l(upkeep.schedule) })}{upkeep.next && ` · ${t('upNext', { d: t.day(upkeep.next) })}`}</> : t('upOff')}
          </p>
          {upkeep.last && <p>{t('upLast', { d: t.l(upkeep.last) })}</p>}
          {upkeep.note && <p>{t.l(upkeep.note)}</p>}
        </section>
      )}
    </div>
  );
}
