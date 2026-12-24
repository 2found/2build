# Stage 6 - Pre-test

Output: `06-pretest/<round>/decision.json`, plus the evidence beside it. A
pre-test picks one of the 3 candidate scripts and one hook, and filters the
obvious: a hook that reads as an ad, a benefit nobody can name, a claim nobody
believes. It does not forecast views.

## Bar
An honest test establishes, for the winner:
- **It holds.** Strangers keep watching past the hook and do not swipe at the
  same dead second.
- **It explains.** Each reader's `retell` says what the video told them, and
  it matches the script's `spine.takeaway`. A retell that is only the hook's
  question, a slogan, a line echoed without its meaning or "it depends" fails
  the script, as does a stranger listing in `unclear` a term the answer
  needed. Fix the body, not the hook.
- **It gives.** Readers can name what they would do, decide or think in their
  own life (for an `answer`: the answer they now hold), and it matches the
  script's `spine.use`. A reader who writes
  "nothing", or a fact about the story or the product, fails the script
  however long they watched.
- **It travels.** Readers would save it or send it to someone, and can say to
  whom. This one stops the script (PRE4): in the latest cold read of the
  winner, at least 3 readers with a stranger or an impatient scroller among
  them, no more than half leave before the end (going at the
  closing call to action counts as staying), more than half have something to
  tell a friend, and at least one would send or save it. When the angle's
  segment is `core` (it already knows the subject), only the readers who know
  it are counted, at least 2, and one of them must say what they now see
  differently (`changed_my_view`). The outsiders still read, and the owner sees
  when they left.
- **It beats something real.** In a feed with real videos of known views and a
  script already rejected (the control), the candidate ranks above the control.
  If the control wins or ties, the panel cannot tell, and its other answers
  mean nothing.
- **The owner reads it.** On a campaign's first video, the owner reads the
  winning script before any voice or art is made: `mvf sheet <sid>` writes
  the page they read (picture, text and voice per second, the panel's table,
  the retell and the expert flags), and `mvf approve <sid> --verdict
  approved|rejected|delegated [--note]` records their word. `mvf voice` waits
  for it, and for a decision that names the script (a `skipped` round counts).
  A rejection carries the reason, which the rewrite starts from; a delegation
  carries the owner's words (`--note`). `mvf voice --owner-skip REASON` goes
  round both for a test take and records the reason in `06-pretest/owner.json`.

`decision.json` records the true method:
- `simulated-panel`, a persona-simulation tool such as Micro Fish, with its `run` id;
- `human-panel`, real people from the segment, with n;
- `agent-panel`, fresh-context subagents;
- `skipped`, with a `skipped_reason`.

Never present yourself, or agents reading your own brief, as a human panel.

`mvf check pretest` checks the latest decision; older rounds are history. It
FAILs when:
- the method is not one of those four, or a skipped round has no reason;
- a round names no `winner` or `evidence`, or a simulated panel names no `run`;
- a simulated or human panel's winner has no `retell`, or a feed answer about
  the winner has none;
- a drafted decision still has its `_todo`;
- an agent panel's winner does not travel (PRE4, above). The writer cannot
  answer this one in `warn_notes`. It becomes a WARN only on the owner's word:
  `mvf sheet` shows them each reader's answers and every warning the writer
  waived.

It WARNs when an agent-panel round has no feed, when `changes` is missing, and
when lines changed after the last cold read (PRE5).

## Micro Fish
The default evaluator. Micro Fish runs a simulated society on the user's own Soot. Every
persona is its own Soot. Each one opens a feed over a few rounds and meets one
of the videos among ordinary posts, the way a stranger would: it can scroll
past, stop, finish, like, share or comment, and what it does changes what the
next persona sees. Afterwards each persona is interviewed about the video it
met, an expert panel records what blocks it, and the numbers are counted from
what was recorded. It is a `simulated-panel`: the result is directional and
never a forecast of views.

**First use (once per machine).** `mvf doctor` lists what is missing, and
`mvf judge status` shows the Soot providers that are signed in.
- **Only the user can sign in.** If no provider is signed in, ask them to run
  `! soot login <provider>` themselves. Never ask for a key, and never paste
  or write one.
- **Only the user picks the model.** Ask which provider and model the judge
  should use, then run `mvf judge setup --provider P --model M`. This writes
  mvf's own AI config, holding only that provider entry (no secrets), records
  the choice in `~/.babysit/marketing-video/config.json`, and creates the
  Micro Fish workspace.

Skip both when the user would rather not set Soot up: the cold read below
runs the stage as an `agent-panel` round instead, and `mvf next` routes
there on its own.

