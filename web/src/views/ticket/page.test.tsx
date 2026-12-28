// @vitest-environment jsdom
/* The five tabs, the header actions, and a change made by another page. */
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as api from '../../lib/api';
import { BUILTIN } from '../../lib/builtinFactory';
import { EMPTY, ID, PENDING, lead, show, snapshotOf, unmount } from './testing';

vi.mock('../../lib/api', async actual => ({
  ...await actual<typeof api>(),
  assignTicket: vi.fn(async () => ({})), controlTicket: vi.fn(async () => ({})), deleteTicket: vi.fn(async () => ({})),
  setTicketStatus: vi.fn(async () => ({})), resolveApproval: vi.fn(async () => ({})), commentOnApproval: vi.fn(async () => ({})),
  ticketReadiness: vi.fn(async () => ({ available: true, action: 'pr', ready: false, reason_codes: ['qa_missing'] })),
}));
vi.mock('../../lib/project', async actual => ({ ...await actual<object>(), readProject: vi.fn(() => new Promise(() => {})) }));

afterEach(async () => {
  await unmount();
  vi.clearAllMocks();
});

const FULL = {
  design: 'Design text', report: 'Report text', manifest: 'id: x', handoffs: [{ name: '001.md', body: 'handoff' }],
  reviews: [{ name: 'review.md', body: 'review' }], verdicts: [{ name: 'qa.md', body: 'DONE' }], evidence: ['evidence/shot.png'],
  history: [{ ts: '2026-12-28T09:00:00Z', event: 'checkpoint', workflow: 'builder', step: 'implement', note: 'wrote it' }],
  repos: [{ name: 'clinic', branch: 'main', canonical: '/repo', worktree: '.', base: 'main', pushed: false }],
  prototype: { path: '/t/prototype.html', bytes: 10, html: '<p>mock</p>' },
};

const tabs = (ui: Awaited<ReturnType<typeof show>>) => ui.all('[role=tab]');
const docs = (ui: Awaited<ReturnType<typeof show>>) => ui.all('nav[aria-label=Documents] button').map(b => b.textContent);

it('opens the project a link names when two hold the id, and leaves the selection at every project', async () => {
  const row = (project: string) => ({ ...snapshotOf({ detail: { title: `In ${project}` } }).projects.clinic });
  const ui = await show({ snapshot: { projects: { clinic: row('clinic'), shop: row('shop') } } }, { hash: `#/tickets/${ID}?in=shop&project=all`, source: 'snapshot' });
  expect(ui.$('h1')!.textContent).toBe('In shop');
  expect(window.location.hash).toContain('project=all');
});

it('opens a ticket of another project than the selected one', async () => {
  const clinic = snapshotOf({ detail: { title: 'In clinic' } }).projects.clinic;
  const shop = { ...clinic, tickets: [], ticketDetail: {} };
  const ui = await show({ snapshot: { projects: { clinic, shop } } }, { hash: `#/tickets/${ID}?project=shop`, source: 'snapshot' });
  expect(ui.$('h1')!.textContent).toBe('In clinic');
});

it("calls a project's own gate by its name", async () => {
  const given = { detail: { approval: { ...PENDING, kind: 'push-go' } } };
  const clinic = snapshotOf(given).projects.clinic;
  const factory = { ...BUILTIN, gates: [...BUILTIN.gates, { id: 'push-go', after: 'qa', label: 'Push go' }], name: 'line', check: { at: '2026-12-28T10:00:00Z', problems: [] } };
  const ui = await show({ ...given, snapshot: { projects: { clinic: { ...clinic, factory } } } });
  expect(ui.$('[aria-label=Approval] h2')!.textContent).toBe('Push go — waiting on you');
  expect(ui.text()).not.toContain('published a plan');
});

