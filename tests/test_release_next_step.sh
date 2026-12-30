#!/usr/bin/env bash
# tests/test_release_next_step.sh — the two-branch release's next_step.py, run
# against real throwaway git remotes and a fake `gh`. An interrupted release
# must resume at the missing step: no pull request opened or merged before the
# gates passed at that head, no second merge, no second or moved tag.
set -u

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SCRIPT="$ROOT/.claude/skills/release/scripts/next_step.py"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
export GIT_CONFIG_GLOBAL="$TMP/gitconfig" GIT_CONFIG_NOSYSTEM=1
git config --global user.name t; git config --global user.email t@example.com
git config --global init.defaultBranch main; git config --global advice.detachedHead false

mkdir "$TMP/bin"
cat > "$TMP/bin/gh" <<'GH'
#!/usr/bin/env bash
[ "$1 $2" = "pr list" ] || { echo "unexpected gh $*" >&2; exit 1; }
cat "$GH_PRS"
GH
chmod +x "$TMP/bin/gh"
export PATH="$TMP/bin:$PATH" GH_PRS="$TMP/prs.json"

fail=0 n=0
V=1.1.0 B=release/1.1.0
expect() { # name, wanted step, extra flags...
  local name="$1" want="$2" got; shift 2
  got="$(ask "$@")"
  if [ "$got" = "$want" ]; then echo "ok $name"; else echo "FAIL $name: want $want, got $got: $(cat "$TMP/out" "$TMP/err")"; fail=1; fi
}
ask() {
  python3 "$SCRIPT" --version $V --tag v$V --work develop --production main \
    --version-file VERSION --record "$TMP/record.md" --repo o/r "$@" >"$TMP/out" 2>"$TMP/err"
  local rc=$?
  [ $rc -eq 2 ] && { echo unreadable; return; }
  local s; s="$(sed -n 's/^ "step": "\(.*\)",$/\1/p' "$TMP/out")"
  if [ "$s" = stop ] && [ $rc -ne 1 ]; then echo "stop-with-rc-$rc"; else echo "$s"; fi
}
is() { if grep -q "$2" "$TMP/out"; then echo "ok $1"; else echo "FAIL $1: $(cat "$TMP/out")"; fail=1; fi; }
same() { if [ "$2" = "$3" ]; then echo "ok $1"; else echo "FAIL $1: '$2' != '$3'"; fail=1; fi; }

