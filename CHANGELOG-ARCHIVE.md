# Changelog archive

Older releases moved out of [CHANGELOG.md](CHANGELOG.md) by `bbs changelog rotate`.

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

## 1.126.0 — 2026-11-08

### Added

- Team Task specs now carry a `## Prototype` section: `bbs team task show
  --spec` appends every prototype state the ticket's brief owns (a phase
  ticket: its children's), each with a `file://…/prototype.html#<id>` link,
  so workers build from the accepted prototype instead of a retyped summary.
- `qa` gains a prototype-conformance contract for changed UI: every owned
  prototype state is a case — screenshot the reference and the real build,
  compare layout, overflow and empty/error behavior, record
  `prototype-conformance.md`; an unchecked or unloadable state blocks PASS.

### Changed

- Phase QA and the delivery recap require the conformance table per
  prototype state; autopilot instructs workers to open every state link
  before building UI and to treat missing/unloadable links as `task ask`
  input.

## 1.125.0 — 2026-11-08

### Added

- New `image-gen` skill: local raster generation with Qwen Image 2.1 Turbo
  (Metal, no account, no network at generation time) and RMBG-1.4 cutouts,
  with pinned model weights in `scripts/models.json`.
- `marketing-video` gains a research stage (`03b-research`), a direction
  stage, review and formats references, and new `mvf` modules for art,
  direction, doctor, flow, judge, research, rig, sound, synth, thumbnail and
  top-videos analysis, plus a kit template.

### Changed

- `marketing-video` now targets TikTok, YouTube (Shorts and long-form),
  Instagram, Facebook Reels, X and LinkedIn for any product and any kind of
  video, end to end from research through a retellable script, art, voice,
  edit and per-platform delivery files. Its art stage draws through
  `image-gen`.

## 1.124.0 — 2026-11-02

### Changed

- `bbs ticket` is rebuilt: tickets carry explicit fields and relations
  (`blocked_by`, dependencies), gain `import`/`migrate` for legacy state, a
  `plan` view, and a company-wide dashboard view in the web UI
  (`PlanningPanel`, `TicketDetail` updates).
- Skills renamed: `release-prd` → `release`, `analytics-review` →
  `telemetry-review`. Old `/bbs:release-prd` invocations forward to `release`.

### Added

- `harness-audit` audits architecture owners and `TODO(2build)` placeholders;
  `setup-project` creates/audits architecture and release owner placeholders
  the same way.

## 1.123.0 — 2026-11-01

### Changed

- A `blocked_by` edge inside a phase no longer refuses dispatch: it delays the
  dependent until its prerequisite reports, and the dependent builds from that
  recorded tree read-only. Phase review lists only that phase's tickets.
- A contract change or re-approval mid-run no longer reads a landed phase as
  unlanded (integrate candidates match on work, not only subject). A plan held
  for a human waits warm in its ticket session (up to two hours) instead of
  parking and restarting cold. Team skill states its priorities: fewest
  sessions and dependencies, no ping-pong between sessions, no control rule
  that strands a ticket.

## 1.122.0 — 2026-11-01

### Changed

- `bbs team land` installs a `pre-push` hook: pushing base before the landed phase passes QA is refused (`--no-verify` overrides). Ticket review floor also covers privacy, tenant, erasure and retention paths. A fix commit is prefixed `Fix:` once. Old `project-seal.json` records with `waiver` stay readable.
- **Team only coordinates, merges and resolves conflicts; every other session
  fixes what it finds.** Tickets of one phase are independent: dispatch
  refuses a `blocked_by` edge between two of them, and work that needs
  another ticket's code is the same ticket or a later phase. `bbs team
  await` and `bbs ticket adopt` are gone, and with them the `refresh`
  follow-up — `team next` no longer suggests one for a changed contract, and
  `BASE_DRIFT=` is a note, since `integrate` composes on the current base. The
  lead resolves every conflict in the phase worktree itself. A handover sent
  back with feedback is fixed by one session (integrate, land, re-test), and
  a failed release by its release session, the way phase QA fixes its own;
  a consolidated heavy QA fixes its failures too. A ticket follow-up is only
  a `repair` for a session that ended without success (no diagnosis worker;
  still `BLOCKED` after it, the ticket parks) or a `redirect` after a parked
  plan answer.
- **No seal step.** A ticket's succeeded `bbs team task done` records its
  uncommitted tree as the snapshot its phase composes (`--artifacts
  <paths.json>` for an artifact-only ticket), and `bbs team integrate`
  records any edit made after it. `bbs team seal` — with `--waive`, `--fixup`
  and its waiver notes — is gone: `task done` already holds a ticket to its
  gates, and `--no-gate "<why>"` names one that does not apply. A phase
  reviews its diff once whenever a ticket left its own review to it. The phase
  state `sealed` reads `built`; a resnapshotted prerequisite no longer blocks
  its dependents, and an edited artifact no longer stales its delivery.
- **Phase QA fixes what it finds; its pass is the phase done.** The phase QA
  session fixes every failure in the owning ticket's worktree, runs
  `bbs team integrate` — which now reseals any settled ticket whose worktree
  holds edits its seal lacks (`FIXUP=<ticket>`) — lands it and re-tests what
  it fixed; nothing goes back to the lead as a `repair`. `bbs team next`
  names `integrate` while such a fix is unmerged (instead of re-running QA on
  the commit that lacks it) and `blocked` after three failed phase QA attempts.
- **Review runs once; nothing stales a recorded gate.** Subjects (tree,
  head, base, requirement, plan, policy, dependency surface) are recorded for
  audit only and never compared: editing while a gate runs, or after, is
  normal work. `review-pr --fix` records on its own post-fix tree; QA fixes,
  repairs and phase fixups are proven by their checks, never re-reviewed.
  Seals are not reopened by later worktree or evidence edits, a changed
  pinned contract is never a readiness blocker, and phase evidence stands on every later commit — a fix-forward
  commit or a later phase never re-runs what passed, and cumulative QA
  counts earlier phases' passing checks (no `--carry` needed). Phase
  evidence records even if a commit lands while its check runs. This ends the
  review → fix → review loop (one ticket ran 13 high-effort rounds, ~35% of a
  project's tokens).
- **Review effort is capped at `medium`** unless the human types the level;
  workflows and team specs never pass `high`/`xhigh`/`max`. Every review
  subagent runs on the mid tier (Sonnet); no finder routes to Haiku.

### Removed

- `bbs autopilot verification claim`, the checkpoint `baseline` scope,
  `review_tree` delta re-review, `GATE="carried: …"` adoption carry and
  seal waivers of stale gates (only a missing gate is waivable now) — all
  existed only to decide when a change staled a gate.

## 1.121.0 — 2026-11-01

### Changed

- **Phase conflicts resolve in place, not in cold repair sessions.**
  `bbs team integrate` now lays ticket-vs-ticket and ticket-vs-base conflicts
  out in the phase worktree with markers (`CONFLICT=`, `RESOLVE_IN=`) and
  exits non-zero; whoever ran it resolves there and integrates again, which
  commits the resolution (naming the files). A reseal restarts the layout; a
  `repair` session is reserved for conflicts needing real rework.
- **`land` composes on a moved base and tolerates local edits.** Base having
  advanced since `integrate` is normal: `land` recomposes the phase on the
  new tip itself (`REINTEGRATED=`). Uncommitted work in a base checkout rides
  along unless it overlaps the phase's files — then land stops and lists it
  (`LOCAL_CHANGES=`), and `land --commit-local "<message>"` commits it with
  the human's go, then lands on top. Nothing is stashed or reset.
- **`BASE_DRIFT=` early warning.** `bbs team next`/`batch` output now warns
  when base changed a file the ticket's worktree is also changing — a `refresh`
  while the ticket is fresh is cheaper than three chained repairs at
  integrate. Advisory only; integrate still resolves whatever remains.
- **`seal`/`task done` treat sibling conflicts as advisory** (`COMPOSE_WARNING=`):
  they are resolved where the phase composes and no longer cost a follow-up.
  `task done` keeps verdicts staled only by outside work adopted into the
  reviewed diff (`GATE="carried: …"`).
- **Auto-phase release confirmation.** An `auto` phase whose release would
  also carry work outside the project (other sessions' commits, uncommitted
  base changes) asks the human once with a deadline; unanswered, it is
  skipped and ships with a later release.
- **Quieter worker wakes.** Foreman batch wakes now prompt the lead with one
  plain line instead of re-invoking the skill — a live lead already has it in
  context, and each appended copy was re-read every later turn.

## 1.120.0 — 2026-10-31

### Changed

- **Team phase gates, simplified.** A Foreman ticket of any size now leaves
  `review-pr` and `qa` to its phase; the phase commit is reviewed once and
  QA'd cumulatively on the landed base. A change hitting the
  money/auth/irreversible-data floor keeps its own `review-pr`; only its QA
  waits. `bbs team await` reads a prerequisite whose gates were deferred the
  same way `task done` and `seal` do, so dependents no longer stall on a
  lead-waived check.
- **Land before phase QA; fixes land as deltas.** `bbs team land` now
  fast-forwards local base immediately after `integrate`, and cumulative
  phase QA runs on the landed commit in the phase worktree. A QA failure is
  fixed forward: the fix builds as one delta commit on top of the landed
  phase (three-way merged onto `PhaseBase`), never rewrites base history.
- **Orca worktrees.** `bbs ticket ensure --mode=worktree` and phase worktrees
  are created through `orca worktree create` when the caller runs in an Orca
  terminal on a tracked repo — they land under Orca's workspace dir and show
  as Orca workspaces; otherwise they fall back to `.babysit/worktrees/` as
  before. Never derive the path; `manifest.yaml` records it.
- **Phase cleanup closes terminals.** Landing verified phases now closes the
  workers' Orca terminals for the phase's worktrees.
- **Autopilot `orchestrate` mode is team-only.** A ticket manifest without a
  team assignee no longer routes autopilot to `orchestrate`; its manifest rows
  are milestones of that one ticket and the ticket runs `implement`.
- **`bbs team integrate` retries reuse the phase worktree** wherever it was
  created (Orca workspace dir or `.babysit/worktrees/`).

## 1.119.0 — 2026-10-31

### Added

- **`/bbs:marketing-video` skill (manual).** Plans and produces short marketing
  videos (TikTok and X first) for your own product: brief and material,
  product facts, audience, trends, strategy, a script with A/B hooks,
  pre-test, production and per-platform delivery files you post yourself.
  It never uploads, logs in to a platform or spends money. It is
  `disable-model-invocation: true`, so it loads only when invoked.
- **`mvf` campaign tool** (`.claude/skills/marketing-video/tools/mvf.py`,
  stdlib Python 3 + ffmpeg; HyperFrames renders need Node 22+). Commands for
  every stage: `init`, `status`, `gather`, `check`, `new-script`, `lint`,
  `voice`, `scaffold`, `score --bed FILE|--none`, `pretest-brief`, `export`,
  `qa`, `extensions [ls|init]`.
- **Gitignored extensions.** Data sources, voice engines, material kinds and
  recipes load from `<campaign>/extensions/`, then
  `.babysit/marketing-video/extensions/`, then `$MVF_EXTENSIONS`, then the
  skill's own `tools/extensions/` (first definition wins). `mvf init` and
  `mvf extensions init` write the `.gitignore` files. Extensions read only and
  take secrets from environment variables. Voice engines are either an
  in-process `run()` or an external `command` with a JSON job/manifest
  contract (`references/07-production.md#extensions-gitignored-per-project-or-per-campaign`).
