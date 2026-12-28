// Why a ticket is stuck, said at the top of its page, with the two ways on: a
// command to pick it up in a session, and handing it to a team.

import { useEffect, useRef, useState } from 'react';
import { TriangleAlert } from 'lucide-react';
import type { Snapshot, TicketDetail, TicketSummary } from '../../lib/data';
import { formatDate, formatRelative } from '../../lib/format';
import { SETTLED } from '../../lib/plan';
import { Button } from '../../components/Button';
import { useControlPlane } from '../../contexts/ControlContext';
import { AssignRow } from './Assign';
import { reveal } from './focus';

export interface Stuck { why: string; note: string; since: string | null }

/** The floor says stuck, or somebody marked it blocked (a parent is off the floor). */
export function stuckOf(detail: TicketDetail, summary: TicketSummary | undefined): Stuck | null {
  const floor = summary?.floor;
  const run = detail.checkpoint ?? summary?.run;
  if (SETTLED.has(detail.status) || detail.control?.state === 'cancelled') return null;
  const blocked = detail.status === 'blocked' || run?.status === 'blocked';
  if (floor?.state !== 'stuck' && !blocked) return null;
  const note = run?.note ?? '';
  const why = floor?.why || (run?.status === 'blocked' && note) || 'Marked blocked';
  return {
    why,
    note: note === why ? '' : note,
    since: (floor?.state === 'stuck' ? floor.since : run?.updated_at) ?? detail.updated_at,
  };
}

/* A Dispatch id has a dot in it; a session id never does, and only a session can be attached. */
const SESSION_ID = /^[A-Za-z0-9_-]+$/;

function commandFor(snapshot: Snapshot, project: string, ticket: string) {
  const workers = (snapshot.workers ?? []).filter(w => w.ticket === ticket && (!w.project || w.project === project));
  const session = [...workers.filter(w => w.stuck), ...workers].find(w => SESSION_ID.test(w.id))?.id
    ?? snapshot.sessions?.sessions?.find(s => s.ticket === ticket)?.id;
  if (session) return { text: `eval "$(bbs ticket session attach ${session})"`, hint: 'Run this in a terminal to pick up the ticket as that session.' };
  if (workers.some(w => w.via === 'orca')) return null;
  return { text: `/bbs:autopilot ${ticket}`, hint: 'No session is left to join. In a coding agent, this resumes the ticket from its last checkpoint.' };
}

export function StuckCallout({
  snapshot,
  project,
  detail,
  stuck,
  ask,
  onAsked,
}: {
  snapshot: Snapshot;
  project: string;
  detail: TicketDetail;
  stuck: Stuck;
  /** `?focus=stuck`: land on the command. */
  ask: boolean;
  onAsked: () => void;
}) {
  const { announce } = useControlPlane();
  const section = useRef<HTMLElement>(null);
  const code = useRef<HTMLElement>(null);
  const [copied, setCopied] = useState('');
  const command = commandFor(snapshot, project, detail.id);

  useEffect(() => {
    if (!ask) return;
    document.documentElement.scrollTop = 0;
    reveal(section.current!, section.current!.querySelector<HTMLElement>('[data-copy]'));
    onAsked();
  }, [ask, onAsked]);

  const copy = async () => {
    if (!command) return;
    try {
      await navigator.clipboard.writeText(command.text);
      setCopied(command.text);
      announce('Command copied');
    } catch {
      window.getSelection()?.selectAllChildren(code.current!);
      announce('Could not copy. The command is selected.');
    }
  };

  return (
    <section
      ref={section}
      aria-label="Stuck"
      data-focus-home="self"
      tabIndex={-1}
      style={{
        border: '1px solid var(--status-blocked-text)',
        borderRadius: 'var(--radius-md)',
      }}
    >
      <div
        className="flex items-start gap-3 px-4 py-3"
        style={{ backgroundColor: 'var(--status-blocked-bg)', color: 'var(--status-blocked-text)', borderRadius: 'var(--radius-md)' }}
      >
        <TriangleAlert size={20} aria-hidden="true" className="shrink-0" style={{ marginTop: 2 }} />
        <div className="min-w-0" style={{ overflowWrap: 'anywhere' }}>
          <h2 className="text-xs font-semibold">
            Stuck
            {stuck.since && <> · <span title={formatDate(stuck.since)}>{formatRelative(stuck.since)}</span></>}
          </h2>
          <p className="text-base font-medium whitespace-pre-wrap">{stuck.why}</p>
          {stuck.note && <p className="text-sm mt-1 whitespace-pre-wrap">Run note: {stuck.note}</p>}
        </div>
      </div>
      <div className="flex items-center gap-2 flex-wrap px-4 py-3">
        {command ? (
          <>
            {/* One primary button to a page: a pending approval has it. */}
            <Button size="lg" variant={detail.approval?.state === 'pending' ? undefined : 'primary'} data-copy onClick={copy}>
              {copied === command.text ? 'Copied' : 'Copy command'}
            </Button>
            <code ref={code} className="font-mono text-xs min-w-0" style={{ overflowWrap: 'anywhere' }}>{command.text}</code>
          </>
        ) : (
          <span className="text-sm">A team worker holds this ticket, with no session to join.</span>
        )}
        <div className="ml-auto">
          <AssignRow project={project} ticket={detail.id} assignee={detail.assignee} foremen={snapshot.foremen ?? []} asButton />
        </div>
        {command && <p className="w-full text-xs" style={{ color: 'var(--text-secondary)' }}>{command.hint}</p>}
      </div>
    </section>
  );
}