Later runs reuse the choice. Set it again only when the user asks.

**Judge the scripts.**
1. Run `mvf judge scripts <sid>… --control ctl-<name> [--bench <id>]
   [--size quick|standard|deep] [--round rN]`. That is at most 4 videos: the 3
   candidates and a control (a script written to lose, `ctl-` prefix, not
   lint-gated). Each video is what a viewer gets, second by second, posted by
   the same account. Each persona is given one video and never sees the
   others, so nobody compares them side by side. Every persona runs on the
   user's own AI tokens, so the default quick run draws 2 per video and 4-8 in
   all; `--size standard|deep` (48 or 96 per video) only when the user asks.
   The interview asks each one to retell the video, how clear it was, whether
   they would act, what they would use and what put them off.
2. It writes `06-pretest/<round>/microfish/`:
   - `brief.json`, what the society was given, and `key.json`, which letter
     is which script (the personas and experts never learn it);
   - `answer.md`, the analyst's report;
   - `tally.json` and `judge.json`, the per-script numbers: the average
     watch time over the length (`avg_watch_s` / `duration_s` = `watch_pct`),
     `like_rate`, `comment_rate`, who stopped, the video's rank among the
     ordinary posts, and whether the lead is clear and beats the control.
     Few people finish a short video, so the leader is decided on
     `watch_pct`, then likes, then comments; `finished` is recorded and
     decides nothing;
   - `retell.md`, the intended retell beside the quoted ones, each marked
     with how much of the video that persona watched.
   It also drafts `decision.json`, or writes `decision.suggested.json` when a
   decision already exists.
3. Read `retell.md`. Write `retell` with the quoted lines, correct `winner` if
   the quotes and the numbers disagree, and list `changes`. Delete `_todo`.
4. Apply the changes to the script before the owner reads it. A change that
   was not tested goes in `untested`.

The audience is drawn from the persona library, ages 18-45 by default. A
campaign narrows it with a `panel` object in `02-audience/segments.json`
(`age`, `sex`, `zone`, `region`, `match`). The shipped library and feed are
Vietnamese; a campaign in another language sets `judge.library` and
`judge.context` in `~/.babysit/marketing-video/config.json`.

The provider can rate-limit a long run. Micro Fish then stops where it is and
keeps its record: `mvf judge resume --round rN` continues from there
(`--parallel 2` when progress.log shows rate limits), and
`mvf judge collect <microfish dir>` reads back a run that finished without
it. A stop that is not a rate limit — credits out, auth rejected, model
refused — is dead until the user changes something: `mvf` says so in its
error. Do not resume it; go back to the cold read below as an `agent-panel`
round and say why in `evidence`. When the control leads or ties, or the lead
is not clear, the society could not tell the scripts apart: rewrite from the
research, not the hook, or run a larger `--size`.

**Judge the cut.** `mvf judge video <proj>` (its round defaults to `v1`) puts
the cut in the same feed as one video, built from the timeline and what
review saw. `judge.json` `summary` holds the average watch time over the length,
the like and comment rates, how many stopped, where
the cut ranked among the ordinary posts, and what the experts flagged. Export
WARNs (JV1) when a delivered cut was never judged.

**A long video** (youtube-long) is judged as it is chosen: each subject is
the title and thumbnail card, the first 90 s word for word, then each chapter
by its title with its `key_moment` lines word for word and the rest
condensed, so a 17-minute script fits one subject. The interview adds `click`
(would they click the card) and `left_at` (the chapter they would leave), the
first expert is a long-form editor, and the leader is ranked on watch share
times click share. A script still too long names fewer key moments.

Without Soot, use the cold read below as an `agent-panel`, and say so (a long
video is not met in a feed: `mvf feed` WARNs).

## Direction
- **Agent readers are generous and judge entertainment.** Handed one script and
  a persona, they pass almost anything: two scripts with no swipes were rejected
  by the owner as boring or as giving nothing. Make them choose: rank the
  candidates in a feed between real videos and the control. Ask what they would
  use, save and send, and rank by "the one you would most want to save or send
  first".
- **Readers must be cold:** new readers each round, given only what a viewer
  gets (picture, on-screen text, voice, caption), never the spine or the pitch.
- **Cover the rings:** a stranger to the topic, a fan of the kind of thing and
  an impatient scroller, so a fan-only script shows itself.
- **Benchmarks have known views**, from the research's top videos, at least one
  from the benefit's own audience. Pick ones whose body holds, not only their
  opening: if every reader swipes a benchmark at its greeting, it tested the
  hook alone, and any candidate "beats something real" by default.
