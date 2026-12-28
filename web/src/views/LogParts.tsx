// What the pages that read the history share: the wait, the failure and the
// manual re-read.

import { RefreshCw } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button } from '../components/Button';
import { ErrorBox } from '../components/ErrorBox';
import type { LogData, LogState } from '../lib/log';

export function Reload({ state }: { state: LogState }) {
  return (
    <Button onClick={state.reload} disabled={state.loading}>
      <RefreshCw size={12} strokeWidth={1.75} aria-hidden="true" />
      Refresh
    </Button>
  );
}

export function LogGate({ state, children }: { state: LogState; children: (log: LogData) => ReactNode }) {
  return (
    <>
      {state.error && (
        <div className="pg space-y-2">
          <ErrorBox title="The history could not be read" body={state.error} />
          <Button size="sm" onClick={state.reload}>Retry</Button>
        </div>
      )}
      {state.log ? children(state.log) : !state.error && (
        <p role="status" className="pg text-sm" style={{ color: 'var(--text-secondary)' }}>Reading the history…</p>
      )}
    </>
  );
}

/** The list was cut at the server's limit. */
export function Cut({ kept, total, what }: { kept: number; total: number; what: string }) {
  if (total <= kept) return null;
  return (
    <p className="text-xs" style={{ color: 'var(--text-secondary)' }}>
      The newest {kept} of {total} {what}.
    </p>
  );
}
