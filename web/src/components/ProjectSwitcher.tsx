import { useCallback, useEffect, useRef, useState } from 'react';
import { Check, ChevronDown, Plus } from 'lucide-react';
import type { Snapshot } from '../lib/data';
import { useFilter } from '../contexts/FilterContext';
import { mergeFilterQuery } from '../lib/filter';
import { parseHash, replaceHashQuery } from '../lib/hash';

const DONE_STATUSES = new Set(['done', 'cancelled', 'duplicate']);

function openTicketCount(snapshot: Snapshot, slug: string): number {
  const proj = snapshot.projects[slug];
  if (!proj) return 0;
  return proj.tickets.filter(t => !DONE_STATUSES.has(t.status)).length;
}

interface ProjectSwitcherProps {
  snapshot: Snapshot;
}

export function ProjectSwitcher({ snapshot }: ProjectSwitcherProps) {
  const { state, dispatch } = useFilter();
  const slugs = Object.keys(snapshot.projects).sort();
  const currentProject = state.project;
  const currentLabel = currentProject === 'all' ? 'All projects' : snapshot.projects[currentProject]?.name || 'No projects';

  const [open, setOpen] = useState(false);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);

  const close = useCallback(() => setOpen(false), []);

  const select = (slug: string) => {
    dispatch({ type: 'setProject', payload: slug });
    const next = { ...state, project: slug };
    const { query } = parseHash(window.location.hash);
    replaceHashQuery(mergeFilterQuery(query, next));
    close();
  };

  useEffect(() => {
    if (!open) return;
    const onMouseDown = (e: MouseEvent) => {
      const t = e.target as Node;
      if (panelRef.current?.contains(t)) return;
      if (triggerRef.current?.contains(t)) return;
      close();
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        close();
      }
    };
    document.addEventListener('mousedown', onMouseDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onMouseDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [open, close]);

  const renderOption = (slug: string, label: string, count?: number) => (
    <button key={slug} type="button" title={slug === 'all' ? undefined : slug} onClick={() => select(slug)} aria-current={currentProject === slug}>
      <span className="flex items-center gap-2 min-w-0">
        <Check size={12} strokeWidth={2} aria-hidden="true" style={{ opacity: currentProject === slug ? 1 : 0, color: 'var(--accent)' }} />
        <span className="truncate">{label}</span>
      </span>
      {typeof count === 'number' && count > 0 && (
        <span className="font-mono shrink-0" style={{ color: 'var(--text-muted)' }}>{count}</span>
      )}
    </button>
  );

  return (
    <div className="tb-proj">
      <button
        ref={triggerRef}
        type="button"
        onClick={() => setOpen(o => !o)}
        aria-haspopup="true"
        aria-expanded={open}
        aria-label={`Project: ${currentLabel}`}
        className="tb-proj-btn"
      >
        <span className="truncate">{currentLabel}</span>
        <ChevronDown size={12} aria-hidden="true" />
      </button>
      {open && (
        <div ref={panelRef} role="group" aria-label="Projects" className="tb-menu">
          {renderOption('all', 'All projects')}
          <div style={{ borderTop: '1px solid var(--border-hairline)', margin: '4px 0' }} />
          {slugs.map(slug => renderOption(slug, snapshot.projects[slug].name, openTicketCount(snapshot, slug)))}
          <div style={{ borderTop: '1px solid var(--border-hairline)', margin: '4px 0' }} />
          <button type="button" onClick={() => { close(); window.location.hash = '#/?add=1'; }}>
            <span className="flex items-center gap-2"><Plus size={12} strokeWidth={2} aria-hidden="true" />Add a project</span>
          </button>
        </div>
      )}
    </div>
  );
}
