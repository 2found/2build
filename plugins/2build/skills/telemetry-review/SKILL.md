---
name: telemetry-review
description: Review 2factory's own telemetry, not product analytics. Use to turn ~/.babysit/analytics (skill-usage.jsonl, decisions.jsonl) into a short ticket-ready report — which skills fire and fail, whether plan-draft habitually over-sizes, where runs go BLOCKED.
disable-model-invocation: true
---

> **Prerequisite — the `bbs` CLI.** Every command below shells out to `bbs`.
> Install it first: `brew install 2found/2build/bbs` (macOS/Linux), the release
> tarball on Linux, or WSL/Git-Bash on Windows (no Windows binary is published);
> `go run ./cmd/bbs setup` from a checkout works on any OS. Without `bbs` the
> skill reports `BBS_DEGRADED` and stops.

# telemetry-review
A maintainer pass over babysit itself. Telemetry is the pack's
primary feedback channel; this skill closes the loop by reading it and emitting
tickets, not dashboards. Read-only — it never edits the pack in the same run.
## Flow
1. Locate the data: `A="${BABYSIT_ANALYTICS_DIR:-$HOME/.babysit/analytics}"`.
   Default window is the last 30 days; honor an explicit window from the
   invocation. Empty/missing files are a valid finding ("telemetry not
   flowing"), not an error.
2. Aggregate `skill-usage.jsonl`: runs / error rate / median duration per
   skill (`event:"end"` rows carry `outcome` + `duration_s`), plus the audit
   events (`skill-verdict-audit`, Hook C rows). Flag skills with error rate
   ≥25% with at least five completed runs. Under Claude Code an `end` row also
   carries `provider_usage.by_model`: tokens per thread, model and effort for
   the session while the skill ran (a nested skill counts in its caller's row
   too, so never sum across skills). Use it to compare one skill before and
   after a model or effort change, and flag an effort its skill did not set.
   Compare against the installed skill
   inventory before reporting zero usage; low usage alone is not a defect.
3. Aggregate `decisions.jsonl`. `kind:"resize"` rows → is `plan-draft`
   habitually over-sizing?
4. Find where runs die: `outcome:"error"` clusters, BLOCKED/NEEDS_CONTEXT in
   verdict audits, and tickets whose checkpoint stopped advancing (if ticket
   state is reachable). Pair `start`/`end` rows by `invocation_id` when present
   (the current runtime schema); legacy rows fall back to `(session, skill)`.
   Find **unmatched starts**, not presumed crashes. Check live session/ticket
   state and window boundaries before calling a run orphaned; separate unknown
   completion from observed failure. Pair repeated starts/ends chronologically
   rather than collapsing all invocations into one pair. Pair within the window
   only: session ids drifted in older
   history, so cross-history gross `starts − ends` is unreliable (it can even
   go negative at a window edge). A skill that emits `start` but *never* any
   `end` may indicate an instrumentation gap — report that uncertainty
   separately from confirmed run failures.
5. Emit the report: a ranked, ticket-ready list. Each item is one line of
   ticket title + one line of evidence (counts, skill names, sample ts). ≤7
   items; below that bar, say "no action needed" — an empty report is a valid
   result.
## Rules
- Evidence or it didn't happen: every item cites counts from the files, never
  impressions. Don't invent trends from <5 data points.
- Report, don't fix. Changing a skill because of a finding is the next ticket
  (usually `implement`), not this run.
- Local-only data: never send telemetry contents to an external service.
## Output
```text
STATUS: DONE | NEEDS_CONTEXT | BLOCKED
VERDICT: AUDITED
REPORT:
1. <ticket-ready title> — <evidence: counts, skills, window>
...
NEXT: <the items as tickets, per ../../shared/findings-to-tickets.md, or "no action needed">
```
