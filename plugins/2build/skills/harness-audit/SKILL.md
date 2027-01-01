---
name: harness-audit
description: Audit AGENTS.md, CLAUDE.md and linked project instructions against repository code, scripts, CI and agent configuration. Use to find stale commands, broken references, conflicting rules or missing verification paths; setup-project owns initial 2factory configuration.
disable-model-invocation: true
---

> **Prerequisite — the `bbs` CLI.** Every command below shells out to `bbs`.
> Install it first: `brew install 2found/2build/bbs` (macOS/Linux), the release
> tarball on Linux, or WSL/Git-Bash on Windows (no Windows binary is published);
> `go run ./cmd/bbs setup` from a checkout works on any OS. Without `bbs` the
> skill reports `BBS_DEGRADED` and stops.

# harness-audit
Check whether an agent can discover the right constraints, run the project and
verify a change from the instructions actually available to it. Findings need
repository evidence, not a preferred documentation template.

Follow [preamble](../../shared/preamble.md) for bootstrap and telemetry, and
[Auto-Decision Framework](../../shared/auto-decision-framework.md) for decisions.
Shared refs are filesystem paths beside this skill's directory, so read them
by path, not as `skill://`.

## Scope and authority
Audit is read-only by default, apart from normal skill telemetry and a report
when requested. An explicit request to fix or optimize the harness authorizes
scoped edits; do not turn “check AGENTS.md” into setup, policy changes or a
rewrite of every linked doc. No ticket or 2factory configuration is required.
Do not create branches, commit, push, deploy, install tools, rotate credentials
or change global settings as part of an audit.

Start at the requested repo/service or file. Discover root and relevant nested
`AGENTS.md` / `CLAUDE.md`, imports/symlinks and referenced architecture, design,
run/test/deploy/release docs. Also search each service for an unlinked
architecture document (`ARCHITECT*.md`, `ARCHITECTURE*.md`, `docs/architecture*.md`);
an existing but unlinked one is a reachability finding. Discover the linked release profile, otherwise
`.babysit/release.md`, `RELEASE.md` or an existing inline release section.
Follow links needed to establish an operational claim;
exclude dependency/vendor/generated trees unless referenced. Do not traverse
every sibling repo or entire monorepo for a service-scoped request.

Record which instructions apply to each checked service, including inherited
and local rules. Use the actual harness's loading/override rules when known;
do not assume Codex, Claude Code and other hosts load the same files. If that
is unknown, report the assumption. Missing one filename is not itself a defect
when another entrypoint correctly serves the intended harness.

