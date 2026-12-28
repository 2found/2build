// Log: everything that happened, newest first, and each kind at its own `?tab=`.
// The version and the age of the data close every tab.

import { useMemo } from 'react';
import { EmptyState } from '../components/EmptyState';
import { Journal } from '../components/Journal';
import { Area } from '../components/Segmented';
import { VersionLine } from '../components/ShortcutsHelp';
import { Tag } from '../components/Tag';
import { TopBar } from '../components/TopBar';
import { useFilter } from '../contexts/FilterContext';
import type { Snapshot } from '../lib/data';
import { formatDate } from '../lib/format';
import { keep, LOG_TABS, tabOf } from '../lib/routes';
import { useScopedTimeline } from '../lib/scope';
import { DecisionsFeed } from './DecisionsFeed';
import { SkillEvents } from './SkillEvents';
import { Timeline } from './Timeline';

const NEWEST = 200;

interface Entry { ts: string; kind: 'Ticket' | 'Decision' | 'Skill'; who: string; text: string; ticket?: string }

function AllLog({ snapshot }: { snapshot: Snapshot }) {
  const { state } = useFilter();
  const timeline = useScopedTimeline(snapshot, state.project);
  const entries = useMemo<Entry[]>(() => [
    ...timeline.map(e => ({
      ts: e.ts, kind: 'Ticket' as const, who: e.ticket, ticket: e.ticket,
      text: [e.workflow ?? e.event, e.step, e.status, e.note].filter(Boolean).join(' · '),
    })),
    ...(snapshot.decisions ?? []).map(d => ({ ts: d.ts, kind: 'Decision' as const, who: d.skill, text: d.decision || d.phase })),
    ...(snapshot.skillEvents ?? []).map(e => ({
      ts: e.ts, kind: 'Skill' as const, who: e.skill, text: [e.event, e.outcome].filter(Boolean).join(' · '),
    })),
  ].sort((a, b) => (b.ts ?? '').localeCompare(a.ts ?? '')), [timeline, snapshot]);

  return (
    <>
      <TopBar title="All events" count={entries.length} warnings={snapshot.meta.warnings} />
      <div className="pg">
        {entries.length === 0 ? (
          <EmptyState title="Nothing yet" body="Ticket steps, decisions and skill runs appear here as they happen." />
        ) : (
          <ul className="log">
            {entries.slice(0, NEWEST).map((e, i) => (
              <li key={i}>
                <time dateTime={e.ts}>{formatDate(e.ts)}</time>
                <Tag tone={e.kind === 'Decision' ? 'accent' : e.kind === 'Skill' ? 'info' : 'muted'}>{e.kind}</Tag>
                {e.ticket
                  ? <a className="font-mono" href={keep(`#/tickets/${e.ticket}`, window.location.hash, state.project)}>{e.who}</a>
                  : <span className="font-mono">{e.who}</span>}
                <span>{e.text}</span>
              </li>
            ))}
          </ul>
        )}
        {entries.length > NEWEST && (
          <p className="mt-3 text-sm" style={{ color: 'var(--text-secondary)' }}>
            The newest {NEWEST} of {entries.length}. Each tab has all of its own.
          </p>
        )}
      </div>
    </>
  );
}

function JournalLog({ snapshot }: { snapshot: Snapshot }) {
  const lines = snapshot.journalTail ?? [];
  return (
    <>
      <TopBar title="Journal" count={lines.length} warnings={snapshot.meta.warnings} />
      <div className="pg">
        {lines.length === 0 ? <EmptyState title="The journal is empty" body="Lines written by the team appear here." /> : <Journal lines={lines} />}
      </div>
    </>
  );
}

export function Log({ snapshot }: { snapshot: Snapshot }) {
  const tab = tabOf(window.location.hash, LOG_TABS);
  return (
    <Area title="Log" route="#/log" tab={tab} tabs={[['all', 'All'], ['tickets', 'Tickets'], ['decisions', 'Decisions'], ['skills', 'Skills'], ['journal', 'Journal']]}>
      {tab === 'all' && <AllLog snapshot={snapshot} />}
      {tab === 'tickets' && <Timeline snapshot={snapshot} />}
      {tab === 'decisions' && <DecisionsFeed snapshot={snapshot} />}
      {tab === 'skills' && <SkillEvents snapshot={snapshot} />}
      {tab === 'journal' && <JournalLog snapshot={snapshot} />}
      <footer className="pg"><VersionLine meta={snapshot.meta} /></footer>
    </Area>
  );
}
