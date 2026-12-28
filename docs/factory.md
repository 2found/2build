# Factory files, flow and upkeep

The dashboard draws your work as a factory: stages, the roles that work in them
and the gates where a person is asked. This page covers the files that describe
it, the flow figures and the weekly upkeep round.

## What the files change

**Factory files describe the work. They do not run it.** `bbs factory check`
and `show`, the dashboard and the stage recorded at each autopilot checkpoint
read them. Agents still follow their skills, so changing stages, roles or edges
changes the drawing and the check, not what an agent does.

**Gates are the exception: a gate you add makes agents ask you.** When the stage
in `after` is finished and `when` holds, [Autopilot](../.claude/skills/autopilot/SKILL.md)
and [Team](team.md) stop, show you `prompt` and wait, also in a run with
`--auto`. This is an instruction the agent follows
([factory gates](../.claude/skills/references/factory-gates.md)), not a lock in
the CLI. For example, to be asked before anything is pushed:

```yaml
    push-go:
      displayName: Push go
      after: qa
      when: the change is about to be pushed
      prompt: Push it?
```

Without such a gate agents may push. The two built-in gates, `design-go` and
`release-go`, follow Autopilot's design approval and Team's release modes;
removing them from the file does not remove those.

## The files

With no `.babysit/factory/` folder you get the built-in factory, which mirrors
Autopilot and Team. To change it, start from a copy of
[its files](../internal/factory/default):

```text
.babysit/factory/
  factory.yaml          schema and name
  roles/<id>.yaml       one file per role
  workflows/<id>.yaml   one workflow per file
```

The floor draws `workflows/default.yaml`, and a folder without it is a problem.
Every workflow file is checked. If `.babysit/` is ignored by git, `check` says
so: the files then stay on your machine.

`factory.yaml`:

```yaml
schema: 1
name: Shop          # optional; the project's name when absent
```

A role, `roles/build.yaml`. The file name is the role's id.

```yaml
name: Builder
does: Writes the change and its tests
edits: ["**"]       # paths it changes
never: [Reviews its own change]
```

`records` lists files a role only writes down results in, such as a changelog.
`reviews: true` marks a role that checks other people's edits:

```yaml
name: Reviewer
does: Reads the diff and fixes what it finds
edits: ["**"]
reviews: true
```

A workflow, `workflows/default.yaml`:

```yaml
blueprint:
  start: { to: build }
  stages:
    build:
      displayName: Build
      worker: build
      steps: ["*"]
      to: review
    review:
      displayName: Review
      worker: review
      steps: [review, "review-*"]
      to:
        - { stage: end, when: the findings are fixed }
        - { stage: build, when: a finding needs the builder }
  gates:
    release-go:
      displayName: Release go
      after: review
      approval: [release]
```

| Part | Keys |
|------|------|
| stage | `displayName`, `worker` (a role id), `steps`, `to`, `prompt` |
| gate | `displayName`, `after` (a stage), `when`, `prompt`, `approval` (approval request kinds) |
| `to`, `start.to` | a stage id, a list of ids, or `{ stage, when }`. `end` is the way out and cannot name a stage |

A text is a string, or `{ en: …, vi: … }` with `en` required. Keys that start
with `x-` are ignored. Any other unknown key is a problem. Each file holds one
YAML document with no duplicate keys.

### Where a ticket stands

`steps` ties saved progress to a stage. An autopilot checkpoint step or a Team
task kind is matched against every stage's `steps`, ignoring case: an exact
name wins, then the longest pattern with `*`, then the earlier stage. The
checkpoint records the stage it matched, and the dashboard shows the ticket
there. A gate shows as waiting when an approval of its own id or of one of its `approval` kinds
is open.

## Checking

```bash
bbs factory check          # or --dir <repo>, --json
bbs factory show           # the factory the dashboard draws
```

In a linked worktree that has no factory folder, both read the primary
checkout's, which is the one the dashboard draws.

`check` reads files only. It exits 0 when they are fine, 1 with one line per
problem, and 2 on a usage error. A problem names the file, line and stage:

```text
workflows/default.yaml:4 stage build: nobody but build sees the edit on the path build → end
```

| Code | Meaning |
|------|---------|
| `bad_yaml` | The file does not parse, or repeats a key |
| `unknown_field` | A key that is not listed above |
| `missing_stage` | `start`, `to` or `after` names no stage, or is missing |
| `missing_role` | A stage's `worker` has no role file |
| `missing_default` | The folder has no `workflows/default.yaml` |
| `unreachable` | Nothing leads to the stage |
| `no_way_out` | No path from the stage reaches `end` |
| `duplicate_step` | Two stages list the same step |
| `unreviewed_edit` | A role's edit can reach `end` without a different role with `reviews: true` |

A reviewer's own fixes are excused after it has reviewed the edit. `records`
never count as edits.

A broken file never stops the work. The dashboard keeps the last factory that
passed, or shows the built-in one, and lists the problems under Setup.

## Flow

```bash
bbs factory flow           # or --dir <repo>, --json
```

Three figures, the last 7 days against the 7 before. They come from git alone:
first-parent history of the first of `origin/HEAD`, `origin/main`,
`origin/master`, `main`, `master` or `HEAD` that exists. Nothing is fetched.
Commits whose subject starts with `chore(release)` are skipped.

