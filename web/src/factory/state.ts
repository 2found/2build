/* Facts derived from a snapshot: worked out once, read by every part. Pure. */
import { LONG_MS, QUIET_MS, type FactorySnapshot } from './contract';

export type Stage = FactorySnapshot['factory']['stages'][number];
export type Gate = FactorySnapshot['factory']['gates'][number];
export type Ticket = FactorySnapshot['tickets'][number];
export type Worker = FactorySnapshot['workers'][number];
export type Need = FactorySnapshot['needs'][number];
export type WState = 'acting' | 'quiet' | 'unknown' | 'stuck';
export type Lamp = 'lit' | 'dim' | 'off';

const KNOWN = ['edit', 'run', 'test', 'read', 'browse', 'think', 'idle'];

/** The time the page speaks of. A frozen page keeps the ages of its last read: time only runs while live. */
export function nowAt(snap: FactorySnapshot, receivedAt: number, clock: number): number {
  return Date.parse(snap.at) + (snap.connection === 'live' ? Math.max(0, clock - receivedAt) : 0);
}

export const ageMs = (iso: string, now: number): number => Math.max(0, now - Date.parse(iso));

export function workerState(w: Worker, now: number): WState {
  if (w.stuck) return 'stuck';
  const a = w.activity;
  /* a kind this view does not know is unknown, never working */
  if (!a || !KNOWN.includes(a.kind)) return 'unknown';
  if (a.kind === 'idle') return 'quiet';
  return ageMs(a.at, now) <= (a.kind === 'run' || a.kind === 'test' ? LONG_MS : QUIET_MS) ? 'acting' : 'quiet';
}

/** A room is lit when somebody acts, dim when only quiet or stuck, off otherwise. A frozen page never lights. */
export function lamp(states: WState[], live: boolean): Lamp {
  if (live && states.includes('acting')) return 'lit';
  return states.some(s => s !== 'unknown') ? 'dim' : 'off';
}

export const WORKER_ORDER: Record<WState, number> = { stuck: 0, acting: 1, quiet: 2, unknown: 3 };
export const TICKET_ORDER: Record<Ticket['state'], number> = { stuck: 0, gate: 1, running: 2, waiting: 3, paused: 4, done: 5 };

export const byTicketState = (a: Ticket, b: Ticket) => TICKET_ORDER[a.state] - TICKET_ORDER[b.state];

export interface RoomFacts { tickets: Ticket[]; workers: Worker[] }
export interface Facts {
  rooms: Map<string, RoomFacts>;
  /** tickets on a stage the factory no longer has */
  stray: Ticket[];
  ticket: Map<string, Ticket>;
  /** the first worker on each ticket */
  workerOf: Map<string, Worker>;
}

export function facts(snap: FactorySnapshot): Facts {
  const rooms = new Map<string, RoomFacts>(snap.factory.stages.map(s => [s.id, { tickets: [], workers: [] }]));
  const stray: Ticket[] = [], ticket = new Map<string, Ticket>(), workerOf = new Map<string, Worker>();
  for (const k of snap.tickets) {
    ticket.set(k.id, k);
    const room = rooms.get(k.stage);
    if (room) room.tickets.push(k); else stray.push(k);
  }
  for (const w of snap.workers) {
    if (w.ticket === null) continue;                       // a session without a ticket is listed, never put in a room
    if (!workerOf.has(w.ticket)) workerOf.set(w.ticket, w);
    if (w.stage !== null) rooms.get(w.stage)?.workers.push(w);
  }
  /* by id, so a worker keeps its place from one read to the next */
  for (const room of rooms.values()) room.workers.sort((a, b) => a.id.localeCompare(b.id));
  return { rooms, stray, ticket, workerOf };
}

/** Changes when any worker changes state, so the floor is redrawn only then. */
export const signature = (snap: FactorySnapshot, now: number): string => snap.workers.map(w => workerState(w, now)).join();
