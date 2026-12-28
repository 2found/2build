import { useMemo, type CSSProperties } from 'react';
import { DenseRow } from './DenseRow';
import { SectionHeader } from './SectionHeader';

const FRAME_STYLE: CSSProperties = {
  border: '1px solid var(--border-hairline)',
  borderRadius: 'var(--radius-md)',
  backgroundColor: 'var(--surface-bg)',
};

const TS_PREFIX = /^(\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}(?::\d{2})?(?:Z|[+-]\d{2}:?\d{2})?)\s*(.*)$/s;

interface JournalLine {
  ts: string | null;
  body: string;
}

function parseLine(raw: string): JournalLine {
  const m = raw.match(TS_PREFIX);
  return m ? { ts: m[1], body: m[2] } : { ts: null, body: raw };
}

/** Five-minute buckets, because journal lines arrive in bursts — one heading
 *  per line would be longer than the log. */
function bucketKey(ts: string | null): string {
  if (!ts) return 'no-timestamp';
  const d = new Date(ts.replace(' ', 'T'));
  if (Number.isNaN(d.getTime())) return 'no-timestamp';
  const minutes = d.getMinutes();
  d.setMinutes(minutes - (minutes % 5), 0, 0);
  return d.toISOString();
}

function bucketLabel(key: string): string {
  if (key === 'no-timestamp') return 'Other';
  const d = new Date(key);
  if (Number.isNaN(d.getTime())) return key;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** The journal tail, newest five minutes first. */
export function Journal({ lines }: { lines: string[] }) {
  const buckets = useMemo(() => {
    const map = new Map<string, JournalLine[]>();
    for (const raw of lines) {
      const line = parseLine(raw);
      const k = bucketKey(line.ts);
      if (!map.has(k)) map.set(k, []);
      map.get(k)!.push(line);
    }
    return Array.from(map.entries()).sort((a, b) => {
      if (a[0] === 'no-timestamp') return 1;
      if (b[0] === 'no-timestamp') return -1;
      return b[0].localeCompare(a[0]);
    });
  }, [lines]);

  if (lines.length === 0) return null;

  return (
    <section>
      <SectionHeader title="Journal" count={lines.length}>
        <div className="space-y-3 mt-1">
          {buckets.map(([key, group]) => (
            <div key={key}>
              <div
                className="font-mono mb-1"
                style={{ fontSize: 12, color: 'var(--text-muted)' }}
              >
                {bucketLabel(key)}
              </div>
              <div className="overflow-hidden" style={FRAME_STYLE}>
                {group.map((line, i) => (
                  <DenseRow key={i} columns="64px 1fr">
                    <span
                      className="px-3 py-1.5 font-mono text-xs truncate min-w-0"
                      style={{ color: 'var(--text-muted)' }}
                      title={line.ts ?? ''}
                    >
                      {line.ts ? line.ts.slice(11, 16) : '—'}
                    </span>
                    <span
                      className="px-3 py-1.5 font-mono text-xs whitespace-pre-wrap break-words min-w-0"
                      style={{ color: 'var(--text-secondary)' }}
                    >
                      {line.body}
                    </span>
                  </DenseRow>
                ))}
              </div>
            </div>
          ))}
        </div>
      </SectionHeader>
    </section>
  );
}
