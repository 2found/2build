// Acting on several tickets at once: the run and the bar over the list.

import { useCallback, useState } from 'react';
import { Button } from '../../components/Button';
import { ErrorBox } from '../../components/ErrorBox';
import { inputStyle } from '../../components/Field';
import { Modal } from '../../components/Modal';
import { gateProps, useControlPlane } from '../../contexts/ControlContext';
import { assignTicket, deleteTicket, setTicketStatus } from '../../lib/api';
import { ticketKey, type Ticket } from '../../lib/data';
import { SETTABLE_STATUSES } from '../../lib/priority';

/** How a selected row is known: ids repeat across projects. */
export const keyOf = (t: Ticket) => ticketKey(t.project, t.id);

interface BulkState {
  run: (ids: string[], each: (id: string) => Promise<unknown>, verb: string) => Promise<void>;
  /** "3 of 12" while applying; '' when idle. */
  progress: string;
  /** Per-ticket failures from the last run. */
  failures: { id: string; error: string }[];
}

/**
 * One bulk action = N per-ticket calls. There is no bulk endpoint on purpose:
 * partial failure is the normal case (one ticket paused by another tab, one
 * assignee that no longer exists), and a server-side loop would have to invent
 * its own protocol for reporting which of the twelve did not apply.
 */
export function useBulk(): BulkState {
  const { refresh, announce } = useControlPlane();
  const [progress, setProgress] = useState('');
  const [failures, setFailures] = useState<{ id: string; error: string }[]>([]);

  const run = useCallback(
    async (ids: string[], each: (id: string) => Promise<unknown>, verb: string) => {
      setFailures([]);
      const failed: { id: string; error: string }[] = [];
      // Sequential, not Promise.all: each of these takes a per-ticket lock and
      // appends to history, and a burst of parallel writes would spend its time
      // contending for locks it is about to release anyway.
      for (let i = 0; i < ids.length; i++) {
        setProgress(`${i + 1} of ${ids.length}`);
        try {
          await each(ids[i]);
        } catch (e: unknown) {
          failed.push({ id: ids[i], error: e instanceof Error ? e.message : String(e) });
        }
      }
      setProgress('');
      setFailures(failed);
      // Unconditional: a run that failed on the ninth ticket still moved the
      // first eight, and the list has to show that.
      refresh();
      const done = ids.length - failed.length;
      announce(
        failed.length === 0
          ? `${ids.length} ticket${ids.length === 1 ? '' : 's'} ${verb}`
          : `${done} of ${ids.length} ${verb}, ${failed.length} failed`,
      );
    },
    [refresh, announce],
  );

  return { run, progress, failures };
}

/**
 * The bulk action bar. Floats over the list while anything is selected — the
 * actions have to stay reachable from the bottom of a long list, and a bar that
 * pushed the layout would move the rows out from under the pointer that is
 * still selecting them.
 */