describe('tabs', () => {
  it('has five, and lists on Documents what exists', async () => {
    const ui = await show({ detail: FULL });
    expect(tabs(ui).map(t => t.textContent)).toEqual(['Overview', 'Documents', 'Evidence', 'Project', 'History']);
    expect(ui.$('[aria-label=Facts]')).not.toBeNull();
    expect(ui.$('[aria-label=Planning]')).not.toBeNull();

    await ui.click('Documents');
    expect(window.location.hash).toContain('tab=documents');
    expect(docs(ui)).toEqual(['Project report', 'Requirement', 'Plan', 'Design', 'Prototype', 'Handoffs1', 'Reviews1', 'Manifest']);
    expect(ui.text()).toContain('Report text');
    for (const [name, shows] of [['Requirement', 'Text first'], ['Plan', 'Steps'], ['Design', 'Design text'], ['Manifest', 'id: x'], ['Handoffs1', '001.md'], ['Reviews1', 'review.md']]) {
      await ui.click(name);
      expect(ui.text()).toContain(shows);
    }
    await ui.click('Prototype');
    expect(ui.$('iframe')!.getAttribute('srcdoc')).toBe('<p>mock</p>');
    expect(ui.$('a[target=_blank]')!.getAttribute('href')).toBe(`/api/tickets/clinic/${ID}/prototype`);
  });

  it('shows readiness, QA files and evidence', async () => {
    const ui = await show({ detail: FULL });
    await ui.click('Evidence');
    expect(ui.text()).toContain('qa_missing');
    expect(ui.text()).toContain('qa.md');
    expect(ui.text()).toContain('evidence/shot.png');
  });

  it('keeps project, waves and repos together, and history apart', async () => {
    const node = { id: ID, title: 't', parent: '', position: '1', status: 'done', qa: 'DONE', review_pr: 'DONE', children: [], blocked_by: [], blocks: [], wave: 0, state: 'done' as const, external: false, dangling: false };
    const dag = { root: ID, nodes: [node], waves: [[ID]], cycles: [], counts: { nodes: 1, waves: 1, ready: 0, waiting: 0, done: 1, running: 0, external: 0, dangling: 0 } };
    const ui = await show({ detail: { ...FULL, dag } });
    await ui.click('Project');
    expect(ui.text()).toContain('Wave 0');
    expect(ui.$('[aria-label=Repos]')!.textContent).toContain('clinic');
    expect(ui.$('.project-panel, [role=status]')).not.toBeNull(); // the project panel is reading
    await ui.click('History');
    expect(ui.text()).toContain('wrote it');
  });

  it('says so on every tab of an empty ticket', async () => {
    const ui = await show({ detail: EMPTY, summary: { planning: undefined } });
    for (const [name, says] of [['Documents', 'Nothing on this ticket yet'], ['Evidence', 'No QA evidence yet'], ['Project', 'No project, dependency or repo'], ['History', 'No history']]) {
      await ui.click(name);
      expect(ui.text()).toContain(says);
    }
  });

  it('opens on the tab the link names', async () => {
    const ui = await show({}, { hash: `#/tickets/${ID}?tab=history` });
    expect(ui.$('[role=tab][aria-selected=true]')!.textContent).toBe('History');
  });
});

describe('header actions', () => {
  it('pauses with a note, cancels after asking, and keeps the keyboard', async () => {
    const ui = await show();
    await ui.click('Pause');
    await ui.type(ui.$('[aria-label="Pause ticket"] textarea')!, 'wait for data');
    await ui.click(ui.button('Pause', ui.$('[aria-label="Pause ticket"]')!));
    expect(api.controlTicket).toHaveBeenLastCalledWith('clinic', ID, 'pause', 'wait for data');

    // the server's answer arrives: Pause becomes Resume, and the keyboard follows
    ui.button('Pause').focus();
    const control = { state: 'paused' as const, prior_status: 'planned', note: '', actor: 'me', at: '2026-12-28T10:01:00Z' };
    await ui.render({ detail: { control } });
    expect(document.activeElement!.textContent).toBe('Resume');
    await ui.click('Resume');
    expect(api.controlTicket).toHaveBeenLastCalledWith('clinic', ID, 'resume', '');
  });

  it('cancels only after the dialog, and returns to Cancel', async () => {
    const ui = await show();
    await ui.click('Cancel');
    expect(api.controlTicket).not.toHaveBeenCalled();
    expect(ui.$('[role=dialog]')!.contains(document.activeElement)).toBe(true);
    await ui.click('Keep working');
    expect(document.activeElement!.textContent).toBe('Cancel');
    await ui.click('Cancel');
    await ui.click('Cancel ticket');
    expect(api.controlTicket).toHaveBeenLastCalledWith('clinic', ID, 'cancel', '');
  });

  it('restores a cancelled ticket from the header and from the banner', async () => {
    const control = { state: 'cancelled' as const, prior_status: 'planned', note: 'no', actor: 'me', at: '2026-12-28T10:01:00Z' };
    const ui = await show({ detail: { control } });
    await ui.click('Restore');
    await ui.click('Restore to planned');
    expect(vi.mocked(api.controlTicket).mock.calls).toEqual([['clinic', ID, 'restore', ''], ['clinic', ID, 'restore', '']]);
  });

  it('sets a status and assigns from More', async () => {
    const ui = await show({ snapshot: { foremen: [lead('fm-1')] } });
    await ui.click('More');
    const select = ui.$('[aria-label="More actions"] select') as HTMLSelectElement;
    expect([...select.options].map(o => o.value)).not.toContain('unknown');
    await ui.type(select, 'blocked');
    await ui.click('Set');
    expect(api.setTicketStatus).toHaveBeenCalledWith('clinic', ID, 'blocked');
    await ui.click('More');
    await ui.click('fm-1');
    expect(api.assignTicket).toHaveBeenCalledWith('clinic', ID, 'fm-1');
  });

  it('deletes only after the dialog, then goes to the list with the keyboard', async () => {
    const ui = await show();
    await ui.click('More');
    await ui.click('Delete ticket…');
    expect(ui.$('[role=dialog]')!.textContent).toContain('~/.babysit/trash/');
    await ui.click('Keep it');
    expect(document.activeElement!.textContent).toBe('More');
    expect(api.deleteTicket).not.toHaveBeenCalled();
    await ui.click('More');
    await ui.click('Delete ticket…');
    await ui.click('Delete');
    expect(api.deleteTicket).toHaveBeenCalledWith('clinic', ID);
    expect(window.location.hash.startsWith('#/tickets')).toBe(true);
    expect(window.location.hash).not.toContain(ID);
    await new Promise(r => setTimeout(r, 80));
    expect(document.activeElement!.tagName).toBe('MAIN');
  });
});

