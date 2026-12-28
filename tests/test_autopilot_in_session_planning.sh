#!/usr/bin/env bash
# autopilot judges both gates in the session it was launched in and hands
# only its named subagent steps to a subagent. Task/phase routing selects the
# lead's launches; Autopilot selects no model beyond design-ui's pinned one.
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
SKILL="$ROOT/.claude/skills/autopilot/SKILL.md"
TEAM_ASSIGNMENT="$ROOT/.claude/skills/autopilot/references/team-assignment.md"
REF="$ROOT/.claude/skills/team/references/model-routing.md"
WORKFLOWS="$ROOT/.claude/skills/autopilot/workflows"
STEPS="$ROOT/.claude/skills/autopilot/references/subagent-steps.md"
GATES="$ROOT/.claude/skills/autopilot/references/gates.md"
INIT="$ROOT/.claude/skills/autopilot/references/init.md"
QA_EXECUTOR="$ROOT/.claude/skills/qa/references/executor.md"
REVIEW_PROMPT="$ROOT/.claude/skills/review-pr/references/prompt.md"

require() {
  local needle=$1 file=$2
  grep -Fq -- "$needle" "$file" || {
    echo "missing contract '$needle' in $file" >&2
    exit 1
  }
}

forbid() {
  local needle=$1 file=$2
  if grep -Fq -- "$needle" "$file"; then
    echo "stale contract '$needle' still present in $file" >&2
    exit 1
  fi
}

# --- autopilot: subagent steps; both gates stay in-session ------------------
require '### Subagent steps (`design-ui`, `plan-draft`, `investigate`, `perf-audit`, `implement`)' "$SKILL"
require '**`implement` runs in a subagent on the `flash` tier**' "$STEPS"
require '`flash` is `model: "sonnet"`, `effort: "high"`' "$STEPS"
require '.tiers.flash.<agent>' "$STEPS"
require '**Keep one implement' "$STEPS"
require 'on a machine default such as `CLAUDE_CODE_SUBAGENT_MODEL`' "$STEPS"
require 'is coded in this session: those are small edits' "$STEPS"
require 'An `implement` subagent never invokes `design-ui`:' "$STEPS"
forbid 'XS`/`S` tickets and single-milestone plans are coded in this session' "$SKILL"
forbid 'XS`/`S` tickets and single-milestone plans are coded in this session' "$STEPS"
forbid 'XS`/`S` tickets and single-milestone plans are coded in this session' "$GATES"
forbid 'XS`/`S` tickets and single-milestone plans are coded in this session' "$INIT"
forbid 'setup-project` seeds `sonnet`' "$SKILL"
forbid 'setup-project` seeds `sonnet`' "$STEPS"
forbid 'setup-project` seeds `sonnet`' "$GATES"
forbid 'setup-project` seeds `sonnet`' "$INIT"
forbid 'merge `env.CLAUDE_CODE_SUBAGENT_MODEL' "$ROOT/.claude/skills/setup-project/SKILL.md"
require 'A cold resume continues at the first milestone the' "$STEPS"
require '`design-ui` dispatches it the same way' "$STEPS"
require 'is called with the session'"'"'s own model alias' "$STEPS"
require 'SKILL.md § Subagent steps applies in' "$TEAM_ASSIGNMENT"
require '`flash`-tier subagent, an `M`/`L` plan one milestone per dispatch' "$WORKFLOWS/builder.md"
require '**`design-ui` always runs in a subagent**' "$STEPS"
require '**Design then plan: two subagents, never this session.**' "$STEPS"
require 'Code map: <path[:symbol]' "$ROOT/.claude/skills/design-ui/SKILL.md"
require 'carries a `Code map`, start from it' "$ROOT/.claude/skills/plan-draft/SKILL.md"
require '`model: "opus"`, `effort: "high"`; `flash` is' "$STEPS"
require '`effort: "high"`' "$STEPS"
require 'never from inside a `plan-draft` subagent' "$STEPS"
require '## `plan-draft`, `investigate`, `perf-audit`: decide per run' "$STEPS"
require 'There is no `--planner` flag and no per-step model' "$STEPS"
require '### Current-session gates (`review-pr`, `qa`)' "$SKILL"
require 'Both gates are judged in this session, on the session'"'"'s model' "$SKILL"
require 'Load the real `qa` skill here and own its judgment' "$GATES"
require 'evidence, never a verdict' "$SKILL"
require 'Executor mode' "$GATES"
require '**Milestone pairs.**' "$STEPS"
require 'never more than two' "$STEPS"
require '### Shards' "$QA_EXECUTOR"
require '**Milestones:**' "$ROOT/.claude/skills/plan-draft/SKILL.md"
require '# Executor mode' "$QA_EXECUTOR"
require '(references/executor.md)' "$ROOT/.claude/skills/qa/SKILL.md"
require 'Edit no code, run no git' "$QA_EXECUTOR"
require 'gate is ever dispatched to a child, a second session, or an external process' "$SKILL"
require 'bbs ticket verdict-status --skill plan-draft' "$STEPS"
require 'bbs ticket ensure --no-branch' "$INIT"
require 'BABYSIT_TICKET="$TICKET"' "$SKILL"

