# Team integration mode

Read when a Task explicitly assigns a phase's integration worktree. Links resolve
against the qa skill directory.

The Task gives the worktree, detached at the phase commit `bbs team integrate`
built, plus the cumulative acceptance (every criterion of this phase, and the
earlier ones its diff touches; the rest stands on earlier phases' evidence). It
tests that exact commit read-only, and runs
`bbs contract check <id>` there for each contract the phase changed
(`contracts_changed` in the integrate output). Verify the worktree is clean at that
commit before and after testing. Do not edit the
integration worktree, commit or switch revisions while testing.

Once the attempt is recorded, the session fixes every finding itself in the owning
ticket's worktree per the lead's phases reference (`integrate` takes the fix,
`land`, re-test what changed; a conflict that integrate lays out in the
integration worktree is resolved there before its commit exists). Nothing goes back
to the lead as a repair, and only a fix beyond the approved scope ends `BLOCKED`.
Persist evidence and verdict on the parent.
