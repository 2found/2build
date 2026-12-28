// @vitest-environment jsdom
/* Time, motion, updates in place, actions and the keyboard. */
import { act } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { LONG_MS, QUIET_MS, type FactorySnapshot, type Kind } from './contract';
import { fixture, step } from './fixtures';
import { show } from './testing';

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  delete (HTMLElement.prototype as { animate?: unknown }).animate;
  document.body.replaceChildren();
});

const tick = (ms: number) => act(async () => { vi.advanceTimersByTime(ms); });

/** one worker in Build, seen `age` ms ago */
function lone(kind: Kind | null, age: number): FactorySnapshot {
  const s = fixture('direct');
  s.workers = [{ id: 'cc-1', ticket: 'lc-131', stage: 'build', harness: 'Claude Code', via: 'direct', activity: kind && { kind, at: new Date(Date.parse(s.at) - age).toISOString() } }];
  return s;
}

describe('acting, quiet, unknown', () => {
  it.each<[Kind, number]>([['edit', QUIET_MS], ['run', LONG_MS], ['test', LONG_MS]])('%s falls quiet when its time is up', async (kind, limit) => {
    vi.useFakeTimers();
    const ui = await show(lone(kind, limit - 1500));
    const room = () => ui.$('.fx-room[data-stage=build]')!.className;
    expect(room()).toContain('is-lit');
    expect(ui.$('.fx-worker')!.className).toContain('is-acting');
    const worker = ui.$('.fx-worker');
    await tick(3000);
    expect(room()).toContain('is-dim');
    expect(ui.$('.fx-worker')!.className).toContain('is-quiet');
    expect(ui.$('.fx-worker')).toBe(worker);
    expect(ui.all('.is-acting')).toHaveLength(0);
    await ui.destroy();
  });

  it('leaves the room of an unknown worker dark', async () => {
    const ui = await show(lone(null, 0));
    expect(ui.$('.fx-room[data-stage=build]')!.className).toContain('is-off');
    expect(ui.$('.fx-act')!.textContent).toBe('Unknown');
    await ui.destroy();
  });

  it('moves ages while live, and stops them and the light when the connection is lost', async () => {
    vi.useFakeTimers();
    const live = lone('edit', 8000);
    const ui = await show(live);
    const said = () => ui.$('.fx-crewlist small')!.textContent;
    await tick(5000);
    expect(said()).toBe('Editing · 13s');
    await ui.update({ ...live, connection: 'lost' });
    const frozen = said();
    await tick(60_000);
    expect(said()).toBe(frozen);
    expect(ui.all('.is-lit, .is-awake, .fx-chimney i')).toHaveLength(0);
    expect(ui.$('.fx')!.className).toContain('is-frozen');
    await ui.destroy();
  });
});

describe('a unit nobody can see', () => {
  it('keeps no timer, moves nothing, and catches up when seen again', async () => {
    let seen!: (visible: boolean) => Promise<void>;
    let watching = 0;
    vi.stubGlobal('IntersectionObserver', class {
      constructor(fn: (entries: { isIntersecting: boolean }[]) => void) { seen = v => act(async () => fn([{ isIntersecting: v }])); }
      observe() { watching++; }
      disconnect() { watching--; }
    });
    const animate = vi.fn(function (this: HTMLElement) { return { cancel() {}, onfinish: null }; });
    (HTMLElement.prototype as { animate?: unknown }).animate = animate;
    vi.useFakeTimers();
    const live = lone('edit', 8000);
    const ui = await show(live);
    const said = () => ui.$('.fx-crewlist small')!.textContent;
    await tick(1000);
    await seen(false);
    expect(vi.getTimerCount()).toBe(0);
    expect(ui.$('.fx')!.className).toContain('is-frozen');
    const frozen = said();
    const moved = structuredClone(live);
    moved.tickets.find(k => k.id === 'lc-131')!.stage = moved.workers[0].stage = 'review';
    await tick(30_000);
    expect(said()).toBe(frozen);
    await seen(true);
    expect(said()).toBe('Editing · 39s');
    expect(ui.$('.fx')!.className).not.toContain('is-frozen');
    expect(vi.getTimerCount()).toBe(1);
    await seen(false);
    await ui.update(moved);
    await seen(true);
    expect(animate).not.toHaveBeenCalled();
    await ui.destroy();
    expect(watching).toBe(0);
  });
});

