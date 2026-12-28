// The ticket list's rows: one header, one row per ticket, and which columns show.

import { Flag, Circle } from 'lucide-react';
import { ControlChip } from '../../components/ControlChip';
import { DenseRow } from '../../components/DenseRow';
import { idWidth } from '../../components/PlanParts';
import { PriorityDot } from '../../components/PriorityDot';
import { StatusArc } from '../../components/StatusArc';
import type { Ticket, TicketStatus } from '../../lib/data';
import { formatRelative } from '../../lib/format';
import { derivePriority, STATUS_BUCKET } from '../../lib/priority';
import { ticketHref } from '../../lib/routes';
import { keyOf } from './Bulk';

export interface Columns {
  template: string;
  team: boolean;
  phase: boolean;
  updated: boolean;
}

/**
 * select | id | title | priority | status | team | phase | updated. A column
 * empty on every row shown is left out, and the id column takes the longest id
 * so none is cut. Below 768px only the columns that identify a ticket survive,
 * plus the checkbox: the control chip is in the title cell, so a paused ticket
 * never looks active on a phone.
 */
export function columnsFor(shown: Ticket[], narrow: boolean, phaseOf: (t: Ticket) => string | undefined): Columns {
  const id = idWidth(Math.max(0, ...shown.map(t => t.id.length)));
  const team = !narrow && shown.some(t => t.assignee);
  const phase = !narrow && shown.some(t => phaseOf(t));
  const template = ['28px', id, '1fr', '24px', '24px', team && '90px', phase && 'minmax(90px,160px)', !narrow && '90px']
    .filter(Boolean).join(' ');
  return { template, team, phase, updated: !narrow };
}

/** "Queued", with why, for a ticket waiting for an agent to take it; else ''. */
const queuedText = (t: Ticket) =>
  (t.line?.state === 'queued' ? ['Queued', t.line.why].filter(Boolean).join(' · ') : '');

export function ListHeader({
  cols,
  ids,
  selected,
  onToggleMany,
  canMutate,
  reason,
}: {
  cols: Columns;
  ids: string[];
  selected: ReadonlySet<string>;
  onToggleMany: (ids: string[], on: boolean) => void;
  canMutate: boolean;
  reason: string;
}) {
  const mine = ids.filter(id => selected.has(id)).length;
  const all = ids.length > 0 && mine === ids.length;
  return (
    <DenseRow columns={cols.template} header>
      <span className="flex items-center justify-center">
        <input
          type="checkbox"
          checked={all}
          // Some-but-not-all reads as a dash, so the box says "partly selected"
          // instead of "empty" while half the bucket is picked.
          ref={el => { if (el) el.indeterminate = mine > 0 && !all; }}
          disabled={!canMutate}
          title={reason || undefined}
          aria-label={all ? 'Deselect all' : 'Select all'}
          onChange={e => onToggleMany(ids, e.target.checked)}
        />
      </span>
      <HeaderCell>ID</HeaderCell>
      <HeaderCell>Title</HeaderCell>
      <HeaderCell role="img" aria-label="Priority">
        <Flag size={12} strokeWidth={1.75} aria-hidden="true" />
      </HeaderCell>
      <HeaderCell role="img" aria-label="Status">
        <Circle size={12} strokeWidth={1.75} aria-hidden="true" />
      </HeaderCell>
      {cols.team && <HeaderCell>Team</HeaderCell>}
      {cols.phase && <HeaderCell>Phase</HeaderCell>}
      {cols.updated && <HeaderCell>Updated</HeaderCell>}
    </DenseRow>
  );
}

function HeaderCell({ children, ...rest }: { children: React.ReactNode; role?: string; 'aria-label'?: string }) {
  return (
    <span
      {...rest}
      className="px-3 py-1 text-xs font-medium flex items-center"
      style={{ color: 'var(--text-muted)' }}
    >
      {children}
    </span>
  );
}

export function TicketRow({
  t,
  cols,
  project,
  phase,
  checked,
  onToggle,
  canMutate,
  reason,
}: {
  t: Ticket;
  cols: Columns;
  /** The project's name, when the list holds several. */
  project?: string;
  /** The title of the phase the ticket is planned in. */
  phase?: string;
  checked: boolean;
  onToggle: (key: string) => void;
  canMutate: boolean;
  reason: string;
}) {
  const priority = derivePriority(t);
  const href = ticketHref(t.project, t.id);
  return (
    <DenseRow
      columns={cols.template}
      tabIndex={0}
      role="group"
      selected={checked}
      onClick={() => { window.location.hash = href; }}
    >
      {/* The row navigates on click, so the checkbox has to stop the event or
          picking a ticket would leave the list for its detail page. */}
      <span className="flex items-center justify-center" onClick={e => e.stopPropagation()}>
        <input
          type="checkbox"
          checked={checked}
          disabled={!canMutate}
          title={reason || undefined}
          aria-label={`Select ${t.id}`}
          onChange={() => onToggle(keyOf(t))}
        />
      </span>
      <span className="px-3 min-w-0">
        <a
          href={href}
          className="font-mono text-xs hover:underline whitespace-nowrap block"
          style={{ color: 'var(--accent)' }}
          title={t.id}
          onClick={e => e.stopPropagation()}
        >
          {t.id}
        </a>
      </span>
      <span
        className="px-3 text-sm truncate min-w-0 flex items-center gap-1.5"
        style={{ color: 'var(--text-primary)' }}
        title={t.title || undefined}
      >
        {t.control && <ControlChip control={t.control} />}
        {project && <span className="shrink-0 text-xs" style={{ color: 'var(--text-muted)' }}>{project} ·</span>}
        <span className="truncate">
          {t.title || <span style={{ color: 'var(--text-muted)' }}>—</span>}
        </span>
      </span>
      <span className="flex items-center justify-center min-w-0">
        <PriorityDot priority={priority} />
      </span>
      <span className="flex items-center justify-center min-w-0" style={{ color: bucketTextVar(t.status) }}>
        <StatusArc status={t.status} />
      </span>
      {t.line?.state === 'queued' && !cols.updated && <span className="sr-only">{queuedText(t)}</span>}
      {cols.team && (
        <span className="px-3 font-mono text-xs truncate min-w-0" style={{ color: 'var(--text-secondary)' }} title={t.assignee ?? ''}>
          {t.assignee ?? '—'}
        </span>
      )}
      {cols.phase && (
        <span className="px-3 text-xs truncate min-w-0" style={{ color: 'var(--text-secondary)' }} title={phase}>
          {phase ?? '—'}
        </span>
      )}
      {cols.updated && (
        <span className="px-3 text-xs truncate min-w-0" style={{ color: 'var(--text-muted)' }} title={queuedText(t)}>
          {queuedText(t) || formatRelative(t.updated_at)}
        </span>
      )}
    </DenseRow>
  );
}

// Map a ticket status to the status-bucket text token (drives StatusArc currentColor)
function bucketTextVar(status: TicketStatus): string {
  return `var(--status-${STATUS_BUCKET[status]}-text)`;
}
