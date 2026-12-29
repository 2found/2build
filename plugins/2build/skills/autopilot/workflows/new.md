---
workflow: new
version: 1
description: Turn an idea, or none yet, into an approved prototype and stop there so it can be shown to people; when the owner says build, turn it into a runnable repository — minimal architecture, services scaffolded from starters, local infrastructure, deploy and release documents, the 2factory harness and a feature backlog, ending with one skeleton commit. Creates no cloud resource and deploys nothing.
needs-state:
  requirement_md: optional
---
# new
Autopilot's project-start workflow. It runs when the checkout holds no
project ([init](references/init.md) step 3) or the invocation names it
(`/bbs:autopilot new "<idea>"`). The person at the keyboard may never have
used a terminal: every question and stop follows
[owner language](../../../shared/owner-language.md).

It runs in two halves, each its own ticket:
- **Prototype**: § idea and § prototype. It ends at the product checkpoint,
  with nothing installed and no code to maintain, so a person who has just
  started has something to click as soon as possible.
- **Build**: § architecture to § backlog. It starts when the owner chooses to
  build: at the checkpoint, after a [market round](market.md), or by asking.
  `--auto` runs both halves in one go.

Neither half needs a `plan.md` (init step 4 does not apply: the steps below
are the plan). After the questions that shape the idea, the human decides at
exactly two points: the product checkpoint, and before anything that costs
money or creates an account — which this workflow never does, so the second
belongs to `market` or the first `release`. Taste decisions are reported in
the handoff, never asked.

`architect`, `setup-project` and `harness-audit` are commands a human types;
they are not in the model's skill listing. Run each by reading its `SKILL.md`
by path in full and following it ([init](references/init.md) § Harness and terminal
portability, the full-file fallback): `../../architect/SKILL.md`,
`../../setup-project/SKILL.md`, `../../harness-audit/SKILL.md`. Like every
reference here, these resolve from the autopilot skill's directory, not from
this file's.

Checkpoint each step as it completes, under its heading's name:
`bbs autopilot checkpoint --ticket "$TICKET" --workflow new --step <step>
--status done_step`.

### resume and partial repos
Pick the step from disk, never from conversation memory: a step whose product
already exists and is still true is skipped, so a crashed run resumes and a
repo that already has a requirement, a prototype or a service only gets what
is missing. Never scaffold over an existing service directory.

| Product on disk | Step it satisfies |
|---|---|
| `docs/REQUIREMENT.md` with requirement IDs | idea |
| `prototype/` and a `Prototype approved: <date>` line in `docs/REQUIREMENT.md` | prototype |
| `docs/architecture.md` | architecture |
| a service directory with `.babysit/starter.lock.yaml` or its own manifest | scaffold, for that service |
| a start command in `AGENTS.md` and a deploy config | infrastructure |
| root `.babysit/qa.yaml` and an `AGENTS.md` project map | harness |
| `docs/BACKLOG.md` and the skeleton commit | backlog |

`--stop-after=requirement` stops after § idea; `--stop-after=plan` after
§ architecture, with the pointer lines of [init](references/init.md) § The design question.

## idea
> produces: docs/REQUIREMENT.md + ticket requirement.md
1. **An idea was given** → restate it in one sentence and go to 2.
   **None** → ask at most three questions about who the person is, what they
   do all day and what annoys them or people they know; then offer three
   product ideas, each with who it is for, the problem, the smallest version
   worth using and why this person can build and sell it. They pick or edit
   one. With no channel that can answer (`--auto`, an orchestrator) and no
   idea, stop with `NEEDS_CONTEXT`.
2. **Ask at most three questions**, one at a time with choices, and only the
   ones whose answer changes the screens: usually who it is for, the one thing
   they must be able to finish, and phone or desktop. An answer already in the
   idea is not asked for. Decide the rest yourself (what it will not do yet,
   sign-in, money, what it must remember) and record each as an open decision
   with its default ([finding-unknowns](../../../shared/finding-unknowns.md)):
   the owner corrects them faster on the prototype than in an interview. With
   no channel that can answer, ask nothing and record every field that way.
   A product the starters cannot carry (a native mobile or desktop app) is
   said here, with the web-first version offered as the default.
