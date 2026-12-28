# Flow inventory: the dashboard

The jobs the dashboard serves, for `design-ui` and `ui-audit`. The persona is
the owner: one person who watches and runs the work. A screen that serves no
row here is a candidate to cut. Design rules are in
[DESIGN.md](../../DESIGN.md).

Ideal steps were set when the floor was designed, against a prototype. No row
has been audited in the running app yet.

| id | flow | persona | trigger → done when | freq | risk | ideal steps | blockers → fix flow | last audit |
|----|------|---------|---------------------|------|------|-------------|---------------------|------------|
| F1 | See what needs me | owner | opens the page → the item is seen | daily | high | 0 | connection lost → the bar says so, Retry | none |
| F2 | Approve a design | owner | an item in Needs you → approved, back on the floor | daily | high | 3 | connection lost → buttons off with the reason, Retry returns to the same ticket; not right → send back with a note | none |
| F3 | See why work is stuck | owner | a red beacon or need → the reason and the next step | daily | high | 1 | no reason saved → says unknown, the ticket page shows the last checkpoint | none |
| F4 | See what a worker is doing | owner | opens the page → the kind of activity and its age | daily | low | 0 | nothing reported → unknown; no sign for 2 minutes → quiet | none |
| F5 | Turn upkeep on | owner | on the floor → upkeep is on | rare | medium | 1 | the schedule cannot be set → the reason on the switch | none |
| F6 | Give the factory work | owner | has a request → a ticket waits in Intake | daily | medium | 3 | no project known → no New ticket control | none |
| F7 | Check an edited factory file | owner | saved a file → the problem, with file and stage, or a pass | rare | medium | 1 | file does not parse → the floor keeps the last good factory and lists the problem in Setup | none |
