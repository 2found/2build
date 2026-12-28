import { useEffect, useMemo, useState } from 'react';
import { ticketKey, ticketsIn, type DagState, type Snapshot, type Ticket, type TicketDag, type TicketStatus } from '../lib/data';
import { fetchTicketDetail } from '../lib/api';
import { TopBar } from '../components/TopBar';
import { DenseRow } from '../components/DenseRow';
import { SectionHeader } from '../components/SectionHeader';
import { StatusArc } from '../components/StatusArc';
import { Tag, type TagTone } from '../components/Tag';
import { EmptyState } from '../components/EmptyState';
import { ErrorBox } from '../components/ErrorBox';
import { Bar, Id, idWidth, HC, HS, frame, mono, muted, sec } from '../components/PlanParts';
import { useFilter } from '../contexts/FilterContext';
import { keep, param, ticketHref, withParams } from '../lib/routes';
import { fmtDay, fmtWindow, localToday, milestoneProgress } from '../lib/plan';

const STATE_TONE: Record<DagState, TagTone> = { done: 'ok', running: 'warn', ready: 'accent', waiting: 'muted', not_found: 'err' };

function go(hash: string) {
  window.location.hash = hash;
}

function MilestoneList({ tickets, today, of }: { tickets: Ticket[]; today: string; of: (t: Ticket) => React.ReactNode }) {
  const ms = tickets.filter(t => t.kind === 'milestone').sort((a, b) => (b.start || '').localeCompare(a.start || ''));
  const cols = `20px ${idWidth(Math.max(0, ...ms.map(m => m.id.length)))} minmax(180px,1fr) 90px 150px 160px`;
  if (!ms.length) return <EmptyState title="No milestones" body="Import a plan with `kind: milestone` and `kind: phase` entries: `bbs ticket import plan.yaml`." />;
  return (
    <div className="overflow-x-auto" style={frame}>
      <DenseRow columns={cols} header>
        <span className={HC} /><span className={HC} style={HS}>ID</span><span className={HC} style={HS}>Milestone</span>
        <span className={HC} style={HS}>Product</span><span className={HC} style={HS}>Window</span><span className={HC} style={HS}>Work done</span>
      </DenseRow>
      {ms.map(m => {
        const pr = milestoneProgress(tickets, ticketKey(m.project, m.id), today)!;
        const href = keep(withParams('#/plan?tab=milestones', { id: m.id, in: m.project }), window.location.hash);
        return (
          <DenseRow key={ticketKey(m.project, m.id)} columns={cols} onClick={() => go(href)} tabIndex={0} role="link">
            <span className="pl-2 flex items-center"><StatusArc status={m.status} /></span>
            <span className="px-3"><Id project={m.project} id={m.id} /></span>
            <span className="px-3 text-sm truncate" title={m.title}>{of(m)}{m.title}</span>
            <span className="px-3 text-xs" style={mono}>{m.product || '—'}</span>
            <span className="px-3 text-xs" style={sec}>{fmtWindow(m.start, m.due)}</span>
            <span className="px-3"><Bar done={pr.workDone} total={pr.workTotal} /></span>
          </DenseRow>
        );
      })}
    </div>
  );
}

function Waves({ project, id, title }: { project: string; id: string; title: (id: string) => string }) {
  const [dag, setDag] = useState<TicketDag | null>(null);
  const [err, setErr] = useState('');
  useEffect(() => {
    const ctl = new AbortController();
    setErr('');
    fetchTicketDetail(project, id, ctl.signal).then(
      d => setDag(d.dag ?? null),
      e => { if (!ctl.signal.aborted) setErr(e instanceof Error ? e.message : String(e)); },
    );
    return () => ctl.abort();
  }, [project, id]);
  if (err) return <ErrorBox title="Waves unavailable" body={err} />;
  if (!dag) return <p className="text-xs" style={muted}>Loading waves…</p>;
  const nodes = new Map(dag.nodes.map(n => [n.id, n]));
  // Containers are part of the graph but not schedulable work; the waves show
  // the work tickets, as `bbs ticket dag` layers them.
  const waves = dag.waves
    .map(w => w.filter(nid => nid !== id && (nodes.get(nid)?.kind ?? 'work') === 'work'))
    .filter(w => w.length);
  return (
    <>
      {dag.cycles.length > 0 && <ErrorBox title="Dependency cycle" body={dag.cycles.map(c => c.join(' → ')).join('; ')} />}
      <div className="mt-2 grid gap-3" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))' }}>
        {waves.map((w, i) => (
          <div key={i} style={frame}>
            <div className="px-3 py-2 text-xs" style={{ ...muted, background: 'var(--surface-elevated)', borderBottom: '1px solid var(--border-hairline)' }}>
              Wave {i} · {w.length}
            </div>
            {w.map(nid => {
              const n = nodes.get(nid)!;
              const t = n.title || title(nid);
              return (
                <DenseRow key={nid} columns="20px minmax(0,1fr) 76px" onClick={() => go(ticketHref(project, nid))} tabIndex={0} role="link">
                  <span className="pl-2 flex items-center"><StatusArc status={n.status as TicketStatus} /></span>
                  <span className="px-2 text-xs truncate" title={`${nid} · ${t}`}>{t}</span>
                  <span className="px-2"><Tag tone={STATE_TONE[n.state]}>{n.state.replace('_', ' ')}</Tag></span>
                </DenseRow>
              );
            })}
          </div>
        ))}
      </div>
    </>
  );
}