- **Voice engines.** Built-in `files` (your own recordings, one file per
  line, timed by silence detection) and the `omnivoice` extension (local
  OmniVoice TTS via `uv run`, clone/design/rehear). No reference voices ship;
  put consented voices in the campaign's or `.babysit`'s `voices/`.

### Changed

- **Soot pack manifest.** `packs/2build/pack.json` lists `skills` directly
  (`soot/v1`); the `use` default recipe and per-skill `capabilities` are gone.
  Select the pack with `"packs": ["2build"]`. The pack now has 21 skills.
- **`release-prd`** notes that a 2found tool release also refreshes the
  agent-facing docs snapshot on `2found.dev`.

## 1.118.0 — 2026-10-31

### Added

- **Starter scaffold step.** A starter catalog template may declare `scaffold`
  argv commands that `bbs bootstrap` runs in an empty stage named after the
  project before `common/` and the template overlay it. Starter files replace
  scaffolded files; a `common/`/template collision still fails; scaffold Git
  metadata is dropped and a failed scaffold leaves no project. This lets the
  `nextjs-pnpm` starter run `create-next-app@latest` at bootstrap time instead
  of vendoring a Next.js tree. Starter releases using it require this CLI.

## 1.117.0 — 2026-10-29

### Fixed

- **OMP hook survives `bbs` upgrades.** `hooks/omp.ts` resolved the sibling
  `bbs` binary once at plugin load; the plugin cache dir is versioned
  (`…___<version>`), so `bbs install` deleting the old version broke every
  Bash call in a live session (`ENOENT` from the release gate and the worker
  report check). The sibling path is now re-checked on each call and falls
  back to `bbs` on PATH.

## 1.116.0 — 2026-10-29

Verification gates now bind the ticket's own change, not the whole checkout.

### Added

- **Ticket-scoped gate subject.** The first checkpoint written from a
  ticket's work records a baseline — `HEAD` and the paths already dirty at
  that moment — and `tree_digest` covers every path that differs from that
  `HEAD` minus the baseline-dirty ones. Another session's or the owner's
  edits in a shared checkout no longer void an open review/QA gate; an edit
  to a ticket path, or a new path joining the change, still does.
  Checkpoints without a baseline keep binding the whole tree.
- **`bbs autopilot verification claim <path>...`** adds baseline-dirty
  paths the ticket also edits into its scope. Claiming changes the subject,
  so an open gate must begin again on the new digest.

### Changed

- `skill.md`, `verification.md` and `git-flow.md` describe the scoped
  subject; the same edits are synced into `packs/2build`.

## 1.115.0 — 2026-10-29

Team keeps a decision trail the handover is written from, and its basic
design shows the alternatives it weighed.

### Added

- **`bbs team log`** appends a judgment the team took for the human —
  decision, why, an evidence pointer (commit, `path[:line]`, URL or rubric
  row) and a result — to `<parent>/decisions.jsonl`. Rows are append-only; a
  correction supersedes (`--supersedes <id>`). The lead logs assumptions,
  `--auto` and `L`/money/auth plan approvals, resizes, waiver reasons,
  pivots, surviving blockers and the human's handover answer, plus a `start`
  row on a cold resume, and writes *Decisions taken for you* from the trail.