describe('an update', () => {
  const rides = () => {
    const animate = vi.fn(function (this: HTMLElement) { return { cancel() {}, onfinish: null }; });
    (HTMLElement.prototype as { animate?: unknown }).animate = animate;
    return animate;
  };

  it('rides a package once when its ticket changes stage', async () => {
    vi.useFakeTimers();
    const animate = rides();
    const ui = await show();
    expect(animate).not.toHaveBeenCalled();
    const next = step(fixture('busy'));
    await ui.update(next);
    expect(animate).toHaveBeenCalledTimes(1);
    expect(animate.mock.contexts[0].getAttribute('data-ticket')).toBe('lc-131');
    expect(ui.$('.fx-say')!.textContent).toBe('Stop two people booking the same slot moved to Assemble');
    await ui.update(structuredClone(next));
    await tick(3000);
    await ui.set({ theme: 'dark' });
    expect(animate).toHaveBeenCalledTimes(1);
    await ui.destroy();
  });

  it('marks the new place instead under reduced motion, and moves nothing when lost', async () => {
    const animate = rides();
    vi.stubGlobal('matchMedia', () => ({ matches: true }));
    const ui = await show();
    await ui.update(step(fixture('busy')));
    expect(animate).not.toHaveBeenCalled();
    expect(ui.all('.fx-pk.is-moved')).toHaveLength(1);
    vi.unstubAllGlobals();
    await ui.update({ ...fixture('busy'), connection: 'lost' });
    expect(animate).not.toHaveBeenCalled();
    await ui.destroy();
  });

  it('changes in place: workers, rooms and packages keep their elements', async () => {
    const ui = await show();
    const kept = ui.all('.fx-worker, .fx-room, .fx-gate, .fx-pk, [data-need]');
    const next = fixture('busy');
    next.workers = [...next.workers].reverse().map(w => (w.id === 'cc-4f1a' ? { ...w, activity: { kind: 'test', at: next.at } } : w));
    await ui.update(next);
    for (const node of kept) expect(node.isConnected, node.outerHTML.slice(0, 80)).toBe(true);
    expect(ui.$('.fx-worker[data-worker=cc-4f1a] .fx-act')!.textContent).toBe('Testing');
    await ui.destroy();
  });

  it('raises a bar for a ticket on a removed stage and tops the list with it', async () => {
    const ui = await show('custom');
    expect(ui.$('.fx-bars')!.textContent).toContain('1 ticket stands on a stage that no longer exists');
    expect(ui.$('.fx-room[data-stage=privacy]')!.className).toContain('k-generic');
    await ui.click('.fx-bars button');
    expect(ui.$('.fx-panel')!.textContent).toContain('Was on “spike”');
    await ui.key('Escape');
    await ui.click('[data-tab=list]');
    expect(ui.$('.fx-table tbody tr[data-ticket]')!.dataset.ticket).toBe('lc-151');
    await ui.destroy();
  });

  it('keeps a waiting ticket in its room when no doorway follows the stage', async () => {
    const s = fixture('busy');
    s.factory = { ...s.factory, gates: [] };
    const ui = await show(s);
    expect(ui.$('.fx-plate[data-room=plan]')!.textContent).toBe('Plan2');
    expect(ui.$('.fx-pk[data-ticket=lc-118]')).not.toBeNull();
    await ui.destroy();
  });

  it('keeps a really long stage name whole in the accessible name', async () => {
    const long = 'Privacy, security and accessibility sign-off by the outside auditor';
    const s = fixture('custom');
    s.factory = { ...s.factory, stages: s.factory.stages.map(x => (x.id === 'privacy' ? { ...x, label: long } : x)) };
    const ui = await show(s);
    expect(ui.$('.fx-plate[data-room=privacy]')!.getAttribute('aria-label')).toContain(long);
    expect(ui.$('.fx-plate[data-room=privacy] span')!.textContent).toBe(long);
    await ui.destroy();
  });

  it('lists sessions without a ticket and puts them in no room', async () => {
    const s = lone('edit', 0);
    s.workers[0] = { ...s.workers[0], ticket: null, stage: null };
    const ui = await show(s);
    expect(ui.all('.fx-worker')).toHaveLength(0);
    expect(ui.$('.fx-crewlist')!.textContent).toContain('Session without a ticket · Claude Code');
    await ui.click('.fx-crewlist li button');
    expect(ui.$('.fx-panel')!.textContent).toContain('cc-1');
    await ui.key('Escape');
    await ui.click('[data-tab=list]');
    expect(ui.$('tr[data-worker=cc-1]')).not.toBeNull();
    await ui.destroy();
  });
});

