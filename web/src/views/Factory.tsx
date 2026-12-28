// The home page: the factory floor. The unit in ../factory draws it; this wrapper
// hands it the snapshot as contract v1, carries its actions back into the
// dashboard, and adds what only the shell can show around it.

import { useEffect, useLayoutEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react';
import type { Host } from '../factory/contract';
import { mount, type Handle } from '../factory/mount';
import { RetireModal, SpawnModal } from '../components/TeamModals';
import { AddProjectModal, Welcome } from '../components/Welcome';
import { TeamRecords } from '../components/TeamRecords';
import { useControlPlane } from '../contexts/ControlContext';
import { useFilter } from '../contexts/FilterContext';
import { ticketsIn, type Snapshot } from '../lib/data';
import { makeHost, toContract, type Connection, type Shell } from '../lib/factory';
import { useLocale } from '../lib/locale';
import { SETTLED } from '../lib/plan';
import { FLOOR_TABS, param, tabOf, withParams } from '../lib/routes';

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

/* where the last request went, for the next one under all projects */
const PLACE = 'bbs:place';
const lastPlace = () => { try { return localStorage.getItem(PLACE) ?? undefined; } catch { return undefined; } };
const keepPlace = (slug: string) => { try { localStorage.setItem(PLACE, slug); } catch { /* it lasts as long as the page */ } };

export function Factory({ snapshot, seenAt }: { snapshot: Snapshot; seenAt: number }) {
  const { state } = useFilter();
  const { mode, refresh } = useControlPlane();
  const locale = useLocale();
  const connection: Connection = mode === 'served' ? 'live' : 'lost';
  const project = state.project;

  const [requested, setRequested] = useState(lastPlace);
  const place = project !== 'all' ? project : requested;

  /* made again for new facts and once a minute; a lost page stays at its last good answer */
  const when = connection === 'live' ? Math.floor(Date.now() / 60_000) : seenAt;
  const contract = useMemo(
    () => toContract(snapshot, project, { connection, now: connection === 'live' ? Date.now() : seenAt, place }),
    [snapshot, project, connection, when, place],
  );

  /* the chosen tab lives in `?tab=`, so it has an address and Back returns to it */
  const view = tabOf(window.location.hash, FLOOR_TABS);
  const choose = (next: string) => {
    if (next !== view) window.location.hash = withParams(window.location.hash, { tab: next === 'floor' ? null : next });
  };
  /* it ends when the person says so: a poll that finds the new project must not take the page away */
  const [welcoming, setWelcoming] = useState(() => !Object.keys(snapshot.projects).length);
  const [spawning, setSpawning] = useState(false);
  const [retiring, setRetiring] = useState<string | null>(null);

  /* `?add=1` opens the dialog for another project, `?ask=1` puts the person in the request box */
  const hash = window.location.hash;
  const adding = param(hash, 'add') === '1';
  const added = (slug: string) => {
    if (slug) {
      keepPlace(slug);
      setRequested(slug);
    }
    window.location.hash = '#/?ask=1';
    refresh();
  };
  const page = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (param(window.location.hash, 'ask') !== '1') return;
    const box = page.current?.querySelector<HTMLTextAreaElement>('.fx-ask textarea');
    if (!box) return;
    box.focus();
    history.replaceState(null, '', withParams(window.location.hash, { ask: null }));
  });
  const shell: Shell = {
    project: () => project,
    go: hash => { window.location.hash = hash; },
    refresh,
    spawnTeam: () => setSpawning(true),
    retireTeam: setRetiring,
    terminal: id => snapshot.workers.find(w => w.id === id)?.terminal,
    addPlace: () => { window.location.hash = '#/?add=1'; },
    requested: slug => { keepPlace(slug); setRequested(slug); },
  };
  const latest = useRef(shell);
  useLayoutEffect(() => { latest.current = shell; });
  /* rebuilt only when what it may do changes; it reads the shell of the moment */
  const host = useMemo(() => makeHost(connection, {
    project: () => latest.current.project(),
    go: hash => latest.current.go(hash),
    refresh: () => latest.current.refresh(),
    spawnTeam: () => latest.current.spawnTeam(),
    retireTeam: id => latest.current.retireTeam(id),
    terminal: id => latest.current.terminal(id),
    addPlace: () => latest.current.addPlace(),
    requested: slug => latest.current.requested(slug),
  }), [connection]);

  const stranded = retiring
    ? ticketsIn(snapshot, 'all')
        .filter(t => t.assignee === retiring && !SETTLED.has(t.status))
        .map(t => `${snapshot.projects[t.project].name} · ${t.id}`)
    : [];
  const teamDir = snapshot.projects[project === 'all' ? snapshot.home.project : project]?.dir || snapshot.home.dir;

  if (welcoming) return <Welcome open={Object.keys(snapshot.projects).length > 0} onDone={slug => { setWelcoming(false); added(slug); }} />;

  return (
    <div ref={page} className={FILL}>
      <h1 className="sr-only">Factory</h1>
      <Unit snapshot={contract} can={host.can} onAction={host.onAction} locale={locale} view={view} onView={choose} />
      {view === 'teams' && <TeamRecords snapshot={snapshot} />}
      <AddProjectModal open={adding} onClose={() => { window.location.hash = withParams(window.location.hash, { add: null }); }} onDone={added} />
      <SpawnModal open={spawning} onClose={() => setSpawning(false)} defaultDir={teamDir} />
      <RetireModal
        foreman={snapshot.teams.find(f => f.id === retiring) ?? null}
        openTickets={stranded}
        onClose={() => setRetiring(null)}
      />
    </div>
  );
}
