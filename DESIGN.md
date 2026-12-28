---
schema: babysit-design/v1
project: 2factory (dashboard and factory UI)
product_type: developer tool / operations dashboard
ref: https://getdesign.md/what-is-design-md
tokens:
  colors:
    background: { day: "#eef2f1", night: "#0b161b" }
    card: { day: "#ffffff", night: "#13232a" }
    surface_2: { day: "#e4eae9", night: "#1b3038" }
    foreground: { day: "#14252b", night: "#e6efee" }
    muted_foreground: { day: "#51646b", night: "#9db1b5" }
    border: { day: "#cfd9da", night: "#27404a" }
    accent: { day: "#0f6b66", night: "#5ad6c6" }
    on_accent: { day: "#ffffff", night: "#06211e" }
    ink: { day: "#15272e", night: "#050d11" }
    signal_you: { fill: "#ffb21c", wash: { day: "#ffefcc", night: "#3a2c0d" }, text: { day: "#7a4c00", night: "#ffcb66" } }
    signal_stuck: { fill: "#d42f22", wash: { day: "#ffe4df", night: "#45190f" }, text: { day: "#a81c12", night: "#ff9c8f" } }
    ok_text: { day: "#0b6b3a", night: "#7be0a4" }
    ring: { day: "#0b5fff", night: "#8fb8ff" }
  scene:
    facade: { day: "#3d5a65", night: "#1c333c" }
    room_off: { day: "#a6bac0", night: "#426470" }
    room_dim: { day: "#d6c9a4", night: "#7a6a48" }
    room_lit: { day: "#ffeec6", night: "#f0c88c" }
    soot: { ink: "#191512", eye: "#fffaf0" }
  typography:
    body: { family: "Inter var, Inter, system-ui", subsets: [latin, vietnamese], var: "--font-body" }
    signage: { family: "DIN Alternate, Bahnschrift, Roboto Condensed, Inter", var: "--signage" }
    mono: { family: "Berkeley Mono, JetBrains Mono, ui-monospace", var: "--mono" }
    scale: [12, 13, 14, 16, 22]
  spacing:
    base: 4
    page: 24
    section: 16
    row: 12
    row_h_dense: 32
    row_h_roomy: 40
    content_max: 960
  layout: { radius: 7, radius_scale: [2, 7, 10, 9999] }
  motion:
    loop_s: { edit: 0.84, run: 1.9, test: 1.3, breathe: 3.4, blink: 5.6, beacon: 1.8 }
    package_ride_s: [0.7, 5.2]
    control_ms: 180
---

# DESIGN.md: 2factory

> **Read this before any UI change under `web/`.** Never hardcode a color,
> radius or duration: use the CSS variable. Dashboard tokens live in
> [`web/src/styles.css`](web/src/styles.css). The factory UI carries its own, the
> same names in [`factory.css`](web/src/factory/factory.css) and the scene
> colours (`--fx-*`, `--soot-*`) in [`scene.css`](web/src/factory/scene.css), so
> it can run inside another host. Components live in
> [`web/src/components/`](web/src/components/) and
> [`web/src/factory/`](web/src/factory/). Never rebuild a primitive listed in the
> inventory. Both themes are required.

## Product Context

2factory is where one person watches and runs a software factory: tickets,
agent sessions, approvals, plans and numbers read from `~/.babysit`. They glance
more than they read. Two questions decide every screen: *what needs me* and
*what changed*. It ships as a served dashboard and
a [frame for other hosts](docs/factory-ui.md). The seven jobs it serves are in
[docs/ux/flows.md](docs/ux/flows.md).

## Aesthetic Direction

**Direction: the cutaway.** The home page is a factory cut open from the side.
It is a lit miniature: rendered machines, soft shadows, warm lamps, and a crew of
small black balls of fur. Every drawn thing is a fact. Pages for
reading and deciding (tickets, plan, numbers, log) are plain: rows, rules, type.
They share the factory's ink, type and three signals, and carry no scenery.

**The one law: nothing moves, lights up or smokes unless real state says so.**
If a fact is unknown, draw unknown.

**Banned:**
- Motion or light without a fact behind it.
- Percent-complete bars for a worker.
- Scenery on work pages. Mascots that speak.
- Emoji as icons.
- Gradients as decoration on controls.
- Red or amber for anything but their meaning.
- A card grid as a home page.
- Command text, file contents or conversation text on the floor.
- A second primary button on one surface.
- Hardcoded colours, radii or durations.
- Placeholder-only form fields. Every input has a visible label.

## Typography

Inter for text. Signage (page titles, room plates, figures) is
`"DIN Alternate", Bahnschrift, "Roboto Condensed"`, falling back to Inter. No
font is shipped. Vietnamese uses Inter for signage too, because DIN Alternate
lacks its accents. Identifiers (ticket ids, branches, paths, skill names) are
monospace. Figures use tabular numbers.

Sizes: 12, 13, 14, 16, 22. Nothing under 12px. Sentence case, no uppercase
labels.

