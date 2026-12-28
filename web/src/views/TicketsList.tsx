// The tickets page: what is waiting on you, the filters and the list.

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { EmptyState } from '../components/EmptyState';
import { FiltersPopover, type FacetDef } from '../components/FiltersPopover';
import { SectionHeader } from '../components/SectionHeader';
import { Button } from '../components/Button';
import { TopBar } from '../components/TopBar';
import { Unreadable } from '../components/Unreadable';
import { WaitingOnYou } from '../components/WaitingOnYou';
import { useControlPlane } from '../contexts/ControlContext';
import { useFilter } from '../contexts/FilterContext';
import { foremanLive, ticketKey, ticketsIn, type Snapshot, type Ticket } from '../lib/data';
import { groupTickets, DEFAULT_COLLAPSED } from '../lib/groupTickets';
import { useRegisterFocusScope } from '../lib/keyboard';
import { useMediaQuery } from '../lib/media';
import { ALL_STATUSES, BUCKET_LABEL } from '../lib/priority';
import { keyOf, SelectionBar, useBulk } from './tickets/Bulk';
import { columnsFor, ListHeader, TicketRow } from './tickets/TicketRows';

function isFlatMode(): boolean {
  // Read ?group=flat from the URL hash query string.
  const hash = typeof window !== 'undefined' ? window.location.hash : '';
  const q = hash.split('?')[1] ?? '';
  return new URLSearchParams(q).get('group') === 'flat';
}

