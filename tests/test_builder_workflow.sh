#!/usr/bin/env bash
# tests/test_builder_workflow.sh — regression guards for the builder
# and new workflows, autopilot's built-in workflows.
#
# The workflow is prose, so refactors can silently drop load-bearing
# lines (this happened to the readiness gate in v1.47.0). Pin:
#   1. The workflow file exists and passes `bbs autopilot lint-workflow`.
#   2. It has a **Final status** block with a STATUS line, a BUILT VERDICT
#      line, and a NEXT line.
#   3. Builder keeps only one-ticket modes and leaves all branch/worktree and
#      decomposed-parent ownership to foreman.
#   4. It runs review-pr in the current autopilot session,
#      then persist the QA verdict the PR gate reads.
#   5. `bbs autopilot snapshot --json` reports a committed non-base branch
#      in verify mode — needs a real origin, which the eval-set fixtures lack.

set -u
SCRIPT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
WF_DIR="$SCRIPT_DIR/.claude/skills/autopilot/workflows"
BBS_AUTOPILOT="$SCRIPT_DIR/bbs"
AUTOPILOT_SKILL="$SCRIPT_DIR/.claude/skills/autopilot/SKILL.md"
AUTOPILOT_INIT="$SCRIPT_DIR/.claude/skills/autopilot/references/init.md"
AUTOPILOT_GATES="$SCRIPT_DIR/.claude/skills/autopilot/references/gates.md"
[ -x "$BBS_AUTOPILOT" ] || { echo "FAIL: $BBS_AUTOPILOT not executable" >&2; exit 1; }

