// The history, read when a page that shows it is opened: `GET /api/log`. It is
// not in the poll, and nothing keeps it after the page is left.

import { useCallback, useEffect, useState } from 'react';
import { get } from './api';

export const LOG_LIMIT = 500;

export interface TimelineEvent {
  ts: string;
  ticket: string;
  project?: string;
  workflow?: string;
  step?: string;
  status?: string;
  note?: string;
  event?: string;
  [k: string]: unknown;
}

export interface DecisionRow {
  ts: string;
  skill: string;
  phase: string;
  classification: string;
  principle: string;
  decision: string;
  [k: string]: unknown;
}

export interface SkillEventRow {
  ts: string;
  skill: string;
  event: string;
  session?: string;
  duration_s?: number;
  outcome?: string;
  provider_usage?: { available: boolean; total_tokens?: number | null; reason?: string };
  [k: string]: unknown;
}

export interface Rollup {
  per_skill: { skill: string; runs: number; total_s: number; success: number; error: number }[];
  per_day: { day: string; runs: number }[];
  outcome: { outcome: string; count: number }[];
}

export interface LogData {
  timeline: TimelineEvent[];
  decisions: DecisionRow[];
  skills: SkillEventRow[];
  journal: string[];
  /** How many there are; each list above is cut at the limit, newest first. */
  totals: { timeline: number; decisions: number; skills: number };
  rollup: Rollup;
}

export async function fetchLog(project: string, signal?: AbortSignal): Promise<LogData> {
  const raw = await get<Partial<LogData>>(`/api/log?project=${encodeURIComponent(project)}&limit=${LOG_LIMIT}`, signal);
  const timeline = raw.timeline ?? [], decisions = raw.decisions ?? [], skills = raw.skills ?? [];
  return {
    timeline, decisions, skills,
    journal: raw.journal ?? [],
    totals: raw.totals ?? { timeline: timeline.length, decisions: decisions.length, skills: skills.length },
    rollup: { per_skill: raw.rollup?.per_skill ?? [], per_day: raw.rollup?.per_day ?? [], outcome: raw.rollup?.outcome ?? [] },
  };
}

export interface LogState {
  /** Undefined until the first answer for this project. */
  log: LogData | undefined;
  error: string;
  loading: boolean;
  reload: () => void;
}

/** Read on open, again when the project changes and on `reload`. */
export function useLog(project: string): LogState {
  const [state, setState] = useState<{ project: string; log?: LogData; error: string; loading: boolean }>(
    { project, error: '', loading: true },
  );
  const [nonce, setNonce] = useState(0);
  useEffect(() => {
    const ctl = new AbortController();
    setState(s => ({ project, log: s.project === project ? s.log : undefined, error: '', loading: true }));
    fetchLog(project, ctl.signal).then(
      log => { if (!ctl.signal.aborted) setState({ project, log, error: '', loading: false }); },
      (e: unknown) => {
        if (!ctl.signal.aborted) setState(s => ({ ...s, error: e instanceof Error ? e.message : String(e), loading: false }));
      },
    );
    return () => ctl.abort();
  }, [project, nonce]);
  const reload = useCallback(() => setNonce(n => n + 1), []);
  const current = state.project === project;
  return { log: current ? state.log : undefined, error: current ? state.error : '', loading: !current || state.loading, reload };
}