- **Recap: Decisions and Check first.** `bbs team recap` renders the trail
  (superseded rows hidden and counted) and checks every evidence pointer
  offline: an unknown commit, a missing path, a line past the end of a file,
  or a result other than `verified` is listed under **Check first**, above
  the handover. A project with no trail says so.

### Changed

- **Alternatives in the basic design.** `design.md` opens with
  `## Alternatives considered`: criteria from the spec, then 1–2
  structurally different shapes for each one-way decision (architecture,
  data model, ticket interfaces, phase plan) and why each lost. The lead's
  brief bar rejects a one-way decision with no alternative weighed, and the
  human reads it at design review.
- **Autopilot repair loop.** Triage of a review/QA finding needs a
  reproduction that was run, or names it when it cannot run. Before the
  second attempt at a blocker the fix's premise is recorded and observed on
  the real artifact; a premise that fails stops fixing and goes to
  `investigate`.

## 1.114.0 — 2026-10-29

Foreman is now **Team**: an autonomous product team the human meets twice —
at the brief (requirement, spec, basic design) and at the handover (product
review, release go). Everything between runs without them.

### Changed

- **Renamed.** The skill is `team` (`/bbs:team`) and the CLI `bbs team`;
  `/bbs:foreman`, `bbs foreman`, `--foreman <id>` and `--foreman-id` keep
  working as aliases, and `.babysit` state, `BABYSIT_FOREMAN`, the `foreman`
  settings key and JSON fields are unchanged. New spawns use `--team-id`, and
  new watcher supervisors run `bbs team watch`.
- **Two human touchpoints.** Kickoff writes the spec back to the human with
  every question in one batch and waits for confirmation before the costly
  basic design. Only the last phase may be `ask`: `bbs team contract` refuses
  `ask` on an earlier phase, which is `none` (ships with the handover) or
  `auto` (the human allowed a mid-run release at design approval).
- **Handover and feedback.** The last phase's release request is the
  handover: a `## Handover` report rendered by `bbs team recap` (now titled
  "Team handover"). A redirect of that request makes `bbs team next` suggest
  a `repair` fix round; in-scope feedback is fixed and handed over again,
  beyond-scope feedback goes back to the design review as a contract change.
- **Safety floor at the design.** A money/auth/irreversible-data ticket plan
  no longer waits on a human when a human approved the project design it
  builds on: `approval self-resolve` clears the floor for it and the lead
  reviews it at high effort. Under a self-approved (`--auto`) design it still
  escalates.
- **Release floor counts `none` phases at their release.** A seed in a `none`
  phase carries the gate of the release it ships in, so moving it from the
  handover into an `auto` release is a lowered gate a human must approve.
- **Basic design carries a decision-complete brief per ticket** with
  prototype ids; tickets get it as `origin.design_doc`, `M`/`L` plans record
  only what it leaves open, and ticket-level `design-ui` only extends the
  parent prototype.
- **One ticket per phase by default.** A phase splits only where contexts are
  disjoint, each side is at least `M` and the saved wall time is named;
  `XS`/`S` tickets skip the plan and record `ticket_size` themselves.
- **Model routing:** `simple` re-checks run on `flash`; `simple`/`normal`
  ticket workers, integration and `normal` basic design run on `pro`.
- READMEs in every language recommend Autopilot by default and give the
  reasons to hand a project to Team; the dashboard says Teams.

### Fixed

- **A swallowed worker question wakes the lead again.** A question counts as
  delivered only once `bbs team batch show` printed it, so a wake typed into a
  busy pane (an open dialog) no longer loses it when the batch re-arms; the
  keep-warm line now asks for one `batch show` and handles pending questions
  and stalled, exited or lost workers.

## 1.113.0 — 2026-10-28

Foreman merges small tickets first and reviews them together. A 4-hour sample
of one three-ticket phase spent about 48% of worker tokens in `review-pr` and
43% in cold `repair` sessions after phase QA.

### Changed

- **Ticket size defers gates to the phase.** Under Foreman, an `XS`/`S`
  ticket runs focused checks only and leaves `review-pr` and `qa` to its
  phase; an `M` ticket runs `review-pr low` and leaves `qa`. `bbs foreman task
  done` reports `GATE="deferred to phase review: …"` and `bbs foreman seal`
  records the deferral. Size is the larger of the plan's `ticket_size` (`M`
  when unset) and the rubric applied to the worktree's own changes; a change
  touching a money/auth/irreversible-data path defers nothing.
- **The phase diff is reviewed once.** When a ticket deferred review or took
  a fixup, phase readiness requires a passing `<phase>/review` check in the
  integration evidence. `evidence --carry` never carries a review.
- **The integration session fixes small findings itself**, in the owning
  ticket's worktree: `bbs foreman seal <ticket> --fixup "<finding>"` reseals
  a settled ticket (refused while a Dispatch owns it), then `integrate` and a
  re-check of what changed. Only findings it cannot fix locally become
  `repair` Dispatches.
- `bbs foreman seal` accepts a waived gate that never ran (no accepted
  evidence), not only a stale one.

## 1.112.0 — 2026-10-27

QA from measured runs: 7 bugs that escaped a QA PASS and the token spend of
55 Claude Code QA runs (about 74% of cost is cache-read over ~126 turns on a
~135k context that existed before QA started).

### Changed

- **QA matrix adds three mandatory axes** (`qa` step 4), each tied to escapes:
  *ship surface* — cases run on the surface that ships; a fixture, stub,
  browser-mode build, dev-only DB or implementer-written payload is a named
  gap, and a primary journey on a substitute caps `flow` at C; *actor* —
  changed UI runs signed-out and as a lower-privilege user, plus a
  wrong-credential/expired-session case where session state is shared;
  *hard-to-reach states* — cancel and Escape on every guard, hidden-window,
  offline and timing probes, injection or a named gap for fixture-unreachable
  states.
- **QA execution runs in a fresh-context Executor-mode subagent** in every
  mode, Foreman integration included, whenever the harness has a subagent
  tool; inline only with a recorded reason.
- **Turn economy rule:** one script per case group with one pass/fail line
  per case, 30-line failure tails, write-once matrix/scripts/evidence, scoped
  snapshots.
- **Rubric grades are letters or `N/A: <reason>`**; repair and phase QA
  reports must carry `STATUS` and `VERDICT`.

### Removed

- QA's TaskCreate mirror and `semantic-decision` `testcase` classification
  step (0 uses in measured runs).

## 1.111.0 — 2026-10-27

Foreman follow-up loop: measured runs spent most of a phase's wall time in
cold repair, refresh and re-review sessions after the tickets themselves were
done (`docs/foreman-cache-economics.md` § Re-check 2026-10-27).

### Added

- **Compose check at `bbs foreman task done`.** A ticket session whose tree
  conflicts with a phase sibling that already reported success is refused
  with `GATE=not-composing` and `CONFLICT_WITH=<sibling>: <files>`, so the
  warm worker runs `bbs ticket adopt` and resolves it, instead of a cold
  repair after `integrate` refuses the phase. `--no-gate` still bypasses it.
- **Carried gates.** When every path changed since the ticket's
  `review_tree` came verbatim from an adopted snapshot and none of them is in
  the ticket's own diff, `task done` records `GATE="carried: …"` instead of
  refusing stale review/QA verdicts, and `bbs foreman seal` waives them with
  that reason. A moved base, a deletion, any other readiness reason or a
  missing `review_tree` is never carried.

### Changed

- **Seams have one owner per phase** (`foreman/references/topology.md`): the
  manifest's owned files include wiring lines, and a composition root,
  registration, module `index`, catalog or generated type file belongs to one
  ticket of the phase.
