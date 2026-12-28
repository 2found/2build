// @vitest-environment jsdom
import { act } from 'react';
import { afterEach, describe, expect, it } from 'vitest';
import { fixture } from './fixtures';
import { FULL, show, type Mounted } from './testing';

const places = [{ id: 'a', name: 'Shop' }, { id: 'b', name: 'Clinic' }];
const can = [...FULL, 'request', 'start', 'add_place'];
let m: Mounted;
afterEach(() => m.destroy());

const type = (text: string) => act(async () => {
  const box = m.$('.fx-ask textarea') as HTMLTextAreaElement;
  box.focus();
  Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')!.set!.call(box, text);
  box.dispatchEvent(new Event('input', { bubbles: true }));
});
const button = (name: string) => m.all('.fx-ask button').find(b => b.textContent === name) as HTMLButtonElement;

describe('the request box', () => {
  it('is there only when the host takes requests', async () => {
    m = await show('busy');
    expect(m.$('.fx-ask')).toBeNull();
  });

  it('waits for a project when it cannot know which', async () => {
    m = await show({ ...fixture('busy'), places }, { can });
    await type('Add a search');
    expect(button('Start').disabled).toBe(true);
    await m.update({ ...fixture('busy'), places, place: 'b' });
    expect(button('Start').disabled).toBe(false);
  });

  it('sends the words, asks first by default, and says who has it', async () => {
    m = await show({ ...fixture('busy'), places, place: 'b' }, { can });
    m.onAction.mockResolvedValueOnce({ ticket: 'b/bs-1', line: 'started' });
    await type('  Add a search ');
    await m.click(button('Start'));
    expect(m.onAction).toHaveBeenCalledWith('request', { place: 'b', text: 'Add a search', auto: false, shelf: false });
    expect(m.$('.fx-ask-said')!.textContent).toContain('An agent has it.');
    expect((m.$('.fx-ask textarea') as HTMLTextAreaElement).value).toBe('');
  });

  it('offers the next item of the chosen project, and only writes it in the box', async () => {
    m = await show({ ...fixture('busy'), places: [{ ...places[0], next: 'Book a visit' }, places[1]], place: 'a' }, { can });
    await act(async () => (m.$('.fx-ask textarea') as HTMLTextAreaElement).focus());
    await m.click(m.$('.fx-ask-next')!);
    expect((m.$('.fx-ask textarea') as HTMLTextAreaElement).value).toBe('Book a visit');
    expect(m.onAction).not.toHaveBeenCalled();
    expect(m.$('.fx-ask-next')).toBeNull();
  });

  it('says why a request waits, and starts it anyway when told to', async () => {
    m = await show({ ...fixture('busy'), places, place: 'b' }, { can });
    m.onAction.mockResolvedValueOnce({ ticket: 'b/bs-1', line: 'queued', why: '3 changed file(s) are not committed yet' });
    await type('Fix it');
    await m.click(button('Start'));
    expect(m.$('.fx-ask-said')!.textContent).toContain('3 changed file(s)');
    await m.click(button('Start anyway'));
    expect(m.onAction).toHaveBeenLastCalledWith('start', { ticket: 'b/bs-1', auto: false, now: true });
    expect(m.$('.fx-ask-said')!.textContent).toContain('An agent has it.');
  });

  it('tries a failed start again without passing the line', async () => {
    m = await show({ ...fixture('busy'), places, place: 'b' }, { can });
    m.onAction.mockResolvedValueOnce({ ticket: 'b/bs-1', line: '', why: 'claude is not installed' });
    await type('Fix it');
    await m.click(button('Start'));
    m.onAction.mockResolvedValueOnce({ ticket: 'b/bs-1', line: 'queued', why: 'waits its turn' });
    await m.click(button('Retry'));
    expect(m.onAction).toHaveBeenLastCalledWith('start', { ticket: 'b/bs-1', auto: false, now: false });
    expect(m.$('.fx-ask-said')!.textContent).toContain('In line.');
  });

  it('folds when the person goes elsewhere with nothing typed', async () => {
    m = await show({ ...fixture('busy'), places, place: 'b' }, { can });
    await act(async () => (m.$('.fx-ask textarea') as HTMLElement).focus());
    await m.click(m.$('.fx-ask-how input') as HTMLElement);
    expect(m.$('.fx-ask.is-open')).not.toBeNull();
    await act(async () => (m.$('.fx-needs') as HTMLElement).click());
    expect(m.$('.fx-ask.is-open')).toBeNull();
  });

  it('keeps the words when the host refuses', async () => {
    m = await show({ ...fixture('busy'), places, place: 'b' }, { can });
    m.onAction.mockRejectedValueOnce(new Error('no such project'));
    await type('Fix it');
    await m.click(button('Start'));
    expect(m.$('.fx-ask')!.textContent).toContain('no such project');
    expect((m.$('.fx-ask textarea') as HTMLTextAreaElement).value).toBe('Fix it');
  });
});
