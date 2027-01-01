# Git flow

How work moves is one flow. What a repository chooses is the `delivery` block of
its `RELEASE.md`: base and production branch, pull request or not, who lets work
in, checks. [Delivery settings](delivery-settings.md) owns that block, which
version of it counts and how the base branch is found. Read it with `bbs delivery
show`; the base branch alone is `bbs autopilot base-branch`.

Without a block, base is `BBS_BASE_BRANCH` → `bbs config get base_branch` →
`origin/HEAD` → `main`, work lands on the local base branch, and everything below
up to [Through a pull request](#through-a-pull-request) applies as written.

## Who owns git

| Role | Does | Never |
|---|---|---|
| **Autopilot** (a worker) | edits files in the checkout it was started in and leaves the work **uncommitted**; its `new` workflow makes one skeleton commit on a repository it started from empty | commits anything else, branches, stashes, resets, pushes, opens a PR |
| **The lead** | cuts ticket worktrees, builds **one commit per phase**, lands it on local base, then QAs it there | commits a single ticket's work; releases a phase QA did not pass on |
| **release** | pushes the landed base and deploys; with two branches also owns `release/<version>`, its pull request into production, the tag and the merge back | runs before phase QA passed on the landed base; force-pushes, or moves a pushed tag |
| **A human** | owns everything else: other PRs, merges done by hand | — |

A ticket's commit is not a deliverable. **Committing a single ticket is an
unfinished job**: the work counts only when its phase commit is on base.

## How work moves

1. `bbs ticket ensure --mode=worktree` cuts the ticket's worktree
   ([where](worktrees.md)) from local base (scratch branch `<type>/<id>_<slug>`; it never gains a
   commit). `--mode=trunk` (the default) rides the current checkout.
2. The worker plans, builds and runs its focused checks there; in a Team
   project review and QA belong to the phase (step 7 on). Verification evidence
   records what was checked, so a commit is never needed to prove anything;
   nothing stales a recorded gate.
3. Tickets of one phase never take each other's work into their own tree;
   what one builds on lands first, in an earlier phase. A `blocked_by` edge
   inside a phase only delays the dependent.
4. The worker's succeeded `bbs team task done` snapshots the worktree on a
   hidden ref `refs/bbs/tickets/<id>` — plumbing, never on a branch; there
   is no seal step, and `integrate` snapshots any edit made after it.
5. `bbs team integrate "$PARENT" --phase k` composes the phase's snapshots
   into **one commit** on the current tip of local base, checked out
   (detached) in the phase worktree `<parent>_phase-<k>` (its JSON names the
   path). Base having moved since the tickets started is normal: it is a
   three-way merge, nothing more.
6. **Conflicts are resolved in place.** When tickets conflict with each
   other or with base, `integrate` lays the merge out in the phase worktree
   with conflict markers (`CONFLICT=<ticket|base>: <file>`, `RESOLVE_IN=`)
   and exits non-zero. Whoever ran it — the lead for the phase (through one
   subagent, team SKILL.md), the phase QA session for its own
   fix — resolves there, keeping both sides' intent
   (generated files: regenerate), runs the focused checks, and runs
   `integrate` again, which commits the resolution (the commit body names
   the resolved files). A ticket whose work changes in between starts the
   layout over. A conflict never goes back to a ticket; one that needs a
   change beyond the approved design parks the phase `BLOCKED`.
7. `bbs team land "$PARENT" --phase k` fast-forwards local base to it right
   away — no QA first, so parallel work builds on it at once. If base moved
   since `integrate`, land composes again on the new tip itself
   (`REINTEGRATED=`); a conflict there is laid out as in step 6.
   **A dirty base checkout** is normal too. Local edits that do not touch the
   phase's files ride along. Edits that do stop the land before anything
   moves, listing every uncommitted file (`LOCAL_CHANGES=<checkout>: …`):
   ask the human once, through the preamble's channel, to allow committing
   them on base; with the go, `land --commit-local "<message>"` commits that
   checkout's changes, composes the phase on top and lands. Park only this
   land while waiting; other work continues. Nothing is ever stashed or reset.
   Land also installs a `pre-push` hook (unless the repository has its
   own): a push of base carrying a phase whose QA has not passed is
   refused, so a human push never publishes unverified work.
8. Phase QA runs in the phase worktree, on exactly that landed commit. The
   QA session fixes a failure forward itself: it edits the owning ticket's
   worktree, `integrate` snapshots that ticket again and composes the fix delta
   (conflicts with newer base laid out as in step 6), `land`, re-check what
   changed. Passing QA removes the phase's worktrees.
9. `release` pushes and deploys base, only once phase QA passed. A
   mid-run release over work outside the project (commits no phase made,
   uncommitted changes in the base checkout) waits for a human go or is
   skipped at its deadline (`bbs team release --request`, `--skip`).

Base history gains one commit per phase, plus one per QA fix round.

## Through a pull request

Where the block sends work through pull requests (`pr`, and `origin` on GitHub),
work starts from `origin/<base>`, and base receives nothing but merged pull
requests. `bbs` does the steps the factory does: take base in, run `check`, push,
open the pull request, and squash-merge exactly that commit once every check on
GitHub passed and nobody asked for changes (`land: auto`), one at a time per
repository on a machine; or stop and leave it to a person (`ask`). A red check
stops it. Where GitHub could not start its checks, or has none, `check` decides,
on what base has then. Never force-push, never delete a branch on GitHub by hand,
never merge by hand what `ask` leaves to a person.

- **A session with its own branch**, outside a team or a factory: work in a
  worktree of this repository, commit, and push the branch with the first
  commit, so a factory job or another agent sees which files it changes. Done
  and checked: `bbs delivery land`. Exit 3 means it still waits: run it again.
  A conflict stays in the worktree: resolve it keeping both sides' intent,
  commit, and run it again. Once merged it removes that worktree and its branch,
  here and on GitHub. A worktree with a file in no commit stays, and so does a
  branch on GitHub that moved on or that another open pull request uses. Merged
  on GitHub by a person: remove the worktree and the local branch yourself.
- **Autopilot** still leaves its work uncommitted; whoever commits it lands it
  this way. A job of a Soot factory lands nothing: the factory does.
- **The lead** still makes one commit per phase, composed on `origin/<base>`.
  `bbs team land` runs twice: the first opens the phase's pull request, phase QA
  runs on that commit in the phase worktree, and the second merges it. So the
  next phase opens once QA passed and the merge is in, and nothing unverified
  reaches the base others share. A fix before the merge goes on top in the same
  pull request (`integrate`, `land`); after it, in one of its own. Under `ask`
  the second `land` names the pull request a person merges, and runs again
  after that.
- **release** finds base pushed already, and releases it with the owner's yes.

With a block and no pull request, work lands on the local base as above, after
`check`; under `land: ask`, `bbs team land` also needs the person's yes
(`--approved "<their words>"`).

## Two branches

A repo may land work on one branch (base, usually `develop`) and run another
(production, usually `main`). Everything above is unchanged. Only `release`
moves code between them:

- **Release**: base at a frozen commit → `release/<version>` → staging, when
  there is one → pull request into production, merge commit → tag → production
  merged back into base.
- **Hotfix**: the same path cut from production, with only the fix and no staging.

Production only ever receives those merges. The steps, gates and recovery are in
[two-branch release](../skills/release/references/two-branch.md); the branch names are
in the `delivery` block, else in the repo's release profile.
