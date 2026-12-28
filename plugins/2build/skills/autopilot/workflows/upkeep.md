---
workflow: upkeep
version: 1
description: One round of upkeep - find one costly thing (a flaky or slow test, dead code, an instruction that no longer holds), fix it, prove it with the same command, then review and QA. Run by hand or weekly (`bbs factory upkeep on`); finding nothing worth fixing is a valid end.
needs-state:
  requirement_md: optional
---
# upkeep
One round, one fix, one ticket. This file is the requirement: no `plan.md`, no
design and no approval (init step 4 and SKILL.md § Design approval do not
apply), and nothing waits on a person.

The ticket carries the label `upkeep` (`bbs ticket label add upkeep`); the
dashboard and the schedule read it. A scheduled round arrives with it, in a
worktree of its own, and no new one starts while that ticket is open. So every
end leaves a true status.

Never chosen, whatever it costs: product behaviour, money, auth, migrations,
dependencies. Such a finding goes into the handoff, unfixed.

Checkpoint each step with `--workflow upkeep`.

## investigate
> produces: handoff:candidates
Gather candidates and measure each with a command you can rerun:
- a flaky or slow test: failures over repeated runs, or its time;
- dead code: no caller, by search and by the compiler or linter;
- an instruction that no longer holds: a command, path or rule in `AGENTS.md`,
  `CLAUDE.md`, the docs or a skill that the tree contradicts.

Take one, the highest cost for the least risk in fixing it. Record the command
and its result before changing anything. Nothing worth it: write a handoff with
what was measured, `bbs ticket set-status done`, and end. No code changed, so
no gates. A scheduled round that changes nothing and leaves no handoff is
recorded as cancelled.

## implement
> produces: working-tree change
Fix that one thing through `implement` (SKILL.md § Subagent steps), as small as
it can be. Rerun the same command. No improvement: revert your own edits and
end as above.

## review-pr
> produces: verdict:review-pr
Run `review-pr --fix` as `builder` step 4 does.

## qa
> produces: verdict:qa
Run `qa` as `builder` steps 5–6 do, against the command's before and after.

## handoff
> produces: handoff
What was costly, the command with both results, the changed files, the findings
left alone, and the next action as a command. The fix stays in this checkout,
uncommitted, for the owner to read. `bbs ticket set-status in_review`.

End with `STATUS`, `VERDICT`, `SUMMARY` and `NEXT`.
