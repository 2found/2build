---
name: marketing-video
description: Plan and produce marketing videos for your own product on TikTok, YouTube (Shorts and long-form), Instagram and Facebook Reels, X and LinkedIn, for any product and any kind of video, from research to a script strangers can retell, art, voice, edit and per-platform files; you post them.
disable-model-invocation: true
---

> **Prerequisite — the `bbs` CLI.** Every command below shells out to `bbs`.
> Install it first: `brew install 2found/2build/bbs` (macOS/Linux), the release
> tarball on Linux, or WSL/Git-Bash on Windows (no Windows binary is published);
> `go run ./cmd/bbs setup` from a checkout works on any OS. Without `bbs` the
> skill reports `BBS_DEGRADED` and stops.

# marketing-video
A founder or indie dev with no marketing team gets a platform-ready video, made
by an agent. This is a manual stopgap until 2found's marketing product (2market)
ships. Follow the [preamble](../../shared/preamble.md) for bootstrap and
telemetry. Shared refs are filesystem paths beside this skill's directory, so
read them by path, not as `skill://`.

It works for any product: an app, a SaaS, a game, a book, a physical product,
a service, a course or a creator. It also works for any kind of video: a demo,
a tutorial, a story, an explainer, a testimonial, a comparison, a list, a skit
or a long-form essay.

**This skill sets the standards and the direction; the craft is yours.** It says
what a video must achieve and what must never be broken, and passes on lessons
from past campaigns. It does not prescribe a structure, a look or an edit,
and it asks for a shot list without choosing its shots. Invent those for the
product, the audience and the platform, and use whatever tool does it best.

**You own every step; `mvf` assists.** Its presets, recipes, effects and rig are
shortcuts, and each has a raw form beside it: raw HTML or SVG plates and effects,
raw GSAP tweens, hand-authored scenes and captions, extra CSS. Use those, or
another tool entirely, whenever the shortcut is not what the video needs. A
check FAILs only on a standard, or on something that would break the render,
the platform or the timing. Taste is WARN advice that you answer in writing.

**Code makes the video.** Every format, a story as much as a demo, is
built as code: the place, the characters, the lettering and the motion are
HTML, SVG, CSS, canvas and GSAP, beside the real product's captures. Image
generation only supports a coded scene. It can give a texture, a far layer
behind coded parts, a portrait or a prop that the code moves, a thumbnail,
or a reference. It never gives the scene itself. A video of generated
pictures panned and zoomed under text is a slideshow, and slideshows have
been the weakest cuts this skill has made, xianxia above all. A full-frame
plate is the rare exception, and you answer it in writing (A12).

