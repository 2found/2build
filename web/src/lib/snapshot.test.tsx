// @vitest-environment jsdom
/* The poll: an unchanged answer redraws nothing and still counts as news. */
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, expect, it, vi } from 'vitest';
import { useSnapshot } from './useSnapshot';

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it('sends the ETag back and keeps the same object on 304', async () => {
  vi.useFakeTimers({ now: Date.parse('2026-12-28T12:00:00Z') });
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  const fetch = vi.fn(async (_url: string, init: RequestInit) =>
    (init.headers as Record<string, string>)['If-None-Match']
      ? new Response(null, { status: 304 })
      : new Response(JSON.stringify({ schema: 3, projects: {} }), { headers: { ETag: '"a1"' } }));
  vi.stubGlobal('fetch', fetch);

  let seen!: ReturnType<typeof useSnapshot>;
  let renders = 0;
  const Probe = () => {
    renders++;
    seen = useSnapshot();
    return null;
  };
  const root = createRoot(document.createElement('div'));
  await act(async () => root.render(<Probe />));
  const first = seen.snapshot, at = seen.seenAt, drawn = renders;
  expect(first).not.toBeNull();

  await act(async () => { await vi.advanceTimersByTimeAsync(3000); });
  expect(fetch).toHaveBeenCalledTimes(2);
  expect((fetch.mock.calls[1][1].headers as Record<string, string>)['If-None-Match']).toBe('"a1"');
  expect(seen.snapshot).toBe(first);
  expect(renders).toBe(drawn);
  await act(async () => seen.refresh());
  expect(seen.snapshot).toBe(first);
  expect(Date.now()).toBeGreaterThan(at);
  act(() => root.unmount());
});
