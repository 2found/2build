// The ticket's data: the detail body (embedded in a file:// snapshot, fetched
// from a served one) and the readiness verdict.

import { useCallback, useEffect, useState } from 'react';
import { fetchTicketDetail, type Snapshot, type TicketDetail } from '../../lib/data';
import { ticketReadiness, type ApiError, type ReadinessResult } from '../../lib/api';
import { useFilter } from '../../contexts/FilterContext';
import { useControlPlane } from '../../contexts/ControlContext';
import { param } from '../../lib/routes';
import { useScopedTicketDetail } from '../../lib/scope';

export function useTicketDetail(snapshot: Snapshot, ticketId: string) {
  const { state } = useFilter();
  // Two projects can hold one id, so a link may name the owner. A link from
  // another project (the palette, a shared address) still opens the ticket.
  const owner = param(window.location.hash, 'in') ?? '';
  const holds = (slug: string) => {
    const p = snapshot.projects[slug];
    return !!p && (!!p.ticketDetail[ticketId] || p.tickets.some(t => t.id === ticketId));
  };
  const scope = [owner, state.project, ...Object.keys(snapshot.projects)].find(holds)
    ?? (state.project === 'all' && snapshot.projects[owner] ? owner : state.project);
  const embedded = useScopedTicketDetail(snapshot, scope, ticketId);
  const { mode } = useControlPlane();

  // Every mutation endpoint is scoped by project slug: `all` is not one.
  const project = scope === 'all' ? '' : scope;

  const summary = snapshot.projects[project]?.tickets.find(t => t.id === ticketId);
  // What another page can change on this ticket, so a change there is read again.
  const stamp = summary && JSON.stringify([
    summary.updated_at, summary.run?.updated_at, summary.status,
    summary.assignee, summary.control, summary.approval,
  ]);
  // Retain the last successful response only for this project/ticket. A failed
  // refresh can show stale context, but switching projects must never reuse it.
  const [fetched, setFetched] = useState<{ project: string; detail: TicketDetail } | null>(null);
  const [detailError, setDetailError] = useState<{ project: string; id: string; status: number; message: string } | null>(null);
  const [retryNonce, setRetryNonce] = useState(0);
  // When a ticket disappears under the all-project filter, recheck its former
  // project so the server's 404 can supersede the cached detail.
  const fetchProject = project || (scope === 'all' && fetched?.detail.id === ticketId ? fetched.project : '');
  const detail = embedded ?? (fetched?.project === fetchProject && fetched.detail.id === ticketId ? fetched.detail : null);
  const needsFetch = !embedded && mode !== 'readonly' && fetchProject !== '';
  const error = detailError?.project === fetchProject && detailError.id === ticketId ? detailError : null;
  const retry = useCallback(() => setRetryNonce(n => n + 1), []);

  useEffect(() => {
    if (!needsFetch) return;
    const ctl = new AbortController();
    setDetailError(null);
    fetchTicketDetail(fetchProject, ticketId, ctl.signal).then(
      detail => {
        if (!ctl.signal.aborted) setFetched({ project: fetchProject, detail });
      },
      (e: unknown) => {
        if (ctl.signal.aborted) return;
        const err = e as Partial<ApiError>;
        setDetailError({
          project: fetchProject, id: ticketId,
          status: typeof err.status === 'number' ? err.status : 0,
          message: e instanceof Error ? e.message : String(e),
        });
      },
    );
    return () => ctl.abort();
  }, [needsFetch, fetchProject, ticketId, stamp, retryNonce]);

  const [readiness, setReadiness] = useState<ReadinessResult | null>(null);
  useEffect(() => {
    if (mode !== 'served' || !project) {
      setReadiness(null);
      return;
    }
    let active = true;
    ticketReadiness(project, ticketId).then(
      result => { if (active) setReadiness(result); },
      error => { if (active) setReadiness({ available: false, action: 'pr', reason: String(error) }); },
    );
    return () => { active = false; };
  }, [mode, project, ticketId]);

  return { project, summary, detail, error, retry, needsFetch, readiness };
}