**The default look is cel-shaded 3D anime, all in code**
([07 Anime](references/07-anime.md)): figures in cloth that moves, a real
camera, light, weather and impact frames. A video starts there unless the
owner, the brief or the channel's brand names another look, or nobody is in
it (a demo made of real screens). Its places, cast and lettering are still
designed for this video. `campaign.json` keeps `"style": "none"`: the flat
presets (`stickman`, `ink`, `anime`) and the code-drawn rig are for a video
that names one ([07 Production](references/07-production.md#the-key-frame)).

**Any other look moves as smoothly as the default.** The
[motion bar](references/07-craft.md#the-motion-bar) holds for a stickman, an
ink drawing, a chart or a screen demo alike. Smooth is half of it: a cut also
acts as much as the best one the owner approved (`mvf motion <proj>`).

One campaign is one folder, `marketing/channels/<channel>/<slug>/` by
default (`$MVF_MARKETING_DIR` replaces `<repo>/marketing`: a host that keeps one marketing folder for the team sets it, with `$MVF_LIBRARY` for the library, and runs mvf from any directory). Each stage leaves one artifact on disk, so the work survives a crash
and can be audited. The channel folder holds what every episode shares:
`AGENTS.md`, a bible and production notes in `docs/`, owner decisions
(`docs/03-decisions.md`: an open one follows its **Proposed** option until a
**Decided:** line), `pack/campaign.json` (brand, colours, fonts, pronunciations:
the source of the library's product pack, copied over it at every `mvf init`,
so edit it there), `pack/series/<name>.json` overlays, `brand/` (logo, cast sheet, the cast's shared drawing code: [07-production](references/07-production.md#characters-drawn-in-code)) and `metrics/`
(`videos.csv`, `weekly.md`). The campaign holds one video's stages.
What a later video uses lives in the library, `<repo>/.babysit/marketing-video/library/`:
the product pack (facts, captures, audience, trends, brand), each subject's
material, the history of every angle and script, formats and production code.
`mvf init --subject` starts from it and a final `mvf export` saves into it.
Read it with `mvf library`, never by opening earlier campaigns; once
`mvf library check <campaigns dir>` says SAFE, the campaign folders can be deleted.

The units have film names, and the files keep their own:

| Film | Here | What it is |
| --- | --- | --- |
| show | channel, and a `series` in it | the cast, places, look and bible every episode shares |
| episode | campaign (`campaign.json`) | one video and its stages |
| scene | beat (`beats[]`, `B03`, `compositions/B03.html`) | one spoken line and the scene file that shows it |
| shot | `beats[].shots` | one framing inside a beat: size, subject, angle, the word it cuts on ([shot list](references/07-production.md#the-shot-list)) |
| set | `place` and its `view`s | a place drawn once in the shared code, filmed from named setups |

## How it runs
The owner touches a campaign three times, and the agent does everything else.
1. **The brief.** What to promote, the goal, and where it goes (platforms,
   language); the viewer benefit only if the owner names one. Ask once, only for what the request leaves out,
   and write every other assumption into `campaign.json`. The channel's `AGENTS.md`, `docs/` and decided
   decisions answer first; a channel's own `bin/` script, when it has one, opens the campaign.
2. **The script.** The owner reads the winning script's page (`mvf sheet
   <sid>`) and says yes, no with a reason, or "you decide" (`mvf approve`).
   This happens on the campaign's first video; nothing is voiced before it.
3. **The cut.** The owner watches the delivered files and posts them.

### Contexts
A campaign runs for hours, and a context that carries every download and
every scene's code loses the brief. Keep the main context for reading the
material, writing and deciding, and give the rest to fresh agents, each
with a brief on disk and a result on disk. Scene agents and review helpers
run on the strongest model available (Opus on Claude Code); gathering and
capture agents run on the mid-tier one (Sonnet), since every item they bring
back carries its URL and verbatim quote, or is a file you look at, and you
pick the ideas yourself:
- **Gathering** (stages 1-3.5): downloads, frame sheets, transcripts and
  source pulls go into `00-material/` and the source lists. You then read
  the pack yourself and pick the ideas: a script written from a helper's
  summary has lost the details it needed. A gathering agent re-reads its
  whole context on every call, so its brief pastes the exact commands,
  the reference lines it needs (never "read <whole file>") and the
  `agent-browser` path from `mvf doctor`; it writes any output longer than
  about 3k characters to a file and prints only its head, and skips a
  blocked site after one try. The brief also names how much is enough (for
  example 30 top videos with transcripts) and a cap of about 40 calls; the
  agent returns when it has either, with what it has.
- **Product captures** (stage 1, or as soon as the script names a screen;
  at the latest when the script goes to the owner, for the leading script,
  so it runs while they read):
  one capture agent records every screen and recording the script needs
  into `01-product/captures/`, with the login steps, what to crop and the
  `agent-browser` path in its brief; you look at what it returns. Production
  starts with the captures on disk and never records them itself.
- **Each scene, after the key frame is yours:** one agent per scene, always
  (two or three short neighbouring beats may share one), run in parallel,
  at most four at once. Before they start, the key frame, `direction.json`,
  the shared drawing code (cast, places, helpers, fonts) and the scaffold
  are done and frozen. Each agent gets `SCENE_GUIDE.md`, the key frame, its
  beat, the storyboard with its shot list and the first and last frames of the beats beside
  it. It writes only its own scene files, reads the shared ones, and asks
  for any shared change in its result instead of making it; you make it.
  It snapshots only its own beat and returns the snapshots. When `mvf next`
  asks for a board (a video with people), the scenes are
  built in two passes with fresh agents: all of them blocked (every shot a
  still), one `mvf board` judged by a fresh helper and its faults fixed, then
  all of them animated ([the board](references/07-production.md#the-board)).
  Lay every beat's snapshot beside the key frame on one sheet, send a beat
  that drifts to a fresh fix agent with the sheet and your note (the fixes in
  parallel too), then render once.
  Renders run one at a time. A long-form cut has too many beats for that:
  give each agent one chapter (its beats are its scenes), at most four at
  once.
- **Every review:** the predict, overlap, coldread, board and viewer helpers.
- **Production as a whole:** once the owner approves the script, stage 7
  runs in fresh contexts that read the disk (`mvf next`). A production agent
  builds the key frame, the shared drawing code and the scaffold, then
  writes `07-video/<sid>/HANDOFF.md` (what is done, the beats left to build,
  the next `mvf next` step, open review notes) and ends. The main context
  dispatches the scene agents and their fixes from that file, because it
  waits cheaply: a subagent's prompt cache lasts about 5 minutes, so a
  subagent that waits on other agents or a long render writes its whole
  context again (in five campaigns, 46 such rewrites in production agents
  waiting on scene agents cost 7.5% of the tokens). A fresh production agent
  then renders, reviews and exports. Production agents copy code reused
  from an earlier campaign (the library's `code/`) into the project.
- **Budget for every stage-7 agent** (production, key frame, kit, place,
  scene, fix): the `## Budget` rules in `SCENE_GUIDE.md` hold for all of
  them, so paste them into every kit, place and fix brief. Read shared code
  by signatures, never whole files, and hand back at about 30 tool calls
  (about 150k tokens of context; an agent cannot see its context size), 50
  for an agent that animates, or before a long wait. A production agent hands
  back through `HANDOFF.md`;
  the caller starts a fresh agent from it. Each fix round after a review
  starts fresh the same way, from the review notes and file paths.

These roles are part of their stage, so a harness's or caller's general
default against subagents does not cover them; the user's own instruction not
to use them does. Then, or with no agent tool, work in one context and re-read
`campaign.json` and the script before each stage.

Between those points the agent loops on **`mvf next`**, which names the one
next action and says whether the agent or the owner takes it. The agent does
the action, runs its check, and asks again. `mvf status` shows the whole
board. A FAIL blocks; a WARN is advice to follow or answer in writing.
An `AGENT:` line is a step mvf cannot do, such as a page that needs a
browser or a video it cannot read. Do it yourself before that stage's check.

### Backbones
| Job | Engine | First use |
| --- | --- | --- |
| Edit and render | HyperFrames (HTML to video, `npx hyperframes`, Node 22+) | the first scaffold downloads the pinned version |
| Voice | OmniVoice (clone or designed voice; Whisper times the words) | uv builds its environment on the first take (about 2 GB, once) |
| Picture parts (optional; supporting code, never the scene) | the `image-gen` skill (Qwen Image 2.1 Turbo, RMBG-1.4 cutouts) | nothing: no video needs it. Its weights are about 10 GB, so set it up only when the owner asks |
| Judge (optional) | Micro Fish on the user's Soot: a society of persona Soots on a shared feed, and an expert panel | the user signs in to a provider and names the model, then `mvf judge setup`. Without it `mvf next` runs the agent panel in 06-pretest.md instead |

Run **`mvf doctor`** before the first video. It checks each backbone and
prints the fix for anything missing. The image generator is optional: without
it, draw every part in code. Micro Fish rows are `WARN`, never
blocking — the video ships with an `agent-panel` pre-test. The agent fixes
what it can; for Micro Fish itself, only the user can:
- **Signing in to an AI provider for Soot.** Ask the user to run
  `! soot login <provider>`. Never ask for, paste or write a key.
- **Naming the judge model on first use.** Ask once, offer the providers that
  `mvf judge status` lists as signed in, then run `mvf judge setup --provider
  P --model M`.
- **When a Micro Fish run dies on the provider** (credits out, auth rejected,
  model refused — `mvf` says so in its error), do not keep resuming: the run
  is dead until the user changes something. Offer the fix, and keep going
  with the agent panel.

Other engines plug in as extensions, but these four are the defaults the
checks expect.

## Stages
| # | Stage -> artifact | The bar it clears | Reference |
| --- | --- | --- | --- |
| 0 | brief -> `campaign.json`, material -> `00-material/` | goal and KPI, the viewer `benefit` only when the owner names one, brand, platforms, constraints; what people already like or know about the product | [00](references/00-brief-material.md) |
| 1 | product -> `01-product/facts.json` | every claim the video may make, sourced and dated; real screens | [01](references/01-product.md) |
| 2 | audience -> `02-audience/segments.json` | who it is for, by need, from evidence, in their words | [02](references/02-audience.md) |
| 3 | trends -> `03-trends/trends.json` | what the platform rewards this fortnight, observed | [03](references/03-trends.md) |
| 3.5 | research -> `03-research/research.json` | what the audience asks, what the most-viewed videos say, the specific details; one idea picked per candidate script, each built on something from inside the subject and ranked by what the audience already watched | [03b](references/03b-research.md) |
| 4 | strategy -> `04-strategy/angles.json` | 2-3 angles, each a benefit for a segment, standing on facts, its pitch picked by strangers, checked fresh against the obvious videos and this owner's past ones | [04](references/04-strategy.md) |
| 5 | script -> `05-scripts/<sid>.json` | 3 candidate scripts, each delivering its benefit early and in plain words, complete enough that a stranger can retell it, written from its ending, with 2-4 key moments, hook variants and platform copy; the kind of video and its channels from the [atlas](references/formats.md) | [05](references/05-script.md) |
| 6 | pre-test -> `06-pretest/<round>/decision.json` | Micro Fish (or another honest test) picks one script and one hook, and strangers can retell what it told them; the owner reads the winner before production | [06](references/06-pretest.md) |
| 7 | video -> `07-video/<sid>/` | one video: a sized shot list, every shot judged as a still before it moves when the video has people, real product, the picture drawn in code (approved art only as its parts), measured audio, reviewed by looking, by a cold viewer who never read the plan, and judged by a simulated panel | [07](references/07-production.md), [craft](references/07-craft.md) |
| 8 | delivery -> `08-delivery/<sid>-<canvas>/<platform>/` | the platform's specs, QA, captions, copy, AI labels | [08](references/08-delivery.md) |

Open only the reference for the stage you are in, and only the sections you
need: `rg -n '^## ' references/<file>.md` lists them, and the Bar comes first.
Stages 1-4 are research, so a
guess is written down as `inference`, never as a fact. Go back a stage whenever
the evidence says so. Run only the stages the user needs, and say where you
stopped.

## Standards (FAIL in the checks; breaking them costs people)
- **Something from inside worth retelling, and a use.** A stranger stays for
  something from inside the subject: a scene, a twist, a line, a rule of its
  world, a fact they did not know. They save and send the video for what it
  does for them: something to apply, decide, understand or do. A video needs
  both. A story with nothing to keep fails the second half. A guide about the
  product with nothing from inside it fails the first. Facts about the
  product's packaging (its length, price, size, where to get it)
  are neither, so give them one line at most. Each angle picks its `benefit`;
  the campaign sets one only when the owner asks. Every script says in plain words
  what the viewer can use (`spine.use`). For an `answer` the use *is* the
  answer, in the topic's own words; only a lesson, a decision, a match or a
  how-to is turned into advice about the viewer's life.
- **Understood in one hearing, and complete.** A stranger who hears the video
  once, at speaking pace, can retell what it told them in a sentence or two,
  and that retell is the answer the hook promised, not the question again, a
  slogan or "it depends". Every term the point needs gets its plain meaning
  the first time it is heard; a term it does not need is cut, never kept
  unexplained. A conditional answer names the condition and gives each
  result. A short video that leaves the viewer asking "so what is it?" has
  given nothing, however well it opens. Length follows what the viewer needs
  to follow: cut repetition and asides, never a step of the explanation.
- **Someone would pass it on.** The idea pulls strangers as a two-sentence
  pitch before a script is written ([04](references/04-strategy.md#the-pitch)),
  and cold readers of the script finish it, retell it and name somebody they
  would send it to ([06](references/06-pretest.md#bar)). The writer cannot
  waive this; the owner can. It makes a spread possible and promises none.
- **Research before writing.** Read what the audience says and what the
  most-viewed videos on the topic, and for the benefit, actually tell their
  viewers, not only how they open. Ideas come from that evidence, not from
  memory, and are ranked by it: the views of the top videos that carry the
  same kind of payload, never the writer's own scores. Never remake what an
  earlier campaign said; `mvf lint` FAILs a script whose lines repeat one.
- **Claims stand on facts.** Every quantity, price, "free", superlative or
  guarantee in a beat or in the copy names a fact id. Re-read price and limits
  before every export (re-check any older than 30 days).
- **Real product on screen.** UI is a captured screenshot or recording, never a
  drawn mock-up. A missing screen is a labelled placeholder and a report line.
  Before the product is built, its approved prototype, running, is the
  product: the video says it is being built, and a cold viewer who comes away
  thinking they can use it today fails the claim.
- **The first seconds earn the rest.** Most viewers decide within 3 s. The
  spoken hook ends near the platform's limit (2.5 s on TikTok and Shorts,
  2.0 s on X; more than 1 s over fails), X needs on-screen text because it
  autoplays muted, and frame 0 shows something. The first real value lands
  early (about 6 s for a short, 15 s for long-form; more than 2 s late fails),
  and the payoff keeps the hook's promise.
- **Measured, not hand-typed.** Timing, loudness and specs come from the
  audio and the rendered file. Estimates are labelled.
- **Rights.** Show only `own`, `licensed`, `public-domain` or `official-promo`
  material (brief, credited, with your own commentary). `unknown` may inform
  the script but never appears on screen. Never bake a licensed track into the
  file; trend sounds are added in the app.
- **No AI likeness of a real person**, and never prompt an image model with a
  real person's name. Generated art is never the product UI, a logo or words.
  Only approved art is shown. Realistic AI picture or voice is named in
  the hand-off with the platform's AI label; the owner decides whether to set
  it, and no agent switches it on by itself.
- **Honest testing.** A pre-test records its true method: Micro Fish is a
  simulated panel, never "users", and agent readers are labelled as such. The
  winner beats a control written to lose, and the panel's retell, quoted,
  matches the script's takeaway. The owner reads the first script of a
  campaign before any production.
- **One video at a time.** Write 3 candidate scripts, then pick one script and
  one hook and produce only that one. The machine does not have the resources
  for more.

## Direction (lessons, not rules)
- **Start from what people already like or know** about the product, not from
  what the product wants to say.
- **Speak to people who have never heard of it.** Use their words and their
  situation first; insider names and jargon come later, for the fans. Making
  it reach means explaining a word, not avoiding it: a script that dodges the
  terms but still leans on them ("the lower five", "level three") loses
  strangers and fans at once.
- **Short is not thin.** The checks measure the hook, the timing and the
  jargon; none of them can tell that a script said almost nothing. A script
  revised round after round to pass them shrank to a hook, two quotes and
  "both sides are half right", and the owner could not tell what it was
  about. Before any pre-test, write the retell a stranger should give, and
  check that the body actually says it.
- **Draw what the audience already pictures.** If the product, character or
  world has a known look (an adaptation, a mascot, brand art), the cast drawn
  in code takes its signature traits, and so does any generated part.
- **Whoever made the cut cannot score it.** Three cuts their maker scored 7
  of 10 had every character under a third of the frame height and more than
  60% of the frame empty; the most-viewed videos on the same topics fill
  theirs. The size on screen is measured (D16, PX6), and the score is the
  cold viewer's, given beside frames of those videos
  ([07-review](references/07-review.md)).
- **Design one frame before building them all.** The same three beats were
  built from `direction.json` and by hand: the generated scenes were a small
  rig on a flat ground, the hand-written one a lit place with figures filling
  the frame. Finish one scene by hand, compare a frame of it with the
  most-viewed references (`mvf keyframe`), and hold every scene to it
  ([07-production](references/07-production.md#the-key-frame)).
- **Agent readers judge entertainment, not benefit.** Two scripts that every
  agent panel passed were rejected by the owner because they gave the viewer
  nothing to use. Ask readers what they would use, save or send, and make
  them retell what the video told them: a reader who read the script as text
  can echo its lines without having understood them. They are also polite
  about boredom, so ask what they would tell a friend (`tell_a_friend`). If
  most readers say "nothing", the script bores, however useful it is.
- **Brand in the picture, not in the pitch.** Show the product where the value
  happens. Keep its name out of the hook, speak it once at most, and save
  selling words for one soft CTA: most viewers never reach the end, and a
  pitch reads as an ad. When the owner wants the product in the first
  seconds, let it be seen and heard working there (the real player playing,
  its own sound in a pause after the hook) while the hook still speaks about
  the subject.
- **The picture is the whole frame.** Safe zones say where text and faces may
  sit; they do not say where the picture ends. A cut built to the zones as
  if they were the canvas put every subject in the top half of the phone and
  scored 6, a template.
- **Every angle names who a viewer would send it to, and why.**
- Each reference gives its stage's bar first, then the lessons. Treat the
  lessons as evidence to weigh. Where the advice and your judgement differ,
  follow your judgement and note why.

## Tool
`mvf` is a stdlib Python CLI. Run it as
`PYTHONDONTWRITEBYTECODE=1 python3 <this-skill-dir>/tools/mvf.py <cmd>` from
inside a campaign.
- It needs python3 and ffmpeg; `yt-dlp` for video references and transcripts;
  `mvf doctor` checks the rest.
- `mvf init <slug> --product NAME [--channel C] [--series S] [--subject S]`
  writes the folder and its `.gitignore` in channel `C` (default: the product),
  first writing the channel's missing files (`mvf channel init C --product NAME`
  does only that, never overwriting) and copying its pack into the library; it
  then copies in the library's pack for the product and material for the
  subject, and merges `pack/series/S.json` (lists unioned, other values
  replaced). `--root DIR` writes `DIR/<slug>` with no channel, as before.
  For the next episode of a series, `mvf format save <name> --from <sid>`
  keeps the last one's look, captions, ambience, rigs, props and voice, and
  `mvf init <slug> --product NAME --format <name>` starts from them.
  `mvf next` says what to do, `mvf status` shows the board, and `mvf --help`
  lists every command.
- Pass `--campaign <dir>` (before the command) whenever more than one
  campaign is open or the shell's directory may move, such as parallel
  agents sharing a shell; otherwise `mvf` writes into the campaign that
  contains the current directory.
- The checks (`mvf check <stage>`, `mvf lint`, `mvf qa`) report two levels:
  **FAIL** is a broken standard and blocks the next stage; **WARN** is advice,
  so follow it or write down why not (a script's `warn_notes`). The checks
  count and match words; they cannot tell whether a script is clear. Never
  bend a script to quiet a WARN that is wrong for it: answer it.
- The voice, art, scaffold, direction, sound and export helpers are one way to
  build the video, not the only one. Any route that meets the standards is fine.
- Local engines, data sources and recipes are gitignored extensions
  ([contract](references/07-production.md#extensions)).
- Fresh helpers (`mvf predict`, `mvf overlap`, `mvf coldread`, `mvf board`,
  `mvf viewer`) get a brief with only what their role may see, a tool-call budget,
  and a short reply; the details go to a file.

The cold viewer and its fixes, the prediction and overlap tests, the writing
tells, the motion numbers, the cast sheet and the generated-design tells adapt
ideas from [cinecode](https://github.com/sarpstar/cinecode)
(MIT); no code was copied. Hit-stop, snapped and stepped poses, after-images
and the blow lessons in [craft](references/07-craft.md) adapt ideas from
[pixelfx](https://github.com/patch-gg/pixelfx) (MIT); no code was copied.

## Boundary
Never log in to, upload to or post on any platform, and never spend money (ads,
boosts, paid APIs) without the user's explicit say. Delivery ends at local
files plus caption and post text; the user posts. Keep secrets out of campaign
files, and read them from env vars only. Observe platforms logged out (pages
that need a real browser, such as TikTok, through `browse` — always request
its CloakBrowser engine, its default is plain Chromium), and do not like,
follow or comment.

## Report
```text
STATUS: DONE | DONE_WITH_CONCERNS | NEEDS_CONTEXT | BLOCKED
CAMPAIGN: <folder> | STAGES: <run / skipped and why>
FILES: <delivered paths with duration, size, loudness, QA verdict>
OPEN: <unverified trends, placeholder screens, untested hooks, what the user must watch and post>
```