- **Phase QA and product review run in one integration session**; all
  findings go to one repair per owning ticket, and the re-check carries both
  attempts' passed checks. A separate product-review worker is the exception.
- **Follow-up review** covers the delta from `review_tree` at `low` effort
  unless it touches money, auth or irreversible-data paths; a disjoint
  adoption needs no review or QA re-run, and a refresh adopts rather than
  rebases.

## 1.110.0 — 2026-10-27

### Removed

- **The archetype model.** Autopilot now has one built-in workflow,
  `builder`; a project can still add its own under `.claude/workflows/`. The
  `prototyper`, `sweeper`, `grower` and `maintainer` workflows and the
  `prototype`, `sweep` and `maintain` skills are gone (telemetry: `builder`
  ran 396 times, the other four 7 in total). Handoffs no longer carry
  `LIFECYCLE:` / `TRIGGER:` lines; a follow-up is named in the handoff with
  its evidence. Instead: ask the agent for a spike; `/simplify` or
  `review-pr` for cleanup; `/security-review` for a security audit;
  `autopilot` (with `investigate`) for a bug fix.
- **`fix-pr` skill.** Ask the agent to address the PR's review comments.
- **`product-marketing-page` skill** — merged into `agent-first-docs`.

### Changed

- **`agent-first-docs` rewritten** to cover docs, quick starts and
  marketing pages around one copyable coding-agent prompt kept in a single
  source, plus agent-readable Markdown delivery.
- **Nine skills no longer load into every session.** `create-pr`, `triage`,
  `analytics-review`, `token-audit`, `ui-audit`, `setup-project`,
  `harness-audit`, `recon` and `agent-first-docs` set
  `disable-model-invocation: true` (Claude Code): they stay `/bbs:<name>`
  commands but leave the model's skill listing, roughly halving its size.
  Skills that workflows invoke stay model-invocable.

## 1.109.0 — 2026-10-27

### Added

- **Foreman HTML recap** — `bbs foreman complete` now writes
  `tickets/<parent>/recap.html` (self-contained, light/dark): the Foreman
  report, each phase's commit, file diffstat, release tag and verdict, the
  acceptance criteria and the tickets. The receipt records its path
  (`recap`); `bbs foreman recap <parent>` regenerates it. The parent report
  opens with a `## Recap` written for the human.
- **`ui-audit` skill** (Grower) — persona-driven audit of a running app's
  flows: flow inventory, PURE step ratings with an independent second rater,
  Nielsen 0–4 severities, measured thresholds (step ratio, depth, response
  limits, jargon, WCAG 2.2 AA), grade and re-audit contract.

### Changed

- **A finished Foreman stays open.** The watcher no longer closes the
  Foreman terminal after `complete`; a done Foreman leaves the watch set and
  stays idle so the human can read the recap and ask follow-ups.
- **`bbs foreman task create` requires `--kind`.** Without it the readiness
  gate on `task done` never applied, so a ticket session could report done
  before its review/QA passed. Existing scripts must pass a kind
  (`ticket`, `repair`, `refresh`, `redirect` are gated).

### Fixed

- Re-running `bbs foreman batch` during an open batch keeps delivered
  attention (reported/owed members, questions, keep-warms), so Foreman is not
  woken again for an `exited:` or question it already handled.
- Questions from a settled Dispatch no longer count as pending or wake
  Foreman; a worker blocked on its question is not nudged as stalled.
- A failed send into a reused terminal settles the Dispatch failed instead of
  leaving it open; a failed worker-terminal close is retried on the next tick.
- A repeated `task done` keeps the first report instead of overwriting it.
- The watcher no longer inherits a worker's `ORCA_TERMINAL_HANDLE`, which
  kept that worker's terminal from being closed.
- `OwedSince` is cleared once nothing is owed; the OMP `task launch` docs
  example includes `--worktree`.

## 1.108.1 — 2026-10-25

### Added

- **`todo.md`** — backlog for re-measuring Foreman token cost after the
  prompt-cache changes, with the baseline pointer and expected metrics.

## 1.108.0 — 2026-10-25

### Added

- **Prompt-cache-aware Foreman waits** — new `foreman_cache_ttl` config
  (auto: claude 3600s, others 300s). `bbs foreman task ask`/await blocking
  returns land a minute inside the agent's prompt-cache lifetime so the
  follow-up run reads a warm cache; the watcher keeps an idle Foreman's
  cache warm through long batches. `foreman_status_interval` default drops
  to 3300s to stay under the one-hour cache window.
- **Cache-warmth internals** — `agent.PromptCacheTTL()` per-agent profile
  field and `promptCacheTTL`/`blockingWaitSeconds` helpers; the batch
  watcher sends a keep-warm nudge before the cache expires, and
  `scripts/foreman-cache-report.py` reports cache economics.
- **`token-audit` skill** — audits token spend against the foreman cache
  baseline (`docs/data/foreman-cache-baseline-2026-10-25.json`), shipped
  in the 2build pack with `scripts/foreman-cache-report.py`.
- **Docs** — `docs/foreman-cache-economics.md` and
  `docs/token-economics.md`.

### Changed

- **autopilot verification, review-pr, plan-draft, foreman skills** —
  routing, phases, tickets, topology and worker-lifecycle references
  refreshed for the cache-aware lifecycle.

## 1.107.0 — 2026-10-25

### Added

- **QA executor mode** — autopilot's `qa` gate now keeps judgment in the
  session (matrix, triage, fixes, verdict) and hands the mechanical runs —
  browser driving, checks, screenshots, logs — to one mid-tier executor
  subagent that reports evidence back. `packs/2build/qa/skill.md` gains an
  Executor mode contract; autopilot's Current-session gates describe the split.
- **`bbs foreman task ask` / `task done`** — workers report to Foreman through
  `bbs foreman task` instead of raw Orca messages; autopilot's Foreman ticket
  assignment and skill docs updated.
- **`foreman.ErrTaskNotFound`** — `LoadTask` wraps it so callers asking "is a
  worker running for this task" read a missing record as "not dispatched yet".

### Changed

- **Dispatch launch mode renamed** `worker-start` → `agent-launch` in
  Foreman routing evidence; docs and skill references follow the Foreman
  Dispatch naming throughout.

### Fixed

- **Capacity reserved before a Task record exists no longer errors** —
  `taskDispatchState` treats a missing record as "no Dispatch yet".

## 1.106.0 — 2026-10-25

### Fixed

- **Foreman rebinds a dead terminal on batch handover** — when a batch is handed
  to a new coordinator whose recorded terminal no longer exists, Foreman rebinds
  to a live one instead of stalling, and the watcher reports `ORPHANED-BATCH`
  when it finds a batch with no live owner.
- **A settled worker whose terminal was lost in an Orca restart counts as cleaned
  up** — Orca reports such a dispatch as `release_unknown`, which made finish
  readiness refuse forever. A completed or failed dispatch has nothing left to
  run, so it now counts as exited like retained/released.

## 1.105.0 — 2026-10-24

### Changed

- **Foreman closes a worker's terminal as soon as its Dispatch settles** — the
  batch watcher now shuts down the worker's agent terminal at done instead of
  leaving it idle. Follow-ups go to a fresh session; `worker-retain` is for
  debugging only. Set `foreman_keep_settled_workers: true` to keep the old
  behaviour (default false). Foreman skill docs describe the new rule.

