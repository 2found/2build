/* The only translator between the dashboard and the factory UI: the snapshot
   becomes contract v1, and the unit's actions become routes and API calls. */
import { CONTRACT, type Action, type ActionInput, type FactorySnapshot, type Host, type Text } from '../factory/contract';
import { controlTicket, runUpkeep, setUpkeep } from './api';
import { BUILTIN } from './builtinFactory';
import { fetchSnapshot, foremanLive, type ProjectBlock, type Snapshot, type TicketSummary, type WorkerRow } from './data';
import { fmtDay, needsYou, planItems, type PlanItem } from './plan';

export type Connection = FactorySnapshot['connection'];
type Factory = FactorySnapshot['factory'];
type Need = FactorySnapshot['needs'][number];

/** A ticket's key in the unit: ids repeat across projects. Slugs hold no slash. */
export const ticketKey = (project: string, ticket: string) => `${project}/${ticket}`;
function splitKey(key: string): [project: string, ticket: string] {
  const at = key.indexOf('/');
  return [key.slice(0, at), key.slice(at + 1)];
}

const HARNESS: Record<string, string> = { claude: 'Claude Code', codex: 'Codex', grok: 'Grok', omp: 'OMP', unknown: '–' };
const NEED_ORDER: Need['kind'][] = ['gate', 'stuck', 'decide', 'check', 'mine'];

