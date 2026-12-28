/// <reference types="vite/client" />
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project, Snapshot, Ticket, WorkerRow } from './data';
import { load } from './data';
import * as api from './api';
import { BUILTIN } from './builtinFactory';
import { makeHost, toContract, type Shell } from './factory';

vi.mock('./api', () => ({ controlTicket: vi.fn(), setUpkeep: vi.fn(), runUpkeep: vi.fn(), showSession: vi.fn(), requestWork: vi.fn(), startTicket: vi.fn(), takeTicket: vi.fn() }));

// @ts-expect-error the web package has no Node types
const { readFileSync, readdirSync } = await import('node:fs');

const NOW = Date.parse('2026-12-28T12:00:00Z');
const ago = (minutes: number) => new Date(NOW - minutes * 60_000).toISOString();

function ticket(id: string, over: Partial<Ticket> = {}): Ticket {
  return {
    project: '', id, title: `Title of ${id}`, status: 'in_progress', kind: 'work', size: 'S', children: [], labels: [], blocked_by: [],
    updated_at: ago(30), created_at: ago(900), floor: { stage: 'build', state: 'running', since: ago(30) }, ...over,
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

const block = (tickets: Ticket[], over: Partial<Project> = {}): Project => ({ name: '', dir: '', tickets, ...over });

/* each test loads its own copy: `load` stamps names on what it is given */
const snapshot = (projects: Record<string, Project>, over: Partial<Snapshot> = {}): Snapshot => load(structuredClone({
  schema: 3, version: '1', home: { project: '', dir: '' }, line: { ...BUILTIN, name: '2factory', check: { problems: [] } },
  projects, workers: [], teams: [], warnings: [], orca: 'ready', ...over,
}));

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

  it('offers to start what nobody has, and to take what is finished', () => {
    const c = read(snapshot({ clinic: block([
      ticket('new', { status: 'planned' }), ticket('held', { status: 'planned' }), ticket('mine', { status: 'planned', role: 'human' }),
      ticket('line', { status: 'triage', line: { state: 'queued', at: ago(1), why: 'busy' } }),
      ticket('fin', { status: 'in_review' }), ticket('gone', { status: 'in_review', line: { state: 'taken', at: ago(0) } }),
      ticket('left', { status: 'in_review', line: { state: 'taken', at: ago(5) } }),
      ticket('led', { status: 'in_review', assignee: 'crew' }),
    ]) }, { workers: [worker('cc-1', 'held')], teams: [lead('crew', ago(1))] }));
    expect(Object.fromEntries(c.tickets.map(t => [t.ref, t.offers]))).toEqual({ new: ['start'], held: [], mine: [], line: ['start'], fin: ['take'], gone: [], left: ['take'], led: [] });
    expect(c.tickets.find(t => t.ref === 'line')!.queued).toBe('busy');
    expect(c.needs.map(n => [n.kind, n.ticket])).toEqual([['take', 'clinic/fin'], ['take', 'clinic/left']]);
  });

  it('leaves a ticket without floor off the floor', () => {
    expect(read(snapshot({ clinic: block([ticket('a-1', { floor: undefined })]) })).tickets).toEqual([]);
  });

  it('names the team, the phase and its lead', () => {
    const phase = ticket('p-2', { title: 'Phase 2: booking', assignee: 'fm-1', kind: 'phase' });
    const s = snapshot({ clinic: block([phase]) }, { teams: [lead('fm-1', ago(2))], workers: [worker('d-1', 'p-2', { via: 'orca' })] });
    const c = read(s);
    expect(c.tickets[0]).toMatchObject({ team: 'fm-1', pack: 2 });
    expect(c.workers[0].via).toBe('orca');
    expect(c.teams).toEqual([{ id: 'fm-1', about: '/repo', state: 'live', since: null, tickets: 1 }]);
    expect(read(snapshot({ clinic: block([]) }, { teams: [lead('fm-1', ago(60))] })).teams[0]).toMatchObject({ state: 'gone', since: ago(60) });
  });

  it('gives a stuck Team worker to its lead first, to the person when the lead is gone or the ticket blocked', () => {
    const stuck = (over: Partial<Ticket> = {}) => ticket('a-1', { parent: 'p-1', floor: { stage: 'build', state: 'stuck', since: ago(40), why: 'No report after 3 nudges' }, ...over });
    const parent = ticket('p-1', { assignee: 'fm-1', floor: undefined });
    const workers = [worker('d-1', 'a-1', { via: 'orca', stuck: { since: ago(40), why: 'No report after 3 nudges' } })];
    const needs = (t: Ticket, heartbeat: string) =>
      read(snapshot({ clinic: block([parent, t]) }, { workers, teams: [lead('fm-1', heartbeat)] })).needs;

    expect(needs(stuck(), ago(2))).toEqual([]);
    expect(needs(stuck(), ago(60))).toEqual([expect.objectContaining({ kind: 'stuck', ticket: 'clinic/a-1', why: 'No report after 3 nudges', since: ago(40) })]);
    expect(needs(stuck({ status: 'blocked' }), ago(2))).toHaveLength(1);
  });

  it('asks about a stuck direct session at once, and about a blocked ticket off the floor, once each', () => {
    const t = ticket('a-1', { status: 'blocked', floor: { stage: 'build', state: 'stuck', since: ago(5), why: 'needs a key' } });
    const parent = ticket('p-1', { status: 'blocked', updated_at: ago(70), floor: undefined });
    const needs = read(snapshot({ clinic: block([t, parent]) })).needs;
    /* newest first: the parent has no stuck time of its own, so its last change dates it */
    expect(needs.map(n => [n.id, n.since])).toEqual([['stuck:clinic/a-1', ago(5)], ['stuck:clinic/p-1', ago(70)]]);
    expect(needs[0].why).toBe('needs a key');
  });

  it('orders needs gate, ask, stuck, decide, check, mine, newest first', () => {
    const approval = (kind: string, minutes: number) => ({ state: 'pending' as const, kind, note: '', requested_by: '', at: ago(minutes) });
    const rows = [
      ticket('m', { role: 'human', ready: true }),
      ticket('c', { check_overdue: true, check_due: '2026-12-20', loop: { target_outcome: 'fewer calls', decision: { value: 'go', at: null, by: '', note: null } } }),
      ticket('d', { loop: { target_outcome: 'more bookings' } }),
      ticket('g-old', { approval: approval('release', 90) }),
      ticket('g-new', { approval: approval('plan', 1) }),
      ticket('s', { floor: { stage: 'qa', state: 'stuck', since: ago(3), why: 'x' } }),
    ];
    const needs = read(snapshot({ clinic: block(rows) }, { workers: [worker('cc-1', null, { asks: true })] })).needs;
    expect(needs.map(n => [n.kind, n.ticket?.slice(7)])).toEqual([['gate', 'g-new'], ['gate', 'g-old'], ['ask', undefined], ['stuck', 's'], ['decide', 'd'], ['check', 'c'], ['mine', 'm']]);
    expect(needs.find(n => n.kind === 'check')).toMatchObject({ since: '2026-12-20T00:00:00Z', why: 'fewer calls' });
    expect(needs.find(n => n.kind === 'decide')?.since).toBeNull();
  });

  it('turns a question into one need, and names a session by Orca, its ticket, else its project', () => {
    const stuck = ticket('a-1', { floor: { stage: 'build', state: 'stuck', since: ago(3) } });
    const s = snapshot({ clinic: block([stuck], { dir: '/repos/2agent' }) }, {
      workers: [worker('d-1', 'a-1', { asks: true, terminal: 't-9' }), worker('cc-2', null), worker('cc-3', null, { title: 'Fix login' })],
    });
    const c = read(s);
    expect(c.needs).toEqual([expect.objectContaining({ kind: 'ask', worker: 'd-1', ticket: 'clinic/a-1', title: 'Title of a-1' })]);
    expect(c.workers.map(w => w.title)).toEqual([undefined, '2agent · Claude Code', 'Fix login']);
    expect(c.workers.map(w => w.reachable)).toEqual([true, undefined, undefined]);
  });

  it('says which project each thing is of only under all projects', () => {
    const s = snapshot(
      { clinic: block([ticket('a-1', { approval: { state: 'pending', kind: 'plan', note: '', requested_by: '', at: ago(1) } })], { dir: '/repos/care' }) },
      { workers: [worker('cc-2', null), worker('cc-3', null, { project: '' })] },
    );
    const c = read(s, 'all');
    expect([c.tickets[0].group, c.needs[0].group, c.workers[0].group, c.workers[1].group]).toEqual(['care', 'care', 'care', undefined]);
    const own = read(s);
    expect([own.tickets[0].group, own.needs[0].group, own.workers[0].group]).toEqual([undefined, undefined, undefined]);
  });

  it('says a queued ticket is queued, and why', () => {
    const c = read(snapshot({ clinic: block([ticket('a-1', { line: { state: 'queued', at: ago(1), why: 'two at work' } }), ticket('a-2')]) }));
    expect(c.tickets.map(t => t.queued)).toEqual(['two at work', undefined]);
  });

  it('leaves blank tickets out, unless a session is on one', () => {
    const s = snapshot({ clinic: block([ticket('a-1', { blank: true }), ticket('a-2', { blank: true })]) }, { workers: [worker('cc-1', 'a-2')] });
    expect(s.projects.clinic.tickets.map(t => t.id)).toEqual(['a-2']);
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
    expect([c.flow, c.upkeep]).toEqual([{ shipped: { now: 1, before: 1, few: false }, lead: null, repair: null }, null]);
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
    const of = (u: object | null) => read(snapshot({ clinic: block([], { upkeep: u ? { on: false, schedule: 'Fridays 07:00', next: null, running: false, last: null, note: null, ...u } : undefined }) })).upkeep;
    expect(of({ note: 'The last round was cancelled' })).toEqual({ on: false, schedule: 'Fridays 07:00', next: null, running: false, last: null, note: 'The last round was cancelled' });
    const round = (status: string) => of({ last: { ticket: 'u-9', title: '', at: '', status } })!.last;
    expect(['done', 'cancelled', 'blocked', 'todo'].map(round)).toEqual([
      { en: 'done · u-9', vi: 'đã xong · u-9' }, { en: 'cancelled · u-9', vi: 'đã huỷ · u-9' },
      { en: 'stuck · u-9', vi: 'bị kẹt · u-9' }, { en: 'open · u-9', vi: 'chưa xong · u-9' },
    ]);
    expect(of(null)).toBeNull();
  });

  it('has something to draw before the first read', () => {
    expect(toContract(null, 'all', { connection: 'loading', now: NOW })).toMatchObject({ connection: 'loading', tickets: [], needs: [], factory: { stages: BUILTIN.stages } });
  });
});