describe('actions', () => {
  it('puts the switch back and says why when the host refuses', async () => {
    const ui = await show();
    ui.onAction.mockRejectedValueOnce({ message: 'No launchd here' });
    await ui.click('.fx-switch');
    expect(ui.onAction).toHaveBeenCalledWith('upkeep_set', { on: false });
    expect(ui.$('.fx-switch')!.getAttribute('aria-checked')).toBe('true');
    expect(ui.$('.fx-up [role=alert]')!.textContent).toBe('No launchd here');
    await ui.destroy();
  });

  it('holds the wish until the next snapshot says what is true', async () => {
    const ui = await show();
    await ui.click('.fx-switch');
    expect(ui.$('.fx-switch')!.getAttribute('aria-checked')).toBe('false');
    expect(ui.$('.fx-say')!.textContent).toBe('Sent');
    await ui.update(fixture('busy'));
    expect(ui.$('.fx-switch')!.getAttribute('aria-checked')).toBe('true');
    await ui.destroy();
  });

  it('asks once before cancelling', async () => {
    const ui = await show();
    await ui.click('.fx-crewlist [data-worker=cc-4f1a]');
    const button = (text: string) => ui.all('.fx-panel footer button').find(b => b.textContent === text)!;
    await ui.click(button('Cancel ticket'));
    expect(ui.onAction).not.toHaveBeenCalled();
    expect(document.activeElement!.textContent).toBe('Keep it');
    await ui.click(button('Keep it'));
    await ui.click(button('Cancel ticket'));
    await ui.click(button('Cancel ticket'));
    expect(ui.onAction).toHaveBeenCalledExactlyOnceWith('cancel', { ticket: 'lc-131' });
    await ui.destroy();
  });

  it('shows the host message beside a refused pause, and disables changes when lost', async () => {
    const ui = await show();
    ui.onAction.mockRejectedValueOnce({ message: 'Held by another session' });
    await ui.click('.fx-crewlist [data-worker=cc-4f1a]');
    await ui.click(ui.all('.fx-panel footer button').find(b => b.textContent === 'Pause')!);
    expect(ui.$('.fx-panel footer [role=alert]')!.textContent).toBe('Held by another session');
    await ui.update({ ...fixture('busy'), connection: 'lost' });
    for (const b of ui.all('.fx-panel footer button:not(.is-main)')) expect((b as HTMLButtonElement).disabled).toBe(true);
    expect((ui.$('.fx-switch') as HTMLButtonElement).disabled).toBe(true);
    await ui.destroy();
  });
});

