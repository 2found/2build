/* One room, one ticket, or one session without a ticket. */
import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Icon } from './art';
import { Age, joined, Oops, queuedWords, useFx, workerName, workerWords, type Target } from './context';
import { Doing } from './Crew';
import { StateTag, WorkerLine } from './ListView';
import { Robot } from './Robot';
import { byTicketState, type Need, type Ticket, type Worker } from './state';

interface Shown { title: string; sub: ReactNode; body: ReactNode; foot?: ReactNode }

export function SidePanel({ target, close }: { target: Target; close: () => void }) {
  const fx = useFx();
  const { t, facts, snapshot } = fx;
  const x = useRef<HTMLButtonElement>(null);
  useEffect(() => { x.current?.focus({ preventScroll: true }); }, []);

  let shown: Shown | null = null;
  if ('room' in target) shown = roomView(target.room, fx);
  else if ('worker' in target) {
    const w = snapshot.workers.find(w => w.id === target.worker);
    if (w) {
      const title = workerName(w, w.ticket === null ? undefined : facts.ticket.get(w.ticket), t);
      const of = joined(w.group, w.harness);
      const need = snapshot.needs.find(n => n.worker === w.id);
      shown = {
        title, sub: of === title ? null : of,
        body: <>{need && <NeedBox need={need} />}<WorkerBox w={w} /><dl><Session w={w} /></dl></>,
        foot: fx.can('open_session') && w.reachable ? <footer><Oops k={`session:${w.id}`} /><ShowInOrca w={w} main /></footer> : undefined,
      };
    }
  } else {
    const ticket = facts.ticket.get(target.ticket);
    const need = snapshot.needs.find(n => (target.need ? n.id === target.need : n.ticket === target.ticket));
    if (ticket) shown = { title: t.l(ticket.title), sub: <code>{joined(ticket.group, ticket.ref ?? ticket.id)}</code>, body: <TicketBody ticket={ticket} need={need} />, foot: <TicketActions ticket={ticket} need={need} /> };
    else if (need) shown = { title: t.l(need.title), sub: null, body: <NeedBox need={need} /> };
  }

  /* what was open is gone from the factory */
  useEffect(() => { if (!shown) close(); });
  if (!shown) return null;

  return (
    <div className="fx-panel" role="dialog" aria-modal="true" aria-label={shown.title}>
      <header>
        <div><h2>{shown.title}</h2>{shown.sub && <small>{shown.sub}</small>}</div>
        <button ref={x} type="button" className="fx-x" aria-label={t('close')} onClick={close}><Icon name="close" /></button>
      </header>
      <div className="fx-pbody">{shown.body}</div>
      {shown.foot}
    </div>
  );
}

function roomView(id: string, { t, facts, snapshot, open }: ReturnType<typeof useFx>): Shown | null {
  const stage = snapshot.factory.stages.find(s => s.id === id), f = facts.rooms.get(id);
  if (!stage || !f) return null;
  const tickets = [...f.tickets].sort(byTicketState);
  return {
    title: t.l(stage.label),
    sub: [t('here', { n: f.tickets.length }), f.workers.length ? t('workers', { n: f.workers.length }) : ''].filter(Boolean).join(' · '),
    body: <>
      <ul className="fx-plist">
        {tickets.slice(0, 40).map(k => {
          const w = facts.workerOf.get(k.id);
          return (
            <li key={k.id}>
              <button type="button" data-ticket={k.id} title={joined(k.group, t.l(k.title), queuedWords(k, t))} onClick={() => open({ ticket: k.id })}>
                <strong>{t.l(k.title)}</strong>
                <small>{k.group && <span>{k.group}</span>}{w ? <WorkerLine w={w} /> : <><StateTag ticket={k} />{k.since && <span><Age since={k.since} /></span>}</>}</small>
              </button>
            </li>
          );
        })}
        {!tickets.length && <li className="fx-dim">{t('roomEmpty')}</li>}
      </ul>
      {tickets.length > 40 && <p className="fx-dim">{t('upTo', { a: 40, b: tickets.length })}</p>}
    </>,
  };
}

