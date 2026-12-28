/* The one box a person types in: what should be built, where, and whether to ask first. */
import { useEffect, useId, useLayoutEffect, useRef, useState, type FormEvent, type KeyboardEvent } from 'react';
import { Icon } from './art';
import type { RequestAnswer } from './contract';
import { Oops, useFx } from './context';

export function RequestBar() {
  const { t, snapshot, live, can, actions } = useFx();
  const places = snapshot.places ?? [];
  const [text, setText] = useState('');
  const [open, setOpen] = useState(false);
  const [auto, setAuto] = useState(false);
  const [chosen, setChosen] = useState<string | null>(null);
  const [answer, setAnswer] = useState<(RequestAnswer & { auto: boolean }) | null>(null);
  const box = useRef<HTMLTextAreaElement>(null);
  const id = useId();

  const has = (p: string | null | undefined) => !!p && places.some(x => x.id === p);
  const place = has(chosen) ? chosen! : has(snapshot.place) ? snapshot.place! : places.length === 1 ? places[0].id : '';
  const next = text ? undefined : places.find(p => p.id === place)?.next;
  const wide = open || !!text;
  const busy = actions.busy.has('request');
  const ready = live && !busy && !!text.trim() && !!place;

  useLayoutEffect(() => {
    const el = box.current!;
    el.style.height = 'auto';
    if (wide) el.style.height = `${Math.min(el.scrollHeight + 3, 220)}px`;
  }, [text, wide]);

  /* It folds once the person is elsewhere in the unit: on click and keyup, because
     folding on the press would move the page from under the pointer. */
  useEffect(() => {
    const form = box.current!.form!, unit = form.closest('.fx');
    if (!open || !unit) return;
    const left = (e: Event) => { if (!form.contains(e.target as Node)) setOpen(false); };
    unit.addEventListener('click', left);
    unit.addEventListener('keyup', left);
    return () => { unit.removeEventListener('click', left); unit.removeEventListener('keyup', left); };
  }, [open]);

  const ask = async (shelf: boolean) => {
    if (!ready) return;
    const result = await actions.run('request', 'request', { place, text: text.trim(), auto, shelf });
    if (!result) return;
    setAnswer({ ...(result as RequestAnswer), auto });
    setText('');
    setOpen(false);
    box.current?.blur();
  };
  const submit = (e: FormEvent) => { e.preventDefault(); void ask(false); };
  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) { e.preventDefault(); void ask(false); }
    if (e.key === 'Escape') { e.stopPropagation(); setOpen(false); box.current?.blur(); }
  };

  /* past the line when it waits in it; a start that failed is only tried again */
  const startAgain = async () => {
    if (!answer) return;
    const result = await actions.run('start', 'start', { ticket: answer.ticket, auto: answer.auto, now: answer.line === 'queued' });
    if (result) setAnswer({ ...answer, line: 'started', why: undefined, ...(result as Partial<RequestAnswer>) });
  };

  return (
    <form className={`fx-ask${wide ? ' is-open' : ''}`} onSubmit={submit} onKeyDown={onKeyDown}>
      <label htmlFor={id}>{t('ask')}</label>
      <textarea ref={box} id={id} rows={1} value={text} placeholder={t('askEg')} disabled={!live}
        onFocus={() => setOpen(true)} onChange={e => { setText(e.target.value); setAnswer(null); }} />
      {wide ? (
        <div className="fx-ask-row">
          {next && (
            <button type="button" className="fx-ask-next" disabled={!live} onClick={() => { setText(next); box.current?.focus(); }}>
              {t('askNext')} <b>{next}</b>
            </button>
          )}
          {(places.length > 1 || can('add_place')) && (
            <span className="fx-ask-place">
              <label htmlFor={`${id}-p`}>{t('askWhere')}</label>
              <select id={`${id}-p`} className={text.trim() && !place ? 'is-wanted' : undefined} value={place} onChange={e => {
                if (e.target.value === '+') void actions.run('request', 'add_place', {});
                else setChosen(e.target.value);
              }}>
                {!place && <option value="">{t('askPick')}</option>}
                {places.map(p => <option key={p.id} value={p.id}>{t.l(p.name)}</option>)}
                {can('add_place') && <option value="+">{t('addPlace')}</option>}
              </select>
            </span>
          )}
          <span className="fx-ask-how" role="radiogroup" aria-label={t('askHow')}>
            {[false, true].map(v => (
              <label key={String(v)} className={auto === v ? 'is-on' : ''}>
                <input type="radio" name={`${id}-how`} checked={auto === v} onChange={() => setAuto(v)} />
                {t(v ? 'askAuto' : 'askFirst')}
              </label>
            ))}
          </span>
          <small>{t(auto ? 'askAutoWhat' : 'askFirstWhat')}</small>
          <button type="button" className="fx-btn" disabled={!ready} onClick={() => void ask(true)}>{t('askShelf')}</button>
          <button type="submit" className="fx-btn is-main" disabled={!ready}>{t(busy ? 'askBusy' : 'askGo')}</button>
        </div>
      ) : answer && (
        <p className={`fx-ask-said${answer.line || !answer.why ? '' : ' is-bad'}`} role="status">
          <Icon name={answer.line === 'started' ? 'run' : answer.line === 'queued' ? 'pause' : 'list'} />
          <span>
            {t(answer.line === 'started' ? 'askStarted' : answer.line === 'queued' ? 'askQueued' : answer.why ? 'askStuck' : 'askKept')}
            {answer.why && ` ${t.l(answer.why)}.`}
          </span>
          {answer.why && can('start') && (
            <button type="button" className="fx-link" disabled={actions.busy.has('start')} onClick={() => void startAgain()}>
              {t(answer.line === 'queued' ? 'startNow' : 'retry')}
            </button>
          )}
          {can('open_ticket') && (
            <button type="button" className="fx-link" onClick={() => void actions.run('request', 'open_ticket', { ticket: answer.ticket })}>{t('open')}</button>
          )}
        </p>
      )}
      <Oops k="request" />
      <Oops k="start" />
    </form>
  );
}