- **Hearing is not reading.** Readers get text they can re-read; a viewer hears
  each line once. Tell them so, and trust `retell` and `unclear` over "I
  watched to the end".
- **Read the signal.** When every hook loses readers at the same beat, fix the
  body; when one hook holds, the hook is the variable. "Reads like an ad"
  counts only when a reader names the beat.
- **Hold the script against its pitch.** One idea was one all four pitch
  readers would send; its script got one sender in four, in each of five rounds
  (2026-12-24). The line they stumbled on every time explained a cause the
  pitch had left out. When `unclear` names the same step twice, ask whether the
  pitch has it. If not, cut it or give it to the picture.
- **Never cut the explanation to keep an outsider** when the script is for
  people who know the subject ([the highlight](05-script.md#the-highlight)).
- **Read the circles apart.** A reader who leaves because it is that kind of
  story ("not my thing") says how far the idea reaches; one who leaves at a
  line says the line is wrong. Only the second is mended by rewriting. Tell
  the owner both.
- **Stop after about 3 rounds.** If readers still leave, or the use is still
  unnamed, the idea is the fault: go back to [the pitch](04-strategy.md#the-pitch)
  and the research, not to the hook. Record what is left in
  `objections`; a hook rewritten after a round goes in `untested`.
- **Set the winner's `hook`** and produce only that script
  ([07](07-production.md)).

## Cold read
`mvf coldread <sid> [--hooks H1 H2] [--round rN] [--readers N]` writes
`06-pretest/<round>/coldread/<sid>-<hook>.md`: only what a stranger gets,
second by second. One way to run it is to give each file to a few fresh
subagents, one per ring plus one impatient viewer, each with a one-line
persona. Save each JSON answer beside the file as `<sid>-<hook>.<reader>.json`; the
reader who owes the topic nothing is called `stranger`, `broad`, `impatient`,
`scroller` or `casual`, which is how PRE4 finds them.
Each answer has `felt` (each second a feeling came, and which one) and
`who_i_followed` (the person they cared about and what that person wanted):
an empty `felt`, or one that never matches `spine.feel`, is a flat script
however clear the retell is. It also has `swipe_at`, `retell`, `tell_a_friend`, `unclear`, `learned_or_felt`, `changed_my_view`, `use`,
`use_when`, `save`, `send_to`, `comment` and `reads_like_an_ad`, plus four
the retell misses: `who_or_what` (a "he", "it" or "that" whose referent was
lost), `because_gaps` (a "so" or "because" the reader could not follow),
`ending_premise` (what the ending needed that the video never set up) and
`hanging` (a line that opened something nobody closed). Three more catch what
only a listener gets wrong: `numbers` (each number as heard once, `(?)` on one
that could be heard as another or was lost by the next line), `numbers_dont_fit`
(a total, count or time that does not add up or changes between lines) and
`who_made_it` (who the reader thinks is asking, and when they found out). Fix a
`(?)` number by saying it in digits on screen as it is spoken, or by dropping
it; fix a mismatch in the script, not in the picture. `tell_a_friend` is the
one thing a reader would pass on. If most readers write "nothing", the script
bores: rebuild it on a scene, twist or rule from inside the subject. Clearer
wording will not fix it.

## Feed
1. Transcribe 2-3 real videos into `06-pretest/bench/<id>.json`:
   `{id, url, views, caption, rows: [{s: "0-2.5", picture, onscreen, voice}]}`.
   Use the first 30-45 s, from the auto-subs or a viewing;
   `03-research/top/` holds transcripts already.
2. Run `mvf feed <sid>… --control <rejected sid> --round rN [--readers 4] [--seed 1]`.
   It writes one shuffled `feed-N.md` per reader, with the clips labelled
   A, B, C… and nothing else, and a `feed-N.key.json` that only you read.
3. Give each feed to one fresh reader. Save the answer as
   `feed-N.<reader>.json`: per clip `swipe_at`, `why`, `retell`, `unclear`,
   `learned_or_felt`, `use`, `save` and `send_to`, plus a `rank`.

`mvf pretest-brief <sid>… [--round rN]` writes a verbatim brief and a
`decision.json` stub for a simulated or human panel. Keep model keys out of
chat and files.

```json
{"method": "simulated-panel|human-panel|agent-panel|skipped", "run": "id", "winner": "s02/H2",
 "evidence": "what separated the candidates (n=...)", "feed": {"ranks": {"reader": ["s02/H1", "bench:x"]}},
 "objections": [""], "changes": [""], "untested": [""], "decided_at": "YYYY-MM-DD", "skipped_reason": ""}
```