function NeedBox({ need }: { need: Need }) {
  const { t } = useFx();
  return (
    <div className={`fx-pneed is-${need.kind}`}>
      <Icon name={need.kind} size={18} />
      <div><strong>{t(`k_${need.kind}`)}</strong>{need.why && <small>{t.l(need.why)}</small>}</div>
    </div>
  );
}

function WorkerBox({ w, role }: { w: Worker; role?: string }) {
  const { t, now } = useFx();
  const words = workerWords(w, now, t);
  return (
    <div className={`fx-pw is-${words.state}`}>
      <span><Robot role={w.role ?? role} state={words.state} kind={w.activity?.kind} /></span>
      <div>
        <strong>{words.state === 'stuck' && w.activity ? t(`a_${w.activity.kind}` as 'a_edit') : words.long}</strong>
        <small>{w.activity ? <>{t('lastSeen')}: <Age since={w.activity.at} wrap={age => t('ago', { t: age })} /></> : t('unknownWhy')}</small>
      </div>
    </div>
  );
}

/** Brings the session's terminal to the front, where the host can. */
function ShowInOrca({ w, main }: { w: Worker; main?: boolean }) {
  const { t, can, actions } = useFx();
  const key = `session:${w.id}`;
  if (!w.reachable || !can('open_session')) return null;
  return (
    <button type="button" className={`fx-btn${main ? ' is-main' : ''}`} disabled={actions.busy.has(key)}
      onClick={() => void actions.run(key, 'open_session', { worker: w.id })}>
      {t('showOrca')}
    </button>
  );
}

function Row({ name, children }: { name: string; children: ReactNode }) {
  return <div><dt>{name}</dt><dd>{children}</dd></div>;
}

function Session({ w }: { w: Worker }) {
  const { t } = useFx();
  return <>
    <Row name={t('worker')}>{w.harness}{w.model && ` · ${w.model}`}</Row>
    <Row name={t('runs')}>{t(w.via === 'orca' ? 'orca' : 'directRun')}</Row>
    <Row name={t('session')}><code>{w.id}</code></Row>
    <Row name={t('activity')}><Doing w={w} /></Row>
  </>;
}

function TicketBody({ ticket, need }: { ticket: Ticket; need?: Need }) {
  const { t, facts, snapshot } = useFx();
  const w = facts.workerOf.get(ticket.id);
  const stages = snapshot.factory.stages, at = stages.findIndex(s => s.id === ticket.stage);
  return <>
    {need && <NeedBox need={need} />}
    {/* a stuck Team worker is the lead's to try first: no need yet, the reason still shows */}
    {need?.kind !== 'stuck' && w?.stuck?.why && (
      <div className="fx-pneed is-stuck"><Icon name="stuck" size={18} /><div><strong>{t('k_stuck')}</strong><small>{t.l(w.stuck.why)}</small></div></div>
    )}
    {w && <WorkerBox w={w} role={stages[at]?.role} />}
    <h3>{t('path')}</h3>
    <ol className="fx-way">
      {stages.map((s, i) => (
        <li key={s.id} className={i < at || ticket.state === 'done' ? 'is-past' : i === at ? 'is-here' : ''} aria-current={i === at ? 'step' : undefined}>
          <i /><span>{t.l(s.label)}</span>
        </li>
      ))}
    </ol>
    {at < 0 && <p className="fx-dim">{t('oldStage', { s: ticket.stage })}</p>}
    <dl>
      <Row name={t('state')}><StateTag ticket={ticket} /></Row>
      <Row name={t('worker')}>{w ? <>{w.harness}{w.model && ` · ${w.model}`}</> : t('noSession')}</Row>
      {w && <Row name={t('runs')}>{t(w.via === 'orca' ? 'orca' : 'directRun')}</Row>}
      {w && <Row name={t('session')}><code>{w.id}</code></Row>}
      {ticket.team && <Row name={t('team')}><code>{ticket.team}</code></Row>}
      <Row name={t('size')}>{ticket.size ?? '–'}</Row>
    </dl>
  </>;
}

