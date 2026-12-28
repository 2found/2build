/* The host side of bridge v2: it feeds the frame a fixture, grants three
   actions and applies them to its own state. `?s=` picks the fixture. */
import { fixture, step } from './fixtures.js';

const CAN = ['pause', 'resume', 'open_need'];
/* stand-ins for a host's theme tokens, sent when "Host colours" is ticked */
const COLOURS = {
  light: { '--background': '#f6f4ff', '--card': '#ffffff', '--primary': '#5b3fd6', '--primary-foreground': '#ffffff', '--border': '#ddd8f5' },
  dark: { '--background': '#13101f', '--card': '#1d1930', '--primary': '#b3a1ff', '--primary-foreground': '#171029', '--border': '#342d55' },
};

const $ = id => document.getElementById(id);
const frame = $('frame');
const query = new URLSearchParams(location.search);
/* this host runs no upkeep and no teams: it has no upkeep to show, and grants no capability for either */
let state = { ...fixture(query.get('s') ?? 'busy'), upkeep: null };
$('theme').value = query.get('theme') === 'dark' ? 'dark' : 'light';
$('locale').value = query.get('lang') === 'vi' ? 'vi' : 'en';

const send = message => frame.contentWindow.postMessage({ v: 2, ...message }, '*');
const say = text => { $('said').textContent = text; };
const tokens = () => ($('tokens').checked ? COLOURS[$('theme').value] : {});
const changed = () => send({ type: 'changed', lists: ['tasks'] });
const init = level => send({ type: 'init', level, theme: $('theme').value, locale: $('locale').value, tokens: tokens(), viewer: { kind: 'operator' }, project: null, projects: [], visible: !$('hide').checked });

class Refusal extends Error {
  constructor(code, message) { super(message); this.code = code; }
}

function act(name, input) {
  if (!CAN.includes(name)) throw new Refusal('unsupported', `This host does not offer ${name}`);
  if ($('refuse').checked) throw new Refusal('refused', 'The second host refused: nothing changed');
  if (name === 'open_need') { say(`The host would open need ${input.need} of ${input.ticket}`); return; }
  const ticket = state.tickets.find(t => t.id === input.ticket);
  const fits = name === 'pause' ? ['waiting', 'running', 'stuck'] : ['paused'];
  if (!ticket || !fits.includes(ticket.state)) throw new Refusal('refused', `Nothing to ${name} on ${input.ticket}`);
  ticket.state = name === 'pause' ? 'paused' : 'waiting';
  ticket.since = new Date().toISOString();
  if (name === 'pause') {
    /* a paused ticket has no worker and asks for nothing */
    state.workers = state.workers.filter(w => w.ticket !== ticket.id);
    state.needs = state.needs.filter(n => !(n.ticket === ticket.id && n.kind === 'stuck'));
  }
  say(`${name} ${ticket.id}`);
}

addEventListener('message', event => {
  const m = event.data;
  if (event.source !== frame.contentWindow || m?.v !== 2) return;
  if (m.type === 'ready') return init(Math.min(4, m.level));
  if (m.type !== 'call') return;
  const reply = body => send({ type: 'result', id: m.id, ...body });
  try {
    if (m.mode === 'view' && m.name === 'factory') return reply({ ok: true, output: { snapshot: state, can: CAN } });
    if (m.mode !== 'action' || !m.request_id) throw new Refusal('unsupported', 'Unknown call');
    act(m.name, m.input);
    reply({ ok: true, output: {} });
    changed();
  } catch (e) {
    say(e.message);
    reply({ ok: false, error: { code: e.code ?? 'error', message: e.message } });
  }
});

$('theme').addEventListener('change', () => send({ type: 'theme', theme: $('theme').value, tokens: tokens() }));
$('tokens').addEventListener('change', () => send({ type: 'theme', theme: $('theme').value, tokens: tokens() }));
/* bridge v2 names the language only in init; the frame takes a second one */
$('locale').addEventListener('change', () => init(4));
$('width').addEventListener('change', () => { frame.style.width = $('width').value || '100%'; });
$('hide').addEventListener('change', () => send({ type: $('hide').checked ? 'hidden' : 'shown' }));
$('move').addEventListener('click', () => { state = step(state); changed(); say('A ticket moved'); });

/* only now: a frame loaded before the listener would post `ready` to nobody */
frame.src = '/frame/index.html';
