import { describe, expect, it } from 'vitest';
import { areaOf, FLOOR_TABS, keep, LOG_TABS, PLAN_TABS, redirect, tabOf, withParams } from './routes';

/* every address an older dashboard wrote, without a query and with one */
const OLD: [string, string, string][] = [
  ['#/', '#/', '#/?project=a&lang=vi'],
  ['#/live', '#/', '#/?project=a&lang=vi'],
  ['#/needs', '#/', '#/?project=a&lang=vi'],
  ['#/foremen', '#/?tab=teams', '#/?tab=teams&project=a&lang=vi'],
  ['#/settings', '#/?tab=teams', '#/?tab=teams&project=a&lang=vi'],
  ['#/milestones', '#/plan?tab=milestones', '#/plan?tab=milestones&project=a&lang=vi'],
  ['#/milestones/m-1', '#/plan?tab=milestones&id=m-1', '#/plan?tab=milestones&id=m-1&project=a&lang=vi'],
  ['#/company', '#/numbers?tab=company', '#/numbers?tab=company&project=a&lang=vi'],
  ['#/analytics', '#/numbers?tab=skills', '#/numbers?tab=skills&project=a&lang=vi'],
  ['#/timeline', '#/log?tab=tickets', '#/log?tab=tickets&project=a&lang=vi'],
  ['#/decisions', '#/log?tab=decisions', '#/log?tab=decisions&project=a&lang=vi'],
  ['#/skill-events', '#/log?tab=skills', '#/log?tab=skills&project=a&lang=vi'],
  ['#/tickets', '#/tickets', '#/tickets?project=a&lang=vi'],
  ['#/tickets/a-1', '#/tickets/a-1', '#/tickets/a-1?project=a&lang=vi'],
  ['#/plan', '#/plan', '#/plan?project=a&lang=vi'],
];

describe('old addresses', () => {
  it.each(OLD)('%s', (from, bare, kept) => {
    expect(redirect(from)).toBe(bare);
    expect(redirect(`${from}?project=a&lang=vi`)).toBe(kept);
    expect(redirect(redirect(from))).toBe(bare);
    expect(areaOf(redirect(from))).not.toBeNull();
  });

  it('keeps a filter written as it was and replaces a stale tab', () => {
    expect(redirect('#/decisions?label=qa,implement&tab=x')).toBe('#/log?tab=decisions&label=qa,implement');
    expect(redirect('#/company/?q=a%20b')).toBe('#/numbers?tab=company&q=a%20b');
    expect(redirect('')).toBe('#/');
    expect(redirect('#/nowhere')).toBe('#/nowhere');
    expect(areaOf('#/nowhere')).toBeNull();
  });
});

describe('sub-views', () => {
  it('falls back to the first tab', () => {
    expect(tabOf('#/', FLOOR_TABS)).toBe('floor');
    expect(tabOf('#/?tab=teams', FLOOR_TABS)).toBe('teams');
    expect(tabOf('#/plan?tab=nope', PLAN_TABS)).toBe('list');
    expect(tabOf('#/log', LOG_TABS)).toBe('all');
  });

  it('sets and removes one parameter without touching the rest', () => {
    expect(withParams('#/?project=a&status=todo,blocked', { tab: 'list' })).toBe('#/?tab=list&project=a&status=todo,blocked');
    expect(withParams('#/?tab=list&lang=vi', { tab: null })).toBe('#/?lang=vi');
    expect(withParams('#/?tab=list', { tab: null })).toBe('#/');
  });

  it('keeps the project and the language on a link', () => {
    expect(keep('#/plan', '#/?project=a&lang=vi&status=todo')).toBe('#/plan?project=a&lang=vi');
    expect(keep('#/plan?tab=board', '#/tickets?lang=vi', 'b')).toBe('#/plan?project=b&lang=vi&tab=board');
    expect(keep('#/tickets?project=all', '#/?project=a')).toBe('#/tickets?project=all');
    expect(keep('#/log', '#/')).toBe('#/log');
  });
});
