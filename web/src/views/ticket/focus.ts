// Where the reader is on the ticket page: the tab and the `?focus=` a link asked
// for, both kept in the hash, and the keyboard focus, which must not fall to the
// page body when the control it was on goes away.

import { useCallback, useEffect, useState, type RefObject } from 'react';
import { parseHash, replaceHashQuery } from '../../lib/hash';

export type Tab = 'overview' | 'documents' | 'evidence' | 'project' | 'history';
export const TABS: [Tab, string][] = [
  ['overview', 'Overview'], ['documents', 'Documents'], ['evidence', 'Evidence'], ['project', 'Project'], ['history', 'History'],
];

/** What a "needs you" link asks to land on. */
export type Goal = 'approval' | 'stuck' | 'decide' | 'actual';
const GOALS: Goal[] = ['approval', 'stuck', 'decide', 'actual'];

function read(ticket: string) {
  const { route, query } = parseHash(window.location.hash);
  if (route !== `/tickets/${ticket}` && route !== `/tickets/${encodeURIComponent(ticket)}`) return null;
  const q = new URLSearchParams(query);
  return {
    tab: TABS.find(([key]) => key === q.get('tab'))?.[0] ?? null,
    goal: GOALS.find(g => g === q.get('focus')) ?? null,
  };
}

/* One key at a time, the others byte for byte: the filters own theirs. */
function setParam(ticket: string, key: string, value: string | null) {
  if (!read(ticket)) return;
  const parts = parseHash(window.location.hash).query.split('&').filter(p => p && p.split('=')[0] !== key);
  if (value) parts.push(`${key}=${value}`);
  replaceHashQuery(parts.join('&'));
}

export function useTicketQuery(ticket: string) {
  const [state, setState] = useState(() => {
    const q = read(ticket);
    const planning = q?.goal === 'decide' || q?.goal === 'actual';
    return { tab: planning ? 'overview' as Tab : q?.tab ?? 'overview', goal: q?.goal ?? null };
  });

  useEffect(() => {
    const onHash = () => {
      const q = read(ticket);
      if (!q) return;
      const planning = q.goal === 'decide' || q.goal === 'actual';
      setState(s => ({ tab: planning ? 'overview' : q.tab ?? s.tab, goal: q.goal ?? s.goal }));
    };
    window.addEventListener('hashchange', onHash);
    return () => window.removeEventListener('hashchange', onHash);
  }, [ticket]);

  // Taken out of the address once held, so the same link works a second time.
  // A planning dialog is on Overview, so the link's own tab goes with it.
  useEffect(() => {
    if (!state.goal) return;
    if (state.goal === 'decide' || state.goal === 'actual') setParam(ticket, 'tab', null);
    setParam(ticket, 'focus', null);
  }, [ticket, state.goal]);

  const setTab = useCallback((tab: Tab) => {
    setState(s => ({ ...s, tab }));
    setParam(ticket, 'tab', tab === 'overview' ? null : tab);
  }, [ticket]);
  const done = useCallback(() => setState(s => ({ ...s, goal: null })), []);

  return { tab: state.tab, goal: state.goal, setTab, done };
}

/** Put the keyboard on a control in a section, or on the section itself. */
export function reveal(section: HTMLElement, control?: HTMLElement | null) {
  const usable = control && !(control as HTMLButtonElement).disabled;
  (usable ? control : section).focus({ preventScroll: true });
}

const CONTROLS = 'button:not([disabled]), a[href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), summary';

/**
 * When the focused control is removed or disabled — an answered approval, a
 * Pause that became Resume, a dialog whose trigger is gone — move the keyboard
 * to what took its place: a control beside it, else the nearest
 * `data-focus-home` (its first control when marked "control"), else `fallback`.
 */
export function useKeepFocus(root: RefObject<HTMLElement | null>, fallback: RefObject<HTMLElement | null>) {
  useEffect(() => {
    const page = root.current;
    if (!page) return;
    let last: { node: HTMLElement; parent: HTMLElement | null; homes: HTMLElement[] } | null = null;
    let waiting: { node: HTMLElement; at: HTMLElement } | null = null;
    let timer = 0;

    const remember = (node: HTMLElement) => {
      const homes: HTMLElement[] = [];
      for (let el = node.parentElement; el && el !== page; el = el.parentElement) {
        if (el.hasAttribute('data-focus-home')) homes.push(el);
      }
      last = { node, parent: node.parentElement, homes };
    };
    const onFocus = (e: FocusEvent) => {
      const node = e.target as HTMLElement;
      if (page.contains(node)) remember(node);
      else last = null;
    };
    // A click on nothing is the reader letting go: leave the focus alone then.
    const onDown = (e: MouseEvent) => {
      const target = e.target as Element;
      if (!target.closest(`${CONTROLS}, label, [tabindex]`) && !page.querySelector('[role="dialog"]')) last = null;
    };

    const check = () => {
      const active = document.activeElement;
      if (waiting && active === waiting.at && waiting.node.isConnected && !(waiting.node as HTMLButtonElement).disabled) {
        const { node } = waiting;
        waiting = null;
        node.focus();
        return;
      }
      if (!last) return;
      const { node, parent, homes } = last;
      const disabled = node.isConnected && (node as HTMLButtonElement).disabled;
      if (node.isConnected && !disabled) return;
      if (active && active !== document.body && active !== node) return;
      let to = !node.isConnected && parent?.isConnected ? parent.querySelector<HTMLElement>(CONTROLS) : null;
      if (!to) {
        // A whole set of controls gone (the pause banner): the page has another.
        const home = homes.find(h => h.isConnected)
          ?? (homes.some(h => h.dataset.focusHome === 'control') ? page.querySelector<HTMLElement>('[data-focus-home="control"]') : null);
        to = home
          ? (home.dataset.focusHome === 'control' && home.querySelector<HTMLElement>(CONTROLS)) || home
          : fallback.current;
      }
      if (!to) return;
      to.focus({ preventScroll: true });
      // A button that is only busy gets the keyboard back when it is done.
      waiting = disabled && document.activeElement === to ? { node, at: to } : null;
    };

    const changes = new MutationObserver(() => {
      window.clearTimeout(timer);
      // After the dialogs have handed focus back themselves.
      timer = window.setTimeout(check, 0);
    });
    changes.observe(page, { childList: true, subtree: true, attributes: true, attributeFilter: ['disabled'] });
    // A `?focus=` handled on the first paint got there before this listener did.
    if (document.activeElement && page.contains(document.activeElement)) remember(document.activeElement as HTMLElement);
    document.addEventListener('focusin', onFocus);
    document.addEventListener('mousedown', onDown);
    return () => {
      changes.disconnect();
      window.clearTimeout(timer);
      document.removeEventListener('focusin', onFocus);
      document.removeEventListener('mousedown', onDown);
    };
  }, [root, fallback]);
}
