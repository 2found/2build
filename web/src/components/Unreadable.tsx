// Ticket records the server could not read, in one quiet line at the foot of a
// page, so a missing ticket is announced rather than silently absent.

import type { SnapshotWarning } from '../lib/data';

export function Unreadable({ warnings }: { warnings: SnapshotWarning[] }) {
  if (!warnings.length) return null;
  return (
    <details className="text-xs" style={{ color: 'var(--text-muted)' }}>
      <summary className="cursor-pointer">
        {warnings.length} ticket {warnings.length === 1 ? 'record' : 'records'} could not be read
      </summary>
      <ul className="mt-1 space-y-1 pl-4">
        {warnings.map(w => (
          <li key={`${w.project}/${w.ticket}`} className="break-words">
            <code className="font-mono">{w.ticket ? `${w.project}/${w.ticket}` : w.project}</code>{' — '}{w.reason}
          </li>
        ))}
      </ul>
    </details>
  );
}
