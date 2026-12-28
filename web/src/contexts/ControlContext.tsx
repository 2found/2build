// Whether this page can change anything, and the machinery every mutation
// control shares: refresh-after-write and the live region that announces the
// result. A page whose poll has started failing has no server to write to: its
// controls are DISABLED rather than hidden — a control that vanishes teaches
// the human the feature does not exist.

import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from 'react';

export type MutationMode = 'served' | 'lost';

const REASON: Record<MutationMode, string> = {
  served: '',
  lost: 'Lost connection to the dashboard server. Retry to re-enable changes.',
};

interface ControlPlane {
  mode: MutationMode;
  canMutate: boolean;
  /** Why mutations are unavailable; '' when they are. */
  reason: string;
  /** Re-read the snapshot. Called after every successful mutation. */
  refresh: () => void;
  /** Counts those re-reads: a page holding its own copy reads it again. */
  writes: number;
  /** Announce a mutation result to assistive tech. */
  announce: (msg: string) => void;
}

const ControlContext = createContext<ControlPlane | null>(null);

const REASON_ID = 'control-plane-reason';

/**
 * Props for a mutation control that cannot run right now. Disabled and
 * explained, never hidden.
 */
export function gateProps(reason: string) {
  return reason
    ? { disabled: true, 'aria-disabled': true, 'aria-describedby': REASON_ID, title: reason }
    : {};
}

export function ControlProvider({
  children,
  error,
  refresh,
}: {
  children: ReactNode;
  error: string | null;
  refresh: () => void;
}) {
  const [message, setMessage] = useState('');

  const [writes, setWrites] = useState(0);
  const mode: MutationMode = error ? 'lost' : 'served';

  const announce = useCallback((msg: string) => setMessage(msg), []);

  const value = useMemo<ControlPlane>(
    () => ({
      mode,
      canMutate: mode === 'served',
      reason: REASON[mode],
      writes,
      refresh: () => {
        setWrites(n => n + 1);
        refresh();
      },
      announce,
    }),
    [mode, writes, refresh, announce],
  );

  return (
    <ControlContext.Provider value={value}>
      {children}
      {/* The single description every disabled mutation control points at, so
          the reason reaches a screen reader and not only a mouse hover. */}
      <div id={REASON_ID} hidden>
        {value.reason}
      </div>
      {/* One region for the whole app: every mutation result lands here, so a
          screen reader hears the outcome without the focus having to move. */}
      <div
        aria-live="polite"
        role="status"
        className="sr-only"
        style={{
          position: 'absolute',
          width: 1,
          height: 1,
          overflow: 'hidden',
          clip: 'rect(0 0 0 0)',
          whiteSpace: 'nowrap',
        }}
      >
        {message}
      </div>
    </ControlContext.Provider>
  );
}

/** Outside a provider there is no data yet, so nothing may be changed. */
const NO_PLANE: ControlPlane = { mode: 'lost', canMutate: false, reason: REASON.lost, writes: 0, refresh: () => {}, announce: () => {} };

export function useControlPlane(): ControlPlane {
  return useContext(ControlContext) ?? NO_PLANE;
}

export interface MutationState {
  /** Fire the mutation. Resolves to true on success, false on failure. */
  run: (fn: () => Promise<unknown>, announce?: string) => Promise<boolean>;
  pending: boolean;
  /** The server's message, verbatim. Cleared on the next attempt. */
  error: string | null;
}

/**
 * The in-flight / failed pair every control in the spec needs. Failure keeps
 * the error next to the control that failed and never touches the form state,
 * so a retry starts from what the human already typed.
 */
export function useMutation(): MutationState {
  const { refresh, announce } = useControlPlane();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const run = useCallback(
    async (fn: () => Promise<unknown>, msg?: string) => {
      setPending(true);
      setError(null);
      try {
        await fn();
        // The poll would get there by itself; refreshing now is what makes the
        // row settle at the moment the human acted.
        refresh();
        if (msg) announce(msg);
        return true;
      } catch (e: unknown) {
        const text = e instanceof Error ? e.message : String(e);
        setError(text);
        announce(`Failed: ${text}`);
        return false;
      } finally {
        setPending(false);
      }
    },
    [refresh, announce],
  );

  return { run, pending, error };
}
