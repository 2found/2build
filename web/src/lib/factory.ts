/* The only translator between the dashboard and the factory UI: the snapshot
   becomes contract v1, and the unit's actions become routes and API calls. */
import { CONTRACT, OLD_MS, type Action, type ActionInput, type FactorySnapshot, type Host, type Text } from '../factory/contract';
import { controlTicket, requestWork, runUpkeep, setUpkeep, showSession, startTicket, takeTicket } from './api';
import { BUILTIN } from './builtinFactory';
import { fetchSnapshot, foremanLive, ticketKey, ticketsIn, type Project, type Snapshot, type Ticket, type WorkerRow } from './data';
import { fmtDay, needsYou } from './plan';
import { ticketHref } from './routes';

export type Connection = FactorySnapshot['connection'];
type Factory = FactorySnapshot['factory'];
type Need = FactorySnapshot['needs'][number];

/* a ticket in the unit is known by its `ticketKey` */
function splitKey(key: string): [project: string, ticket: string] {
  const at = key.indexOf('/');
  return [key.slice(0, at), key.slice(at + 1)];
}

const HARNESS: Record<string, string> = { claude: 'Claude Code', codex: 'Codex', grok: 'Grok', omp: 'OMP', unknown: '–' };
const NEED_ORDER: Need['kind'][] = ['gate', 'ask', 'take', 'stuck', 'decide', 'check', 'mine'];

function factoryOf(snapshot: Snapshot | null, project: string, at: string): Factory {
  const own = project === 'all' ? undefined : snapshot?.projects[project];
  const line = own?.factory ?? snapshot?.line ?? { ...BUILTIN, name: '2factory', check: { problems: [] } };
  const name = own?.factory ? own.factory.name : project === 'all' ? { en: 'All projects', vi: 'Mọi dự án' } : own?.name || '2factory';
  return { ...line, name, check: { at, problems: line.check.problems } };
}

/** A stage the drawn line lacks stands at the nearest earlier one it has. An id
 *  its own project no longer has stays as it is: the unit says so. */
function stageOn(line: Factory['stages'], own: Factory['stages'] | undefined, id: string): string {
  const has = (stage: string) => line.some(s => s.id === stage);
  if (has(id) || !own) return id;
  const at = own.findIndex(s => s.id === id);
  if (at < 0) return id;
  for (let i = at - 1; i >= 0; i--) if (has(own[i].id)) return own[i].id;
  return line[0].id;
}

/** The lead of a ticket is the team it, or a parent of it, is assigned to. */
function leadGone(snapshot: Snapshot, block: Project, ticket: Ticket, now: number): boolean {
  const seen = new Set<string>();
  let t: Ticket | undefined = ticket;
  while (t && !t.assignee && t.parent && !seen.has(t.id)) {
    seen.add(t.id);
    const parent: string = t.parent;
    t = block.tickets.find(x => x.id === parent);
  }
  const lead = snapshot.teams.find(f => f.id === t?.assignee);
  return !lead || !!lead.unreachable || !foremanLive(lead, now);
}

/** What a person can do with a ticket no lead looks after: start it, or take the finished work. */
export function offersOf(snapshot: Snapshot, t: Ticket, now: number): ('start' | 'take')[] {
  if (t.kind !== 'work' || t.control || t.approval?.state === 'pending' || (t.role && t.role !== 'swe')) return [];
  const held = snapshot.workers.some(w => w.project === t.project && w.ticket === t.id);
  if (t.status === 'in_review') {
    /* being taken: until its session ends, or while a new one is still opening */
    const taking = t.line?.state === 'taken' && (held || now - Date.parse(t.line.at) < 60_000);
    return taking || !leadGone(snapshot, snapshot.projects[t.project], t, now) ? [] : ['take'];
  }
  const open = t.status === 'triage' || t.status === 'backlog' || t.status === 'planned';
  return open && !held && !t.blank && leadGone(snapshot, snapshot.projects[t.project], t, now) ? ['start'] : [];
}

function packOf(t: Ticket): number | undefined {
  const n = t.kind === 'phase' ? /^Phase (\d+)/.exec(t.title)?.[1] : undefined;
  return n ? Number(n) : undefined;
}

/** The name of a gate the project adds to its line, when an approval asks at it. */
export function projectGate(block: Project | undefined, kind: string): Text | null {
  return block?.factory?.gates.find(g => g.id === kind)?.label ?? null;
}