# --- autopilot: the delegation surface is gone ------------------------------
forbid '--planner <model>' "$SKILL"
forbid '--planner <model>' "$STEPS"
forbid '--planner <model>' "$GATES"
forbid '--planner <model>' "$INIT"
forbid '--planner-effort' "$SKILL"
forbid '--planner-effort' "$STEPS"
forbid '--planner-effort' "$GATES"
forbid '--planner-effort' "$INIT"
forbid 'planner_model' "$SKILL"
forbid 'planner_model' "$STEPS"
forbid 'planner_model' "$GATES"
forbid 'planner_model' "$INIT"
forbid 'planner_effort' "$SKILL"
forbid 'planner_effort' "$STEPS"
forbid 'planner_effort' "$GATES"
forbid 'planner_effort' "$INIT"
forbid 'OMP launch rule' "$SKILL"
forbid 'OMP launch rule' "$STEPS"
forbid 'OMP launch rule' "$GATES"
forbid 'OMP launch rule' "$INIT"
forbid 'automatic QA subagent' "$SKILL"
forbid 'automatic QA subagent' "$STEPS"
forbid 'automatic QA subagent' "$GATES"
forbid 'automatic QA subagent' "$INIT"
forbid '../references/model-routing.md' "$SKILL"
forbid '../references/model-routing.md' "$STEPS"
forbid '../references/model-routing.md' "$GATES"
forbid '../references/model-routing.md' "$INIT"
require 'Autopilot does not select a' "$STEPS"
require 'The lead owns ticket decomposition, task classification and model selection before' "$TEAM_ASSIGNMENT"
require '### Team ticket assignment' "$SKILL"
require 'independent: build against the accepted contracts' "$TEAM_ASSIGNMENT"
require 'Never implement on an unapproved plan record' "$TEAM_ASSIGNMENT"
require '**Plan approval** — every plan' "$TEAM_ASSIGNMENT"
forbid 'bbs team await' "$SKILL"
forbid 'bbs team await' "$STEPS"
forbid 'bbs team await' "$GATES"
forbid 'bbs team await' "$INIT"
require 'set-pointer deferred_heavy' "$TEAM_ASSIGNMENT"
require 'Never commit, push or open a PR' "$TEAM_ASSIGNMENT"
forbid 'may explicitly assign only' "$SKILL"
forbid 'may explicitly assign only' "$STEPS"
forbid 'may explicitly assign only' "$GATES"
forbid 'may explicitly assign only' "$INIT"
require 'report the mismatch to the lead before work' "$TEAM_ASSIGNMENT"
require 'human chooses the replacement session; Autopilot does not select another model' "$STEPS"
forbid 'model to restart the run on' "$SKILL"
forbid 'model to restart the run on' "$STEPS"
forbid 'model to restart the run on' "$GATES"
forbid 'model to restart the run on' "$INIT"
forbid 'Native subagents need no new pane' "$SKILL"
forbid 'Native subagents need no new pane' "$STEPS"
forbid 'Native subagents need no new pane' "$GATES"
forbid 'Native subagents need no new pane' "$INIT"

