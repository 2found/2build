// Control — the human's override on the ticket. Every action here is
// reversible, and the copy says which one undoes which.

import { useCallback, useRef, useState } from 'react';
import { controlTicket, type ControlAction } from '../../lib/api';
import type { TicketControl } from '../../lib/data';
import { formatRelative } from '../../lib/format';
import { Button } from '../../components/Button';
import { ErrorBox } from '../../components/ErrorBox';
import { Field, inputStyle } from '../../components/Field';
import { Modal } from '../../components/Modal';
import { controlTone } from '../../components/ControlChip';
import { gateProps, useControlPlane, useMutation } from '../../contexts/ControlContext';
import { Popover } from './Popover';

const UNDONE: Record<ControlAction, string> = {
  pause: 'paused',
  cancel: 'cancelled',
  resume: 'resumed',
  restore: 'restored',
};

function useControlAction(project: string, ticket: string) {
  const { run, pending, error } = useMutation();
  const act = useCallback(
    (action: ControlAction, note = '') =>
      run(() => controlTicket(project, ticket, action, note), `${ticket} ${UNDONE[action]}`),
    [run, project, ticket],
  );
  return { act, pending, error };
}

/**
 * The banner is what makes reversibility legible: the undo action sits inside
 * the same box as the state, and the cancel copy names the rung it restores to.
 */
export function ControlBanner({
  project,
  ticket,
  control,
  workerRunning,
}: {
  project: string;
  ticket: string;
  control: TicketControl;
  workerRunning: boolean;
}) {
  const tone = controlTone(control.state);
  const { reason } = useControlPlane();
  const { act, pending, error } = useControlAction(project, ticket);
  const cancelled = control.state === 'cancelled';

  return (
    <div
      className="p-3"
      data-focus-home="control"
      tabIndex={-1}
      style={{
        backgroundColor: tone.bg,
        border: '1px solid var(--border-hairline)',
        borderRadius: 'var(--radius-md)',
      }}
    >
      <div className="flex items-start justify-between gap-3 flex-wrap">
        <div className="text-sm min-w-0" style={{ color: 'var(--text-primary)' }}>
          <div>
            <span className="font-mono capitalize font-semibold" style={{ color: tone.fg }}>
              <span aria-hidden="true">▮ </span>{control.state}
            </span>
            <span style={{ color: 'var(--text-secondary)' }}> · by </span>
            <span className="font-medium">{control.actor || 'unknown'}</span>
            <span style={{ color: 'var(--text-secondary)' }}> · </span>
            <span title={control.at} style={{ color: 'var(--text-secondary)' }}>{formatRelative(control.at)}</span>
            {control.note && (
              <span style={{ color: 'var(--text-secondary)' }}> — “{control.note}”</span>
            )}
          </div>
          {cancelled && (
            <div className="mt-1 text-xs" style={{ color: 'var(--text-secondary)' }}>
              Nothing was deleted; files, history, and branch are intact.
            </div>
          )}
          {workerRunning && (
            <div className="mt-1 text-xs" style={{ color: 'var(--text-secondary)' }}>
              A worker is still running for this ticket; it will finish its current pass.
            </div>
          )}
        </div>
        <Button
          size="lg"
          onClick={() => act(cancelled ? 'restore' : 'resume')}
          disabled={pending}
          {...gateProps(reason)}
        >
          {/* Naming the rung is the point — but the rung is whichever one the
              cancel interrupted, not always `planned`. */}
          {cancelled ? `Restore to ${control.prior_status || 'its status'}` : 'Resume'}
        </Button>
      </div>
      {error && <div className="mt-2"><ErrorBox title="Could not update this ticket" body={error} /></div>}
    </div>
  );
}

export function ControlActions({
  project,
  ticket,
  status,
  control,
}: {
  project: string;
  ticket: string;
  status: string;
  control?: TicketControl | null;
}) {
  const { reason } = useControlPlane();
  const { act, pending, error } = useControlAction(project, ticket);
  const [pauseOpen, setPauseOpen] = useState(false);
  const [cancelOpen, setCancelOpen] = useState(false);
  const [note, setNote] = useState('');
  const pauseAnchor = useRef<HTMLDivElement>(null);

  const cancelled = control?.state === 'cancelled';

  const pause = async () => {
    if (await act('pause', note.trim())) {
      setPauseOpen(false);
      setNote('');
    }
  };

  const cancel = async () => {
    if (await act('cancel')) setCancelOpen(false);
  };

  return (
    <>
      {/* The action that failed keeps its message next to it; the banner and
          the popovers each own theirs, so this covers the bare header clicks. */}
      {error && !pauseOpen && !cancelOpen && (
        <span
          className="truncate"
          style={{ fontSize: 12, color: 'var(--status-blocked-text)', maxWidth: 220 }}
          title={error}
        >
          {error}
        </span>
      )}

      {/* One at a time: `control` is a single field, so a paused ticket has no
          cancel to offer — the server rejects it. The pair swaps to whichever
          undo the state actually has. An open pause note stays open even when
          another page sets a control meanwhile, so the typed text is not lost. */}
      {control && !pauseOpen ? (
        <Button
          size="lg"
          onClick={() => act(cancelled ? 'restore' : 'resume')}
          disabled={pending}
          {...gateProps(reason)}
        >
          {cancelled ? 'Restore' : 'Resume'}
        </Button>
      ) : (
        <>
          <div className="sm:relative" ref={pauseAnchor}>
            <Button
              size="lg"
              onClick={() => setPauseOpen(o => !o)}
              aria-haspopup="dialog"
              aria-expanded={pauseOpen}
              {...gateProps(reason)}
            >
              Pause
            </Button>
            <Popover
              open={pauseOpen}
              onClose={() => setPauseOpen(false)}
              label="Pause ticket"
              anchorRef={pauseAnchor}
              width={280}
            >
              <Field label="Note" hint="Optional — why it is paused, for whoever finds it next.">
                {id => (
                  <textarea
                    id={id}
                    rows={3}
                    style={{ ...inputStyle, resize: 'vertical' }}
                    value={note}
                    onChange={e => setNote(e.target.value)}
                  />
                )}
              </Field>
              {error && <ErrorBox title="Could not pause" body={error} />}
              <div className="flex justify-end gap-2">
                <Button onClick={() => setPauseOpen(false)}>Cancel</Button>
                <Button variant="primary" onClick={pause} disabled={pending}>
                  {pending ? 'Pausing…' : 'Pause'}
                </Button>
              </div>
            </Popover>
          </div>

          <Button size="lg" onClick={() => setCancelOpen(true)} {...gateProps(reason)}>
            Cancel
          </Button>
        </>
      )}

      <Modal
        open={cancelOpen}
        onClose={() => setCancelOpen(false)}
        title={`Cancel ${ticket}?`}
        actions={
          <>
            <Button size="lg" onClick={() => setCancelOpen(false)}>Keep working</Button>
            <Button size="lg" variant="primary" onClick={cancel} disabled={pending}>
              {pending ? 'Cancelling…' : 'Cancel ticket'}
            </Button>
          </>
        }
      >
        <p className="text-sm" style={{ color: 'var(--text-secondary)' }}>
          This stops the team lead from dispatching {ticket}. It does not delete the ticket, its
          files, or its branch, and an in-flight worker is left alone. You can restore it to{' '}
          <span className="font-mono">{status}</span> at any time.
        </p>
        {error && <ErrorBox title="Could not cancel" body={error} />}
      </Modal>
    </>
  );
}