/* why a request waits, as internal/cmd/line.go and dashboard_queue.go write it */
const WHY_VI: [RegExp, string][] = [
  [/^a session is just starting$/, 'một phiên vừa mới mở'],
  [/^"(.*)" is working there$/s, '“$1” đang làm ở đó'],
  [/^(\d+) changed file\(s\) are not committed yet$/, 'còn $1 tệp đã sửa chưa commit'],
  [/^waits its turn$/, 'chờ tới lượt'],
  [/^Orca is not open$/, 'Orca chưa mở'],
  [/^Orca is not installed$/, 'chưa cài Orca'],
  [/^the project's folder is not known: add it again$/, 'không rõ thư mục của dự án, hãy thêm lại'],
];
export function whyText(en: string): Text {
  const known = WHY_VI.find(([pattern]) => pattern.test(en));
  return known ? { en, vi: en.replace(known[0], known[1]) } : en;
}

export const inEnglish = (text: Text) => (typeof text === 'string' ? text : text.en);

const harnessName = (w: WorkerRow) => HARNESS[w.harness] ?? w.harness;

/** A worker the view shows; one no project could be told of belongs to every view. */
const inView = (w: WorkerRow, project: string) => project === 'all' || w.project === project || !w.project;

const ticketOf = (snapshot: Snapshot, w: WorkerRow) =>
  (w.ticket ? snapshot.projects[w.project]?.tickets.find(t => t.id === w.ticket) : undefined);

/** A session's name when Orca gave it none and it has no ticket: its project's. */
function looseName(snapshot: Snapshot, w: WorkerRow): string | undefined {
  if (w.title) return w.title;
  if (ticketOf(snapshot, w)) return undefined;
  const name = snapshot.projects[w.project]?.name;
  return name ? `${name} · ${harnessName(w)}` : undefined;
}

/** Under all projects each thing says which one it is of. */
const groupOf = (snapshot: Snapshot | null, view: string, slug: string): { group?: string } => {
  const name = view === 'all' ? snapshot?.projects[slug]?.name : undefined;
  return name ? { group: name } : {};
};

interface Found { need: Need; order: string }

/** Gates first, then questions, then what is stuck; inside a kind, the newest first. */
function needsOf(snapshot: Snapshot, project: string, now: number): Need[] {
  const found: Found[] = [];
  const seen = new Set<string>();
  const push = (need: Need, order: string | undefined) => {
    if (seen.has(need.id)) return;
    seen.add(need.id);
    found.push({ need, order: need.since || order || '' });
  };
  const add = (kind: Need['kind'], t: Ticket, since: string | null | undefined, order: string | undefined, why?: Text) => {
    const key = ticketKey(t.project, t.id);
    push({ id: `${kind}:${key}`, kind, ticket: key, title: t.title || t.id, since: since ?? null, ...groupOf(snapshot, project, t.project), ...(why ? { why } : {}) }, order);
  };

  const tickets = ticketsIn(snapshot, project);
  /* a session that asks speaks for its ticket: no second "stuck" for it */
  const asked = new Set<string>();
  for (const w of snapshot.workers) {
    if (!w.asks || !inView(w, project)) continue;
    const t = ticketOf(snapshot, w);
    if (t) asked.add(ticketKey(t.project, t.id));
    push({
      id: `ask:${w.id}`, kind: 'ask', worker: w.id, title: w.title || t?.title || looseName(snapshot, w) || harnessName(w),
      since: w.activity?.at ?? w.seen_at ?? null, ...groupOf(snapshot, project, w.project),
      ...(t ? { ticket: ticketKey(t.project, t.id) } : {}),
    }, undefined);
  }

  for (const t of tickets) {
    const block = snapshot.projects[t.project];
    if (t.approval?.state === 'pending') {
      const kind = t.approval.kind || 'design';
      const own = projectGate(block, kind);
      add('gate', t, t.approval.at, t.updated_at, own
        ? { en: `${inEnglish(own)}: the agent is waiting`, vi: `${typeof own === 'string' ? own : own.vi}: phiên đang chờ bạn` }
        : { en: `${kind} checkpoint: the agent is waiting`, vi: `Cổng ${kind}: phiên đang chờ bạn` });
    }
    if (offersOf(snapshot, t, now)[0] === 'take') add('take', t, t.updated_at, t.updated_at);
    if (t.floor?.state !== 'stuck' || asked.has(ticketKey(t.project, t.id))) continue;
    const workers = snapshot.workers.filter(w => w.project === t.project && w.ticket === t.id);
    /* a stuck Team worker is its lead's to try first */
    const blocked = t.status === 'blocked' || t.run?.status === 'blocked';
    if (workers.some(w => w.via === 'orca') && !blocked && !leadGone(snapshot, block, t, now)) continue;
    add('stuck', t, t.floor.since, t.updated_at, t.floor.why ?? workers.find(w => w.stuck)?.stuck?.why);
  }

  const q = needsYou(tickets);
  const titles = new Map(tickets.map(t => [ticketKey(t.project, t.id), t.title]));
  /* blocked tickets that are off the floor (parents, milestones) still need a
     person; their last change dates them, so an old one folds away */
  for (const t of q.blocked) if (!asked.has(ticketKey(t.project, t.id))) add('stuck', t, t.floor?.since ?? t.updated_at, t.updated_at, { en: 'Marked blocked', vi: 'Đã đánh dấu bị chặn' });
  for (const t of q.undecided) add('decide', t, null, t.created_at, t.loop?.target_outcome ?? undefined);
  for (const t of q.checks) add('check', t, t.check_due ? `${t.check_due}T00:00:00Z` : null, t.updated_at, t.loop?.target_outcome ?? undefined);
  for (const t of q.mine) {
    const why = [titles.get(ticketKey(t.project, t.phase ?? '')), t.due ? fmtDay(t.due) : ''].filter(Boolean).join(' · ');
    add('mine', t, null, t.created_at, why || undefined);
  }

  return found
    .sort((a, b) => NEED_ORDER.indexOf(a.need.kind) - NEED_ORDER.indexOf(b.need.kind) || b.order.localeCompare(a.order))
    .map(f => f.need);
}

/* The one schedule the api serves today, in English only; any other value passes through. */
const SCHEDULE_VI: Record<string, string> = { 'Mondays 09:00': 'thứ Hai 09:00' };

/* a ticket status as the outcome of an upkeep round: [en, vi] */
const FIX_STATE: Record<string, [string, string]> = {
  done: ['done', 'đã xong'], in_review: ['waiting for you', 'đang chờ bạn'], blocked: ['stuck', 'bị kẹt'],
  in_progress: ['in progress', 'đang làm'], cancelled: ['cancelled', 'đã huỷ'], duplicate: ['duplicate', 'trùng việc khác'],
};

function upkeepOf(block: Project | undefined): FactorySnapshot['upkeep'] {
  const u = block?.upkeep;
  if (!u) return null;
  const vi = SCHEDULE_VI[u.schedule];
  let last = null;
  if (u.last) {
    const rest = [u.last.title || u.last.ticket, u.last.at ? fmtDay(u.last.at) : ''].filter(Boolean);
    const state = FIX_STATE[u.last.status] ?? ['open', 'chưa xong'];
    last = { en: [state[0], ...rest].join(' · '), vi: [state[1], ...rest].join(' · ') };
  }
  return {
    on: u.on, schedule: vi ? { en: u.schedule, vi } : u.schedule, next: u.next ?? null, running: u.running, last,
    ...(u.note ? { note: u.note } : {}),
  };
}

/** Of one project all three figures; of all of them only what adds up. */
function flowOf(snapshot: Snapshot | null, project: string): FactorySnapshot['flow'] {
  if (project !== 'all') {
    const flow = snapshot?.projects[project]?.flow;
    return flow ? { shipped: flow.shipped, lead: flow.lead, repair: flow.repair } : null;
  }
  const all = Object.values(snapshot?.projects ?? {}).flatMap(p => (p.flow ? [p.flow.shipped] : []));
  if (!all.length) return null;
  const sum = (key: 'now' | 'before') => all.reduce((n, f) => n + (f[key] ?? 0), 0);
  return { shipped: { now: sum('now'), before: sum('before'), few: false }, lead: null, repair: null };
}

/** How many things need the person and have not waited out of mind, without translating the rest. */
export function needsCount(snapshot: Snapshot, project: string, now: number): number {
  return needsOf(snapshot, project, now).filter(n => !n.since || now - Date.parse(n.since) <= OLD_MS).length;
}

/** Taken or in line: the next item of a list is not offered over it. */
const inFlight = (t: Ticket) => t.line?.state === 'queued' || ['running', 'gate', 'stuck', 'paused'].includes(t.floor?.state ?? '');

/** `now` is the moment the page speaks of: the clock while live, else the last good answer. */
export function toContract(
  snapshot: Snapshot | null,
  project: string,
  { connection, now, place }: { connection: Connection; now: number; place?: string },
): FactorySnapshot {
  const at = new Date(now).toISOString();
  const factory = factoryOf(snapshot, project, at);
  const stage = (slug: string, id: string) => stageOn(factory.stages, snapshot?.projects[slug]?.factory?.stages, id);
  const block = project === 'all' ? undefined : snapshot?.projects[project];

  return {
    contract: CONTRACT, at, connection, factory,
    places: Object.entries(snapshot?.projects ?? {}).filter(([, p]) => p.dir)
      .map(([id, p]) => ({ id, name: p.name, ...(p.next && !p.tickets.some(inFlight) ? { next: p.next } : {}) }))
      .sort((a, b) => a.name.localeCompare(b.name)),
    ...(place ? { place } : {}),
    tickets: (snapshot ? ticketsIn(snapshot, project) : []).flatMap(t => (t.floor ? [{
      id: ticketKey(t.project, t.id), ref: t.id, title: t.title || t.id,
      stage: stage(t.project, t.floor.stage), state: t.floor.state, since: t.floor.since ?? null, ...(t.floor.gate ? { gate: t.floor.gate } : {}),
      size: t.size, team: t.assignee, pack: packOf(t), ...groupOf(snapshot, project, t.project),
      ...(t.line?.state === 'queued' ? { queued: whyText(t.line.why ?? '') } : {}),
      offers: offersOf(snapshot!, t, now),
    }] : [])),
    workers: (snapshot?.workers ?? []).filter(w => inView(w, project)).map(w => {
      const title = looseName(snapshot!, w);
      return {
        id: w.id,
        ticket: w.ticket && w.project ? ticketKey(w.project, w.ticket) : null,
        stage: w.stage ? stage(w.project, w.stage) : null,
        harness: harnessName(w), model: w.model, via: w.via,
        activity: w.activity, stuck: w.stuck,
        ...(title ? { title } : {}), ...(w.terminal ? { reachable: true } : {}), ...groupOf(snapshot, project, w.project),
      };
    }),
    needs: snapshot ? needsOf(snapshot, project, now) : [],
    flow: flowOf(snapshot, project),
    upkeep: upkeepOf(block),
    teams: (snapshot?.teams ?? []).map(f => {
      const there = foremanLive(f, now) && !f.unreachable;
      return {
        id: f.id, about: f.workspace_dir || f.project_dir || undefined,
        state: there ? 'live' as const : 'gone' as const,
        since: there ? null : f.heartbeat || null, tickets: f.assigned,
      };
    }),
  };
}

// ─── the way back: what the unit may ask for ────────────────────────────────

/** What only the dashboard shell can do. */
export interface Shell {
  /** The selected project; 'all' for every one. */
  project(): string;
  go(hash: string): void;
  refresh(): void;
  spawnTeam(): void;
  retireTeam(id: string): void;
  /** The Orca terminal of a worker, when it has one. */
  terminal(worker: string): string | undefined;
  addPlace(): void;
  /** The last project a request went to. */
  requested(project: string): void;
}

const READ: Action[] = ['open_need', 'open_ticket', 'teams'];
const WRITE: Action[] = ['request', 'start', 'take', 'add_place', 'open_session', 'pause', 'resume', 'cancel', 'upkeep_set', 'upkeep_run', 'spawn_team', 'retire_team', 'retry'];
const FOCUS: Record<string, string> = { gate: 'approval', stuck: 'stuck', decide: 'decide', check: 'actual' };

function capabilities(connection: Connection): Action[] {
  if (connection === 'loading') return [];
  if (connection === 'static') return READ;
  if (connection === 'lost') return [...READ, 'retry'];
  return [...READ, ...WRITE];
}

function ticketHash(key: string, focus?: string): string {
  return `${ticketHref(...splitKey(key))}${focus ? `&focus=${focus}` : ''}`;
}

export function makeHost(connection: Connection, shell: Shell): Pick<Host, 'can' | 'onAction'> {
  const control = async (key: string, action: 'pause' | 'resume' | 'cancel') => {
    await controlTicket(...splitKey(key), action);
    shell.refresh();
  };
  const on: { [A in Action]?: (input: ActionInput[A]) => unknown } = {
    open_need: i => { if (i.ticket) shell.go(ticketHash(i.ticket, FOCUS[i.kind])); },
    open_ticket: i => shell.go(ticketHash(i.ticket)),
    open_session: async i => {
      const terminal = shell.terminal(i.worker);
      if (!terminal) throw new Error('This session has no Orca terminal');
      await showSession(terminal);
    },
    request: async i => {
      const answer = await requestWork(i.place, i.text, i.auto, i.shelf);
      shell.requested(i.place);
      shell.refresh();
      return { ...answer, ticket: ticketKey(i.place, answer.ticket), ...(answer.why ? { why: whyText(answer.why) } : {}) };
    },
    start: async i => { const answer = await startTicket(...splitKey(i.ticket), i.auto, !!i.now); shell.refresh(); return answer; },
    take: async i => { await takeTicket(...splitKey(i.ticket), i.release); shell.refresh(); },
    add_place: () => shell.addPlace(),
    pause: i => control(i.ticket, 'pause'),
    resume: i => control(i.ticket, 'resume'),
    cancel: i => control(i.ticket, 'cancel'),
    upkeep_set: async i => { await setUpkeep(shell.project(), i.on); shell.refresh(); },
    upkeep_run: async () => { await runUpkeep(shell.project()); shell.refresh(); },
    spawn_team: () => shell.spawnTeam(),
    retire_team: i => shell.retireTeam(i.team),
    /* asked first, so a server that is still gone says why beside the button */
    retry: async () => { await fetchSnapshot(''); shell.refresh(); },
  };
  return {
    can: capabilities(connection),
    async onAction(name, input) {
      return (on[name] as ((i: object) => unknown) | undefined)?.(input);
    },
  };
}
