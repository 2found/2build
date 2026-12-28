/* What every part of the unit reads. */
import { createContext, useCallback, useContext, useRef, useState, useSyncExternalStore } from 'react';
import type { Action, ActionInput, FactorySnapshot, Text } from './contract';
import type { Words } from './i18n';
import type { Facts, Ticket, Worker } from './state';
import { workerState } from './state';
import type { Store } from './store';

export type Target = { room: string } | { ticket: string; need?: string } | { worker: string };

export interface Actions {
  busy: ReadonlySet<string>;
  errors: Readonly<Record<string, string>>;
  /** the host's answer, or false when it refused; `key` names the control that shows why */
  run<A extends Action>(key: string, name: A, input: ActionInput[A]): Promise<false | object>;
  /** what the upkeep switch shows: the wish while it is being granted, else the fact */
  upkeepOn: boolean;
  setUpkeep(): void;
}

export interface Fx {
  store: Store;
  t: Words;
  snapshot: FactorySnapshot;
  facts: Facts;
  now: number;
  live: boolean;
  can(action: Action): boolean;
  actions: Actions;
  open(target: Target, from?: HTMLElement | null): void;
}

export const FxContext = createContext<Fx | null>(null);
export const useFx = () => useContext(FxContext)!;

/* actions the host answers with a page or a dialog of its own: nothing has been sent yet */
const SILENT: Action[] = ['open_session', 'open_ticket', 'open_need', 'create_ticket', 'spawn_team', 'retire_team', 'add_place', 'request'];

export function useActions(store: Store, t: Words, say: (text: string) => void): Actions {
  const [busy, setBusy] = useState<ReadonlySet<string>>(new Set());
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [wish, setWish] = useState<{ on: boolean; seq: number } | null>(null);
  const pending = useRef(new Set<string>());

  const run = useCallback<Actions['run']>(async (key, name, input) => {
    if (pending.current.has(key)) return false;
    pending.current.add(key);
    setBusy(new Set(pending.current));
    setErrors(({ [key]: _, ...rest }) => rest);
    try {
      const answer = await store.get().host.onAction(name, input);
      if (!SILENT.includes(name)) say(t('sent'));
      return typeof answer === 'object' && answer ? answer : {};
    } catch (e) {
      const message = (e as { message?: unknown })?.message;
      setErrors(all => ({ ...all, [key]: typeof message === 'string' && message ? message : t('failed') }));
      return false;
    } finally {
      pending.current.delete(key);
      setBusy(new Set(pending.current));
    }
  }, [store, t, say]);

  const { snapshot, seq } = store.get();
  const upkeepOn = wish && (busy.has('upkeep') || wish.seq === seq) ? wish.on : !!snapshot.upkeep?.on;
  const setUpkeep = () => {
    if (pending.current.has('upkeep')) return;
    const on = !upkeepOn;
    setWish({ on, seq });
    void run('upkeep', 'upkeep_set', { on }).then(ok => { if (!ok) setWish(null); });
  };

  return { busy, errors, run, upkeepOn, setUpkeep };
}

/** The host's reason, beside the control it refused. */
export function Oops({ k }: { k: string }) {
  const message = useFx().actions.errors[k];
  return message ? <span className="fx-oops" role="alert">{message}</span> : null;
}

/** An age that moves once a second without redrawing anything else. */
export function Age({ since, wrap }: { since: string; wrap?: (age: string) => string }) {
  const { store, t } = useFx();
  const text = useSyncExternalStore(store.onTick, () => {
    const age = t.dur(store.now() - Date.parse(since));
    return wrap ? wrap(age) : age;
  });
  return <>{text}</>;
}

/** The parts that are known, on one line. */
export const joined = (...parts: (string | false | null | undefined)[]) => parts.filter(Boolean).join(' · ');

/** What a session is called: its own title, else its ticket's, else what it is of and runs on. */
export const workerName = (w: Worker, ticket: { title: Text } | undefined, t: Words) =>
  w.title ? t.l(w.title) : ticket ? t.l(ticket.title) : joined(w.group ?? t('noTicket'), w.harness);

/** "Queued", with why, for a ticket that waits for an agent to take it; else ''. */
export const queuedWords = (k: Ticket, t: Words) =>
  k.state === 'waiting' && k.queued !== undefined ? joined(t('queued'), k.queued && t.l(k.queued)) : '';

/* ── words for a worker, shared by the floor, the lists and the panel ── */
export function workerWords(w: Worker, now: number, t: Words) {
  const state = workerState(w, now);
  const key = state === 'acting' ? w.activity!.kind : state === 'unknown' ? 'none' : state;
  return {
    state,
    long: t(`a_${key}` as 'a_edit'),
    short: t(`s_${key}` as 's_edit'),
    icon: state === 'acting' ? w.activity!.kind : state,
    since: w.stuck ? w.stuck.since : w.activity?.at ?? null,
  };
}