## 1.104.0 — 2026-10-24

### Added

- **Proportional gates** — a ticket whose `review-pr` or `qa` gate is missing or
  stale can be sealed with `bbs foreman seal <ticket>... --waive <review-pr|qa>[,...]
  --reason "<text>"`; the waiver is recorded and shown as a note, never a blocker.
- **`bbs foreman evidence <parent> --phase <id> --carry --from <attempt-id>[,...]
  --reason "<text>" [--except <AC-ids>]`** carries a phase's passed checks forward
  to a re-integrated phase subject. Phase readiness now counts the union of current
  passed records. Autopilot and Foreman skill docs describe proportional gates.

## 1.103.1 — 2026-10-24

### Fixed

- **Foreman woke on every worker heartbeat** — Orca's injected preamble tells
  each supervised worker to send a `heartbeat` every 5 minutes to the Run
  mailbox, and the Foreman worker transport told workers to follow it, so Orca
  typed a mail pointer into Foreman for each one and every heartbeat cost a
  full Foreman wake. The worker transport now forbids `heartbeat`/`status`
  mail under Foreman: liveness is the bbs watcher's, progress goes to
  `bbs foreman progress`, and a worker reaches Foreman only through `ask` for
  a decision outside the accepted plan, `escalation` for a blocker, and its one
  `worker_done`, which `bbs foreman batch` collects into one wake per batch.
  A stray mail pointer mid-batch gets `batch show` only — no `check`, no ack,
  since acking re-arms Orca's pointer.

## 1.103.0 — 2026-10-23

### Changed

- **`bbs foreman land` closes the phase's worker agents** — the Orca
  terminals in the worktrees it removes (ticket sessions, phase QA worker) are
  closed before removal and listed as `closed_terminals`, so claude/codex/omp
  sessions kept for repairs stop holding memory once the phase lands. Kept
  worktrees and the caller's own terminal are untouched; without Orca it is a
  no-op.

## 1.102.3 — 2026-10-21

### Fixed

- **`docs/install.md` was one unclosed code block** — the 1.101.0 edit that
  added `bbs install omp` dropped the fence closing the harness command block,
  so GitHub and the 2build site rendered everything after it as source text and
  the page lost its heading anchors. The fence is restored; the docs artifact
  is rebuilt.

## 1.102.2 — 2026-10-21

### Fixed

- **Provider-mismatch error named the wrong providers** — `agent.ValidateSettings`
  printed the agent's native provider twice and dropped the caller's request
  (`provider "xai"; its native provider is anthropic` for a grok profile asked
  for anthropic). The message now names what was requested and what the agent
  supports, in that order.

## 1.102.1 — 2026-10-21

### Fixed

- **`--help` ran the command or errored** — `bbs foreman <verb> --help` answered
  `--help needs a value` (exit 1) because the verb flags are hand-parsed, and
  `bbs ticket <sub> --help` ignored the flag and executed the subcommand: a
  help probe on `ensure` created a ticket, and one on `approval` published an
  approval a Foreman then had to drop. Both dispatchers now answer help before
  any verb runs.

- **OMP `normal` workers launched dead** — the `flash` tier bound OMP to
  `@normal`, which is not one of omp's role aliases (`@smol`, `@slow`,
  `@plan`). Every normal-complexity ticket worker printed
  `Model "@normal" not found` and exited with `No model selected`. The `flash`
  binding for OMP is now empty, so `--model` is omitted and omp uses its own
  configured default; `agent.ValidateSettings` rejects any other unknown
  `@role` before the terminal is created instead of letting the pane die.

- **`bbs foreman spawn --dir` through a symlink** — Orca keys a worktree by the
  path it indexed, so `repo add` registered `/private/tmp/x` while
  `terminal create --worktree path:/tmp/x` selected nothing and answered
  `selector_not_found`. `orca.Create` now resolves the directory before
  registering and selecting it.

- **The tool floor blocked `git checkout`** — `checkout` alone matched the
  floor's payment vocabulary, so a Foreman (or worker) reading a git command
  was refused. The phrase now needs payment context (`checkout page`, `flow`,
  `form`, …), the same shape as the other floor entries.

## 1.102.0 — 2026-10-20

### Changed

- **Explicit Foreman worker harnesses** — `bbs foreman spawn` / `adopt`
  take `--plan-worker`, `--implement-worker`, and `--qa-worker`
  (`claude|codex|omp|grok|cursor`). Omitted means this Foreman's own
  harness. Quota-driven OMP offload (`bbs foreman model --quota`,
  `foreman.models.offload`, usage > 70%) is removed; leftover `offload`
  settings are ignored.

## 1.101.0 — 2026-10-20

### Added

