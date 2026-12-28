// The dashboard's data: `GET /api/snapshot` (schema 3), polled, and the shapes
// of one ticket. The history is read apart, by lib/log.ts.

import type { FactorySnapshot, Fig, Kind } from '../factory/contract';

export type TicketStatus =
  | 'triage' | 'backlog' | 'planned' | 'decomposed'
  | 'in_progress' | 'in_review' | 'blocked'
  | 'done' | 'cancelled' | 'duplicate'
  | 'unknown';

// A ticket record the server could not read. `ticket` is "" for a project folder.
export interface SnapshotWarning {
  project: string;
  ticket: string;
  reason: string;
}

// A human's override of the lifecycle, orthogonal to `status`. `prior_status`
// is the rung the ticket was on when the override landed, which is what makes
// resume/restore exact rather than a guess — so a control action never writes
// `status`, and `status` here is never the string "paused".
export interface TicketControl {
  state: 'paused' | 'cancelled';
  prior_status: TicketStatus | string;
  note: string;
  actor: string;
  at: string;
}

// The design checkpoint, published by a worker and answered here. `state` is
// the whole lifecycle: `pending` is a question waiting on a human, everything
// else is the answer it got. `resolved` is absent while pending.
// One comment anchored to a paragraph of a document or an element of the
// prototype. `anchor` locates it in the current render; `excerpt` is what the
// human pointed at, and is what still means something after a rewrite.
export interface ApprovalComment {
  id: string;
  target: 'requirement' | 'plan' | 'design' | 'prototype';
  anchor?: string;
  excerpt?: string;
  body: string;
  actor: string;
  at: string;
}

export interface TicketApproval {
  state: 'pending' | 'approved' | 'redirected' | 'dropped';
  kind: string;
  note: string;
  requested_by: string;
  // Absent on legacy/hand-written records — the copy guards on it rather than
  // printing the '—' empty marker mid-sentence.
  at?: string;
  comments?: ApprovalComment[];
  resolved?: {
    outcome: 'approved' | 'redirected' | 'dropped';
    actor: string;
    at: string;
    note: string;
  };
}

// The mock the approval is about. `html` is null when the file was too big to
// embed — the frame then has nothing to show and the tab link is the only way
// in, which the UI says out loud rather than rendering a blank box.
export interface TicketPrototype {
  path: string;
  bytes: number;
  html: string | null;
}

/** Where a ticket stands. Absent on a ticket that is off the floor. */
export interface TicketFloor {
  stage: string;
  state: FactorySnapshot['tickets'][number]['state'];
  since: string | null;
  /** The gate it waits at, when the project's line has it. */
  gate?: string;
  /** Only on a stuck ticket. */
  why?: string;
}

/** One running session or Team Dispatch. */
export interface WorkerRow {
  id: string;
  /** '' when no project could be told. */
  project: string;
  ticket: string | null;
  stage: string | null;
  harness: string;
  model: string | null;
  via: 'orca' | 'direct';
  /** Orca's own name for the session. */
  title?: string;
  /** The Orca terminal it can be shown in. */
  terminal?: string;
  /** It put a question to the person. */
  asks?: boolean;
  activity: { kind: Kind; at: string } | null;
  stuck: { since: string | null; why: string } | null;
  seen_at: string | null;
}

export interface UpkeepBlock {
  on: boolean;
  /** The time phrase only, e.g. "Mondays 09:00". */
  schedule: string;
  next?: string | null;
  running: boolean;
  last?: { ticket: string; title: string; at: string; status: string } | null;
  note?: string | null;
}

export type PlanKind = 'milestone' | 'phase' | 'work';
export type PlanRole = 'swe' | 'human' | 'marketing' | 'ops';
export const PLAN_ROLES: PlanRole[] = ['swe', 'human', 'marketing', 'ops'];
export const LOOP_STAGES = ['insight', 'product', 'marketing', 'operation'] as const;

export interface LoopDecision { value: 'go' | 'later' | 'drop'; at: string | null; by: string; note: string | null }
export interface LoopActual {
  delta: string; result: 'hit' | 'partial' | 'miss'; at: string; by: string;
  note: string | null; evidence_refs: string[];
}
export interface LoopBlock {
  stage?: string | null;
  target_outcome?: string | null;
  expected_delta?: string | null;
  check_after_days?: number | null;
  check_from?: string | null;
  evidence_refs?: string[];
  decision?: LoopDecision | null;
  actual?: LoopActual | null;
}

/** One ticket, one flat row. The server leaves empty values out; `load` fills
 *  the fields every view reads without asking. */