## Color

Petrol ink and steel are the building. Lamp light is the only warm fill and
means somebody is working. **Amber means you. Red means stuck.** Teal is
machinery and the one primary action. A status colour always comes with an icon
and a word.

| Token | Day | Night |
|---|---|---|
| `--surface-bg` / `--surface-card` / `--surface-2` | `#eef2f1` / `#ffffff` / `#e4eae9` | `#0b161b` / `#13232a` / `#1b3038` |
| `--text-primary` / `--text-secondary` | `#14252b` / `#51646b` | `#e6efee` / `#9db1b5` |
| `--border-hairline` | `#cfd9da` | `#27404a` |
| `--accent` / `--accent-fg` | `#0f6b66` / `#ffffff` | `#5ad6c6` / `#06211e` |
| ink (plates, `--fx-ink`) | `#15272e` | `#050d11` |
| `--signal-you` / `-wash` / `-text` | `#ffb21c` / `#ffefcc` / `#7a4c00` | `#ffb21c` / `#3a2c0d` / `#ffcb66` |
| `--signal-stuck` / `-wash` / `-text` | `#d42f22` / `#ffe4df` / `#a81c12` | `#d42f22` / `#45190f` / `#ff9c8f` |
| `--ok-text` | `#0b6b3a` | `#7be0a4` |
| `--focus-ring` | `#0b5fff` | `#8fb8ff` |
| scene: facade / room off / dim / lit | `#3d5a65` / `#a6bac0` / `#d6c9a4` / `#ffeec6` | `#1c333c` / `#426470` / `#7a6a48` / `#f0c88c` |

The machines are rendered once, evenly lit. The light of a room is a colour laid
over them (`.fx-tone`), so one picture serves day, night, lit, dim and off. A lit
room at night is sand, never orange: orange is too close to "you".

Scene colours (`--fx-*`, `--soot-*`) are used only inside the factory UI. In another host,
the surface, text, border, accent, focus and signal tokens come from the host.

Contrast is at least 4.5:1 for all text on its own surface, in both themes.

## Shape

Radius is 7px for controls, 10px for cards and 2px for rooms. Things in the
scene have no outline; they stand apart by light and a soft shadow. The cards
beside the building have a soft shadow too. Everywhere else a hairline
separates, and there is no soft shadow.

## The sign

