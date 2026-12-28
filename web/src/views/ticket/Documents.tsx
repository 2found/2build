// The Documents tab: every document the ticket has, one open at a time. A
// document that does not exist has no row.

import { useEffect, useState, type ReactNode } from 'react';
import type { TicketDetail } from '../../lib/data';
import { Markdown } from '../../components/Markdown';
import { PrototypeFrame } from '../../components/PrototypeFrame';
import { ApprovalPanel } from '../ApprovalPanel';

interface Doc { key: string; label: string; count?: number; body: () => ReactNode }

export function documentsOf(detail: TicketDetail, project: string): Doc[] {
  const text = (key: string, label: string, source: string | null): Doc | null =>
    source ? { key, label, body: () => <Markdown source={source} /> } : null;
  const files = (key: string, label: string, list: { name: string; body: string }[]): Doc | null =>
    list.length ? { key, label, count: list.length, body: () => <FilesView files={list} /> } : null;
  const { approval } = detail;

  return [
    text('report', 'Project report', detail.report),
    text('requirement', 'Requirement', detail.requirement),
    text('plan', 'Plan', detail.plan),
    text('design', 'Design', detail.design),
    detail.prototype
      ? { key: 'prototype', label: 'Prototype', body: () => <PrototypeFrame project={project} ticket={detail.id} prototype={detail.prototype} height={720} /> }
      : null,
    files('handoffs', 'Handoffs', detail.handoffs),
    files('reviews', 'Reviews', detail.reviews),
    text('manifest', 'Manifest', detail.manifest),
    // A pending checkpoint is at the top of the page; an answered one is a record.
    approval && approval.state !== 'pending'
      ? {
          key: 'approval', label: 'Approval',
          body: () => (
            <ApprovalPanel
              project={project}
              ticket={detail.id}
              approval={approval}
              requirement={detail.requirement}
              plan={detail.plan}
              design={detail.design}
              prototype={detail.prototype}
            />
          ),
        }
      : null,
  ].filter(d => d !== null);
}

export function Documents({ detail, project }: { detail: TicketDetail; project: string }) {
  const docs = documentsOf(detail, project);
  const [picked, setPicked] = useState<string | undefined>(docs[0]?.key);
  const open = docs.find(d => d.key === picked) ?? docs[0];
  // Held once shown, so a document written later does not replace the one being read.
  useEffect(() => { setPicked(open?.key); }, [open?.key]);

  if (!open) {
    return (
      <p className="text-sm" style={{ color: 'var(--text-secondary)' }}>
        Nothing on this ticket yet — documents appear as autopilot produces them.
      </p>
    );
  }

  return (
    <div className="flex flex-col md:flex-row gap-4">
      <nav aria-label="Documents" className="flex flex-row flex-wrap md:flex-col gap-1 shrink-0 md:w-48 self-start">
        {docs.map(d => (
          <button
            key={d.key}
            type="button"
            aria-current={d.key === open.key || undefined}
            onClick={() => setPicked(d.key)}
            className="flex items-center justify-between gap-2 px-3 min-h-8 max-[639px]:min-h-[44px] text-sm text-left"
            style={{
              borderRadius: 'var(--radius-sm)',
              color: d.key === open.key ? 'var(--accent)' : 'var(--text-primary)',
              backgroundColor: d.key === open.key ? 'var(--accent-bg-subtle)' : 'var(--surface-elevated)',
              fontWeight: d.key === open.key ? 500 : 400,
            }}
          >
            <span>{d.label}</span>
            {d.count !== undefined && <span className="font-mono text-xs">{d.count}</span>}
          </button>
        ))}
      </nav>
      <div className="flex-1 min-w-0" role="region" aria-label={open.label} key={open.key}>{open.body()}</div>
    </div>
  );
}

export function FilesView({ files }: { files: { name: string; body: string }[] }) {
  return (
    <div className="space-y-4">
      {files.map(f => (
        <details
          key={f.name}
          className="rounded"
          style={{ border: '1px solid var(--border-hairline)', backgroundColor: 'var(--surface-bg)' }}
        >
          <summary
            className="px-3 py-2 cursor-pointer font-mono text-sm max-[639px]:py-3"
            style={{ color: 'var(--text-secondary)', overflowWrap: 'anywhere' }}
          >
            {f.name}
          </summary>
          <div className="px-4 pb-4 pt-2" style={{ borderTop: '1px solid var(--border-hairline)' }}>
            <Markdown source={f.body} />
          </div>
        </details>
      ))}
    </div>
  );
}
