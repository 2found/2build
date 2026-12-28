/// <reference types="vite/client" />
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { PlanRow, ProjectBlock, Snapshot, TicketSummary, WorkerRow } from './data';
import { normalizeSnapshot } from './data';
import * as api from './api';
import { BUILTIN } from './builtinFactory';
import { makeHost, toContract, type Shell } from './factory';

vi.mock('./api', () => ({ controlTicket: vi.fn(), setUpkeep: vi.fn(), runUpkeep: vi.fn() }));

// @ts-expect-error the web package has no Node types
const { readFileSync, readdirSync } = await import('node:fs');

const NOW = Date.parse('2026-12-28T12:00:00Z');
const ago = (minutes: number) => new Date(NOW - minutes * 60_000).toISOString();

function ticket(id: string, over: Partial<TicketSummary> = {}): TicketSummary {
  return {
    id, title: `Title of ${id}`, status: 'in_progress', phase: null, branch: null, parent: null, size: 'S',
    updated_at: ago(30), created_at: ago(900), assignee: null, control: null, approval: null, children: null, run: null,
    floor: { stage: 'build', state: 'running', since: ago(30) }, ...over,
  };
}

function plan(id: string, over: Partial<PlanRow> = {}): PlanRow {
  return {
    id, title: `Title of ${id}`, kind: 'work', status: 'in_progress', product: '', role: 'swe', person: '', assignee: '',
    labels: [], parent: '', children: [], milestone: '', phase: '', start: '', due: '', done_at: '', control: '',
    blocked_by: [], ready: false, check_due: '', check_overdue: false, loop: null, updated_at: '', ...over,
  };
}

const worker = (id: string, ticketId: string | null, over: Partial<WorkerRow> = {}): WorkerRow => ({
  id, project: 'clinic', ticket: ticketId, stage: ticketId ? 'build' : null, harness: 'claude', model: 'opus', via: 'direct',
  activity: { kind: 'edit', at: ago(0.2) }, stuck: null, seen_at: ago(0.2), ...over,
});

const line = (stages: [string, string[]?][], source: string | null = null) => ({
  ...BUILTIN, source, name: 'clinic', check: { at: ago(1), problems: [] },
  stages: stages.map(([id, next = []]) => ({ id, label: id, next })),
});

const block = (tickets: TicketSummary[], over: Partial<ProjectBlock> = {}): ProjectBlock => ({
  tickets, ticketDetail: {}, timeline: [], analytics: { rows: [], per_skill: [], per_day: [], outcome: [] },
  factory: { ...BUILTIN, name: 'clinic', check: { at: ago(1), problems: [] } }, flow: null, upkeep: null, ...over,
});

const snapshot = (projects: Record<string, ProjectBlock>, over: Partial<Snapshot> = {}): Snapshot => normalizeSnapshot({
  meta: { schema_version: 2, generated_at: ago(0), babysit_version: '1', active_project: null, truncations: [] },
  projects, decisions: [], skillEvents: [], journalTail: [], sessions: { count: 0 }, foremen: [], ...over,
});

const lead = (id: string, heartbeat: string) => ({
  id, owner: '', project_dir: '/repo', workspace_dir: '', workspace_ref: '', workspace_title: '', session: '',
  status: 'working', heartbeat, unreachable: '', assigned: 1,
});

const read = (s: Snapshot, project = 'clinic') => toContract(s, project, { connection: 'live', now: NOW });