function factoryOf(snapshot: Snapshot | null, project: string, at: string): Factory {
  const own = project === 'all' ? null : snapshot?.projects[project]?.factory;
  if (own) return own;
  /* bbs says what the built-in line is when any project runs on it */
  const served = Object.values(snapshot?.projects ?? {})
    .map(p => p.factory)
    .find(f => f && f.source === null && !f.fallback);
  const line = served ?? BUILTIN;
  return {
    source: null, roles: line.roles, stages: line.stages, gates: line.gates,
    name: project === 'all' ? { en: 'All projects', vi: 'Mọi dự án' } : project || '2factory',
    check: { at, problems: [] },
  };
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
function leadGone(snapshot: Snapshot, block: ProjectBlock, ticket: TicketSummary, now: number): boolean {
  const seen = new Set<string>();
  let t: TicketSummary | undefined = ticket;
  while (t && !t.assignee && t.parent && !seen.has(t.id)) {
    seen.add(t.id);
    const parent: string = t.parent;
    t = block.tickets.find(x => x.id === parent);
  }
  const lead = snapshot.foremen.find(f => f.id === t?.assignee);
  return !lead || !!lead.unreachable || !foremanLive(lead, now);
}

function packOf(t: TicketSummary): number | undefined {
  const n = t.planning?.kind === 'phase' ? /^Phase (\d+)/.exec(t.title)?.[1] : undefined;
  return n ? Number(n) : undefined;
}

interface Found { need: Need; order: string }

/** The name of a gate the project adds to its line, when an approval asks at it. */
export function projectGate(block: ProjectBlock | undefined, kind: string): Text | null {
  return block?.factory?.gates.find(g => g.id === kind)?.label ?? null;
}

export const inEnglish = (text: Text) => (typeof text === 'string' ? text : text.en);

function needsOf(snapshot: Snapshot, project: string, slugs: string[], now: number): Need[] {
  const found = new Map<string, Found>();
  const add = (kind: Need['kind'], slug: string, t: { id: string; title: string }, since: string | null, order: string | null, why?: Text) => {
    const key = ticketKey(slug, t.id), id = `${kind}:${key}`;
    if (found.has(id)) return;
    found.set(id, { need: { id, kind, ticket: key, title: t.title || t.id, since, ...(why ? { why } : {}) }, order: since || order || '~' });
  };

  for (const slug of slugs) {
    const block = snapshot.projects[slug];
    for (const t of block.tickets) {
      if (t.approval?.state === 'pending') {
        const kind = t.approval.kind || 'design';
        const own = projectGate(block, kind);
        add('gate', slug, t, t.approval.at ?? null, t.updated_at, own
          ? { en: `${inEnglish(own)}: the agent is waiting`, vi: `${typeof own === 'string' ? own : own.vi}: phiên đang chờ bạn` }
          : { en: `${kind} checkpoint: the agent is waiting`, vi: `Cổng ${kind}: phiên đang chờ bạn` });
      }
      if (t.floor?.state !== 'stuck') continue;
      const workers = (snapshot.workers ?? []).filter(w => w.project === slug && w.ticket === t.id);
      /* a stuck Team worker is its lead's to try first */
      const blocked = t.status === 'blocked' || t.run?.status === 'blocked';
      if (workers.some(w => w.via === 'orca') && !blocked && !leadGone(snapshot, block, t, now)) continue;
      const why = t.floor.why ?? workers.find(w => w.stuck)?.stuck?.why;
      add('stuck', slug, t, t.floor.since, t.updated_at, why);
    }
  }

  const items = planItems(snapshot, project);
  const q = needsYou(items);
  const titled = (i: PlanItem) => ({ id: i.p.id, title: i.t.title || i.p.title });
  const title = new Map(items.map(i => [ticketKey(i.project, i.p.id), i.p.title]));
  /* blocked tickets that are off the floor (parents, milestones) still need a person */
  for (const i of q.blocked) add('stuck', i.project, titled(i), i.t.floor?.since ?? null, i.t.updated_at, { en: 'Marked blocked', vi: 'Đã đánh dấu bị chặn' });
  for (const i of q.undecided) add('decide', i.project, titled(i), null, i.t.created_at, i.p.loop?.target_outcome ?? undefined);
  for (const i of q.checks) add('check', i.project, titled(i), i.p.check_due ? `${i.p.check_due}T00:00:00Z` : null, i.t.updated_at, i.p.loop?.target_outcome ?? undefined);
  for (const i of q.mine) {
    const why = [title.get(ticketKey(i.project, i.p.phase)), i.p.due ? fmtDay(i.p.due) : ''].filter(Boolean).join(' · ');
    add('mine', i.project, titled(i), null, i.p.due || i.t.created_at, why || undefined);
  }

  return [...found.values()]
    .sort((a, b) => NEED_ORDER.indexOf(a.need.kind) - NEED_ORDER.indexOf(b.need.kind) || a.order.localeCompare(b.order))
    .map(f => f.need);
}

/* The one schedule the api serves today, in English only; any other value passes through. */
const SCHEDULE_VI: Record<string, string> = { 'Mondays 09:00': 'thứ Hai 09:00' };

/* a ticket status as the outcome of an upkeep round: [en, vi] */
const FIX_STATE: Record<string, [string, string]> = {
  done: ['done', 'đã xong'], in_review: ['waiting for you', 'đang chờ bạn'], blocked: ['stuck', 'bị kẹt'],
  in_progress: ['in progress', 'đang làm'], cancelled: ['cancelled', 'đã huỷ'], duplicate: ['duplicate', 'trùng việc khác'],
};

function upkeepOf(block: ProjectBlock | undefined): FactorySnapshot['upkeep'] {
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

/** How many things need the person, without translating the rest. */
export function needsCount(snapshot: Snapshot, project: string, connection: Connection): number {
  const at = Date.parse(snapshot.meta.generated_at || snapshot.meta.snapshot_at || '');
  return needsOf(snapshot, project, slugsIn(snapshot, project), connection === 'live' || Number.isNaN(at) ? Date.now() : at).length;
}

const slugsIn = (snapshot: Snapshot | null, project: string) =>
  Object.keys(snapshot?.projects ?? {}).filter(s => project === 'all' || s === project);

export function toContract(
  snapshot: Snapshot | null,
  project: string,
  { connection, now }: { connection: Connection; now: number },
): FactorySnapshot {
  const at = snapshot?.meta.generated_at || snapshot?.meta.snapshot_at || new Date(now).toISOString();
  /* a page that is not live speaks of the moment it was read */
  const asOf = connection === 'live' ? now : Date.parse(at);
  const slugs = slugsIn(snapshot, project);
  const factory = factoryOf(snapshot, project, at);
  const stage = (slug: string, id: string) => stageOn(factory.stages, snapshot?.projects[slug]?.factory?.stages, id);
  const block = project === 'all' ? undefined : snapshot?.projects[project];

  return {
    contract: CONTRACT, at, connection, factory,
    tickets: slugs.flatMap(slug => snapshot!.projects[slug].tickets.flatMap(t => (t.floor ? [{
      id: ticketKey(slug, t.id), ref: t.id, title: t.title || t.id,
      stage: stage(slug, t.floor.stage), state: t.floor.state, since: t.floor.since ?? null, ...(t.floor.gate ? { gate: t.floor.gate } : {}),
      size: t.size ?? undefined, team: t.assignee ?? undefined, pack: packOf(t),
    }] : []))),
    /* a session no project could be told of belongs to every view */
    workers: (snapshot?.workers ?? [])
      .filter((w: WorkerRow) => project === 'all' || w.project === project || !w.project)
      .map(w => ({
        id: w.id,
        ticket: w.ticket && w.project ? ticketKey(w.project, w.ticket) : null,
        stage: w.stage ? stage(w.project, w.stage) : null,
        harness: HARNESS[w.harness] ?? w.harness, model: w.model, via: w.via,
        activity: w.activity, stuck: w.stuck,
      })),
    needs: snapshot ? needsOf(snapshot, project, slugs, asOf) : [],
    flow: block?.flow ? { shipped: block.flow.shipped, lead: block.flow.lead, repair: block.flow.repair } : null,
    upkeep: upkeepOf(block),
    teams: (snapshot?.foremen ?? []).map(f => {
      const there = foremanLive(f, asOf) && !f.unreachable;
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
  createTicket(): void;
  spawnTeam(): void;
  retireTeam(id: string): void;
}

const READ: Action[] = ['open_need', 'open_ticket', 'teams'];
const WRITE: Action[] = ['pause', 'resume', 'cancel', 'upkeep_set', 'upkeep_run', 'spawn_team', 'retire_team', 'retry'];
const FOCUS: Record<string, string> = { gate: 'approval', stuck: 'stuck', decide: 'decide', check: 'actual' };

function capabilities(connection: Connection, hasProject: boolean): Action[] {
  if (connection === 'loading') return [];
  if (connection === 'static') return READ;
  if (connection === 'lost') return [...READ, 'retry'];
  return [...READ, ...WRITE, ...(hasProject ? ['create_ticket' as const] : [])];
}

/** `in` names the ticket's owner without selecting that project: Back returns to every project's floor. */
function ticketHash(key: string, focus?: string): string {
  const [project, ticket] = splitKey(key);
  return `#/tickets/${encodeURIComponent(ticket)}?in=${encodeURIComponent(project)}${focus ? `&focus=${focus}` : ''}`;
}

export function makeHost(connection: Connection, hasProject: boolean, shell: Shell): Pick<Host, 'can' | 'onAction'> {
  const control = async (key: string, action: 'pause' | 'resume' | 'cancel') => {
    await controlTicket(...splitKey(key), action);
    shell.refresh();
  };
  const on: { [A in Action]?: (input: ActionInput[A]) => unknown } = {
    open_need: i => shell.go(ticketHash(i.ticket, FOCUS[i.kind])),
    open_ticket: i => shell.go(ticketHash(i.ticket)),
    pause: i => control(i.ticket, 'pause'),
    resume: i => control(i.ticket, 'resume'),
    cancel: i => control(i.ticket, 'cancel'),
    upkeep_set: async i => { await setUpkeep(shell.project(), i.on); shell.refresh(); },
    upkeep_run: async () => { await runUpkeep(shell.project()); shell.refresh(); },
    create_ticket: () => shell.createTicket(),
    spawn_team: () => shell.spawnTeam(),
    retire_team: i => shell.retireTeam(i.team),
    /* asked first, so a server that is still gone says why beside the button */
    retry: async () => { await fetchSnapshot(); shell.refresh(); },
  };
  return {
    can: capabilities(connection, hasProject),
    async onAction(name, input) {
      await (on[name] as ((i: object) => unknown) | undefined)?.(input);
    },
  };
}
