/* Shared by the ticket page's jsdom tests: one made-up ticket, mounted with the
   api mocked by the test file. */
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { vi } from 'vitest';
import { ControlProvider } from '../../contexts/ControlContext';
import { FilterProvider } from '../../contexts/FilterContext';
import { normalizeSnapshot, type DataSource, type PlanRow, type Snapshot, type TicketDetail as Detail, type TicketSummary } from '../../lib/data';
import { TicketDetail } from '../TicketDetail';

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

export const ID = 'bs-test01';
const AT = '2026-12-28T10:00:00Z';

export function plan(over: Partial<PlanRow> = {}): PlanRow {
  return {
    id: ID, title: 'Send reminders', kind: 'work', status: 'in_progress', product: 'clinic', role: 'swe', person: '', assignee: '',
    labels: [], parent: '', children: [], milestone: '', phase: '', start: '', due: '', done_at: '', control: '',
    blocked_by: [], ready: false, check_due: '', check_overdue: false, loop: { target_outcome: 'fewer missed visits' }, updated_at: AT, ...over,
  };
}

export function detail(over: Partial<Detail> = {}): Detail {
  return {
    id: ID, title: 'Send reminders', status: 'in_progress', phase: null, branch: 'main', parent: null, size: 'M',
    updated_at: AT, created_at: AT, assignee: null, control: null, approval: null, children: null, run: null,
    project_contract: null, requirement: '# Need\n\nText first.\n\nText second.', plan: '# Plan\n\nSteps.', design: null, report: null,
    prototype: null, manifest: null, repos: [], checkpoint: null, history: [], handoffs: [], verdicts: [], verdict_statuses: {},
    reviews: [], evidence: [], origin: null, relations: null, siblings: [], dag: null, ...over,
  };
}

/** A ticket with nothing on it yet. */
export const EMPTY: Partial<Detail> = { requirement: null, plan: null, branch: null };

export const PENDING = { state: 'pending' as const, kind: 'plan', note: 'Please look', requested_by: 'autopilot', at: AT };

export interface Given {
  detail?: Partial<Detail>;
  summary?: Partial<TicketSummary>;
  snapshot?: Partial<Snapshot>;
}

export function snapshotOf({ detail: d, summary, snapshot }: Given = {}): Snapshot {
  const full = detail(d);
  const row: TicketSummary = { ...full, planning: plan(), ...summary };
  return normalizeSnapshot({
    meta: { schema_version: 2, generated_at: AT, babysit_version: '1', active_project: null, truncations: [] },
    projects: {
      clinic: { tickets: [row], ticketDetail: { [ID]: full }, timeline: [], analytics: { rows: [], per_skill: [], per_day: [], outcome: [] } },
    },
    decisions: [], skillEvents: [], journalTail: [], sessions: { count: 0, sessions: [] }, foremen: [], ...snapshot,
  });
}

export const lead = (id: string) => ({
  id, owner: '', project_dir: '/repo', workspace_dir: '', workspace_ref: '', workspace_title: '', session: '',
  status: 'working', heartbeat: new Date().toISOString(), unreachable: '', assigned: 0,
});

let root: Root | null = null;

export async function unmount() {
  await act(async () => root?.unmount());
  root = null;
  document.body.replaceChildren();
}

/** The timers the page leans on: a focus handed over after a dialog closes. */
export const settle = () => act(() => new Promise<void>(resolve => setTimeout(resolve, 5)));

export async function show(given: Given = {}, { hash = `#/tickets/${ID}`, source = 'server' as DataSource } = {}) {
  window.location.hash = hash;
  const el = document.body.appendChild(document.createElement('main'));
  root = createRoot(el);
  const refresh = vi.fn();
  const render = async (next: Given) => {
    const snapshot = snapshotOf(next);
    await act(async () => {
      root!.render(
        <FilterProvider projects={snapshot.projects}>
          <ControlProvider source={source} error={null} refresh={refresh}>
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
