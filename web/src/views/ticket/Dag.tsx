// What a ticket is made of: the project graph a decomposed ticket fans out
// into, and the repos it touches. Both sit on the Project tab.

import { useMemo, type CSSProperties } from 'react';
import { ArrowRight, Check, Clock, Play, TriangleAlert } from 'lucide-react';
import type { DagNode, DagState, ManifestRepo, TicketDag } from '../../lib/data';
import { ticketHref } from '../../lib/routes';

// ---------------------------------------------------------------------------
// The project DAG — a decomposed ticket's fan-out, in the waves the server
// layered it into. Every edge, wave and state is lifted from the snapshot
// (`internal/ticket/dag.go`, the same model as `bbs ticket dag --json`); this
// panel groups and colours what it is handed and derives nothing, which is what
// keeps the page and the command from disagreeing.
// ---------------------------------------------------------------------------

// One word per graph state, the glyph beside it, and the rail that repeats it.
// The word sits in the same place on every card, so
// colour and glyph are never the only carriers of state. `not_found` is muted
// rather than alarming: a dangling id is a note about the data, not a failure.
const DAG_STATE: Record<DagState, { label: string; tone: string; rail: string; glyph: typeof Check }> = {
  done:      { label: 'done',      tone: 'var(--status-completed-text)', rail: 'var(--status-completed-text)', glyph: Check },
  running:   { label: 'running',   tone: 'var(--status-started-text)',  rail: 'var(--status-started-text)',  glyph: Play },
  ready:     { label: 'ready',     tone: 'var(--accent)',               rail: 'var(--accent)',               glyph: ArrowRight },
  waiting:   { label: 'waiting',   tone: 'var(--status-blocked-text)',  rail: 'var(--status-blocked-text)',  glyph: Clock },
  not_found: { label: 'not found', tone: 'var(--text-muted)',           rail: 'var(--border-emphasis)',      glyph: TriangleAlert },
};

// The order a wave's per-state meta reads in. Zero counts drop out, so a lane
// says what is in it and nothing else.
const DAG_META_ORDER: DagState[] = ['done', 'not_found', 'running', 'ready', 'waiting'];

function dagMeta(nodes: DagNode[]): string {
  return DAG_META_ORDER
    .map(state => [state, nodes.filter(n => n.state === state).length] as const)
    .filter(([, count]) => count > 0)
    .map(([state, count]) => `${count} ${DAG_STATE[state].label}`)
    .join(' · ');
}

const DAG_CARD_STYLE: CSSProperties = {
  borderWidth: '1px',
  borderColor: 'var(--border-hairline)',
  borderRadius: 'var(--radius-md)',
  padding: '8px 10px',
  minWidth: 0,
  display: 'flex',
  flexDirection: 'column',
  gap: '3px',
};

const DAG_META_STYLE: CSSProperties = {
  fontSize: '12px',
  color: 'var(--text-secondary)',
};