describe('toContract', () => {
  it('shows a direct session on its ticket, and a loose one with no ticket', () => {
    const c = read(snapshot({ clinic: block([ticket('a-1')]) }, { workers: [worker('cc-1', 'a-1'), worker('cx-2', null, { harness: 'unknown', project: '', activity: null })] }));
    expect(c.tickets).toEqual([expect.objectContaining({ id: 'clinic/a-1', ref: 'a-1', stage: 'build', state: 'running', size: 'S' })]);
    expect(c.workers[0]).toMatchObject({ id: 'cc-1', ticket: 'clinic/a-1', stage: 'build', harness: 'Claude Code', via: 'direct' });
    expect(c.workers[1]).toMatchObject({ ticket: null, stage: null, harness: '–', activity: null });
    expect(c.at).toBe(ago(0));
  });

  it('leaves a ticket without floor off the floor', () => {
    expect(read(snapshot({ clinic: block([ticket('a-1', { floor: undefined })]) })).tickets).toEqual([]);
  });

  it('names the team, the phase and its lead', () => {
    const phase = ticket('p-2', { title: 'Phase 2: booking', assignee: 'fm-1', planning: plan('p-2', { kind: 'phase' }) });
    const s = snapshot({ clinic: block([phase]) }, { foremen: [lead('fm-1', ago(2))], workers: [worker('d-1', 'p-2', { via: 'orca' })] });
    const c = read(s);
    expect(c.tickets[0]).toMatchObject({ team: 'fm-1', pack: 2 });
    expect(c.workers[0].via).toBe('orca');
    expect(c.teams).toEqual([{ id: 'fm-1', about: '/repo', state: 'live', since: null, tickets: 1 }]);
    expect(read(snapshot({ clinic: block([]) }, { foremen: [lead('fm-1', ago(60))] })).teams[0]).toMatchObject({ state: 'gone', since: ago(60) });
  });

  it('gives a stuck Team worker to its lead first, to the person when the lead is gone or the ticket blocked', () => {
    const stuck = (over: Partial<TicketSummary> = {}) => ticket('a-1', { parent: 'p-1', floor: { stage: 'build', state: 'stuck', since: ago(40), why: 'No report after 3 nudges' }, ...over });
    const parent = ticket('p-1', { assignee: 'fm-1', floor: undefined });
    const workers = [worker('d-1', 'a-1', { via: 'orca', stuck: { since: ago(40), why: 'No report after 3 nudges' } })];
    const needs = (t: TicketSummary, heartbeat: string) =>
      read(snapshot({ clinic: block([parent, t]) }, { workers, foremen: [lead('fm-1', heartbeat)] })).needs;

    expect(needs(stuck(), ago(2))).toEqual([]);
    expect(needs(stuck(), ago(60))).toEqual([expect.objectContaining({ kind: 'stuck', ticket: 'clinic/a-1', why: 'No report after 3 nudges', since: ago(40) })]);
    expect(needs(stuck({ status: 'blocked' }), ago(2))).toHaveLength(1);
  });

  it('asks about a stuck direct session at once, and about a blocked ticket off the floor, once each', () => {
    const t = ticket('a-1', { status: 'blocked', planning: plan('a-1', { status: 'blocked' }), floor: { stage: 'build', state: 'stuck', since: ago(5), why: 'needs a key' } });
    const parent = ticket('p-1', { status: 'blocked', planning: plan('p-1', { status: 'blocked' }), floor: undefined });
    const needs = read(snapshot({ clinic: block([t, parent]) })).needs;
    /* oldest first: the parent has no stuck time of its own, so none is shown */
    expect(needs.map(n => n.id)).toEqual(['stuck:clinic/p-1', 'stuck:clinic/a-1']);
    expect(needs[0].since).toBeNull();
    expect(needs[1].why).toBe('needs a key');
  });

  it('orders needs gate, stuck, decide, check, mine, oldest first', () => {
    const rows = [
      ticket('m', { planning: plan('m', { role: 'human', ready: true }) }),
      ticket('c', { planning: plan('c', { check_overdue: true, check_due: '2026-12-20', loop: { target_outcome: 'fewer calls', decision: { value: 'go', at: null, by: '', note: null } } }) }),
      ticket('d', { planning: plan('d', { loop: { target_outcome: 'more bookings' } }) }),
      ticket('g-new', { approval: { state: 'pending', kind: 'plan', note: '', requested_by: '', at: ago(1) } }),
      ticket('g-old', { approval: { state: 'pending', kind: 'release', note: '', requested_by: '', at: ago(90) } }),
      ticket('s', { floor: { stage: 'qa', state: 'stuck', since: ago(3), why: 'x' } }),
    ];
    const needs = read(snapshot({ clinic: block(rows) })).needs;
    expect(needs.map(n => [n.kind, n.ticket.slice(7)])).toEqual([['gate', 'g-old'], ['gate', 'g-new'], ['stuck', 's'], ['decide', 'd'], ['check', 'c'], ['mine', 'm']]);
    expect(needs.find(n => n.kind === 'check')).toMatchObject({ since: '2026-12-20T00:00:00Z', why: 'fewer calls' });
    expect(needs.find(n => n.kind === 'decide')?.since).toBeNull();
  });

  it('keeps a stage its own project no longer has, so the unit says so', () => {
    const s = snapshot({ clinic: block([ticket('a-1', { floor: { stage: 'privacy', state: 'waiting', since: null } })]) });
    expect(read(s).tickets[0].stage).toBe('privacy');
    expect(read(s, 'all').tickets[0].stage).toBe('privacy');
  });

  it('draws all projects on the built-in line, a custom stage at the nearest earlier one', () => {
    const custom = block([ticket('b-1', { floor: { stage: 'privacy', state: 'running', since: null } }), ticket('b-2', { floor: { stage: 'first', state: 'waiting', since: null } })], {
      factory: line([['first'], ['build'], ['privacy'], ['release']], '.babysit/factory/'),
      flow: { shipped: { now: 1, before: 1, few: true }, lead: { now: 1, before: 1, few: true }, repair: { now: 0, before: 0, few: true } },
    });
    const s = snapshot({ clinic: block([ticket('a-1')]), shop: custom }, { workers: [worker('cc-9', 'b-1', { project: 'shop', stage: 'privacy' })] });
    const c = read(s, 'all');
    expect(c.factory.name).toEqual({ en: 'All projects', vi: 'Mọi dự án' });
    expect(c.factory.stages.map(x => x.id)).toEqual(BUILTIN.stages.map(x => x.id));
    expect(c.tickets.map(t => [t.id, t.stage])).toEqual([['clinic/a-1', 'build'], ['shop/b-1', 'build'], ['shop/b-2', 'intake']]);
    expect(c.workers[0]).toMatchObject({ ticket: 'shop/b-1', stage: 'build' });
    expect([c.flow, c.upkeep]).toEqual([null, null]);
    /* the project alone keeps its own line and figures */
    expect(read(s, 'shop')).toMatchObject({ factory: { source: '.babysit/factory/' }, flow: { shipped: { now: 1 } } });
    expect(read(s, 'shop').workers[0].stage).toBe('privacy');
  });

  it('scopes workers to the project, with the ones no project claims', () => {
    const s = snapshot({ clinic: block([]), shop: block([]) }, { workers: [worker('a', null), worker('b', null, { project: 'shop' }), worker('c', null, { project: '' })] });
    expect(read(s).workers.map(w => w.id)).toEqual(['a', 'c']);
  });

  it('puts upkeep in words', () => {
    const upkeep = { on: true, schedule: 'Mondays 09:00', next: null, running: false, last: { ticket: 'u-1', title: 'Slow login test', at: '2026-12-21T09:00:00Z', status: 'in_review' } };
    expect(read(snapshot({ clinic: block([], { upkeep }) })).upkeep).toEqual({ on: true, next: null, running: false,
      schedule: { en: 'Mondays 09:00', vi: 'thứ Hai 09:00' }, last: { en: 'waiting for you · Slow login test · 21/12', vi: 'đang chờ bạn · Slow login test · 21/12' } });
  });

  it('keeps an unknown schedule and the note, names a round by its outcome, and hides a folder it does not know', () => {
    const of = (u: object | null) => read(snapshot({ clinic: block([], { upkeep: u && { on: false, schedule: 'Fridays 07:00', next: null, running: false, last: null, note: null, ...u } }) })).upkeep;
    expect(of({ note: 'The last round was cancelled' })).toEqual({ on: false, schedule: 'Fridays 07:00', next: null, running: false, last: null, note: 'The last round was cancelled' });
    const round = (status: string) => of({ last: { ticket: 'u-9', title: '', at: '', status } })!.last;
    expect(['done', 'cancelled', 'blocked', 'todo'].map(round)).toEqual([
      { en: 'done · u-9', vi: 'đã xong · u-9' }, { en: 'cancelled · u-9', vi: 'đã huỷ · u-9' },
      { en: 'stuck · u-9', vi: 'bị kẹt · u-9' }, { en: 'open · u-9', vi: 'chưa xong · u-9' },
    ]);
    expect(of(null)).toBeNull();
  });

  it('loads a data.js written before the floor: no tickets on it, the built-in line, gates still asked', () => {
    const old = normalizeSnapshot({
      meta: { schema_version: 2, generated_at: ago(0), babysit_version: '1', active_project: null, truncations: [] },
      projects: { clinic: { tickets: [{ id: 'a-1', title: 'T', status: 'in_progress', approval: { state: 'pending', kind: 'plan' } }] } },
    });
    const c = read(old);
    expect(c.tickets).toEqual([]);
    expect(c.workers).toEqual([]);
    expect(c.factory.stages).toEqual(BUILTIN.stages);
    expect(c.needs.map(n => n.kind)).toEqual(['gate']);
  });

  it('has something to draw before the first read', () => {
    expect(toContract(null, 'all', { connection: 'loading', now: NOW })).toMatchObject({ connection: 'loading', tickets: [], needs: [], factory: { stages: BUILTIN.stages } });
  });
});

