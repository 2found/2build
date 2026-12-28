// The home page: the factory floor. The unit in ../factory draws it; this wrapper
// hands it the snapshot as contract v1, carries its actions back into the
// dashboard, and adds what only the shell can show around it.

import { useEffect, useLayoutEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react';
import type { Host } from '../factory/contract';
import { mount, type Handle } from '../factory/mount';
import { FirstRunChecklist } from '../components/FirstRunChecklist';
import { SnapshotWarnings } from '../components/SnapshotWarnings';
import { RetireModal, SpawnModal } from '../components/TeamModals';
import { TeamRecords } from '../components/TeamRecords';
import { useControlPlane } from '../contexts/ControlContext';
import { useFilter } from '../contexts/FilterContext';
import type { Snapshot } from '../lib/data';
import { makeHost, toContract, type Connection, type Shell } from '../lib/factory';
import { mergeFilterQuery } from '../lib/filter';
import { useLocale } from '../lib/locale';
import { SETTLED } from '../lib/plan';
import { FLOOR_TABS, tabOf, withParams } from '../lib/routes';

/* the window, less the shell's top bar and, on a phone, its bottom bar */
const FILL = 'flex flex-col h-[calc(100dvh-var(--head-h)-var(--tab-h))]';

function subscribeTheme(changed: () => void) {
  const watch = new MutationObserver(changed);
  watch.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
  return () => watch.disconnect();
}
const readTheme = () => (document.documentElement.getAttribute('data-theme') === 'dark' ? 'dark' as const : 'light' as const);

function Unit({ onView, view, ...props }: Omit<Host, 'theme'>) {
  const theme = useSyncExternalStore(subscribeTheme, readTheme);
  const el = useRef<HTMLDivElement>(null);
  const handle = useRef<Handle | null>(null);
  const latest = useRef({ ...props, view, theme, onView });
  useLayoutEffect(() => { latest.current = { ...props, view, theme, onView }; });

  useLayoutEffect(() => {
    handle.current = mount(el.current!, {
      ...latest.current,
      onAction: (name, input) => latest.current.onAction(name, input),
      onView: view => latest.current.onView?.(view),
    });
    return () => {
      handle.current?.destroy();
      handle.current = null;
    };
  }, []);

  const { snapshot, can, locale } = props;
  useEffect(() => { handle.current?.update(snapshot); }, [snapshot]);
  useEffect(() => { handle.current?.set({ can, theme, locale }); }, [can, theme, locale]);
  useEffect(() => { if (view) handle.current?.set({ view }); }, [view]);

  return <div ref={el} className="flex-1 min-h-0" />;
}

/** The dark building, while the first snapshot is on its way. */
export function FactoryLoading() {
  const locale = useLocale();
  const [snapshot] = useState(() => toContract(null, 'all', { connection: 'loading', now: Date.now() }));
  return (
    <div className={FILL}>
      <Unit snapshot={snapshot} can={NOTHING} locale={locale} onAction={async () => {}} />
    </div>
  );
}
const NOTHING: string[] = [];

export function Factory({ snapshot }: { snapshot: Snapshot }) {
  const { state } = useFilter();
  const { mode, reason, refresh } = useControlPlane();
  const locale = useLocale();
  const connection: Connection = mode === 'served' ? 'live' : mode === 'lost' ? 'lost' : 'static';
  const project = state.project;
  const slugs = Object.keys(snapshot.projects).sort();
  const hasProject = slugs.length > 0;

  const contract = useMemo(
    () => toContract(snapshot, project, { connection, now: Date.now() }),
    [snapshot, project, connection],
  );

  /* the chosen tab lives in `?tab=`, so it has an address and Back returns to it */
  const view = tabOf(window.location.hash, FLOOR_TABS);
  const choose = (next: string) => {
    if (next !== view) window.location.hash = withParams(window.location.hash, { tab: next === 'floor' ? null : next });
  };
  const [spawning, setSpawning] = useState(false);
  const [retiring, setRetiring] = useState<string | null>(null);

  const createProject = project === 'all' ? slugs[0] ?? '' : project;
  const createTicket = () => {
    const query = mergeFilterQuery('', { ...state, project: createProject });
    window.location.hash = `#/tickets?${query}${query ? '&' : ''}create=1`;
  };
  const shell: Shell = {
    project: () => project,
    go: hash => { window.location.hash = hash; },
    refresh,
    createTicket,
    spawnTeam: () => setSpawning(true),
    retireTeam: setRetiring,
  };
  const latest = useRef(shell);
  useLayoutEffect(() => { latest.current = shell; });
  /* rebuilt only when what it may do changes; it reads the shell of the moment */
  const host = useMemo(() => makeHost(connection, hasProject, {
    project: () => latest.current.project(),
    go: hash => latest.current.go(hash),
    refresh: () => latest.current.refresh(),
    createTicket: () => latest.current.createTicket(),
    spawnTeam: () => latest.current.spawnTeam(),
    retireTeam: id => latest.current.retireTeam(id),
  }), [connection, hasProject]);

  const tickets = slugs.filter(s => project === 'all' || s === project).flatMap(s => snapshot.projects[s].tickets);
  const checklist = tickets.length === 0 && (view === 'setup' || !hasProject);
  const old = slugs.some(s => !snapshot.projects[s].factory);
  const stranded = retiring
    ? Object.values(snapshot.projects).flatMap(p => p.tickets)
        .filter(t => t.assignee === retiring && !SETTLED.has(t.status))
        .map(t => t.id)
    : [];

  return (
    <div className={FILL}>
      <h1 className="sr-only">Factory</h1>
      <SnapshotWarnings warnings={snapshot.meta.warnings} />
      {old && (
        <p role="status" className="px-4 py-2 text-sm" style={{ backgroundColor: 'var(--signal-you-wash)', color: 'var(--signal-you-text)' }}>
          An older bbs wrote this snapshot, so the floor is empty. Run <code className="font-mono">bbs dashboard</code> again.
        </p>
      )}
      {checklist && (
        <div className="shrink-0 overflow-y-auto p-4" style={{ maxHeight: '45%' }}>
          <FirstRunChecklist onCreateTicket={createProject ? createTicket : undefined} createTicketReason={reason} />
        </div>
      )}
      <Unit snapshot={contract} can={host.can} onAction={host.onAction} locale={locale} view={view} onView={choose} />
      {view === 'teams' && <TeamRecords snapshot={snapshot} />}
      <SpawnModal open={spawning} onClose={() => setSpawning(false)} defaultDir={snapshot.meta.current_dir ?? ''} />
      <RetireModal
        foreman={snapshot.foremen.find(f => f.id === retiring) ?? null}
        openTickets={stranded}
        onClose={() => setRetiring(null)}
      />
    </div>
  );
}