describe('keyboard', () => {
  it('makes the floor one tab stop and walks rooms and doorways with the arrows', async () => {
    const ui = await show();
    const stops = () => ui.all('[data-rove]').filter(n => n.tabIndex === 0);
    expect(ui.all('[data-rove]')).toHaveLength(11);
    expect(stops()).toHaveLength(1);
    await act(async () => stops()[0].focus());
    const names: string[] = [];
    for (let i = 0; i < 4; i++) { await ui.key('ArrowRight'); names.push(document.activeElement!.getAttribute('aria-label')!); }
    expect(names[3]).toBe('Design approval: 1 waiting');
    expect(stops()).toEqual([document.activeElement]);
    await ui.key('ArrowRight');
    expect(document.activeElement!.getAttribute('aria-label')).toBe('Build, 4 here, 3 on shift, 1 stuck');
    await ui.destroy();
  });

  it('closes the panel on Escape, keeps Tab inside it and returns focus', async () => {
    const ui = await show();
    const plate = ui.$('.fx-plate[data-room=build]')!;
    await ui.click(plate);
    expect(document.activeElement!.getAttribute('aria-label')).toBe('Close');
    expect(ui.$('.fx-in')!.hasAttribute('inert')).toBe(true);
    await ui.key('Tab', true);
    expect((document.activeElement as HTMLElement).dataset.ticket).toBeDefined();
    await ui.key('Tab');
    expect(document.activeElement!.getAttribute('aria-label')).toBe('Close');
    await ui.key('Escape');
    expect(ui.$('.fx-panel')).toBeNull();
    expect(document.activeElement).toBe(plate);
    await ui.destroy();
  });

  it('closes the panel when what it shows is gone', async () => {
    const ui = await show();
    await ui.click('.fx-crewlist [data-worker=cc-4f1a]');
    await ui.update(fixture('empty'));
    expect(ui.$('.fx-panel')).toBeNull();
    await ui.destroy();
  });
});

describe('seven-day figures', () => {
  type Flow = NonNullable<FactorySnapshot['flow']>;
  const NAMES = ['shipped', 'lead', 'repair'] as const;
  const full: Flow = { shipped: { now: 14, before: 9, few: false }, lead: { now: 214, before: 340, few: false }, repair: { now: 0.21, before: 0.33, few: false } };
  const read = async (flow: FactorySnapshot['flow']) => {
    const ui = await show({ ...fixture('busy'), flow });
    const figures = ui.all('.fx-stat').map(el => [el.querySelector('em')!.textContent, el.querySelector('small')!.textContent]);
    await ui.destroy();
    return figures;
  };

  it('compares each with the week before', async () => {
    expect(await read(full)).toEqual([['14', 'was 9'], ['3.6h', 'was 5.7h'], ['21%', 'was 33%']]);
  });

  it.each(NAMES.map((name, i) => [name, i] as const))('%s: what the history cannot give is a dash or nothing, never 0', async (name, i) => {
    expect((await read({ ...full, [name]: { now: null, before: null, few: false } }))[i]).toEqual(['–', '']);
    expect((await read({ ...full, [name]: { now: null, before: full[name]!.before, few: false } }))[i][0]).toBe('–');
    expect((await read({ ...full, [name]: { now: full[name]!.now, before: null, few: false } }))[i][1]).toBe('');
  });

  it.each(NAMES.map((name, i) => [name, i] as const))('%s: too few keeps the true value and draws no comparison', async (name, i) => {
    const whole = await read(full);
    expect((await read({ ...full, [name]: { ...full[name], few: true } }))[i]).toEqual([whole[i][0], 'Too few to judge']);
    expect((await read({ ...full, [name]: { now: null, before: null, few: true } }))[i]).toEqual(['–', 'Too few to judge']);
  });

  it('shows dashes and no comparison before there is any flow', async () => {
    expect(await read(null)).toEqual([['–', ''], ['–', ''], ['–', '']]);
  });

  it('counts nothing as shipped on the Release plate until there is a count', async () => {
    const ui = await show({ ...fixture('busy'), flow: null });
    expect(ui.$('.fx-done')).toBeNull();
    await ui.update(fixture('busy'));
    expect(ui.$('.fx-done')!.textContent).toContain('14 shipped');
    await ui.destroy();
  });
});

