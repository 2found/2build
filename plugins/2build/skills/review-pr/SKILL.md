---
name: review-pr
description: Review code before it lands — the current branch, working diff, or a GitHub pull request. Use when asked to review a PR/diff/change, run a code review, do a pre-merge or pre-commit check, hunt for bugs, or gate a change before landing. Surfaces correctness bugs, removed behavior, cross-file breakage, security, performance, and cleanup, then verifies each candidate before reporting. Effort levels low|medium|high|xhigh|max (default medium; only an explicit human request runs above medium); --fix applies findings to the working tree, --comment posts inline PR comments. Claude Code /code-review pipeline with babysit semantic-decision integration.
---

> **Prerequisite — the `bbs` CLI.** Every command below shells out to `bbs`.
> Install it first: `brew install 2found/2build/bbs` (macOS/Linux), the release
> tarball on Linux, or WSL/Git-Bash on Windows (no Windows binary is published);
> `go run ./cmd/bbs setup` from a checkout works on any OS. Without `bbs` the
> skill reports `BBS_DEGRADED` and stops.

# review-pr

Review one diff, verify every candidate, report. The prompt text is in
[prompt.md](references/prompt.md); after a compaction re-read this file and it.

## Rules that hold at every level
- Assemble the prompt from its fragments and send it **word for word**: never
  paraphrase, summarize, reorder or "improve" it. The strings are tuned.
- The skill runs in the session that called it. From medium up it launches exactly
  three subagents (`F0n`): two finders in one message, then one verifier for the
  whole candidate list. low launches none. Never one per angle or per candidate, and
  never fewer: upstream's one-per-angle fan-out re-reads the same files up to 56
  times, and a missing finder or vote is a missed bug.
- From medium up every reported finding was verified: CONFIRMED or PLAUSIBLE. REFUTED
  needs cited disproof.
- **Effort is capped at `medium`** unless the human typed the level themselves
  (`/bbs:review-pr high`): workflows, team specs and skills never pass `high`,
  `xhigh` or `max`.
- An unresolved material finding blocks (`STATUS: BLOCKED`); minor residuals are
  `DONE_WITH_CONCERNS`. Verdict: `PASS`, `FINDINGS(<N>)` or `FIXED(<N>)`.
- With a ticket, the caller records the gate
  ([verification.md](../autopilot/references/verification.md)); this skill never
  writes a verdict. Shared refs (`../../shared/*.md`) are filesystem paths beside this skill's directory, so read them by path, not as `skill://`.

## How to execute
1. Resolve the effort level and flags from the invocation (§0).
2. Take that level's template from prompt.md §2 and expand every `<…>` reference
   into the matching fragment from its §1, plus its §3 appendix for each flag set.
3. For medium effort and above append §4 and §5 below; low keeps its two-turn
   hunk-only contract.
4. Send the assembled prompt.

## 0. Routing

Argument grammar: `[low|medium|high|xhigh|max] [--fix] [--comment] [--plan <plan.md>] [<target>]`

1. Parse `--comment` / `--fix` / `--plan <path>`. Without `--plan`, use
   `bbs ticket path plan --read` when it resolves an existing file (a ticket
   checkout); with neither, the Plan conformance angle is skipped. The first token
   is the level if it matches a known level name; everything after it is the
   free-form `target` (a PR number, branch name, or file path to review instead of
   the diff).
2. No level given → the session effort level, capped at `medium`; if undefined →
   `medium`.

| level | pipeline |
|---|---|
| low | `1 diff pass → no verify → ≤4 findings` |
| medium | `2 finders (3+5 angles) × 6 candidates → 1 batch verifier → ≤8 findings` (precision) |
| high | `2 finders (3+5 angles) × 6 candidates → 1 batch verifier (recall-biased) → ≤10 findings` (recall) |
| xhigh | `2 finders (5+5 angles) × 8 candidates → 1 batch verifier + sweep → ≤15 findings` (recall) |
| max | same as xhigh; only the API reasoning effort differs, not the fan-out |

## 4. Babysit decision adapter (medium and above)

Append this policy after the level template and flag appendices:

```text
At each verifier's verdict selection, read ../semantic-decision/SKILL.md.
After independently checking the candidate against code/callers/guards, use
kind review-finding with those citations and this effort's verdict ladder to
choose CONFIRMED/PLAUSIBLE/REFUTED. Keep verification evidence with the choice;
REFUTED without cited disproof is not allowed. This adapter
does not replace the independent verifier or change the recall posture.
When the diff touches money, auth, irreversible data, privacy or a tenant
boundary, the verifier also names the one fact the change is safe because of
("a replay never credits twice") and runs the real code against it: an existing
test that would fail without it, or a throwaway script on local data, removed
after. Report `SAFE_BECAUSE: <fact> — ran <command>: <result>`, or
`SAFE_BECAUSE: <fact> — unproven: <why>`; an unproven
fact becomes a QA case. A citation alone does not prove it.
After the mandatory phases, use kind deep-review with remaining concrete risk
and verification gaps to choose deepen/sufficient. A deepen choice adds one
focused check for the named gap; unresolved material findings still block.
Do not change user configuration or execution permissions.
```

## 5. Subagent model routing (medium and above)

Append this policy after §4. It sets only the model and reasoning effort the
subagent tool runs each subagent on; the review level (§0) is a separate
setting and does not change them. The angle prompts stay word for word. Tiers are relative to
the models the harness advertises, so the policy is harness-neutral.

```text
Subagent model routing. Launch all three subagents — the correctness
finder, the cleanup finder and the verifier (which also runs any sweep) —
on the mid tier.
The final synthesis and any --fix edits stay in this session.
mid is the tier between the smallest model the subagent tool advertises and
the top tier (Claude Code: model "sonnet"). Effort: "high" for the
correctness finder and the verifier, "medium" for the cleanup finder. Never
route above this session's model: if the session already runs at or below a
tier, inherit. When the subagent tool has no model selector, or advertises a
single model, inherit for every role. Never let routing drop a finder or a
vote: if a routed model is unavailable, rerun that subagent on the inherited
model. Pass the model and effort explicitly; never rely on a machine default
such as CLAUDE_CODE_SUBAGENT_MODEL. A launch message is not a report: start
the verifier only after both finders have reported.
```