The roof carries the wordmark ([BRANDING.md](BRANDING.md#the-logo)): lamplight
while a session is at work, plain paint when none is. The top bar shows the same
word in paper colour, never in amber.

## The worker

A worker is a Soot, the owner's ball of fur from 2agent, copied as it is in
[`soot-face.ts`](web/src/factory/soot-face.ts). What the floor adds is in
[`Worker.tsx`](web/src/factory/Worker.tsx).

- **One session, one face.** The face comes from the session's id, everywhere it
  is shown. In a list it is the head alone, on a plate the colour of its light.
- **The state is a pose, then a colour.** At work: open eyes. Quiet: closed eyes,
  still. Stuck: crossed eyes, sitting, holding the red sign. Unknown: a grey
  figure with a question mark for a face.
- **The kind of work is in its hands.** Pencil, terminal with a lever, flask,
  book, browser window; thinking has empty hands and three lights. Upkeep has a
  broom. A kind nobody drew has empty hands.
- **No hats, no uniforms, no names on it.** The room and the words say the role.
- **It must read on any wall.** The light behind it, the paler fur towards the
  lamp and a thin lit edge change with the room. Check it in a dark room.
- It stands right of its machine, with its package beside its legs. It never
  speaks.

## Spacing & Layout

4px base. `--pad-page: 24px` horizontal page padding, `--pad-section: 16px`,
`--pad-row: 12px` (applied as `px-3` inside grid cells). Dense list rows are
32px (`--row-h-dense`); roomy rows 40px. Prose column caps at
`--content-max: 960px`.

Lists are CSS-grid rows (`DenseRow`), not tables: one `grid-template-columns`
string per list, hairline `border-bottom` between rows, one 1px frame with
`--radius-md` around the whole list. The top bar holds the five
areas; under 720px they move to a bar at the bottom. Ticket detail is `1fr + 280px`, collapsing below 1024px.

## Motion

Work loops (hand, blink, breath) run only for a worker that reports work, with `transform` and
`opacity` only. A package ride takes 0.7 to 5.2 s by distance and plays once per
stage change. The beacon pulses every 1.8 s. Control feedback takes 180ms or
less. Under reduced motion, nothing moves. Nothing moves when the connection is
lost or the host shows a saved snapshot.

## Components Inventory

Import dashboard components from `web/src/components/<Name>`.

**Layout & chrome**
- ⭐ `Layout`: app shell with the five areas (Factory, Tickets, Plan, Numbers,
  Log), keyboard scope, palette, language and theme.
- `Segmented`: switches the sub-views of one area, kept in `?tab=`.
- ⭐ `TopBar` — sticky 44px page header: title/breadcrumb, count, `actions` slot.
- `SectionHeader` — group header, optional count badge,
  collapsible body, right-aligned `action` slot.
- `ProjectSwitcher`, `CommandPalette`, `ShortcutsHelp`, `ThemeToggle`, `Kbd`.

**Factory UI** (`web/src/factory/`, mounted with `mount(el, host)`)
- ⭐ `FactoryApp`: the whole page. Tabs: Floor, List, Teams, Setup.
- `Floor`, `Room`, `Gate`, `Packages`, `Base`, `Bars`: the drawn building.
- ⭐ `Worker`, `WorkerFace`: a session, whole or as a head. See [The worker](#the-worker).
- `machines`, `art` (`Sprite`, `PackageBox`, `Rack`): the pictures.
  `art.Icon` for icons inside the unit.
- `sprites/`: made from the Blender scripts in [`web/art/`](web/art/README.md).
  Never edit them by hand. A stage nobody drew gets the generic machine.
- ⭐ `RequestBar`: the one box that takes a request.
- `Needs`: what needs you. `Crew`: who is on shift. `SidePanel`: one room or one
  ticket.
- `ListView`, `Teams`, `Setup`: the other three tabs.

**Dialogs and notices**
- ⭐ `Modal`: every dialog. `Field`: a labelled input.
- `Welcome`: the first run (Orca, an agent, a project) and `AddProjectModal`.
- `LineCallout`: a ticket waiting to start, in line, or finished.
- `TeamModals`: start and retire a team. `Unreadable`: what the server
  could not read. `Journal`: a team's log.

**Data display**
- ⭐ `DenseRow` — the list-row primitive (grid, 32px, hover, focus ring).
  `header` renders the column-head variant. Every list uses this.
- ⭐ `Tag` — text-only label, 12px. `status="…"` derives tone from
  the bucket; `tone="ok|warn|err|muted|info|accent"` otherwise. No background.
- ⭐ `StatusArc` — 14px SVG, one shape per status bucket, colored by
  `currentColor` from `--status-<bucket>-text`.
- `PriorityDot` — 3-level priority glyph. `BarChart` — inline bars.
- ⭐ `Markdown` — renders artifact markdown into `.md` prose styles.

**Interaction & feedback**
- ⭐ `Button` — `variant="primary|secondary|ghost"`, `size="sm|md"` (24/28px).
  One `primary` per surface, at most.
- ⭐ `EmptyState` — title + body + optional icon and action, for zero-rows.
- ⭐ `ErrorBox` — failure panel with title + body.
- `FiltersPopover` — faceted filter chips over a list.

## Reuse Policy

1. **Reuse before building.** If a component above does the job, use it. A new
   component is a decision to be justified in a design spec, not an accident.
2. **On an existing page, the page wins.** Sibling sections outrank this global
   inventory: match the host page's actual wrappers, headings, and spacing.
   Diverging from local patterns is a `NEW:` flag needing a stated reason.
3. **Tokens, not literals.** No hex, no px radii, no ms durations in component
   code. If a needed value has no token, add the token to `styles.css` first.
4. **Both themes or it isn't done.** Style against semantic variables so
   `data-theme="dark"` is automatic; check any new surface in both.
5. **Icons are `lucide-react`** in the dashboard, 12–16px, `strokeWidth` 1.75,
   `aria-hidden` when decorative. The factory UI draws its own. Never emoji.
6. **Identifiers are monospace.** Ticket ids, branches, paths, refs, skill names.
7. **Every interactive element is keyboard-reachable** with a visible
   `--focus-ring` and a real accessible name.
8. **Destructive or state-changing actions state their reversibility** in the
   UI, not just in a tooltip.

## Decisions Log

| Date | Decision | Rationale |
|---|---|---|
| 2026-08-02 | Authored this file by deriving it from the shipping system (`web/src/styles.css` token cascade + `web/src/components/` inventory), not by drafting a new direction. | The dashboard already had a coherent Linear-DNA design system with no DESIGN.md, so `bbs design tokens` returned nothing for its own web app. Codifying what ships — no rebrand, no new tokens. |
| 2026-08-02 | Control state (pause/cancel/assignment) is specified as a separate visual axis from the lifecycle status ladder. | Lifecycle status is a derived rung (`reconcile`); control state is a human override. Rendering both through `StatusArc` would conflate a derived signal with an explicit one. See `tickets/bs-bfq34gq0/design.md`. |
| 2026-12-28 | The product is renamed 2factory. Product context, direction, type, color, shape and motion are replaced by the cutaway factory; spacing and reuse stay. | The home page had to show what needs you and what is running at a glance, and a scene where every drawn thing is a saved fact does that. See `tickets/bs-31yhag01/design.md`. |
| 2026-12-29 | The drawn scene becomes a rendered miniature, and the robots become Soots. Outlines and hard shadows leave the floor page. | The owner wanted the floor to impress at first sight and to carry a character of their own. See `tickets/bs-lsovthbf/`. |