export function TicketsList({ snapshot }: { snapshot: Snapshot }) {
  const { state } = useFilter();
  const tickets = useMemo(() => ticketsIn(snapshot, state.project), [snapshot, state.project]);
  const { canMutate, reason } = useControlPlane();
  const narrow = useMediaQuery('(max-width: 767px)');

  /* a ticket's phase is the planning phase it sits in, named by that ticket's title */
  const titles = useMemo(
    () => new Map(ticketsIn(snapshot, 'all').map(t => [keyOf(t), t.title])),
    [snapshot],
  );
  const phaseOf = useCallback(
    (t: Ticket) => (t.phase ? titles.get(ticketKey(t.project, t.phase)) || t.phase : undefined),
    [titles],
  );
  /* the filter goes by the phase ticket's key, so two projects' phases stay apart */
  const phaseKey = (t: Ticket) => (t.phase ? ticketKey(t.project, t.phase) : '');
  const phases = [...new Set(tickets.map(phaseKey).filter(Boolean))].sort();
  const phaseNames = Object.fromEntries(tickets.filter(t => t.phase).map(t => [
    phaseKey(t),
    state.project === 'all' ? `${snapshot.projects[t.project].name} · ${phaseOf(t)}` : phaseOf(t)!,
  ]));
  const liveTeams = snapshot.teams.filter(f => foremanLive(f)).map(f => f.id);

  const controlCounts = useMemo(() => {
    const c = { active: 0, paused: 0, cancelled: 0 };
    for (const t of tickets) {
      const s = t.control?.state;
      if (s === 'paused' || s === 'cancelled') c[s]++;
      else c.active++;
    }
    return c as Record<string, number>;
  }, [tickets]);

  const facets: FacetDef[] = [
    { kind: 'status',  label: 'Status',  options: ALL_STATUSES },
    { kind: 'phase',   label: 'Phase',   options: phases, names: phaseNames },
    { kind: 'foreman', label: 'Team',    options: snapshot.teams.map(f => f.id) },
    { kind: 'control', label: 'Control', options: ['active', 'paused', 'cancelled'], counts: controlCounts },
  ];

  const filtered = useMemo(() => {
    return tickets.filter(t => {
      if (state.status.length > 0 && !state.status.includes(t.status)) return false;
      if (state.phase.length > 0 && !state.phase.includes(phaseKey(t))) return false;
      if (state.foreman.length > 0 && !state.foreman.includes(t.assignee ?? '')) return false;
      const control = t.control?.state ?? 'active';
      if (state.control.length > 0) {
        if (!state.control.includes(control)) return false;
      } else if (control === 'cancelled') {
        // Default view hides cancelled work. Nothing was deleted — the facet
        // carries the count, so it is one click back.
        return false;
      }
      return true;
    });
  }, [tickets, state.status, state.phase, state.foreman, state.control]);

  const groups = useMemo(() => groupTickets(filtered), [filtered]);

  const [selected, setSelected] = useState<ReadonlySet<string>>(new Set());
  const bulk = useBulk();

  // A selection the human cannot see is one they cannot check before acting on
  // it — so ids that a filter change, or a delete, took off the list are dropped
  // rather than silently carried into the next bulk action.
  useEffect(() => {
    setSelected(prev => {
      if (prev.size === 0) return prev;
      const visible = new Set(filtered.map(keyOf));
      const next = new Set([...prev].filter(id => visible.has(id)));
      return next.size === prev.size ? prev : next;
    });
  }, [filtered]);

  const toggle = useCallback((id: string) => {
    setSelected(prev => {
      const next = new Set(prev);
      if (!next.delete(id)) next.add(id);
      return next;
    });
  }, []);

  // The header checkbox scopes to its own table, which in grouped mode is one
  // status bucket — "select every blocked ticket" is the selection you actually
  // want, and it is the one the grouping already put in front of you.
  const toggleMany = useCallback((ids: string[], on: boolean) => {
    setSelected(prev => {
      const next = new Set(prev);
      for (const id of ids) {
        if (on) next.add(id);
        else next.delete(id);
      }
      return next;
    });
  }, []);

  const hasFilters =
    state.status.length > 0 || state.phase.length > 0 ||
    state.foreman.length > 0 || state.control.length > 0;
  const flat = isFlatMode();
  const cols = columnsFor(filtered, narrow, phaseOf);
  const table = (rows: Ticket[]) => (
    <>
      <ListHeader
        cols={cols}
        ids={rows.map(keyOf)}
        selected={selected}
        onToggleMany={toggleMany}
        canMutate={canMutate}
        reason={reason}
      />
      {rows.map(t => (
        <TicketRow
          key={keyOf(t)}
          t={t}
          cols={cols}
          project={state.project === 'all' ? snapshot.projects[t.project].name : undefined}
          phase={phaseOf(t)}
          checked={selected.has(keyOf(t))}
          onToggle={toggle}
          canMutate={canMutate}
          reason={reason}
        />
      ))}
    </>
  );

  const containerRef = useRef<HTMLDivElement>(null);
  const [rows, setRows] = useState<HTMLElement[]>([]);
  useEffect(() => {
    const root = containerRef.current;
    if (!root) { setRows([]); return; }
    const collected = Array.from(
      root.querySelectorAll<HTMLElement>('.dense-row--body[role="group"]')
    );
    setRows(collected);
  }, [filtered, flat, groups]);
  useRegisterFocusScope(rows);

  return (
    <>
      <TopBar
        title="Tickets"
        count={filtered.length}
        actions={<Button variant="primary" onClick={() => { window.location.hash = '#/?ask=1'; }}>New request</Button>}
      />
      <div className="px-6 py-4 w-full space-y-4">
      {/* Unfiltered on purpose: a blocked worker that a status chip happens to
          hide is exactly the case this section exists to prevent. */}
      <WaitingOnYou tickets={tickets} projects={state.project === 'all' ? snapshot.projects : undefined} />
      <FiltersPopover facets={facets} />

      {tickets.length === 0 ? (
        <EmptyState title="No tickets yet" body="Say what should be built, and the first one appears here." />
      ) : filtered.length === 0 ? (
        <EmptyState title="No results" body="No tickets match the active filters. Try clearing a chip." />
      ) : flat ? (
        <div
          ref={containerRef}
          className="overflow-hidden"
          style={{
            border: '1px solid var(--border-hairline)',
            borderRadius: 'var(--radius-md)',
            backgroundColor: 'var(--surface-bg)',
          }}
        >
          {table(filtered)}
        </div>
      ) : (
        <div ref={containerRef} className="space-y-3">
          {groups.map(g => (
            <SectionHeader
              key={g.bucket}
              title={BUCKET_LABEL[g.bucket]}
              count={g.tickets.length}
              defaultOpen={!DEFAULT_COLLAPSED.has(g.bucket)}
            >
              <div
                className="overflow-hidden mt-1"
                style={{
                  border: '1px solid var(--border-hairline)',
                  borderRadius: 'var(--radius-md)',
                  backgroundColor: 'var(--surface-bg)',
                }}
              >
                {table(g.tickets)}
              </div>
            </SectionHeader>
          ))}
        </div>
      )}

      {!hasFilters && filtered.length > 0 && (
        <div className="text-xs text-right" style={{ color: 'var(--text-muted)' }}>
          {filtered.length} ticket{filtered.length === 1 ? '' : 's'}
        </div>
      )}
      {hasFilters && filtered.length > 0 && (
        <div className="text-xs text-right" style={{ color: 'var(--text-muted)' }}>
          {filtered.length} of {tickets.length} ticket{tickets.length === 1 ? '' : 's'}
        </div>
      )}
      <Unreadable warnings={snapshot.warnings} />
      </div>
      <SelectionBar
        tickets={filtered.filter(t => selected.has(keyOf(t)))}
        foremen={liveTeams}
        bulk={bulk}
        onClear={() => setSelected(new Set())}
      />
    </>
  );
}
