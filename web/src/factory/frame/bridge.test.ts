// @vitest-environment jsdom
/* The bridge against a host that is only what the protocol says. */
import { act } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fixture } from '../fixtures';
import { connect, LEVEL, TIMEOUT_MS, unitTokens } from './bridge';

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

type Sent = { v: number; type: string; id: string; mode: string; name: string; input: unknown; request_id?: string; level?: number };

const CAN = ['pause', 'resume', 'open_need'];
let sent: Sent[], root: HTMLElement, stop: () => void;
const parent = { postMessage: (m: Sent) => { sent.push(m); } } as unknown as Window;

/** a message as the window receives it, from `source` */
const hear = (data: object, source: unknown = parent) => act(async () => {
  const event = new MessageEvent('message', { data });
  Object.defineProperty(event, 'source', { value: source });
  window.dispatchEvent(event);
});
const host = (message: object) => hear({ v: 2, ...message });
const init = (over: object = {}) => host({ type: 'init', level: 4, theme: 'light', locale: 'en', tokens: {}, ...over });
const calls = (mode: string) => sent.filter(m => m.type === 'call' && m.mode === mode);
const answer = (id: string, output: unknown) => host({ type: 'result', id, ok: true, output });
const answerRead = (snapshot = fixture('busy'), can = CAN) => answer(calls('view').at(-1)!.id, { snapshot, can });
const $ = (selector: string) => root.querySelector<HTMLElement>(selector);
const click = (target: string | HTMLElement) => act(async () => { const n = typeof target === 'string' ? $(target)! : target; n.focus(); n.click(); });
const button = (text: string) => [...root.querySelectorAll<HTMLButtonElement>('.fx-panel footer button')].find(b => b.textContent === text)!;

beforeEach(() => {
  sent = [];
  root = document.body.appendChild(document.createElement('div'));
  stop = connect(root, parent);
});
afterEach(async () => {
  await act(async () => stop());
  vi.useRealTimers();
  document.body.replaceChildren();
});

describe('handshake', () => {
  it('says ready once, and listens to its parent on v 2 only', async () => {
    expect(sent).toEqual([{ v: 2, type: 'ready', level: LEVEL }]);
    await hear({ v: 2, type: 'init', theme: 'dark', locale: 'vi' }, {});
    await hear({ v: 1, type: 'init', theme: 'dark', locale: 'vi' });
    await host({ type: 'something_new' });
    expect(root.childNodes).toHaveLength(0);
    expect(sent).toHaveLength(1);
  });

  it('draws the floor from the factory view, with what the host grants', async () => {
    await init();
    expect(sent.at(-1)).toMatchObject({ type: 'call', mode: 'view', name: 'factory', input: {} });
    expect(sent.at(-1)!.request_id).toBeUndefined();
    await answerRead();
    expect($('.fx-building')).not.toBeNull();
    expect($('[data-tab=teams]')).toBeNull();
    expect($('.fx-switch')).toBeNull();
    await click('.fx-crewlist [data-worker=cc-4f1a]');
    expect(button('Pause')).toBeDefined();
    expect(button('Cancel ticket')).toBeUndefined();
  });
});

describe('actions', () => {
  beforeEach(async () => { await init(); await answerRead(); await click('.fx-crewlist [data-worker=cc-4f1a]'); });

  it('sends each with its own request_id and reads again', async () => {
    await click(button('Pause'));
    const action = calls('action')[0];
    expect(action).toMatchObject({ name: 'pause', input: { ticket: 'lc-131' } });
    expect(action.request_id).toMatch(/.{8,}/);
    await answer(action.id, {});
    expect(calls('view')).toHaveLength(2);
    const paused = fixture('busy');
    paused.tickets.find(k => k.id === 'lc-131')!.state = 'paused';
    paused.workers = paused.workers.filter(w => w.ticket !== 'lc-131');
    await answerRead(paused);
    await click('[data-tab=list]');
    expect($('tr[data-ticket=lc-131]')!.textContent).toContain('Paused');
    await click('.fx-table tr[data-ticket=lc-131]');
    await click(button('Resume'));
    expect(calls('action')[1].request_id).not.toBe(action.request_id);
  });

  it('shows the host message when it refuses', async () => {
    await click(button('Pause'));
    await host({ type: 'result', id: calls('action')[0].id, ok: false, error: { code: 'refused', message: 'Not while it is landing' } });
    expect($('.fx-panel [role=alert]')!.textContent).toBe('Not while it is landing');
    expect(calls('view')).toHaveLength(1);
  });
});

describe('after the first read', () => {
  it('reads again on changed, and keeps the newest answer', async () => {
    await init();
    await answerRead();
    await host({ type: 'changed', lists: ['tasks'] });
    await host({ type: 'changed', lists: ['tasks'] });
    const [, older, newer] = calls('view');
    await answer(newer.id, { snapshot: fixture('idle'), can: CAN });
    await answer(older.id, { snapshot: fixture('busy'), can: CAN });
    expect(root.querySelectorAll('.fx-worker')).toHaveLength(0);
  });

  it('switches theme and language live, without a second floor or read', async () => {
    await init();
    await answerRead();
    const floor = $('.fx')!;
    await host({ type: 'theme', theme: 'dark', tokens: { '--primary': 'rgb(1, 2, 3)' } });
    expect([floor.dataset.theme, floor.style.getPropertyValue('--accent')]).toEqual(['dark', 'rgb(1, 2, 3)']);
    await init({ theme: 'dark', locale: 'vi' });
    expect(floor.lang).toBe('vi');
    expect($('.fx')).toBe(floor);
    expect(calls('view')).toHaveLength(1);
  });

  it('rests while hidden and catches up when shown', async () => {
    await init();
    await answerRead();
    await host({ type: 'hidden' });
    expect(root.style.display).toBe('none');
    await host({ type: 'changed', lists: ['tasks'] });
    await host({ type: 'changed', lists: ['tasks'] });
    expect(calls('view')).toHaveLength(1);
    await host({ type: 'shown' });
    expect(root.style.display).toBe('');
    expect(calls('view')).toHaveLength(2);
  });

  it('starts hidden when init says so', async () => {
    await init({ visible: false });
    expect(root.style.display).toBe('none');
  });

  it('says the connection is gone when a read gets no answer, and offers Retry', async () => {
    vi.useFakeTimers();
    await init();
    await answerRead();
    await host({ type: 'changed', lists: ['tasks'] });
    await act(async () => { vi.advanceTimersByTime(TIMEOUT_MS); });
    expect($('.fx-bar.is-lost')).not.toBeNull();
    expect($('.fx-building')).not.toBeNull();
    await click('.fx-bar.is-lost button');
    expect(calls('view')).toHaveLength(3);
    expect(calls('action')).toHaveLength(0);
    await answerRead();
    expect($('.fx-bar.is-lost')).toBeNull();
  });
});

describe('unitTokens', () => {
  it('renames the host tokens it knows and drops the rest', () => {
    expect(unitTokens({ '--primary': 'red', '--error': 'blue', '--go': 'x', '--fx-ink': 'x', '--card': 7 }))
      .toEqual({ '--accent': 'red', '--signal-stuck': 'blue', '--signal-stuck-text': 'blue' });
    expect(unitTokens(undefined)).toEqual({});
  });
});