export interface Ticket {
  /** Stamped at load: the slug of the project that holds it. */
  project: string;
  id: string;
  title: string;
  status: TicketStatus;
  kind: PlanKind;
  parent?: string;
  children: string[];
  size?: string;
  /** The Team that holds it, not the role. */
  assignee?: string;
  branch?: string;
  role?: string;
  person?: string;
  product?: string;
  labels: string[];
  milestone?: string;
  /** The id of its phase ticket. */
  phase?: string;
  start?: string;
  due?: string;
  done_at?: string;
  created_at?: string;
  updated_at?: string;
  /** Effective blockers still open, worked out by the server. */
  blocked_by: string[];
  ready?: boolean;
  check_due?: string;
  check_overdue?: boolean;
  loop?: LoopBlock;
  /** No title, requirement or plan: left out unless a session is on it. */
  blank?: boolean;
  control?: TicketControl;
  /** Without comments in the snapshot; the detail has them. */
  approval?: TicketApproval;
  run?: { workflow: string; step: string; status: string; note?: string; updated_at: string };
  floor?: TicketFloor;
  /** Where the ticket is in the line to be picked up by an agent. */
  line?: { state: 'queued' | 'started' | 'taken'; at: string; auto?: boolean; session?: string; terminal?: string; why?: string };
}

// Where a sub-ticket sits in its parent's plan — index.json `origin`.
export interface TicketOrigin {
  type?: string | null;
  parent?: string | null;
  plan?: string | null;
  seed?: string | null;
  position?: string | null;
  design_doc?: string | null;
  [k: string]: unknown;
}

// Dependency edges from index.json `relations`.
export interface TicketRelations {
  blocked_by?: string[];
  blocks?: string[];
  duplicate_of?: string | null;
  related?: string[];
  [k: string]: unknown;
}

// Cross-repo peer from index.json `siblings[]` — mirrors internal/ticket.Sibling.
export interface SiblingRef {
  role?: string | null;
  repo?: string | null;
  ticket?: string | null;
}

export interface NamedFile {
  name: string;
  body: string;
}

export interface CheckpointRow {
  ticket: string;
  workflow: string;
  step: string;
  status: string;
  note: string;
  branch: string;
  head_sha?: string;
  updated_at: string;
}

export interface HistoryRow {
  ts: string;
  event: string;
  workflow?: string;
  step?: string;
  status?: string;
  note?: string;
  actor?: string;
  branch?: string;
  [k: string]: unknown;
}

// Repo row from manifest.yaml — the v1.18 identity anchor. One per repo
// the ticket touches (single-repo mode emits one entry; product-mode emits
// one per declared repository).
export interface ManifestRepo {
  name: string | null;
  branch: string | null;
  canonical: string | null;
  worktree: string | null;
  base: string | null;
  pushed: boolean;
}

// The project graph a decomposed ticket roots — `internal/ticket/dag.go`
// serialized as-is. The SPA groups and styles what it is given: it derives no
// edge, no wave and no state, so the wave a card sits in and the state on its
// label are the same values `bbs ticket dag` prints.
export type DagState = 'done' | 'running' | 'ready' | 'waiting' | 'not_found';

export interface DagNode {
  id: string;
  /** Title field, else the requirement H1. Absent before v-next servers. */
  title?: string;
  kind?: string;
  /** The ticket's parent id; for an outside node, its own parent. */
  parent: string;
  /** `origin.position` — the planner's intended order within the fan-out. */
  position: string;
  /** The raw lifecycle status; `state` is the graph-admission view of it. */
  status: string;
  qa: string;
  review_pr: string;
  children: string[];
  blocked_by: string[];
  blocks: string[];
  /** Dependency layer. Outside nodes carry -1: they are never layered. */
  wave: number;
  state: DagState;
  /** Reached by an edge but not a member of this subtree. */
  external: boolean;
  /** Referenced with no ticket record at all. */
  dangling: boolean;
}

export interface DagCounts {
  nodes: number;
  waves: number;
  ready: number;
  waiting: number;
  done: number;
  running: number;
  external: number;
  dangling: number;
}

export interface TicketDag {
  root: string;
  nodes: DagNode[];
  /** Node ids per wave, in render order; outside nodes are not in any wave. */
  waves: string[][];
  /** Each unorderable group, as the cycle it closes. */
  cycles: string[][];
  counts: DagCounts;
}

export interface TicketDetail extends Omit<Ticket, 'project'> {
  project_contract?: string | null;
  requirement: string | null;
  plan: string | null;
  design: string | null;
  report: string | null;
  prototype: TicketPrototype | null;
  manifest: string | null;
  repos: ManifestRepo[];
  checkpoint: CheckpointRow | null;
  history: HistoryRow[];
  handoffs: NamedFile[];
  verdicts: NamedFile[];
  // Per-skill categorical status parsed from verdicts/<skill>.md — same
  // alphabet as `bbs-ticket verdict-status`:
  // none | DONE | DONE_WITH_CONCERNS | BLOCKED | NEEDS_CONTEXT
  verdict_statuses: Record<string, string>;
  reviews: NamedFile[];
  evidence: string[];
  /** Sub-ticket provenance; non-null when this ticket was cut from a parent plan. */
  origin: TicketOrigin | null;
  /** Dependency edges: blocked_by / blocks / duplicate_of / related. */
  relations: TicketRelations | null;
  /** Cross-repo peers of the same logical ticket. */
  siblings: SiblingRef[];
  /**
   * The project graph, present only when this ticket decomposed into children.
   * Null on every leaf: the server sends a dag for a root or not at all.
   */
  dag: TicketDag | null;
}

