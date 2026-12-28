// Numbers → Flow: what shipped in the last seven days against the seven before,
// read from git by `bbs factory flow`. All shown figures come from that report.

import { EmptyState } from '../components/EmptyState';
import { TopBar } from '../components/TopBar';
import { useFilter } from '../contexts/FilterContext';
import type { Snapshot } from '../lib/data';

type Report = NonNullable<Snapshot['projects'][string]['flow']>;

/* minutes as `bbs factory flow` writes them */
function duration(minutes: number): string {
  const m = Math.trunc(minutes);
  if (m < 60) return `${m}m`;
  if (m < 48 * 60) return `${Math.floor(m / 60)}h ${String(m % 60).padStart(2, '0')}m`;
  return `${(minutes / (24 * 60)).toFixed(1)}d`;
}

function rows(flow: Report) {
  return [
    ['Shipped', flow.shipped, (v: number) => v.toFixed(0)],
    ['First commit to landed, typical', flow.lead, duration],
    ['Shipped changes that were repairs', flow.repair, (v: number) => `${Math.round(100 * v)}%`],
  ] as const;
}

export function Flow({ snapshot }: { snapshot: Snapshot }) {
  const { state } = useFilter();
  const slugs = state.project === 'all' ? Object.keys(snapshot.projects).sort() : [state.project];
  const measured = slugs.flatMap(slug => {
    const flow = snapshot.projects[slug]?.flow;
    return flow ? [{ slug, flow }] : [];
  });

  return (
    <>
      <TopBar title="Flow" />
      <div className="pg space-y-6">
        {measured.length === 0 ? (
          <EmptyState title="No flow numbers" body="They are read from the git history of each project. Run `bbs factory flow` in a project to see why none came through." />
        ) : measured.map(({ slug, flow }) => (
          <section key={slug} aria-label={snapshot.projects[slug].name}>
            {(state.project === 'all') && <h2 className="sec">{snapshot.projects[slug].name}</h2>}
            <div className="tblw" tabIndex={0} role="group" aria-label={`Flow of ${snapshot.projects[slug].name}`}>
              <table className="tbl">
                <thead>
                  <tr><th scope="col">7 days</th><th scope="col">Now</th><th scope="col">The 7 before</th><th scope="col"><span className="sr-only">Note</span></th></tr>
                </thead>
                <tbody>
                  {rows(flow).map(([label, figure, show]) => (
                    <tr key={label}>
                      <th scope="row">{label}</th>
                      <td>{figure.now == null ? '–' : show(figure.now)}</td>
                      <td>{figure.before == null ? '–' : show(figure.before)}</td>
                      <td style={{ color: 'var(--text-secondary)' }}>{figure.few ? 'Too few to judge' : ''}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {!!flow.lead.untimed && (
              <p className="mt-2 text-sm" style={{ color: 'var(--text-secondary)' }}>
                {flow.lead.untimed} {flow.lead.untimed === 1 ? 'change' : 'changes'} in the last 7 days had no start time and {flow.lead.untimed === 1 ? 'is' : 'are'} left out of the time row.
              </p>
            )}
          </section>
        ))}
      </div>
    </>
  );
}