3. Write `docs/REQUIREMENT.md`: user, problem, platform, requirements with
   IDs (`R1`, `R2`, …) each with how to tell it works, the subset marked
   **first release**, out of scope, main screens, open decisions with their
   defaults. The ticket's `requirement.md`
   (`bbs ticket path requirement --write`; init seeds none when no idea was
   typed) names the idea, points at that file and carries this workflow's
   exit criteria (§ backlog step 3).

## prototype
> produces: prototype/ + design spec + design_approved
1. Run `design-ui` (SKILL.md § Subagent steps) for the first-release screens
   in `docs/REQUIREMENT.md`, into `prototype/`, with one empty or error
   state. It is plain files with relative links: it opens with no install and
   can be hosted as it is. A product with no screen (an API only) skips this
   step's design and keeps its checkpoint.
2. **Product checkpoint**, one question through the invocation's channel. Open
   the prototype for the person first (the system's open command on the file, so
   it still opens after this run ends); never hand them a path to find. Then the product
   in three lines (who, the problem, what the first release does), the
   defaults you chose for them, and "Is this the product you want?":
   - **Yes, show it to people first** (recommended): find out who wants it
     before paying for the build.
   - **Yes, build it now**: record `Market round: skipped, <date>` in
     `docs/REQUIREMENT.md` and go on to § architecture in this run.
   - **Change something** → revise the requirement and the prototype, ask
     again.
   Either yes → write `Prototype approved: <date>` into `docs/REQUIREMENT.md`
   (the next run is another ticket, so the ticket alone cannot carry it) and
   `bbs ticket set-pointer design_approved true`. Under `--auto` the prototype
   is judged in session (SKILL.md § Autonomous entry step 4) and the run goes
   on to § architecture.
3. **Show it first ends the run here**: `STATUS: DONE`,
   `VERDICT: PROTOTYPE_READY`, no commit, and no `review-pr` or `qa`, since
   there is no product code; `design-ui`'s own checks are the evidence. The
   next command is `/bbs:autopilot`, which runs the market round.

## architecture
> produces: docs/architecture.md
Run `architect new` on `docs/REQUIREMENT.md`. This is not a checkpoint: the
owner cannot review an architecture, so its owner summary goes into the final
handoff and only a decision that is the owner's (a paid third-party service
the first release cannot work without, where data must live) is raised, as
one question with a default. After a market round it also reads
`docs/MARKET.md`: the published pages move into the web service at the same
paths, and the old address redirects once the product has its own.

## scaffold
> produces: service directories with verified starter locks
1. For each service the architecture names, from the repo root:
   `bbs bootstrap <dir> --template <id> --json` (`web`, `api`; lowercase
   kebab-case; the directory must not exist). It installs and checks for
   several minutes with no output: say so before starting, and give the
   command that long. Bootstrap publishes the project
   only when the template's own checks pass; `"verified": false` is a
   failure to repair, and `--no-verify` is never used. A part outside the
   starters is generated with the generator the architecture named.
2. A runtime the template needs and the machine lacks (`node`, `pnpm`,
   `bun`) is installed with the machine's package manager or the runtime's
   official installer and named in the handoff. An install that fails or
   needs a password is `NEEDS_CONTEXT` with the one command to run.
3. Several services: wire them together — distinct local ports, the web
   app's API address pointing at the API's, each in that service's
   `.env.example`.
4. A starter's `.github/workflows/` runs only from the repository root: move
   each service's check there as `<service>-check.yml` with its
   `working-directory` and a path filter.
5. Carry the approved look into the web service's `DESIGN.md` and token
   file, and put the product's name on the starter's home page, so the first
   thing the owner opens is recognisably theirs. Screens are not ported
   here: `prototype/` stays as the reference and each screen is built by its
   backlog item. Pages from `marketing/site/` are carried over now, with their
   titles, descriptions and paths, because people and search engines may
   already have them.

