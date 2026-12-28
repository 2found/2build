// @vitest-environment jsdom
/* The top bar: its badge is the floor's own count, and every G-key lands. */
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ControlProvider } from '../contexts/ControlContext';
import { FilterProvider } from '../contexts/FilterContext';
import { BUILTIN } from '../lib/builtinFactory';
import { load, type Project, type Ticket } from '../lib/data';
import { toContract } from '../lib/factory';
import { G_ROUTES } from '../lib/keyboard';
import { areaOf, keep, redirect } from '../lib/routes';
import { Layout } from './Layout';

const at = new Date().toISOString();
const gate = (id: string): Ticket => ({
  project: '', id, title: id, status: 'in_review', kind: 'work', children: [], labels: [], blocked_by: [], updated_at: at, created_at: at,
  approval: { state: 'pending', kind: 'plan', note: '', requested_by: '', at },
});
const block = (tickets: Ticket[]): Project => ({ name: '', dir: '', tickets });
const snapshot = load({
  schema: 3, version: '1', home: { project: '', dir: '' }, line: { ...BUILTIN, name: 'line', check: { problems: [] } },
  projects: { a: block([gate('a-1'), gate('a-2')]), b: block([gate('b-1')]) }, workers: [], teams: [], warnings: [],
});

let root: Root;

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  localStorage.clear();
});
afterEach(() => {
  act(() => root.unmount());
  document.body.replaceChildren();
  vi.unstubAllGlobals();
});

function show(hash: string) {
  window.location.hash = hash;
  const el = document.body.appendChild(document.createElement('div'));
  root = createRoot(el);
  act(() => root.render(
    <FilterProvider projects={snapshot.projects}>
      <ControlProvider error={null} refresh={() => {}}>
        <Layout snapshot={snapshot} seenAt={Date.now()} active={hash}><p>page</p></Layout>
      </ControlProvider>
    </FilterProvider>,
  ));
  return el;
}

const press = (key: string) => act(() => { window.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true })); });

describe('the shell', () => {
  it.each(['all', 'a', 'b'])('badges Factory and the title with what needs you in %s', project => {
    const needs = toContract(snapshot, project, { connection: 'live', now: Date.now() }).needs.length;
    expect(needs).toBe(project === 'all' ? 3 : project === 'a' ? 2 : 1);
    const el = show(`#/plan?project=${project}`);
    expect(el.querySelector('.tb-nav a b')!.textContent).toBe(String(needs));
    expect(el.querySelector('.tabbar a b')!.textContent).toBe(String(needs));
    expect(document.title.startsWith(`(${needs}) Plan | `)).toBe(true);
  });

  it('has the five areas, and its links keep the project and the language', () => {
    const el = show('#/log?project=a&lang=vi&tab=journal');
    const links = [...el.querySelectorAll('.tb-nav a')];
    expect(links.map(a => a.querySelector('span')!.textContent)).toEqual(['Factory', 'Tickets', 'Plan', 'Numbers', 'Log']);
    expect(links.map(a => a.getAttribute('href'))).toEqual(
      ['#/', '#/tickets', '#/plan', '#/numbers', '#/log'].map(r => `${r}?project=a&lang=vi`));
    expect(links[4].getAttribute('aria-current')).toBe('page');
  });

  it('keeps the filters under All projects when an area or a tab is opened', async () => {
    show('#/tickets?project=all&status=blocked');
    const go = async (to: string) => {
      await act(async () => { window.location.hash = keep(to, window.location.hash); await new Promise(r => setTimeout(r, 5)); });
      expect(window.location.hash).toContain('status=blocked');
    };
    await go('#/plan');
    await go('#/plan?tab=board');
    await go('#/tickets');
    await go('#/tickets/a-1?in=a&focus=approval');
    expect(window.location.hash).toContain('project=all');
  });

  it('keeps every G-key, each landing on a page that exists', () => {
    expect(Object.keys(G_ROUTES).sort().join('')).toBe('acdfhilmnpst');
    show('#/log?project=a');
    for (const [key, to] of Object.entries(G_ROUTES)) {
      press('g');
      press(key);
      const [route, query] = to.split('?');
      expect(window.location.hash).toContain(route);
      if (query) expect(window.location.hash).toContain(query);
      expect(window.location.hash).toContain('project=a');
      expect(areaOf(window.location.hash)).not.toBeNull();
      expect(redirect(window.location.hash)).toBe(window.location.hash);
    }
  });

  it('remembers the chosen language', () => {
    const el = show('#/?project=a');
    const vi_ = [...el.querySelectorAll<HTMLButtonElement>('.tb-lang button')][1];
    act(() => vi_.click());
    expect(vi_.getAttribute('aria-pressed')).toBe('true');
    expect(localStorage.getItem('bbs:lang')).toBe('vi');
  });

  it('opens on every project, and remembers the one chosen in storage and the address', async () => {
    const needs = () => document.querySelector('.tb-nav a b')!.textContent;
    show('#/');
    expect(needs()).toBe('3');
    const go = async (hash: string) => act(async () => { window.location.hash = hash; await new Promise(r => setTimeout(r, 5)); });
    await go('#/?project=b');
    expect([needs(), localStorage.getItem('bbs:project')]).toEqual(['1', 'b']);
    act(() => root.unmount());
    document.body.replaceChildren();
    show('#/');
    expect(needs()).toBe('1');
    /* an address wins over memory; a project that is gone falls back to all */
    act(() => root.unmount());
    document.body.replaceChildren();
    show('#/?project=a');
    expect(needs()).toBe('2');
    await go('#/?project=gone');
    expect(needs()).toBe('3');
  });
});