describe('upkeep switch', () => {
  const off = () => {
    const s = fixture('busy');
    s.upkeep = { on: false, schedule: { en: 'Mondays 09:00', vi: 'thứ Hai 09:00' }, next: null, running: false, last: null };
    return s;
  };

  it('says the agent works unasked before it is turned on, in both languages, and only while it is off', async () => {
    const ui = await show(off());
    const said = () => ui.$(`[id="${ui.$('.fx-up [role=switch]')!.getAttribute('aria-describedby')}"]`)?.textContent;
    expect(said()).toBe('Mondays 09:00: the agent works alone, without asking. Its fix waits for you, uncommitted.');
    await ui.set({ locale: 'vi' });
    expect(said()).toBe('thứ Hai 09:00: agent tự làm, không hỏi lại. Bản sửa chờ bạn, chưa commit.');
    await ui.set({ locale: 'en' });
    await ui.update(fixture('busy'));
    expect(ui.$('.fx-warn')).toBeNull();
    await ui.destroy();
  });

  it('shows why the host refused and puts the switch back', async () => {
    const ui = await show(off(), { onAction: vi.fn(async () => { throw new Error('claude is not installed'); }) });
    await ui.click('.fx-up [role=switch]');
    expect(ui.$('.fx-up [role=switch]')!.getAttribute('aria-checked')).toBe('false');
    expect(ui.$('.fx-up [role=alert]')!.textContent).toBe('claude is not installed');
    await ui.destroy();
  });

  it('asks nothing of a reader who has no switch', async () => {
    const ui = await show(off(), { can: [] });
    expect(ui.$('.fx-up [role=switch]')).toBeNull();
    expect(ui.$('.fx-warn')).toBeNull();
    await ui.destroy();
  });
});

describe('several projects on one floor', () => {
  it('lists gates, questions, then the rest, names each thing\'s project and folds the old', async () => {
    const onAction = vi.fn(async () => {});
    const ui = await show(fixture('all'), { onAction, can: ['open_need', 'open_session'] });
    const rows = () => ui.all('.fx-need').map(n => n.getAttribute('data-need'));
    expect(rows()).not.toContain('n-old');
    expect(ui.$('[data-need=n1] small')!.textContent).toMatch(/^clinic · Waiting for your go · /);
    expect(ui.$('[data-need=n-ask]')!.textContent).toContain('An agent is asking you');
    await act(async () => { ui.$('.fx-more.is-older')!.click(); });
    expect(ui.$('.fx-more.is-older')!.textContent).toBe('Hide older');
    expect(rows().at(-1)).toBe('n-old');
    await act(async () => { ui.$('[data-need=n-ask]')!.click(); });
    expect(onAction).toHaveBeenCalledWith('open_session', { worker: 'cc-b00c' });
    expect(ui.$('[data-worker=cc-b00c] strong')!.textContent).toBe('shop · Claude Code');
    expect(ui.$('[data-worker=cc-4f1a] strong')!.textContent).toBe('Reminder replies');
    await ui.destroy();
  });

  it('counts the old ones and says so in Vietnamese', async () => {
    const ui = await show(fixture('all'), { locale: 'vi' });
    expect(ui.$('.fx-more.is-older')!.textContent).toBe('1 việc cũ hơn');
    expect(ui.$('[data-need=n-ask]')!.textContent).toContain('Phiên đang hỏi bạn');
    await ui.destroy();
  });

  it('says a queued ticket is queued, and why', async () => {
    const ui = await show(fixture('all'), { view: 'list' });
    expect(ui.el.textContent).toContain('Queued · 2 agents are already at work');
    await ui.destroy();
  });
});