commit() { echo "$1" >> "$1.txt"; git add -A; git commit -qm "$1"; }
fresh() { # main at v1.0.0, develop two commits ahead, the first one frozen
  n=$((n + 1)); rm -f "$TMP/record.md"; echo '[]' > "$GH_PRS"
  git init -q --bare "$TMP/r$n.git"; git clone -q "$TMP/r$n.git" "$TMP/w$n" 2>/dev/null; cd "$TMP/w$n" || exit 1
  echo 1.0.0 > VERSION; commit base; git tag v1.0.0
  git push -q origin main v1.0.0 main:staging
  git checkout -qb develop; commit feature; FROZEN="$(git rev-parse HEAD)"; commit later
  git push -q origin develop
  V=1.1.0 B=release/1.1.0
}
cut() { git checkout -qB "$B" "$1"; git push -q origin "$B"; }
hotfix_cut() { V=1.0.1 B=release/1.0.1; cut origin/main; commit fix; git push -q origin "$B"; }
write_version() { # kind, source
  echo $V > VERSION; git add -A
  git commit -qm "chore(release): $V" -m "Release-Version: $V
Release-Kind: $1
Release-Source: $2"
  git push -q origin "$B"
}
head_sha() { git ls-remote origin "refs/heads/$1" | cut_f1; }
cut_f1() { command cut -f1; }
verified() { echo "- Verified: $(head_sha "$B")" >> "$TMP/record.md"; }
staged() { echo "- Staged: $(head_sha "$B")" >> "$TMP/record.md"; }
stage() {
  git fetch -q origin
  git push -q origin "$(git commit-tree "origin/$B^{tree}" -p origin/staging -p "origin/$B" -m "stage $V"):refs/heads/staging"
}
pr() { # STATE [merge sha]
  local m=null; [ $# -gt 1 ] && m="{\"oid\":\"$2\"}"
  echo "[{\"number\":7,\"state\":\"$1\",\"url\":\"u\",\"mergeCommit\":$m,\"isCrossRepository\":false}]" > "$GH_PRS"
}
merge_pr() {
  git fetch -q origin; git checkout -q --detach origin/main
  git merge -q --no-ff -m "Merge $B" "origin/$B"; M="$(git rev-parse HEAD)"
  git push -q origin HEAD:refs/heads/main; pr MERGED "$M"
}
bring_back() {
  git fetch -q origin; git checkout -q --detach origin/develop
  git merge -q --no-ff -m "Bring main back" origin/main; git push -q origin HEAD:refs/heads/develop
}

# A release branch that is not ready, with no pull request and with one already open.
not_ready() { # none|OPEN
  local state="$1"
  open() { [ $state = none ] || pr $state; }
  S="--staging staging --source"

  fresh; cut "$FROZEN"; open
  expect "no version commit ($state)" write_version $S "$FROZEN"
  is "fresh branch is standard ($state)" '"kind": "standard"'
  write_version standard "$FROZEN"
  expect "not verified ($state)" verify $S "$FROZEN"
  echo "- Verified: none" > "$TMP/record.md"
  expect "failed check ($state)" verify $S "$FROZEN"
  verified
  expect "not staged ($state)" stage $S "$FROZEN"
  staged
  expect "staged on record only ($state)" stage $S "$FROZEN"
  stage; echo "- Staged: none" >> "$TMP/record.md"
  expect "on staging, trial not passed ($state)" stage $S "$FROZEN"
  staged
  [ $state = none ] && want=open_pr || want=merge_pr
  expect "every gate passed ($state)" $want $S "$FROZEN"

  git checkout -q "$B"; commit late-fix; git push -q origin "$B"
  expect "a new commit voids the check ($state)" verify $S "$FROZEN"
  verified
  expect "a new commit voids the trial ($state)" stage $S "$FROZEN"
  stage
  expect "trial passed at an older commit ($state)" stage $S "$FROZEN"
  rm "$TMP/record.md"
  expect "lost record ($state)" verify $S "$FROZEN"
  git checkout -q "$B"; echo 1.1.01 > VERSION; commit wrong-version; git push -q origin "$B"; verified
  expect "version file disagrees ($state)" write_version $S "$FROZEN"

  # A hotfix interrupted before, then after its version commit.
  fresh; hotfix_cut; open
  expect "hotfix resumed before its version commit ($state)" write_version --staging staging
  is "hotfix known by its cut ($state)" '"kind": "hotfix"'
  write_version hotfix "$(git rev-parse origin/main)"
  expect "hotfix not verified ($state)" verify --staging staging
  is "hotfix known by its commit ($state)" '"kind": "hotfix"'
  verified
  expect "hotfix skips staging ($state)" $want --staging staging
}

# Which kind: any disagreement stops, because a hotfix skips staging.
kinds() {
fresh; cut "$FROZEN"
expect "standard called a hotfix" stop --staging staging --kind hotfix
write_version hotfix "$(git rev-parse origin/main)"; verified
expect "commit says hotfix, cut from develop" stop --staging staging
fresh; hotfix_cut
expect "hotfix called standard" stop --kind standard
fresh; cut "$FROZEN"; write_version standard 0000000
expect "source that does not exist" stop
fresh; cut origin/develop
expect "cut at the work tip, frozen there" write_version --source "$(git rev-parse origin/develop)"
fresh; cut "$FROZEN"
expect "not cut at the frozen commit" stop --source "$(git rev-parse origin/develop)"
}

starting() {
fresh
expect "standard cut" cut --source "$FROZEN"; is "cuts at the frozen commit" "\"at\": \"$FROZEN\""
expect "hotfix cut" cut --kind hotfix; is "cuts at production" "\"at\": \"$(git rev-parse origin/main)\""
expect "nothing frozen" stop
expect "frozen commit already out" stop --source "$(git rev-parse origin/main)"
expect "staging branch missing" unreadable --staging nowhere --source "$FROZEN"
expect "same branch twice" unreadable --work main --source "$FROZEN"
pr CLOSED
expect "pull request closed by a person" stop --source "$FROZEN"
}

# Whole paths, interrupted after every step. Production moves in the middle.
finish() { # name, flags...
  local name="$1"; shift
  expect "$name: open" open_pr "$@"; pr OPEN
  expect "$name: merge" merge_pr "$@"; merge_pr
  expect "$name: merged, not tagged" tag "$@"
  is "$name: kind after the merge" "\"kind\": \"$KIND\""
  is "$name: tag the merge" "\"merge\": \"$M\""
  mv "$TMP/record.md" "$TMP/kept"
  expect "$name: merged, record lost" verify_merge "$@"
  echo "Verified: $M" > "$TMP/record.md"
  expect "$name: merge itself verified" tag "$@"
  mv "$TMP/kept" "$TMP/record.md"
  git push -q origin ":refs/heads/$B"
  expect "$name: branch deleted after the merge" tag "$@"
  git tag "v$V" "$M"
  expect "$name: tag made, not pushed" tag "$@"
  git push -q origin "v$V"
  expect "$name: tagged, not back" bring_back "$@"
  bring_back
  expect "$name: done" verify_published "$@"
  same "$name: one tag" 1 "$(git ls-remote --tags origin "v$V" | wc -l | tr -d ' ')"
  git fetch -q origin
  same "$name: develop holds main" 0 "$(git rev-list --count origin/main ^origin/develop)"
}

standard_path() {
fresh; KIND=standard; cut "$FROZEN"; write_version standard "$FROZEN"; verified
finish standard --source "$FROZEN"
same "later work stayed out" "" "$(git ls-tree --name-only origin/main later.txt)"
}

hotfix_and_staging_path() {
fresh; cut "$FROZEN"; write_version standard "$FROZEN"; verified; stage; staged; pr OPEN
expect "ready before the hotfix" merge_pr --staging staging
KEEP="$(cat "$GH_PRS")"; cp "$TMP/record.md" "$TMP/standard.md"; : > "$TMP/record.md"; echo '[]' > "$GH_PRS"
KIND=hotfix; hotfix_cut; write_version hotfix "$(git rev-parse origin/main)"; verified
finish hotfix --staging staging
V=1.1.0 B=release/1.1.0; cp "$TMP/standard.md" "$TMP/record.md"; echo "$KEEP" > "$GH_PRS"
expect "production moved" merge_production --staging staging
git checkout -q "$B"; git merge -q -X ours -m "Merge main" origin/main; git push -q origin "$B"
expect "production merged in, checks void" verify --staging staging
verified; stage; staged; echo '[]' > "$GH_PRS"; KIND=standard
finish staging --staging staging
same "the hotfix is still there" fix.txt "$(git ls-tree --name-only origin/main fix.txt)"
}

# Content that changed in the merge, and tags in the wrong place.
wrong_place() {
fresh; cut "$FROZEN"; write_version standard "$FROZEN"; verified
git checkout -q --detach origin/main; commit direct; git push -q origin HEAD:refs/heads/main
merge_pr
expect "merge holds something unchecked" verify_merge
git tag v$V "$FROZEN"; verified; echo "Verified: $M" >> "$TMP/record.md"
expect "local tag elsewhere" stop
git push -q origin v$V
expect "pushed tag elsewhere" stop
echo '[]' > "$GH_PRS"
expect "tag without a merged pull request" stop
}

# Each group has its own repositories, so they run side by side.
group() {
  local dir="$TMP/$1$2"; mkdir "$dir"
  ( TMP="$dir"; export GH_PRS="$TMP/prs.json"; "$1" $2; exit $fail ) >"$dir.log" 2>&1
}
pids=()
for g in "not_ready none" "not_ready OPEN" "kinds " "starting " "standard_path " "hotfix_and_staging_path " "wrong_place "; do
  group ${g% *} "${g#* }" & pids+=($!)
done
for p in "${pids[@]}"; do wait "$p" || fail=1; done
cat "$TMP"/*.log
[ $fail -eq 0 ] && echo "release next step: ok"
exit $fail