| Figure | How it is counted |
|--------|-------------------|
| Shipped | Commits on that first-parent line, by commit time |
| Start to landed | Median time from a merged branch's oldest commit to its merge. Direct and squash commits have no start, so they are counted as `untimed` |
| Repairs | Share of commits typed `fix`, `hotfix`, `bugfix` or `revert`, or starting `Revert "`. A merge is typed by its branch's oldest commit. With no typed subject in a window the figure is empty |

With fewer than 5 changes in either window (5 timed ones for the time figure),
the figure is marked as too few to judge. A shallow clone that does not cover a
window gives no figure for it.

## Weekly upkeep

One round looks for one costly thing (a flaky or slow test, dead code, an
instruction that no longer holds), fixes it, proves it with the same command,
then reviews and tests it. Finding nothing is a normal end. It never picks
product behaviour, money, auth, migrations or dependencies.

By hand, in your agent:

```text
/bbs:autopilot upkeep
```

Every week, from a terminal:

```bash
bbs factory upkeep on [--agent claude|omp|codex]   # Mondays 09:00
bbs factory upkeep status
bbs factory upkeep run                             # one round now
bbs factory upkeep off
```

Upkeep is off until you turn it on, and each repository is turned on by itself.
The same switch is on the dashboard.

- **The agent works alone and is not asked for permission.** It runs with its
  permission prompts off: Claude Code with `--dangerously-skip-permissions`,
  OMP with `--auto-approve`, Codex with
  `--dangerously-bypass-approvals-and-sandbox`, which also turns off its
  sandbox. It can do anything your user account can. A worktree keeps the edits
  apart; it is not a sandbox.
- **Agents.** Claude Code, OMP and Codex. Grok stops on a trust prompt in a new
  worktree, and Cursor's unattended mode has not been verified, so both are
  refused. Without `--agent` you get the agent you ran the command from, else
  Claude Code.
- **Where the fix goes.** Each round opens a ticket and its own worktree, and
  leaves the change uncommitted there. No new round starts while that ticket is
  open. A round that changed nothing and is not blocked closes its ticket; its
  worktree stays until you remove it.
- **Sleep and powered off.** On macOS (launchd), a run missed while the machine
  slept starts when it wakes; one missed while it was powered off is skipped. On
  Linux (a systemd user timer), a missed run starts when your user session is
  back. There is no schedule on other systems.
- **Time limit.** A round is stopped after 3 hours. `off` stops a scheduled
  round that is running; its ticket and worktree stay for you.
- **Log.** `~/.babysit/watch/upkeep-<project>.log`, under `$BABYSIT_HOME` if you
  set it. `status` prints the path.
- **Going back to an older bbs.** Run `bbs factory upkeep off` in each project
  first. An older bbs does not know the command, so it cannot run the round or
  turn it off. `bbs setup --uninstall` leaves the schedule too; once `bbs` is
  gone its job does nothing.

## Compared with other factory formats

Two open projects shaped this one. Both are MIT licensed, and no code of either
is included.

- [Open Factory Spec](https://github.com/warpdotdev/open-factory-spec)
  (Copyright (c) 2026 Warp): the `blueprint`, `start`, `stages` and `to`
  vocabulary.
- [OpenFactory](https://github.com/AgentlyLabs/OpenFactory) (Copyright (c) 2026
  Agently): role facts (does, never, edits, reviews) and comparing this week's
  flow with last week's.

2factory is **not compatible** with either, and a file written for one will not
load in the other. Differences from Open Factory Spec 0.2.0:

| | Open Factory Spec 0.2.0 | 2factory |
|---|---|---|
| Purpose | Defines a factory that a runtime runs | Describes a factory to draw and check |
| Version key | `schemaVersion: "0.2.0"` | `schema: 1` |
| Root file | `factory.yaml` needs `name` and `repositories`, and holds the `blueprint` | `factory.yaml` needs `schema`; each workflow file holds a `blueprint` |
| Who works | Workers with prompts, led by a foreman | Roles: facts only, no prompts, no foreman |
| `blueprint.worker` | Required | Not a key |
| Stage fields | Includes inputs, outputs, params, staffing, `extends`, nested stages and more | `displayName`, `worker`, `steps`, `to`, `prompt`. `steps` is ours |
| `to` in a list | `{ stage, when }`, both required | A stage id, or `{ stage, when }` with `when` optional |
| `when` | Judged by a worker to pick the edge | A note on an edge. On a gate, the agent judges it |
| Reserved stage names | `start`, `end`, `foreman` | `end` |
| A stage nothing leads to | Allowed | A problem |
| Review rule | Not part of the format | An edit cannot reach `end` unreviewed |
| Gates | On a stage, with a required prompt and outputs that edges can read | On the blueprint, placed with `after`, matched to approval requests with `approval`, no outputs |
| Text | One language | A string, or `en` and `vi` |
| Runners, automations, webhooks, secrets, MCP servers, scorers and the rest | Yes | No |

OpenFactory runs its workflows, one fresh worker per step. 2factory does not run
workflows from these files.

## Not proven yet

- No scheduled round has run with a real agent. The command line, the job files
  and the log are covered by tests with a stand-in agent.
- The schedule has not been left to fire on a real launchd or systemd machine
  over weeks.
- The [frame for other hosts](factory-ui.md) has only run in headless Chrome
  with a stand-in host.
