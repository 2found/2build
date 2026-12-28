# Next step
`/bbs:autopilot` with nothing after it, and no work in flight, does the
project's next step. Read it from disk, first match wins, and say in one line
what you are about to do before doing it.

| On disk | Next step |
|---|---|
| no `docs/REQUIREMENT.md` and no project | `new`, from the idea |
| a requirement without a `Prototype approved:` line, and no service | `new`, resumed at the prototype |
| approved prototype, no service, and `docs/REQUIREMENT.md` says `Market round: skipped` | `new`, resumed at the architecture |
| approved prototype, no service, no `docs/MARKET.md` | `market` |
| `docs/MARKET.md` with a round that has no decision | `market`, at the first step its table shows missing |
| the last decision is build, and no `docs/BACKLOG.md` | `new`, resumed at the first step its table shows missing |
| the last decision is stop | say so, and offer a new idea in a new folder |
| `docs/BACKLOG.md` with an unticked item | `builder` on the first unticked one, as its own ticket |
| every item ticked | nothing to build: name `/bbs:release`, and `market` for the next audience |

A project with none of these files is not on this path: [init](references/init.md)
step 3 decides.

- Text after the command wins over the table. Before a service exists, text
  that reports reactions goes to `market` § results, and text that asks for a
  change revises the requirement and the prototype.
- "Build it" from the owner is enough to skip `market`; record
  `Market round: skipped, <date>` in `docs/REQUIREMENT.md` and do not raise it
  again.
- An earlier backlog item's finished work still unsaved in the checkout → say so with
  the one-line request that saves it ("save this change") and go on only when
  the owner has answered. Autopilot still commits nothing itself.
