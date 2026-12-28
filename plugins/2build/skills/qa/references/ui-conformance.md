# Changed UI: prototype conformance and the UI bar

Read when the change touches a screen: by the session that writes the matrix, and
by the executor that runs it. Links resolve against the qa skill directory.

**Cases.** Every accepted prototype state the change owns is a case — all of them,
not a sample (a Team spec's `## Prototype` section lists them with links).

**Per state.** Open its link, element-screenshot it, then drive the real build with
data that produces that state and screenshot it at the same viewport. Also run
each screen with 80-character user-named strings and at its narrowest supported
width, even where the prototype omits them.

**Compare text first**: layout, interactions, content hierarchy, overflow and
empty/error behavior. Every image viewed stays in context, so save both
screenshots to files, compare structure with a compact, selector-scoped snapshot of
each (`snapshot -c -s <sel>` on the prototype, then
`diff snapshot --baseline <file> -c -s <sel>` on the build) and check overflow and
sizes with one `eval` that returns the boxes as JSON. View the two images only when
the text shows a difference beyond data, when the state is an 80-character or
narrowest-width case, or when the text cannot settle the state; never claim `match`
on a layout question the text did not answer.

**Record** `prototype-conformance.md`: one row per state — both screenshot paths,
how it was compared (text / viewed), `match` / `fixed` / `deviates`, one sentence on
where it deviates. The prototype is the standard: fix the build and re-shoot; never
edit the prototype to match the build. A state left `deviates` needs an accepted
reason tied to a criterion; one not checked, or whose reference will not load, is a
conformance gap that blocks PASS. This is acceptance verification, not pixel
equality or a new design exercise.

**UI bar.** Each changed screen also meets the [UI bar](../../../shared/ui-bar.md):
shoot its loading, empty and error states and lay it beside its nearest sibling
screen (C1–C3), check each state change moves nothing that did not change (C6),
walk the design note's jobs counting steps (J2) and each blocker they can hit
through its fix back to the job's end (J5), check nothing it shows already lives on
another screen (O1), and time its open and main action (P1, P2). A failed row is a
failed case unless the design note names it unmet.
