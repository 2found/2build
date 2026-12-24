# Findings to tickets

How an audit's findings become work a session can pick up without the audit's
conversation. Read by the audit skills when their report ends in fixes, and by
Team when it starts from a backlog.

## When to file tickets

File them when the caller asked for tickets, the run is unattended, or the
report ranks three or more fix themes. One or two themes: print the
`/bbs:autopilot "<fix theme>"` lines and stop. Filing changes local ticket
state only; it starts nothing.

## One ticket per fix theme

A theme is what one session can fix and prove: findings with one cause, one
owner module or one screen belong together; findings that touch the same files
always do. Leave out a finding without evidence, and one that waits on an owner
decision: list both in the report.

Write `tickets.yaml` beside the report and import it. Importing again changes
nothing, so a re-run of the audit updates its tickets instead of adding more:

```yaml
plan: <audit skill>-<scope>          # stable: the same scope keeps its tickets
tickets:
  - key: <stable-slug-of-the-cause>
    title: <what the user gets, one line>
    role: swe                        # `human` when only the owner can do it
    labels: [<audit skill>, <service>]
    blocked_by: [<key>]              # only a true prerequisite
    requirement: |
      # <title>
      Source: <report path>#<finding ids>
      ## Problem
      <who meets it and how often; cause with file:line>
      ## Acceptance criteria
      1. <measured now> → <target>, checked by <command or journey>
      2. <what must keep working>
      ## Scope
      Owns: <paths>. Not: <boundary>.
      ## Risk
      <none | money | auth | irreversible data | public contract: what exactly>
```

```bash
bbs ticket import tickets.yaml --dry-run && bbs ticket import tickets.yaml
```

`import` seeds `requirement.md` once, on create; a later change to a ticket's
requirement is made in that file. List tickets in the report's rank order.

## What the report prints

One ticket: `/bbs:autopilot <id>`. Several with disjoint `Owns` paths:
`/bbs:team "backlog: <id> <id> …"`. Several on the same files: one autopilot run
after another, in rank order.
