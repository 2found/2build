// Ticket dirs the snapshot walk could not read, said once, so a missing ticket
// is announced rather than silently absent.

import type { SnapshotWarning } from '../lib/data';

export function SnapshotWarnings({ warnings }: { warnings?: SnapshotWarning[] }) {
  if (!warnings?.length) return null;
  return (
      <div
        role="status"
        aria-label="Unreadable ticket warnings"
        className="px-6 py-3"
        style={{
          backgroundColor: 'var(--signal-you-wash)',
          color: 'var(--signal-you-text)',
          borderBottom: '1px solid var(--border-emphasis)',
        }}
      >
        <div className="font-medium" style={{ fontSize: 13 }}>
          {(() => {
            const allTickets = warnings.every(w => w.ticket !== '');
            const noun = allTickets
              ? (warnings.length === 1 ? 'ticket directory' : 'ticket directories')
              : (warnings.length === 1 ? 'directory' : 'directories');
            return `${warnings.length} ${noun} could not be read`;
          })()}
        </div>
        <ul className="mt-1 space-y-1" style={{ fontSize: 13, paddingLeft: 20, listStyle: 'disc' }}>
          {warnings.slice(0, 8).map(w => (
            <li key={`${w.project}/${w.ticket}`} className="break-words">
              <code className="font-mono">{w.ticket ? `${w.project}/${w.ticket}` : w.project}</code>
              {' — '}{w.reason}
            </li>
          ))}
          {warnings.length > 8 && (
            <li style={{ listStyle: 'none' }}>…and {warnings.length - 8} more</li>
          )}
        </ul>
      </div>
  );
}
