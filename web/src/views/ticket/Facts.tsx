// The ticket's facts, one line each, beside its planning fields on Overview.

import type { ReactNode } from 'react';
import type { Ticket, TicketDetail } from '../../lib/data';
import { ticketHref } from '../../lib/routes';
import { formatDate, formatRelative } from '../../lib/format';
import { controlTone } from '../../components/ControlChip';
import { Tag } from '../../components/Tag';

const VERDICT_TONE: Record<string, 'ok' | 'warn' | 'err' | 'muted' | 'info' | 'accent'> = {
  DONE: 'ok',
  DONE_WITH_CONCERNS: 'warn',
  BLOCKED: 'err',
  NEEDS_CONTEXT: 'warn',
  none: 'muted',
};

const link = 'font-mono hover:underline';

function TicketLinks({ project, tickets, color = 'var(--accent)' }: { project: string; tickets: { id: string; status?: string }[]; color?: string }) {
  return (
    <span className="flex flex-wrap gap-x-3 gap-y-1">
      {tickets.map(t => (
        <span key={t.id} className="inline-flex items-center gap-1.5">
          <a href={ticketHref(project, t.id)} className={link} style={{ color }}>{t.id}</a>
          {t.status && <Tag status={t.status} />}
        </span>
      ))}
    </span>
  );
}

export function Facts({
  project,
  detail,
  running,
  childTickets,
  team,
}: {
  project: string;
  detail: TicketDetail;
  running: string | null;
  childTickets: Ticket[];
  team: ReactNode;
}) {
  const qa = detail.verdict_statuses['qa'] ?? 'none';
  const review = detail.verdict_statuses['review-pr'] ?? 'none';
  // The checkpoint's own status and note ride along with the step: `blocked`
  // is the word that explains a ticket sitting still, and the note is where
  // autopilot writes what it is blocked on.
  const cp = detail.checkpoint;
  // A freshly created ticket has a seeded checkpoint with no workflow yet.
  const step = cp?.workflow && cp?.step
    ? (
      <span title={cp.note || undefined}>
        {cp.workflow} / {cp.step}
        {cp.status && <span style={{ color: 'var(--text-secondary)' }}> · {cp.status}</span>}
      </span>
    )
    : '—';

  const rows: [string, ReactNode][] = [
    ['Status', <Tag status={detail.status} />],
    ['Step', step],
    ['Running', running ? <span className="font-mono">{running}</span> : '—'],
    ['Team', team],
    ['QA', <Tag tone={VERDICT_TONE[qa] ?? 'muted'}>{qa}</Tag>],
    ['Review', <Tag tone={VERDICT_TONE[review] ?? 'muted'}>{review}</Tag>],
    ['Size', detail.size ?? '—'],
    ['Updated', <span title={formatDate(detail.updated_at)}>{formatRelative(detail.updated_at)}</span>],
  ];
  if (detail.parent) rows.push(['Parent', <TicketLinks project={project} tickets={[{ id: detail.parent }]} />]);
  // The DAG edges the record carries: children resolved to live statuses so a
  // parent reads its fan-out at a glance, blocked_by names what is holding a
  // child back.
  if (childTickets.length > 0) rows.push(['Children', <TicketLinks project={project} tickets={childTickets} />]);
  const blockedBy = detail.relations?.blocked_by ?? [];
  if (blockedBy.length > 0) {
    rows.push(['Blocked by', <TicketLinks project={project} tickets={blockedBy.map(id => ({ id }))} color="var(--status-blocked-text)" />]);
  }
  if (detail.branch) rows.push(['Branch', <span className="font-mono">{detail.branch}</span>]);
  // Control keeps its own axis — a paused ticket is not a status.
  if (detail.control) {
    rows.push(['Control', (
      <span title={detail.control.at} style={{ color: controlTone(detail.control.state).fg }}>{detail.control.state}</span>
    )]);
  }

  return (
    <section
      aria-label="Facts"
      data-focus-home="self"
      tabIndex={-1}
      className="p-3 min-w-0"
      style={{ border: '1px solid var(--border-hairline)', borderRadius: 'var(--radius-md)' }}
    >
      <dl className="space-y-1.5 text-sm">
        {rows.map(([label, value]) => (
          <div key={label} className="flex gap-3 min-w-0">
            <dt className="text-xs shrink-0" style={{ color: 'var(--text-secondary)', width: 76, paddingTop: 2 }}>{label}</dt>
            <dd className="m-0 min-w-0" style={{ overflowWrap: 'anywhere' }}>{value}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
