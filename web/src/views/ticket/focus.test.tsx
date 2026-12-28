// @vitest-environment jsdom
/* What each "needs you" link lands on, the stuck callout, the checkpoint's
   answers, and the read-only page. */
import { act } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as api from '../../lib/api';
import { ID, PENDING, lead, plan, show, unmount } from './testing';

vi.mock('../../lib/api', async actual => ({
  ...await actual<typeof api>(),
  assignTicket: vi.fn(async () => ({})), resolveApproval: vi.fn(async () => ({})), commentOnApproval: vi.fn(async () => ({})),
  decideTicket: vi.fn(async () => ({})), recordActual: vi.fn(async () => ({})), controlTicket: vi.fn(async () => ({})),
  ticketReadiness: vi.fn(async () => ({ available: false, action: 'pr' })),
}));

afterEach(async () => {
  await unmount();
  vi.clearAllMocks();
});

const focusOn = (focus: string) => ({ hash: `#/tickets/${ID}?project=clinic&focus=${focus}` });
const focused = () => document.activeElement as HTMLElement;
const STUCK = {
  detail: {
    status: 'blocked' as const,
    checkpoint: { ticket: ID, workflow: 'builder', step: 'implement', status: 'blocked', note: 'Needs the old schedule', branch: 'main', updated_at: '2026-12-28T09:00:00Z' },
  },
  summary: { floor: { stage: 'build', state: 'stuck' as const, since: '2026-12-28T09:00:00Z', why: 'Needs the old schedule data' } },
};
const worker = (id: string, via: 'direct' | 'orca' = 'direct') => ({
  id, project: 'clinic', ticket: ID, stage: 'build', harness: 'claude', model: null, via,
  activity: null, stuck: { since: null, why: 'quiet' }, seen_at: null,
});

describe('?focus=approval', () => {
  it('opens the review at its start, never on Approve, and approving keeps the keyboard on the page', async () => {
    const ui = await show({ detail: { approval: PENDING } }, focusOn('approval'));
    expect(focused().getAttribute('aria-label')).toBe('Design under review');
    expect(window.location.hash).not.toContain('focus=');
    expect(window.location.hash).toContain('project=clinic');
    await ui.click('Approve');
    expect(api.resolveApproval).toHaveBeenCalledWith('clinic', ID, 'approve', '');
    const resolved = { outcome: 'approved' as const, actor: 'me', at: '2026-12-28T10:05:00Z', note: '' };
    await ui.render({ detail: { approval: { ...PENDING, state: 'approved', resolved } } });
    expect(focused().getAttribute('aria-label')).toBe('Approval');
    expect(ui.text()).toContain('Approved by me');
  });

  it('comments on a block with the keyboard', async () => {
    const ui = await show({ detail: { approval: PENDING } }, focusOn('approval'));
    expect(ui.all('[data-block][tabindex]')).toHaveLength(0);
    await ui.click('Comment on a line');
    ui.$('[data-block="0"]')!.focus();
    await ui.key('Enter');
    expect(ui.text()).toContain('Commenting on');
  });

  it('sends back with a note', async () => {
    const ui = await show({ detail: { approval: PENDING } }, focusOn('approval'));
    await ui.click('Send back with a note');
    expect(focused().tagName).toBe('TEXTAREA');
    expect(ui.button('Send back').disabled).toBe(true);
    await ui.type(focused(), 'use one table');
    await ui.click('Send back');
    expect(api.resolveApproval).toHaveBeenCalledWith('clinic', ID, 'redirect', 'use one table');
    expect(focused()).not.toBe(document.body);
  });

  it('stays on a button after Back', async () => {
    const ui = await show({ detail: { approval: PENDING } }, focusOn('approval'));
    await ui.click('Send back with a note');
    await ui.click('Back');
    expect(focused().textContent).toBe('Send back with a note');
  });

  it('drops after the dialog', async () => {
    const ui = await show({ detail: { approval: PENDING } }, focusOn('approval'));
    await ui.click('Drop');
    await ui.click('Keep it open');
    expect(focused().textContent).toBe('Drop');
    expect(api.resolveApproval).not.toHaveBeenCalled();
    await ui.click('Drop');
    await ui.click(ui.button('Drop', ui.$('[role=dialog]')!));
    expect(api.resolveApproval).toHaveBeenCalledWith('clinic', ID, 'drop', '');
  });

  it('comments on a paragraph', async () => {
    const ui = await show({ detail: { approval: PENDING } });
    await ui.click('requirement');
    await ui.click('Comment on a line');
    await ui.click(ui.$('[aria-label="Design under review"] .md [data-block="1"]')!);
    await ui.type(ui.$('textarea')!, 'say which');
    await ui.click('Add comment');
    expect(api.commentOnApproval).toHaveBeenCalledWith('clinic', ID, { target: 'requirement', anchor: 'block:1', excerpt: 'Text first.', body: 'say which' });
    expect(focused()).not.toBe(document.body);
  });

  it('lands on the title when the checkpoint is gone', async () => {
    const ui = await show({}, focusOn('approval'));
    expect(focused()).toBe(ui.$('h1'));
  });
});

