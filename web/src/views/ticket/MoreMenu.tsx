// The ticket's rarer actions, behind one button: set the status, hand it to a
// team, delete it. Status and delete run the same calls as the list's bulk bar.

import { useRef, useState } from 'react';
import { MoreHorizontal } from 'lucide-react';
import { deleteTicket, setTicketStatus } from '../../lib/api';
import type { ForemanRow, TicketStatus } from '../../lib/data';
import { SETTABLE_STATUSES } from '../../lib/priority';
import { Button } from '../../components/Button';
import { ErrorBox } from '../../components/ErrorBox';
import { Field, inputStyle } from '../../components/Field';
import { Modal } from '../../components/Modal';
import { gateProps, useControlPlane, useMutation } from '../../contexts/ControlContext';
import { AssignList } from './Assign';
import { Popover } from './Popover';

export function MoreMenu({
  project,
  ticket,
  status,
  assignee,
  foremen,
  onDeleted,
}: {
  project: string;
  ticket: string;
  status: TicketStatus;
  assignee?: string | null;
  foremen: ForemanRow[];
  onDeleted: () => void;
}) {
  const { reason } = useControlPlane();
  const setting = useMutation();
  const deleting = useMutation();
  const [open, setOpen] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [picked, setPicked] = useState<TicketStatus | null>(null);
  const anchor = useRef<HTMLDivElement>(null);
  const value = picked ?? status;

  const apply = async () => {
    const ok = await setting.run(() => setTicketStatus(project, ticket, value), `${ticket} moved to ${value}`);
    if (ok) {
      setPicked(null);
      setOpen(false);
    }
  };

  const remove = async () => {
    if (await deleting.run(() => deleteTicket(project, ticket), `${ticket} deleted`)) onDeleted();
  };

  return (
    <div className="sm:relative" ref={anchor}>
      <Button
        size="lg"
        onClick={() => setOpen(o => !o)}
        aria-haspopup="dialog"
        aria-expanded={open}
        {...gateProps(reason)}
      >
        <MoreHorizontal size={14} aria-hidden="true" />
        More
      </Button>
      <Popover open={open} onClose={() => setOpen(false)} label="More actions" anchorRef={anchor} width={260}>
        <Field label="Status">
          {id => (
            <div className="flex gap-2">
              <select id={id} style={inputStyle} value={value} onChange={e => setPicked(e.target.value as TicketStatus)}>
                {!SETTABLE_STATUSES.includes(value) && <option value={value}>{value}</option>}
                {SETTABLE_STATUSES.map(s => <option key={s} value={s}>{s}</option>)}
              </select>
              <Button size="lg" onClick={apply} disabled={setting.pending || value === status} {...gateProps(reason)}>
                Set
              </Button>
            </div>
          )}
        </Field>
        {setting.error && <ErrorBox title="Could not set the status" body={setting.error} />}
        <div>
          <div className="font-medium" style={{ fontSize: 12, color: 'var(--text-secondary)', marginBottom: 4 }}>Team</div>
          <AssignList project={project} ticket={ticket} assignee={assignee} foremen={foremen} onDone={() => setOpen(false)} />
        </div>
        <div className="pt-2" style={{ borderTop: '1px solid var(--border-hairline)' }}>
          <Button
            size="lg"
            style={{ color: 'var(--status-blocked-text)' }}
            onClick={() => { setOpen(false); setConfirm(true); }}
            {...gateProps(reason)}
          >
            Delete ticket…
          </Button>
        </div>
      </Popover>

      <Modal
        open={confirm}
        onClose={() => setConfirm(false)}
        title={`Delete ${ticket}?`}
        actions={
          <>
            <Button size="lg" onClick={() => setConfirm(false)}>Keep it</Button>
            <Button size="lg" variant="primary" onClick={remove} disabled={deleting.pending}>
              {deleting.pending ? 'Deleting…' : 'Delete'}
            </Button>
          </>
        }
      >
        <p className="text-sm" style={{ color: 'var(--text-secondary)' }}>
          The ticket's folder — requirement, plan, handoffs, verdicts, evidence — moves to{' '}
          <code className="font-mono text-xs">~/.babysit/trash/</code>. It leaves the dashboard but stays on
          disk, so this is recoverable by hand.
        </p>
        <p className="text-sm" style={{ color: 'var(--text-secondary)' }}>
          Git branches and worktrees are <strong>not</strong> touched.
        </p>
        {deleting.error && <ErrorBox title="Could not delete" body={deleting.error} />}
      </Modal>
    </div>
  );
}
