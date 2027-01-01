---
name: release
description: Release a repository or selected services to production, from version and changelog through the production branch, GitHub release, package distribution, deployment and hypercare. Supports one branch or two (develop to main), hotfixes, and --local when CI quota is exhausted; use --dry-run for a read-only release plan.
---

> **Prerequisite — the `bbs` CLI.** Every command below shells out to `bbs`.
> Install it first: `brew install 2found/2build/bbs` (macOS/Linux), the release
> tarball on Linux, or WSL/Git-Bash on Windows (no Windows binary is published);
> `go run ./cmd/bbs setup` from a checkout works on any OS. Without `bbs` the
> skill reports `BBS_DEGRADED` and stops.

# release

Own the release through verified distribution, production behavior and local
consumer updates. Builder owns this delivery skill; autopilot's QA handoff
does not invoke it or grant release permission.

Follow [preamble](../../shared/preamble.md) for bootstrap/telemetry and the
[Auto-Decision Framework](../../shared/auto-decision-framework.md) for decisions.
Shared refs are filesystem paths beside this skill's directory, so read them by path, not as `skill://`.
For `--dry-run`, skip the mutating bootstrap and telemetry; read context directly.

## Invocation and scope

Options are agent instructions, not a `bbs release` CLI command:

- `release [project/service] [version|patch|minor|major]`: execute the
  requested release using the repo's normal pipeline and delivery policy.
- `--local`: run all checks, builds and distribution from this machine;
  bypass automatic CI. Read [local mode](references/local-mode.md) before any
  remote mutation. GitHub/registry APIs and production rollout remain remote.
