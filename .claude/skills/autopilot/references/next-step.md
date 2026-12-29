# Next step
`/bbs:autopilot` with nothing after it, and no work in flight, does the
project's next step. `bbs next` works it out from the files on disk; say in one
line what you are about to do before doing it.

| `bbs next` says | Do |
|---|---|
| `prototype`, `setup` | `new`, resumed at the first step its table shows missing |
| `market` | `market`, the same way |
| `build` | `builder` on its `input`, as its own ticket |
| `release` | nothing to build: name `/bbs:release` |
| `listen` | nothing to build: ask what users said, and name `market` for the next audience |
| `stopped` | say so, and offer a new idea in a new folder |
| `unplanned` | not on this path: [init](init.md) step 3 decides |

It reads `Prototype approved:` and `Market round: skipped` in
`docs/REQUIREMENT.md`, the `## Round <n>` headings and `Decision:` lines of
`docs/MARKET.md`, the ticks, `Paste:` and `After:` lines of `docs/BACKLOG.md` (an item
without one waits for a person) and the last version tag. Keep those lines as
written.

- Text after the command wins over it. Before a service exists, text
  that reports reactions goes to `market` § results, and text that asks for a
  change revises the requirement and the prototype.
- "Build it" from the owner is enough to skip `market`; record
  `Market round: skipped, <date>` in `docs/REQUIREMENT.md` and do not raise it
  again.
- An earlier backlog item's finished work still unsaved in the checkout → say so with
  the one-line request that saves it ("save this change") and go on only when
  the owner has answered. Autopilot still commits nothing itself.