export function DagPanel({ project, dag }: { project: string; dag: TicketDag }) {
  const byId = useMemo(() => new Map(dag.nodes.map(n => [n.id, n])), [dag.nodes]);
  const outside = dag.nodes.filter(n => n.external);
  const c = dag.counts;

  return (
    <div>
      <div
        className="flex flex-wrap items-baseline gap-x-3 gap-y-1"
        style={{ color: 'var(--text-secondary)', fontSize: '12px', marginBottom: '14px' }}
      >
        <span style={{ color: 'var(--text-primary)', fontWeight: 500 }}>
          DAG · root <span className="font-mono">{dag.root}</span>
        </span>
        <span>
          {c.nodes} tickets · {c.waves} waves · {c.ready} ready · {c.waiting} waiting
          {' · '}{c.external} outside · {c.dangling} not found · {dag.cycles.length} cycles
        </span>
      </div>
      {dag.cycles.length > 0 && (
        <p
          role="status"
          className="flex items-start gap-2 mb-3"
          style={{
            border: '1px solid var(--status-blocked-text)',
            borderRadius: 'var(--radius-md)',
            padding: '10px 12px',
            color: 'var(--text-secondary)',
            fontSize: '12px',
          }}
        >
          <TriangleAlert
            size={14}
            aria-hidden
            className="shrink-0"
            style={{ marginTop: '2px', color: 'var(--status-blocked-text)' }}
          />
          <span>
            Cycle. <strong style={{ color: 'var(--status-blocked-text)', fontWeight: 600 }}>
              {dag.cycles.map(cyc => [...cyc, cyc[0]].join(' → ')).join('; ')}
            </strong>
            {' '}— these tickets block each other, so no wave can go first.
          </span>
        </p>
      )}
      {outside.length > 0 && (
        <DagLane
          project={project}
          caption="Outside this subtree"
          meta="blockers that live in another branch of the project"
          nodes={outside}
          byId={byId}
        />
      )}
      {dag.waves.map((wave, i) => {
        const nodes = wave.map(id => byId.get(id)).filter((n): n is DagNode => !!n);
        return <DagLane key={i} project={project} caption={`Wave ${i}`} meta={dagMeta(nodes)} nodes={nodes} byId={byId} />;
      })}
    </div>
  );
}

// One lane: a caption, its count, and the cards in it. Waves and the outside
// lane render through the same component, because a lane is a grouping, not a
// kind of thing — the cards themselves carry what differs.
function DagLane({ project, caption, meta, nodes, byId }: {
  project: string;
  caption: string;
  meta: string;
  nodes: DagNode[];
  byId: Map<string, DagNode>;
}) {
  return (
    <section style={{ marginBottom: '14px' }}>
      <h3 className="flex flex-wrap items-center gap-2" style={{ marginBottom: '6px' }}>
        <span
          style={{ fontSize: '12px', fontWeight: 500, color: 'var(--text-secondary)' }}
        >
          {caption}
        </span>
        <span
          style={{
            fontSize: '12px',
            color: 'var(--text-muted)',
            background: 'var(--surface-elevated)',
            borderRadius: 'var(--radius-sm)',
            minWidth: '18px',
            textAlign: 'center',
            padding: '0 4px',
          }}
        >
          {nodes.length}
        </span>
        {meta && <span style={{ fontSize: '12px', color: 'var(--text-secondary)' }}>{meta}</span>}
      </h3>
      <div
        className="grid gap-2"
        style={{ gridTemplateColumns: 'repeat(auto-fill, minmax(min(228px, 100%), 1fr))', alignItems: 'start' }}
      >
        {nodes.map(n => <DagCard key={n.id} project={project} node={n} byId={byId} />)}
      </div>
    </section>
  );
}

