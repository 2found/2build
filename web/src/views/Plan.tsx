import { useMemo, useState } from 'react';
import { PLAN_ROLES, ticketKey, ticketsIn, type Snapshot, type Ticket } from '../lib/data';
import { TopBar } from '../components/TopBar';
import { DenseRow } from '../components/DenseRow';
import { SectionHeader } from '../components/SectionHeader';
import { StatusArc } from '../components/StatusArc';
import { Tag } from '../components/Tag';
import { Button } from '../components/Button';
import { Area } from '../components/Segmented';
import { Milestones } from './Milestones';
import { PLAN_TABS, param, tabOf, ticketHref } from '../lib/routes';
import { EmptyState } from '../components/EmptyState';
import { Facet, Id, idWidth, HC, HS, frame, muted, sec } from '../components/PlanParts';
import { useFilter } from '../contexts/FilterContext';
import {
  BOARD_COLUMNS, NO_FACETS, SETTLED, applyFacets, boardColumn, fmtDay, fmtWindow, uniq,
  type Facets,
} from '../lib/plan';

const columnsFor = (ids: number) => `20px ${idWidth(ids)} minmax(180px,1fr) 140px 64px minmax(0,160px)`;

function Who({ t }: { t: Ticket }) {
  return (
    <span className="text-xs truncate" style={sec}>
      {t.role || '—'}{t.person ? ` · ${t.person}` : ''}
      {t.assignee ? <span style={muted}> · {t.assignee}</span> : null}
    </span>
  );
}

function waitingOn(t: Ticket): string {
  if (t.blocked_by.length) return t.blocked_by.join(', ');
  if (SETTLED.has(t.status)) return '';
  return t.ready ? 'ready' : '';
}

function open(t: Ticket) {
  window.location.hash = ticketHref(t.project, t.id);
}

/** Plan: the list, the board and the milestones, each at its own `?tab=`. */
export function PlanPage({ snapshot }: { snapshot: Snapshot }) {
  const tab = tabOf(window.location.hash, PLAN_TABS);
  return (
    <Area title="Plan" route="#/plan" tab={tab} tabs={[['list', 'List'], ['board', 'Board'], ['milestones', 'Milestones']]}>
      {/* list and board are one component, so the facets survive the switch */}
      {tab === 'milestones'
        ? <Milestones snapshot={snapshot} id={param(window.location.hash, 'id')} />
        : <Plan snapshot={snapshot} mode={tab} />}
    </Area>
  );
}

