/* Shared by the ticket page's jsdom tests: one made-up ticket, mounted with the
   api mocked by the test file. */
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { vi } from 'vitest';
import { BUILTIN } from '../../lib/builtinFactory';
import { ControlProvider } from '../../contexts/ControlContext';
import { FilterProvider } from '../../contexts/FilterContext';
import { load, type Snapshot, type Ticket, type TicketDetail as Detail } from '../../lib/data';
import { TicketDetail } from '../TicketDetail';

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

export const ID = 'bs-test01';
const AT = '2026-12-28T10:00:00Z';

/** The planning facts of the ticket's row. */
export function plan(over: Partial<Ticket> = {}): Partial<Ticket> {
  return { kind: 'work', product: 'clinic', role: 'swe', loop: { target_outcome: 'fewer missed visits' }, ...over };
}

export function detail(over: Partial<Detail> = {}): Detail {
  return {
    id: ID, title: 'Send reminders', status: 'in_progress', kind: 'work', branch: 'main', size: 'M',
    updated_at: AT, created_at: AT, children: [], labels: [], blocked_by: [],
    project_contract: null, requirement: '# Need\n\nText first.\n\nText second.', plan: '# Plan\n\nSteps.', design: null, report: null,
    prototype: null, manifest: null, repos: [], checkpoint: null, history: [], handoffs: [], verdicts: [], verdict_statuses: {},
    reviews: [], evidence: [], origin: null, relations: null, siblings: [], dag: null, ...over,
  };
}

/** A ticket with nothing on it yet. */
export const EMPTY: Partial<Detail> = { requirement: null, plan: null, branch: undefined };

export const PENDING = { state: 'pending' as const, kind: 'plan', note: 'Please look', requested_by: 'autopilot', at: AT };

export interface Given {
  detail?: Partial<Detail>;
  summary?: Partial<Ticket>;
  snapshot?: Partial<Snapshot>;
}

/* What `/api/tickets/{project}/{ticket}` answers: the detail last shown. */
let served = detail();

export function snapshotOf({ detail: d, summary, snapshot }: Given = {}): Snapshot {
  served = detail(d);
  const row: Ticket = { ...served, project: 'clinic', ...plan(), ...summary };
  return load(structuredClone({
    schema: 3, version: '1', home: { project: '', dir: '' }, line: { ...BUILTIN, name: 'line', check: { problems: [] } },
    projects: { clinic: { name: '', dir: '', tickets: [row] } }, workers: [], teams: [], warnings: [], orca: 'ready', ...snapshot,
  }));
}

function serve(snapshot: Snapshot) {
  vi.stubGlobal('fetch', vi.fn(async (url: string) => {
    const found = /^\/api\/tickets\/([^/]+)\/([^/?]+)$/.exec(String(url));
    const row = found && snapshot.projects[found[1]]?.tickets.find(t => t.id === found[2]);
    return row
      ? new Response(JSON.stringify({ ...served, title: row.title }), { headers: { 'Content-Type': 'application/json' } })
      : new Response(JSON.stringify({ error: 'not found' }), { status: 404 });
  }));
}

export const lead = (id: string) => ({
  id, owner: '', project_dir: '/repo', workspace_dir: '', workspace_ref: '', workspace_title: '', session: '',
  status: 'working', heartbeat: new Date().toISOString(), unreachable: '', assigned: 0,
});

let root: Root | null = null;

export async function unmount() {
  await act(async () => root?.unmount());
  vi.unstubAllGlobals();
  root = null;
  document.body.replaceChildren();
}

/** The timers the page leans on: a focus handed over after a dialog closes. */
export const settle = () => act(() => new Promise<void>(resolve => setTimeout(resolve, 5)));

export async function show(given: Given = {}, { hash = `#/tickets/${ID}`, lost = null as string | null } = {}) {
  window.location.hash = hash;
  const el = document.body.appendChild(document.createElement('main'));
  root = createRoot(el);
  const refresh = vi.fn();
  const render = async (next: Given) => {
    const snapshot = snapshotOf(next);
    serve(snapshot);
    await act(async () => {
      root!.render(
        <FilterProvider projects={snapshot.projects}>
          <ControlProvider error={lost} refresh={refresh}>
            <TicketDetail snapshot={snapshot} ticketId={ID} />
          </ControlProvider>
        </FilterProvider>,
      );
    });
    await settle();
  };
  await render(given);

  const all = (selector: string) => [...el.querySelectorAll<HTMLElement>(selector)];
  const button = (name: string, within: Element = el) => {
    const found = [...within.querySelectorAll<HTMLButtonElement>('button')].find(b => b.textContent!.trim() === name);
    if (!found) throw new Error(`no button "${name}"`);
    return found;
  };
  return {
    el, refresh, render, all, button,
    $: (selector: string) => el.querySelector<HTMLElement>(selector),
    text: () => el.textContent!,
    async click(target: string | HTMLElement) {
      const node = typeof target === 'string' ? button(target) : target;
      await act(async () => {
        node.focus();
        node.click();
      });
      await settle();
    },
    /** Type into a React-controlled field. */
    async type(field: HTMLElement, value: string) {
      const proto = field instanceof HTMLTextAreaElement ? HTMLTextAreaElement : field instanceof HTMLSelectElement ? HTMLSelectElement : HTMLInputElement;
      const set = Object.getOwnPropertyDescriptor(proto.prototype, 'value')!.set!;
      await act(async () => {
        set.call(field, value);
        field.dispatchEvent(new Event(field instanceof HTMLSelectElement ? 'change' : 'input', { bubbles: true }));
      });
    },
    async key(key: string) {
      await act(async () => {
        document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
      });
      await settle();
    },
  };
}