function MilestoneDetail({ tickets, milestone, today }: { tickets: Ticket[]; milestone: Ticket; today: string }) {
  const { project, id } = milestone;
  const pr = milestoneProgress(tickets, ticketKey(project, id), today)!;
  const title = (tid: string) => tickets.find(t => t.project === project && t.id === tid)?.title || tid;
  const m = pr.milestone;
  const loop = m.loop ?? {};
  const cols = `20px ${idWidth(Math.max(0, ...pr.phases.map(ph => ph.ticket.id.length)))} minmax(180px,1fr) 150px 180px`;
  const facts: [string, string][] = [
    ['Product', m.product || '—'],
    ['Window', fmtWindow(m.start, m.due)],
    ['Target outcome', loop.target_outcome || '—'],
    ['Expected delta', loop.expected_delta || '—'],
    ['Check', loop.check_after_days ? `${loop.check_after_days} days · read ${fmtDay(m.check_due)}` : '—'],
    ['Owner', [m.role, m.person].filter(Boolean).join(' · ') || '—'],
    ['Decision', loop.decision ? `${loop.decision.value} · ${loop.decision.by}` : '—'],
  ];
  return (
    <div className="space-y-8" style={{ maxWidth: 'var(--content-max)' }}>
      <section className="grid gap-4" style={{ gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))' }}>
        {facts.map(([k, v]) => (
          <div key={k}><div className="text-xs" style={{ ...muted }}>{k}</div><div className="text-sm mt-1">{v}</div></div>
        ))}
      </section>
      <section>
        <SectionHeader title="Time vs. work" />
        <div className="mt-2 space-y-2 text-xs" style={sec}>
          {pr.elapsed !== null && <div>Time elapsed <Bar done={Math.round(pr.elapsed * 100)} total={100} label="time" /></div>}
          <div>Work done <Bar done={pr.workDone} total={pr.workTotal} label="work" /></div>
        </div>
      </section>
      <SectionHeader title="Phases" count={pr.phases.length}>
        {pr.phases.length === 0 ? <p className="text-xs mt-1" style={muted}>No phase tickets under this milestone.</p> : (
          <div className="mt-1 overflow-x-auto" style={frame}>
            <DenseRow columns={cols} header>
              <span className={HC} /><span className={HC} style={HS}>ID</span><span className={HC} style={HS}>Phase</span><span className={HC} style={HS}>Window</span><span className={HC} style={HS}>Progress</span>
            </DenseRow>
            {pr.phases.map(ph => (
              <DenseRow key={ph.ticket.id} columns={cols} onClick={() => go(ticketHref(project, ph.ticket.id))} tabIndex={0} role="link">
                <span className="pl-2 flex items-center"><StatusArc status={ph.ticket.status} /></span>
                <span className="px-3"><Id project={project} id={ph.ticket.id} /></span>
                <span className="px-3 text-sm truncate" title={ph.ticket.title}>{ph.ticket.title}</span>
                <span className="px-3 text-xs" style={{ color: ph.late ? 'var(--status-blocked-text)' : 'var(--text-secondary)' }}>
                  {fmtDay(ph.ticket.start)}–{fmtDay(ph.ticket.due)}{ph.late ? ' · late' : ''}
                </span>
                <span className="px-3"><Bar done={ph.done} total={ph.total} /></span>
              </DenseRow>
            ))}
          </div>
        )}
      </SectionHeader>
      <section>
        <SectionHeader title="Waves" />
        <p className="text-xs mt-1" style={muted}>A wave starts when everything it is blocked by is done — the same layering as <code style={mono}>bbs ticket dag {id}</code>.</p>
        <Waves project={project} id={id} title={title} />
      </section>
    </div>
  );
}

export function Milestones({ snapshot, id }: { snapshot: Snapshot; id: string | null }) {
  const { state } = useFilter();
  const tickets = useMemo(() => ticketsIn(snapshot, state.project), [snapshot, state.project]);
  const today = localToday();
  const owner = param(window.location.hash, 'in');
  const m = id ? tickets.find(t => t.id === id && (!owner || t.project === owner)) : undefined;
  const of = (t: Ticket) => state.project === 'all' && <span style={muted}>{snapshot.projects[t.project].name} · </span>;
  return (
    <>
      <TopBar
        title={m ? m.title : 'Milestones'}
        breadcrumb={id ? (
          <div className="flex items-center gap-2 min-w-0">
            <a href={keep('#/plan?tab=milestones', window.location.hash)} className="hover:underline shrink-0" style={{ ...muted, fontSize: 13 }}>Milestones</a>
            <span style={muted}>/</span>
            <span className="truncate" style={{ fontSize: 14, fontWeight: 500 }}>{m?.title || id}</span>
          </div>
        ) : undefined}
      />
      <div className="px-6 py-4">
        {!id ? <MilestoneList tickets={tickets} today={today} of={of} />
          : m ? <MilestoneDetail tickets={tickets} milestone={m} today={today} />
          : <ErrorBox title="Milestone not found" body={`${id} is not a ticket in this project scope.`} />}
      </div>
    </>
  );
}