- `--ci`: use the profile's CI executor, overriding a profile that says local.
- `--from <work branch>`, `--to <production branch>`, `--staging <branch>`,
  `--at <sha>` (the frozen commit), `--hotfix`: see [Branches](#branches).
- `--dry-run`: inspect local files and remote state, report resolved stages,
  commands, versions and gaps. No edits, commits, pushes, tags, workflow state
  changes, build/test hooks, publication, deployment or installs.
- `--prepare`: perform local version/changelog edits and checks; stop before
  remote mutations. Combine with `--local` to prepare that delivery path.
- `--resume <tag>`: inspect the recorded release and real external state;
  continue incomplete stages for the same version, SHA and mode; `--local`
  beside it moves the remaining stages to this machine.

A request to execute a production release authorizes its selected targets and
their required delivery steps; do not repeatedly ask for confirmation. Creating
this skill/profile, a dry run, a preparation request, or having credentials
does not authorize executing a release. Honor explicit bounds and repo policy;
escalate only unresolved scope, permission or irreversible-data decisions.
Do not expand a service release to siblings or upgrade unrelated local tools.
A Team phase-release assignment is such a request: it names the phase, the
delivered source SHA and its go (the approved project design for an `auto`
phase, the resolved `release` approval for an `ask` phase). Release exactly
that SHA's base, and end with the Output block so the lead can record the
verdict and record path with `bbs team release --file`.

## Resolve the project contract

Read applicable `AGENTS.md`/`CLAUDE.md`, the profile explicitly linked there,
otherwise `.babysit/release.md` or `RELEASE.md`, git policy, deploy runbook,
version sources and actual release workflows/scripts. Resolve remote from git;
never infer a submodule's release identity from its parent's remote.

Use [profile contract](references/project-profile.md) when a profile is missing
or incomplete. An inline section in `AGENTS.md` is equally valid. Derive facts
from code/CI first; do not require a new config file to release a known project.
Missing facts block only their dependent actions. Every stage needs an owner
(`agent` or a named workflow), concrete verification, or `N/A` with a reason.
In local mode the agent owns every required stage.

This skill keeps the profile true; `setup-project` only creates it. When the
profile disagrees with code/CI (a renamed workflow, a changed deploy command,
a component it omits) or lacks a field this release resolved from evidence,
the evidence wins and step 2 corrects the file that owns the fact in the
release commit; a link to a runbook stays a link. Authority, landing,
workflow suspension and hypercare thresholds are policy: a conflict there is
a User Challenge, never a silent edit. `--dry-run` lists each drift with
file:line and its correction instead.

### Branches

Resolve work, production and staging branch, frozen commit, executor, tag
prefix and version scheme each from the caller, else the `delivery` block (`bbs
delivery show --json`; [what it means](../../shared/delivery-settings.md)), else
the profile's prose, else one branch: the base branch
([git flow](../../shared/git-flow.md)) is also production, with no staging.
Prose that disagrees with a valid block is drift: the block wins, and step 2
corrects the prose. An invalid block stops the release. Nothing in the block is
permission: `release.when` says when a release is proposed, and the go comes
from the owner. With `release.parts`, each part released gets its own tag at the
SHA it was built from, once people can have it: that tag tells them it is live.

- **One branch** (work and production are the same): the Flow below as written.
  With `--at`, stop if the branch already carries work after that commit. Where
  work goes [through a pull request](../../shared/git-flow.md#through-a-pull-request),
  so does the version commit, unless the profile says how it reaches production.
- **Two branches**: read [two-branch release](references/two-branch.md) before
  Flow step 1. `--hotfix` and `--staging` need two branches; otherwise say so
  and stop.

"Production branch" below is that one branch, or the `--to` branch of two.

### Discover CI and assign execution

Scan the target repo's `.github/workflows/` YAML files at the candidate and
remote base, plus referenced local reusable workflows, composite actions and
release/build scripts. Follow job `needs`, conditions, matrix targets, working
directories, environment requirements, artifact handoffs and lifecycle hooks.
Inspect referenced remote action/workflow definitions when their release work
has no known local equivalent. Do not assume a shell `run` step is portable to
this machine or that the profile's workflow list is still complete.

Persist an execution map in the release record before delivery:
`stage | workflow/job or script | normal executor | local command + cwd |
dependencies | success evidence`. Derive this from the profile **and** actual
CI; report conflicts. In normal mode, trigger and wait only for stages owned
by CI, while the agent executes its assigned stages. Match the exact workflow,
source SHA and intended run; wait for its required jobs to finish successfully,
then verify published outputs. Wait with one blocking
`gh run watch <id> --exit-status` (or the harness's monitor tool), not a
short polling loop, then summarize with
`gh run view <id> --json conclusion,jobs`; on failure read
`gh run view <id> --log-failed | tail -n 80`. Failed, cancelled,
quota-blocked or missing required runs block dependent stages.

`--local` overrides every CI executor with its mapped local equivalent and
preserves dependencies, checks, platforms and artifact verification. No CI
watch/wait or CI artifact dependency remains. Inspecting run state to detect
a competing release is allowed; it is not a delivery gate. A missing local
equivalent is a blocker, never a skipped job or silent fallback to CI.

Resolve branch, selected components, version/tag policy, changelog baseline,
checks, artifacts/registries, deploy order, rollback target, hypercare window,
failure thresholds and local CLI/consumer updates. If version was not given,
use the repo rule; absent one, recommend the smallest semver bump supported by
the API/behavior changes and explain it. Do not overwrite an already prepared
version or use a prerelease as stable. Preserve independently versioned packages.

## Release record and recovery

Before mutating, write a release record under
`<git-common-dir>/bbs-release/<tag>.md` (resolve with `git rev-parse
--git-common-dir`), or the caller's existing evidence destination. It is local
git metadata, never a tracked secret-bearing report. Record scope, profile,
mode, old/new version, baseline, source SHA, artifact hashes, permissions,
workflow restoration state, rollback identity, timestamps and stage results.
Use `pending / running / verified / failed / N/A`; record intent before an
external action and evidence after it. Never store credentials or raw secrets.

On resume, the record is a pointer, not proof: recheck remote tag SHA, release
draft/public state, published artifact integrity and deployed revision before
skipping work. A timeout is not proof publication failed. Query before retrying;
retry a transient read at most three times, and retry a mutation only after
confirming its outcome. Do not move published tags or replace published assets;
a different artifact/source needs a new version. Report partial success rather
than undoing a package publication or declaring the whole release complete.

## Flow

1. **Inspect and reconcile.** Inventory dirty/staged files, branch, local
   commits, remote production branch, tags, authentication and concurrent release work.
   Fetch the configured remote/base and tags; inspect ahead/behind/divergence.
   Follow repo merge/rebase policy without force pushes. Preserve unrelated
   user changes; use a clean release checkout when the build context would
   include them, without creating a new branch contrary to repo policy. Do not
   stash/reset another person's work. Include only requested changes.

2. **Version and changelog.** Update the authoritative version and its required
   mirrors, lockfile metadata and generated release files together. Derive
   changelog from actual changes since the previous release of this component
   (diff + commits, not just commit titles). On the first release, state the
   baseline rather than guessing a previous tag. Describe user-visible changes,
   breaking changes, migration/compatibility notes and upgrade steps. Reuse
   this content for GitHub notes; exclude secrets/private operational details.
   The changelog only grows, so never Read or Edit it whole: write the new
   section (opening `## <version>`) to a notes file beside the release record
   and insert it with `bbs changelog add --file <changelog> --notes <file>`;
   the same file is the GitHub `--notes-file`. A format `add` cannot place
   (an `Unreleased` section to fold in) is edited after reading only its head.
   When the output says `rotate: suggested`, on the `developer` channel ask the
   owner once whether to keep the newest N sections and move the rest to the
   archive (`bbs changelog rotate --file <changelog> --keep N`); on yes, rotate
   in the release commit. Elsewhere, or on no, record the suggestion under
   `NEXT`; it never blocks the release. A profile may set `--max-bytes` and
   `--keep`. `--dry-run` reports `bbs changelog check` instead.
   Apply the profile corrections resolved with the contract here, so the
   released revision carries a profile that describes it.

3. **Verify the candidate.** Run the full test suite once here (tickets ran only the tests
   of what they changed), the profile's required checks and meaningful
   QA, including a non-happy-path case. Library/CLI QA can be a failing input
   or isolated install/import; UI QA uses `browse`/`qa` when available. In local
   mode run CI-equivalent checks locally, including all distributed targets;
   unavailable required checks block release rather than becoming a waiver.
   Commit intended changes according to repo policy, then fetch/reconcile the
   production branch again before pushing. A changed candidate invalidates
   affected verification and artifacts. Record the final release SHA; the
   remote production branch must contain it
   before release. For a PR policy, require the authorized landing path and
   check the resulting merge SHA; never silently bypass branch protection.

4. **Sync the production branch and release on GitHub.** In normal mode, let the named
   pipeline own tagging/distribution it already implements; follow the run for
   this SHA (`gh run list --commit <sha> --workflow <file>`), not just the last
   green run. CI quota exhaustion is a blocker unless `--local` was requested;
   offer that concrete recovery path. For agent-owned releases, push the production branch,
   create/push the exact configured tag at the verified SHA and create the
   release with `--verify-tag --notes-file`. Verify the remote tag resolves to
   that SHA. Stage a draft when artifacts/distribution gates must precede
   public release. Respect the project's publication order; a pipeline that
   publishes npm before making its GitHub draft public is valid. Before any
   push/tag/release event in local mode, apply the workflow guard.

5. **Distribute.** Publish only selected packages/binaries using the profile's
   registry, access, channel and credentials. Build from the verified source;
   inspect the actual packed artifact and publish those exact bytes. Read
   [npm distribution](references/npm.md) for npm targets. Verify download,
   exact version, integrity, expected assets and channel/formula pointers;
   a green publish command alone is insufficient. If CI owns this, verify its
   actual outputs. Complete/publish the GitHub draft after its required gates.

6. **Deploy.** Capture the previous active revision/image first. Deploy only
   selected apps in dependency order from the same source/artifacts; record
   image digests and production origin. Never substitute an ambiguous `latest`
   image. Follow the current runbook for migrations and traffic changes;
   image rollback does not roll back schema. In local mode build locally and
   push the resulting image, then call the rollout tool directly or a proven
   `--skip-build` wrapper with the exact tag. A wrapper invoking Cloud Build
   is not a local build. No deployed app means `N/A`, not an invented deployment.

7. **Post-deploy and hypercare.** Verify public health/readiness plus changed
   user behavior and a non-happy-path case against production. Use safe test
   accounts; do not create charges or messages without scope authorization.
   Compare errors, latency, restarts and relevant queues/jobs to the pre-deploy
   baseline for the configured window; record timestamped observations at
   start and end plus intermediate samples. No observable traffic/metrics
   means a named evidence gap, not a clean bill of health. Apply the configured
   stop/rollback rule when breached, verify recovery, and stop later dependent
   deploys. Otherwise update the selected local CLI/consumer from the released
   artifact, inspect PATH collisions and run version + smoke checks. Pin the
   version, or prove the upgrade channel resolves to this release. Verify any
   website/download catalog the release is expected to update. Restore local
   mode's workflow states on success, failure or interruption; missing
   restoration blocks completion. When published docs or a website serve a
   copy of this repository's docs (the 2found tools: `2found.dev` commits a
   snapshot per product), refresh it to the released revision as the profile
   says, release that site and verify the updated pages render. Docs left on
   the old source are a recorded concern. Finish only after
   required post-release work.
   What this release learned that changes the next one (an unrecorded manual
   step, a rollback or post-deploy check that differed from the profile) is
   edited into the owning profile file in the working tree, never into the
   released SHA, and named under `NEXT` to commit; a threshold that missed or
   over-fired is proposed there, not edited. It never blocks the release.

8. **Operating handover to Soot (never blocks).** Run it only when the release
   changed an agent-operable surface: an action, a status, a public fact or an
   API ([agent-operable](../../shared/agent-operable.md) owns that trigger
   and the bar). Otherwise, or when no Soot operates the product (the
   profile's operating row says so, or no Soot Forge pack forwards to its
   service and no public data pool holds its product facts), record
   `N/A: <reason>`. Soot's current docs (`2found/2agent` `docs/`) are the
   authority for every format below; read them rather than this list. Check,
   against the released revision:
   - **Tools**: every new or changed action has its tool entry in the pack
     that forwards to this product (`docs/agents.md`, `docs/extensions.md`),
     a write declares `mode: "write"` and a preflight, an idempotent write
     declares `run.rerun: "safe"`, and `soot check --strict --json` passes in
     a workspace that selects it.
   - **Knowledge**: production `/llms.txt` lists the page that states each
     changed fact, and the page serves the released value. Where the profile
     names a Soot runtime or public data pool you may operate, that pool
     carries the fact with its source and `knowledge_search` finds it in a
     customer's words (`docs/data.md`).
   - **Eval**: a case in the operating Soot's `soots/<id>/evals/` calls each
     new action and passes under `soot eval <id>` (`docs/evolution.md`).

   Fix what this repo owns as a follow-up change, never an edit of the
   released SHA; propose the rest to its owner (a Soot Forge PR for a pack).
   A gap never blocks, fails or rolls back the release: record it in the
   release record as a concern, with the exact missing entry under `NEXT`.

## Output
When a person reads the result, the reply opens to
[owner language](../../shared/owner-language.md): whether the product is
live, the address to open, anything that costs money or still needs them;
the block follows for callers.

```text
STATUS: DONE | DONE_WITH_CONCERNS | NEEDS_CONTEXT | BLOCKED
VERDICT: RELEASED | PREPARED | DRY_RUN | PARTIAL | ROLLED_BACK
RELEASE: <repo + component + version/tag + source SHA + mode>
STAGES: <version/changelog; production branch; GitHub; distribution; deploy; hypercare; local update; operating handover>
EVIDENCE: <record path + release URL + artifact/deployed identity + checks>
WORKFLOWS: <unchanged or restored IDs; outstanding restoration if any>
NEXT: <none or exact incomplete action>
```

`RELEASED` requires every applicable stage verified, except the operating
handover, whose gaps are concerns only. `PREPARED` and `DRY_RUN`
mean their requested scope completed, never a production release. Required
publication/deploy/observation/update failures are `BLOCKED` + `PARTIAL`;
`DONE_WITH_CONCERNS` is for nonblocking concerns only.
