// What the floor's Teams tab does not say about a team: who owns it, where it
// runs, when it was last heard from, and the way to its tickets.

import { formatRelative } from '../lib/format';
import { foremanLive, type ForemanRow, type Snapshot, type TicketSummary } from '../lib/data';
import { SETTLED } from '../lib/plan';
import { Tag, type TagTone } from './Tag';

/**
 * Liveness is derived at render, never read from the record: the heartbeat
 * ages every second, so a stored verdict would keep claiming "live" long after
 * the team stopped writing. `unreachable` outranks a fresh heartbeat — a team
 * can be beating happily while its workspace is gone.
 */
function liveness(f: ForemanRow): [string, TagTone] {
  if (f.status === 'retired') return ['retired', 'muted'];
  if (f.unreachable) return ['unreachable', 'err'];
  return foremanLive(f) ? ['live', 'ok'] : ['stale', 'muted'];
}

export function TeamRecords({ snapshot }: { snapshot: Snapshot }) {
  const teams = snapshot.foremen ?? [];
  const live = new Set((snapshot.sessions?.sessions ?? []).map(s => s.ticket));
  // Every project: a count scoped to one would reassure about tickets it never
  // looked at.
  const tickets: TicketSummary[] = Object.values(snapshot.projects).flatMap(p => p.tickets);
  const grade = (id: string) => {
    const own = tickets.filter(t => t.assignee === id);
    const open = own.filter(t => !SETTLED.has(t.status));
    const parts: [number, string][] = [
      [open.filter(t => live.has(t.id)).length, 'live'],
      [open.filter(t => t.status === 'blocked').length, 'blocked'],
      [own.length - open.length, 'done'],
    ];
    return parts.filter(([n]) => n > 0).map(([n, word]) => `${n} ${word}`).join(' · ');
  };

  return (
    <section className="teamrecords" aria-label="Team records">
      <p>Configure agents in Orca before starting a team. Resumed workers keep their recorded agent and model.</p>
      {teams.length > 0 && (
        <details>
          <summary>Tickets and records by team</summary>
          <ul>
            {teams.map(f => {
              const [state, tone] = liveness(f), graded = f.assigned > 0 ? grade(f.id) : '';
              return (
                <li key={f.id}>
                  <strong className="font-mono">{f.id}</strong>
                  <Tag tone={tone}>{state}</Tag>
                  {/* `project=all` because the count spans every project */}
                  <a href={`#/tickets?project=all&foreman=${encodeURIComponent(f.id)}`}>
                    {f.assigned} {f.assigned === 1 ? 'ticket' : 'tickets'}{graded ? ` (${graded})` : ''}
                  </a>
                  <small>
                    {[
                      f.owner && `owner ${f.owner}`,
                      f.workspace_dir || f.project_dir,
                      f.workspace_ref && `Orca ${f.workspace_title ? `${f.workspace_title} (${f.workspace_ref})` : f.workspace_ref}`,
                      f.heartbeat && `heartbeat ${formatRelative(f.heartbeat)}`,
                    ].filter(Boolean).join(' · ')}
                  </small>
                </li>
              );
            })}
          </ul>
        </details>
      )}
    </section>
  );
}
