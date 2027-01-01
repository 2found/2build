<h1><picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/2factory-wordmark-dark.svg">
  <img src="assets/2factory-wordmark.svg" alt="2factory" width="272" height="60">
</picture></h1>

English | [Tiếng Việt](README.vi.md) | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md)

![The 2factory floor with made-up tickets: each stage is a room, each running session a ball of fur at work, and a list shows what needs you.](docs/assets/2factory-floor.png)

**Your coding agent can write the code. 2factory has it finish the job.**

Say what you want in one sentence and check the prototype. Your agent writes the code, reviews it, fixes what it finds and tests the result. You get back something you can try, with a record of what was checked.

**[Start with one prompt](#install) · [Docs](https://2found.dev/docs/2build/) · [Blog](https://2found.dev/blog/)**

Open source (MIT). Works with **Claude Code, Codex, Antigravity, OMP, Grok** and any coding agent that supports Claude Code skills.

## What changes for you

| Today | With 2factory |
|-------|-------------|
| You keep reminding the agent to test, review and fix. | It goes through those steps on its own. |
| You find out it misunderstood after the code is written. | You click a prototype and correct it first. |
| "Done" means the agent says so. | Done comes with the checks that ran. If one could not run, you are told which and why. |
| A restart loses the thread. | The plan and progress are saved. It picks up where it stopped. |

<a id="install"></a>
<a id="install-with-one-prompt"></a>

## Start with one prompt

Paste this into your coding agent:

```text
Install 2factory for the coding agent I am using, following
https://raw.githubusercontent.com/2found/2build/main/docs/install.md.
Check that both the bbs command and the skills work. If something is missing,
tell me what it is instead of saying it worked. Then tell me whether to restart
and exactly what to type for my first task.
```

You keep the agent and the plan you already have; 2factory needs no account of its own. Your agent's normal usage charges still apply.

<details>
<summary>Prefer to run the commands yourself?</summary>

On macOS or Linux with Homebrew:

```bash
brew tap 2found/2build https://github.com/2found/2build
brew install 2found/2build/bbs
bbs install
```

Restart your agent afterwards. [Grok and other agents](docs/install.md#grok-and-other-compatible-agents), [no Homebrew](docs/install.md#release-archives-macos-or-linux) and Windows (through WSL) are in the [install guide](docs/install.md).

</details>

<a id="autopilot-one-ticket"></a>
<a id="try-your-first-ticket"></a>

## Your first task

Open your project in the agent and type what you want, in your own words:

```text
/bbs:autopilot "Let customers save a search and run it again later"
```

1. **You see it first.** The agent shows its plan and, for anything with a screen, a prototype you can click. For a small screen the aim is about five minutes; it depends on the task and the model.
2. **You say yes, or what to change.** Nothing is built until you approve.
3. **It does the rest.** It writes the code, reviews it, fixes it and tests it.
4. **You try the result.** The change is in your project, not yet committed, so you decide whether to keep it. Nothing is pushed or put online.

Pick something small for the first run, in a project that has tests or another way to check the result.

**Rather work in the browser?** Run `bbs dashboard`. With the [Orca](https://www.onorca.dev) app it walks you through adding a project, then gives you one box to say what you want. An agent starts on it in Orca. When it has a question or is finished, that appears under "Needs you", with a button that takes you there.

<details>
<summary>In Codex, OMP and other agents</summary>

| Agent | Type |
|-------|------|
| Claude Code, Grok | `/bbs:autopilot "…"` |
| Codex | `$bbs:autopilot "…"` |
| OMP | `/autopilot "…"` |
| Antigravity and others | Ask it to use the installed `autopilot` skill for your task |

Useful options: `--stop-after=plan` stops once the plan is ready. `--auto` asks nothing: the agent approves its own plan and works until the task is done or blocked. After a restart, give it the ticket ID from its last message to continue.

</details>

## See what the factory is doing

```bash
bbs dashboard
```

The first page is a factory floor. Each stage of the workflow is a room, each running agent session a ball of fur at work, each ticket a package. What needs you comes first, and the box above takes your next request. When the project's folder is busy the request waits its turn and says why. Nothing moves unless the saved state says so, and what `bbs` does not know is shown as unknown.

- **Your own stages.** Describe roles, stages and the places where a person is asked in `.babysit/factory/`, then run `bbs factory check`. These files change what the floor draws. They do not change what the agent does.
- **Flow.** `bbs factory flow` compares the last 7 days with the 7 before: changes landed on the base branch, time from first commit to landed, and share of repairs.
- **Upkeep.** `bbs factory upkeep on` has an agent fix one costly thing every week. It is off until you turn it on. The agent works on its own without asking for permission, and leaves the fix uncommitted for you to read.

[Factory files, flow and upkeep](docs/factory.md)

<a id="start-a-new-project"></a>

## Only have an idea?

Open an empty folder and type the idea. Leave it out and the agent asks about you, then offers three.

```text
/bbs:autopilot "A booking page for my yoga studio"
```

You answer three questions at most and get a prototype you can click. After that, `/bbs:autopilot` with nothing after it always does the next step:

1. **Show it to people.** The agent makes a page with the prototype on it, two posts and a ready command for a short video. The page goes online only when you say yes, and you do the posting.
2. **Learn from them.** Bring back the numbers and comments. The agent compares them with the target set before you posted and recommends build, change or stop.
3. **Build it.** The agent sets up the real product from tested [starters](docs/starters.md), then adds one feature each time you run it.
4. **Go live.** `/bbs:release` puts it online. It tells you what it will create and what that costs first.

In a hurry? Choose to build right after the prototype.

## What do you need today?

| You want to | Type |
|-------------|------|
| Add a feature or fix a bug | `/bbs:autopilot "<what you want>"` |
| Try out a screen before building it | `/bbs:design-ui "<the screen>"` |
| Find out why the app is slow | `/bbs:perf-audit` |
| Fix one costly thing in the code | `/bbs:autopilot upkeep` |
| Put it online | `/bbs:release` |
| Make a short marketing video | `/bbs:marketing-video "<the goal>"` |
| Hand over a whole project | `/bbs:team "<the project>"` |

[All commands](docs/skills.md)

One real case: 2novel, one of our own products, froze for about four minutes after one large cancellation. `/bbs:perf-audit` traced it to the refund code; the app itself was using about 1% of one CPU core. The fix brought the freeze down to about 15 seconds without a bigger server, and the re-check found the next cause. [Read the case](docs/performance-and-architecture.md#a-real-case).

<a id="configure-foreman"></a>
<a id="foreman-multi-ticket-projects"></a>
<a id="team"></a>

## Hand over a whole project

`/bbs:team` works like a product team you hire. You meet it twice:

1. **At the start** you confirm what it will build and approve the design, with a prototype of the whole product.
2. **At the end** you try the finished product and say release, or say what to change.

In between it designs, builds, reviews and tests in phases, and almost never needs you. It costs more than Autopilot and needs [Orca](https://www.onorca.dev), so start with Autopilot and move up when you want to step away from a large project. [How Team works](docs/team.md)

## Good to know

- **You stay in charge.** Autopilot does not commit your features, push or deploy. The one commit it makes is the first skeleton of a brand-new project.
- **Every agent follows your git rules.** Say once in `RELEASE.md` how work gets in and when you release. Anyone who clones the repository with 2factory installed, and a [Soot](https://trysoot.com) factory, then works the same way. `bbs delivery init` writes it. [What you can set](.claude/skills/references/delivery-settings.md)
- **It tells you when it is stuck.** A missing password, browser or test is reported as a blocker, not counted as done.
- **Your usage data stays with you.** 2factory records its runs on your computer only, under `~/.babysit/`. Your code goes to the model provider your agent already uses.
- **For a quick question or a one-line edit,** just ask your agent. You do not need 2factory for that.

## More from 2found

| Next | Tool |
|------|------|
| Put your app on a server you own | [**2server**](https://github.com/2found/2server) |
| Give the daily work to a small team of agents | [**Soot**](https://trysoot.com) |
| Help customers find your product | [**2market**](https://2found.dev/#2market), in development |

## Documentation

[Install and fix problems](docs/install.md) · [All commands](docs/skills.md) · [Follow progress](docs/companion-cli.md) · [Team](docs/team.md) · [Speed and architecture](docs/performance-and-architecture.md) · [Settings](docs/operations.md) · [Everything on 2found.dev](https://2found.dev/docs/2build/)

Coding agents can start from [llms.txt](llms.txt).

<details>
<summary>For developers: how it is put together</summary>

2factory has two parts: **skills**, the workflows your agent follows, and **`bbs`**, a companion command-line tool that keeps plans, progress and evidence on disk.

```bash
bbs dashboard                    # the factory floor in the browser
bbs update                       # update the tool and the skills
bbs autopilot snapshot --json    # the current ticket: state, mode and evidence
bbs autopilot recover --json     # the same, plus excerpts for resuming work
bbs team next <parent-ticket>    # what a project needs next
```

Run `bbs <command> --help` for usage, or read the [bbs reference](docs/companion-cli.md) and the [git flow](.claude/skills/references/git-flow.md).

- `.claude/skills/`: skills and workflow references.
- `cmd/`, `internal/`: the Go source of `bbs`, including the hooks (`bbs hooks <name>`). Build with `go build -o bbs ./cmd/bbs`.
- `web/`: the dashboard and the factory UI ([contract](docs/factory-ui.md)), embedded in release builds.
- `tests/`, `docs/`: test suites and documentation.

Judgments such as task size or test impact are explicit, recorded steps: see [semantic-decision](.claude/skills/references/semantic-decision.md). Runs are logged as JSONL in `~/.babysit/analytics/`.

</details>

2factory was called 2build, and babysit before that. The `bbs` command, the `bbs:` skills, `.babysit` folders, the `2found/2build` repository and the `2build` plugin keep their names, so older installs keep working. See [names and branding](BRANDING.md).

## License

MIT. See [LICENSE](LICENSE).