function DagCard({ project, node, byId }: { project: string; node: DagNode; byId: Map<string, DagNode> }) {
  const state = DAG_STATE[node.state] ?? DAG_STATE.not_found;
  const Glyph = state.glyph;
  // A settled card is an outcome, not a set of questions: its status and
  // verdicts say nothing the state word has not already said, so it renders as
  // one row and leaves the wave's actionable set to the eye.
  const compact = node.state === 'done' || node.state === 'not_found';
  const nested = node.children.map(id => byId.get(id)).filter((n): n is DagNode => !!n);
  const blockers = node.blocked_by.map(id => ({ id, blocker: byId.get(id) }));
  const chip = node.dangling ? 'not found' : node.external ? 'outside' : null;

  return (
    <section
      style={{
        ...DAG_CARD_STYLE,
        ...(compact ? { flexDirection: 'row', alignItems: 'center', gap: '6px', padding: '5px 10px' } : {}),
        borderStyle: node.external || node.state === 'not_found' ? 'dashed' : 'solid',
        ...(node.external ? { background: 'var(--surface-elevated)' } : {}),
        borderLeft: `2px solid ${state.rail}`,
      }}
    >
      <div className="flex flex-wrap items-center gap-1.5 min-w-0">
        <span
          className="inline-flex items-center gap-0.5 capitalize shrink-0"
          style={{ color: state.tone, fontSize: '12px', fontWeight: 600 }}
        >
          <Glyph size={11} aria-hidden />
          <span>{state.label}</span>
        </span>
        <a
          href={ticketHref(project, node.id)}
          className="font-mono truncate"
          style={{ fontSize: '12px', fontWeight: 500, color: 'var(--text-primary)' }}
        >
          {node.id}
        </a>
        <span className="ml-auto font-mono shrink-0" style={{ fontSize: '12px', color: 'var(--text-muted)' }}>
          {node.position ? `#${node.position}` : '—'}
        </span>
        {chip && (
          <span
            className="shrink-0"
            style={{
              fontSize: '12px',
              borderRadius: 'var(--radius-sm)',
              border: '1px solid',
              padding: '0 3px',
              ...(node.dangling
                ? { color: 'var(--status-blocked-text)', borderColor: 'currentColor' }
                : { color: 'var(--text-muted)', borderColor: 'var(--border-hairline)' }),
            }}
          >
            {chip}
          </span>
        )}
      </div>
      {!compact && (
        <>
          <div style={DAG_META_STYLE}>
            {node.status || 'unknown'} · qa {node.qa} · review-pr {node.review_pr}
          </div>
          {node.external && node.parent && (
            <div style={{ fontSize: '12px', color: 'var(--text-muted)' }}>parent {node.parent}</div>
          )}
          {nested.length > 0 && (
            <div className="flex flex-wrap items-center gap-1" style={{ fontSize: '12px', color: 'var(--text-secondary)' }}>
              <span>› {nested.length} nested · {nested.filter(n => n.state === 'done').length} done</span>
              <span style={{ color: 'var(--text-muted)' }}>—</span>
              <a href={ticketHref(project, node.id)} style={{ color: 'var(--accent)' }}>open its DAG</a>
            </div>
          )}
          {blockers.length > 0 && (
            <div style={{ fontSize: '12px', color: 'var(--text-secondary)', overflowWrap: 'anywhere' }}>
              blocked by{' '}
              {blockers.map((b, i) => (
                <span key={b.id}>
                  {i > 0 && ', '}
                  <a
                    href={ticketHref(project, b.id)}
                    className="font-mono"
                    style={{ color: b.blocker?.state === 'done' ? 'var(--text-secondary)' : 'var(--status-blocked-text)' }}
                  >
                    {b.id}
                  </a>
                  {b.blocker && (
                    <span style={{ color: b.blocker.state === 'done' ? 'var(--text-secondary)' : 'var(--status-blocked-text)' }}>
                      {' '}{b.blocker.status}
                    </span>
                  )}
                </span>
              ))}
            </div>
          )}
        </>
      )}
    </section>
  );
}
export function ReposList({ repos }: { repos: ManifestRepo[] }) {
  return (
    <ul className="text-xs space-y-2">
      {repos.map(r => (
        <li
          key={r.name ?? Math.random()}
          className="rounded p-2 space-y-0.5"
          style={{ border: '1px solid var(--border-hairline)', backgroundColor: 'var(--surface-elevated)' }}
        >
          <div className="flex items-center gap-2">
            <span className="font-mono font-medium" style={{ color: 'var(--text-primary)' }}>{r.name ?? '—'}</span>
            {r.pushed && (
              <span
                className="px-1.5 py-0.5 text-xs"
                style={{ backgroundColor: 'var(--status-completed-bg, var(--surface-bg))', color: 'var(--status-completed-text, var(--text-secondary))', borderRadius: 'var(--radius-sm)' }}
                title="Branch pushed to remote"
              >
                pushed
              </span>
            )}
          </div>
          {r.branch && (
            <div className="font-mono break-all" style={{ color: 'var(--text-secondary)' }} title={r.branch}>
              {r.branch}
            </div>
          )}
          {r.worktree && r.worktree !== '.' && (
            <div className="font-mono break-all" style={{ color: 'var(--text-muted)' }} title={r.worktree}>
              {r.worktree}
            </div>
          )}
        </li>
      ))}
    </ul>
  );
}

