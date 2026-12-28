// The shell: the top bar with the five areas (a bottom bar on a phone), the one
// bar that says the connection is lost, and what every page shares.

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { ChartColumn, Factory, Flag, Package, ScrollText, Search } from 'lucide-react';
import { Sign } from '../factory/art';
import { useControlPlane } from '../contexts/ControlContext';
import { useFilterOptional } from '../contexts/FilterContext';
import type { Snapshot } from '../lib/data';
import { needsCount } from '../lib/factory';
import { FocusScopeContext, FilterKeyContext, useGlobalKeyboard, type FocusScope, type FilterKeyRef } from '../lib/keyboard';
import { chooseLocale, LANGUAGES, useLocale } from '../lib/locale';
import { areaOf, keep, param, withParams, type Area } from '../lib/routes';
import { CommandPalette } from './CommandPalette';
import { ProjectSwitcher } from './ProjectSwitcher';
import { Segmented } from './Segmented';
import { ShortcutsHelp } from './ShortcutsHelp';
import { ThemeToggle } from './ThemeToggle';

const NAV: { area: Area; hash: string; label: string; kbd: string; Icon: typeof Factory }[] = [
  { area: 'factory', hash: '#/',        label: 'Factory', kbd: 'H', Icon: Factory },
  { area: 'tickets', hash: '#/tickets', label: 'Tickets', kbd: 'T', Icon: Package },
  { area: 'plan',    hash: '#/plan',    label: 'Plan',    kbd: 'P', Icon: Flag },
  { area: 'numbers', hash: '#/numbers', label: 'Numbers', kbd: 'C', Icon: ChartColumn },
  { area: 'log',     hash: '#/log',     label: 'Log',     kbd: 'M', Icon: ScrollText },
];

// `<screen> | <workspace>` in the browser tab, with what needs the person first:
// with several dashboards open, the tab strip is where they are told apart.
function screenLabel(hash: string): string {
  const ticket = /^#\/tickets\/([^/?#]+)/.exec(hash);
  if (ticket) return decodeURIComponent(ticket[1]);
  return NAV.find(i => i.area === areaOf(hash))?.label ?? 'Not found';
}

/** How many things need the person in the selected scope: the floor's own count. */
function useNeeds(snapshot: Snapshot | undefined, project: string, seenAt: number): number {
  const { mode } = useControlPlane();
  const when = mode === 'served' ? Math.floor(Date.now() / 60_000) : seenAt;
  return useMemo(
    () => (snapshot ? needsCount(snapshot, project, mode === 'served' ? Date.now() : seenAt) : 0),
    [snapshot, project, mode, when],
  );
}

/** The sticky head's height, so a page head and the floor can sit under it. */
function useHeadHeight() {
  const head = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const el = head.current;
    if (!el) return;
    const set = () => document.documentElement.style.setProperty('--head-h', `${el.offsetHeight}px`);
    set();
    if (typeof ResizeObserver === 'undefined') return;
    const watch = new ResizeObserver(set);
    watch.observe(el);
    return () => watch.disconnect();
  }, []);
  return head;
}

export function Layout({
  snapshot,
  seenAt = 0,
  active,
  bar,
  children,
}: {
  snapshot?: Snapshot;
  seenAt?: number;
  active: string;
  /** Says nothing can be changed, under the top bar. */
  bar?: ReactNode;
  children: ReactNode;
}) {
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [helpOpen, setHelpOpen] = useState(false);

  const scopeRef = useRef<FocusScope | null>(null);
  const filterKeyRef = useRef<(() => void) | null>(null) as FilterKeyRef;

  const togglePalette = useCallback(() => setPaletteOpen(o => !o), []);
  const toggleHelp = useCallback(() => setHelpOpen(o => !o), []);
  const closeOverlays = useCallback(() => {
    setPaletteOpen(false);
    setHelpOpen(false);
  }, []);
  const actions = useMemo(() => ({ togglePalette, toggleHelp, closeOverlays }), [togglePalette, toggleHelp, closeOverlays]);
  useGlobalKeyboard(scopeRef, actions, filterKeyRef);

  // No provider yet means the first paint of the loading screen, where there is
  // no project scope to name.
  const filter = useFilterOptional();
  const project = filter?.state.project ?? 'all';
  const locale = useLocale();
  const needs = useNeeds(snapshot, project, seenAt);
  const area = areaOf(active);
  const head = useHeadHeight();

  const screen = screenLabel(active);
  const projectName = snapshot?.projects[project]?.name ?? project;
  useEffect(() => {
    const workspace = project === 'all' ? 'All projects' : projectName || 'No projects';
    document.title = `${needs ? `(${needs}) ` : ''}${screen} | ${workspace}`;
  }, [needs, screen, project, projectName]);

  // Factory, asked for from elsewhere, returns to the floor tab last open.
  const floorTab = useRef<string | null>(null);
  if (area === 'factory') floorTab.current = param(active, 'tab');

  const link = (hash: string) => keep(hash, window.location.hash, filter ? project : null);
  const items = NAV.map(i => ({
    ...i,
    on: i.area === area,
    href: link(i.area === 'factory' && area !== 'factory' ? withParams(i.hash, { tab: floorTab.current }) : i.hash),
    badge: i.area === 'factory' ? needs : 0,
  }));
  const links = (size: number) => items.map(i => (
    <a key={i.area} href={i.href} aria-current={i.on ? 'page' : undefined} title={`${i.label} (G ${i.kbd})`}>
      <i.Icon size={size} strokeWidth={1.75} aria-hidden="true" />
      <span>{i.label}</span>
      {i.badge > 0 && <b aria-label={`, ${i.badge} need you`}>{i.badge}</b>}
    </a>
  ));

  return (
    <FocusScopeContext.Provider value={scopeRef}>
      <FilterKeyContext.Provider value={filterKeyRef}>
        <div className="shell">
          <div ref={head} className="shell-head">
            <header className="tb">
              <a className="tb-mark" href={link('#/')} aria-label="2factory, home"><Sign height={24} /></a>
              {snapshot && <ProjectSwitcher snapshot={snapshot} />}
              <nav className="tb-nav" aria-label="Main">{links(16)}</nav>
              <div className="tb-tools">
                <button type="button" className="tb-btn" onClick={() => setPaletteOpen(true)} aria-label="Search (command palette)" title="Search">
                  <Search size={16} aria-hidden="true" />
                  <kbd aria-hidden="true">⌘K</kbd>
                </button>
                <button type="button" className="tb-btn" onClick={() => setHelpOpen(true)} aria-label="Keyboard shortcuts" title="Keyboard shortcuts">
                  <kbd aria-hidden="true">?</kbd>
                </button>
                <div className="tb-lang">
                  <Segmented label="Factory language" value={locale} items={LANGUAGES} onSelect={key => chooseLocale(key === 'vi' ? 'vi' : 'en')} />
                </div>
                <ThemeToggle />
              </div>
            </header>
            {bar}
          </div>
          <main className="flex-1 flex flex-col min-w-0 overflow-x-clip">{children}</main>
          <nav className="tabbar" aria-label="Main">{links(20)}</nav>
        </div>

        <CommandPalette
          open={paletteOpen}
          onClose={() => setPaletteOpen(false)}
          snapshot={snapshot}
        />
        <ShortcutsHelp open={helpOpen} onClose={() => setHelpOpen(false)} version={snapshot?.version} seenAt={seenAt} />
      </FilterKeyContext.Provider>
    </FocusScopeContext.Provider>
  );
}
