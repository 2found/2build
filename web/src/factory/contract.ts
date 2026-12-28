/* Contract v1 between the factory UI and its host. Frozen: a change that breaks
   a host needs a new CONTRACT number. */

export const CONTRACT = 1;
export const QUIET_MS = 2 * 60_000, LONG_MS = 15 * 60_000;
/** What has waited this long folds under one row and is not counted: it is not what just happened. */
export const OLD_MS = 14 * 86_400_000;
export type Text = string | { en: string; vi?: string };
export type Kind = 'edit' | 'run' | 'test' | 'read' | 'browse' | 'think' | 'idle';
export interface FactorySnapshot {
  contract: 1; at: string; connection: 'live' | 'lost' | 'static' | 'loading';
  /* where a request can go (`next`: the next item of that product's own list, as a request), and where it goes unless the person says otherwise */
  places?: { id: string; name: Text; next?: string }[]; place?: string;
  factory: {
    name: Text; source: string | null; fallback?: 'last' | 'builtin';
    roles: { id: string; label: Text; edits: string[]; records?: string[]; reviews: boolean; never: Text[] }[];
    stages: { id: string; label: Text; role?: string; next: string[]; fail?: string }[];  // fail = first edge to an earlier stage
    gates: { id: string; after: string; label: Text }[];
    check: { at: string; problems: { code: string; file: string; line?: number; stage?: string; text: Text }[] };
  };
  /* `gate`: which gate it waits at; without it, the first after its stage.
     `group`, on tickets, workers and needs: what it is of (a project's name), when the floor holds more than one.
     `queued`: waiting for an agent to take it, and why when the host knows ('' when not).
     `offers`: what the person can do with it now: have an agent start it, or take the finished work. */
  tickets: { id: string; ref?: string; title: Text; stage: string; gate?: string;
    state: 'waiting' | 'running' | 'gate' | 'stuck' | 'paused' | 'done'; since: string | null; size?: string; team?: string; pack?: number; group?: string; queued?: Text; offers?: ('start' | 'take')[] }[];
  workers: { id: string; ticket: string | null; stage: string | null; harness: string; model?: string | null; via: 'orca' | 'direct';
    role?: string; group?: string; title?: Text; reachable?: boolean; activity: { kind: Kind; at: string } | null; stuck?: { since: string | null; why?: Text } | null }[];
  /* `ask` is a session's question: it names the `worker`, and a `ticket` only if that has one */
  needs: { id: string; kind: 'gate' | 'ask' | 'take' | 'stuck' | 'decide' | 'check' | 'mine'; ticket?: string; worker?: string; group?: string; title: Text; why?: Text; since: string | null }[];
  flow: { shipped: Fig; lead: (Fig & { untimed?: number }) | null; repair: Fig | null } | null;      // lead in minutes, repair 0..1; a null figure is not drawn
  upkeep: { on: boolean; schedule: Text; next?: string | null; running: boolean; last?: Text | null; note?: Text } | null;
  teams: { id: string; about?: Text; state: 'live' | 'gone' | 'held'; since?: string | null; tickets: number }[];
}
export interface Fig { now: number | null; before: number | null; few: boolean }
export interface ActionInput {
  open_need: { need: string; ticket?: string; kind: string }; open_ticket: { ticket: string };
  pause: { ticket: string }; resume: { ticket: string }; cancel: { ticket: string };
  upkeep_set: { on: boolean }; retire_team: { team: string }; open_session: { worker: string };
  request: { place: string; text: string; auto: boolean; shelf: boolean };              // resolve with a RequestAnswer
  start: { ticket: string; auto?: boolean; now?: boolean }; take: { ticket: string; release: boolean }; add_place: {};
  create_ticket: {}; upkeep_run: {}; spawn_team: {}; retry: {}; teams: {};            // `teams` is only a capability: it shows the tab
}
/* `line`: an agent has it, it waits its turn, or neither; `why` it waits or has none */
export interface RequestAnswer { ticket: string; line: 'started' | 'queued' | ''; why?: Text }
export type Action = keyof ActionInput;
export interface Host { snapshot: FactorySnapshot; can: readonly string[]; theme: 'light' | 'dark'; locale: 'en' | 'vi';
  tokens?: Record<string, string>; view?: 'floor' | 'list' | 'teams' | 'setup'; onView?(view: string): void;
  onAction(name: Action, input: object): Promise<unknown> }                            // reject with { message }
