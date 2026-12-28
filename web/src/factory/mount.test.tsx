// @vitest-environment jsdom
/* Lifecycle, contract number, capabilities, languages and the quiet floor. */
import { act } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Action } from './contract';
import { fixture, SCENARIOS } from './fixtures';
import { DICTS, words } from './i18n';
import { FULL, show } from './testing';

const observers = new Set<object>();
beforeEach(() => {
  observers.clear();
  vi.stubGlobal('ResizeObserver', class { observe() { observers.add(this); } disconnect() { observers.delete(this); } });
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  document.body.replaceChildren();
});

describe('mount, update, destroy', () => {
  it('leaves no node, timer or listener behind', async () => {
    await (await show()).destroy();             // React adds its one document listener once per page
    document.querySelector('div');              // and jsdom's selector engine its own, on first use
    vi.useFakeTimers();
    const added = [vi.spyOn(window, 'addEventListener'), vi.spyOn(document, 'addEventListener')];
    const ui = await show('busy');
    expect(observers.size).toBeGreaterThan(0);
    await ui.update(fixture('crowd'));
    await ui.click('.fx-plate');
    await act(async () => ui.ui.destroy());
    await act(async () => { vi.runOnlyPendingTimers(); });
    expect(ui.el.childNodes).toHaveLength(0);
    expect(vi.getTimerCount()).toBe(0);
    expect(observers.size).toBe(0);
    for (const spy of added) expect(spy).not.toHaveBeenCalled();
    /* a late call from the host is ignored, not an error */
    ui.ui.update(fixture('busy'));
    ui.ui.set({ theme: 'dark' });
    ui.ui.destroy();
    expect(ui.el.childNodes).toHaveLength(0);
  });

  it('follows the theme, language and tokens of its host, but keeps the scene colours', async () => {
    const ui = await show('busy', { tokens: { '--accent': 'rgb(1, 2, 3)', '--fx-shell': 'red' } });
    const root = ui.$('.fx')!;
    expect(root.style.getPropertyValue('--accent')).toBe('rgb(1, 2, 3)');
    expect(root.style.getPropertyValue('--fx-shell')).toBe('');
    await ui.set({ theme: 'dark', locale: 'vi', tokens: { '--surface-bg': 'rgb(4, 5, 6)' } });
    expect([root.dataset.theme, root.lang]).toEqual(['dark', 'vi']);
    expect(root.style.getPropertyValue('--accent')).toBe('');
    expect(root.style.getPropertyValue('--surface-bg')).toBe('rgb(4, 5, 6)');
    expect(ui.$('.fx-needs h2')!.textContent).toContain('Cần bạn');
    await ui.destroy();
  });

  it('tells the host which tab the person chose, and takes the one the host sets', async () => {
    const onView = vi.fn();
    const ui = await show('busy', { view: 'list', onView });
    expect(ui.$('.fx-table')).not.toBeNull();
    await ui.click('[data-tab=setup]');
    expect(onView).toHaveBeenCalledWith('setup');
    await ui.set({ view: 'floor' });
    expect(ui.$('.fx-building')).not.toBeNull();
    expect(onView).toHaveBeenCalledTimes(1);
    await ui.destroy();
  });
});

describe('another contract number', () => {
  it('shows one line and nothing else', async () => {
    const ui = await show({ contract: 2, at: new Date().toISOString() } as never);
    expect(ui.$('.fx')!.textContent).toBe('This factory needs a newer view');
    expect(ui.all('button')).toHaveLength(0);
    await ui.update(fixture('busy'));
    expect(ui.$('.fx-building')).not.toBeNull();
    await ui.destroy();
  });
});