function Plan({ snapshot, mode }: { snapshot: Snapshot; mode: 'list' | 'board' }) {
  const { state } = useFilter();
  const all = useMemo(() => ticketsIn(snapshot, state.project), [snapshot, state.project]);
  const [f, setF] = useState<Facets>(NO_FACETS);
  const byKey = useMemo(() => new Map(all.map(t => [ticketKey(t.project, t.id), t])), [all]);
  const label = (project: string, id: string) => byKey.get(ticketKey(project, id))?.title || id;
  /* under all projects a row says which one it is of */
  const of = (t: Ticket) => state.project === 'all' && <span style={muted}>{snapshot.projects[t.project].name} · </span>;

  const work = useMemo(() => applyFacets(all.filter(t => t.kind === 'work'), f), [all, f]);
  const milestones = all.filter(t => t.kind === 'milestone');
  const phases = all.filter(t => t.kind === 'phase' && (!f.milestone || t.milestone === f.milestone));

  // List groups: each phase in window order, then work outside any phase.
  const groups = useMemo(() => {
    const phaseOf = (w: Ticket) => (w.phase ? byKey.get(ticketKey(w.project, w.phase)) : undefined);
    const ordered = [...new Set(work.map(phaseOf).filter((p): p is Ticket => !!p))]
      .sort((a, b) => (a.start || '~').localeCompare(b.start || '~') || a.title.localeCompare(b.title));
    const out = ordered.map(p => ({ key: ticketKey(p.project, p.id), title: `${p.title} · ${fmtWindow(p.start, p.due)}`, rows: work.filter(w => phaseOf(w) === p) }));
    const loose = work.filter(w => !phaseOf(w));
    if (loose.length) out.push({ key: '', title: 'No phase', rows: loose });
    return out;
  }, [work, byKey]);

  const cols = columnsFor(Math.max(0, ...work.map(w => w.id.length)));

  const set = (k: keyof Facets) => (v: string) => setF({ ...f, [k]: v, ...(k === 'milestone' ? { phase: '' } : {}) });

  return (
    <>
      <TopBar title="Plan" count={work.length} />
      <div className="flex flex-wrap gap-4 items-center px-6 py-3" style={{ borderBottom: '1px solid var(--border-hairline)' }}>
        <Facet label="Product" value={f.product} options={uniq(all.map(t => t.product)).map(p => [p, p])} onChange={set('product')} />
        <Facet label="Milestone" value={f.milestone} options={milestones.map(m => [m.id, m.title || m.id])} onChange={set('milestone')} />
        <Facet label="Phase" value={f.phase} options={phases.map(p => [p.id, p.title || p.id])} onChange={set('phase')} />
        <Facet label="Role" value={f.role} options={PLAN_ROLES.map(r => [r, r])} onChange={set('role')} />
        <Facet label="Status" value={f.status} options={uniq(all.map(t => t.status)).map(s => [s, s.replace('_', ' ')])} onChange={set('status')} />
        <Facet label="Label" value={f.label} options={uniq(all.flatMap(t => t.labels)).map(l => [l, l])} onChange={set('label')} />
        {Object.values(f).some(Boolean) && <Button size="sm" variant="ghost" onClick={() => setF(NO_FACETS)}>Clear</Button>}
      </div>
      <div className="px-6 py-4">
        {work.length === 0 ? (
          <EmptyState title={all.length ? 'No tickets match' : 'No planned work'} body={all.length ? 'Clear a facet to widen the list.' : 'Tickets show here once they carry a kind — run `bbs ticket migrate` on an older store.'} />
        ) : mode === 'list' ? (
          <div className="space-y-6">
            {groups.map(g => (
              <SectionHeader key={g.key || 'none'} title={g.title} count={g.rows.length}>
                <div className="mt-1 overflow-x-auto" style={frame}>
                  <DenseRow columns={cols} header>
                    <span className={HC} /><span className={HC} style={HS}>ID</span><span className={HC} style={HS}>Title</span>
                    <span className={HC} style={HS}>Role</span><span className={HC} style={HS}>Due</span><span className={HC} style={HS}>Waiting on</span>
                  </DenseRow>
                  {g.rows.map(t => (
                    <DenseRow key={ticketKey(t.project, t.id)} columns={cols} onClick={() => open(t)} tabIndex={0} role="link">
                      <span className="pl-2 flex items-center"><StatusArc status={t.status} /></span>
                      <span className="px-3"><Id project={t.project} id={t.id} /></span>
                      <span className="px-3 text-sm truncate" title={t.title}>{of(t)}{t.title}</span>
                      <span className="px-3 min-w-0 flex"><Who t={t} /></span>
                      <span className="px-3 text-xs" style={sec}>{fmtDay(t.due)}</span>
                      <span className="px-3 text-xs truncate" style={t.ready ? { color: 'var(--accent)' } : muted}
                        title={t.blocked_by.map(b => label(t.project, b)).join('\n')}>{waitingOn(t)}</span>
                    </DenseRow>
                  ))}
                </div>
              </SectionHeader>
            ))}
          </div>
        ) : (
          <div className="grid gap-3" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))' }}>
            {BOARD_COLUMNS.map(s => {
              const list = work.filter(t => boardColumn(t.status) === s);
              return (
                <section key={s} aria-label={s.replace('_', ' ')}>
                  <div className="flex items-center gap-2 mb-2">
                    <StatusArc status={s} /><Tag status={s}>{s.replace('_', ' ')}</Tag><span className="text-xs" style={muted}>{list.length}</span>
                  </div>
                  <div className="space-y-2">
                    {list.map(t => (
                      <a key={ticketKey(t.project, t.id)} href={ticketHref(t.project, t.id)} className="block p-2" style={{ ...frame, textDecoration: 'none' }}>
                        <div className="flex justify-between gap-2 min-w-0"><span style={{ fontFamily: 'var(--font-mono)', fontSize: 12, color: 'var(--accent)', whiteSpace: 'nowrap' }}>{t.id}</span><Who t={t} /></div>
                        <div className="text-sm mt-1" style={{ color: 'var(--text-primary)' }}>{of(t)}{t.title}</div>
                        <div className="text-xs mt-1 truncate" style={muted}>{[t.phase ? label(t.project, t.phase) : '', t.ready ? 'ready' : ''].filter(Boolean).join(' · ')}</div>
                      </a>
                    ))}
                  </div>
                </section>
              );
            })}
          </div>
        )}
      </div>
    </>
  );
}
