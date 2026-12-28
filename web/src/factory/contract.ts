/* Contract v1 between the factory UI and its host. Frozen: a change that breaks
   a host needs a new CONTRACT number. */

export const CONTRACT = 1;
export const QUIET_MS = 2 * 60_000, LONG_MS = 15 * 60_000;
export type Text = string | { en: string; vi?: string };
export type Kind = 'edit' | 'run' | 'test' | 'read' | 'browse' | 'think' | 'idle';
export interface FactorySnapshot {
  contract: 1; at: string; connection: 'live' | 'lost' | 'static' | 'loading';
  factory: {
    name: Text; source: string | null; fallback?: 'last' | 'builtin';
    roles: { id: string; label: Text; edits: string[]; records?: string[]; reviews: boolean; never: Text[] }[];
    stages: { id: string; label: Text; role?: string; next: string[]; fail?: string }[];  // fail = first edge to an earlier stage
    gates: { id: string; after: string; label: Text }[];
    check: { at: string; problems: { code: string; file: string; line?: number; stage?: string; text: Text }[] };
  };
  /* `gate`: which gate it waits at; without it, the first after its stage */
  tickets: { id: string; ref?: string; title: Text; stage: string; gate?: string;
    state: 'waiting' | 'running' | 'gate' | 'stuck' | 'paused' | 'done'; since: string | null; size?: string; team?: string; pack?: number }[];
  workers: { id: string; ticket: string | null; stage: string | null; harness: string; model?: string | null; via: 'orca' | 'direct';
    role?: string; activity: { kind: Kind; at: string } | null; stuck?: { since: string | null; why?: Text } | null }[];
  needs: { id: string; kind: 'gate' | 'stuck' | 'decide' | 'check' | 'mine'; ticket: string; title: Text; why?: Text; since: string | null }[];
  flow: { shipped: Fig; lead: Fig & { untimed?: number }; repair: Fig } | null;      // lead in minutes, repair 0..1
  upkeep: { on: boolean; schedule: Text; next?: string | null; running: boolean; last?: Text | null; note?: Text } | null;
  teams: { id: string; about?: Text; state: 'live' | 'gone' | 'held'; since?: string | null; tickets: number }[];
}
export interface Fig { now: number | null; before: number | null; few: boolean }
export interface ActionInput {
  open_need: { need: string; ticket: string; kind: string }; open_ticket: { ticket: string };
  pause: { ticket: string }; resume: { ticket: string }; cancel: { ticket: string };
  upkeep_set: { on: boolean }; retire_team: { team: string };
  create_ticket: {}; upkeep_run: {}; spawn_team: {}; retry: {}; teams: {};            // `teams` is only a capability: it shows the tab
}
export type Action = keyof ActionInput;
export interface Host { snapshot: FactorySnapshot; can: readonly string[]; theme: 'light' | 'dark'; locale: 'en' | 'vi';
  tokens?: Record<string, string>; view?: 'floor' | 'list' | 'teams' | 'setup'; onView?(view: string): void;
  onAction(name: Action, input: object): Promise<unknown> }                            // reject with { message }