describe('?focus=stuck', () => {
  it('says why, copies the session command and assigns', async () => {
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } });
    const ui = await show({ ...STUCK, snapshot: { workers: [worker('cc-90de')], foremen: [lead('fm-1')] } }, focusOn('stuck'));
    const callout = ui.$('[aria-label=Stuck]')!;
    expect(callout.textContent).toContain('Needs the old schedule data');
    expect(callout.textContent).toContain('Run note: Needs the old schedule');
    expect(focused().textContent).toBe('Copy command');
    await ui.click(focused());
    expect(writeText).toHaveBeenCalledWith('eval "$(bbs ticket session attach cc-90de)"');
    expect(focused().textContent).toBe('Copied');
    await ui.click('Assign');
    await ui.click('fm-1');
    expect(api.assignTicket).toHaveBeenCalledWith('clinic', ID, 'fm-1');
    expect(focused().textContent).toBe('Assign');
  });

  it('takes a bound session when no worker is left, else offers to resume', async () => {
    const sessions = { count: 1, sessions: [{ id: 'cx-1', ticket: ID, product: null, cwd: null, started_at: null, age_min: 100 }] };
    const ui = await show({ ...STUCK, snapshot: { sessions } });
    expect(ui.$('[aria-label=Stuck] code')!.textContent).toBe('eval "$(bbs ticket session attach cx-1)"');
    await ui.render({ ...STUCK });
    expect(ui.$('[aria-label=Stuck] code')!.textContent).toBe(`/bbs:autopilot ${ID}`);
    // a Team Dispatch is not a session, and must not be raced by a second one
    await ui.render({ ...STUCK, snapshot: { workers: [worker('task-1-ab.d1', 'orca')] } });
    expect(ui.$('[aria-label=Stuck] code')).toBeNull();
  });

  it('speaks for a blocked ticket that is off the floor, not for a finished one', async () => {
    const ui = await show({ detail: { status: 'blocked' } });
    expect(ui.$('[aria-label=Stuck]')!.textContent).toContain('Marked blocked');
    await ui.render({ detail: { status: 'done', checkpoint: STUCK.detail.checkpoint } });
    expect(ui.$('[aria-label=Stuck]')).toBeNull();
  });
});

describe('?focus=decide and actual', () => {
  it('opens Decide with the keyboard inside, and closing returns to its button', async () => {
    const ui = await show({}, { hash: `#/tickets/${ID}?tab=history&focus=decide` });
    const dialog = ui.$('[role=dialog]')!;
    expect(dialog.textContent).toContain('Record decision');
    expect(dialog.contains(focused())).toBe(true);
    expect(ui.$('[role=tab][aria-selected=true]')!.textContent).toBe('Overview');
    await ui.key('Escape');
    expect(ui.$('[role=dialog]')).toBeNull();
    expect(focused().textContent).toBe('Decide');
  });

  it('records the actual, and stays on the panel when the button goes away', async () => {
    const overdue = { summary: { planning: plan({ check_overdue: true }) } };
    const ui = await show(overdue, focusOn('actual'));
    const dialog = ui.$('[role=dialog]')!;
    expect(dialog.textContent).toContain('Actual delta');
    await ui.type(dialog.querySelector('input')!, '+2');
    await ui.type(dialog.querySelector('select')!, 'hit');
    await ui.click('Record');
    expect(api.recordActual).toHaveBeenCalledWith('clinic', ID, '+2', 'hit', '', []);
    expect(focused().textContent).toBe('Record actual');
    await ui.render({ summary: { planning: plan() } });
    expect(focused().textContent).toBe('Edit');
  });

  it('drops the link\'s own tab for a planning dialog', async () => {
    await show({}, { hash: `#/tickets/${ID}?tab=history&focus=decide` });
    expect(window.location.hash).not.toContain('tab=');
  });

  it('works again when the same link is followed twice', async () => {
    const ui = await show({}, focusOn('decide'));
    await ui.key('Escape');
    expect(ui.$('[role=dialog]')).toBeNull();
    await act(async () => {
      window.location.hash = `#/tickets/${ID}?project=clinic&focus=decide`;
      await new Promise(r => setTimeout(r, 10));
    });
    expect(ui.$('[role=dialog]')).not.toBeNull();
  });
});

describe('controls', () => {
  it('moves to the header when the banner goes with its button', async () => {
    const control = { state: 'paused' as const, prior_status: 'planned', note: '', actor: 'me', at: '2026-12-28T10:01:00Z' };
    const ui = await show({ detail: { control } });
    const banner = ui.all('button').filter(b => b.textContent === 'Resume')[1];
    await ui.click(banner);
    await ui.render({ detail: { control: null } });
    expect(focused().textContent).toBe('Pause');
  });
});

describe('read-only', () => {
  const REASON = 'Read-only snapshot. Run `bbs dashboard` to make changes.';

  it('disables every action with its reason, and keeps the copy', async () => {
    const overdue = plan({ check_overdue: true });
    const ui = await show(
      { detail: { ...STUCK.detail, approval: PENDING }, summary: { ...STUCK.summary, planning: overdue } },
      { source: 'snapshot', hash: `#/tickets/${ID}?focus=decide` },
    );
    expect(ui.$('[role=dialog]')).toBeNull();
    expect(focused().getAttribute('aria-label')).toBe('Planning');
    const actions = ['Pause', 'Cancel', 'More', 'Assign', 'Approve', 'Send back with a note', 'Drop', 'Comment on a line', 'Edit', 'Decide', 'Record actual', 'Unassigned'];
    for (const name of actions) {
      const b = ui.button(name);
      expect([name, b.disabled, b.title]).toEqual([name, true, REASON]);
      expect(b.getAttribute('aria-describedby')).toBe('control-plane-reason');
    }
    expect(ui.button('Copy command').disabled).toBe(false);
  });

  it('disables the banner too', async () => {
    const control = { state: 'paused' as const, prior_status: 'planned', note: '', actor: 'me', at: '2026-12-28T10:01:00Z' };
    const ui = await show({ detail: { control } }, { source: 'snapshot' });
    const resumes = ui.all('button').filter(b => b.textContent === 'Resume') as HTMLButtonElement[];
    expect(resumes.map(b => [b.disabled, b.title])).toEqual([[true, REASON], [true, REASON]]);
  });
});
