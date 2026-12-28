/* Teams: who leads what, whether the lead is there. */
import { Icon } from './art';
import { Age, Oops, useFx } from './context';
import { WorkerFace } from './Worker';

const LOOK = { live: ['acting', 'ok'], gone: ['stuck', 'stuck'], held: ['quiet', 'pause'] } as const;

export function Teams() {
  const { t, snapshot, live, can, actions } = useFx();
  const teams = snapshot.teams;
  return (
    <div className="fx-page">
      <div className="fx-pagehead">
        <h2>{t('teams')}</h2>
        <Oops k="spawn" />
        {can('spawn_team') && (
          <button type="button" className="fx-btn is-main" disabled={!live || actions.busy.has('spawn')} onClick={() => void actions.run('spawn', 'spawn_team', {})}>
            <Icon name="plus" />{t('startTeam')}
          </button>
        )}
      </div>
      {!teams.length && <div className="fx-blank"><h2>{t('noTeams')}</h2><p>{t('noTeamsB')}</p></div>}
      <ul className="fx-teams">
        {teams.map(x => {
          const [face, icon] = LOOK[x.state], key = `team:${x.id}`;
          return (
            <li key={x.id} data-team={x.id}>
              <span className={`is-${face}`}><span className="fx-face"><WorkerFace seed={x.id} state={face} /></span></span>
              <div><strong>{x.id}</strong>{x.about && <small>{t.l(x.about)}</small>}<Oops k={key} /></div>
              <span className={`fx-inl is-${x.state === 'gone' ? 'stuck' : 'acting'}`}>
                <Icon name={icon} size={13} />
                {x.state === 'live' ? t('leadLive') : x.state === 'held' ? t('leadHeld')
                  : x.since ? <Age since={x.since} wrap={age => t('leadGone', { t: age })} /> : t('leadGoneNow')}
              </span>
              <span className="fx-num">{x.tickets === 1 ? t('tickets1') : t('tickets', { n: x.tickets })}</span>
              {can('retire_team') && (
                <button type="button" className="fx-btn" disabled={!live || actions.busy.has(key)} onClick={() => void actions.run(key, 'retire_team', { team: x.id })}>{t('retire')}</button>
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}
