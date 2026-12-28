// The History tab: the ticket's own events, newest day first.

import { useMemo } from 'react';
import type { HistoryRow } from '../../lib/data';

function dayKey(ts: string): string {
  const d = new Date(ts);
  if (Number.isNaN(d.getTime())) return ts.slice(0, 10);
  return d.toISOString().slice(0, 10);
}

export function HistoryTimeline({ rows }: { rows: HistoryRow[] }) {
  const groups = useMemo(() => {
    const m = new Map<string, HistoryRow[]>();
    for (const r of rows) {
      const k = dayKey(r.ts);
      if (!m.has(k)) m.set(k, []);
      m.get(k)!.push(r);
    }
    return Array.from(m.entries()).sort((a, b) => b[0].localeCompare(a[0]));
  }, [rows]);

  if (rows.length === 0) {
    return <div className="text-sm" style={{ color: 'var(--text-muted)' }}>No history.</div>;
  }

  return (
    <div className="space-y-4">
      {groups.map(([day, items]) => (
        <section key={day}>
          <h2 className="text-xs font-semibold mb-2" style={{ color: 'var(--text-muted)' }}>
            {day}
          </h2>
          <ul
            className="space-y-2 pl-4"
            style={{ borderLeft: '1px solid var(--border-hairline)' }}
          >
            {items.map((r, i) => (
              <li key={i} className="text-sm relative">
                <span
                  aria-hidden="true"
                  className="absolute -left-[17px] top-1.5 w-2 h-2 rounded-full"
                  style={{ backgroundColor: 'var(--text-muted)' }}
                />
                <div className="flex items-baseline gap-2">
                  <span className="text-xs font-mono" style={{ color: 'var(--text-muted)' }} title={r.ts}>
                    {r.ts.slice(11, 16) || ''}
                  </span>
                  <span style={{ color: 'var(--text-primary)' }}>
                    {r.workflow ?? r.event}
                    {r.step ? <span style={{ color: 'var(--text-muted)' }}> / {r.step}</span> : null}
                    {r.status ? <span style={{ color: 'var(--text-secondary)' }}> — {r.status}</span> : null}
                  </span>
                </div>
                {r.note && (
                  <div className="mt-0.5 whitespace-pre-wrap text-xs" style={{ color: 'var(--text-secondary)' }}>
                    {r.note}
                  </div>
                )}
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}