describe('makeHost', () => {
  const shell = (): Shell => ({ project: () => 'clinic', go: vi.fn(), refresh: vi.fn(), createTicket: vi.fn(), spawnTeam: vi.fn(), retireTeam: vi.fn() });
  beforeEach(() => vi.clearAllMocks());

  it('offers no write on a snapshot, and only Retry besides when the server is lost', () => {
    expect(makeHost('static', true, shell()).can).toEqual(['open_need', 'open_ticket', 'teams']);
    expect(makeHost('lost', true, shell()).can).toEqual(['open_need', 'open_ticket', 'teams', 'retry']);
    expect(makeHost('live', true, shell()).can).toEqual(expect.arrayContaining(['pause', 'resume', 'cancel', 'create_ticket', 'upkeep_set', 'spawn_team', 'retire_team']));
    expect(makeHost('live', false, shell()).can).not.toContain('create_ticket');
  });

  it('opens each need at its place', async () => {
    const s = shell(), { onAction } = makeHost('live', true, s);
    for (const kind of ['gate', 'stuck', 'decide', 'check', 'mine']) await onAction('open_need', { need: 'n', ticket: 'clinic/a-1', kind });
    await onAction('open_ticket', { ticket: 'clinic/a-1' });
    const base = '#/tickets/a-1?in=clinic';
    expect(vi.mocked(s.go).mock.calls.flat()).toEqual([`${base}&focus=approval`, `${base}&focus=stuck`, `${base}&focus=decide`, `${base}&focus=actual`, base, base]);
  });

  it('pauses, resumes and cancels through the API, and passes a refusal on', async () => {
    const s = shell(), { onAction } = makeHost('live', true, s);
    for (const name of ['pause', 'resume', 'cancel'] as const) await onAction(name, { ticket: 'clinic/a-1' });
    expect(vi.mocked(api.controlTicket).mock.calls).toEqual([['clinic', 'a-1', 'pause'], ['clinic', 'a-1', 'resume'], ['clinic', 'a-1', 'cancel']]);
    expect(s.refresh).toHaveBeenCalledTimes(3);
    vi.mocked(api.controlTicket).mockRejectedValueOnce(new Error('already cancelled'));
    await expect(onAction('pause', { ticket: 'clinic/a-1' })).rejects.toThrow('already cancelled');
  });

  it('switches upkeep for the selected project', async () => {
    const { onAction } = makeHost('live', true, shell());
    await onAction('upkeep_set', { on: true });
    await onAction('upkeep_run', {});
    expect(api.setUpkeep).toHaveBeenCalledWith('clinic', true);
    expect(api.runUpkeep).toHaveBeenCalledWith('clinic');
  });
});

