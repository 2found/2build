// Which team holds the ticket: the value on the Overview tab, the button on the
// stuck callout and the list inside the More menu are the same choice.

import { useRef, useState } from 'react';
import { foremanLive, type ForemanRow } from '../../lib/data';
import { assignTicket } from '../../lib/api';
import { Button } from '../../components/Button';
import { ErrorBox } from '../../components/ErrorBox';
import { gateProps, useControlPlane, useMutation } from '../../contexts/ControlContext';
import { Popover } from './Popover';

export function AssignList({
  project,
  ticket,
  assignee,
  foremen,
  onDone,
}: {
  project: string;
  ticket: string;
  assignee?: string | null;
  foremen: ForemanRow[];
  onDone: () => void;
}) {
  const { reason } = useControlPlane();
  const { run, pending, error } = useMutation();

  // Assigning to a foreman that stopped beating would silently park the ticket
  // in an inbox nobody reads, so the list only offers live ones — plus whoever
  // holds it now, which must stay visible to be removable.
  const options = foremen.filter(f => foremanLive(f) || f.id === assignee);

  const choose = async (id: string) => {
    const ok = await run(
      () => assignTicket(project, ticket, id),
      id ? `${ticket} assigned to ${id}` : `${ticket} unassigned`,
    );
    if (ok) onDone();
  };

  return (
    <>
      {options.length === 0 ? (
        <div style={{ fontSize: 12, color: 'var(--text-secondary)' }}>
          No live teams. Start one from <a href="#/?tab=teams" style={{ color: 'var(--accent)' }}>Teams</a>.
        </div>
      ) : (
        <ul className="space-y-0.5">
          {options.map(f => (
            <li key={f.id}>
              <AssignOption
                label={f.id}
                selected={f.id === assignee}
                disabled={pending || !!reason}
                onClick={() => choose(f.id)}
              />
            </li>
          ))}
        </ul>
      )}
      {assignee && (
        <AssignOption label="Unassign" selected={false} disabled={pending || !!reason} onClick={() => choose('')} />
      )}
      {error && <ErrorBox title="Could not assign" body={error} />}
    </>
  );
}

/** Reads as a value (or as a button), opens the team list on click. */
export function AssignRow({
  project,
  ticket,
  assignee,
  foremen,
  asButton = false,
}: {
  project: string;
  ticket: string;
  assignee?: string | null;
  foremen: ForemanRow[];
  asButton?: boolean;
}) {
  const { reason } = useControlPlane();
  const [open, setOpen] = useState(false);
  const anchor = useRef<HTMLDivElement>(null);
  const trigger = {
    onClick: () => setOpen(o => !o),
    'aria-haspopup': 'dialog' as const,
    'aria-expanded': open,
    ...gateProps(reason),
  };

  return (
    <div className="relative" ref={anchor}>
      {asButton ? (
        <Button size="lg" {...trigger}>Assign</Button>
      ) : (
        <button
          type="button"
          className="font-mono text-left hover:underline min-h-6 max-[639px]:min-h-[44px]"
          style={{ color: assignee ? 'var(--accent)' : 'var(--text-secondary)' }}
          {...trigger}
        >
          {assignee || 'Unassigned'}
        </button>
      )}
      <Popover open={open} onClose={() => setOpen(false)} label="Assign team" anchorRef={anchor} width={240} side={asButton ? 'right' : 'left'}>
        <AssignList project={project} ticket={ticket} assignee={assignee} foremen={foremen} onDone={() => setOpen(false)} />
      </Popover>
    </div>
  );
}

function AssignOption({
  label,
  selected,
  disabled,
  onClick,
}: {
  label: string;
  selected: boolean;
  disabled: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      aria-pressed={selected}
      className="w-full text-left px-2 py-1 font-mono truncate max-[639px]:min-h-[44px]"
      style={{
        fontSize: 12,
        borderRadius: 'var(--radius-sm)',
        color: selected ? 'var(--accent)' : 'var(--text-primary)',
        backgroundColor: selected ? 'var(--accent-bg-subtle)' : 'transparent',
        cursor: disabled ? 'not-allowed' : 'pointer',
      }}
      onMouseEnter={e => { if (!selected) e.currentTarget.style.backgroundColor = 'var(--surface-hover)'; }}
      onMouseLeave={e => { if (!selected) e.currentTarget.style.backgroundColor = 'transparent'; }}
    >
      {label}
    </button>
  );
}
