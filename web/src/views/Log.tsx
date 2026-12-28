// Log: everything that happened, newest first, and each kind at its own `?tab=`.
// The history is read when the page is opened. The version and the age of the
// data close every tab.

import { useMemo, type ReactNode } from 'react';
import { EmptyState } from '../components/EmptyState';
import { Journal } from '../components/Journal';
import { Area } from '../components/Segmented';
import { VersionLine } from '../components/ShortcutsHelp';
import { Tag } from '../components/Tag';
import { TopBar } from '../components/TopBar';
import { Unreadable } from '../components/Unreadable';
import { useFilter } from '../contexts/FilterContext';
import type { Snapshot } from '../lib/data';
import { formatDate } from '../lib/format';
import { useLog, type LogData } from '../lib/log';
import { keep, LOG_TABS, tabOf, ticketHref } from '../lib/routes';
import { DecisionsFeed } from './DecisionsFeed';
import { LogGate, Reload } from './LogParts';
import { SkillEvents } from './SkillEvents';
import { Timeline } from './Timeline';

const NEWEST = 200;

interface Entry { ts: string; kind: 'Ticket' | 'Decision' | 'Skill'; who: string; text: string; ticket?: string; project?: string }

function AllLog({ snapshot, log, actions }: { snapshot: Snapshot; log: LogData; actions: ReactNode }) {
  const { state } = useFilter();
  const entries = useMemo<Entry[]>(() => [
    ...log.timeline.map(e => ({
      ts: e.ts, kind: 'Ticket' as const, who: e.ticket, ticket: e.ticket, project: e.project,
      text: [e.workflow ?? e.event, e.step, e.status, e.note].filter(Boolean).join(' · '),
    })),
    ...log.decisions.map(d => ({ ts: d.ts, kind: 'Decision' as const, who: d.skill, text: d.decision || d.phase })),
    ...log.skills.map(e => ({
      ts: e.ts, kind: 'Skill' as const, who: e.skill, text: [e.event, e.outcome].filter(Boolean).join(' · '),
    })),
  ].sort((a, b) => (b.ts ?? '').localeCompare(a.ts ?? '')), [log]);
  const total = log.totals.timeline + log.totals.decisions + log.totals.skills;

  return (
    <>
      <TopBar title="All events" count={total} actions={actions} />
      <div className="pg">
        {entries.length === 0 ? (
          <EmptyState title="Nothing yet" body="Ticket steps, decisions and skill runs appear here as they happen." />
        ) : (
          <ul className="log">
            {entries.slice(0, NEWEST).map((e, i) => (
              <li key={i}>
                <time dateTime={e.ts}>{formatDate(e.ts)}</time>
                <Tag tone={e.kind === 'Decision' ? 'accent' : e.kind === 'Skill' ? 'info' : 'muted'}>{e.kind}</Tag>
                {e.ticket && e.project
                  ? <a className="font-mono" href={keep(ticketHref(e.project, e.ticket), window.location.hash, state.project)}>{e.who}</a>
                  : <span className="font-mono">{e.who}</span>}
                <span>
                  {state.project === 'all' && e.project && <span style={{ color: 'var(--text-muted)' }}>{snapshot.projects[e.project]?.name} · </span>}
                  {e.text}
                </span>
              </li>
            ))}
          </ul>
        )}
        {total > NEWEST && (
          <p className="mt-3 text-sm" style={{ color: 'var(--text-secondary)' }}>
            The newest {Math.min(NEWEST, entries.length)} of {total}. Each tab has more of its own.
          </p>
        )}
      </div>
    </>
  );
}

function JournalLog({ lines, actions }: { lines: string[]; actions: ReactNode }) {
  return (
    <>
      <TopBar title="Journal" count={lines.length} actions={actions} />
      <div className="pg">
        {lines.length === 0 ? <EmptyState title="The journal is empty" body="Lines written by the team appear here." /> : <Journal lines={lines} />}
      </div>
    </>
  );
}

export function Log({ snapshot }: { snapshot: Snapshot }) {
  const tab = tabOf(window.location.hash, LOG_TABS);
  const read = useLog(useFilter().state.project);
  const actions = <Reload state={read} />;
  return (
    <Area title="Log" route="#/log" tab={tab} tabs={[['all', 'All'], ['tickets', 'Tickets'], ['decisions', 'Decisions'], ['skills', 'Skills'], ['journal', 'Journal']]}>
      <LogGate state={read}>
        {log => (
          <>
            {tab === 'all' && <AllLog snapshot={snapshot} log={log} actions={actions} />}
            {tab === 'tickets' && <Timeline snapshot={snapshot} log={log} actions={actions} />}
            {tab === 'decisions' && <DecisionsFeed log={log} actions={actions} />}
            {tab === 'skills' && <SkillEvents log={log} actions={actions} />}
            {tab === 'journal' && <JournalLog lines={log.journal} actions={actions} />}
          </>
        )}
      </LogGate>
      <footer className="pg space-y-2">
        <Unreadable warnings={snapshot.warnings} />
        <VersionLine version={snapshot.version} />
      </footer>
    </Area>
  );
}
