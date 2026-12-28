// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import * as api from '../lib/api';
import { Welcome } from './Welcome';

vi.mock('../lib/api', () => ({ fetchSetup: vi.fn(), openOrca: vi.fn(), pickFolder: vi.fn(), addProject: vi.fn(), setupProject: vi.fn() }));

const ready: api.Setup = { orca: 'ready', agent: { name: 'claude', state: 'ready' }, projects: [{ slug: '', name: 'shop', dir: '/w/shop', ready: false }], pick_folder: true };
let root: Root, el: HTMLElement;
const done = vi.fn();

async function show(setup: api.Setup) {
  vi.mocked(api.fetchSetup).mockResolvedValue(setup);
  el = document.body.appendChild(document.createElement('div'));
  root = createRoot(el);
  await act(async () => root.render(<Welcome onDone={done} />));
}
const click = (name: string) => act(async () => {
  const b = [...el.querySelectorAll('button')].find(x => (x.getAttribute('aria-label') ?? x.textContent) === name);
  if (!b) throw new Error(`no button ${name}: ${el.textContent}`);
  b.click();
});

beforeEach(() => { vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true); vi.clearAllMocks(); });
afterEach(() => { act(() => root.unmount()); el.remove(); vi.unstubAllGlobals(); });

it('says what is missing on this machine', async () => {
  await show({ ...ready, orca: 'closed', agent: { name: 'claude', state: 'plugin', fix: 'bbs install claude' } });
  expect(el.textContent).toContain('bbs install claude');
  await click('Open Orca');
  expect(api.openOrca).toHaveBeenCalled();
  expect(api.fetchSetup).toHaveBeenCalledTimes(2);
  vi.mocked(api.openOrca).mockRejectedValueOnce(new Error('Orca did not open'));
  await click('Open Orca');
  expect(el.querySelector('[role=alert]')?.textContent).toContain('Orca did not open');
});

it('adds a project Orca knows, and offers to have it learned', async () => {
  vi.mocked(api.addProject).mockResolvedValue({ bare: false, project: 'shop', dir: '/w/shop', ready: false });
  await show(ready);
  await click('Add shop');
  expect(api.addProject).toHaveBeenCalledWith('/w/shop', false);
  await click('Let an agent learn it');
  expect(api.setupProject).toHaveBeenCalledWith('shop');
  await click('Go to the floor');
  expect(done).toHaveBeenCalledWith('shop');
});

it('asks before it makes a repository in a chosen folder', async () => {
  vi.mocked(api.pickFolder).mockResolvedValue({ dir: '/w/idea' });
  vi.mocked(api.addProject).mockResolvedValueOnce({ bare: true }).mockResolvedValueOnce({ bare: false, project: 'idea', dir: '/w/idea', ready: true });
  await show(ready);
  await click('Choose a folder');
  expect(done).not.toHaveBeenCalled();
  await click('Set it up');
  expect(api.addProject).toHaveBeenLastCalledWith('/w/idea', true);
  expect(done).toHaveBeenCalledWith('idea');
});

it('does nothing when the folder dialog is cancelled, and shows a refusal', async () => {
  vi.mocked(api.pickFolder).mockResolvedValue({ dir: '' });
  await show(ready);
  await click('Choose a folder');
  expect(api.addProject).not.toHaveBeenCalled();
  vi.mocked(api.addProject).mockRejectedValue(new Error('cannot name it'));
  await click('Add shop');
  expect(el.querySelector('[role=alert]')!.textContent).toBe('cannot name it');
});
