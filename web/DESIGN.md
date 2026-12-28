# DESIGN.md: 2factory

Spec for `web/`. Tokens are defined once, in `src/styles.css`.

## Product

2factory is where one person watches and runs a software factory. They glance
more than they read. Two questions decide every screen: *what needs me* and
*what changed*.

## Direction: the cutaway

The home page is a factory cut open from the side. It is a lit
miniature with a crew of black balls of fur. Every drawn thing is a fact. Pages for reading and deciding
(tickets, plan, numbers, log) are plain: rows, rules, type. They share the
factory's ink, type and three signals, and carry no scenery.

**The one law: nothing moves, lights up or smokes unless real state says so.**
If a fact is unknown, draw unknown.

## Color

Petrol ink and steel are the building. Lamp light is the only warm fill and
means somebody is working. Amber means you. Red means stuck. Teal is machinery
and the one primary action. Status colour always comes with an icon or a word.

| Token | Day | Night |
|-------|-----|-------|
| `--surface-bg` | `#eef2f1` | `#0b161b` |
| `--surface-card` | `#ffffff` | `#13232a` |
| `--surface-2` | `#e4eae9` | `#1b3038` |
| `--text-primary` | `#14252b` | `#e6efee` |
| `--text-secondary`, `--text-muted` | `#51646b` | `#9db1b5` |
| `--border-hairline` | `#cfd9da` | `#27404a` |
| `--accent` / `--accent-fg` | `#0f6b66` / `#ffffff` | `#5ad6c6` / `#06211e` |
| `--ink` (top bar, plates) | `#15272e` | `#050d11` |
| `--signal-you` / `-wash` / `-text` | `#ffb21c` / `#ffefcc` / `#7a4c00` | `#ffb21c` / `#3a2c0d` / `#ffcb66` |
| `--signal-stuck` / `-wash` / `-text` | `#d42f22` / `#ffe4df` / `#a81c12` | `#d42f22` / `#45190f` / `#ff9c8f` |
| `--ok-text` | `#0b6b3a` | `#7be0a4` |
| `--focus-ring` | `#0b5fff` | `#8fb8ff` |

Ticket status tags read these: in progress and in review are teal, blocked is
red, done is green, the rest are steel. The scene colours (`--fx-*`,
`--soot-*`) exist only inside `src/factory/`.

## Type

Inter for text. Signage (page titles, section heads, room plates, figures) is
`--font-sign`: `"DIN Alternate", Bahnschrift, "Roboto Condensed"`, falling back
to Inter; no font is shipped. Vietnamese uses Inter for signage too.
Identifiers are monospace. Scale 12, 13, 14, 16, 22. Nothing under 12 px.
Sentence case, no uppercase labels.

## Shape

Radius 7 for controls (`--radius-md`), 10
for cards and popovers (`--radius-lg`), 2 for rooms. One hard 4 px shadow under
what stands in front (`--shadow-popover`, `--shadow-modal`). Soft shadows belong
to the floor page only. The worker and the scene are in
[../DESIGN.md](../DESIGN.md#the-worker).

## Spacing

```css
--pad-page: 24px;
--pad-section: 16px;
--pad-row: 12px;          /* horizontal padding inside dense rows */
--row-h-dense: 32px;      /* tickets, decisions, skill events */
--row-h-roomy: 40px;      /* settings rows, top-level lists */
```

A work page is `.pg`: at most 1120 px wide, 24 px at the sides, 16 px under
720 px. A wide table scrolls inside its own frame; the page never scrolls
sideways.

## Motion

Work loops run only in lit rooms, transform and opacity only, and stop when the
data is old. Control feedback takes 180 ms or less. Panels appear at once.
Under reduced motion, nothing moves.

## Banned

Motion or light without a fact behind it. Percent-complete bars for a worker.
Scenery on work pages. Mascots that speak. Emoji as icons. Gradients used as
decoration on controls. Red or amber for anything but their meaning. A card
grid as a home page. Command text, file contents or conversation text on the
floor. A second primary button on one surface.

## Layout

A 52 px top bar in `--ink`: the mark, the project switcher, five areas, then
search, shortcuts, language and theme. Under 720 px the bar is 48 px and the
five areas move to a bar at the foot. Under 900 px the language choice is only
in the shortcuts dialog.

| Area | Sub-views, in `?tab=` |
|------|-----------------------|
| Factory `#/` | Floor, List, Teams, Setup |
| Tickets `#/tickets` | |
| Plan `#/plan` | List, Board, Milestones |
| Numbers `#/numbers` | Flow, Company, Skills |
| Log `#/log` | All, Tickets, Decisions, Skills, Journal |

The Factory badge and the browser tab title carry the number of things that
need the person in the selected scope. Every address an older dashboard wrote
still lands on the view that took it over (`src/lib/routes.ts`). Links keep the
selected project and `?lang`.

The factory floor speaks English and Vietnamese; the shell is English. The
chosen language is remembered, and `?lang=` overrides it.

One bar under the top bar says that the data is lost, read-only or written by
an older version. The floor says lost and snapshot in its own bar. Controls
that cannot run are disabled with the reason, or absent on the floor.

## Components

Reuse before adding.

| Component | Owns |
|-----------|------|
| `components/Layout.tsx` | top bar, bottom bar, badge, title |
| `components/Segmented.tsx` | one row of choices with one on: an area's sub-views and settings; `Area` gives a page its area title and sub-views |
| `components/TopBar.tsx` | a page's head: title, count, actions, sub-views |
| `factory/` (`mount`) | the floor, list, teams and setup of the factory; embeddable, imports nothing from the dashboard |
| `components/TeamRecords.tsx` | each team's owner, folder, heartbeat and tickets, under the Teams tab |
| `DenseRow`, `SectionHeader`, `Button`, `Tag`, `EmptyState`, `ErrorBox`, `Modal`, `Field`, `FiltersPopover`, `Kbd` | the plain pages |

Icons are lucide-react, named imports only.

## Accessibility bar

axe reports 0 violations on every view in both themes. Text contrast is at
least 4.5 where the background is solid; text over the drawing is checked by
eye. Focus is always visible. Nothing is said by colour alone.

## Decisions log

| Date       | Decision | Rationale |
|------------|----------|-----------|
| 2026-04-26 | Initial design system | Created via /bbs:design-consultation; bs-rlenq5ev follow-up |
| 2026-04-26 | Light-mode sidebar parity | Always-dark sidebar in light mode is the single biggest "not Linear" tell |
| 2026-04-26 | Add 44px TopBar across all views | Without it, every page reads as a static doc, not a workspace |
| 2026-04-26 | Replace rounded-full filter chips with 4px squircles | Pill = social; squircle = productivity |
| 2026-04-26 | Adopt lucide-react for iconography | ~30kb tree-shaken; nav without icons is text-heavy |
| 2026-04-26 | Drop card wrappers on Analytics charts | Cards add nothing when there's already a hairline + label |
| 2026-12-28 | Rename to 2factory; the cutaway replaces the Linear-tier direction | The page is for glancing: what needs me, what changed (bs-31yhag01) |
| 2026-12-28 | Top bar with five areas replaces the sidebar; sub-views in `?tab=` | The floor needs the width, and ten entries were too many to scan |
| 2026-12-28 | Add `FactoryUI` (`src/factory/`) and `Segmented` | One embeddable floor; one control for every sub-view |
| 2026-12-29 | The floor is rendered (`art/`, `src/factory/sprites/`) and its workers are Soots | A miniature with the owner's own character; one evenly lit picture serves every light (bs-lsovthbf) |
