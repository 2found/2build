// The Evidence tab: whether the change is ready, then the verdict files and the
// artifacts they cite.

import type { ReactNode } from 'react';
import type { TicketDetail } from '../../lib/data';
import type { ReadinessResult } from '../../lib/api';
import { Tag } from '../../components/Tag';
import { FilesView } from './Documents';

function readinessValue(readiness: ReadinessResult | null): ReactNode {
  if (!readiness) return <span style={{ color: 'var(--text-secondary)' }}>snapshot only</span>;
  if (!readiness.available) return <span title={readiness.reason} style={{ color: 'var(--text-secondary)' }}>unavailable</span>;
  if (readiness.ready) return <Tag tone="ok">ready</Tag>;
  const reasons = readiness.reason_codes?.join(', ') || 'not ready';
  return <span className="font-mono" title={reasons} style={{ color: 'var(--status-blocked-text)' }}>{reasons}</span>;
}

export function Evidence({ detail, readiness }: { detail: TicketDetail; readiness: ReadinessResult | null }) {
  const { verdicts, evidence } = detail;
  return (
    <div className="space-y-4">
      <section aria-label="Readiness">
        <h2 className="text-sm font-medium mb-1">Readiness</h2>
        <div className="text-sm" style={{ overflowWrap: 'anywhere' }}>
          {detail.project_contract || detail.children?.length ? 'See the Project tab.' : readinessValue(readiness)}
        </div>
      </section>
      <section aria-label="QA evidence" className="space-y-3">
        <h2 className="text-sm font-medium">QA evidence</h2>
        {verdicts.length + evidence.length === 0 && (
          <p className="text-sm" style={{ color: 'var(--text-secondary)' }}>No QA evidence yet.</p>
        )}
        {verdicts.length > 0 && <FilesView files={verdicts} />}
        {evidence.length > 0 && (
          <div>
            <h3 className="text-xs font-medium mb-1" style={{ color: 'var(--text-secondary)' }}>Evidence files</h3>
            <ul className="text-xs space-y-0.5" style={{ color: 'var(--text-secondary)' }}>
              {evidence.map(e => (
                <li key={e} title={e} className="font-mono truncate">{e}</li>
              ))}
            </ul>
          </div>
        )}
      </section>
    </div>
  );
}
