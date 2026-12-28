# Put the factory floor in another app

The factory UI is the dashboard's home page, built so another host can show it.
It draws what the host gives it and asks the host to do things. It reads no
files, opens no connection and stores nothing.

There is no published package. A host builds from a checkout, or compiles
[`web/src/factory/`](../web/src/factory) itself (it needs React 19). Its only
public names are in [`index.ts`](../web/src/factory/index.ts) and
[`contract.ts`](../web/src/factory/contract.ts).

## Mount it

```ts
import { mount } from './factory';

const ui = mount(element, host);
ui.update(snapshot);              // new facts
ui.set({ theme: 'dark' });        // anything in Host except the snapshot
ui.destroy();
```

Give the element a definite height. The first render is asynchronous. The UI
stops its timer and its motion while nobody can see it.

The floor's pictures are WebP files that its stylesheet names by relative path. A
host that compiles the source itself must emit them as files next to the CSS; in
Vite, set `build.assetsInlineLimit` to `0` if the page forbids `data:` images.
A worker's face is drawn from its `id`, so keep that id the same for a session.

| `Host` field | Meaning |
|---|---|
| `snapshot` | The facts to draw, a `FactorySnapshot` |
| `can` | Names of the actions this host offers |
| `theme` | `light` or `dark` |
| `locale` | `en` or `vi` |
| `tokens` | Optional CSS variables, to match the host's colours |
| `view`, `onView` | Optional: the open tab (`floor`, `list`, `teams`, `setup`) and a callback when the person changes it |
| `onAction(name, input)` | Runs an action. Resolve when done, or reject with `{ message }`, which is shown on the control |

## The snapshot

[`contract.ts`](../web/src/factory/contract.ts) is the full definition. In
short: `connection` (`live`, `lost`, `static` or `loading`), the `factory` (its
stages, gates, roles and check result), `tickets`, `workers` with their last
`activity`, `needs`, `flow`, `upkeep` and `teams`.

Send what you know. `flow` and `upkeep` may be `null`, and a worker's `activity`
may be `null`; the UI then says unknown. It never fills a gap with a guess.

When a stage has more than one gate, name the one a held ticket waits at in
`gate`; without it the ticket stands at the first.

Optional fields, each drawn only when sent:

