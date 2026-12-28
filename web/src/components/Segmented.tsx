// One row of choices where one is on: an area's sub-views (links, so each has an
// address) or a setting (buttons). `Area` hands a page its area's title and
// sub-views; the TopBar of whichever view is showing draws them.

import { createContext, type ReactNode } from 'react';
import { useFilter } from '../contexts/FilterContext';
import { keep, withParams } from '../lib/routes';

export function Segmented({ label, value, items, onSelect }: {
  label: string;
  value: string;
  items: { key: string; label: string; href?: string; title?: string }[];
  onSelect?: (key: string) => void;
}) {
  return (
    <div className="seg" role="group" aria-label={label}>
      {items.map(i => (i.href
        ? <a key={i.key} href={i.href} title={i.title} aria-current={i.key === value ? 'page' : undefined}>{i.label}</a>
        : <button key={i.key} type="button" title={i.title} aria-pressed={i.key === value} onClick={() => onSelect?.(i.key)}>{i.label}</button>))}
    </div>
  );
}

export const SubNav = createContext<{ title: string; tabs: ReactNode } | null>(null);

export function Area({ title, route, tab, tabs, children }: {
  title: string;
  route: string;
  tab: string;
  tabs: [key: string, label: string][];
  children: ReactNode;
}) {
  const { state } = useFilter();
  const items = tabs.map(([key, label]) => ({
    key, label, href: keep(withParams(route, { tab: key }), window.location.hash, state.project),
  }));
  return (
    <SubNav.Provider value={{ title, tabs: <Segmented label={`${title} views`} value={tab} items={items} /> }}>
      {children}
    </SubNav.Provider>
  );
}