- **`bbs install omp`** — OMP is a first-class plugin harness. `package.json`
  declares `hooks/omp.ts` as an extension and `skills/` symlinks the canonical
  pack so [omp plugins](https://omp.sh/docs/plugins) load both. Auto-detect
  includes `omp` on PATH; `bbs update` refreshes an installed `bbs@babysit`
  marketplace plugin. Invoke `/autopilot` (no `bbs:` prefix).

## 1.100.0 — 2026-10-18

### Changed

- **Flash-first Foreman ticket routing** — ticket workers on `simple` and
  `normal` tasks now run on the `flash` tier (Claude `sonnet`, Codex
  `gpt-6.1-sol`, OMP `@normal`); only `hard` tickets reach `max`. Codex `flash`
  now binds `gpt-6.1-sol` (was `gpt-6-luna`, which stays on `lite`), and OMP
  `lite` binds `@smol`. Codex integration, QA and release work on `normal`
  tasks therefore also moves from luna to sol; override `tiers.flash.codex` to
  keep luna.
- **Strict `hard` rubric** — complexity is classified from the ticket's own
  diff, not its project or domain. `bbs foreman route --complexity hard` now
  requires `--hard-reason money|auth|security|live-data|concurrency` and
  rejects anything else; the reason is persisted with the route. Exact-session
  resumes of recorded routes are unaffected. Expect about one hard ticket in seven.

### Added

- **`design` phase class** — basic design (architecture, prototype, phase
  plan) routes on its own class: `max` for `normal`/`hard`, `pro` for `simple`.
  Overriding `routing.normal.critical` no longer moves project planning.
- **OMP quota offload** — `bbs foreman model --quota [--host <id>]` reads the
  destination host's Orca quota snapshots and moves a new `lite`/`flash`
  Claude or Codex worker to OMP when the authoritative weekly window is above
  70%. Unknown quota never offloads; `pro`/`max` work stays put. Configure with
  `foreman.models.offload` (`agent`, `from`, `tiers`, `weeklyUsedPercent`);
  `"agent": ""` disables it.

## 1.99.1 — 2026-10-17

### Changed

- **Cheaper Claude Foreman tiers** — the default `pro` tier for Claude is now
  `opus` at `medium` effort (was `high`), and `max` is `opus` at `high`
  (was `max`). Codex and omp bindings are unchanged. Override per tier with
  `foreman.models.tiers` in `settings.json`.
- **Browser hygiene** — `browse` gains a section: use the automation's own
  browser, quit it with its own close (never `kill`), and check what still uses
  a profile before reaping it. `setup-project` writes the pointer bullet and
  `harness-audit` checks for it.

## 1.99.0 — 2026-10-17

### Added

- **Phase-based Foreman projects** — Foreman splits a project into release
  phases. Each ticket runs its whole autopilot loop (plan, approve, implement,
  review, QA) in one worker session, and Foreman wakes once per phase batch.
  Plans sized S/M are self-approved by the worker; L plans are approved by Foreman.
- **One git flow, no configuration** — autopilot never commits, pushes or opens
  a PR. `bbs foreman seal` snapshots each ticket on `refs/bbs/tickets/<id>`.
  `bbs foreman await` and `bbs ticket adopt` carry sealed prerequisites into a ticket.
  `bbs foreman integrate` builds one commit per phase.
  `bbs foreman land` fast-forwards local base to the QA'd commit. It never
  stashes or resets, and it refuses when base moved or local edits overlap.
- **Advisor toolkit** — `bbs contract list|pin|status|check` versions interface
  contracts by content digest. `bbs foreman next` suggests the next steps.
  `batch show` lists each owned project's `NEXT=` steps.
  The watcher coalesces early attention (`--attention-window`).
  `bbs foreman seal` accepts several tickets.

### Changed

- **Ticket contract v2 only** — v1 checkpoints are no longer read.
  `recover` refuses one with `CHECKPOINT_V1` (exit 3), and `snapshot` marks it
  with a checkpoint-refresh obligation. Docs, hooks and READMEs (including
  translations) were swept to match HEAD.
- **The watcher no longer compacts Foreman** at batch boundaries; the agent
  compacts itself when its context fills.

### Removed

- Git-flow profiles and `BBS_FINISH` / `RIGOR` / `REVIEW_EFFORT`.
- `bbs ticket land` / `refresh` / `serve`, `surface compose` / `revert` / `clear`
  and branch mode. Use the phase flow above instead.

### Fixed

- Watcher messages are sent from the Foreman's terminal (`--from`).
  Previously the launchd watcher's batch holds and wake messages failed with
  `no_active_sender_terminal`, so Orca typed a mail pointer into Foreman for
  every worker report.
- The watcher reaches Foreman by its recorded terminal handle, because Claude
  Code retitles its terminal. It no longer reports a live worker whose terminal
  the user took over as lost.
- `bbs foreman land` resolves a submodule's working tree, so a clean
  submodule checkout is no longer refused with "local changes overlap".
- Finish readiness no longer reopens a landed child's seal when its phase
  rewrote a shared workflow file or repaired a dependency.
- `bbs foreman next` waits on a ticket whose worker holds a lease, instead of
  suggesting a duplicate dispatch. Worktree manifests record an absolute
  canonical path, and `slug` honors `BABYSIT_HOME`.

## 1.98.1 — 2026-10-16

### Fixed

- **Fix misleading shared-reference links in `autopilot`** — link labels
  in `autopilot/SKILL.md` for `finding-unknowns` and `archetypes` no longer
  prefix the label with `references/`, preventing models from attempting to
  read non-existent skill-local files under `autopilot/references/`.

## 1.98.0 — 2026-10-13

### Added

- **`setup-project` seeds Claude Code subagent defaults** — when Claude Code is
  a harness, setup merges `env.CLAUDE_CODE_SUBAGENT_MODEL: "sonnet"` and
  `subagentPromptCacheTtl: "1h"` into the project's committed
  `.claude/settings.json` if absent, so subagents run on Sonnet and keep their
  prompt cache warm across long tool waits. Existing values and every other key
  are preserved; `settings.local.json` and `~/.claude/` are never written.
- **Search rule in the 2build pointer section** — the `## 2build` template that
  setup writes into `AGENTS.md`/`CLAUDE.md` now tells agents to use `rg` instead
  of `grep`, with `rg -uu` to include gitignored and hidden files.

### Changed

- **Release no longer notifies the 2found website** — `release.yml` drops the
  repository-dispatch step; the website is synced and deployed explicitly from
  a local `2found.dev` checkout. `RELEASE.md` and `docs/install.md` updated.

## 1.97.0 — 2026-10-12

### Added

- **`bbs foreman batch`** — Foreman hands a batch of launched Dispatches to the
  detached watcher and ends its turn instead of waiting. The watcher nudges a
  worker whose pane sits idle with its Dispatch open (`--worker-idle`,
  `--worker-nudges`), holds the Foreman's own status prompts, compacts the
  session at the batch boundary, and wakes the Foreman once — Orca message plus
  pane prompt — when every member settles, or early for a question, an exited
  worker or a stall. `bbs foreman batch show <id>` prints the batch state.
  While a batch runs it keeps the Foreman's Orca Delivery unacknowledged, which
  stops Orca typing a mail pointer into the Foreman for every `worker_done`.
- **`lite` model tier** — simple tasks in normal phases route to it; Claude
  routing is now haiku (lite), sonnet (flash), opus (pro), opus at max effort
  (max).
- **`release-prd` skill** — per-repo production delivery from version/changelog
  and main sync through GitHub/package distribution, app deployment, hypercare
  and local CLI updates. `--local` runs the full delivery from the operator's
  machine when CI quota is exhausted, with workflow suspension/restoration;
  `--dry-run`, `--prepare` and `--resume` support planning and recovery.
- **2build release profile** — normal pipeline ownership and equivalent local
  CLI/pack/docs/formula delivery, with post-release install verification.

### Changed

- **Foreman parallelism** — the default worker cap is `min(16, max(2, CPUs-2))`
  (`parallel_max_workers: auto`), a standard worker costs one resource unit,
  and simulator/local-ML checks are deferred and merged into one consolidated
  heavy QA per profile so they never displace light parallel work.
- **Batch supervision of native-terminal workers** — context-only Dispatches
  (OMP) report a retained terminal while working; they are now nudged too,
  while released or user-taken-over terminals are left alone.
- **`setup-project` and `harness-audit`** — setup prepares and links a release
  profile from repository facts; audit checks release-stage coverage, command
  accuracy, local execution, workflow restoration and post-release evidence.
  Existing inline/runbook profiles remain valid without a new filename.

## 1.96.0 — 2026-10-09

### Added

- **`test` skill** — behavioral test creation and suite optimization, with an
  `optimize` reference for shrinking weak suites.
- **`harness-audit` skill** — split out of `setup-project`: audits the coding
  harness itself, while `setup-project` keeps configuring a repository for
  babysit and points at project architecture and applicable design/deploy
  links.

### Removed

- **`bbs design` and `internal/design`** — unused compiled CLI plus the bundled
  design CSV/template guidance; `design-ui` now works from project context and
  an iterating spec instead.
- **`reason`, `social-content`, `office-hours`, `conversion-fix`,
  `copy-rewrite` and `growth-experiment` skills** — generic shortcuts removed;
  `triage` picks up the routing contracts that mattered.

### Changed

- **`plan-draft`, `implement` and `qa`** — reviewable plans are preserved and
  each skill records acceptance evidence; workflow contracts tightened.
- **Release pipeline** — the release workflow reuses the main test
  verification once and publishes the verified tag with generated notes,
  `DOWNLOADS.md`, `release.json` and checksum assets.

### Fixed

- **2build pack** — `design-ui` resolves its design data from the installed
  Soot pack instead of a checkout-relative path.

## 1.95.0 — 2026-10-08

### Added

- **Project starters** — `bbs starter` scaffolds a new project from the
  starter catalog; onboarding docs point at the stable release.

## 1.94.3 — 2026-10-08

### Changed

- **Rebranded to `2found/2build`** — repository moved under the 2found org;
  READMEs rewritten around the 2build name in all five languages with the new
  mascot.

## 1.93.7 — 2026-09-29

### Changed

- **The `bin/` directory is gone** — the last shell scripts moved into the
  Go multicall binary: `bin/setup-skills` → `bbs setup` (install/uninstall/
  build/relink, plus the pre-commit hook), `bin/bbs-ticket-lint` →
  `bbs ticket lint`, `bin/hooks/pre-commit` → `bbs hooks pre-commit`, and
  `bin/bbs-ticket-test` → the Go e2e suite in
  `internal/cmd/ticket_path_e2e_test.go`. `bin/lib/lock.sh` moved to
  `tests/fixtures/lib/` next to the bash oracle that still sources it. The
  compiled binary now lives at the checkout root (`./bbs`, still gitignored);
  `go build -o bbs ./cmd/bbs` replaces `bin/setup-skills` for a plain build.
- **`bbs update` runs setup in-process** — the checkout path no longer execs
  `bin/setup-skills`; the relink step is the compiled `setup` with stdout
  discarded, so upgrading on Windows no longer needs bash.

## 1.94.2 — 2026-10-06

### Changed

- **Docs/READMEs name all three OSes** — install instructions now state
  Homebrew covers macOS and Linux, the per-arch tarball covers Linux, and
  Windows publishes no binary (WSL/Git-Bash or `go run ./cmd/bbs setup`).
- **2build pack ships a `bbs` prerequisite** — `packs/2build` README gains a
  `## Prerequisites` section and the same note is injected into every packed
  `skill.md`, since soot inlines the skill body but never resolves the
  `../references/` links.
- **Unshipped stale one-shot docs** — removed `docs/autopilot-design/`, the
  `orca-agent-ownership` planning docs, and investigation/spike write-ups with
  no inbound references.

## 1.94.1 — 2026-10-06

### Fixed

- `bbs update` refreshes the Homebrew tap (`brew update`) before upgrading a
  coexisting or primary keg. `brew upgrade` never fetches the formula itself,
  so a same-day release previously installed the previous version.

## 1.94.0 — 2026-10-06

### Added

- **`bbs install [claude|codex|antigravity]`** installs the skill pack into
  detected harnesses (Claude Code, Codex, Antigravity). `bbs setup` now points
  at this command for published skills, and still prints the local-checkout
  marketplace registration path for development.

### Fixed

- Auto-detect no longer treats leftover `~/.claude` or `~/.gemini/config` as an
  installed harness, so `bbs setup` followed by `bbs install` on a Codex-only
  machine does not fail looking for the Claude CLI.
- `bbs update` still refreshes plugins and clears upgrade markers when a
  coexisting Homebrew copy or Antigravity plugin fails, and upgrades a Homebrew
  keg even when the running binary is a tarball/manual install.
- Runtime command failures no longer append `Run 'bbs --help'`.

## 1.93.12 — 2026-10-05

### Fixed

- Foreman preserves selected OMP models and role aliases through native idle
  terminal startup followed by Orca-supervised terminal reuse, instead of sending
  unsupported OMP model/effort overrides to `worker-start`.
- Launch verification consumes Orca's current `dispatchId` and
  `launch.effective.agent` receipt fields, rejects unready/unaccepted launches,
  and distinguishes exact-terminal transport proof from unknown native settings.

## 1.93.1 — 2026-09-24

### Added

- **Ticket DAG relationship mutations** — `bbs ticket add-child` and
  `add-relation` persist parent membership and dependency edges through locked
  ticket mutations. `remove-relation` removes a specific edge, allowing Foreman
  to update the dependency graph without editing `index.json` directly.

### Fixed

- Relationship commands reject malformed ticket indexes without overwriting
  them and preserve `duplicate_of null` as the clear sentinel.

## 1.56.0 — 2026-07-29

### Changed

- **Skills call the Go CLI as `bbs <sub>`** — every skill, workflow, and
  reference now invokes the multicall binary in its space form instead of a
  hyphenated `bbs-<sub>` alias. Only `bbs-config` and `bbs-env` ship with
  `brew install bbs`, so alias-form calls were broken for brew-only installs;
  the space form works on every install shape.
- **Preamble bootstrap collapsed to one guarantee** — the `_bbs_resolve`
  helper and its twelve `BBS_*_BIN` exports are gone (no skill body ever read
  them). In their place the preamble prepends the absolute install dirs to
  `PATH` and probes once with `bbs ticket --help`, emitting `BBS_DEGRADED` on
  stderr when no working binary is reachable. Measured ~0.025s per skill
  invocation against 0.117–0.291s for the old resolver, and 52 lines of shell
  removed. Probing rather than path-checking is deliberate: `root.go` sets
  cobra's `SilenceErrors`, so a binary predating a subcommand exits 1 silently,
  indistinguishable from a legitimate "no ticket" exit.
- **Help text follows the invocation** — usage and diagnostic strings now
  render `bbs ticket` when called as `bbs`, and `bbs-ticket` when called
  through a compat symlink, so help never hands a brew-only user a command
  that is not on their `PATH`. The symlink path stays byte-identical, which is
  what keeps the differential harnesses diffing cleanly against the frozen
  bash oracles in `tests/fixtures/`.

### Added

- **`setup-skills` puts `bbs` on your `PATH`** — the installer now builds the
  binary and symlinks `~/.local/bin/bbs`, warning when that directory is not on
  `PATH`. It also removes the pre-Go bun shim left at that path by older
  installs. Previously `bbs` landed only in `~/.claude/`, which is not a `PATH`
  directory, so a bare `bbs` in a shell worked only for users who had added it
  by hand.
- **`tests/test_preamble_bin_reachability.sh`** — runs the extracted preamble
  under `env -i` across a bash×zsh matrix covering the three install shapes and
  two failure modes, including a stale binary that exits 1 silently (a path
  check alone reports that one healthy). Replaces
  `test_preamble_bbs_resolve.sh`. Its repo-wide guard fails the build if a
  skill or doc reintroduces an alias-form call.

### Fixed

- **`update-check` and `upgrade` were dead on every real install** —
  `babysitDir()` walked up from `argv[0]` without resolving symlinks, but no
  install invokes `<checkout>/bin/bbs` directly: `setup-skills` links
  `~/.local/bin/bbs` and `~/.claude/bbs` at it and the preamble puts both on
  `PATH`. The lexical parent of whichever won was `~/.local` or `$HOME`,
  neither holding a `VERSION` — so `update-check` exited 0 silently (the
  preamble's upgrade notification never fired, and `auto_upgrade: true` did
  nothing) and `upgrade` told a healthy clone it was "not installed via git
  clone". `babysitDir()` now calls `EvalSymlinks`. A Homebrew install still
  resolves outside a checkout, which is correct: there is no clone to pull.
  This was inherited from the bash original (`$0` without `readlink -f`) and
  ported faithfully, so it is the one place the port now deliberately diverges
  from the retired oracle — the three `tests/test_bbs_update_check.sh` cases
  that pinned the bug became absolute `g0` assertions, joined by a new
  `TestBabysitDir`. It survived this long because every existing case in
  `test_bbs_update_check.sh` and `test_bbs_upgrade.sh` pins `BABYSIT_DIR` for
  sandbox safety, short-circuiting the `argv[0]` path that real installs take.
- **`--uninstall` left `bbs-analytics-cron` behind** — the bin was in the
  install list but missing from the uninstall list, so it survived as a
  dangling symlink.
- **Docs described commands that never existed** — `docs/operations.md`
  documented `bbs analytics` and `bbs doctor`, and `setup-skills --help`
  advertised a doctor step that `--full` never ran. Neither command was ever
  implemented in Go or bash; the docs now describe what actually exists.

## 1.55.0 — 2026-07-11

### Changed

- **Thin plan.md contract** — `plan-draft` now writes a **5–15 line** plan with
  inline bold labels (`**Goal:** / **Out of scope:** / **Approach:** /
  **Unknowns:** / **Verify:** / **Design:**`), replacing the old
  `## Goal/Scope/Approach/Reuse/Files/Verification/Risks/Next` headings. The
  plan carries only what a human must react to and what `implement` can't
  re-derive; task order, file lists, and step detail move to `implement`.
  - `implement` derives files and task order from the code (the plan no longer
    lists them) and reads reuse notes from the plan's `**Approach**`.
  - `qa` and the `builder` workflow read the plan's `**Verify:**` line (was
    `## Verification`).