describe('capabilities', () => {
  const paused = () => {
    const s = fixture('busy');
    s.tickets = s.tickets.map(k => (k.id === 'lc-131' ? { ...k, state: 'paused' } : k));
    return s;
  };
  type Show = Awaited<ReturnType<typeof show>>;
  const ticketPanel = (id: string) => async (ui: Show) => {
    await ui.click('[data-tab=list]');
    await ui.click(`tr[data-ticket="${id}"]`);
  };
  const footer = (text: string) => (ui: Show) => ui.all('.fx-panel footer button').some(b => b.textContent === text);
  const cases: [Action, Parameters<typeof show>[0], (ui: Show) => Promise<void>, (ui: Show) => boolean][] = [
    ['create_ticket', 'empty', async () => {}, ui => !!ui.$('.fx-needs .fx-btn')],
    ['pause', 'busy', ticketPanel('lc-131'), footer('Pause')],
    ['resume', paused(), ticketPanel('lc-131'), footer('Resume')],
    ['cancel', 'busy', ticketPanel('lc-131'), footer('Cancel ticket')],
    ['open_ticket', 'busy', ticketPanel('lc-131'), footer('Open ticket')],
    ['upkeep_set', 'busy', async () => {}, ui => !!ui.$('.fx-switch')],
    ['upkeep_run', 'busy', async ui => ui.click('[data-tab=setup]'), ui => ui.all('.fx-upset button').some(b => b.textContent === 'Run once')],
    ['teams', 'busy', async () => {}, ui => !!ui.$('[data-tab=teams]')],
    ['spawn_team', 'busy', async ui => ui.click('[data-tab=teams]'), ui => !!ui.$('.fx-pagehead .fx-btn')],
    ['retire_team', 'busy', async ui => ui.click('[data-tab=teams]'), ui => !!ui.$('.fx-teams .fx-btn')],
    ['retry', 'lost', async () => {}, ui => !!ui.$('.fx-bar.is-lost button')],
  ];

  it.each(cases)('without %s its control is not there', async (action, scenario, reach, present) => {
    for (const can of [FULL, FULL.filter(a => a !== action)]) {
      const ui = await show(scenario, { can });
      await reach(ui);
      expect(present(ui), `can ${can.includes(action)}`).toBe(can.includes(action));
      await ui.destroy();
    }
  });

  it('a need is still reachable when the host can open nothing', async () => {
    const ui = await show('busy', { can: [] });
    expect(ui.$('[data-need=n1] .fx-go')!.textContent).toBe('See');
    await ui.click('[data-need=n1]');
    expect(ui.$('.fx-panel')!.textContent).toContain('Waiting for your go');
    expect(ui.all('.fx-panel footer button')).toHaveLength(0);
    expect(ui.onAction).not.toHaveBeenCalled();
    await ui.destroy();
  });

  it('asks the host to open a need with what it is', async () => {
    const ui = await show();
    await ui.click('[data-need=n1]');
    expect(ui.onAction).toHaveBeenCalledWith('open_need', { need: 'n1', ticket: 'lc-121', kind: 'gate' });
    await ui.destroy();
    const only = await show('busy', { can: ['open_ticket'] });
    await only.click('[data-need=n1]');
    expect(only.onAction).toHaveBeenCalledWith('open_ticket', { ticket: 'lc-121' });
    await only.destroy();
  });
});

describe('every fixture in both languages', () => {
  it('has every key in both', () => {
    expect(Object.keys(DICTS.vi).sort()).toEqual(Object.keys(DICTS.en).sort());
    for (const dict of Object.values(DICTS)) for (const text of Object.values(dict)) expect(text).not.toBe('');
  });

  it.each(SCENARIOS)('%s renders each view with no hole in its words', async name => {
    for (const locale of ['en', 'vi'] as const) {
      const ui = await show(name, { locale });
      for (const view of ['floor', 'list', 'teams', 'setup'] as const) {
        await ui.set({ view });
        const root = ui.$('.fx')!;
        const said = root.textContent + [...root.querySelectorAll('[aria-label],[title]')].map(n => `${n.getAttribute('aria-label')} ${n.getAttribute('title')}`).join(' ');
        expect(said).not.toMatch(/undefined|NaN|\[object|\{\w+\}|\b[abks]_[a-z]+\b|Invalid Date/);
      }
      await ui.destroy();
    }
  }, 20_000);                     // eight full floors: near the default limit on a busy machine

  it('translates a problem by its code when the host sent no such language', () => {
    const vi_ = words('vi');
    expect(vi_.problem({ code: 'unreachable', text: 'Nothing leads here.' })).toBe(DICTS.vi.p_unreachable);
    expect(vi_.problem({ code: 'new_code', text: 'Something new.' })).toBe('Something new.');
    expect(vi_.problem({ code: 'unreachable', text: { en: 'a', vi: 'b' } })).toBe('b');
    expect(words('en').problem({ code: 'unknown_field', text: 'Unknown field “x”.' })).toBe('Unknown field “x”.');
  });
});

describe('an idle factory', () => {
  it('has no lit room and nothing animated', async () => {
    const ui = await show('idle');
    for (const selector of ['.is-lit', '.is-dim', '.is-acting', '.is-awake', '.fx-chimney i', '.fx-beacon.is-on', '.fx-worker', '.is-riding'])
      expect(ui.all(selector), selector).toHaveLength(0);
    expect(ui.all('.fx-room.is-off')).toHaveLength(9);
    await ui.destroy();
  });
});
