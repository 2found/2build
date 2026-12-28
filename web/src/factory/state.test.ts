import { describe, expect, it } from 'vitest';
import { LONG_MS, QUIET_MS, type Kind } from './contract';
import { fixture } from './fixtures';
import { facts, lamp, nowAt, workerState, type Worker } from './state';

const NOW = Date.parse('2026-01-05T12:00:00Z');
const worker = (kind: Kind | null, age = 0, stuck = false): Worker => ({
  id: 'w', ticket: 't', stage: 'build', harness: 'h', via: 'direct',
  activity: kind && { kind, at: new Date(NOW - age).toISOString() }, stuck: stuck ? { since: null } : null,
});

describe('workerState', () => {
  it.each<[Kind, number, string]>([
    ['edit', QUIET_MS, 'acting'], ['edit', QUIET_MS + 1, 'quiet'],
    ['think', QUIET_MS + 1, 'quiet'],
    ['run', QUIET_MS + 1, 'acting'], ['run', LONG_MS, 'acting'], ['run', LONG_MS + 1, 'quiet'],
    ['test', LONG_MS, 'acting'], ['test', LONG_MS + 1, 'quiet'],
    ['idle', 0, 'quiet'],
  ])('%s at %i ms is %s', (kind, age, state) => {
    expect(workerState(worker(kind, age), NOW)).toBe(state);
  });

  it('never calls an unknown worker working', () => {
    expect(workerState(worker(null), NOW)).toBe('unknown');
    expect(workerState(worker('dance' as Kind), NOW)).toBe('unknown');
  });

  it('puts stuck before any activity', () => {
    expect(workerState(worker('edit', 0, true), NOW)).toBe('stuck');
  });
});

describe('lamp', () => {
  it('lights only for somebody acting, on a live page', () => {
    expect(lamp(['quiet', 'acting'], true)).toBe('lit');
    expect(lamp(['quiet', 'acting'], false)).toBe('dim');
    expect(lamp(['stuck'], true)).toBe('dim');
    expect(lamp(['unknown'], true)).toBe('off');
    expect(lamp(['unknown'], false)).toBe('off');
    expect(lamp([], true)).toBe('off');
  });
});

describe('nowAt', () => {
  it('runs only while live', () => {
    const live = fixture('busy', NOW), lost = { ...live, connection: 'lost' as const };
    expect(nowAt(live, 1000, 6000)).toBe(NOW + 5000);
    expect(nowAt(lost, 1000, 6000)).toBe(NOW);
  });
});

describe('facts', () => {
  it('sets aside tickets on a removed stage and sessions without a ticket', () => {
    const snap = fixture('custom', NOW);
    snap.workers.push({ ...worker('edit'), id: 'loose', ticket: null });
    const f = facts(snap);
    expect(f.stray.map(k => k.id)).toEqual(['lc-151']);
    expect([...f.rooms.values()].flatMap(r => r.workers).map(w => w.id)).not.toContain('loose');
  });
});
