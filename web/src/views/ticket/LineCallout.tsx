// Where a ticket stands with the agents, and the one thing a person can do
// about it: have one start, or take the finished work.

import { useState } from 'react';
import { Button } from '../../components/Button';
import { ErrorBox } from '../../components/ErrorBox';
import { gateProps, useControlPlane, useMutation } from '../../contexts/ControlContext';
import { showSession, startTicket, takeTicket } from '../../lib/api';
import type { Snapshot, Ticket } from '../../lib/data';
import { offersOf } from '../../lib/factory';

export function LineCallout({ snapshot, ticket: t }: { snapshot: Snapshot; ticket: Ticket }) {
  const { reason } = useControlPlane();
  const { run, pending, error } = useMutation();
  const [auto, setAuto] = useState(false);
  const offer = offersOf(snapshot, t, Date.now())[0];
  const terminal = snapshot.workers.find(w => w.project === t.project && w.ticket === t.id && w.terminal)?.terminal;
  const queued = t.line?.state === 'queued';
  if (!offer && !terminal) return null;

  const off = { disabled: pending, ...gateProps(reason) };
  const say = offer === 'take' ? ['Finished', 'Try it. If it is right, an agent commits it; a release also puts it in front of your users.']
    : queued ? ['In line', `It starts by itself when the project's folder is free${t.line?.why ? `: ${t.line.why}` : ''}.`]
    : offer === 'start' ? ['No agent has this', auto ? 'It is built without asking you first.' : 'You see the plan before anything is built.']
    : ['An agent has this', 'Watch it, or talk to it, in Orca.'];

  return (
    <section aria-label={say[0]} data-focus-home="line" tabIndex={-1} className="flex items-center gap-3 flex-wrap p-3"
      style={{
        border: '1px solid var(--border-hairline)', borderRadius: 'var(--radius-md)',
        ...(offer === 'take' ? { backgroundColor: 'var(--signal-you-wash)', color: 'var(--signal-you-text)' } : { backgroundColor: 'var(--surface-card)' }),
      }}>
      <div className="min-w-0" style={{ flex: '1 1 260px' }}>
        <h2 style={{ fontSize: 14, fontWeight: 600 }}>{say[0]}</h2>
        <p style={{ fontSize: 13 }}>{say[1]}</p>
      </div>
      {offer === 'start' && !queued && (
        <label className="inline-flex items-center gap-2 min-h-9" style={{ fontSize: 13 }}>
          <input type="checkbox" checked={!auto} onChange={e => setAuto(!e.target.checked)} />
          Ask me first
        </label>
      )}
      {terminal && <Button size="lg" {...off} onClick={() => void run(() => showSession(terminal), 'Shown in Orca')}>Show in Orca</Button>}
      {offer === 'start' && (
        <Button size="lg" variant="primary" {...off}
          onClick={() => void run(() => startTicket(t.project, t.id, queued ? undefined : auto, queued), `${t.id} handed to an agent`)}>
          {queued ? 'Start anyway' : 'Start'}
        </Button>
      )}
      {offer === 'take' && <>
        <Button size="lg" {...off} onClick={() => void run(() => takeTicket(t.project, t.id, true), `${t.id} is being released`)}>Commit and release</Button>
        <Button size="lg" variant="primary" {...off} onClick={() => void run(() => takeTicket(t.project, t.id, false), `${t.id} is being committed`)}>Commit</Button>
      </>}
      {error && <div className="basis-full"><ErrorBox title="That did not work" body={error} /></div>}
    </section>
  );
}