## Evidence checks
First check the [project context links](../setup-project/references/project-pointers.md#project-context-links)
contract: `AGENTS.md` must lead to the project's architecture guidance, and to
design/deployment/release guidance when those apply. Verify service coverage and when
each document should be read. Distinguish a missing link to existing guidance
from missing documentation; report either gap even if there is no file to
inspect. Do not require a particular filename or design/deployment docs for
projects that do not need them. Apply the owner audit in
[project docs](../setup-project/references/project-docs.md#audit-the-owners):
per-service architecture coverage, a system document limited to cross-service
scope, and every remaining `TODO(2build):` placeholder listed as an open gap.

For a releasable app, CLI, library or pack, use
[the release skill's profile contract](../release/references/project-profile.md)
to audit release coverage. An equivalent linked inline section/runbook is
valid; missing `RELEASE.md` alone is not a finding. Missing release guidance
for an actual release surface, an unreachable existing profile or conflicting
duplicate owners is a finding. A non-releasable repo can mark this N/A.
The profile must say where each release unit deploys, how, and what is
verified and observed after deploy; a field the repo contradicts is drift
that the next release also corrects, so name the field and its evidence.

Then inspect the following where relevant or present:

| Surface | Compare against | Report when |
| --- | --- | --- |
| Instruction entrypoints and linked docs | Actual paths, link anchors, imports/symlink targets and service ownership | Broken links, circular imports, unreachable required guidance or instructions applying to the wrong service |
| Run/build/test commands | Package scripts, lockfiles, Makefile targets, compose, runner config and CI; resolve working directory and prerequisites | Command missing, wrong runtime/port/cwd, suites excluded from documented checks, required infrastructure omitted |
| Architecture and operational rules | Representative implementation and current configuration at the named path | Guidance contradicts reality, duplicates have drifted, ownership or exceptions are ambiguous |
| Architecture owners | Service directories, nested entrypoints and the system/service split in [project docs](../setup-project/references/project-docs.md#which-architecture-documents) | A service without an owner; system doc not linking a service doc; system doc holding service internals, schema detail, deploy env/commands, content conventions, roadmaps, resolved history or account IDs that another owner holds (name the target owner) |
| Source file size | Line counts of tracked hand-written source files (`git ls-files` + `wc -l`, generated/lock/data excluded) against the [file size budget](../../shared/file-size.md) or the entrypoint's own | The entrypoint states no budget; each file past it, largest first, with its lines and its growth over the last 30 days (`git log --since=30.days --numstat`) — a growing one is the urgent split candidate, reported as a refactor ticket to run, never split by the audit |
| Placeholders | `rg -n 'TODO\(2build\):'` across entrypoints and linked owners | Each remaining placeholder (file:line, missing fact) as an open gap; a placeholder the repository already answers is drift |
| `delivery` block of `RELEASE.md` | `bbs delivery check` and `show` against branches, CI triggers, tags and the prose below it ([settings](../../shared/delivery-settings.md)) | Invalid (name the field); a branch it names does not exist; a check that is missing or fails; no workflow listens to pull requests into base; prose or `AGENTS.md` says another flow; a path, token or other machine fact in it. No block is not a finding |
| Base branch | [git flow](../../shared/git-flow.md) resolution against actual refs | Resolves to a branch work does not land on; it differs from the production branch and the release profile does not name both; a leftover `.babysit/git-flow.yaml` is ignored (note, not defect) |
| `.babysit/qa.yaml` and local overrides | Effective local environment, service commands, credential variable names and meaningful flows | Wrong/missing target, hosted-only QA, no failure/empty/validation case, override changes target or credential source unexpectedly |
| Release profile (`RELEASE.md`, `.babysit/release.md` or linked inline owner) | Version/mirror/lockfile sources, tags/changelog, CI/script stage ownership, package registries, current deploy/rollback runbook, observation rules and CLI installation paths | Wrong repo/component/version identity, stale commands, missing required stage or unjustified N/A, ambiguous artifact/SHA, unverifiable hypercare bounds, missing local update verification or profile unreachable from entrypoints |
| Ignore rules and examples | Tracked filenames, `.gitignore`, `.env.example`, configuration references | Secret-bearing local files tracked or not ignored, committed credential literals, names pointing at the wrong environment |
| Browser automation hygiene | Browser/QA bullets in the entrypoint against `/bbs:browse` § Browser hygiene; scripts, CI or docs that launch Chrome | Entrypoint tells agents to use the installed Chrome, `pkill`/`kill`/`close --all` as cleanup, or an ad-hoc session name; a browser-using project with no close-the-browser instruction |
| Related repo/workspace pointers | Only relevant entries in `~/.babysit/config.yaml`, named local paths and `RELATED_*_REPO` fallback | Referenced repo unavailable, roles disagree, machine paths committed, project-local `.babysit/config.yaml` mistaken for the registry |

Read [git flow](../../shared/git-flow.md) only for 2factory git checks.
Missing `.babysit` files or workspace registration in a repo that does not use
those features is not a finding. For CLI/library repos, validate their actual
check path instead of requiring a browser URL. An unavailable submodule or
machine-local repo is an evidence gap, not proof its documentation is wrong.

When `--local` release support is claimed, trace its checks, builds, packaging,
publication and deploy commands statically against CI and helpers. Report
missing CI-equivalent checks, remote build/Actions dependencies disguised as
local execution, absent guard/restoration for relevant automatic workflows,
or instructions that bypass landing/authentication policy. Check that original
workflow states survive failures/resumes and already published artifacts are
verified before retry. Distinguish an intentional unsupported local path from
a false claim of support; missing live permissions are unverified facts.

For instruction quality, keep project-specific constraints and failure lessons
that change decisions. Flag generic filler, repeated policy, stale examples or
large always-loaded detail only when they obscure a real task or drift from an
owner. Recommend one owning file plus precise pointers; do not delete rules
merely to hit a line/token budget. If implementation violates a deliberate
invariant, report that conflict rather than rewriting the invariant to match
broken code. Separate factual drift from policy decisions that need an owner.

## Validate without executing the instructions blindly
Check file existence, anchors and script/target definitions first. Parse YAML
with an available parser; CLI output is additional evidence, not a complete
schema validator. Inspect these read-only resolvers when 2factory is configured:
```sh
bbs secrets qa default-env
bbs secrets qa probe --env <local-name>
```
Choose the actual local name from config; a simple top-level target is `local`.
Do not `eval` resolver output, source `.env`, or run commands copied from docs
just to audit them. Inspect tracked/ignored status without dumping secrets.
Capture and redact command output before reporting if URLs or legacy configs
contain credentials. Record file/key and risk, never secret values.

Resolve target/cwd/command consistency statically by default. A safe read-only
probe of an already running local service can strengthen evidence; report it
separately from configured intent. Execute application checks or start services
only when runtime verification is requested, after inspecting side effects and
prerequisites. Missing tools/services become `NOT RUN` with a reason. Never run
migration, rollback, seed, deployment or destructive prepare hooks to “verify”
documentation. Auditing release guidance also does not authorize version bumps,
tags, publication, workflow suspension/dispatch or local CLI upgrades, including
`npm pack --dry-run` whose lifecycle hooks can mutate/build. A health response
proves reachability, not auth or user flows;
use `browse` / `qa` for requested UI execution.

## Findings, optional fixes and output
For each actionable finding give severity, file:line, the conflicting evidence,
impact on a concrete agent task, and the smallest correction. Prioritize unsafe
commands/secret exposure, instructions that prevent execution or verification,
then drift and maintainability. Separate confirmed defects, suggestions and
unverified claims. Do not invent a numerical harness score.

If fixes are authorized, patch the owning file, preserve unrelated user edits
and existing policy, then recheck affected links/config/commands. Reuse
[setup-project](../setup-project/SKILL.md) when the requested fix is missing
2factory configuration or a missing architecture/release owner (skeleton with
`TODO(2build):` placeholders). Moving over-scoped content to its owner is a
fix only when requested; otherwise report it. Do not silently switch release model, credential
names or command semantics as a documentation cleanup.

Return the report directly unless the caller requests a file or supplies a
handoff destination. Include inspected scope, prioritized findings, checks
performed, changes made and gaps. Findings do not prevent completing an audit;
inability to inspect its primary target does.
```text
STATUS: DONE | DONE_WITH_CONCERNS | NEEDS_CONTEXT | BLOCKED
VERDICT: CLEAN | FINDINGS | INCOMPLETE
SCOPE: <entrypoints/services and linked files actually inspected>
VERIFY: <static checks, optional runtime evidence, NOT RUN and why>
GAPS: <TODO(2build) count per file, or none>
NEXT: <smallest correction; the fixes as tickets, per ../../shared/findings-to-tickets.md; missing evidence; or none>
```
`CLEAN` covers only the inspected scope and requires no unresolved material
verification gaps. `INCOMPLETE` means required evidence is missing; it is never
an application QA PASS. Report known findings even when the audit is incomplete.
