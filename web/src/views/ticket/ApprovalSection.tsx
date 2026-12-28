// The design checkpoint, or a gate the project adds, at the top of the ticket. The buttons live in
// ApprovalPanel, under the rubric and the documents, because approving from a
// banner is exactly the unread rubber stamp that panel was built to prevent —
// so this opens the panel right here instead of carrying a decision of its own.

import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { ShieldQuestion } from 'lucide-react';
import type { TicketDetail } from '../../lib/data';
import { formatDate, formatRelative } from '../../lib/format';
import { Button } from '../../components/Button';
import { ApprovalPanel } from '../ApprovalPanel';
import { reveal } from './focus';

const OUTCOME: Record<string, string> = { approved: 'approved', redirected: 'sent back', dropped: 'dropped' };

export function ApprovalSection({
  project,
  detail,
  gate,
  ask,
  onAsked,
}: {
  project: string;
  detail: TicketDetail;
  /** The name of the project's own gate this approval asks at. */
  gate: string | null;
  /** `?focus=approval`: open the review and land at its start. Not on Approve: Enter twice from
   *  the floor would then approve a design nobody read. */
  ask: boolean;
  onAsked: () => void;
}) {
  const approval = detail.approval;
  const section = useRef<HTMLElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  // Open when the page was opened on a pending checkpoint. One that arrives
  // while the human is reading something else stays folded, so it does not push
  // their page away.
  const [open, setOpen] = useState(() => approval?.state === 'pending');
  const [jump, setJump] = useState(false);

  // Another page can answer while a note is half written here. Keep the form,
  // and say so, until the text is gone.
  const [shown, setShown] = useState(approval);
  useLayoutEffect(() => {
    const typed = [...section.current?.querySelectorAll('textarea') ?? []].some(t => t.value.trim());
    if (approval?.state === 'pending' || !typed) setShown(approval);
  }, [approval]);
  const held = shown?.state === 'pending' && approval?.state !== 'pending';

  useEffect(() => {
    if (!ask || !shown) return;
    if (!open) {
      setOpen(true);
      return;
    }
    document.documentElement.scrollTop = 0;
    reveal(panel.current!);
    onAsked();
  }, [ask, open, shown, onAsked]);

  useEffect(() => {
    if (!jump || !open) return;
    panel.current!.scrollIntoView?.({ block: 'start' });
    reveal(panel.current!);
    setJump(false);
  }, [jump, open]);

  if (!shown) return null;
  const pending = shown.state === 'pending';
  if (!pending && !open) return null;
  const release = shown.kind === 'release';
  const name = gate ?? (release ? 'Release go' : 'Design checkpoint');
  const asks = gate ? 'asks for your go' : release ? 'asked for the release go' : 'published a plan for review';

  return (
    <section
      ref={section}
      aria-label="Approval"
      data-focus-home="self"
      tabIndex={-1}
      style={{
        border: '1px solid var(--accent)',
        borderRadius: 'var(--radius-md)',
      }}
    >
      <div
        className="flex items-center justify-between gap-3 flex-wrap px-4 py-3"
        style={{ backgroundColor: 'var(--accent-bg-subtle)', borderRadius: 'var(--radius-md)' }}
      >
        <div className="flex items-center gap-3 min-w-0">
          <ShieldQuestion size={20} aria-hidden="true" className="shrink-0" style={{ color: 'var(--accent)' }} />
          <div className="min-w-0">
            <h2 className="text-sm font-medium" style={{ color: 'var(--text-primary)' }}>
              {name}
              {held ? ' — answered elsewhere' : pending ? ' — waiting on you' : ` — ${OUTCOME[shown.state] ?? shown.state}`}
            </h2>
            <div className="text-xs mt-0.5" style={{ color: 'var(--text-secondary)' }}>
              {shown.requested_by || 'a worker'} {asks}
              {shown.at && (
                <>
                  {' · '}
                  <span title={formatDate(shown.at)}>{formatRelative(shown.at)}</span>
                </>
              )}
            </div>
          </div>
        </div>
        {pending && !held && (
          <Button size="lg" variant={open ? 'secondary' : 'primary'} onClick={() => { setOpen(true); setJump(true); }}>
            {gate || release ? 'Review' : 'Review the design'}
          </Button>
        )}
      </div>

      {held && (
        <div role="alert" className="flex items-center justify-between gap-3 flex-wrap px-4 py-2 text-sm" style={{ color: 'var(--status-blocked-text)' }}>
          <span>
            {approval?.resolved
              ? `Answered elsewhere: ${OUTCOME[approval.resolved.outcome] ?? approval.resolved.outcome} by ${approval.resolved.actor || 'unknown'}.`
              : 'This checkpoint is no longer pending.'}{' '}
            Your text is still here so you can copy it.
          </span>
          <Button size="lg" onClick={() => setShown(approval)}>Show the current state</Button>
        </div>
      )}

      {open && (
        <div ref={panel} role="region" aria-label={gate || release ? 'Under review' : 'Design under review'} tabIndex={-1} className="px-4 pt-3" style={{ scrollMarginTop: 'calc(var(--head-h, 0px) + 64px)' }}>
          <ApprovalPanel
            project={project}
            ticket={detail.id}
            approval={shown}
            requirement={detail.requirement}
            plan={detail.plan}
            design={detail.design}
            prototype={detail.prototype}
            answered={held}
          />
        </div>
      )}
    </section>
  );
}