describe('a change from another page', () => {
  it('keeps the tab, the open document and a half-typed note', async () => {
    const ui = await show({ detail: { approval: PENDING } });
    await ui.click('Send back with a note');
    await ui.type(ui.$('textarea')!, 'half a thought');
    await ui.click('Documents');
    await ui.click('Plan');
    await ui.render({ detail: { approval: PENDING, updated_at: '2026-12-28T10:05:00Z', report: 'just written', assignee: 'fm-1' } });
    expect(ui.$('[role=tab][aria-selected=true]')!.textContent).toBe('Documents');
    expect(ui.$('nav[aria-label=Documents] [aria-current]')!.textContent).toBe('Plan');
    expect((ui.$('textarea') as HTMLTextAreaElement).value).toBe('half a thought');
  });

  it('keeps the note when the checkpoint is answered elsewhere, and says so', async () => {
    const ui = await show({ detail: { approval: PENDING } });
    await ui.click('Send back with a note');
    await ui.type(ui.$('textarea')!, 'half a thought');
    const resolved = { outcome: 'approved' as const, actor: 'lead', at: '2026-12-28T10:05:00Z', note: '' };
    await ui.render({ detail: { approval: { ...PENDING, state: 'approved', resolved } } });
    expect((ui.$('textarea') as HTMLTextAreaElement).value).toBe('half a thought');
    expect(ui.$('[role=alert]')!.textContent).toContain('approved by lead');
    expect(ui.$('[aria-label=Approval] h2')!.textContent).toContain('answered elsewhere');
    expect(ui.button('Send back').disabled).toBe(true);
    await ui.click('Show the current state');
    expect(ui.$('textarea')).toBeNull();
    expect(ui.text()).toContain('Approved');
  });

  it('keeps an open pause note when the ticket is paused elsewhere', async () => {
    const ui = await show();
    await ui.click('Pause');
    await ui.type(ui.$('[aria-label="Pause ticket"] textarea')!, 'mine');
    await ui.render({ detail: { control: { state: 'paused', prior_status: 'planned', note: '', actor: 'x', at: '2026-12-28T10:01:00Z' } } });
    expect((ui.$('[aria-label="Pause ticket"] textarea') as HTMLTextAreaElement).value).toBe('mine');
  });

  it('leaves a checkpoint that arrives folded until asked for', async () => {
    const ui = await show();
    await ui.click('History');
    await ui.render({ detail: { approval: PENDING } });
    expect(ui.$('[aria-label="Design under review"]')).toBeNull();
    await ui.click('Review the design');
    expect(document.activeElement).toBe(ui.$('[aria-label="Design under review"]'));
    expect(ui.$('[role=tab][aria-selected=true]')!.textContent).toBe('History');
  });
});