### Added

- **PR reviewer quiz** — `create-pr` ends the PR body with 2–3 questions
  probing what the diff alone can't show (behavior riding on existing code
  paths, the consequence of a deviation, what else the change can reach), with
  answers collapsed in a `<details>` block so the reviewer self-checks before
  merging. `NEXT` reminds the human to pass the quiz first.
- **Token-skinned design prototypes** — `design-ui` mocks now inline the
  project's real tokens and imitate inventory components copied from the
  nearest real screen, so the prototype looks like the product `implement`
  builds to. Every element maps to a named `DESIGN.md` component or is flagged
  `NEW:` with a one-clause why; free-form styling only for projects with no UI
  yet.
- **review-pr living rulebook** — the review's learned rules
  (`<repo>/.babysit/review-pr.md`) now dedup against paraphrases, score by
  hits/misses with recency decay, and compact/expire when the file grows,
  sharing Swatter's entry format so both books stay mutually readable.

## 1.54.0 — 2026-07-09

### Added

- **Native task list mirroring** — multi-step skills now mirror their driving
  artifact into Claude Code's native task list (`TaskCreate`/`TaskUpdate`) as
  the visible progress view, while disk artifacts stay the durable state. New
  §Native task list in `references/preamble.md` sets the contract: seed tasks
  from the skill's artifact (`plan.md`, the QA flow matrix, workflow
  milestones), mark each `in_progress` on start and `completed` only when its
  check passes, and on cold resume rebuild the list from disk — never the
  reverse.
  - `autopilot` mirrors workflow milestones at loop entry (rebuilt from
    checkpoint + `plan.md` on cold re-entry); step skills add finer tasks to
    the same list.
  - `implement` derives its task list from `plan.md` (one task per verifiable
    unit) instead of an ad-hoc list beside the plan; deviations update both
    the task list and `## Deviations`.
  - `qa` mirrors its flow matrix one task per case, closed only when evidence
    lands.
