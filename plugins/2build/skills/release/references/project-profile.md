# Project release profile

Keep the shared flow in the skill and project facts in the repo. Link the
profile from `AGENTS.md` or `CLAUDE.md`; `.babysit/release.md`, `RELEASE.md`, or
an existing inline release section all work. This is an agent-readable contract,
not a new CLI config schema. Resolve relative paths from the target repo root.
Branches, executor, tag, version scheme and environments go in the file's
[`delivery` block](../../../shared/delivery-settings.md), which programs read;
the fields below hold the rest and link to it instead of repeating it.
It answers, per release unit, where it goes, how, and what happens after; a
fact another doc maintains is a link, never a copy, and secrets never appear.
`setup-project` creates it, the release skill keeps it current, and
`harness-audit` checks it against the repo.

| Field | Required decision |
| --- | --- |
| Identity/scope | Git remote, release units, components and dependency order |
| Branches | Work branch, production branch, staging branch if any. One name for work and production means one branch |
| Authority | Delivery bounds, landing policy, whether local workflow suspension is permitted |
| Version | Authoritative files, synchronized mirrors, semver rule, tag template; first-release baseline |
| Changelog | File and baseline tag policy, public/private release-note boundaries; optional rotation limits (`--max-bytes`, `--keep`) |
| Verification | Commands + cwd, smoke and failure case, required platforms/prerequisites |
| Normal executor | `ci` or `local` when the caller names neither; workflow/script, trigger, stage ownership and output evidence |
| Local executor | Equivalent local checks/build/package; affected automatic workflows and guard policy |
| Execution map | Per stage: workflow/job or script, normal executor, local command + cwd, dependencies and success evidence; derived against actual workflows |
| GitHub | Draft/public order, exact tag/SHA, expected assets/checksums/docs |
| Distribution | Package, registry, access, channel, command + cwd, integrity/install verification, or N/A |
| Deploy | App/environment/origin, command + cwd, exact artifact, migrations/rollback reference, or N/A |
| Hypercare | Window, cadence, metrics/log source, baseline, thresholds and rollback/stop behavior |
| Local follow-up | CLI installation owner, pinned update, PATH/version/smoke check; consumer/catalog scope |
| Operating handover | The Soot that operates the product: its pack (Soot Forge path), its workspace `evals/`, the `/llms.txt` URL, and the runtime or public data pool you may query; or N/A with the reason (skill Flow step 8) |

A field reading `TODO(2build): …` is unresolved: resolve it from evidence or
the user before the stage that needs it, never treat it as a default or as
permission. An existing runbook can supply these fields. Independently released components
need their own version/tag and distribution/deploy rows. A submodule is a
separate repo; release it there and update its parent pointer only when parent
delivery is also in scope. An app with no package distribution marks that stage
N/A. A library can mark deployment N/A without skipping install/smoke checks.
An App Store submission names its actual status, never live while review is pending.

## Minimal example to adapt

```markdown
# Release profile

- Scope: one npm package; base main, land via the existing repo policy.
- Version: package.json + lockfile; tag v<version>; CHANGELOG.md from the
  previous published tag. Use the prepared version, otherwise semver from diff.
- Checks (repo root): pnpm install --frozen-lockfile; pnpm check.
- Normal: release.yml owns verify → tag → npm → GitHub public release.
- Local: temporary suspension of affected automatic release/check workflows
  is permitted for an explicit --local release; restore original states.
  Run the same checks locally; npm pack --ignore-scripts after the checked
  build; publish the reviewed tarball, then complete GitHub release.
- Distribution: use package.json publishConfig for registry/access; stable
  latest. Compare downloaded integrity and install/import in isolation.
- Deploy: N/A, library only.
- Hypercare: verify download and stable pointer twice over 2 minutes; failure
  stops completion; a mismatched public package needs a new version.
- Local follow-up: no global CLI; update a consumer only if selected by caller.
```

A repo with two branches replaces the scope and normal lines
([how it runs](two-branch.md)):

```markdown
- Branches: work develop, production main, staging staging.
- Normal: ci. deploy.yml runs on a push of main and owns the deploy; the agent
  owns the pull request into main, the tag and bringing main back to develop.
```

These examples do not grant permission for any real package or workflow.
