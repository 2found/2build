// Planning views over the snapshot. The server derives every planning fact —
// placement, effective blockers, readiness, check dates — in
// internal/ticket/plan.go; these helpers only select and group tickets. Nothing
// here re-derives a blocker or a wave, so the board and `bbs ticket find`
// cannot disagree.

import { ticketKey, type Ticket } from './data';

export const SETTLED = new Set(['done', 'cancelled', 'duplicate']);

export function localToday(now = new Date()): string {
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  const d = String(now.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

/** 2026-12-02 → 02/12 (the founder's day/month reading order). */
export function fmtDay(d?: string | null): string {
  return d && d.length >= 10 ? `${d.slice(8, 10)}/${d.slice(5, 7)}` : '—';
}

export function fmtWindow(start?: string, due?: string): string {
  if (!start && !due) return '—';
  return `${fmtDay(start)} – ${fmtDay(due)}${due ? ' ' + due.slice(0, 4) : ''}`;
}

export interface Facets {
  product: string;
  milestone: string;
  phase: string;
  role: string;
  status: string;
  label: string;
}

export const NO_FACETS: Facets = { product: '', milestone: '', phase: '', role: '', status: '', label: '' };

export function applyFacets(tickets: Ticket[], f: Facets): Ticket[] {
  return tickets.filter(t =>
    (!f.product || t.product === f.product) &&
    (!f.milestone || t.milestone === f.milestone) &&
    (!f.phase || t.phase === f.phase) &&
    (!f.role || t.role === f.role) &&
    (!f.status || t.status === f.status) &&
    (!f.label || t.labels.includes(f.label)));
}

export function uniq(vals: (string | undefined)[]): string[] {
  return [...new Set(vals.filter((v): v is string => !!v))].sort();
}

export interface NeedsYou {
  /** An opportunity with a target outcome and no decision yet. */
  undecided: Ticket[];
  /** check_after_days passed with no actual recorded. */
  checks: Ticket[];
  /** Human-role work that can start now. */
  mine: Ticket[];
  blocked: Ticket[];
}

export function needsYou(tickets: Ticket[]): NeedsYou {
  const open = tickets.filter(t => !SETTLED.has(t.status) && t.control?.state !== 'cancelled');
  return {
    undecided: open.filter(t => !!t.loop?.target_outcome && !t.loop?.decision),
    checks: tickets.filter(t => t.check_overdue),
    mine: open.filter(t => t.kind === 'work' && t.role === 'human' && t.ready),
    blocked: open.filter(t => t.status === 'blocked'),
  };
}

export interface PhaseProgress {
  ticket: Ticket;
  done: number;
  total: number;
  late: boolean;
}

export interface MilestoneProgress {
  milestone: Ticket;
  phases: PhaseProgress[];
  workDone: number;
  workTotal: number;
  /** 0..1 of the window elapsed; null without a window. */
  elapsed: number | null;
}

function countDone(tickets: Ticket[]) {
  return tickets.filter(t => t.status === 'done').length;
}

/** `tickets` may span projects; `key` is the milestone's `ticketKey`. */
export function milestoneProgress(tickets: Ticket[], key: string, today: string): MilestoneProgress | null {
  const milestone = tickets.find(t => ticketKey(t.project, t.id) === key);
  if (!milestone) return null;
  const under = tickets.filter(t => t.project === milestone.project && t.milestone === milestone.id && t.id !== milestone.id);
  const work = under.filter(t => t.kind === 'work' && t.status !== 'cancelled');
  const phases = under
    .filter(t => t.kind === 'phase')
    .sort((a, b) => (a.start || a.title).localeCompare(b.start || b.title))
    .map(ticket => {
      const kids = work.filter(w => w.phase === ticket.id);
      return {
        ticket,
        done: countDone(kids),
        total: kids.length,
        late: !SETTLED.has(ticket.status) && !!ticket.due && ticket.due < today && countDone(kids) < kids.length,
      };
    });
  const { start, due } = milestone;
  let elapsed: number | null = null;
  if (start && due && due > start) {
    elapsed = Math.min(1, Math.max(0, (Date.parse(today) - Date.parse(start)) / (Date.parse(due) - Date.parse(start))));
  }
  return { milestone, phases, workDone: countDone(work), workTotal: work.length, elapsed };
}

/** Board columns: triage folds into backlog, the rarer rungs into their nearest. */
export const BOARD_COLUMNS = ['backlog', 'planned', 'in_progress', 'in_review', 'blocked', 'done'] as const;

export function boardColumn(status: string): (typeof BOARD_COLUMNS)[number] {
  switch (status) {
    case 'triage':
      return 'backlog';
    case 'decomposed':
      return 'in_progress';
    case 'cancelled':
    case 'duplicate':
      return 'done';
  }
  return (BOARD_COLUMNS as readonly string[]).includes(status) ? (status as (typeof BOARD_COLUMNS)[number]) : 'backlog';
}

// ─── Company loop (§7 baseline, CL4.3 decision log) ─────────────────────────

export const SCORE_METRICS = [
  ['revenue', 'Revenue'],
  ['active_users', 'Active users'],
  ['support_cases', 'Support cases'],
  ['cost', 'Hosting + AI cost'],
] as const;

type ScoreKey = (typeof SCORE_METRICS)[number][0];
type ScoreLike = { week: string; product: string } & { [K in ScoreKey]: number | null };

/** metric → value per week (in `weeks` order) for one product; null = not recorded. */
export function scoreGrid(rows: ScoreLike[], product: string, weeks: string[]): Record<ScoreKey, (number | null)[]> {
  const at = new Map(rows.filter(r => r.product === product).map(r => [r.week, r]));
  const out = {} as Record<ScoreKey, (number | null)[]>;
  for (const [k] of SCORE_METRICS) out[k] = weeks.map(w => at.get(w)?.[k] ?? null);
  return out;
}

/** product → hours per stage (in `stages` order) for one week. */
export function hoursGrid(rows: { week: string; product: string; stage: string; hours: number }[], week: string, stages: string[]) {
  const out = new Map<string, number[]>();
  for (const r of rows) {
    if (r.week !== week) continue;
    const i = stages.indexOf(r.stage);
    if (i < 0) continue;
    if (!out.has(r.product)) out.set(r.product, stages.map(() => 0));
    out.get(r.product)![i] += r.hours;
  }
  return [...out.entries()].sort(([a], [b]) => a.localeCompare(b));
}

const CSV_COLS = [
  'at', 'stage', 'opportunity_ref', 'decision', 'note', 'evidence_refs', 'target_outcome',
  'expected_delta', 'check_after_days', 'actual_delta', 'result', 'product', 'project', 'title', 'by', 'superseded',
] as const;

function csvCell(v: unknown): string {
  const s = Array.isArray(v) ? v.join(' ') : v == null ? '' : String(v);
  return /[",\n\r]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
}

/** The CL4.3 log as CSV — the same columns `bbs company log --csv` prints. */
export function decisionCsv(rows: Record<string, unknown>[]): string {
  return [CSV_COLS.join(','), ...rows.map(r => CSV_COLS.map(c => csvCell(r[c])).join(','))].join('\n') + '\n';
}
