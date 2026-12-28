# Coverage rubric

Read before grading. SKILL.md § Verdict rules says what the grades decide.
Grade every dimension A–D against the change's risk surface; a dimension the
change can't touch is `N/A` **with a one-line reason** — never a silent skip.

- **flow**: A = happy + every alternate/branch flow e2e · B = happy + ≥2 alternates · C = happy only, or the primary journey ran on a substitute for the ship surface · D = none e2e
- **boundary**: A = limits, invalid input, empty/error, failure/retry all exercised · B = ≥1 boundary + ≥1 error · C = mentioned, not executed · D = none
- **regression**: A = existing behavior around the change re-verified · B = adjacent flow spot-checked · C = assumed intact · D = not considered
- **data**: A = state correct across reload/nav/concurrent edits · B = persists across reload · C = not checked · D = loss/corruption seen
- **compat**: A = target browsers + responsive breakpoints · B = one extra viewport · C = default viewport only · D = broken layout seen
- **security**: A = permission gates + input safety (authz, injection) probed · B = auth-required paths checked · C = noted, not tested · D = access-control gap seen
- **a11y**: A = keyboard path, labels/roles, contrast, clear error copy · B = keyboard + visible focus · C = not checked · D = blocking defect — A or B cites an `agent-browser a11y` run on each changed screen, its violations fixed or listed
- **perf**: A = responsive under realistic data volume · B = no obvious lag on happy path · C = not observed · D = timeout/jank seen
- **freshness** (always applies): A = final full e2e pass on the *final* code state · B = e2e passed but code changed before the verdict was recorded · C = partial/stale e2e · D = unit/curl/code-read only

Grades are letters `A`–`D` or `N/A: <reason>`; anything else ("ok", "pass") is a
missing grade.
