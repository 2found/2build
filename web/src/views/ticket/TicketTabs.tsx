// The tab strip and what each tab holds.

import type { Snapshot, TicketDetail, TicketSummary } from '../../lib/data';
import type { ReadinessResult } from '../../lib/api';
import { PlanningPanel } from '../PlanningPanel';
import { ProjectPanel } from '../ProjectPanel';
import { AssignRow } from './Assign';
import { DagPanel, ReposList } from './Dag';
import { Documents } from './Documents';
import { Evidence } from './Evidence';
import { Facts } from './Facts';
import { HistoryTimeline } from './History';
import { TABS, type Goal, type Tab } from './focus';

export function TicketTabs({
  snapshot,
  project,
  detail,
  summary,
  tickets,
  readiness,
  running,
  tab,
  onTab,
  goal,
  onFocused,
}: {
  snapshot: Snapshot;
  project: string;
  detail: TicketDetail;
  summary: TicketSummary | undefined;
  /** The project's tickets, for names and child statuses. */
  tickets: TicketSummary[];
  readiness: ReadinessResult | null;
  running: string | null;
  tab: Tab;
  onTab: (tab: Tab) => void;
  goal: Goal | null;
  onFocused: () => void;
}) {
  const childTickets = (detail.children ?? [])
    .map(id => tickets.find(t => t.id === id))
    .filter(t => t !== undefined);
  const hasProject = !!detail.project_contract || !!detail.manifest || !!detail.children?.length;

  return (
    <div>
      <div className="flex gap-1 max-[639px]:gap-0 overflow-x-auto" role="tablist" aria-label="Ticket" style={{ borderBottom: '1px solid var(--border-hairline)' }}>
        {TABS.map(([key, label]) => (
          <button
            key={key}
            type="button"
            role="tab"
            id={`ticket-tab-${key}`}
            aria-selected={tab === key}
            aria-controls="ticket-tabpanel"
            onClick={() => onTab(key)}
            className="px-3 py-2 text-sm whitespace-nowrap max-[639px]:min-h-[44px] max-[639px]:px-1.5 max-[639px]:text-[13px] max-[379px]:px-1"
            style={{
              borderBottom: '2px solid',
              borderColor: tab === key ? 'var(--accent)' : 'transparent',
              color: tab === key ? 'var(--accent)' : 'var(--text-secondary)',
              fontWeight: tab === key ? 500 : 400,
            }}
          >
            {label}
          </button>
        ))}
      </div>

      <div className="pt-4" id="ticket-tabpanel" role="tabpanel" aria-labelledby={`ticket-tab-${tab}`} data-focus-home="self" tabIndex={-1}>
        {tab === 'overview' && (
          <div className="grid gap-4 items-start grid-cols-1 lg:grid-cols-2">
            <Facts
              detail={detail}
              running={running}
              childTickets={childTickets}
              team={<AssignRow project={project} ticket={detail.id} assignee={detail.assignee} foremen={snapshot.foremen ?? []} />}
            />
            {summary?.planning && (
              <PlanningPanel
                project={project}
                p={summary.planning}
                title={id => tickets.find(t => t.id === id)?.planning?.title || id}
                ask={goal === 'decide' || goal === 'actual' ? goal : null}
                onAsked={onFocused}
              />
            )}
          </div>
        )}
        {tab === 'documents' && <Documents detail={detail} project={project} />}
        {tab === 'evidence' && <Evidence detail={detail} readiness={readiness} />}
        {tab === 'project' && (
          <div className="space-y-6">
            {hasProject && <ProjectPanel project={project} ticket={detail.id} />}
            {detail.dag && (
              <section aria-label="Dependency waves"><h2 className="sr-only">Dependency waves</h2><DagPanel dag={detail.dag} /></section>
            )}
            {detail.repos.length > 0 && (
              <section aria-label="Repos">
                <h2 className="text-sm font-medium mb-2">Repos</h2>
                <ReposList repos={detail.repos} />
              </section>
            )}
            {!hasProject && !detail.dag && detail.repos.length === 0 && (
              <p className="text-sm" style={{ color: 'var(--text-secondary)' }}>No project, dependency or repo is recorded for this ticket.</p>
            )}
          </div>
        )}
        {tab === 'history' && <HistoryTimeline rows={detail.history} />}
      </div>
    </div>
  );
}