## infrastructure
> produces: one local start command + deploy config with placeholders
1. **Local**: whatever the architecture needs to run on this machine (the
   store, seed data) behind one start command recorded in `AGENTS.md`.
   Secret values are generated into local files the root `.gitignore`
   covers and never printed; `.env.example` carries names only.
2. **Production is prepared, never provisioned.** Write the deploy config for
   the target the architecture chose (default: 2server on one small VM,
   following <https://2found.dev/docs/2server/index.md>), with host, domain
   and credentials as `TODO(2build): … — decided at first release`. No cloud
   account, VM, DNS record, purchase, remote repository or deploy happens in
   this workflow; the first `release` does that with the owner's yes.

## harness
> produces: verdict:setup-project + qa:checked
1. Run `setup-project`: root `AGENTS.md` project map, the system and
   release documents, and the root `.babysit/qa.yaml`, which is the one runs
   read: it covers every service, built from what each starter shipped. A
   harness that loads only `CLAUDE.md` gets a root one importing `AGENTS.md`.
2. Run `harness-audit` scoped to this repo, with fixes authorized: repair
   every finding it proves.
3. Gates, each recorded per [verification](references/verification.md):
   `review-pr --fix` on the files this workflow wrote by hand (wiring, CI,
   config, documents — not starter output, which its release verified),
   passed by path: the tree is untracked, so there is no diff to read. Then
   `qa` on the local stack: every service starts with the one command, the
   home page renders, the API answers its health check, and one not-found or
   error case behaves. Apply SKILL.md § Repair until the final change passes
   and require `bbs ticket readiness --action review --json` to report ready.

## backlog
> produces: docs/BACKLOG.md + skeleton commit + handoff
1. Write `docs/BACKLOG.md` and link it from `AGENTS.md`: every requirement,
   first release first, ordered so each item builds on the ones above and is
   one autopilot ticket. The first item is the smallest journey a user can
   finish end to end. Each item:
   ```markdown
   - [ ] **<what the user can do after it>** (R1, R3)
     Paste: `/bbs:autopilot "<one-line requirement> — R1, R3 in docs/REQUIREMENT.md, screens in prototype/<file>"`
   ```
   in the preamble's `SKILL_REF` form. An item waits for every item above
   it. When it does not need them, say so on a third line, so a factory can
   build it at the same time: `After: nothing`, or `After: <item>; <item>`
   with their bold titles. Two items that change the same screen or table
   are not independent.
2. **Skeleton commit**, the one commit autopilot ever makes (SKILL.md
   § Rules): only when this run started from a repository with no project
   code (its history holds nothing but autopilot's empty first commit), after readiness reports ready and `git status` shows no secret or
   ignored local file staged — `git add -A && git commit -m "chore: project
   skeleton"`. Never push, add a remote or tag. A repository that already
   held a project keeps the work uncommitted like any other ticket.
3. Exit criteria: the product checkpoint is approved; every service starts
   with the one command; both gates are recorded and readiness is ready;
   every requirement is in the backlog; each `TODO(2build):` left is listed.
4. Handoff, to [owner language](../../../shared/owner-language.md): what now
   exists and the one command and address that open it; the architect's
   owner summary (what it is made of, what it will cost per month once
   live, what was left out); decisions taken on the owner's behalf with
   their defaults; then `/bbs:autopilot` as the next command, naming the
   backlog item it will build.

**Stop conditions**

- `NEEDS_CONTEXT`: no idea and nobody to ask, a runtime install that needs
  the person, or a decision only the owner can make that has no safe default.
- `BLOCKED`: a starter that will not verify, a local stack that will not
  start, or a gate that fails after the repair loop.

**Final status**
```text
STATUS: DONE | DONE_WITH_CONCERNS | NEEDS_CONTEXT | BLOCKED
VERDICT: PROTOTYPE_READY | PROJECT_READY
SUMMARY: <services, local address, checks run, TODO(2build) count, backlog items>
CLEANUP: <owned processes stopped and verified; pre-existing/shared resources retained>
NEXT: /bbs:autopilot — <what it will do: the market round, or the first backlog item>
```
