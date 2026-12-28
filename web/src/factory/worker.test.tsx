import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import type { WState } from './state';
import { Worker, WorkerFace } from './Worker';

const ids = Array.from({ length: 60 }, (_, i) => `cc-${i.toString(16)}`);
const draw = (seed: string, state: WState, kind?: string) => renderToStaticMarkup(<Worker seed={seed} state={state} kind={kind} />);
const tools = (html: string) => [...html.matchAll(/fx-s-t-([a-z-]+)/g)].map(m => m[1]);

describe('a worker', () => {
  it('has one face per session, and sessions differ', () => {
    expect(draw('cc-1', 'acting')).toBe(draw('cc-1', 'acting'));
    expect(new Set(ids.map(id => renderToStaticMarkup(<WorkerFace seed={id} state="acting" />))).size).toBe(ids.length);
  });

  it('never looks asleep while it works', () => {
    for (const id of ids) expect(draw(id, 'acting').match(/<ellipse[^>]*fill="var\(--soot-eye\)"/g)?.length ?? 0, id).toBeGreaterThanOrEqual(2);
  });

  it.each([
    ['edit', ['edit']], ['run', ['run-lever', 'run-box']], ['test', ['test']], ['read', ['read']], ['browse', ['browse']],
    ['think', []], ['something new', []], ['upkeep', ['broom']],
  ])('%s shows in its hands', (kind, held) => {
    expect(tools(draw('cc-1', 'acting', kind))).toEqual(held);
  });

  it('puts the tool down when it is not at work, whatever it did last', () => {
    expect(tools(draw('cc-1', 'quiet', 'edit'))).toEqual([]);
    expect(tools(draw('cc-1', 'unknown', 'edit'))).toEqual([]);
    expect(tools(draw('cc-1', 'stuck', 'edit'))).toEqual(['stuck']);
  });

  it('tells every state apart without colour', () => {
    const eyes = (state: WState) => draw('cc-1', state).split('fx-soot-eyes')[1].split('</svg>')[0];
    expect(new Set((['acting', 'quiet', 'unknown', 'stuck'] as const).map(eyes)).size).toBe(4);
    expect(eyes('unknown')).toContain('fx-soot-ask');
  });
});