function TicketActions({ ticket, need }: { ticket: Ticket; need?: Need }) {
  const { t, can, live, snapshot, actions } = useFx();
  const [sure, setSure] = useState(false);
  const [taking, setTaking] = useState(false);
  const keep = useRef<HTMLButtonElement>(null);
  useEffect(() => { if (sure) keep.current?.focus(); }, [sure]);

  const key = `ticket:${ticket.id}`, busy = actions.busy.has(key);
  const off = { disabled: !live || busy, title: live ? undefined : t(snapshot.connection === 'lost' ? 'lost' : 'stat') };
  const input = { ticket: ticket.id };
  const done = ticket.state === 'done', paused = ticket.state === 'paused';
  /* the session on this ticket that can be shown: the one asking, when one is */
  const session = snapshot.workers.find(w => w.id === need?.worker && w.reachable)
    ?? snapshot.workers.find(w => w.ticket === ticket.id && w.reachable);
  const asks = need?.kind === 'ask' && !!session && can('open_session');
  const toNeed = need && need.kind !== 'ask' && can('open_need'), toTicket = can('open_ticket');

  if (taking) {
    const take = (release: boolean) => { setTaking(false); void actions.run(key, 'take', { ...input, release }); };
    return (
      <footer>
        <p>{t('takeSure')}</p>
        <button type="button" className="fx-btn" onClick={() => setTaking(false)}>{t('back')}</button>
        <button type="button" className="fx-btn" {...off} onClick={() => take(true)}>{t('takeRelease')}</button>
        <button type="button" className="fx-btn is-main" {...off} onClick={() => take(false)}>{t('take')}</button>
      </footer>
    );
  }
  if (sure) {
    return (
      <footer>
        <p>{t('sure')}</p>
        <button ref={keep} type="button" className="fx-btn" onClick={() => setSure(false)}>{t('keep')}</button>
        <button type="button" className="fx-btn is-red" {...off} onClick={() => { setSure(false); void actions.run(key, 'cancel', input); }}>{t('cancel')}</button>
      </footer>
    );
  }
  return (
    <footer>
      <Oops k={key} />
      {need && <Oops k={`need:${need.id}`} />}
      {session && <Oops k={`session:${session.id}`} />}
      {!done && paused && can('resume') && <button type="button" className="fx-btn" {...off} onClick={() => void actions.run(key, 'resume', input)}>{t('resume')}</button>}
      {!done && !paused && can('pause') && <button type="button" className="fx-btn" {...off} onClick={() => void actions.run(key, 'pause', input)}>{t('pause')}</button>}
      {!done && can('cancel') && <button type="button" className="fx-btn" {...off} onClick={() => setSure(true)}>{t('cancel')}</button>}
      {session && <ShowInOrca w={session} main={asks} />}
      {can('start') && ticket.offers?.includes('start') && (
        <button type="button" className="fx-btn" {...off} onClick={() => void actions.run(key, 'start', { ...input, now: ticket.queued !== undefined })}>
          {t(ticket.queued !== undefined ? 'startNow' : 'start')}
        </button>
      )}
      {can('take') && ticket.offers?.includes('take') && <button type="button" className="fx-btn" {...off} onClick={() => setTaking(true)}>{t('takeIt')}</button>}
      {(toNeed || toTicket) && (
        <button type="button" className={`fx-btn${asks ? '' : ' is-main'}`}
          onClick={() => void (toNeed
            ? actions.run(`need:${need.id}`, 'open_need', { need: need.id, ticket: need.ticket, kind: need.kind })
            : actions.run(key, 'open_ticket', input))}>
          {need && need.kind !== 'stuck' && need.kind !== 'ask' ? t(`b_${need.kind}`) : t('open')}
        </button>
      )}
    </footer>
  );
}
