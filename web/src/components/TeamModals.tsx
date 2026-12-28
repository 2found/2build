// The two dialogs of a team's life, shared by the Teams page and the factory floor.

import { useEffect, useState } from 'react';
import type { ForemanRow } from '../lib/data';
import { retireForeman, spawnForeman } from '../lib/api';
import { useMutation } from '../contexts/ControlContext';
import { Button } from './Button';
import { ErrorBox } from './ErrorBox';
import { Field, inputStyle } from './Field';
import { Modal } from './Modal';

// Retiring is reversible in the sense that a foreman can be spawned again, but
// it is not an undo: the record, its id and its Orca terminal all go. So the
// confirm names the two things the human cannot see from the row — what happens
// to the workspace, and which tickets stop moving.
export function RetireModal({
  foreman,
  openTickets,
  onClose,
}: {
  foreman: ForemanRow | null;
  openTickets: string[];
  onClose: () => void;
}) {
  const [keepWorkspace, setKeepWorkspace] = useState(false);
  const { run, pending, error } = useMutation();

  useEffect(() => {
    if (foreman) setKeepWorkspace(false);
  }, [foreman]);

  if (!foreman) return null;

  const submit = async () => {
    const ok = await run(
      () => retireForeman(foreman.id, keepWorkspace),
      `Retired ${foreman.id}`,
    );
    if (ok) onClose();
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={`Retire ${foreman.id}?`}
      actions={
        <>
          <Button size="lg" onClick={onClose}>Cancel</Button>
          <Button size="lg" variant="primary" onClick={submit} disabled={pending}>
            {pending ? 'Retiring…' : 'Retire'}
          </Button>
        </>
      }
    >
      <p className="text-sm" style={{ color: 'var(--text-secondary)' }}>
        Drops the foreman record. {foreman.workspace_title
          ? <>Its Orca terminal <span className="font-mono">{foreman.workspace_title}</span> closes unless you keep it.</>
          : <>It has no Orca terminal to close — it was registered, not spawned.</>}
      </p>

      {openTickets.length > 0 ? (
        <div className="mt-3">
          <p className="text-sm" style={{ color: 'var(--status-blocked-text)' }}>
            {openTickets.length === 1 ? 'One unfinished ticket is' : `${openTickets.length} unfinished tickets are`} assigned
            to it. Retiring leaves {openTickets.length === 1 ? 'it' : 'them'} assigned to a team that no longer
            exists, so nothing will dispatch {openTickets.length === 1 ? 'it' : 'them'} until you reassign:
          </p>
          <ul className="mt-1 font-mono text-xs" style={{ color: 'var(--text-secondary)' }}>
            {openTickets.map(id => <li key={id}>{id}</li>)}
          </ul>
        </div>
      ) : (
        <p className="mt-3 text-sm" style={{ color: 'var(--text-muted)' }}>
          No unfinished tickets are assigned to it — nothing is left stranded.
        </p>
      )}

      <label className="mt-4 flex items-center gap-2 text-sm" style={{ color: 'var(--text-secondary)' }}>
        <input
          type="checkbox"
          checked={keepWorkspace}
          onChange={e => setKeepWorkspace(e.target.checked)}
        />
        Keep the Orca terminal open
      </label>

      {error && <ErrorBox title="Retire failed" body={error} />}
    </Modal>
  );
}

// nanoid's alphabet, inlined rather than depended on: this is the only random
// id the SPA mints. 64 chars divides 256 evenly, so the byte fold is unbiased.
const ID_ALPHABET = 'useandom-26T198340PX75pxJACKVERYMINDBUSHWOLF_GQZbfghjklqvwyzrict';

// Every foreman gets its own name, so the default cannot be derived from the
// folder the way the CLI's `fm-<basename>` is: a second foreman in the same
// repo would collide with the first and the spawn would be refused.
function newForemanId(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(8));
  let s = '';
  for (const b of bytes) s += ID_ALPHABET[b % ID_ALPHABET.length];
  return `foremen-${s}`;
}

// The spawn form asks for the workspace folder, not a project: a foreman is
// bound to a folder, and the snapshot carries project *slugs* with no path to
// prefill from. A project select here would be a control that cannot fill in
// the field next to it. The one path the snapshot does carry is the server's
// own launch repo (meta.current_dir), which is the folder the human means in
// the common case — prefilled, and editable for the rest.
export function SpawnModal({ open, onClose, defaultDir }: { open: boolean; onClose: () => void; defaultDir: string }) {
  const [dir, setDir] = useState(defaultDir);
  const [id, setId] = useState(newForemanId);
  const { run, pending, error } = useMutation();

  // Re-seeded per opening, not per mount: the modal outlives one spawn, and a
  // second foreman must not inherit the id the first one just took.
  useEffect(() => {
    if (!open) return;
    setDir(defaultDir);
    setId(newForemanId());
  }, [open, defaultDir]);

  const submit = async () => {
    const ok = await run(() => spawnForeman(dir.trim(), id.trim()), `Team started in ${dir.trim()}`);
    if (ok) onClose();
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Start team"
      actions={
        <>
          <Button size="lg" onClick={onClose}>Cancel</Button>
          <Button size="lg" variant="primary" onClick={submit} disabled={pending || !dir.trim()}>
            {pending ? 'Spawning…' : 'Spawn'}
          </Button>
        </>
      }
    >
      <Field
        label="Workspace folder"
        hint="The repo checkout the team works in. An Orca terminal is created rooted here."
      >
        {fid => (
          <input
            id={fid}
            style={inputStyle}
            className="font-mono"
            value={dir}
            placeholder="/Users/you/workspace/project"
            onChange={e => setDir(e.target.value)}
          />
        )}
      </Field>
      <Field label="Team id" hint="Prefilled with a fresh name — rename it if you want one you'll recognize.">
        {fid => (
          <input
            id={fid}
            style={inputStyle}
            className="font-mono"
            value={id}
            placeholder="derived from the folder name when blank"
            onChange={e => setId(e.target.value)}
          />
        )}
      </Field>
      {/* Spawning fails for boring reasons — Orca not running, path missing —
          and the server's message is the fix, so it goes through verbatim. */}
      {error && <ErrorBox title="Spawn failed" body={error} />}
    </Modal>
  );
}
