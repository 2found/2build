// One ticket: its header and actions, what it needs from a person (an approval,
// a way out when stuck), then everything it holds in five tabs.

import { useEffect, useRef } from 'react';
import type { Snapshot } from '../lib/data';
import { Button } from '../components/Button';
import { ControlChip } from '../components/ControlChip';
import { ErrorBox } from '../components/ErrorBox';
import { Tag } from '../components/Tag';
import { TopBar } from '../components/TopBar';
import { useFilter } from '../contexts/FilterContext';
import { inEnglish, projectGate } from '../lib/factory';
import { ticketsIn } from '../lib/data';
import { ApprovalSection } from './ticket/ApprovalSection';
import { ControlActions, ControlBanner } from './ticket/Control';
import { LineCallout } from './ticket/LineCallout';
import { MoreMenu } from './ticket/MoreMenu';
import { StuckCallout, stuckOf } from './ticket/StuckCallout';
import { TicketTabs } from './ticket/TicketTabs';
import { useKeepFocus, useTicketQuery } from './ticket/focus';
import { useTicketDetail } from './ticket/useTicketDetail';

type Props = { snapshot: Snapshot; ticketId: string };

/** Keyed by ticket: a tab, a half-typed note or an open dialog never follows to another. */
export function TicketDetail(props: Props) {
  return <Ticket key={props.ticketId} {...props} />;
}

function Ticket({ snapshot, ticketId }: Props) {
  const data = useTicketDetail(snapshot, ticketId);
  const query = useTicketQuery(ticketId);
  const { detail, error, retry, needsFetch } = data;

  // A 404 is authoritative even over a cached detail: the ticket is gone.
  if (error?.status === 404) {
    return <ErrorBox title="Ticket not found" body={`No detail for ${ticketId} — the server has no such ticket.`} />;
  }
  if (!detail) {
    return (
      <>
        <TopBar title={ticketId} />
        <div className="px-6 py-4 w-full space-y-3">
          {error ? (
            <>
              <ErrorBox title="Cannot reach the dashboard server" body={`Ticket details could not be loaded: ${error.message}`} />
              <div><Button size="sm" onClick={retry}>Retry</Button></div>
            </>
          ) : needsFetch ? (
            <div className="text-sm" style={{ color: 'var(--text-secondary)' }}>Loading ticket…</div>
          ) : (
            <ErrorBox title="Ticket not found" body={`No project here has a ticket ${ticketId}.`} />
          )}
        </div>
      </>
    );
  }
  return <Page snapshot={snapshot} {...data} detail={detail} {...query} />;
}

type PageProps = { snapshot: Snapshot }
  & Omit<ReturnType<typeof useTicketDetail>, 'detail'>
  & { detail: NonNullable<ReturnType<typeof useTicketDetail>['detail']> }
  & ReturnType<typeof useTicketQuery>;

function Page({ snapshot, project, summary, detail, error, retry, readiness, tab, goal, setTab, done }: PageProps) {
  const { state } = useFilter();
  const tickets = ticketsIn(snapshot, project || 'all');
  const page = useRef<HTMLDivElement>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  useKeepFocus(page, heading);

  const stuck = stuckOf(detail, summary);
  const gate = projectGate(snapshot.projects[project], detail.approval?.kind ?? '');
  // Pause and cancel never touch a running session — this is what says so.
  const workerRunning = snapshot.workers.some(w => w.ticket === detail.id && w.project === project);

  // Arriving by a link leaves the keyboard on the page body; start it at the title.
  useEffect(() => {
    if (document.activeElement === document.body) heading.current?.focus({ preventScroll: true });
  }, []);
  // A link can ask for something that is no longer there: it was answered meanwhile.
  const missing = (goal === 'approval' && !detail.approval)
    || (goal === 'stuck' && !stuck)
    || ((goal === 'decide' || goal === 'actual') && !summary);
  useEffect(() => {
    if (!missing) return;
    heading.current?.focus();
    done();
  }, [missing, done]);

  const backHref = state.project !== 'all' ? `#/tickets?project=${encodeURIComponent(state.project)}` : '#/tickets';
  // The page that had the focus is gone with the ticket; give it to the list.
  const leave = () => {
    window.location.hash = backHref;
    window.setTimeout(() => {
      const main = document.querySelector('main');
      main?.setAttribute('tabindex', '-1');
      main?.focus();
    }, 50);
  };

  const breadcrumb = (
    <div className="flex items-center gap-2 min-w-0">
      <a href={backHref} className="hover:underline shrink-0 inline-flex items-center min-h-6 max-[639px]:min-h-11" style={{ color: 'var(--text-secondary)', fontSize: 13 }}>
        Tickets
      </a>
      <span aria-hidden="true" style={{ color: 'var(--text-muted)' }}>/</span>
      <span className="font-mono truncate" style={{ fontSize: 14, fontWeight: 500, color: 'var(--text-primary)' }}>
        {detail.id}
      </span>
    </div>
  );

  return (
    <>
      <TopBar title={detail.id} breadcrumb={breadcrumb} />
      <div ref={page} className="pg space-y-4">
        <header className="flex items-start justify-between gap-3 flex-wrap">
          <div className="min-w-0" style={{ flex: '1 1 260px' }}>
            <h1 ref={heading} tabIndex={-1} style={{ font: '700 22px/1.2 var(--font-sign)', overflowWrap: 'anywhere', outline: 'none' }}>
              {detail.title || detail.id}
            </h1>
            <div className="flex items-center gap-2 flex-wrap mt-1">
              <span className="font-mono text-xs" style={{ color: 'var(--text-secondary)' }}>{detail.id}</span>
              <Tag status={detail.status} />
              {detail.control && <ControlChip control={detail.control} />}
            </div>
          </div>
          <div className="relative ml-auto flex items-center justify-end gap-2 flex-wrap" data-focus-home="control">
            <ControlActions project={project} ticket={detail.id} status={detail.status} control={detail.control} />
            <MoreMenu
              project={project}
              ticket={detail.id}
              status={detail.status}
              assignee={detail.assignee}
              foremen={snapshot.teams}
              onDeleted={leave}
            />
          </div>
        </header>

        {detail.control && (
          <ControlBanner project={project} ticket={detail.id} control={detail.control} workerRunning={workerRunning} />
        )}

        {error && (
          <div className="flex items-center gap-3">
            <div className="flex-1 min-w-0">
              <ErrorBox
                title="Error loading detail"
                body={`Ticket details could not be loaded. Showing the last data received. ${error.message}`}
              />
            </div>
            <Button size="sm" onClick={retry}>Retry</Button>
          </div>
        )}

        {stuck && (
          <StuckCallout snapshot={snapshot} project={project} detail={detail} stuck={stuck} ask={goal === 'stuck'} onAsked={done} />
        )}

        {summary && <LineCallout snapshot={snapshot} ticket={summary} />}

        <ApprovalSection project={project} detail={detail} gate={gate && inEnglish(gate)} ask={goal === 'approval'} onAsked={done} />

        <TicketTabs
          snapshot={snapshot}
          project={project}
          detail={detail}
          summary={summary}
          tickets={tickets}
          readiness={readiness}
          running={workerRunning ? 'autopilot' : null}
          tab={tab}
          onTab={setTab}
          goal={goal}
          onFocused={done}
        />
      </div>
    </>
  );
}