PASS=0
FAIL=0
FAIL_NAMES=()
ok()   { PASS=$((PASS + 1)); printf '  \033[0;32mok\033[0m  %s\n' "$1"; }
fail() { FAIL=$((FAIL + 1)); FAIL_NAMES+=("$1"); printf '  \033[0;31mFAIL\033[0m  %s\n' "$1"; [ $# -gt 1 ] && printf '        %s\n' "$2"; }

# ── existence + lint + final-status skeleton ────────────────────────

check_workflow() {  # $1=name $2=verdict-vocab regex (matched on the VERDICT line)
  local name="$1" vocab="$2" f="$WF_DIR/$1.md"
  [ -f "$f" ] || { fail "$name-exists" "missing $f"; return; }
  ok "$name-exists"

  if "$BBS_AUTOPILOT" autopilot lint-workflow "$f" >/dev/null 2>&1; then
    ok "$name-lint"
  else
    fail "$name-lint" "$("$BBS_AUTOPILOT" autopilot lint-workflow "$f" 2>&1 | head -3)"
  fi

  if grep -q '^\*\*Final status\*\*' "$f" \
     && grep -q '^STATUS: ' "$f" \
     && grep -q '^NEXT: ' "$f"; then
    ok "$name-final-status-block"
  else
    fail "$name-final-status-block"
  fi

  if grep -q "^VERDICT: $vocab\$" "$f"; then
    ok "$name-verdict-vocabulary"
  else
    fail "$name-verdict-vocabulary" "expected 'VERDICT: $vocab', got: $(grep '^VERDICT:' "$f" | head -1)"
  fi
}

check_workflow builder 'BUILT'
check_workflow new 'PROTOTYPE_READY | PROJECT_READY'
check_workflow market 'MARKET_READY | MARKET_LIVE | MARKET_DECIDED'

# ── new: project start ──────────────────────────────────────────────
# The promises a first-time, non-technical user relies on: an empty checkout
# routes here, the human is asked once about the product, nothing that costs
# money is created, and the one commit autopilot makes is bounded.
N="$WF_DIR/new.md"
if grep -q 'checkout holds no project' "$AUTOPILOT_INIT" \
   && grep -q 'there on its own' "$AUTOPILOT_INIT" \
   && grep -q '^| `docs/REQUIREMENT.md` with requirement IDs | idea |' "$N"; then
  ok "new-routes-from-empty-checkout"
else
  fail "new-routes-from-empty-checkout"
fi

if grep -q 'Production is prepared, never provisioned' "$N" \
   && grep -q '`--no-verify` is never used' "$N" \
   && grep -q 'Product checkpoint' "$N" \
   && grep -q 'owner-language.md' "$N"; then
  ok "new-asks-once-and-spends-nothing"
else
  fail "new-asks-once-and-spends-nothing"
fi

if grep -q 'only when this run started from a repository with no project' "$N" \
   && grep -q 'Never push, add a remote or tag' "$N" \
   && grep -q "the \`new\` workflow's one skeleton commit" "$AUTOPILOT_SKILL" \
   && grep -q 'verification.md' "$N" \
   && grep -q 'readiness --action review --json' "$N"; then
  ok "new-skeleton-commit-is-bounded"
else
  fail "new-skeleton-commit-is-bounded"
fi

if grep -q 'docs/BACKLOG.md' "$N" && grep -q 'docs/BACKLOG.md' "$WF_DIR/builder.md"; then
  ok "backlog-links-new-to-builder"
else
  fail "backlog-links-new-to-builder"
fi

# ── market: show the prototype before building ──────────────────────
# The prototype half ends the run, approval survives the ticket, and nothing
# reaches the public or a platform without the owner.
M="$WF_DIR/market.md"
NEXT_STEP="$(dirname "$AUTOPILOT_SKILL")/references/next-step.md"
if grep -q 'Ask at most three questions' "$N" \
   && grep -q 'Show it first ends the run here' "$N" \
   && grep -q 'write `Prototype approved: <date>` into `docs/REQUIREMENT.md`' "$N" \
   && grep -q 'Prototype approved:' "$NEXT_STEP"; then
  ok "new-stops-at-the-approved-prototype"
else
  fail "new-stops-at-the-approved-prototype"
fi

if grep -q 'never publishes: leave the round ready' "$M" \
   && grep -q 'The owner posts' "$M" \
   && grep -q 'written before anything is public' "$M" \
   && grep -q 'Never move the rule to fit the numbers' "$M"; then
  ok "market-publishes-only-on-a-yes-and-judges-by-the-rule"
else
  fail "market-publishes-only-on-a-yes-and-judges-by-the-rule"
fi

if grep -q 'references/next-step.md' "$AUTOPILOT_INIT" \
   && grep -q '| `market`' "$NEXT_STEP" \
   && grep -q 'docs/BACKLOG.md` with an unticked item | `builder`' "$NEXT_STEP"; then
  ok "bare-autopilot-does-the-next-step"
else
  fail "bare-autopilot-does-the-next-step"
fi

# ── builder mode table + verbatim branch constructions ──────────────

B="$WF_DIR/builder.md"
if grep -q '^| \*\*child\*\*' "$B" \
   && grep -q '^| \*\*implement\*\*' "$B" \
   && grep -q '^| \*\*build\*\*' "$B" \
   && grep -q '^| \*\*verify\*\*' "$B"; then
  ok "builder-mode-table"
else
  fail "builder-mode-table"
fi

# Cross-repo tasks: siblings resolve via RELATED_* in .babysit/.env, and the
# handoff must name every touched repo. The only cross-repo handoff surface
# in the pack — keep it pinned.
if grep -q "RELATED_" "$B" \
   && grep -q 'every touched repo' "$B"; then
  ok "builder-cross-repo"
else
  fail "builder-cross-repo"
fi

if ! grep -q 'CHILD_BRANCH=' "$B" \
   && grep -q 'worktree Team prepared' "$B"; then
  ok "builder-has-no-topology"
else
  fail "builder-has-no-topology"
fi

# ── review execution boundary + persisted QA verdict ────────────────

if grep -q 'gate is ever dispatched to a child, a second session, or an external process' "$AUTOPILOT_SKILL" \
   && grep -q 'creates nested delegation' "$AUTOPILOT_GATES"; then
  ok "review-pr-stays-in-current-session"
else
  fail "review-pr-stays-in-current-session"
fi

# The design checkpoint is one approval question on every harness; nobody
# is asked to paste a `/goal` block, and an approved run builds in the same turn.
if grep -q '^### Design approval' "$AUTOPILOT_SKILL" \
   && grep -q 'a question, never a block to paste' "$AUTOPILOT_SKILL" \
   && grep -q 'Autopilot never asks anyone to paste or type `/goal`' "$AUTOPILOT_SKILL" \
   && grep -q 'design_approved true' "$AUTOPILOT_SKILL" \
   && grep -q 'loop in the same turn, as Autonomous entry steps 2–3' "$AUTOPILOT_SKILL" \
   && grep -q 'no question; enter the work loop' "$AUTOPILOT_SKILL" \
   && ! grep -q 'Copy the block below' "$AUTOPILOT_SKILL"; then
  ok "design-approval-is-a-question"
else
  fail "design-approval-is-a-question"
fi

# --auto is the no-human entry: no approval question, the agent arms its own goal
# only through a tool it actually has, and otherwise just keeps working.
if grep -q '### Autonomous entry (`--auto`)' "$AUTOPILOT_SKILL" \
   && grep -q 'Never ask for design approval or stop to wait for one' "$AUTOPILOT_SKILL" \
   && grep -q 'its own tool list' "$AUTOPILOT_SKILL" \
   && grep -q 'never ask anyone to type it' "$AUTOPILOT_SKILL" \
   && grep -q 'enter the work loop directly in this session' "$AUTOPILOT_SKILL" \
   && grep -q 'set-pointer' "$AUTOPILOT_SKILL" \
   && grep -q 'invokes autopilot with' "$SCRIPT_DIR/.claude/skills/team/references/topology.md"; then
  ok "auto-entry-asks-nothing"
else
  fail "auto-entry-asks-nothing"
fi

for name in builder; do
  if grep -q 'review-pr' "$WF_DIR/$name.md" \
     && grep -q 'current autopilot session' "$WF_DIR/$name.md"; then
    ok "$name-runs-review-in-current-session"
  else
    fail "$name-runs-review-in-current-session"
  fi

  if grep -q 'verification begin --gate qa\|--gate qa`' "$WF_DIR/$name.md" \
     && ! grep -q 'set-verdict --skill qa' "$WF_DIR/$name.md"; then
    ok "$name-records-qa-gate"
  else
    fail "$name-records-qa-gate"
  fi

  if grep -q 'verification begin --gate review-pr' "$WF_DIR/$name.md" \
     && ! grep -q 'set-verdict --skill review-pr' "$WF_DIR/$name.md" \
     && grep -q 'readiness --action review --json' "$WF_DIR/$name.md"; then
    ok "$name-enforces-final-production-gates"
  else
    fail "$name-enforces-final-production-gates"
  fi
done

# ── snapshot reports commits-ahead as verify mode ────────────
# Needs origin/<base> to exist: build a repo with a bare origin, push main,
# then commit on a feat branch without pushing.

T="$(mktemp -d)"
(
  export PATH="$SCRIPT_DIR:$PATH"
  # Isolate from the developer's ~/.babysit config (base_branch override
  # would shadow the origin/HEAD → main fallback under test).
  export HOME="$T/home"; mkdir -p "$HOME"
  git init -q --bare "$T/origin.git"
  git init -q "$T/repo"; cd "$T/repo"
  git -c user.email=t@t -c user.name=t commit --allow-empty -q -m init
  git branch -M main
  git remote add origin "$T/origin.git"
  git push -q origin main
  git checkout -q -b feat/bs-verify-1_scratch
  echo x > f.txt; git add f.txt
  git -c user.email=t@t -c user.name=t commit -q -m "feat: work"
  out="$("$BBS_AUTOPILOT" autopilot snapshot --json 2>/dev/null)"
  printf '%s\n' "$out" | jq -e '.ok and .data.run.mode == "verify"' >/dev/null \
    || { echo "no verify-mode route; got:"; printf '%s\n' "$out" | head -20; exit 1; }
) && ok "snapshot-reports-verify-mode" || fail "snapshot-reports-verify-mode"
rm -rf "$T"

# Snapshot is the single mode reader: child > project > plan > requirement.
route_mode_test() {
  local label="$1" ticket="$2" expect="$3"; shift 3
  local seed="$1"
  local D; D="$(mktemp -d)"
  (
    export PATH="$SCRIPT_DIR:$PATH"
    export HOME="$D/home"; mkdir -p "$HOME"
    git init -q "$D/repo"; cd "$D/repo"
    git -c user.email=t@t -c user.name=t commit --allow-empty -q -m init
    git checkout -q -b "feat/${ticket}_scratch"
    "$seed"
    out="$(bbs autopilot snapshot --json 2>/dev/null)"
    printf '%s\n' "$out" | jq -e --arg mode "$expect" '.ok and .data.run.mode == $mode' >/dev/null \
      || { echo "expected '$expect'; got:"; printf '%s\n' "$out" | head -c 2000; exit 1; }
  ) && ok "snapshot-reports-$label" || fail "snapshot-reports-$label"
  rm -rf "$D"
}
seed_sub_ticket()  { bbs ticket init --origin-type sub_ticket >/dev/null 2>&1; }
seed_manifest()    { bbs ticket init >/dev/null 2>&1; local m; m="$(bbs ticket path manifest --write 2>/dev/null)"; [ -n "$m" ] && echo "# manifest" > "$m"; }
seed_team_manifest() { seed_manifest; bbs ticket assign fm-lead >/dev/null 2>&1; }
seed_own_manifest() { seed_manifest; local p; p="$(bbs ticket path plan --write 2>/dev/null)"; [ -n "$p" ] && echo "# plan" > "$p"; }
seed_plan()        { bbs ticket init >/dev/null 2>&1; local p; p="$(bbs ticket path plan --write 2>/dev/null)"; [ -n "$p" ] && echo "# plan" > "$p"; }
seed_requirement() { bbs ticket init >/dev/null 2>&1; local r; r="$(bbs ticket path requirement --write 2>/dev/null)"; [ -n "$r" ] && echo "# req" > "$r"; }

route_mode_test child       bs-child-1  'child'       seed_sub_ticket
route_mode_test project     bs-orch-1   'orchestrate' seed_team_manifest
# A manifest no team owns stays autopilot's: its rows are milestones.
route_mode_test own-manifest bs-own-1   'implement'   seed_own_manifest
route_mode_test implement   bs-impl-1   'implement'   seed_plan
route_mode_test build       bs-build-1  'build'       seed_requirement

echo
if [ "$FAIL" -eq 0 ]; then
  printf '\033[0;32mPASS\033[0m  %d checks\n' "$PASS"
  exit 0
else
  printf '\033[0;31mFAIL\033[0m  %d/%d checks failed: %s\n' "$FAIL" "$((PASS + FAIL))" "${FAIL_NAMES[*]}"
  exit 1
fi