- **Native plan mode handoff** — `plan-draft` in a developer session already
  in plan mode presents the finished draft through `ExitPlanMode` (native
  approval is the "plan accepted" checkpoint) and defers `plan.md` /
  `set-pointer` writes until after approval. Unattended runs never enter plan
  mode; `plan.md` on disk remains the accepted plan.

## 1.53.0 — 2026-07-09

### Changed

- **Builder bootstrap gate** — an unconfigured repo
  (`state_repo_configured=0`) no longer dead-ends in `NEEDS_CONTEXT`
  pointing at the developer-only `setup-project`. The builder workflow now
  seeds `.babysit/git-flow.yaml` with detected defaults (base from
  `origin/HEAD` → local `main`/`master` → current branch; `push` only when
  a remote exists; `mode: branch`) and keeps going, recommending
  `/bbs:setup-project` in the handoff for the QA harness only.
  `test_autopilot_readiness_gate.sh` now executes the seed block.
- **Git is autopilot's job, end to end** — step skills are infra-isolated:
  `implement` and `qa` never branch, commit, or push (QA fixes edit the
  checkout; the workflow commits and lands them). Autopilot init `git
  init`s a bare folder, and the builder workflow commits each skill's
  output itself. `CLAUDE.md` over-strict pattern #5 extended to cover all
  git mutations.
- **Plain-language guidance for humans** — with `INVOKER=developer`,
  autopilot leads every stop (handoff, `NEEDS_CONTEXT`, final status) with
  one plain sentence plus the exact next command to paste, so a
  non-technical user can drive a build end to end without knowing git.

## 1.52.1 — 2026-07-08

### Changed

- **Skill/reference condensation** — `autopilot` SKILL + `builder` workflow and
  the shared references (`archetypes`, `auto-decision-framework`, `git-flow`,
  `handoff-contracts`, `preamble`, `ticket-layout`, `ticket-size-rubric`)
  rewritten much shorter (net ≈ −850 lines) with the same contracts: gates,
  statuses, and file schemas are unchanged; prose and examples trimmed.
- New over-strict pattern #5 in `CLAUDE.md` (git-flow protocol belongs to
  workflows, not skills); `qa` operates on the current checkout as-is.

### Added

- **finding-unknowns reference** (`references/finding-unknowns.md`) — deriving
  unstated requirements from code and git history; wired into `plan-draft`,
  `investigate`, and `qa`. Companion blog posts under `blogs/`.

### Fixed

- **Inline `# comments` in YAML values** — `bbs-ticket` (git-flow `mode:`),
  `bbs-autopilot` (`base_branch:` / `branches.develop:`), and all
  `bbs-qa-config` scalar parsers (including the `credentials:` block, whose
  documented template carries an inline comment) now strip trailing comments
  before validating values. Covered by `test_bbs_ticket_git_flow_mode.sh` and
  `test_qa_config_loader.sh`.
- **qa/browse credential fallback drift** — `qa`'s snippet now falls back to
  the standard `QA_USER` / `QA_PASS` names like `browse`, instead of clobbering
  the values `bbs-secrets load` just exported.

## 1.51.2 — 2026-07-06

### Added

- **Standard QA credentials** — optional `credentials:` block in the qa.yaml
  simple shape naming the standard login env vars (`QA_USER` / `QA_PASS`), whose
  values live in the gitignored `.babysit/.env`. `bbs-qa-config probe` surfaces
  them as `QA_ENV_{USERNAME,PASSWORD}_ENV`; the `qa` and `browse` skills resolve
  login creds via `bbs-secrets load` and `BLOCK` (naming `.babysit/.env`) when a
  required credential resolves empty; `setup-project` seeds placeholders with
  `bbs-secrets seed`. Covered by `test_qa_config_loader.sh`.

## 1.51.0 — 2026-07-04

### Removed

- **Product mode** — deleted `bin/bbs-product`, `qa-product-mode.md`, the
  product-folder docs, `setup-workspace` templates, and the product-mode test
  suite (`test_bbs_product_*`, `test_qa_merge_*`, `test_qa_deploy_*`, the
  concurrency harness). Multi-repo work now runs through the trunk-worktree /
  merge-mode flow.
- **`babysitter` submodule** and its `.gitmodules` entry.

### Added

- **Merge mode / git-flow** — `bbs-ticket` and `bbs-slug` reworked around
  `bbs-ticket merge-base` plus cross-repo dispatch (`RELATED_*_REPO`), replacing
  product mode. New coverage: `test_bbs_ticket_git_flow_mode.sh`,
  `test_bbs_ticket_merge_base.sh`, `test_bbs_ticket_switch.sh`.

### Changed

- **review-pr** moves to a multi-agent finder/validator model; `qa` and
  `browse` SKILL docs updated; added `blogs/review-pr.md`.