# --- workflows carry no "automatic QA subagent path" ------------------------
for f in "$WORKFLOWS"/*.md; do
  forbid 'automatic QA subagent' "$f"
  forbid 'automatic QA path' "$f"
done

# --- team selects one route per ticket before opening its worker -------
require '`autopilot` does not select models' "$REF"
require 'The lead splits each release phase into tickets and selects one route per ticket' "$REF"
forbid '`autopilot` routes its planner' "$REF"
require 'bbs agent detect --json' "$REF"
require 'bbs agent list --json' "$REF"
require 'New worker routes select the explicit agent first' "$REF"
require 'BBS global agent/provider/model/effort preferences' "$REF"
require 'bytes remain unchanged' "$REF"
require '`bbs config set` rejects new writes' "$REF"
require '`bbs agent resolve`' "$REF"
require '## Assignment routing' "$REF"
require 'verifies the launched agent' "$REF"
require 'came back short' "$REF"
require 'an obvious local docs/config edit' "$REF"
require 'money, auth, security, live-data or concurrency' "$REF"
require 'complexity `critical` to `hard`' "$REF"
require 'explicit ticket-specific user selection first, then a valid persisted' "$REF"
require 'config changes alone do not change it' "$REF"
require 'Legacy strong/normal routes lacking the' "$REF"
require 'An unmapped agent needs an explicit ticket route' "$REF"
require 'unknown binding needs `NEEDS_CONTEXT`' "$REF"
require '`BLOCKED` before dispatch' "$REF"
require 'Never replace a live writer' "$REF"
require 'Do not invent an OMP effort' "$REF"
require 'Standalone Autopilot runs all steps in the human-opened session' "$REF"
require 'load this routing table, recommend a tier, or change models between steps' "$REF"


# --- routing policy is CLI-owned: assert live defaults, plus the doc's
# phase-class table which stays in markdown ------------------------------
BBS_BIN_DIR="$(mktemp -d)"
POLICY_DIR="$(mktemp -d)"
trap 'rm -rf "$BBS_BIN_DIR" "$POLICY_DIR"' EXIT
( cd "$ROOT" && go build -o "$BBS_BIN_DIR/bbs" ./cmd/bbs ) || { echo "FAIL: go build" >&2; exit 1; }

require 'bbs team model' "$REF"
require 'The CLI owns complexity-to-tier routing' "$REF"

"$BBS_BIN_DIR/bbs" team model --dir "$POLICY_DIR" --json > "$BBS_BIN_DIR/policy.json"
python3 - "$REF" "$BBS_BIN_DIR/policy.json" <<'PY'
import json, sys
from pathlib import Path

policy = json.loads(Path(sys.argv[2]).read_text())


assert policy["routing"] == {
    "simple": {"normal": "flash", "critical": "flash", "design": "pro"},
    "normal": {"normal": "pro",   "critical": "flash", "design": "pro"},
    "hard":   {"normal": "pro",   "critical": "max",   "design": "max"},
}, policy["routing"]
assert policy["tiers"] == {
    "lite":  {"codex": {"model": "gpt-6-luna", "effort": "high"},
              "claude": {"model": "haiku"},
              "omp": {"model": "@smol"}},
    "flash": {"codex": {"model": "gpt-6.1-sol", "effort": "high"},
              "claude": {"model": "sonnet", "effort": "high"},
              "omp": {"model": ""}},
    "pro":   {"codex": {"model": "gpt-6.1-sol", "effort": "high"},
              "claude": {"model": "opus", "effort": "high"},
              "omp": {"model": "@slow"}},
    "max":   {"codex": {"model": "gpt-6-astra", "effort": "high"},
              "claude": {"model": "opus", "effort": "xhigh"},
              "omp": {"model": "@plan"}},
}, policy["tiers"]
assert "offload" not in policy, policy
print("foreman model policy defaults: ok")

text = Path(sys.argv[1]).read_text()
rows = [[cell.strip().strip('`') for cell in line.strip('|').split('|')]
        for line in text.splitlines() if line.startswith('|')]
phases = {r[0]: r[1] for r in rows if len(r) == 2 and r[1] in ('critical', 'normal', 'design')}
assert phases == {
    'Basic design: architecture, prototype, release-phase plan, design review': 'design',
    "Ticket worker: one session for the ticket's whole loop and every `redirect` on it": 'critical',
    'Repair of a failed ticket, or a one-ticket phase session': 'normal',
    'Mechanical re-verification of recorded checks on unchanged code': 'normal',
    'Phase integration: QA of the phase commit, cumulative criteria, then land': 'normal',
    'Consolidated heavy QA and product acceptance checks': 'normal',
    'Phase release: `release` and its hypercare': 'normal',
    'Handover fix: every in-scope feedback item, integrate, land, re-test': 'normal',
    'Finish audits, restoration and cleanup in a fresh session': 'normal',
}, phases
PY

# --- gate cost contracts: delta re-review and tiered review subagents --------
VERIFY="$ROOT/.claude/skills/autopilot/references/verification.md"
REVIEW="$ROOT/.claude/skills/review-pr/SKILL.md"
require '**Review once.** One `review-pr --fix` pass is the review gate' "$SKILL"
require 'One `review-pr --fix` pass is the review gate.' "$VERIFY"
require 'The file takes exactly these three keys' "$VERIFY"
require 'returns its ID as `data.id`' "$VERIFY"
require '## 5. Subagent model routing (medium and above)' "$REVIEW"
require 'finder, the cleanup finder and the verifier (which also runs any sweep) —' "$REVIEW"
require 'Effort: "high" for the' "$REVIEW"
require 'the verifier only after both finders have reported' "$REVIEW"
require '`model: "sonnet"`, `effort: "medium"` (it' "$GATES"
require '[waits for its report](../references/preamble.md#subagents)' "$STEPS"
require 'A launch message is not a result' "$ROOT/.claude/skills/references/preamble.md"
require '### Subagent layout (`F0n`, 2factory; medium and above)' "$REVIEW_PROMPT"
require '### 2factory angles (`F1n`: File size, Plan conformance; cleanup finder)' "$REVIEW_PROMPT"
require '[--plan <plan.md>]' "$REVIEW"
require '`review-pr --fix --plan <plan.md path>`' "$GATES"
require 'an `OVER` file the plan did not' "$STEPS"
require '**Budget.** 800 lines per hand-written source file' "$ROOT/.claude/skills/references/file-size.md"
require '../references/file-size.md' "$ROOT/.claude/skills/implement/SKILL.md"
require 'File size budget: 800 lines' "$ROOT/.claude/skills/setup-project/references/project-pointers.md"
require 'From medium up it launches exactly' "$REVIEW"
require 'Run **one verifier** with the subagent tool' "$REVIEW_PROMPT"
forbid 'Run **8 independent finder angles**' "$REVIEW"
forbid 'Run **8 independent finder angles**' "$REVIEW_PROMPT"
forbid 'Run **10 independent finder angles**' "$REVIEW"
forbid 'Run **10 independent finder angles**' "$REVIEW_PROMPT"
forbid 'Run **one more finder**' "$REVIEW"
forbid 'Run **one more finder**' "$REVIEW_PROMPT"
require '**Effort is capped at `medium`** unless the human' "$REVIEW"
require 'route above this session'"'"'s model' "$REVIEW"
require 'When the subagent tool has no model selector' "$REVIEW"

# --- what a compaction keeps ------------------------------------------------
# Claude Code re-attaches about the first 5,000 tokens of a skill, 2.7 characters
# each as measured on these files (docs/token-economics.md): a longer entry file
# loses its end. Move mode detail to references/ instead of raising this.
for name in autopilot review-pr qa team; do
  body=$(awk 'f; /^---$/ && ++n == 2 {f = 1}' "$ROOT/.claude/skills/$name/SKILL.md" | wc -c)
  [ "$body" -le 14000 ] || { echo "$name/SKILL.md body is $body bytes, over 14000" >&2; exit 1; }
done

# --- no README still advertises the removed flags ---------------------------
for f in "$ROOT"/README.md "$ROOT"/README.zh.md "$ROOT"/README.ja.md "$ROOT"/README.ko.md "$ROOT"/README.vi.md; do
  forbid '--planner' "$f"
done

echo "autopilot in-session planning contract: ok"
