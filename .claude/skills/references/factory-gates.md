# Gates a project declares

Applies only when `bbs factory check` names a folder of the project, not
`built-in`; in a worktree that can be the primary checkout's. Read the `gates`
of its `workflows/default.yaml` once, before the first stage; a file the check
rejects still counts for the gates you can read in it.

A gate whose id is not `design-go` or `release-go` is the owner's own stop.
`--auto` does not lift it and an agent never answers it. When the stage in
`after` is finished and `when` holds (no `when`: always), do nothing that comes
after it until a person has answered:

- `developer` without `--auto`: one `AskUserQuestion` with the gate's `prompt`
  and where to look.
- Every other run: a durable record, which also puts the ticket at that gate on
  the factory floor.

```bash
BABYSIT_TICKET="$TICKET" bbs ticket approval publish --kind <gate id> \
  --note "<prompt>. <what to look at>"
BABYSIT_TICKET="$TICKET" bbs ticket approval await
```

`approved`: continue. `redirected`: rework from the note, then ask once more.
`dropped`: stop and report. Ask once per gate and result; checkpoint the answer
so a resume does not repeat it.

`design-go` and `release-go` follow Autopilot's design approval and Team's
release modes. Leaving them out of the file does not remove those, nor any
safety floor. Pushing needs no question unless a gate asks one.

Under Team, a ticket session asks at the gates after the stages it does itself.
The lead asks at the later ones, once per phase.
