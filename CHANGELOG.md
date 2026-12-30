# Changelog

Older releases: [CHANGELOG-ARCHIVE.md](CHANGELOG-ARCHIVE.md).

## 1.161.0 — 2026-12-30

- **A ticket tests only what it changed.** `autopilot`, `implement` and `qa` no longer run your project's full test suite for every ticket; that run belongs to a release. A project's own rule on what to test wins.
- **`release` runs the full suite once** for the version it ships, since the tickets no longer do.
- **Upgrade:** restart your coding agent.

## 1.160.0 — 2026-12-30

- **marketing-video: captions follow the voice more closely.** [tinyasr](https://github.com/dkaraush/tinyasr) now times the words in Vietnamese, English, Spanish, Italian, Portuguese, French, German and Indonesian. On our own recordings, 90% of English lines start within 30 ms of the voice instead of 152 ms; Vietnamese is about the same as before. The first use of a language downloads 30–40 MB. Other languages keep Whisper, and `--opt asr-model=openai/whisper-small` brings it back for any of them.
- **niche-audit transcribes videos without subtitles on any computer** with Node 22 and ffmpeg, in those eight languages. It needed Apple silicon before.
- **You can use the same speech to text in your own product.** [The guide](docs/tinyasr.md) covers the one file to copy, Node, Python and Bun, and what it does badly.
- **release can work with two branches.** A project that works on `develop` and runs `main` is released through a pull request between them, with a stop on staging if you have one. Name them with `--from`, `--to` and `--staging`, or write them in the release file. `--hotfix` ships only a fix, cut from the production branch. A release that stopped halfway continues from what is on GitHub. Projects with one branch are released as before.
- **A factory can run without waiting for you on every spec and plan.** A caller such as a Soot factory passes on the yes you gave when you turned it on. A plan that touches money, sign-in or data that cannot be brought back gets a second reader first, work started by somebody outside still waits for a person, and a release is never covered. [How it works](.claude/skills/references/standing-consent.md). Without that caller nothing changes.
- **Upgrade:** restart your coding agent.

## 1.159.0 — 2026-12-29

- **`bbs next --json` names every feature that can be built now**, not only the first, so whoever runs several agents can start them together. It also says whether anything changed since the last version.
- **A list of features can say what does not wait.** In `docs/BACKLOG.md` an item waits for every item above it, as before. Add `After: nothing`, or `After: <item>; <item>` with their bold titles, to an item that can start earlier. `/bbs:autopilot new` writes these lines for you; older lists work unchanged.
- **Upgrade:** restart your coding agent.

## 1.158.0 — 2026-12-29

- **`bbs next` says what your product needs next**: a prototype, a market round, the next feature, a release, or what users say. It reads the product's own files and stores nothing. `/bbs:autopilot` with nothing after it follows it.
- **It knows what is not an agent's to build.** In `docs/BACKLOG.md` an item whose `Paste:` line is a release leads to a release, and an item without a `Paste:` line waits for a person. A list with no `Paste:` line at all is built in order.
- **market writes each decision on its own line**, `Decision: build|change|stop, <date>` under `## Round <n>`. An older `docs/MARKET.md` without that line reads as a round still open: add the line once.
- **dashboard: the box offers the next item on your list.** Click into the empty box and it shows the next item of the chosen project. One press writes it in the box; you decide when to start it. It stays away while other work of that project is under way.
- **A copy of a checkout keeps the project's name.** A clone made from a folder on the same computer used to count as another project, and its tickets went there.
- **Upgrade:** restart your coding agent, and close and start a running `bbs dashboard`.

## 1.157.0 — 2026-12-29

- **plan-draft and implement tell you what they decided for you.** While they work they keep a list of the taste and design decisions your request did not settle. The answer ends with that list under `## Decisions`: what was chosen, why, and the other options considered for each one. `none` means there were no such decisions.
- **autopilot passes the list on.** Its handoff and last answer repeat every entry from planning and implementation. What departs from an accepted plan still goes under `## Deviations`.
- **Upgrade: restart your coding agent** to load the new skills.

## 1.156.0 — 2026-12-29

- **dashboard: the factory floor is a lit miniature.** Every room has its own machine; a room is bright while somebody works in it, and a red lamp turns on where something is stuck. It works by day and by night, on a computer and on a phone, and stays still if your system asks for less motion.
- **dashboard: the workers are Soots.** Each session keeps one face everywhere it is shown, and holds what it is doing: a pencil, a terminal, a flask, a page. Closed eyes mean quiet, crossed eyes and a red sign mean stuck.
- **2factory has a logo**: an arched shed with two roof teeth cut out, which leaves a 2. [Logo files and rules](BRANDING.md#the-logo)
- **dashboard: a busy machine no longer reads as "Orca is not open".** Orca now has 4 seconds to answer instead of 2.
- **Agents start with ten short rules that save tokens**: read in batches, read only the lines needed, run only the tests a change touches and the full suite once at the end. Claude Code, Codex and OMP get them in every session and subagent. They block nothing. Read them with `bbs hooks session-rules`.
- **autopilot, qa, review-pr and team start with 35 to 75% less text.** The rest is read at the step that needs it. Their gates and stops are the same, and now survive when Claude Code shortens a long conversation. How much this saves is not measured yet.
- **token-audit weighs each turn by its model's list price.** Cache reads used to look larger than they are, so new reports do not compare with old ones.
- **Upgrade: restart your coding agent.** Codex asks you to trust the changed hook once, in `/hooks`.

## 1.155.0 — 2026-12-28

- **dashboard: say what you want in one box.** It sits above the factory floor. Type the request in your own words, pick the project, and choose "Ask me first" (you see the plan before anything is built) or "Just build it". An agent starts on it in [Orca](https://www.onorca.dev), with permission prompts off.
- **dashboard: a request waits its turn.** While another agent works in that folder, or files there are not committed, or Orca is closed, the request waits in line, says why, and starts by itself. "Start anyway" skips the line. This works while `bbs dashboard` is running.
- **dashboard: first run without a terminal.** With no project yet, the page checks Orca and your agent, then adds a project: pick a folder, or one Orca already has. A folder without git gets it on your yes. Add more later from the project menu.
- **dashboard: questions reach you.** A session in Orca that waits for an answer comes first under "Needs you", and one press brings that session forward.
- **dashboard: finished work has a next step.** A ticket that is done offers "Commit" and "Commit and release". Each asks once, then an agent does it.
- **dashboard: opens on every project** and says which one each item belongs to. What has waited more than two weeks folds away and is not counted.
- **dashboard: much lighter.** On a machine with 350 tickets a refresh went from 1.3-2.8 s and 3 MB to under 0.1 s and about 0.2 MB, and an unchanged page downloads nothing.
- **tickets close themselves when their work is committed on `main`.** They used to stay "in review" for ever. For the ones from before: `bbs ticket reconcile --close-reviewed-before <date> --dry-run` lists what it would close; leave out `--dry-run` to close them.
- **dashboard: only answers requests addressed to this machine**, reading included, so a web page can no longer reach it through a made-up host name.
- bbs works in a git submodule: factory files, upkeep and new teams use its real folder.
- **Removed:** the dashboard's static file mode, with `--snapshot`, `--server`, `--dev` and `--slug`. `bbs dashboard` serves the page.
- **Upgrade:** close a running `bbs dashboard` and start it again.

## 1.154.0 — 2026-12-28

- **2build is now called 2factory.** `bbs`, the `bbs:` skills, `.babysit` folders, `BABYSIT_*` variables, the `2build` plugin, the Homebrew formula and every `2found/2build` URL keep their names. [Names and branding](BRANDING.md)
- **dashboard: the home page is the factory floor.** Each stage is a room, each running session a robot, each ticket a package, with what needs you beside them. The Home counts and the Needs you page are gone.
- **dashboard: five areas instead of eleven pages**: Factory, Tickets, Plan, Numbers and Log. Every old link and `G` shortcut still lands on the right place. The factory floor can be shown in English or Vietnamese; the other areas are in English.
- **dashboard: see what a session is doing right now** (editing, running, testing, reading, browsing, thinking, idle). Only the kind and the time are saved, never commands, file names or text.
- **factory files: describe your own roles, stages and gates** in `.babysit/factory/`, check them with `bbs factory check` and read them with `bbs factory show`. A gate you add makes agents stop and ask you there; the rest changes what the floor draws. [Factory files](docs/factory.md)
- **flow: `bbs factory flow`** compares the last 7 days with the 7 before: shipped, time from first commit to landed, and share of repairs. The floor shows the same figures.
- **upkeep: `bbs factory upkeep on`** runs one repair a week with Claude Code, OMP or Codex. It is off until you turn it on. The agent works without asking for permission and leaves the fix uncommitted. New workflow: `/bbs:autopilot upkeep`.
- **factory UI in another host:** `npm run build:frame` in `web/` builds a sandboxed frame. Tried only in headless Chrome with a stand-in host. [Contract](docs/factory-ui.md)
- **dashboard: a prototype opened in its own tab can no longer approve its own ticket.** Such a tab ran with the dashboard's authority; it is now cut off from it, and from browser storage too.
- **Upgrade: restart your coding agent.** Codex asks you to trust the changed hook once, in `/hooks`. Grok runs that hook in the foreground.
- **Before you go back to an older bbs, run `bbs factory upkeep off`** in each project where it is on. An older bbs does not know the command, so it cannot run the round or turn it off.

## 1.153.0 — 2026-12-27

- **browse: fewer sites take the browser for a bot, and CloakBrowser is gone.** The skill starts the current Chrome for Testing without what tells a page it is automated; what it says about itself is true. `--quiet` is for sites that are not yours. A CAPTCHA is still yours to pass.
- **browse downloads 2build's own build of agent-browser on first use.** It is the upstream release with a small open patch, checked by checksum and kept in `~/.agent-browser/2build/`. Offline, or on a system without a build, the skill says so and uses npm's agent-browser. [What the patch changes](browser/README.md)
- **browse reads less to do the same work.** After an action it asks only for what changed, and reads a page's text instead of its whole control tree.
- marketing-video: TikTok research uses the same browser; its `mvf-research` profile keeps its sign-ins.
- **Upgrade: run `npm install -g agent-browser@latest && agent-browser install` once.**

## 1.152.0 — 2026-12-26

- **bbs updates itself.** A Homebrew install looks for a new version when a coding session or a skill starts, at most every 6 hours, and installs the tool and the skills in the background. The next skill run says so; restart the coding agent to load the new skills. This is on by default. To only be told about new versions: `bbs config set auto_upgrade false`. [Auto-update](docs/operations.md#auto-update)
- It waits while a Team batch is open and never runs with `CI` set. A source checkout is left alone. With the Codex plugin installed you still get the notice instead, because Codex deletes the skill files a running session uses.
- **bbs: a Homebrew install hears about new versions.** Until now `bbs update check` said nothing on Homebrew, so those installs never saw an update notice.
- docs: the READMEs and guides start with what you get and put technical detail after it.
- **Upgrade: Homebrew users run `bbs update` once.** Older versions cannot update themselves and did not tell you about this one. If your `config.yaml` has `auto_upgrade: false`, it stays off.

## 1.151.0 — 2026-12-26

- **autopilot: a new product stops at the prototype.** `/bbs:autopilot "<idea>"` in an empty folder asks at most three questions, shows a clickable prototype and stops, so you can show it to people before paying for the build. Choose "build it now" at the approval to go straight on; `--auto` still runs through to the project skeleton.
- **autopilot: a market round before the build.** `/bbs:autopilot market` makes a page search engines can read with the prototype on it, two posts and a filled-in `/bbs:marketing-video` command. The page goes online only on your yes, and you do the posting. Bring the numbers and comments back with `/bbs:autopilot market "<results>"`: it compares them with the rule set before anything was public and recommends build, change or stop.
- **autopilot: nothing after the command means "do the next step".** `/bbs:autopilot` reads the project's files and continues with the prototype, the market round, the project setup or the next `docs/BACKLOG.md` item.
- autopilot: a new product started from the home folder, Desktop, Documents or Downloads gets its own folder.
- **install: one prompt can install and start.** An agent asked to install 2build and start a product reads the installed Autopilot by path and begins at once; the restart is only needed for typing the command later.
- marketing-video: before the product exists, its running prototype is what the video shows, and the video says it is being built.
- docs: the READMEs, skill index and install guide describe the new order.
- Upgrade: restart the coding agent to load the new skills. A project already past its prototype continues as before.

## 1.150.1 — 2026-12-25

- **bbs: phase QA no longer loses its session when it passes.** `bbs` removed the phase worktree as soon as passing evidence was recorded, which ended the session standing in it before it wrote its reports. The worktree now stays until the phase's last session has reported `task done` or was abandoned.
- **bbs: a project always gets one session, even on a busy machine.** When a team has nothing running, one session that runs no emulator, simulator or local model starts despite CPU load. Low memory still makes it wait.
- **team: the product is judged by someone new from the first QA run.** A fresh evaluator works beside QA instead of after it passes, so what both find is fixed in one round. In the run this comes from, QA's own walk passed every criterion, the evaluator then failed three, and the late start cost three more rounds.
- **qa: a bug is fixed as a class.** The fix names what makes the fault possible and checks every other route, screen or state in the change with the same shape in the same round.
- Upgrade: nothing to change. Restart the coding agent to load the new skills.

## 1.150.0 — 2026-12-25

- **team: small tickets that finish.** A ticket is about an hour of one session, two to four run side by side on separate files, and a phase lands with its known bugs listed. One integration session wires what is left and clears every list in one round. A ticket is told once, after two hours, to report what works and list the rest; an integration session after four.
- **team: Sonnet builds, Opus decides.** On Claude, `simple` and `normal` tickets run on Sonnet at high effort; design, phase review and QA, `hard` tickets and repairs stay on Opus. We estimate about 29% less per ticket at the same token count; it is not measured on a finished project yet. To keep Opus for tickets, override the route under `foreman.models` ([docs/team.md](docs/team.md)).
- **team: a failed ticket is handled by its cause.** A lost session starts again on the same model, a scope that was too big is cut, and only work that came out wrong goes to the stronger model.
- **team: nobody waits.** A worker asks with the default it is already building, notes a line it needs in another ticket's file for the integration session, and no longer stops for small changes in files nobody owns.
- **bbs: a worker that finds the machine busy starts by itself later.** `bbs team task launch --profile … --complexity … --phase-class …` picks the model, records the route, reserves capacity and starts. Without room the launch stays on the Task and the batch watcher starts it. Planning sessions no longer wait for CPU load.
- bbs: a phase may change a contract whose owning team has been silent for 7 days. `integrate` prints `CONTRACT_OWNER_IDLE=` and QA runs the contract's checks. An active owner still blocks it.
- bbs: the watcher moves to a new `bbs` after an upgrade. `bbs team list` shows teams seen in the last 7 days (`--all` for the rest). `bbs ticket import --dry-run` prints `(new)` instead of an ID that would never exist.
- **team: a running product is audited before its spec**, once, and the audit keeps screenshots and the list of what users can do on each old screen, so QA can tell when a rebuild drops something. After QA the team tries each outcome in your spec as a user, in two rounds at most.
- team: the first phase also tests the ticket briefs; what two tickets tripped over goes into every later one. A project with a deadline stops opening phases it cannot verify in time and brings the handover forward.
- review-pr: a change to money, auth, irreversible data or privacy names the one fact it is safe because of, and runs code to prove it.
- ui-audit: a lens that was not measured cannot score A or B, a product with an agent is also walked as the person supervising it, and analytics are blocked before the first page opens, on local targets too.
- Upgrade: tickets already started keep their recorded model. New tickets on Claude start on Sonnet.

## 1.149.0 — 2026-12-24

- **bbs: `bbs check` is one queue for tests, typechecks, lint and builds on a machine.** `bbs check [<service>…]` runs the checks in `.babysit/qa.yaml`, and `--run '<command>'` runs any other. Sessions wait their turn instead of slowing each other into timeouts, a check that passed on the same content in the last 12 hours is not run again, and a check goes on when the call that started it is cut off (`bbs check wait <id>`). `--fresh` runs it anyway; use it when the result depends on something outside the checkout. The number of checks at once is `check_slots` in `~/.babysit/config.yaml`, by default a quarter of the CPUs.
- **From an audit to tickets without retyping.** `ui-audit`, `perf-audit`, `architect`, `harness-audit` and `telemetry-review` can write their findings as `tickets.yaml` for `bbs ticket import`; importing the same file again creates nothing twice.
- **team: a backlog is a valid start.** `/bbs:team "backlog: <id> <id>"` takes tickets that already exist, asks for one approval, and starts no design worker when the tickets already hold every decision.
- bbs: `bbs ticket ensure --ticket <id> --mode=worktree` cuts a worktree for a ticket that already exists and keeps its ID and requirement. When the ticket's recorded worktree is gone it stops and prints the command that restores it.
- **autopilot: two independent milestones can be coded at the same time.** The plan names, for each milestone, the paths it owns, what it comes after and its check; only milestones with separate paths are paired, never more than two.
- **qa: browser cases are split over two or three executors** from 8 and 16 cases. Each has its own browser session and data, and cases that change shared state stay together.
- skills: independent tool calls go out in one message, and nothing is waited for with `sleep`.
- docs: [docs/token-economics.md](docs/token-economics.md) has the numbers these changes start from (2026-12-10 to 24). The saving is not measured yet.
- Upgrade: nothing to change. Skills run checks directly when the installed `bbs` has no `check`.

## 1.148.0 — 2026-12-24

- **marketing-video: strangers test the idea before a script is written.** Each angle carries a `pitch` of one or two sentences, and `mvf pitch` mixes the pitches with titles of the most-viewed videos for fresh readers to rank.
- **marketing-video: a script nobody would pass on stops at the pre-test (PRE4).** At least three cold readers of the winner have to finish it, retell it and name somebody they would send it to. A script for people who know the subject is judged by those readers, and one of them must see it differently afterwards. The writer cannot waive this; the owner's verdict on the script turns it into a warning.
- marketing-video: a script names its highlight (`spine.highlight`, lint HL1) and the feeling it aims at (`spine.feel`). `mvf sheet` shows the highlight near the top, the full picture notes, every cold reader's answers and the warnings the writer waived.
- **marketing-video: a cut acts as much as the best one the owner approved.** `mvf motion <proj> --bar` keeps an approved cut's numbers; `mvf motion <proj>` and export (PX9) compare a later cut with them, and `review/motion.jpg` shows the quietest and strongest beats frame by frame. The cold viewer's brief has the same rows and an acting scorecard.
- marketing-video: a `ranking` format; lint for cards that only repeat the voice (OE1) and captions that repeat the hook (OE2). U2 also counts names in quoted picture notes, and applies to people who know the subject when the goal is reach.
- marketing-video: the anime engine places a figure by a measured bone (`probe`, `fistAt`), makes a silhouette that can grow (`cutout`), shows bare arms and shins, and drains every colour but red. An unknown face part is now an error that lists the valid names.
- Upgrade: a campaign that is past its pre-test but has no owner verdict and no delivered cut can stop at PRE4. Run `mvf coldread` on the winner, or record the owner's verdict with `mvf approve`. New lint on older scripts is a warning only.

## 1.147.0 — 2026-12-24

- **marketing-video: 3D cel-shaded anime, drawn in code, is the default look.** The new engine in `tools/anime` gives figures in simulated cloth and hair, hard-edged shadows, real camera moves, weather and impact frames. It renders on this machine with a headless Chrome and ffmpeg; no picture is generated. The first run downloads pinned packages and CC0 base figures into `~/.cache/mvf/anime` and checks each figure's hash. A brief or a channel brand that names another look still gets it.
- marketing-video: the motion of that look is the floor for every other one. `07-craft.md` has the motion bar.
- **marketing-video: a character viewers already know from a series keeps that design.** Hair, brows, eyes, clothes and props follow the series; the figure is still built in code, and stills of the series are for looking only.
- marketing-video: wardrobe for that rule. Drawn brows, smaller eyes and a squarer jaw, untidy swept hair, sleeves gathered at the wrist, bound forearms, skirts in layers and slit at the front, a rope or strap across the chest.
- Upgrade: nothing to change in existing videos. A project that wants its old look names it in the brief.

## 1.146.0 — 2026-12-23

- **skills: every pinned subagent names its effort.** Opus and Sonnet 5.6 default to `medium`, so review and QA subagents had silently dropped a level. review-pr's correctness finder and verifier run at `high`, its cleanup finder and the QA executor at `medium`.
- **team: `max` on Claude is Opus at `xhigh`** (was `high`, the same as `pro`). It serves `hard` tickets and `hard` designs and costs about 1.7 times as much as `high` on the tasks measured in [docs/token-economics.md](docs/token-economics.md). To keep the old binding, set `foreman.models.tiers.max.claude.effort` to `high` in `~/.babysit/settings.json`.
- skills: one shared rule for waiting on a subagent. Claude Code starts subagents in the background, so a launch message is not a result, and a turn that ends to wait is not a stop.
- hooks: a Team worker that ends its turn while its subagent runs is no longer told to report.
- bbs: skill runs record model, effort and, under Claude Code, token use per model and thread (counts only, never text, kept on this machine). `bbs skill exit --name <skill>` closes a run whose ID was lost, and `bbs team complete` closes the `team` run. `/bbs:token-audit` shows effort beside the model.
- implement, qa: the report names what was assumed, skipped or not tested.
- **bbs: commands nobody called are gone.** `ticket set-kind|set-product|set-window|loop|decide|record-actual|repair-relations|get-manifest|set-branch|clear`, `secrets resolve|is-set|list-prefix|prompt|ensure-gitignore`, and the hidden `bbs env` and `bbs workspace`. Each has its replacement in [docs/companion-cli.md](docs/companion-cli.md). Decisions and actual results are recorded on the ticket's page in the dashboard. Homebrew no longer installs the `bbs-env` alias.
- bbs: fewer git processes. A command asks git once where a repository is and whether a commit exists, and reads HEAD, branch and upstream together with the status: 33–45% fewer git calls in the heavy project commands measured.
- Soot plugin: the build no longer copies `.pyc` files into `plugins/2build`.
- development: `scripts/go-test.sh` runs the whole Go suite in several processes at low priority, one run per machine at a time. Unused code, old design files under `artifacts/` and `web/prototype/`, and `scripts/upgrade-local` are removed.
- marketing-video: pictures are drawn in code and the image generator is optional; no video needs its 10 GB of weights. The key frame and the board are asked for only when the video has people. Three script checks and three shot checks that were mostly answered as wrong are now INFO, and a rule of a whole channel is answered once in its pack.

## 1.145.1 — 2026-12-23

- **The Soot plugin moved to `plugins/2build` with the manifest `soot-plugin.json`.** Soot 0.32.0 reads plugins by that name. Add it with `soot add https://github.com/2found/2build --path plugins/2build`; an older Soot keeps using 1.145.0 and `packs/2build`. The `bbs` CLI and the skills are unchanged.

## 1.145.0

- marketing-video: the board. Production runs in two passes: scene agents first block every shot as a still (real figures in their pose, the place and view, hard cuts on the spoken words, no tweens), `mvf board <proj>` cuts one still per shot and a fresh helper who never saw the plan judges the sheets against the voice. Faults are fixed by kind across every shot, the board runs once more, and only then do fresh agents animate. A blocked scene carries `data-mvf="blocked"`, which keeps a delivery export closed. Motivation: 72 cold-viewer reports on finished cuts held 485 red items and no APPROVE, and most of them (small subject, edge crop, unreadable face, lettering over a body) stand still on a still.
- marketing-video: the shot list grows `act` — what the body does at the shot's peak, in words a drawing can follow — and the camera angle is chosen by the line (low on power, high on loss, ots for the two of them, a high-to-low cut is the turn). Shots are listed in the order of the voice; lint SH1 now flags a cut-in word that was already spoken.
- marketing-video: new shot-list lint from the 2026-12 cuts: SH4 (over a third of the time wider than a medium shot), SH5 (one framing held over 5 s), SH6 (a key moment with no medium shot or closer), SH7 (under a fifth of the shots leave eye level).
- marketing-video: craft and script guidance from the same reviews — light is settled on the key frame (which side the key light is on, a coloured shadow, a contact shadow under every foot; a filter-drawn shade and rim lost all four blind pairs), poses carry the line before the face does, a silent gap is where viewers swipe, and the script stage tests "so/but" links between beats and rewrites statement lines as the moment that shows them.

## 1.144.0

- skills: a prompt audit for Claude Opus 5.6. Effort boosters and "full reasoning depth" lines are gone (depth comes from the model's effort setting), and rules that contradicted each other now have one owner.
- autopilot: `implement` still goes to a `flash` subagent for every `M`/`L` plan. An `XS`/`S` plan is coded in the session when it has already read the files or already runs on `flash`.
- autopilot, qa: a matrix with no browser step and only a few commands runs in the session instead of a separate executor.
- qa: a code change invalidates the verdict only before it is recorded, as the other skills already said. 5–10 cases is a usual size, not a cap: every criterion and every prototype state the change owns is covered.
- team: a ticket session plans, builds and runs focused checks. Review and QA belong to the phase; three references still said otherwise. A dependent ticket inside a phase waits for its prerequisite's `task done`.
- marketing-video: the user's own instruction not to use subagents is respected; only a general default against them is not.
- implement, review-pr, release: shorter wording, no pointer to a missing document, and the docs-site refresh is a general rule that the release profile details.
- docs: `docs/operations.md` now explains `bbs team hold` and `bbs team grant`.

## 1.143.0

- niche-audit: new skill. Find and audit a small-business niche for a one-person company or a product owner — start from a growing market, read what customers actually say, check the trend with data and find the brand gap. Ends with a GO/WATCH/DROP verdict per niche, every claim sourced, and the cheapest test to run before spending money. Command-only: `/bbs:niche-audit` (`find [<seed>]`, `audit <niche>`).
- release: refreshing 2found.dev is now a required post-release step — a 2found tool release is not complete until the site serves the tag's docs and downloads.

## 1.142.0

- marketing-video: a shot list in film terms. Each beat's `shots` takes `{size, subject, fill, angle, move, on, place, view}` (ECU to EWS). `mvf next` asks for it after the owner's approval; changing it does not void that approval. `mvf lint` checks it (SH1–SH3, V2). The storyboard shows it, and `mvf export` checks the render against it (PX7 drift by place or key frame, PX8 a close shot that is mostly one flat colour).
- marketing-video: "a place built once, filmed from several sides". `templates/kit/lt3d.js` is a CSS 3D set rig that the scaffold copies to `assets/kit/`: flat 2D drawing on planes and boxes, figures on cards that turn to face the lens, the camera tweened by the scene timeline, and `S.cut` for a change of side.
  - A card's `rez` is set from its closest view.
  - A silhouette (`back: true`) is darkened and blurred in screen px.
  - Each view can declare its subject's shot size (`frame: { ba: "MS" }`). A subject under 0.9 of that size logs a console error, so `npx hyperframes check` fails before a snapshot.
- marketing-video: lint K3 warns about a caption key that is in neither the beat's `vo` nor its `onscreen`, so it lights no word. Caption keys now match by phrase.
- marketing-video: less disk and fewer tokens.
  - Top research videos download at 480p or less and are deleted after their sheets and `still.jpg` are cut.
  - The raw render is removed once the master is written.
  - Campaign media is copied as copy-on-write clones (`common.clone`).
  - Review PNGs are gitignored in new campaigns.
  - `$MVF_MARKETING_DIR` points `mvf` at a marketing folder outside the repo.
- marketing-video: production, craft, review and delivery references gain the ep-6 lessons. The rig is documented in 07-production. 07-review notes that a fix round that leaves the score where it was ends the review: accept the rest.
- autopilot: a rejected verification record no longer leaves a log that blocks a retry.
- release: the Soot operating handover now points at the current 2agent docs and uses public data-pool knowledge search instead of the retired llms.txt mirror.

## 1.141.1

- marketing-video: `mvf top-videos --platform tiktok` prints a one-time paste that writes the CloakBrowser `env.sh` per gathering agent (exports read from the browse skill's "CloakBrowser on request" block, session named after the folder), plus lines to wait for background jobs by their end notice and to close the browser with `close --restore mvf-research`.
- marketing-video: stage-7 budget — every production, key frame, kit, place, scene and fix agent follows the new `## Budget` rules in `SCENE_GUIDE.md` (read shared code by signatures, hand back at ~30 tool calls or before a long wait); the main context dispatches scene agents and fixes from `HANDOFF.md` instead of a waiting production agent.

## 1.141.0

- semantic-decision: the Cloudflare Clef provider is removed — the calling LLM judges in-session and `bbs semantic-decision --kind <kind> --input request.json --llm-answers answers.json` validates and records it in one call. `semantic_decision_provider`/`semantic_decision_model` config keys are gone.
- team: the lead session stays out of work context — integrate conflicts go to one foreground subagent, unexpected wakes get one read, and phase integration QA moves to `team/references/phase-qa.md`; `worker-routing-omp.md` added.
- autopilot: `implement` always runs in a `flash`-tier subagent (one continued across milestones); review-pr runs three subagents from medium up — correctness finder, cleanup finder, one batch verifier that also sweeps.
- setup-project: no longer seeds `CLAUDE_CODE_SUBAGENT_MODEL`/`subagentPromptCacheTtl`; removes the old seeded values.
- marketing-video: a cut with `voice.mode: none` masters to a silent AAC track instead of failing, and all-silent beats count as measured timing.
- skills: new shared `file-size.md` budget (800 lines/file); preamble gains a turns/tool-output cost note; token-economics doc updated.

## 1.140.2

- marketing-video: Micro Fish judge is now optional — without it `mvf next` and doctor run the cold-read pre-test as an `agent-panel` round; Micro Fish doctor rows warn instead of blocking.
- marketing-video: a Micro Fish run that dies on the provider (credits out, auth rejected, model refused) is reported as dead instead of resumed; the run falls back to the agent panel with the reason recorded in `evidence`.

## 1.140.1

- **marketing-video:** channel campaigns now live at `marketing/channels/<channel>/<slug>/` instead of `campaigns/<slug>/`; `mvf` still reads a legacy populated `campaigns/` folder, so existing channels keep working.
- **marketing-video:** delivery output flattens to `08-delivery/<sid>-<canvas>/<platform>/`; flow, status, library and freshness reads accept both layouts.
- **marketing-video:** `viewer.beside` fits 16:9 frames on the keyframe sheet (regression covered).
- Fixed a stale `test_benefit` assertion that no longer matched the TikTok browse instructions shipped in v1.137.0.

## 1.140.0 — 2026-11-19

### Added

- `marketing-video` — channel-scoped campaigns: `mvf init --channel/--series`
  and `channel init` scaffold a channel folder (AGENTS.md, docs/, pack/,
  brand/, metrics/) and campaigns now live under `channels/<C>/campaigns/<slug>`.
- `marketing-video` — brand font files: `campaign.json` `brand.fonts.<role>`
  accepts `{"family", "file", "weight"}` for a font HyperFrames does not
  bundle; the scaffold copies the file and emits its `@font-face`.
- `marketing-video` — campaign `fps` (24–60) renders and exports at that
  rate (`data-fps` on the composition, `-r` and GOP on encode) for looks
  drawn on frames such as anime on threes.
- `marketing-video` — review/production guidance: fix the class of a red
  item across every beat, check a word's time before moving a "late" shot,
  keep shared drawing code under `assets/kit/`, and re-anchor a draft to
  `MV.beat(id).words` after voicing.

## 1.139.1 — 2026-11-18

### Added

- `marketing-video` — animation craft guidance in `references/07-craft.md`:
  how to make drawn characters read as alive (pose-hold-pose on twos/threes
  at the matching `data-fps`, half-shut blinks, cycling talking mouths,
  breath and secondary sway, the squash/smear/shake take, one impact frame
  per shot), plus a stepped-motion frame-rate rule.
- `marketing-video` — production guidance in `references/07-production.md`:
  set line weight in placed px (divide widths by placement scale), give every
  expression a drawn mark beside the face, shift a style through the face
  first, judge motion with stacked side-by-side beats, and keep an error log
  beside the cast code.

### Fixed

- `ui-audit` — adds the missing filesystem-path note for its `../references/`
  links, which OMP resolves as `skill://` URIs and fails on.

## 1.139.0 — 2026-11-18

### Changed

- `ui-audit` — rewritten as a shorter standard: eight principles (the job is
  the unit, side-by-side comparison, backend as truth, measured not opined,
  persona knowledge only, real conditions, subtract first, fix the cause
  where it lives) replace the fixed procedure; evidence-gathering method is
  now the agent's choice. Its three reference files (checklists, helpers,
  report-template) are removed; measures live in the skill body.
- UI bar — three new rows: **J5** a blocker met mid-job (balance, sign-in,
  credential, quota) is fixed in place or as a detour that returns with
  input kept and refreshed state shown; **T5** words are a budget (titles
  ≤ 6 words, buttons ≤ 3 words, verb-first, no how-to sentences); **C6** a
  state change moves only what changed (element boxes compared before and
  after loading/empty/error/expanded/submitting). C1 now also requires the
  same kind of action to behave the same everywhere; P3 defers input-caused
  shifts to C6.
- `design-ui`, `qa` — jobs list the blockers they can hit and walk each fix
  back to the job's end (J5); changed screens are checked for state-change
  stability (C6) and label length (T5).
- `autopilot`, `team` — user-facing UI/UX work runs on the `pro` tier:
  `design-ui` and UI/UX `implement` milestones dispatch on the pro binding
  (`bbs team model` resolves it; Claude Code default `opus` + high effort).
  Claude's pro default moves to `opus` at **high** effort (was medium).

## 1.138.1 — 2026-11-17

### Fixed

- Soot pack: shared references move from `skills/references/` to `shared/`,
  because Soot Forge treats every folder under `skills/` as a skill and
  refused the pack. Relative paths in packed Markdown are rewritten to the
  packed layout, including paths in a skill's auxiliary files that were
  written relative to the skill folder.

## 1.138.0 — 2026-11-17

### Changed

- Soot pack `packs/2build` is now a Soot pack v2: `pack.json` carries only
  `name`, a `{vi, en}` description and keywords, and each skill is
  `skills/<name>/SKILL.md`, named as is (was `2build_<name>`, listed in a v1
  `skills[]` manifest with `api_version`). Shared references ship at
  `skills/references/`, mirroring `.claude/skills/`, so relative links resolve
  unchanged. A Soot runtime that reads only v1 packs refuses it; Soot Forge
  0.21.0 pins this layout.

## 1.137.0 — 2026-11-17

### Changed

- `browse` — plain Chromium (Chrome for Testing, via `agent-browser install`)
  is now the default engine; CloakBrowser stealth is opt-in, requested per
  task or after a site blocks the plain browser. New usage notes: `batch`
  JSON on stdin, `errors`/`console` on pages you built, cache-busting after
  an edit, and one `eval`/`fetch` for many pages.
- `marketing-video` — names the CloakBrowser engine wherever it calls
  `browse` (TikTok is blocked on plain Chromium), and `mvf top-videos` now
  prints `--restore mvf-research` on its `open` step so the research profile
  carries over between runs.

## 1.136.0 — 2026-11-17

### Added

- `marketing-video` — long-form YouTube (15–20 min) is a first-class target. A
  `youtube-long` video is judged as it is chosen: each `mvf judge` subject is
  the title and thumbnail card, the first 90 s word for word, then each chapter
  by its title with its `key_moment` lines verbatim and the rest condensed, so
  a 17-minute script fits one Micro Fish subject. The interview adds `click`
  (would the viewer click the card) and `left_at` (the chapter they would
  leave); the leader is ranked on watch share × click share. A cut over 5
  minutes gets a 1 fps overview brief (six sheets) plus `mvf viewer <proj>
  --chapter K` per-chapter briefs answered in parallel; an unanswered chapter
  WARNs. A beat may set `captions_y` (a frame share, or `[[seconds, share],
  …]` marks) to lift or hide captions part-way through. The direction stage
  splits long-form beats into chapters — at most four agents at once — and the
  production review folds each chapter's verdict back.
- `mvf judge` on a rate-limit stop now resumes where it left off —
  `mvf judge resume --round rN` — and `progress.log` records why each session
  failed.

### Changed

- `marketing-video` — YouTube hard limits follow account state: verified
  uploads allow 12 h / 256 GB; the 15-minute unverified cap moved from a hard
  limit to a WARN (`unverified_max_s`).
- Long cuts are read at 12 fps instead of 1 fps for viewer briefs: a 17-minute
  30 fps master otherwise held ~450 MB in memory.
- `mvf export` and `mvf lint` copy and check long-form files (chapter briefs,
  captions marks) alongside the existing script and timeline.

## 1.135.0 — 2026-11-17

### Added

- `marketing-video` — the library, what one video leaves for the next. Campaign
  folders were the only memory, so deleting one took its facts, captures,
  formats and every script with it. The library
  (`<repo>/.babysit/marketing-video/library/`, `$MVF_LIBRARY` moves it) keeps the
  product pack, each subject's material, saved formats, the production code and
  one history line per angle and script. `mvf library` lists it, `mvf library
  save` files a campaign into it, and `mvf library check <campaigns dir>` says
  whether those folders can be deleted. `mvf init --subject` starts from the
  product pack and that subject's material; `mvf export` saves into the library;
  `mvf approve` records the scripts, so `mvf overlap` and the research stage see
  campaigns whose folder is gone.
- `mvf judge --parallel` caps Micro Fish sessions at once; a run stopped by a
  provider rate limit resumes 2 at a time, and `progress.log` says why each
  session failed.

### Changed

- `marketing-video` formats now live in the library (`library/formats/<name>/`),
  so deleting the campaigns keeps them. A format saved before this release in
  `<campaigns>/_formats/<name>/` is still read, and `mvf library save` copies it
  forward.

### Fixed

- `bbs team watch` no longer wakes a held team lead that has no open batch. A
  lead waiting on a human spent a full reconciliation turn at every status
  interval to rediscover the same wait; the default nudge now names the exit —
  nothing changed and nothing running means the team is waiting on a human, so
  run `bbs team hold`, say so and end the turn. The nudge is a plain line
  carrying the skill prompt as its fallback instead of a skill invocation that
  re-reads the whole skill.
- `bbs team hold release` re-arms the watcher, which may have exited while every
  record it saw was held (an empty watch set is its terminal condition).

## 1.134.0 — 2026-11-17

### Changed

- `marketing-video` — subagent budget and parallelism rules from live campaign
  findings: gathering and capture agents run on the mid-tier model with call
  caps, product captures happen at script time instead of inside production,
  scene agents build in parallel (max four) against a frozen key frame and
  shared drawing code, and long production runs hand off via `HANDOFF.md`
  past ~150k tokens.
- `mvf next` — asks for the key frame even when every scene placeholder is
  already filled, so a cut built ahead of its look still settles that look
  beside the references.
- Pretest audience sizing — a `quick` run now draws 4-8 personas in total
  (personas run on the user's own AI tokens); `standard`/`deep` keep 48/96
  per video.
- `mvf viewer` review — stop accepting fixes once a round scores no higher
  than the last with no P0 open; write what keeps the cut from the next step.
- `mvf doctor` — checks `agent-browser` is runnable and reports its path for
  gathering briefs; `browse` skill reinstalls the link once when it fails.

## 1.133.0 — 2026-11-14

### Added

- `bbs changelog`: `check`, `add --notes <file>` and `rotate --keep N`
  subcommands for the growing changelog problem — `add` inserts a `## <version>`
  section below the title without rewriting the file, `rotate` moves older
  sections into `CHANGELOG-ARCHIVE.md`, and `check` reports size and rotation
  suggestions. Older releases of this repo now live in `CHANGELOG-ARCHIVE.md`
  (shipped inside the CLI archives).
- `release` skill now owns the changelog mechanics: notes file beside the
  release record doubles as the GitHub `--notes-file`, rotation is suggested
  (asked once on the developer channel, never blocking), and profile/code drift
  found during a release is corrected in the release commit.

### Changed

- `harness-audit` and `marketing-video` skills: reference fixes and updated
  campaign trends template.
- Ticket layout reference documents the release record location under
  `<git-common-dir>/bbs-release/`.

## 1.132.0 — 2026-11-14

### Added

- **`autopilot` new workflow**: in a checkout with no project,
  `/bbs:autopilot "<idea>"` (or no idea) interviews the owner, writes
  `docs/REQUIREMENT.md`, builds a prototype with one product checkpoint, runs
  `architect new`, scaffolds services with `bbs bootstrap`, sets up local
  infrastructure and a deploy config that provisions nothing, runs
  `setup-project` and `harness-audit`, passes review and QA gates, writes
  `docs/BACKLOG.md` of paste-ready autopilot lines and makes one skeleton
  commit (the only commit autopilot makes, and only on a repository it started
  from empty). Verdict `PROJECT_READY`.
- `architect`: a `new` mode for a product with no code yet.
- New shared reference `references/owner-language.md`: the standard for every
  stop a person reads; `autopilot`, `perf-audit`, `architect`, `setup-project`
  and `release` follow it.
- `marketing-video`: `mvf art` WARNs on more than two generated full-frame
  plate/background jobs (A12); a run of generated-plate scenes is a P0 in
  review.

### Changed

- `marketing-video`: every format is built in code (HTML, SVG, CSS, canvas,
  GSAP) around the real product's captures; generated art only supports a
  coded scene (texture, far layer, portrait, prop, thumbnail, reference). The
  story/pov formats and the anime preset draw the place and cast in code;
  `SCENE_GUIDE` and production notes no longer defer to the hyperframes skill.
- `perf-audit`: the report opens with a one-screen owner part (what people feel
  in seconds, why, numbered recommendations with cost, risk and the command to
  paste); routes, percentiles and ids move below a divider.
- `builder` ticks the cited backlog item and names the next one.
- `autopilot` verification: `limitations` is only for required coverage that
  could not run.
- README (five languages), docs, CLAUDE.md and llms.txt lead with the new
  entry.

## 1.131.0 — 2026-11-14

### Added

- **Phase sessions** (`bbs team task` / `team` skill): a phase that is one
  ticket now runs as a `--kind phase` Task — one Dispatch builds the ticket,
  records its work via the new `bbs team task built <task>` verb (the same
  readiness gate and work snapshot `task done` applies, without settling the
  Dispatch), then integrates, lands, reviews and QAs the phase in the same
  warm session. `task done` for a phase session is refused until the phase is
  landed and verified. See `team/references/phases.md` "Phase session".
- `scripts/foreman-cache-report.py`: recognizes Team-era transcripts (worker
  launch prompts, Orca workspace pool, `/bbs:team` invocations), groups
  workers by Task kind including `phase`, and counts the `team watch`
  keep-warm alongside the legacy `foreman watch`.

### Changed

- `autopilot`: the design approval is one in-session question — `design-ui`
  always runs as a subagent and the plan carries the UI spec + prototype
  before approval; no `/goal` block to paste for the design review. README
  (all five languages) and CLAUDE.md describe the new flow.
- `team` phases: merge a `none`-release phase into the next unless it earns
  its own boundary (named reasons only); fix review/QA/product-review
  findings in one batch per integrate-and-land round instead of one finding
  at a time; phase QA runs through the skill's QA executor subagent.

## 1.130.0 — 2026-11-13

### Added

- New shared reference `references/ui-bar.md` (and pack copy
  `packs/2build/shared/ui-bar.md`): the shared UI bar with row ids
  (jobs J1–…, ownership O1–…, components C1–…, data D1–…) that
  `ui-audit` scores against and `design-ui` designs to.
- `generate-image --limits` (image-gen): reports this machine's drawable
  pixel budget, side range and step as JSON, so callers (mvf art) size
  jobs from it. Streaming weight loads keep runs near 3.5 GiB up to a
  measured 1088×1920 on 16 GB; timeout raised to 3000 s.

### Changed

- `ui-audit` restructured around the UI bar: a product scope (the Map —
  side-by-side duplication, unfinishable jobs, complexity, text density,
  component/loading drift, UI speed, backend ground truth) joins the
  journey walk; scopes are `product` / `flow <id>` / `inventory` /
  `re-audit`; engine-truthful targets (WebKit audits in WebKit);
  production-shaped data (D1–D3) is required. Checklists, helpers,
  live-safety and the report template follow.
- `design-ui` adds "Fit the product before drawing": jobs → path first,
  one owner per fact/action, subtract in the same design, lifecycle
  states from code, named shared components; every changed screen shown
  loaded/loading/empty/failed/partly-failed on production-shaped data.
- `marketing-video`: context discipline for long campaigns (fresh agents
  for gathering, one agent per scene after your key frame, production in
  a fresh context via `mvf next`); judge rewrite (persona society +
  expert panel), art/sound/mix/flow checks upgraded, `mvf init --root`,
  hook may show the product working in the first seconds,
  picture-fills-the-frame rule; SCENE_GUIDE and pretest references
  updated.
- `qa`, `implement` and `references/handoff-contracts.md`: small fixes;
  pack `packs/2build` mirrors all of the above.

## 1.129.0 — 2026-11-12

### Added

- `bbs` help now scopes to the subcommand you mistyped (`usage_for`):
  `bbs autopilot <bad>`, `bbs team task <bad>` and `bbs ticket <bad>` print
  that command's usage instead of the top-level wall.
- New autopilot reference `references/team-assignment.md`: the contract a
  Team Dispatch assigns — plan → approval → implement → verification in one
  session, `XS`/`S` sizing shortcuts, resume and follow-up recovery.
- New shared reference `references/agent-operable.md`: defines when a
  release changed an agent-operable surface (action, status, public fact,
  API) and the tools/knowledge/eval handover bar for Soot.

### Changed

- `humanizer-vi` restructured: the skill body keeps invocation and staging;
  pattern details moved to `references/format-leftovers-and-reader.md`,
  `references/rhythm-and-inflation.md` and
  `references/staging-and-translationese.md` so the prompt stays small.
- `team` handover condensed into `references/delivery.md`; plan-approval
  points at the project-contract design checkpoint; ticket, phases,
  kickoff, execution, model-routing and product-review references updated
  for the team-assignment and agent-operable contracts.
- `autopilot` SKILL trimmed to its mode router; `release` SKILL gains the
  operating handover stage (never blocks; gaps are concerns); `qa`,
  `ui-audit`, `design-ui`, `implement`, `plan-draft` and `marketing-video`
  get the agent-operable / assignment hooks and small fixes
  (`marketing-video` flow and material handling).
- Pack `packs/2build` mirrors all of the above (25 skills; shared
  `agent-operable.md` added).

## 1.128.0 — 2026-11-10

### Added

- New `humanizer-vi` skill: the Vietnamese edition of blader/humanizer
  (MIT, adapted). It keeps the staging, inflation, formatting and leftover
  patterns, adds a translationese group (English idiom calques,
  `việc`/`sự`/`một cách` nominalization, `là` before adjectives, `được ...
  bởi` passives, `của bạn`/`hãy`), Vietnamese watch lists and examples, a
  register guide and EN → VI translation rules. Packed without the `bbs`
  prerequisite, since it never calls the CLI.

## 1.127.2 — 2026-11-10

### Added

- `marketing-video` hit-stop and impact vocabulary: a new `freeze` effect
  holds the frame on contact (shaking in real time, catching up to the
  voice), `ghosts` trails after-images on a dash, `poses` gain
  `snap: true` (hold the last pose, jump on the key), and rigs get
  `steps` for hand-drawn stepped poses; `07-craft.md` documents the blow/
  dash/impact lessons. Adapted from pixelfx (MIT); no code copied.

## 1.127.1 — 2026-11-09

### Added

- New guide `docs/performance-and-architecture.md` covering `perf-audit`
  and `architect`, linked from `docs/skills.md` and the READMEs.

### Changed

- Plugin manifests, `package.json`, the Homebrew formula and the READMEs
  now point at `2found.dev` for homepage/docs/blog instead of the GitHub
  repo; release `DOWNLOADS.md` adds a "Guides on 2found.dev" link.
- `RELEASE.md` spells out the post-release website refresh commands
  (`docs:sync:build` revision pin, `downloads:sync`, build + check) and
  the catalog/facts requirements for new docs pages and skills.

## 1.127.0 — 2026-11-09

### Added

- New `perf-audit` skill: audits one feature or the whole system's
  performance for a non-engineer owner — what users feel, causes proven
  from production signals (route templates from request logs, burst-second
  and 429-retry signatures, read-only SQL snapshot), fixes ranked easiest
  and safest first, each shipped as a ready `autopilot` requirement with
  before/after acceptance; `verify <report>` re-measures a fix.
- New `architect` skill: maps a system's verified as-is architecture and
  designs its next generation — diagrams, headroom, safety gaps and a
  staged scaling roadmap (edge, database, cache, jobs, replicas, services)
  where each stage waits for a measured trigger; writes
  `docs/architecture-next.md`, never code or config.
- Handoff contracts: `perf-audit` reports `AUDITED(<verdict>, counts)` /
  `VERIFIED(fixed/still/regressed)`; `architect` reports
  `ARCHITECTED(<scope>, findings, stages)`.
- `tests/test_perf_audit_scripts.sh` covers the log aggregator's route
  templating, id redaction and log shapes.

### Changed

- `ui-audit` reworked around end-to-end journeys (PASS/FRICTION/BLOCKED):
  backend ground truth gathered first and checked against every screen,
  dead ends, discoverability and non-happy paths; live/production audits
  get a read-only safety contract; detail split into `references/`
  (checklists, live-safety, helpers, report-template).
- `autopilot` routes performance work to `perf-audit`: a requirement
  citing its report takes the report as baseline and `verify <report>`
  as acceptance.
- `setup-project` documents that `docs/architecture-next.md` and the
  `perf-audit` profile (`docs/PERFORMANCE.md`) link from the system
  document's Sources; they are not architecture owners.
- `marketing-video` adds a craft stage and cold-viewer review: new mvflib
  modules (craft, picture, formats, fresh, viewer) and `07-craft.md` cut
  standards; the benefit is now the owner's optional call, ideas ranked by
  what the audience watched; stage 7 is reviewed by a cold viewer who
  never read the plan.

## 1.126.2 — 2026-11-08

### Changed

- `marketing-video` OmniVoice voice stage drops the ASR dropped/added-word
  judge and its re-voice retry loop: each cue is voiced once and Whisper is
  used only to time the words for captions; `--rehear` re-times the latest
  take instead of re-listening to it. The `retries` engine option,
  `mvf voice-pick --force`, and the manifest `asr`/`asr_problems` fields are
  removed — listen to every line.

## 1.126.1 — 2026-11-08

### Changed

- `marketing-video` review now contracts "judge once, fix once, ship": after
  the panel judges a cut, fix the findings and export without a second
  `mvf judge video` round; re-judge only on owner request or a
  script-level change.
