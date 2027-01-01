# Changelog

Older releases: [CHANGELOG-ARCHIVE.md](CHANGELOG-ARCHIVE.md).

## 1.167.0 — 2027-01-02

- **Parts of a repository can be released apart.** A server and a phone app in one repository seldom reach people on the same day. List them under `release.parts` in the `delivery` block of `RELEASE.md`: a name, what its version tags begin with, and its folders. Soot then calls a change live only when every part it touches is out.
- **A release tags each part it ships**, once people can have it. A phone app counts when the store serves it, not when it is uploaded.
- **Before you add `release.parts`:** everybody who works in that repository needs this version, and Soot 0.38.0-dev.16 or newer. Older ones refuse a setting they do not know, and nothing lands until it is gone. Parts need `when: manual` and one branch for work and what is live.
- **Upgrade:** restart your coding agent.

## 1.166.0 — 2027-01-02

- **`bbs delivery land` cleans up on GitHub too.** Once the pull request is merged, its branch is deleted there as well as on your machine, so finished branches no longer pile up in the repository.
- **Only what was merged goes.** A branch stays when somebody pushed to it after the merge, or when another open pull request uses it: the command then says what it kept and why. A branch you merge by hand on GitHub is yours to delete.
- **Upgrade:** restart your coding agent.

## 1.165.1 — 2027-01-01

- **`bbs delivery land` no longer waits where GitHub runs no checks.** If every workflow of the repository is off, it merges as soon as the checks in your `RELEASE.md` passed. Before, it waited two minutes for a check that could not come.
- **Upgrade:** restart your coding agent.

## 1.165.0 — 2027-01-01

- **`bbs delivery land` cleans up after itself.** Once the pull request is merged, it removes the worktree it ran in and that branch on your machine, so finished work no longer piles up on disk. Files git ignores, such as `node_modules`, go with it.
- **Nothing you would miss is removed.** Your main checkout stays, and so does a worktree with a file in no commit or a commit that was not merged: the command then says what it kept and why. Branches on GitHub are never touched.
- **After a landing, carry on from another folder.** The one it ran in is gone.
- **Upgrade:** restart your coding agent.

## 1.164.0 — 2027-01-01

- **Every agent lands and releases your code the same way.** Write it once at the top of `RELEASE.md`: which branch work goes to, whether it takes a pull request, who merges, what must pass, and when you release. Each session reads it when it starts, and a Soot factory follows the same lines. `bbs delivery init` writes it from what your repository already does, and `bbs delivery show` says what is in force. [What you can set](.claude/skills/references/delivery-settings.md)
- **`bbs delivery land` gets a finished branch in.** It takes in what is new, runs your checks, opens the pull request and merges it once everything passed, or leaves the merge to you if you set it so. It never force-pushes, deletes a branch or releases.
- **Nothing changes for a repository without these settings.**
- **Upgrade:** restart your coding agent.

## 1.163.0 — 2027-01-01

- **The `browse` skill is now `browser-use`.** Type `/bbs:browser-use` for a quick look in the browser. `/bbs:browse` still works, so a project whose docs name it needs no change.
- **In Soot the skill is still called `browse`.** Soot has its own `browser-use` plugin, and a Soot cannot load two skills with one name.
- **Upgrade:** restart your coding agent.

## 1.162.0 — 2026-12-30

- **`bbs check` no longer reads big files again.** A repository with gigabytes of images or video that are not in git took minutes each time, and git kept a copy of every one of those files. Now only what changed is read and nothing is copied: in one repository with 7.4 GB of such files, a second check went from minutes to one second. The first check after the upgrade still reads everything once.
- **A plan is checked for missed cases before it is handed in**: each point you asked for, who else calls the code, empty values, retries, old data and the way back.
- **Copies that earlier versions left stay in your `.git` folder.** To take them out, run `git gc` in that repository when nothing else works there; git removes them once they are two weeks old.
- **Upgrade:** restart your coding agent.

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