// One ~/.babysit/foremen/<id>.yaml record. `assigned` is derived server-side
// from the tickets; liveness is NOT — the raw `heartbeat` stamp is graded at
// render time, since a snapshot that baked "live" in would keep claiming it
// long after the foreman died.
export interface ForemanRow {
  id: string;
  owner: string;
  project_dir: string;
  workspace_dir: string;
  workspace_ref: string;
  workspace_title: string;
  session: string;
  status: string;
  heartbeat: string;
  /** RFC3339 stamp of the last poke that could not be delivered; '' when reachable. */
  unreachable: string;
  assigned: number;
}

/** Mirrors internal/foreman.StaleAfter — no heartbeat within this window reads as dead. */
export const FOREMAN_STALE_MS = 10 * 60 * 1000;

export function foremanLive(f: ForemanRow, now = Date.now()): boolean {
  const t = Date.parse(f.heartbeat ?? '');
  return Number.isFinite(t) && now - t < FOREMAN_STALE_MS;
}

type Factory = FactorySnapshot['factory'];
/** A factory line as the server sends it: no clock in the body. */
export type FactoryBlock = Omit<Factory, 'check'> & { check: { problems: Factory['check']['problems'] } };

export interface Project {
  /** Filled at load: the folder's name, or the slug when two folders share one. */
  name: string;
  dir: string;
  /** Only when the project's own files are used or are broken; absent = `line`. */
  factory?: FactoryBlock;
  flow?: { shipped: Fig; lead: Fig & { untimed?: number }; repair: Fig };
  upkeep?: UpkeepBlock;
  /** The first open item of the project's list, as a request ready to send. */
  next?: string;
  tickets: Ticket[];
}

export interface Snapshot {
  schema: 3;
  version: string;
  /** Where the dashboard was started: the default when creating a ticket or a team. */
  home: { project: string; dir: string };
  /** Whether Orca, which runs the sessions, can be reached. */
  orca?: 'ready' | 'closed' | 'missing';
  /** The built-in factory. */
  line: FactoryBlock;
  projects: Record<string, Project>;
  workers: WorkerRow[];
  teams: ForemanRow[];
  warnings: SnapshotWarning[];
}

/** The tickets of one project, or of every one. */
export function ticketsIn(snapshot: Snapshot, project: string): Ticket[] {
  return project === 'all'
    ? Object.values(snapshot.projects).flatMap(p => p.tickets)
    : snapshot.projects[project]?.tickets ?? [];
}

/** A ticket's key across projects: ids repeat. Slugs hold no slash. */
export const ticketKey = (project: string, ticket: string) => `${project}/${ticket}`;

const folder = (dir = '') => dir.replace(/\/+$/, '').split('/').pop() ?? '';

/** Fills what the server leaves out, stamps each ticket with its project and
 *  drops blank records no session is on. Mutates and returns its argument. */
export function load(raw: unknown): Snapshot {
  const s = raw as Snapshot;
  s.home ??= { project: '', dir: '' };
  s.projects ??= {};
  s.workers ??= [];
  s.teams ??= [];
  s.warnings ??= [];
  const held = new Set(s.workers.flatMap(w => (w.ticket ? [ticketKey(w.project, w.ticket)] : [])));
  const folders = Object.values(s.projects).map(p => folder(p.dir));
  for (const [slug, p] of Object.entries(s.projects)) {
    const own = folder(p.dir);
    p.name = own && folders.indexOf(own) === folders.lastIndexOf(own) ? own : slug;
    p.tickets = (p.tickets ?? []).filter(t => !t.blank || held.has(ticketKey(slug, t.id)));
    for (const t of p.tickets) {
      t.project = slug;
      t.title ??= '';
      t.kind ??= 'work';
      t.children ??= [];
      t.labels ??= [];
      t.blocked_by ??= [];
    }
  }
  return s;
}

/** `null` when the server answers 304: what the caller holds is still true. */
export async function fetchSnapshot(etag: string, signal?: AbortSignal): Promise<{ snapshot: Snapshot; etag: string } | null> {
  const res = await fetch('/api/snapshot', {
    signal,
    headers: { Accept: 'application/json', ...(etag ? { 'If-None-Match': etag } : {}) },
  });
  if (res.status === 304) return null;
  if (!res.ok) throw new Error(`GET /api/snapshot failed: ${res.status} ${res.statusText}`);
  return { snapshot: load(await res.json()), etag: res.headers.get('ETag') ?? '' };
}
