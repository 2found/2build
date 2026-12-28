/* Shared by the jsdom tests: mount a fixture the way a host would. */
import { act } from 'react';
import { vi } from 'vitest';
import type { Action, FactorySnapshot, Host } from './contract';
import { fixture, type Scenario } from './fixtures';
import { mount, type Handle } from './mount';

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

export const FULL: Action[] = ['open_need', 'open_ticket', 'create_ticket', 'pause', 'resume', 'cancel', 'upkeep_set', 'upkeep_run', 'teams', 'spawn_team', 'retire_team', 'retry'];

export interface Mounted {
  el: HTMLElement;
  ui: Handle;
  onAction: ReturnType<typeof vi.fn<Host['onAction']>>;
  update(s: FactorySnapshot): Promise<void>;
  set(p: Parameters<Handle['set']>[0]): Promise<void>;
  $(selector: string): HTMLElement | null;
  all(selector: string): HTMLElement[];
  click(target: string | HTMLElement): Promise<void>;
  key(key: string, shift?: boolean): Promise<void>;
  destroy(): Promise<void>;
}

export async function show(scenario: Scenario | FactorySnapshot = 'busy', host: Partial<Host> = {}): Promise<Mounted> {
  const el = document.body.appendChild(document.createElement('div'));
  const onAction = vi.fn<Host['onAction']>(async () => ({}));
  let ui!: Handle;
  await act(async () => {
    ui = mount(el, { snapshot: typeof scenario === 'string' ? fixture(scenario) : scenario, can: FULL, theme: 'light', locale: 'en', onAction, ...host });
  });
  const $ = (selector: string) => el.querySelector<HTMLElement>(selector);
  return {
    el, ui, onAction, $,
    all: selector => [...el.querySelectorAll<HTMLElement>(selector)],
    update: s => act(async () => ui.update(s)),
    set: p => act(async () => ui.set(p)),
    async click(target) {
      const node = typeof target === 'string' ? $(target) : target;
      if (!node) throw new Error(`nothing to click: ${String(target)}`);
      await act(async () => { node.focus(); node.click(); });
    },
    key: (key, shift = false) => act(async () => {
      document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key, shiftKey: shift, bubbles: true }));
    }),
    async destroy() {
      await act(async () => ui.destroy());
      el.remove();
    },
  };
}
