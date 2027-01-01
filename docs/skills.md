# Commands

Say what you want and pick the line that matches. You only need the first table; the agent runs the rest by itself.

Typed as `/bbs:<name>` in Claude Code and Grok, `$bbs:<name>` in Codex and `/<name>` in OMP.

## Commands you type

### Build something

| You want to | Type | You get |
|-------------|------|---------|
| Add a feature or fix a bug | `/bbs:autopilot "<what you want>"` | A plan or prototype to approve, then a tested change in your project, not yet committed |
| Turn an idea into something you can click | `/bbs:autopilot "<idea>"` in an empty folder | A prototype, after three questions at most. No idea? Leave it out and it offers three |
| Do whatever comes next | `/bbs:autopilot` | The project's next step, worked out from its files ([order](../.claude/skills/autopilot/references/next-step.md)) |
| Try a screen before building it | `/bbs:design-ui "<screens>"` | A prototype you can click and approve |
| Hand over a whole project | `/bbs:team "<project>"` | A finished product to review, released when you say so ([how it works](team.md)) |

### Show it to people

| You want to | Type | You get |
|-------------|------|---------|
| Test the idea before building it | `/bbs:autopilot market` | A page with the prototype on it, two posts and a ready video command. It goes online only when you say yes; you do the posting |
| Decide from the reactions | `/bbs:autopilot market "<numbers and comments>"` | One recommendation: build, change or stop |
| Make a short video | `/bbs:marketing-video "<goal>"` | Video files for TikTok, YouTube, Reels, X or LinkedIn. You read the script first and post them yourself |
| Find something worth selling | `/bbs:niche-audit find` or `audit <niche>` | A GO, WATCH or DROP answer with sources, and the cheapest test to run first |

### Make it better and put it online

| You want to | Type | You get |
|-------------|------|---------|
| Know why it is slow | `/bbs:perf-audit "<feature>"`, or nothing after it for the whole system | What people feel, why, and fixes from the cheapest up ([guide](performance-and-architecture.md)) |
| Find broken or confusing screens | `/bbs:ui-audit` | A ranked list of what to fix in the running app |
| Plan for growth | `/bbs:architect` | How the system is built today, and what to change next and when |
| Put it online | `/bbs:release` | A checked release, watched after it goes live |
| Fix one costly thing: a slow or flaky test, dead code, a stale instruction | `/bbs:autopilot upkeep`, or weekly with `bbs factory upkeep on` | One fix, proven with the same command, not yet committed ([upkeep](factory.md#weekly-upkeep)) |
| Set up 2factory in a project you already have | `/bbs:setup-project`, then `/bbs:harness-audit` | The project's settings and docs, checked against the code |

For Vietnamese text, `/bbs:humanizer-vi` removes the machine-translated feel. The agent also uses it on its own when it writes Vietnamese. It is the Vietnamese edition of [blader/humanizer](https://github.com/blader/humanizer).

## From a list of problems to a release

An audit gives you a list. These steps turn it into fixes. Each one leaves files the next one reads, so you can stop and come back in a new session.

| Step | Command | Leaves |
|------|---------|--------|
| Find work | `/bbs:ui-audit`, `/bbs:perf-audit`, `/bbs:harness-audit`, `/bbs:architect`, `/bbs:telemetry-review` | A ranked report and, for three fixes or more, `tickets.yaml` ([format](../.claude/skills/references/findings-to-tickets.md)) |
| File it | `bbs ticket import tickets.yaml` (the audit runs it) | Tickets with acceptance criteria; importing again adds nothing |
| Fix one | `/bbs:autopilot <id>` | A reviewed, tested change, not yet committed |
| Fix many | `/bbs:team "backlog: <id> <id> …"` | You approve the list once; the team works on the tickets side by side and commits once per phase |
| Release | your go when Team hands over, or `/bbs:release` | The release, and a check after it is live |

Use Team for parallel work. Several Autopilot sessions in one folder get in each other's way; if you do want that, give each its own copy with `bbs ticket ensure --ticket <id> --mode=worktree`.

## Steps the agent runs for you

Autopilot and Team call these by themselves. Type one only when you want that single step.

| You want only | Type |
|---------------|------|
| A plan, no code | `/bbs:plan-draft` |
| The code for a small, clear change | `/bbs:implement` |
| The cause of a bug | `/bbs:investigate` |
| A code review | `/bbs:review-pr` |
| A quick look in the browser | `/bbs:browser-use` |
| A full test in the browser, with fixes | `/bbs:qa` |
| Missing tests, weak tests or slow tests | `/bbs:test create`, `audit` or `optimize` |
| A new measurement after a performance fix | `/bbs:perf-audit verify <report>` |

## Now and then

The agent never starts these by itself, so type the command.

| You want to | Type |
|-------------|------|
| Open a pull request after you have looked at the change | `/bbs:create-pr` |
| Get a stuck run moving | `/bbs:triage` |
| See where your tokens go | `/bbs:token-audit` |
| Learn from 2factory's own run history | `/bbs:telemetry-review` |
| Decide whether to use someone else's code | `/bbs:recon` |
| Write docs or a page built around one prompt | `/bbs:agent-first-docs` |
| Draw an image or cut one out on your computer | `/bbs:image-gen` |

## Notes for advanced use

- **Workflows.** Autopilot has four: `builder` for one ticket, `new` for a folder with no project, `market`, and `upkeep`. It picks one for you; `upkeep` runs when you name it or on the schedule. A project can add its own in `.claude/workflows/`.
- **Release options.** `--dry-run` shows the plan and changes nothing. `--prepare` stops before anything leaves your computer. `--local` runs checks and builds on your computer when CI quota is used up. `--resume <tag>` continues a release that stopped halfway. A project that works on `develop` and runs `main` is released through a pull request between them; say the branches with `--from`, `--to` and `--staging`, or write them in the release file. `--hotfix` ships only a fix, cut from the production branch. The project's `RELEASE.md` or `.babysit/release.md` says how it is released. Finishing a ticket never gives permission to release it.
- **Judgment steps.** `semantic-decision` records bounded judgments inside the workflows and is not in the `/` menu.
- **Simplifying and security.** Claude Code's own `/simplify` and `/security-review` cover these.
- **Renamed.** `release-prd` is now `release`, `analytics-review` is `telemetry-review`, `browse` is `browser-use` and `foreman` is `team`. The old commands still work. The Soot plugin keeps the name `browse`, because Soot has its own `browser-use`.
- **Removed.** `conversion-fix`, `copy-rewrite`, `growth-experiment`, `office-hours`, `reason`, `social-content`, `prototype`, `sweep`, `maintain` and `fix-pr`: ask the agent directly. `product-marketing-page` is part of `agent-first-docs`.
- **What earns a skill.** A skill exists when it owns a 2factory contract, an evidence format or a workflow boundary. Ordinary reasoning, brainstorming and writing are direct requests to the agent.