export function SelectionBar({
  tickets,
  foremen,
  bulk,
  onClear,
}: {
  /** The selected rows: each knows its project, which every write needs. */
  tickets: Ticket[];
  foremen: string[];
  bulk: BulkState;
  onClear: () => void;
}) {
  const { canMutate, reason } = useControlPlane();
  const [confirmDelete, setConfirmDelete] = useState(false);
  const busy = bulk.progress !== '';
  const ids = tickets.map(keyOf);

  // Nothing selected and nothing to report from the last run.
  if (ids.length === 0 && bulk.failures.length === 0) return null;

  const byKey = new Map(tickets.map(t => [keyOf(t), t]));
  /* a key that left the list during a run still names its project and ticket */
  const each = (call: (project: string, id: string) => Promise<unknown>) => (key: string) => {
    const t = byKey.get(key)!;
    return call(t.project, t.id);
  };

  const applyStatus = (status: string) =>
    bulk.run(ids, each((p, id) => setTicketStatus(p, id, status)), `moved to ${status}`);

  const applyAssignee = (foreman: string) =>
    bulk.run(ids, each((p, id) => assignTicket(p, id, foreman)), foreman ? `assigned to ${foreman}` : 'unassigned');

  const applyDelete = async () => {
    setConfirmDelete(false);
    await bulk.run(ids, each(deleteTicket), 'deleted');
    onClear();
  };

  return (
    <>
      <div
        className="fixed left-0 right-0 flex justify-center px-4 z-40"
        style={{ bottom: 16, pointerEvents: 'none' }}
      >
        <div
          className="flex flex-wrap items-center gap-2 px-3 py-2"
          style={{
            pointerEvents: 'auto',
            maxWidth: '100%',
            backgroundColor: 'var(--surface-elevated)',
            border: '1px solid var(--border-emphasis)',
            borderRadius: 'var(--radius-lg)',
            boxShadow: 'var(--shadow-popover)',
          }}
        >
          <span className="text-xs font-medium whitespace-nowrap" style={{ color: 'var(--text-primary)' }}>
            {busy ? `Applying ${bulk.progress}…` : `${ids.length} selected`}
          </span>

          {/* Both selects act on change and reset to their placeholder, so the
              control never claims to display a shared value the selection does
              not actually have. */}
          <select
            aria-label="Set status"
            style={{ ...inputStyle, width: 'auto', fontSize: 12 }}
            value=""
            disabled={busy || !canMutate || ids.length === 0}
            title={reason || undefined}
            onChange={e => { if (e.target.value) applyStatus(e.target.value); e.target.value = ''; }}
          >
            <option value="">Status…</option>
            {SETTABLE_STATUSES.map(s => <option key={s} value={s}>{s}</option>)}
          </select>

          <select
            aria-label="Set assignee"
            style={{ ...inputStyle, width: 'auto', fontSize: 12 }}
            value=""
            disabled={busy || !canMutate || ids.length === 0}
            title={reason || undefined}
            onChange={e => { if (e.target.value) applyAssignee(e.target.value === '__none__' ? '' : e.target.value); e.target.value = ''; }}
          >
            <option value="">Assign…</option>
            <option value="__none__">Unassigned</option>
            {foremen.map(f => <option key={f} value={f}>{f}</option>)}
          </select>

          {/* Plain button + a confirm that carries the weight — the same shape
              Retire uses, rather than a fourth Button variant for one caller. */}
          <Button
            disabled={busy || !canMutate || ids.length === 0}
            {...gateProps(reason)}
            onClick={() => setConfirmDelete(true)}
          >
            Delete
          </Button>
          <Button onClick={onClear} disabled={busy}>Clear</Button>
        </div>
      </div>

      {/* Failures outlive the bar's busy state: the whole point is to say which
          of the twelve did not apply, after the other eleven already did. */}
      {bulk.failures.length > 0 && (
        <div className="fixed left-0 right-0 flex justify-center px-4 z-40" style={{ bottom: 68 }}>
          <div style={{ maxWidth: 560 }}>
            <ErrorBox
              title={`${bulk.failures.length} ticket${bulk.failures.length === 1 ? '' : 's'} could not be changed`}
              body={bulk.failures.map(f => `${f.id}: ${f.error}`).join('\n')}
            />
          </div>
        </div>
      )}

      <Modal
        open={confirmDelete}
        onClose={() => setConfirmDelete(false)}
        title={`Delete ${ids.length} ticket${ids.length === 1 ? '' : 's'}?`}
        actions={
          <>
            <Button size="lg" onClick={() => setConfirmDelete(false)}>Cancel</Button>
            <Button size="lg" variant="primary" onClick={applyDelete}>
              Delete {ids.length}
            </Button>
          </>
        }
      >
        <p className="text-sm" style={{ color: 'var(--text-secondary)' }}>
          Each ticket's folder — requirement, plan, handoffs, verdicts, evidence —
          moves to <code className="font-mono text-xs">~/.babysit/trash/</code>. It
          leaves the dashboard but stays on disk, so this is recoverable by hand.
        </p>
        <p className="text-sm" style={{ color: 'var(--text-secondary)' }}>
          Git branches and worktrees are <strong>not</strong> touched.
        </p>
        <p className="font-mono text-xs" style={{ color: 'var(--text-muted)' }}>
          {tickets.map(t => t.id).join(' ')}
        </p>
      </Modal>
    </>
  );
}
