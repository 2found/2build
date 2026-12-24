# Stage 7d - Review

Output: `07-video/<sid>/<canvas>/review.json`, written after you have looked at
the draft. The checks catch a broken file. They cannot see a dull shot, a
caption over a face or a plate that melts at full size.

## Bar
- Look at the draft's frames before a delivery export. Every place that could
  break needs a still: frame 0, the hook's end, half-way, the CTA, the last
  frame, and each moment an effect or punch-in lands.
- Record what you saw, fix it, re-render, and mark it fixed.
- A delivery export refuses while a P0 is `open`. It WARNs (RV1) when there is
  no `review.json`. Use `accepted` only for a P1 or P2 kept on purpose, with the
  reason in `fix`.
- Audio stays `PENDING LISTEN` after this review: the numbers stand in for ears
  until a person listens.
- **Judge the cut with strangers** before delivery: `mvf judge video <proj>`
  ([Micro Fish](06-pretest.md#micro-fish)). Your eyes
  find broken frames; the panel finds where people leave and whether they can
  still retell it once the picture, pace and captions are real. Each expert
  P0 goes into `review.json` as an issue. Export WARNs (JV1) when a delivered
  cut was never judged.
- **Viewer first, panel on the fixed cut.** The viewer takes half a minute
  and the panel about fifteen: a panel started on the same draft judged
  frames that were already being replaced, and 3 of its 8 notes were stale.
- **Judge once, fix once, ship.** After the panel has judged a cut, fix what it
  found (or accept it in `review.json` with a reason), check the fix with your
  own eyes and `mvf score`, and deliver. Do not run `mvf judge video` again on
  the fixed cut: a second round costs the owner another ~10 minutes and tokens
  for a verdict they did not ask for. Re-judge only when the owner asks, or
  when the fix changed what the video says end to end (a new script, not a
  corrected line).

- **Look at motion on a strip, not a still.** A still shows a frame; motion is
  in the frames between. For each shot that moves, take a strip of 6–8 frames
  over the move (`ffmpeg -ss <t> -t <dur> -vf fps=8,scale=180:-2,tile=8x1`) and
  ask: does one thing lead and the rest follow? Does the cause come before its
  effect? Does a move lean back before it goes and settle after it lands, and
  does it hold long enough to be read? Does an exit take less time than its
  entrance? Is a third of the frame or less moving at once? Do the eyes look
  where the next thing happens? ([07-craft](07-craft.md#motion)) Then hold the
  whole cut to [the motion bar](07-craft.md#the-motion-bar): `mvf motion <proj>`.
- **Was the approved picture built?** Lay each shot beside its `visual` in the
  script the owner read. A person, an event or a scale that is missing is a P1
  issue, and the hand-over names every one that stays out.
- **Could this frame belong to another video?** Name any frame that a stock
  look would fill as well: see the cliché list in
  [07-craft](07-craft.md#clichés). Replace it with something only this
  video has (its character, its object, its number).
- **The stranger scores it.** `review.json` `score` (1–10) is the cold
  viewer's, on this scale: 5 a student's cut, 6 a template, 7 a working pro,
  8 an agency, 9 an award entry, with what keeps it from the next step. Three
  cuts their maker scored 7 had every character under a third of the frame
  height, and none of the reviews said so. Export WARNs without a score, or
  with one above the viewer's (RV2).

## The acting scorecard
For a cut with people. The motion number says how much moves, not whether it
acts: two cuts passed it, and an audit against broadcast anime gave them 5.8
and 5.9 of 10 for these faults (2026-12-24). The cold viewer's brief asks for
them; each miss is a red item.

| Look for | Passes when |
| --- | --- |
| A blow, a throw, a fall | the wind-up, the contact and what it does to the one hit are all seen |
| Expression | the faces at the opening, the turn and the end are three different ones, brows and eyes included |
| Strong poses | collar, sleeves and hands still hold together at the most extreme frame |
| Composition | under half of the shots have a figure centred and facing the lens |
| Places | no hill, cloud or wall is met again in a place that should be new |

## Cold viewer
You wrote the plan, so you see the plan in the frames. A fresh helper who never
read it sees the video. `mvf viewer <proj>` writes `review/viewer-brief-vN.md`:
1 fps frame sheets (each under 1 MP, the second stamped on each frame), the
quietest and strongest beats as rows of frames in order (motion does not show
at 1 fps), the
voice as heard with its times, the logline and what the video is for, the
first two seconds at a larger size, and one frame each from the most-viewed
videos research downloaded (`03-research/top/<id>/still.jpg`), as a yardstick
for the level, not a look to copy. Nothing else: no script, plan or direction
path. Give it to a fresh helper with no other context. It retells the video,
names where it would swipe, checks each frame against the voice, for breaks
and stock looks, and for framing (a subject small in an empty frame, a face
too small to read, a crop, a subject under the captions, a decorative band
that never changes), scores the cut,
names the best moment and the weakest five seconds, proposes at most three
fixes (one of them to make the best moment stronger, not to repair), and
writes `review/viewer-vN.md` ending in four lines:
```
Verdict: APPROVE | FIX | UNVERIFIABLE
Red items: 3s caption over the face; 6.5s frozen hand   (or none)
Score: 6
Retell: one or two sentences
```
A cut over 5 minutes is too long for one helper at 1 fps: its brief shows a
frame every few seconds (six sheets) and the chapter list, and asks the chapter
the viewer would leave. Then `mvf viewer <proj> --chapter K` writes one
1 fps brief per chapter (`viewer-brief-vN-cK.md`, answered in
`viewer-vN-cK.md`); give them to fresh helpers in parallel. Their red items
count with the overview's, and an unanswered one WARNs (VW1).

Each red item goes into `review.json` as an issue, fixed or accepted with a
reason. A delivery export WARNs when no viewer ran, the latest says
UNVERIFIABLE (VW1), or red items have no issue near their second (VW2).
- **A framing red item is fixed when the subject is larger**, measured on the
  new frame, not when the empty area has something drawn in it. One cut
  answered "lower half empty" on six shots with a waveform across the gap,
  marked all six fixed, and shipped with the subject still in the top half.
- **Fixes to red items get fresh eyes.** The viewer takes about half a
  minute, unlike the panel. When the red items were framing or a break,
  render again and run `mvf viewer` once more; ship on APPROVE, or with what
  is left `accepted` and the reason written. You cannot check your own
  framing fix: you made the frame the viewer called empty.
- **Staging was the board's job.** A framing, crop or covered-face item that
  first appears here in a planned shot means the board was skipped or its
  notes were not carried into the animation: look at the board sheet before
  fixing the scene ([07-production](07-production.md#the-board)).
- **Size a fix round by what it changes.** Red items with a measured target
  (a subject's size, a position, a timing, a caption's place) go to one
  helper on the mid-tier model (Sonnet), with the numbers in its brief; one
  agent per scene on the strongest model only for a scene that must be
  redrawn. One cut spent four Opus agents (about a seventh of the campaign)
  enlarging subjects, and the score stayed 6.
  Another (Kiếm Lai ep6) spent two agents, about 485k tokens, on every
  framing red item plus a redrawn climax; the next viewer still scored 6
  and named new items.
- **Fix the class, not the seconds.** A red item names the seconds the viewer
  happened to sample; the same fault (a small subject, a repeated ground band,
  a label that repeats the caption) usually sits in beats nobody named. One
  round fixed exactly the named seconds, and the next viewer scored the same 6
  for the same faults in the untouched beats. Brief each fix round with the
  class and apply it to every beat, including the unnamed ones.
- **A "late" picture may be the sampling.** The viewer sees whole seconds; a
  shot cut on a word at 23.49 s first shows on the 24 s frame and reads as
  a second late. Check the word's time before moving a shot.
- **A score the look sets is not a fix round.** When the viewer's reason for
  the score names the look ("template", "flat", "mixed art") rather than a red
  item, fix the red items only and do not re-run the viewer for the score: the
  look was set at the key frame.
- **Unless the look is still open.** A series' first video is where its
  look is cheapest to change. Before locking it for every episode, build
  the whole cut as a silent draft (estimated times, captions as the voice)
  and give it to a cold viewer. One series' first draft scored 4: shots of
  about 5 s, a peak shown as a few dots, a spirit that read as the sun and
  horns that read as a demon's. The team redrew the cast, lowered the grain,
  and rebuilt the cut with one agent per chapter from a guide of measured
  rules. A fresh viewer then scored it 6, and the owner locked that look.
- **A fresh viewer every round.** A viewer who saw the last cut checks
  whether its notes were met; a stranger sees the video. When two viewers
  disagree on taste (one asked for cool grounds, the next for warm ones),
  keep what the references and the owner chose, and act on what both name.
- **A hand-built draft gets the same brief.** When the cut is not an mvf
  project yet, write the brief by hand in the format above: per-second
  sheets with the second stamped, the first two seconds larger, a few large
  stills, the reference frame, the voice table. Never add the plan.
- **Stop when the score stops moving.** After a fix round whose viewer
  scores no higher than the one before, with no P0 open, stop: accept what
  is left with its reason and write in `score` what keeps the cut from the
  next step. One cut ran four viewer rounds that all scored 6 ("a template:
  flat illustration, little depth"); that level was set by the look at the
  key frame, and no round of fixes moved it.

| Sev | Means | Examples |
| --- | --- | --- |
| P0 | a viewer would notice and leave, or the post is wrong | a black or frozen frame, a caption over a face or the subject, stray text or a mangled hand in art, an uncited claim on screen, a wrong name or number, a draft plate, a run of beats that are generated pictures panned or zoomed under text (a slideshow) |
| P1 | it costs attention | a soft or stretched plate, a shot that does not show what the line names, a dead stretch, an effect louder than a word |
| P2 | polish | a transition that fights the beat, a colour off the look |

```json
{"reviewed_at": "YYYY-MM-DD", "looked_at": ["contact.jpg", "spot-0.jpg", "12.4s still"], "score": 7,
 "seen": [{"at": 0.0, "what": "a hand sets a phone on the desk; '3 HOURS' over the screen"}],
 "issues": [{"sev": "P0", "at": 3.1, "what": "caption covers the product screen", "status": "open|fixed|accepted",
             "fix": "captions y up 80 px on B02"}]}
```
`seen` records what the frames actually show, which can differ from the
script's `visual`. `mvf judge video` adds each note to its beat's picture, so
the panel judges the cut rather than the plan.

## Tool
`mvf export <proj> --draft` renders a rough cut and writes `contact.jpg` and
`spot-*.jpg` in `08-delivery/`. For other moments, render stills with
`npx hyperframes snapshot` or `ffmpeg -ss`, or take frames from your own editor.
