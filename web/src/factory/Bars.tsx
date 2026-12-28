/* One line under the tabs for each thing that changes how to read the floor. */
import { Icon } from './art';
import { Oops, useFx } from './context';
import type { View } from './store';

export function Bars({ view }: { view: View }) {
  const { t, snapshot, facts, can, actions, store, open } = useFx();
  const problems = snapshot.factory.check.problems.length, { stray } = facts, fallback = snapshot.factory.fallback;
  return <>
    {snapshot.connection === 'lost' && (
      <div className="fx-bar is-lost" role="alert">
        <Icon name="off" />
        <span>{t('lostBar', { t: t.clock(snapshot.at) })} <Oops k="retry" /></span>
        {can('retry') && <button type="button" disabled={actions.busy.has('retry')} onClick={() => void actions.run('retry', 'retry', {})}>{t('retry')}</button>}
      </div>
    )}
    {snapshot.connection === 'static' && <div className="fx-bar"><Icon name="pause" /><span>{t('staticBar', { t: t.clock(snapshot.at) })}</span></div>}
    {problems > 0 && view !== 'setup' && (
      <div className="fx-bar is-warn">
        <Icon name="setup" />
        <span>
          {problems === 1 ? t('hasBad1') : t('hasBad', { n: problems })}
          {fallback && ` ${t(fallback === 'last' ? 'showsLast' : 'showsBuiltin')}`}
        </span>
        <button type="button" onClick={() => store.choose('setup')}>{t('seeSetup')}</button>
      </div>
    )}
    {stray.length > 0 && (
      <div className="fx-bar is-warn">
        <Icon name="stuck" />
        <span>{stray.length === 1 ? t('stray1') : t('stray', { n: stray.length })}</span>
        <button type="button" onClick={e => open({ ticket: stray[0].id }, e.currentTarget)}>{t('b_mine')}</button>
      </div>
    )}
  </>;
}
