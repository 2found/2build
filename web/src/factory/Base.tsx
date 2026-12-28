/* The ground floor: upkeep, seven days of flow, and the way to the setup. */
import { useId } from 'react';
import { Icon } from './art';
import { Oops, useFx } from './context';
import { Robot } from './Robot';

function Figure({ label, value, was, few }: { label: string; value: string; was: string | null; few: boolean }) {
  const { t } = useFx();
  return (
    <div className={`fx-stat${few ? ' is-few' : ''}`}>
      <span>{label}</span>
      {/* a flap display: one tile to a character, read aloud as one word */}
      <strong aria-hidden="true">{[...value].map((ch, i) => (ch === ' ' ? <i key={i} className="sp" /> : <i key={i}>{ch}</i>))}</strong>
      <em className="fx-vh">{value}</em>
      <small>{few ? t('few') : was === null ? '' : t('was', { v: was })}</small>
    </div>
  );
}

export function Base() {
  const { t, snapshot, live, can, actions, store } = useFx();
  const warnId = useId(); // the unit can be mounted twice on one page
  const { flow, upkeep } = snapshot, problems = snapshot.factory.check.problems.length;
  const count = (x: number | null | undefined) => (x == null ? '–' : String(x));
  /* a figure the history cannot give is left out: never a zero, never "was –" */
  const before = (x: number | null | undefined, say: (x: number) => string) => (x == null ? null : say(x));
  const took = (x: number | null | undefined) => {
    if (x == null) return '–';
    if (x < 60) return t('u_m', { n: Math.round(x) });
    const hours = (x / 60).toFixed(x < 600 ? 1 : 0).replace(/\.0$/, '');
    return t('u_h', { n: t.lang === 'vi' ? hours.replace('.', ',') : hours });
  };
  const share = (x: number | null | undefined) => (x == null ? '–' : `${Math.round(x * 100)}%`);
  /* turning it on lets an agent work unasked: say so while it is still off */
  const warn = !!upkeep && !upkeep.on && !upkeep.running && can('upkeep_set');
  const sentence = warn ? t('upWarn', { d: t.l(upkeep.schedule) }) : '';

  return <>
    {upkeep && (
      <section className={`fx-cell fx-up${upkeep.running && live ? ' is-lit' : ''}${warn ? ' is-warn' : ''}`}>
        <div className="fx-up-bot"><Robot role="upkeep" state={upkeep.running && live ? 'acting' : 'quiet'} kind={upkeep.running ? 'edit' : undefined} /></div>
        <div className="fx-cell-t">
          <h3>
            {t('upkeep')}
            {can('upkeep_set') && (
              <button type="button" className="fx-switch" role="switch" aria-checked={actions.upkeepOn} aria-label={t('upkeep')} aria-describedby={warn && !actions.errors.upkeep ? warnId : undefined}
                disabled={!live || actions.busy.has('upkeep')} onClick={actions.setUpkeep}><i /></button>
            )}
          </h3>
          {/* the sentence takes the line's place: the switch already reads "off" */}
          {!warn && <p>{upkeep.running ? t('upRunning') : upkeep.on ? t('upOn', { d: t.l(upkeep.schedule) }) : t('upOff')}</p>}
          {actions.errors.upkeep
            ? <Oops k="upkeep" />
            : warn ? <small className="fx-warn" id={warnId}>{sentence}</small>
            : <small title={upkeep.last ? t.l(upkeep.last) : undefined}>{upkeep.last ? t('upLast', { d: t.l(upkeep.last) }) : t('upNever')}</small>}
        </div>
      </section>
    )}
    <section className="fx-cell fx-flow">
      <h3>{t('flow')}</h3>
      <div className="fx-stats">
        <Figure label={t('shipped')} value={count(flow?.shipped.now)} was={before(flow?.shipped.before, count)} few={!!flow?.shipped.few} />
        {(!flow || flow.lead) && <Figure label={t('lead2')} value={took(flow?.lead?.now)} was={before(flow?.lead?.before, took)} few={!!flow?.lead?.few} />}
        {(!flow || flow.repair) && <Figure label={t('repair')} value={share(flow?.repair?.now)} was={before(flow?.repair?.before, share)} few={!!flow?.repair?.few} />}
      </div>
    </section>
    <button type="button" className={`fx-cell fx-bp${problems ? ' is-bad' : ''}`} onClick={() => store.choose('setup')}>
      <h3>{t('blueprint')}</h3>
      <p>{t('bpSum', { s: snapshot.factory.stages.length, g: snapshot.factory.gates.length })}</p>
      <small><Icon name={problems ? 'stuck' : 'ok'} size={14} />{problems ? (problems === 1 ? t('bad1') : t('bad', { n: problems })) : t('ok')}</small>
    </button>
  </>;
}
