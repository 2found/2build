/* Bridge v2 in, contract v1 out: the whole adapter a sandboxed host needs.
   Protocol: 2agent docs/contracts/miniapp-bridge.md. Nothing here opens a
   connection; every read and action is a message to the parent. */
import type { Action, FactorySnapshot, Host } from '../contract';
import { mount, type Handle } from '../mount';

export const LEVEL = 4;
export const TIMEOUT_MS = 30_000;

/* a host's theme tokens (Soot's names) → the names the unit reads */
const TOKENS: Record<string, string[]> = {
  '--background': ['--surface-bg'], '--card': ['--surface-card'], '--surface-2': ['--surface-2'],
  '--foreground': ['--text-primary'], '--muted-foreground': ['--text-secondary'], '--border': ['--border-hairline'],
  '--primary': ['--accent'], '--primary-foreground': ['--accent-fg'], '--ring': ['--focus-ring'],
  '--success': ['--ok-text'], '--error': ['--signal-stuck', '--signal-stuck-text'],
};

/** Only mapped names pass, so a host token cannot collide with one of the unit's own. */
export function unitTokens(tokens: unknown): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [name, value] of Object.entries(tokens ?? {}))
    if (typeof value === 'string') for (const to of TOKENS[name] ?? []) out[to] = value;
  return out;
}

interface Failure { code: string; message: string }
interface Call { ok(output: unknown): void; no(error: Failure): void; timer: ReturnType<typeof setTimeout> }
interface Read { snapshot: FactorySnapshot; can: string[] }

/* what is drawn while the first read is on its way */
const opening = (): FactorySnapshot => ({
  contract: 1, at: new Date().toISOString(), connection: 'loading',
  factory: { name: '', source: null, roles: [], stages: [], gates: [], check: { at: new Date().toISOString(), problems: [] } },
  tickets: [], workers: [], needs: [], flow: null, upkeep: null, teams: [],
});

/** Speaks to `parent` for as long as the frame lives; returns how to stop. */
export function connect(root: HTMLElement, parent: Pick<Window, 'postMessage'> = window.parent): () => void {
  const calls = new Map<string, Call>();
  let ui: Handle | null = null;
  let last = opening(), granted: string[] = [];
  let count = 0, reads = 0, visible = true, owed = false;

  const send = (message: object) => parent.postMessage({ v: 2, ...message }, '*');

  const call = (mode: 'view' | 'action', name: string, input: unknown) => new Promise<unknown>((ok, no) => {
    const id = `c${++count}`;
    const timer = setTimeout(() => { calls.delete(id); no({ code: 'timeout', message: 'The host did not answer' }); }, TIMEOUT_MS);
    calls.set(id, { ok, no, timer });
    const request = mode === 'action' ? { request_id: `${Date.now().toString(36)}-${count}-${Math.random().toString(36).slice(2, 8)}` } : {};
    send({ type: 'call', id, mode, name, input, ...request });
  });

  const read = async () => {
    const mine = ++reads;
    try {
      const out = (await call('view', 'factory', {})) as Read;
      if (mine !== reads || !ui) return;          // a later read answers
      if (!out?.snapshot) throw new Error('no snapshot');
      last = out.snapshot;
      granted = out.can ?? [];
      ui.set({ can: granted });
      ui.update(last);
    } catch {
      if (mine !== reads || !ui) return;
      /* keep the last floor, say the connection is gone, and offer to read again */
      last = { ...last, connection: 'lost' };
      ui.set({ can: [...granted, 'retry'] });
      ui.update(last);
    }
  };

  /* a change while nobody looks is read when they do */
  const changed = () => { if (visible) void read(); else owed = true; };

  const onAction: Host['onAction'] = async (name: Action, input) => {
    if (name === 'retry' && last.connection === 'lost') return read();
    const output = await call('action', name, input);
    changed();
    return output;
  };

  /* a floor that is not rendered draws nothing, and the unit sees it is not shown and rests */
  const show = (next: boolean) => {
    if (next === visible) return;
    visible = next;
    root.style.display = next ? '' : 'none';
    if (next) { owed = false; void read(); }
  };

  const onMessage = (event: MessageEvent) => {
    const m = event.data;
    if (event.source !== parent || !m || m.v !== 2) return;
    if (m.type === 'result') {
      const waiting = calls.get(m.id);
      if (!waiting) return;
      calls.delete(m.id);
      clearTimeout(waiting.timer);
      if (m.ok === true) waiting.ok(m.output);
      else waiting.no({ code: String(m.error?.code ?? 'error'), message: String(m.error?.message ?? '') });
      return;
    }
    if (m.type === 'init') {
      const look = { theme: m.theme === 'dark' ? 'dark' as const : 'light' as const, locale: m.locale === 'en' ? 'en' as const : 'vi' as const, tokens: unitTokens(m.tokens) };
      /* a second init changes the look and language of the floor already drawn */
      if (ui) ui.set(look);
      else {
        ui = mount(root, { snapshot: last, can: [], ...look, onAction });
        void read();
      }
      if (typeof m.visible === 'boolean') show(m.visible);
      return;
    }
    if (!ui) return;
    if (m.type === 'theme') ui.set({ theme: m.theme === 'dark' ? 'dark' : 'light', tokens: unitTokens(m.tokens) });
    else if (m.type === 'shown') show(true);
    else if (m.type === 'hidden') show(false);
    else if (m.type === 'changed' && (visible || !owed)) changed();
  };

  addEventListener('message', onMessage);
  send({ type: 'ready', level: LEVEL });

  return () => {
    removeEventListener('message', onMessage);
    for (const waiting of calls.values()) clearTimeout(waiting.timer);
    calls.clear();
    ui?.destroy();
    ui = null;
  };
}