| Field | On | Meaning |
|---|---|---|
| `group` | tickets, workers, needs | What it is of, a project's name. Send it when the floor holds more than one |
| `queued` | tickets | A `waiting` ticket that no agent has taken yet, and why (`''` when unknown) |
| `offers` | tickets | What the person can do with it now: `start` (no agent has it) or `take` (finished, for them to accept) |
| `places`, `place` | the snapshot | Projects a request can go to (`next`: the next item of that product's own list, offered in the empty box), and the one it goes to unless the person picks another |
| `title` | workers | The session's name. Without it: its ticket's title, else `group` and harness |
| `reachable` | workers | The host can show this session's terminal (`open_session`) |
| `worker` | needs | The session that asks, on a need of kind `ask`; its `ticket` may be absent |

Needs are drawn in the order sent; the dashboard sends gates, questions, finished
work, stuck, then the rest, newest first in each kind. A need whose `since` is more than 14
days old folds under "N older".

## Actions

A control is shown only when its action is in `can`.

| Action | Input | |
|---|---|---|
| `request` | `place`, `text`, `auto`, `shelf` | Take a request in the person's words. Shows the box above the floor. `auto`: build without asking first; `shelf`: only keep it. Resolve with `{ ticket, line, why? }`: `line` is `started`, `queued` or `''` (kept, and `why` when no agent could take it) |
| `add_place` | none | Add a project |
| `start` | `ticket`, `auto`, `now` | Have an agent start it. `now`: although it is queued. Offered on a ticket whose `offers` has `start` |
| `take` | `ticket`, `release` | The person accepts the finished work: commit it, and release it when asked. Offered on a ticket whose `offers` has `take` |
| `open_need` | `need`, `ticket`, `kind` | Show the thing that needs the person |
| `open_ticket` | `ticket` | Show the ticket |
| `open_session` | `worker` | Bring the session's terminal to the front. It answers an `ask` need |
| `create_ticket` | none | Start a new ticket |
| `pause`, `resume`, `cancel` | `ticket` | Control a ticket. `cancel` is confirmed first |
| `upkeep_set` | `on` | Turn weekly upkeep on or off |
| `upkeep_run` | none | Run a round now |
| `spawn_team` | none | Start a team |
| `retire_team` | `team` | Retire a team |
| `retry` | none | Read again after the connection was lost |
| `teams` | none | Not an action: it shows the Teams tab |

`open_session`, `open_need`, `open_ticket`, `create_ticket`, `spawn_team` and
`retire_team` are
expected to open the host's own page or dialog, so the UI reports no result for
them. The host checks every action again; `can` only hides controls.

## Versions

The snapshot carries `contract: 1`. A change that would break a host gets a new
number, and the UI shows "This factory needs a newer view" for a number it does
not know. An unknown activity kind is drawn as unknown.

## Theme and language

The UI reads these variables, and a host may set them through `tokens`:
`--surface-bg`, `--surface-card`, `--surface-2`, `--text-primary`,
`--text-secondary`, `--border-hairline`, `--accent`, `--accent-fg`,
`--focus-ring`, `--signal-you`, `--signal-you-wash`, `--signal-you-text`,
`--signal-stuck`, `--signal-stuck-wash`, `--signal-stuck-text` and `--ok-text`.
The scene colours (`--fx-*`, `--soot-*`) are its own and are ignored if a host sends them.
The values are in [DESIGN.md](../DESIGN.md#color).

## In a sandboxed frame

For a host that will not run the code in its own page:

```bash
cd web
npm run build:frame      # writes web/dist-frame/
npm run test:frame       # builds, then checks the bundle against the limits
npm run factory-host     # a stand-in host on http://127.0.0.1:3421/
```

The bundle is `index.html` and its assets, with classic scripts, nothing inline
and relative paths. It runs under `sandbox allow-scripts` with
`connect-src 'none'`; the stand-in's
[header](../web/factory-host/server.mjs) is the one it was tried with. Release
builds of `bbs` do not include this bundle.

### Messages

Every message is an object with `v: 2`. The frame accepts messages only from its
parent. Listen before you set the frame's address.

| Direction | Message | Meaning |
|---|---|---|
| frame → host | `{ type: 'ready', level: 4 }` | The frame is listening |
| host → frame | `{ type: 'init', theme, locale, tokens, visible }` | Mounts and reads. `locale` other than `en` means `vi`. A second `init` changes look and language |
| frame → host | `{ type: 'call', id, mode: 'view', name: 'factory', input: {} }` | Read. Answer with `output: { snapshot, can }` |
| frame → host | `{ type: 'call', id, mode: 'action', name, input, request_id }` | Run an action |
| host → frame | `{ type: 'result', id, ok, output }` or `{ …, ok: false, error: { code, message } }` | The answer to a `call` |
| host → frame | `{ type: 'changed' }` | Something changed; the frame reads again |
| host → frame | `{ type: 'theme', theme, tokens }` | New colours |
| host → frame | `{ type: 'shown' }`, `{ type: 'hidden' }` | A hidden frame draws nothing and reads when shown |

A call with no answer in 30 seconds fails. A failed read keeps the last floor,
marks the connection lost and offers Retry. The frame also reads again after a
successful action. It does not poll.

Host token names are mapped, and unknown names are dropped:

| Host sends | UI reads |
|---|---|
| `--background`, `--card`, `--surface-2` | `--surface-bg`, `--surface-card`, `--surface-2` |
| `--foreground`, `--muted-foreground` | `--text-primary`, `--text-secondary` |
| `--border`, `--ring` | `--border-hairline`, `--focus-ring` |
| `--primary`, `--primary-foreground` | `--accent`, `--accent-fg` |
| `--success` | `--ok-text` |
| `--error` | `--signal-stuck`, `--signal-stuck-text` |

## Limits and what is not proven

- The bundle test fails above 64 files, 180 KiB of gzipped script and style, or
  260 KiB of pictures. It also
  fails on `fetch`, `XMLHttpRequest`, `WebSocket`, `localStorage`, cookies or an
  outside address in the output.
- The frame has only run in headless Chrome and Playwright's WebKit with the
  stand-in host. It has not been tried in Safari itself, a WebKit app view,
  Firefox, a real host or a real phone.
- The stand-in host grants `pause`, `resume` and `open_need` only.
