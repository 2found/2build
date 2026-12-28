import { useCallback, useEffect, useRef, useState } from 'react';
import { fetchSnapshot, type Snapshot } from './data';

export const POLL_MS = 3000;

export interface SnapshotState {
  snapshot: Snapshot | null;
  error: string | null;
  /** When the server last answered well, with news (200) or without (304). */
  seenAt: number;
  /** Re-read now, replacing a read in flight. */
  refresh: () => void;
}

/**
 * The poll. An unchanged answer is a 304: the snapshot stays the same object and
 * nothing is redrawn. It runs only while the tab is visible.
 */
export function useSnapshot(): SnapshotState {
  const [snapshot, setSnapshot] = useState<Snapshot | null>(null);
  const [error, setError] = useState<string | null>(null);
  const etag = useRef('');
  // Set only on a change: React may redraw once even for the value it holds.
  const said = useRef<string | null>(null);
  const say = useCallback((next: string | null) => {
    if (said.current !== next) setError((said.current = next));
  }, []);
  const seenAt = useRef(0);
  // A read in flight when the next one starts is abandoned, so a slow answer
  // can never overwrite a newer one.
  const inFlight = useRef<AbortController | null>(null);

  const refresh = useCallback(() => {
    inFlight.current?.abort();
    const ctl = new AbortController();
    inFlight.current = ctl;
    fetchSnapshot(etag.current, ctl.signal)
      .then(news => {
        if (ctl.signal.aborted) return;
        seenAt.current = Date.now();
        if (news) {
          etag.current = news.etag;
          setSnapshot(news.snapshot);
        }
        say(null);
      })
      .catch((e: unknown) => {
        if (!ctl.signal.aborted) say(e instanceof Error ? e.message : String(e));
      })
      .finally(() => {
        if (inFlight.current === ctl) inFlight.current = null;
      });
  }, [say]);

  useEffect(() => {
    refresh();
    const tick = () => {
      // Skip rather than abort: a read slower than POLL_MS would otherwise
      // never be answered.
      if (document.visibilityState !== 'visible' || inFlight.current) return;
      refresh();
    };
    const timer = window.setInterval(tick, POLL_MS);
    document.addEventListener('visibilitychange', tick);
    return () => {
      window.clearInterval(timer);
      document.removeEventListener('visibilitychange', tick);
      inFlight.current?.abort();
      inFlight.current = null;
    };
  }, [refresh]);

  return { snapshot, error, seenAt: seenAt.current, refresh };
}
