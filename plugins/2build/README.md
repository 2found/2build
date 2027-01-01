# 2factory

**Give your Soot a feature to build.**

`autopilot` plans the work, writes code, reviews it, tests it and
fixes issues. For UI work, it creates a prototype first. You can
follow progress without reminding the agent to do each step.

The plugin contains 26 skills for product engineering and growth.
The companion `bbs` CLI keeps progress and evidence on disk.

A 2found product. With [Soot](https://trysoot.com), powered by 2agent,
you give recurring work to a small team of Soots that runs on schedule
and asks you only when a person is needed.

**[Add the plugin](#quick-start) · [Explore 2factory](https://github.com/2found/2build)**

## Prerequisites

You need Soot, an existing deployment, and the `bbs` CLI on the host
where skills run. A skill plugin supplies instructions; your Soot also
needs the tools and repository access required by the task.
The Git installation below also requires Git on `PATH`.

Install `bbs` on macOS or Linux:

```sh
brew tap 2found/2build https://github.com/2found/2build
brew install 2found/2build/bbs
bbs --version
```

Without Homebrew, use a verified
[release archive](https://github.com/2found/2build/blob/main/docs/install.md#release-archives-macos-or-linux).
On Windows, run the Linux CLI inside WSL. A plugin-only install does not
include the binary. Without `bbs`, packed skills report `BBS_DEGRADED`
and stop; `semantic-decision` can use its calling LLM fallback, and
`design-ui` can continue design without ticket-state writes.

## Quick start

From your existing Soot project, add the plugin:

```sh
soot add https://github.com/2found/2build --path plugins/2build
```

Select the plugin in the Soot definition; start with Autopilot for a complete
one-ticket workflow:

```json
{"plugins": ["2build"]}
```

Run `soot check --show` to inspect the resolved configuration before
giving the Soot a task. This validates configuration; it does not run
the task or prove the resulting code works.

## Choose the work

| Work | Start with |
| --- | --- |
| Evaluate external code | [recon](skills/recon/SKILL.md) |
| Finish a ticket | [autopilot](skills/autopilot/SKILL.md), [implement](skills/implement/SKILL.md), [qa](skills/qa/SKILL.md) |
| Docs or marketing page | [agent-first-docs](skills/agent-first-docs/SKILL.md) |
| Diagnose a failure | [investigate](skills/investigate/SKILL.md) |

`team` is not included: its project coordinator requires the Orca
worker runtime. See the [full product](https://github.com/2found/2build)
for that workflow.

## Full skill inventory

<details>
<summary>Browse all 26 skills and their packaged sizes</summary>

| Skill | Bytes | When to use |
| --- | --- | --- |
| `agent-first-docs` | 3256 | Write a product's docs, quick start or marketing page around one copyable coding-agent prompt, and serve docs as agent-readable Markdown (llms.txt, .md URLs). Use for onboarding docs, quick starts, product pages, heroes and CTAs. |
| `architect` | 9640 | Map a system's current architecture and design its next generation with diagrams: verified as-is design, headroom, safety gaps, and a staged scaling roadmap (edge, database, cache, jobs, replicas, services) where each stage waits for a measured trigger. `new` designs the smallest system for a product with no code yet. |
| `autopilot` | 14510 | Deliver one ticket end-to-end from a requirement or accepted plan to a verified, releasable change left uncommitted in its checkout. Own implementation, review fixes, QA, and evidence across resumes; the default for any size of change, including a day-long one. In a folder with no project yet, start one from an idea (or none): a prototype, a market round to show it to people, then scaffolded services and a feature backlog; with nothing after the command, do the project's next step. Use team only for phased releases, independent phase verification or parallel work on disjoint parts. |
| `browse` | 12523 | Use the browser for focused web-app checks: open a URL, inspect state, click through a flow, capture screenshots, read console errors, or verify a frontend fix. Prefer this over a full QA workflow. |
| `create-pr` | 3376 | Prepare and create a pull request from the current branch. Use when a human requests a PR; 2factory workflows never open one. |
| `design-ui` | 7766 | Design and iterate a reviewable UI from the user's jobs, using the project's design authority and existing screens, to the shared UI bar (jobs that finish, one owner per feature, simple, scannable, one component system, fast). Use for UI design requests or a workflow's design/prototype handoff; a direct build request can use the working UI as its prototype. |
| `harness-audit` | 13439 | Audit AGENTS.md, CLAUDE.md and linked project instructions against repository code, scripts, CI and agent configuration. Use to find stale commands, broken references, conflicting rules or missing verification paths; setup-project owns initial 2factory configuration. |
| `humanizer-vi` | 13337 | Rewrite AI-sounding or machine-translated Vietnamese so it reads like a Vietnamese writer without changing what it says. Use when editing, reviewing or translating Vietnamese prose, scripts or docs for AI tells such as "không chỉ... mà còn", staged openers ("Hãy cùng khám phá"), calques of English idioms, "việc/sự/một cách" nominalization, "được... bởi" passives, inflated words (đột phá, nâng tầm, hành trình), sales language, dashes, bold labels or filler. |
| `image-gen` | 5166 | Generate raster images locally with Qwen Image 2.1 Turbo (Metal, no account, no network at generation time) and cut subjects out of their background with RMBG-1.4. Use for draft plates, backgrounds, covers, stickers and reference-guided edits; not pixel-exact edits, UI mock-ups or likenesses of real people. |
| `implement` | 7904 | Implement a scoped code change from the user's request, an accepted plan.md, or ticket context. Use for feature work, bug fixes, endpoints, UI changes, integrations, and contained refactors. |
| `investigate` | 1717 | Debug a failure before fixing it. Use when the user asks why something is broken, wants root cause analysis, or reports an error, regression, flaky test, crash, or unexpected behavior. |
| `marketing-video` | 28214 | Plan and produce marketing videos for your own product on TikTok, YouTube (Shorts and long-form), Instagram and Facebook Reels, X and LinkedIn, for any product and any kind of video, from research to a script strangers can retell, art, voice, edit and per-platform files; you post them. |
| `niche-audit` | 7417 | Find and audit a small-business niche for a one-person company (OPC) founder or a product owner, by starting from a growing market and not a hot product, reading what customers actually say, checking the trend with data and finding a brand gap; ends with a GO/WATCH/DROP verdict per niche, every claim sourced, and the cheapest test to run before spending money. |
| `perf-audit` | 8208 | Audit one feature's or the whole system's performance for an owner who is not an engineer: what users feel, proven causes from production signals, fixes ranked easiest and safest first. Use when something feels slow, before buying capacity, or to verify a fix. |
| `plan-draft` | 14509 | Draft a technical plan before implementation. Use when the user asks for a plan, architecture, ticket breakdown, or wants to turn a requirement into plan.md without coding yet. |
| `qa` | 12426 | Systematically test a web application, fix issues caused by the current change, and re-verify. Use for full QA loops, critical user flows, release checks, or test-and-fix requests. |
| `recon` | 1262 | Evaluate an external repository, library, or tool against the current project. Use for adoption decisions, architecture comparisons, or requests to explore and borrow from another project. |
| `release` | 19069 | Release a repository or selected services to production, from version and changelog through the production branch, GitHub release, package distribution, deployment and hypercare. Supports one branch or two (develop to main), hotfixes, and --local when CI quota is exhausted; use --dry-run for a read-only release plan. |
| `review-pr` | 6693 | Review code before it lands — the current branch, working diff, or a GitHub pull request. Use when asked to review a PR/diff/change, run a code review, do a pre-merge or pre-commit check, hunt for bugs, or gate a change before landing. Surfaces correctness bugs, removed behavior, cross-file breakage, security, performance, and cleanup, then verifies each candidate before reporting. Effort levels low|medium|high|xhigh|max (default medium; only an explicit human request runs above medium); --fix applies findings to the working tree, --comment posts inline PR comments. Claude Code /code-review pipeline with babysit semantic-decision integration. |
| `semantic-decision` | 2824 | Make an explicit, structured judgment from evidence and bounded choices. Use for task sizing, skill routing, orchestration need, test impact, review findings, recovery, decision tiers, or whether human/deeper review is warranted. The current LLM judges in-session; one CLI call validates and records it. |
| `setup-project` | 10022 | Initialize or update a repo's 2factory configuration, QA target, architecture and release documents, and project pointers. Use for onboarding or requested configuration changes; use harness-audit to inspect existing AGENTS.md, CLAUDE.md and related harness files. |
| `telemetry-review` | 3786 | Review 2factory's own telemetry, not product analytics. Use to turn ~/.babysit/analytics (skill-usage.jsonl, decisions.jsonl) into a short ticket-ready report — which skills fire and fail, whether plan-draft habitually over-sizes, where runs go BLOCKED. |
| `test` | 7366 | Create meaningful regression coverage, audit weak or redundant tests, and optimize test lanes using measured cost and change impact. Use for test creation, suite audits, failing-test investigation, or CI test optimization; browser journey QA stays with qa/browse. |
| `token-audit` | 6077 | Audit where agent sessions spend tokens and what every session loads before work starts (skill listing, CLAUDE.md/AGENTS.md, memory), then rank savings that keep quality. Use when runs feel expensive, before tuning skills, models, effort or compaction, or to check background context bloat. |
| `triage` | 4514 | Tier-1 triage for a stalled or BLOCKED autonomous run. Use when a worker returned BLOCKED/NEEDS_CONTEXT or a ticket's checkpoint stopped advancing — classify recoverable vs needs-human, post a structured handoff, optionally resume from the checkpoint. |
| `ui-audit` | 10990 | Audit a running app's UI/UX against the shared UI bar, from the user's side. Whole jobs end to end (blockers fixed and back included), the whole product side by side (duplicates, contradictions, drift), backend ground truth, complexity, text, speed and data shapes; every verdict measured and evidenced, reported for the owner with fixes ranked cut-first. Also builds the flow inventory and re-audits after a fix. Use before planning UI improvements, when the UI feels hard to use, slow or inconsistent, when users get stuck, or to audit a live app safely. |

</details>

## Plugin layout

Each skill is `skills/<name>/SKILL.md`; shared 2factory references live
under `shared/`, and relative paths in Markdown are rewritten to this
layout. Auxiliary skill assets (references/, workflows/, data/) ship
under each skill dir.
The CLI prerequisite is inlined at the top of every `SKILL.md`.

A Soot that selects the plugin (`"plugins": ["2build"]`) reads every
skill under `skills/`; the plugin has no tools.

2factory was called 2build. The plugin id and the repository keep that
name. This README is generated from `scripts/build-2build-pack.py` in
`2found/2build`. Edit that source and regenerate the plugin to update it.