describe('the built-in line', () => {
  const dir = '../internal/factory/default';
  const flow = readFileSync(`${dir}/workflows/default.yaml`, 'utf8') as string;
  const between = (from: string, to: string) => flow.slice(flow.indexOf(from), flow.indexOf(to));
  const found = (text: string, pattern: RegExp) => [...text.matchAll(pattern)].map(m => m.slice(1));

  it('has the stages and gates internal/factory ships', () => {
    const stages = found(between('  stages:', '  gates:'), /^ {4}([a-z-]+):\n {6}displayName: \{ en: (.+?), vi: (.+?) \}/gm);
    expect(BUILTIN.stages.map(s => [s.id, (s.label as { en: string }).en, (s.label as { vi: string }).vi])).toEqual(stages);
    const gates = found(flow.slice(flow.indexOf('  gates:')), /^ {4}([a-z-]+):\n {6}displayName: .*\n {6}after: (\w+)/gm);
    expect(BUILTIN.gates.map(g => [g.id, g.after])).toEqual(gates);
  });

  it('has the roles internal/factory ships', () => {
    const ids = (readdirSync(`${dir}/roles`) as string[]).map(f => f.replace('.yaml', '')).sort();
    expect(BUILTIN.roles.map(r => r.id).sort()).toEqual(ids);
    for (const r of BUILTIN.roles) {
      const text = readFileSync(`${dir}/roles/${r.id}.yaml`, 'utf8') as string;
      expect(text, r.id).toContain(`en: ${(r.label as { en: string }).en}, vi: ${(r.label as { vi: string }).vi} }`);
      expect(text.includes('reviews: true'), r.id).toBe(r.reviews);
    }
  });
});