describe('makeHost', () => {
  const shell = (): Shell => ({ project: () => 'clinic', go: vi.fn(), refresh: vi.fn(), addPlace: vi.fn(), requested: vi.fn(), spawnTeam: vi.fn(), retireTeam: vi.fn(), terminal: id => (id === 'cc-1' ? 't-9' : undefined) });
  beforeEach(() => vi.clearAllMocks());

  it('offers no write on a snapshot, and only Retry besides when the server is lost', () => {
    expect(makeHost('static', shell()).can).toEqual(['open_need', 'open_ticket', 'teams']);
    expect(makeHost('lost', shell()).can).toEqual(['open_need', 'open_ticket', 'teams', 'retry']);
    expect(makeHost('live', shell()).can).toEqual(expect.arrayContaining(['open_session', 'pause', 'resume', 'cancel', 'request', 'start', 'take', 'add_place', 'upkeep_set', 'spawn_team', 'retire_team']));
  });

  it('opens each need at its place', async () => {
    const s = shell(), { onAction } = makeHost('live', s);
    for (const kind of ['gate', 'stuck', 'decide', 'check', 'mine']) await onAction('open_need', { need: 'n', ticket: 'clinic/a-1', kind });
    await onAction('open_ticket', { ticket: 'clinic/a-1' });
    const base = '#/tickets/a-1?in=clinic';
    expect(vi.mocked(s.go).mock.calls.flat()).toEqual([`${base}&focus=approval`, `${base}&focus=stuck`, `${base}&focus=decide`, `${base}&focus=actual`, base, base]);
  });

  it('offers the next item of a list only while nothing of the project is under way', () => {
    const next = 'Book a visit', at = (tickets: Ticket[]) => read(snapshot({ clinic: block(tickets, { dir: '/repo', next }) })).places![0].next;
    expect(at([])).toBe(next);
    expect(at([ticket('a-1', { status: 'done', floor: { stage: 'ship', state: 'done', since: ago(3) } })])).toBe(next);
    expect(at([ticket('a-1')])).toBeUndefined();
  });

  it('pauses, resumes and cancels through the API, and passes a refusal on', async () => {
    const s = shell(), { onAction } = makeHost('live', s);
    for (const name of ['pause', 'resume', 'cancel'] as const) await onAction(name, { ticket: 'clinic/a-1' });
    expect(vi.mocked(api.controlTicket).mock.calls).toEqual([['clinic', 'a-1', 'pause'], ['clinic', 'a-1', 'resume'], ['clinic', 'a-1', 'cancel']]);
    expect(s.refresh).toHaveBeenCalledTimes(3);
    vi.mocked(api.controlTicket).mockRejectedValueOnce(new Error('already cancelled'));
    await expect(onAction('pause', { ticket: 'clinic/a-1' })).rejects.toThrow('already cancelled');
  });

  it('shows the terminal of a worker in Orca, and says when it has none', async () => {
    const { onAction } = makeHost('live', shell());
    await onAction('open_session', { worker: 'cc-1' });
    expect(api.showSession).toHaveBeenCalledWith('t-9');
    await expect(onAction('open_session', { worker: 'cc-2' })).rejects.toThrow('no Orca terminal');
  });

  it('sends a request to its project and answers with the ticket the unit knows', async () => {
    vi.mocked(api.requestWork).mockResolvedValueOnce({ ticket: 'bs-1', line: 'queued', why: '3 changed file(s) are not committed yet' });
    const s = shell(), { onAction } = makeHost('live', s);
    expect(await onAction('request', { place: 'clinic', text: 'Fix it', auto: false, shelf: false })).toEqual({ ticket: 'clinic/bs-1', line: 'queued', why: { en: '3 changed file(s) are not committed yet', vi: 'còn 3 tệp đã sửa chưa commit' } });
    expect(api.requestWork).toHaveBeenCalledWith('clinic', 'Fix it', false, false);
    expect(s.requested).toHaveBeenCalledWith('clinic');
    await onAction('start', { ticket: 'clinic/bs-1', now: true });
    expect(api.startTicket).toHaveBeenCalledWith('clinic', 'bs-1', undefined, true);
    await onAction('take', { ticket: 'clinic/bs-1', release: true });
    expect(api.takeTicket).toHaveBeenCalledWith('clinic', 'bs-1', true);
  });

  it('switches upkeep for the selected project', async () => {
    const { onAction } = makeHost('live', shell());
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
