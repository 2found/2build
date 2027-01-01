#!/usr/bin/env bash
# `bbs delivery` end to end with the real binary, in a repository of its own on
# a fake GitHub (tests/fixtures/fake-gh): write the block, land it, and see the
# hook, a ticket's worktree and the next change follow it.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BBS="$ROOT/bbs"
[ -x "$BBS" ] || { echo "build it first: go build -o bbs ./cmd/bbs"; exit 1; }
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
export HOME="$WORK/home" BABYSIT_HOME="$WORK/home/.babysit" BABYSIT_STATE_DIR="$WORK/home/.babysit"
export FAKE_GH="$WORK/github" PATH="$ROOT/tests/fixtures/fake-gh:$ROOT:$PATH"
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.com GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.com
unset BBS_BASE_BRANCH BABYSIT_TICKET SOOT_FACTORY_JOB ORCA_TERMINAL_HANDLE
mkdir -p "$HOME" "$FAKE_GH"
fail() { echo "FAIL: $*"; exit 1; }
has() { printf '%s' "$1" | grep -qF -- "$2" || fail "expected \"$2\" in: $1"; }
rules() { printf '{"session_id":"s","hook_event_name":"SessionStart","cwd":"%s"}' "$1" | "$BBS" hooks session-writer; }

git init -q --bare -b main "$FAKE_GH/origin.git"
git init -q -b main "$WORK/shop"
cd "$WORK/shop"
git config "url.$FAKE_GH/origin.git.insteadOf" https://github.com/acme/shop.git
git remote add origin https://github.com/acme/shop.git
printf '# Release\n\nBy hand.\n' > RELEASE.md
git add . && git commit -qm first && git branch develop
git push -q origin main develop && git remote set-head origin main

# No block: the rules are the plain ones and base is the default branch.
[ "$(rules "$PWD")" = "$(rules "$WORK")" ] || fail "a repository without a block got more rules"
[ "$("$BBS" autopilot base-branch)" = main ] || fail "base without a block"

# The block is written on a branch and lands like any change.
git switch -qc chore/delivery develop
has "$("$BBS" delivery init --check 'test ! -e broken')" "flow: develop"
"$BBS" delivery check >/dev/null
has "$("$BBS" delivery show)" "counts once it is on develop"
grep -q '^By hand\.$' RELEASE.md || fail "init lost the prose"
git commit -qam "chore: how work lands"
"$BBS" delivery land 2>/dev/null && fail "landed by a block that is not in force"
git push -q origin chore/delivery:develop && git fetch -q origin

# It is in force from develop, before the default branch has it.
has "$("$BBS" delivery show)" "RELEASE.md of origin/develop"
[ "$("$BBS" autopilot base-branch)" = develop ] || fail "base from the block"
has "$(rules "$PWD")" "Start from origin/develop"

# A ticket's worktree starts from GitHub's develop, not from a stale local one.
OUT="$("$BBS" ticket ensure --mode=worktree --slug-hint "add x" --from-input "add x" 2>"$WORK/err")" || { cat "$WORK/err"; fail ensure; }
WT="$(printf '%s\n' "$OUT" | sed -n 's/^WORKTREE=//p')"
[ "$(git -C "$WT" rev-parse HEAD)" = "$(git rev-parse origin/develop)" ] || fail "the worktree starts elsewhere"

# Another agent loosens the checks on its own branch: they still run.
MAIN="$PWD" BRANCH="$(git -C "$WT" branch --show-current)"
cd "$WT"
sed -i.bak "s/test ! -e broken/true/" RELEASE.md && rm RELEASE.md.bak
touch broken && git add . && git commit -qm "feat: x"
OUT="$("$BBS" delivery land 2>&1)" && fail "landed past a failing check"
has "$OUT" "check failed: test ! -e broken"
[ ! -e "$FAKE_GH/pulls.json" ] || fail "opened a pull request for work that fails its checks"
git checkout -q origin/develop -- RELEASE.md
git rm -qf broken && echo x > x.txt && git add . && git commit -qm "feat: x works"
OUT="$("$BBS" delivery land --title "feat: x" 2>&1)" || fail "$OUT"
has "$OUT" "LANDED=https://github.com/acme/shop/pull/1"
# Merged: the worktree and its branch are gone from this machine.
cd "$MAIN"
[ ! -e "$WT" ] || fail "the merged worktree stayed"
! git show-ref -q "refs/heads/$BRANCH" || fail "its branch stayed"
[ "$(git -C "$FAKE_GH/origin.git" log -1 --format=%s develop)" = "feat: x (#1)" ] || fail "not one commit on develop"
[ "$(git -C "$FAKE_GH/origin.git" rev-parse main)" = "$(git rev-parse origin/main)" ] || fail "production moved"

# An invalid block stops what moves work, and says which field.
cd "$WORK/shop"
git switch -q develop && git merge -q --ff-only origin/develop
sed -i.bak "s/land:/lnad:/; s/  flow: develop/  flow: develop\n  lnad: ask/" RELEASE.md && rm RELEASE.md.bak
"$BBS" delivery check 2>"$WORK/err" && fail "check passed a typo"
has "$(cat "$WORK/err")" "delivery.lnad is not a known setting"
git commit -qam typo && git push -q origin develop
has "$(rules "$PWD")" "delivery.lnad is not a known setting"
"$BBS" autopilot base-branch 2>/dev/null && fail "base-branch hid an invalid block"
"$BBS" ticket ensure --mode=worktree --slug-hint y --from-input y >/dev/null 2>"$WORK/err" && fail "cut a worktree over an invalid block"
has "$(cat "$WORK/err")" "delivery.lnad"

echo "PASS bbs delivery"
