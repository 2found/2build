# Two-branch release

For a repo whose work branch and production branch differ. It replaces the
branch, landing and tag mechanics of Flow steps 1-4 in the skill;
changelog content, distribution, deploy, hypercare and output stay there.
Requires a GitHub remote; without one, stop and say so.

## Before anything is pushed

Stop, naming what is missing, unless all hold:

- Executor `ci`: the candidate carries the profile's release workflow, enabled,
  and its trigger fires on a production push or this tag. None: propose a task
  that builds one. Never switch to `--local` yourself.
- `gh api repos/<repo> --jq .allow_merge_commit` is `true`.
- No other `release/*` is unfinished: pull request open, merged without its
  tag, or production not back on the work branch. Finish that one first. A
  hotfix may pass one that has not merged; that one then takes production in.

Freeze the commit: `--at`, else the work branch's remote tip, resolved once.
Record it. Work merged later belongs to the next release. List for the approver
the commits between production and it that belong to no known task.

## Ask, do one step, ask again

`scripts/next_step.py` in this skill reads the remote and names the next step;
it changes nothing. Run it before **every** step, first run and resume alike,
and again immediately before opening and before merging the pull request.

```sh
python3 <skill-dir>/scripts/next_step.py --version 1.2.0 --tag v1.2.0 \
  --work develop --production main [--staging staging] [--source <frozen sha>] \
  [--kind hotfix] --version-file <path> --record <release record> --repo <owner/name>
```

Repeat `--version-file` for each authoritative file. Pass `--kind` only when
the caller said it. Exit 2 means the state is unknown: fix the read, do not guess.

| `step` | Do |
|---|---|
| `cut` | Create `release/<version>` at `at` and push it. An existing local branch of that name is an interrupted run: inspect and continue it |
| `merge_production` | Merge production into the release branch and push |
| `write_version` | Hotfix: put only the fix on the branch first. Then version files, changelog and the trailers below in one commit; push. An unpushed one from an interrupted run is pushed, not repeated |
| `verify` | Run Flow step 3's checks on `head`, then record the result |
| `stage` | Give `staging` a commit with exactly `head`'s tree and both parents (`git commit-tree <head>^{tree} -p <staging> -p <head>`), push it without force, wait for that environment to serve it, try the change there, record the result. If it fails: a small fix on the release branch, or back to the caller |
| `open_pr` | Pull request into production: the changelog section and the evidence |
| `merge_pr` | Wait for the pull request's checks (none configured counts as passed), no requested changes and no conflict, then `gh pr merge <n> --merge --match-head-commit <head>`. Never `--admin`, squash or rebase. A required human review: ask for it |
| `verify_merge` | Verify the content of `merge` and record it; with staging, include the trial unless it passed for this content |
| `tag` | CI owns the tag: follow its run for `merge`, never tag beside it. Otherwise tag exactly `merge` and push the tag |
| `bring_back` | Verify the published outputs, then merge production into the work branch with a merge commit |
| `verify_published` | Nothing left on the branches; continue with Flow step 5 or the first unverified stage after it |
| `stop` | Report `why` and ask. Never move the tag, reopen the pull request or pick a kind to get past it |

Trailers of the version commit; another machine knows the release by them:

```text
Release-Version: 1.2.0
Release-Kind: standard        (or hotfix)
Release-Source: <full sha>    (frozen commit; for a hotfix, the production commit it was cut from)
```

Record results as lines of their own, after the check ends and never before:
`Verified: <full sha>`, `Staged: <full sha>`, or `none` when it failed. The
last line of each counts, for that exact commit only.

Work in a separate worktree, never in a checkout someone has open. A bring-back
conflict is resolved there, keeping both sides; a protected work branch takes it
as a pull request, merged with a merge commit. Then fast-forward the local
work branch where that is safe. Delete `release/<version>` last.

## Hotfix

`--hotfix`: cut from production, patch bump, no staging, same steps. Nothing
unreleased from the work branch rides along.

## CI

Follow the profile's workflow for `merge` (`gh run list --workflow <file>
--commit <merge>`), not the latest run. No run, no quota or a runner failure:
stop as `BLOCKED` + `PARTIAL`, say which step was reached, and offer two
choices: wait, or `--local --resume <tag>`. A failed check is a failure, not a
quota problem.

## When it goes wrong after the merge

Bring production back even when the release failed or was rolled back: its
version is used. Roll back the deployment, not the branch; a revert commit on
production, brought back, also removes that work from the work branch. A fix
is a hotfix with the next version. If the merged version will never be tagged,
record it as abandoned; it then counts as finished for the next release.
