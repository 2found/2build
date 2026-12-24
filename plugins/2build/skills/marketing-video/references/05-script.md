# Stage 5 - Script

Output: 3 candidate scripts (`budget.scripts`), `05-scripts/<sid>.json`
(`mvf new-script <sid> --angle G1`).
Each carries the video, its hook variants and the platform copy (caption, X
post and thread, YouTube title, description and tags, cover or thumbnail text).
The candidates come from different angles or framings, not three polishes of
one draft. The pre-test ([06](06-pretest.md)) picks one script and one hook,
and only that one is produced.

## Bar
`mvf lint <sid>` measures against the latest voice take, or against an estimate
it labels as such. It FAILs when:
- **Benefit:** `value` or `spine.use` is empty ([The benefit](#the-benefit)).
- **Hook:** the hook has no voice and no on-screen text, or the spoken hook
  ends more than 1 s past the platform's limit (2.5 s on TikTok and Shorts,
  2.0 s on X, 5 s on long-form). Cut words to fix it; never speed the voice up.
  It also FAILs when there is no on-screen hook text while X is a platform
  (X autoplays muted), or when frame 0 has no `visual`.
- **Value:** the first beat that gives value starts more than 2 s after the
  platform's first-value time (6 s for a short, 15 s for long-form). A beat
  gives value when its role is a value role (turn, demo, proof, payoff,
  reaction, beat, apply) or when its `vo` says part of `spine.use`,
  `takeaway` or `payoff`, whatever its label. Relabelling a beat is never the
  fix; moving the answer earlier is.
- **Length:** the runtime is outside the platform's hard limits.
- **Claims:** a number with a unit, a price, "free", a superlative or a
  guarantee in a beat or in the copy cites no fact or measured material, or
  cites one that does not exist.
- **Material and rights:** cited material is unknown, stale or not showable,
  or a real person is pictured without the rights. No material is cited while
  a pack exists, unless `material_override` says why.
- **Art:** an `art` id is unknown, or is a reference sheet.
- **Copy:** a caption, post, title, description, tags, hashtags or chapters
  break the platform's hard limits.
- **Structure:** fewer than 3 beats, repeated ids, a first beat that is not
  `role: hook`, variant ids outside H2…H9, an incomplete voice mode, or a
  reference to an angle, idea, trend or platform that does not exist.

Everything else WARNs as advice: spine shape and loops, roles, recipes, the
apply beat, layers and insider words, brand placement, CTA timing, hook wording,
search terms, pacing, and whether the `vo` says the retell (W5, a word-overlap
proxy). Follow it, or answer it in `warn_notes`: an answered WARN shows as INFO
with your reason. Never bend the script to silence a WARN that is wrong for it
(a rhetorical question added for a loop check, a sentence split for a pacing
check, a role relabelled); answer it instead.

Three checks count words and cannot hear a hook or a scene, so they print as
INFO and need no answer: H6 (no search term in the hook), H7 (no word of
tension in it) and N4 (12 s with nothing new). In 29 produced scripts, 68 of
their 73 lines were answered as wrong for the video. Read them; the pre-test
decides.

## The benefit
A viewer stays, saves and sends a video for what it does for *them*. The story,
demo or joke is the proof; the benefit is the product. In one campaign, two
scripts passed every agent panel and the owner rejected both: one was a fan
recap, and one was a good story that "gave the listener nothing".
- The angle's `benefit` (lesson, decide, answer, match or how-to) is what the
  script delivers ([04](04-strategy.md#benefit)). The use rides on something
  from inside the subject that a stranger would retell. A script whose body is
  the product's packaging (length, chapter counts, where to get it) has
  nothing to retell, however useful the decision is.
- `spine.use` is the sentence a viewer could say afterwards, in plain words.
  For a lesson, a decision, a match or a how-to it is about their own life:
  "next time the build breaks I check the cache first", "I'll ask
  what it costs them before I say yes", "I'll put the chopping board under a damp towel".
- **For an `answer` the use is the answer itself**, said so the viewer can
  repeat it to whoever asked: "a level-3 warrior beats any mage below level
  6", "the fee is waived after 12 months", "the gap is the sleeve, not the
  case". It names the topic's own things, because the question did. Do not
  bend it into a life lesson: an answer turned into an aphorism ("it depends
  when you ask") is no longer the answer anyone asked for.
- **The name-deletion test** (lesson, decide, match, how-to): delete every
  name, title and piece of jargon from the script. If the use disappears with
  them, there was none. An `answer` takes the retell test below instead.
- Hand the use over before most viewers have left, not in the last line.
  Speak it to the viewer's situation, not the character's or the product's.

## The highlight
A script can be clear, moving and finished by every reader, and still explain
nothing. One was: five rounds of cold reads had cut each step an outsider
stumbled on, and the owner, who knows the subject, rejected what was left
("it has no highlight": it told a scene, and never why the scene had to
happen, 2026-12-24).
- **`spine.highlight`** states it in one sentence: a cause, a comparison or a
  rule the viewer had not put together. "He forgives his enemy" is an event;
  "the road holds one person, so his brothers had to stop the other" is a
  highlight. Lint HL1 asks for it, and the sheet shows it to the owner first.
- **Audit.** Delete the beats that carry it. If the video still stands, the
  highlight is decoration. Then ask what the people who love the subject argue
  about; a highlight that touches none of it is news to nobody.
- **Tell it through someone.** The same explanation, told as two theories side
  by side, lost readers at 12 to 27 s; put into one man's choice, it held them.
- **Names and forms of address come from the source.** How two characters call
  each other is part of who they are; do not modernise it to sound casual.

## Understood in one hearing
The bar no check can measure, and the one the owner reads for first (the
standards in SKILL.md).
- **The retell.** Before any pre-test, write in `spine.takeaway` the one or
  two sentences a stranger should say after one viewing. Then read only the
  `vo` lines, once, at speed: if they do not say that retell, in that order,
  with nothing missing, the script is not done. Lint W5 flags a part of the
  takeaway whose words the `vo` never uses; it cannot hear meaning, so the
  read-through is still yours. The pre-test asks readers for
  the same retell ([06](06-pretest.md#bar)).
- **Answer what the hook asked, in the form it asked.** "How many levels of A
  equal one of B?" wants a mapping; "which is better?" wants a verdict or the
  condition and each result; "why?" wants the cause. A turn or a counterpoint
  deepens the answer; it never replaces it. Two sides each "half right" is an
  answer only when the video says exactly which half, when.
- **Define, don't dodge.** Each term the answer needs gets its plain meaning
  the first time it is heard, in the same breath ("the first five levels,
  roughly the beginner tier"). A term it does not need is cut. Never keep the
  word and drop the meaning.
- **One word, one person.** A stranger who hears "his brother" for two men, or
  "he" for two, stops following. Audit: underline every pronoun and family
  word in the `vo`; each points at the last person named.
- **Every step the answer stands on is in the video.** If the payoff needs
  the viewer to know how the ladder is counted, the video counts it. That
  step is the explanation, not setup; budget the seconds for it.
- **Explain, don't relay.** Sources prove a line; they do not replace
  explaining it. A chain of "the book says… someone replies… the other
  answers…" hands over quotes without their meaning. Paraphrase a dense
  source line into plain speech, cite it, and quote verbatim only a line that
  is clear on its own at speaking pace.
- **Length follows the content.** A short is as long as the explanation needs
  and no longer: cut repetition, asides and qualifiers the answer does not
  use, never a step. When the explanation cannot fit, narrow the question;
  do not thin the answer.
- **The caption is a second hook, not a summary.** It is read beside the
  video while the viewer decides to stay, and its first line is all that shows
  before "more". That line makes a stranger need the video: a claim to argue
  with, a question they cannot leave, a stake, a dare to the comments. It
  never hands over the payoff, and it is not the hook line said again.
  Search words, the brand and the hashtags come after it. Read the captions
  of the most-viewed references (`03-research/top/<id>.json`) and hold yours
  beside them. A delivered caption was rejected as flat: "A diary nobody could
  read for 100 years turns out to be in simplified Chinese. Good mystery
  novel: … chapters 20-21, audio on …". It gave the twist away in its first
  sentence and then read as a catalogue entry.
- The owner reads the first script of a campaign before any voice or art.
  Agent panels judge entertainment; the owner judges benefit.

## Feeling and people
The sections above make a script clear and useful. This one makes it felt.
Ad research and the people who make anime and manga ask for the same things
here ([sources](#where-this-comes-from)).
- **Choose the feeling before the beats.** `spine.feel` names one strong
  feeling and the beat where it peaks: awe, laughter, surprise, anger, dread,
  tenderness. People pass on what stirs them and pass on less what only
  saddens them, so a sad story also gives them something that lifts: a
  choice, an answer back, someone who stands up.
- **Tension goes up and comes down.** Held at one height it turns numb. Put a
  quiet line in front of the biggest blow, and a small release (a joke, a dry
  answer, a still face) after two or three hard beats. Short bursts hold a
  viewer better than one long stretch. `tempo` marks them.
- **Somebody wants something.** By the second or third beat a viewer can name
  one person (a customer, a founder, a hero), what they want and what it may
  cost. An explainer needs one too: the theory is what that person runs into.
  In a ranking of swords the swipe came where the list stopped for a theory
  told over figures nobody had named. Names count too: lint U2 counts the
  unknown ones before half-way, in the voice, on screen and quoted in a
  `visual`, over 2 for strangers and over 4 for people who know the topic.
  A role ("the fortune-teller", "her brother") does a name's work.
- **Let them speak.** Give the peak to a short line in someone's own mouth,
  then the face that hears it. In that ranking, readers and the cold viewer
  remembered a two-word doubt ("Almost. Almost.") and a woman's flat "Not a
  problem" as she gave her future away, not the narrator's thesis.
- **Keep the decision open while it is the pull.** When viewers stay to see
  whether someone will do a thing, ask at 0 s and let the act answer after the
  price is known. Two scripts from the same facts (2026-12-24, four blind agent
  readers): in one she gave the sword away at 3 s and the narrator explained
  why, and all four left at 33 to 47 s; in the other his hand stayed out until
  31 s, three watched to the end and all four chose it.
- **The use is one plain line, after the scene.** "Here is how I understand
  it" and advice in the narrator's voice read as a lecture in both scripts.
- **The turn changes what the story is about.** A bigger version of the same
  thing is a step, not a turn. Hold back the turn, never the first piece of
  the answer; lint TN2 says how late it may come.
- **One picture carries the video.** Name in its `visual` the frame a viewer
  would keep, put it on the turn or the payoff, and spend the production time
  there first. The same ranking had its least readable shots on its number one.
- **A series ends on a pull.** After the payoff the one CTA may be the next
  episode's question, if this video raised it and did not need it. The hook's
  own question is always answered here.

### The picture, before the owner reads it
The owner approves the pictures with the words, so they are audited with the
words. Give a fresh helper the `visual` of every beat and the known looks
([adaptations](03b-research.md#direction)), and ask for each row pass or fail
with the beat. A fail is fixed in the script, where it costs a sentence.

| Look for | Passes when |
| --- | --- |
| Action | each beat has a verb a body does, and what it leaves changed |
| The image | one frame, named, would be the poster; the video opens on it or lands on it |
| Known looks | hair, face, clothes and colours match the design viewers know |
| Shapes | filled in black, each figure is still told from the others |
| Space | a floor plan fits: who sits where, which way they face, what stands between |
| The peak | it is several shots with a silent one among them, not one busy shot |
| Light | time of day, colour and the side of the light are named, and they change with the feeling |
| Faces | each strong feeling is seen on a face before anything covers it |

### Where this comes from
Most of it was measured on ads, by companies that sell ads, so it is a reason
to try a thing and never a forecast.
- TikTok, *Creative Codes*: ads opening on suspense had 16% more watch time,
  on surprise 1.7 times the view-through, on strong emotion 1.7 times the
  awareness lift; 90% of the ad recall came in the first 6 s; an early brand
  cue stays subtle and never costs the hook.
- Google, *ABCDs*: get to the heart of the story faster, feature people, one
  message, humour, surprise or intrigue, one spoken and shown ask.
- Berger and Milkman 2012 (almost 7,000 newspaper articles): awe, anger and
  anxiety are shared more, sadness less. Teixeira, Wedel and Pieters 2012 (28
  ads, 58 viewers): surprise gathers attention, joy keeps it, best in bursts.
- System1 with Pinterest 2023 (36 campaigns): a clear place, characters who
  act and a story that unfolds came with almost twice the lift in favour.
- Anime and manga: Miyazaki on *ma*, the pause left on purpose ("constant
  tension at 80 degrees all the time you just get numb"); kishōtenketsu, whose
  third part of four brings what was held back; a former *Jump* editor-in-chief
  ("characters are the most important element").

## Several audiences
Most people the feed shows a video to have never heard of the product or the
topic ([rings](02-audience.md)). A reach script works for them first:
- **Use their words and their situation** (money, time, family, work, a gift,
  being stuck) before any name, title, feature name or jargon. A word a
  stranger does not know reads as "not for me". Names can be the reveal.
- **Give each depth something.** The stranger gets the benefit. A fan of the
  kind of thing gets a familiar trope turned over. A fan of this very product
  gets the exact detail, number or line they will comment on. `layers` records
  what each one gets.
- **Keep findability.** The caption, the title and the end carry the search
  terms.
- **Say who is asking.** The post copy names the brand before the video asks
  anything (AD1), and the platform's branded-content label goes on. A viewer
  who learns at the CTA that a "tip" was an ad reads it as seeding.
- **Sound like someone telling a friend.** A solemn or salesy voice from the
  first line reads as a lecture or an ad.

## Direction
The shape is yours: a demo, a tutorial, a story, a testimonial, a comparison, a
list, a skit or an essay ([formats](formats.md) names what each kind gives the
viewer and what usually breaks it). What holds across all of them:
- **One question answered, not a topic covered.** The opening makes the viewer
  need something, and the video delivers it. Every beat raises the stakes,
  moves toward the answer or gives value; cut the rest.
- **Write for the viewer who leaves at 3 s, at 6 s and at half-way**: each
  leaves with something. No setup between the hook and the first value; the
  first piece of the explanation is value, not setup.
- **One idea per video.** Ten features are ten videos, or one shown well.
- **Specific beats generic:** the real number, the exact line, the real screen,
  one scene with a place and an action.
- **Spoken, not written.** Read it aloud at speed: short sentences, key word
  last. On screen goes the punch, and it tells the video muted.
- **The payoff keeps the hook's promise.** End on it, not on a goodbye. A
  question back to the viewer ("which side are you on?") rides after the
  answer, never instead of it.
- **Brand in the picture:** seen where the value happens, named at most once,
  one soft CTA. For a story about a book, a film or a game, the product is
  where the viewer continues it.
- **The CTA asks for what the viewer can do there, now.** A TikTok short
  that ended "find the full story on YouTube", before any full story
  existed, sent viewers to nothing, and two cold viewers named it the
  weakest line. Ask for the follow on the platform they are on, and put the
  other platform in the description or a pinned comment.
- **Each beat happens because of the last.** Read the beats in order and say
  the link aloud: "so" or "but" holds a viewer, "and then" is where the order
  could change and nobody would notice. Cut or re-order that beat.
- **`visual` is an action someone could film:** who does what to what, and
  what changes by the end of the line. "The concept of rank" or "Lan stands in
  the yard" gives production nothing but a title card or a still figure. If no
  action comes, the line is a statement: rewrite it as the moment that shows
  it. In a video with people, the opening and every key beat name an action of
  the whole body and what it leaves behind. The owner approves these pictures
  with the words, so production builds them or says what it left out
  ([the audit](07-craft.md#the-motion-bar)).
- **After the hook, stay in the story.** The beat after the hook shows the
  hook's own person or thing going on. Cold viewers put the swipe on a cut
  from a lively hook to a page of text, an app screen, or a card of title,
  author and chapter count; the source goes in a corner tag, or in a later
  beat that needs it.
- **On-screen words add, they do not echo.** The captions already print the
  voice. A card carries the number, the name, the contrast or what someone
  thinks and does not say, one at a time; the next replaces it. Lint OE1 warns
  when most cards only repeat the line, OE2 when the caption repeats the hook.
- **Write several hooks**, each a different way in: suspense (something is
  about to happen), surprise (this should not be possible), a feeling (a face
  or a line that hits at once), a question the viewer already has. Two hooks
  of one kind test wording only. The clearest becomes H1.
- **Frame 0 is the frame that stops a thumb.** Look through the first ten
  seconds for it and move it to the front. A cold viewer found it at 4 s, a
  blade's point at an eye, behind a calm figure seen from the back.
  Variants replace beat B01 only, so the pre-test isolates the hook.

What cold readers punished, in general terms:
- the world, the rules or the feature list before a person and what they want;
- polishing the same draft, when the fix was in the source (back to research);
- a vivid detail that does not touch the question;
- the tease: the hook asks, the body hints, the end asks the viewer back. The
  owner could not tell what such a script was about after many rounds that
  every check and panel passed;
- a term kept and its meaning cut, so the line needs the source to make sense;
- vague verbs ("did something shady"), where the reader wanted the act;
- a name or title used as the introduction;
- unsourced lines. Fans and users check.

## Craft
Lint WARNs on each of these (answer one in `warn_notes` when it is wrong for
the script). Control scripts (`ctl-…`) skip the key, thesis and turn checks.
A format that shows something (demo, tutorial, comparison, listicle, launch,
reaction, challenge, meme) holds the viewer by what is on screen: lint asks it
for a payoff and a takeaway, never for a question, stakes, a turn, loops or
thesis wordings. Any other format, one you named yourself too, is asked.
- **Write the ending first.** Decide the payoff line and the picture it lands
  on before the hook. Everything the ending needs is set up in the first third,
  so the last beat pays off instead of explaining. Nothing new comes after the
  payoff except the apply beat, a CTA or an end card (E1). The payoff keeps its own seconds
  after the last word: 2 s when the video ends there, 1.5 s when a CTA follows
  (E2); give the last beat `"hold": <seconds>` (a `tempo` of `hold` adds no time).
- **Key moments.** Mark the 2–4 lines a viewer should remember with
  `key_moment: true` (K1). Each holds at least 1.5 s after its last word (K2),
  so the line can land. Direction gives each one its own sound moment: one hit
  at the line's end and the bed ducked a further 6 dB over the hold, unless a
  cue already sits there or the shot sets `key_sfx: false`.
  ([07-craft](07-craft.md#key-moments)). `keys` is something else: caption
  word highlights. A key lights every word of each run of the voice that
  spells it, so write it as the voice says it ("MỘT KẺ THUA", not "28" for
  "hai mươi tám"); K3 warns on a key in neither the beat's `vo` nor its
  `onscreen`.
- **Thesis wordings.** `spine.thesis` holds 2–3 wordings of the payoff line,
  each with a different verb or stance (TH0). `mvf sheet` shows them, the owner
  picks one with `mvf approve <sid> --thesis N`, and the picked wording must be
  said in a payoff or turn `vo` (TH1). Wording is the owner's taste; the agent
  offers, it does not pick.
- **The turn has a before and an after.** `spine.turn` says what the viewer
  believed and what they believe now: "Trước: … / Sau: …", "Before … after …",
  or `{"before": "", "after": "", "kind": ""}` (TN1). Kinds that work:
  reversal (the reason flips), reveal (a hidden fact), transformation (the
  person changes), threshold (a line is crossed), mirror (the hook comes back
  meaning more), contrast (two things side by side).
- **The turn is not saved for the end.** It is usually the line a viewer
  would retell, and most viewers of a short leave before half-way. In a short
  it is heard by 60% of the runtime (TN2): open on it and let the story prove
  it, or cut what stands in front. One panel's words for a turn at 48 s of
  70: whoever left after the fight took "a good fight", not what the story
  was about.
- **Chain of questions** (an informing short): each beat answers the last
  beat's question and raises the next one, so no stretch passes without an open
  question (N3, N4 time the gaps). The next question is held in the picture or
  in a word, then answered in the very next beat. A question carried to the end
  and answered vaguely is a tease, which the owner rejects.
- **Two passes.** First pass: every step of the explanation, in order. Second
  pass: read it aloud at the voice's pace and cut filler inside lines (a
  qualifier, a repeated subject, "actually"), never a step. Lint prints the
  word count and words per second at the voice's rate (WC).
- **Tells.** Readers hear certain shapes as generated copy or as an ad, and
  stop trusting the line: a dash joining clauses (WT0; a numeric range is
  fine), "không phải X mà là Y" / "not just X, but Y", "hãy tưởng tượng" /
  "imagine…", "hành trình" / "journey", "khám phá ngay", "đừng bỏ lỡ",
  inflated words (siêu phẩm, kiệt tác, game-changer, unlock), three abstract
  nouns in a row, stacked "!" (WT1). Lint reads every `vo`, `onscreen` and
  hook variant. Say the plain thing instead.
- **Vietnamese scripts go through [humanizer-vi](../../humanizer-vi/SKILL.md)**
  in embedded mode before lint and the pre-test, and again after any rewrite
  the pre-test asks for: `vo`, `onscreen`, hook variants and platform copy.
  It catches what lint cannot hear (calques of English idioms, "việc/sự/một
  cách", bookish words in a spoken line). It changes wording only: every
  fact, number, name and quoted line stays, and a beat keeps its step.
- **Tempo.** An optional beat `tempo` (`fast`, `breath`, `hold`) says how the
  beat should feel; three alike in a row reads as one long beat (TP1).
- **Devices.** A line with a number or a comparison names a relation the
  picture can show. Give the beat a `device` (counter, dots, ladder, bars,
  compare, steps, html), or `"device": "none"` when the picture already shows
  it (DV1). Direction checks the device is on screen.

## Tool
`mvf new-script <sid>` writes the template (`tools/templates/campaign/script.json`);
`mvf lint <sid> [--hook H2] [--take latest|none|tNN]` runs the checks. When the
evidence says a candidate should be replaced, pick the new idea in research and
unpick the old one, point an angle and its `plan` row at the new idea, and run
`mvf new-script <new-sid> --angle G…`. Then delete the old script and its sheet,
so only live candidates remain. The keys the tool reads:

```json
{"id": "s01-name", "angle": "G1", "format": "demo", "recipe": "product-demo", "language": "en",
 "value": "what the viewer walks away with", "hook": "H1",
 "layers": {"broad": "", "genre": "", "core": ""},
 "spine": {"question": "", "stakes": "", "turn": "", "payoff": "", "takeaway": "", "use": "", "highlight": "", "feel": "",
           "thesis": ["wording 1", "wording 2"], "loops": [{"id": "L1", "q": "", "open": "B01", "close": "B04"}]},
 "voice": {"mode": "recorded|clone|design|preset|none", "ref": "", "instruct": "", "name": "", "engine": "", "speed": 1.0},
 "beats": [{"id": "B01", "role": "hook", "vo": "", "onscreen": "", "visual": "", "shots": [], "facts": [],
            "material": [], "art": [], "keys": [], "voice": "", "key_moment": false, "tempo": "", "device": "", "chapter": ""}],
 "variants": [{"id": "H2", "vo": "", "onscreen": "", "visual": ""}],
 "material_override": "",
 "warn_notes": {"V2": "why this advice does not fit", "U1 s01[H2]": "a note for one place only"},
 "platforms": {"tiktok": {"canvas": "9x16", "caption": "", "sound": "original|trend:T1", "cover_text": "", "cover_at": 0},
               "x": {"post": "", "thread": [], "cover_text": "", "facts": [], "premium": false},
               "youtube": {"title": "", "description": "", "tags": [], "cover_text": ""},
               "youtube-long": {"canvas": "16x9", "title": "", "description": "", "tags": [], "thumbnail_text": ""}}}
```
- `hook` is the variant the video is made with: only it is voiced and produced.
- `chapter` (long-form only) titles the chapter this beat opens
  ([formats](formats.md)); leave it out on every other beat.
- `shots` lists the visible changes planned inside a beat (a cut, a push, a
  reveal); the pacing check counts them, so a long spoken sentence stays one
  beat. A candidate script may list them as words; the produced one gets a
  sized shot list after the owner's word
  ([07-production](07-production.md#the-shot-list)).
- `warn_notes` answers WARNs, keyed by code (`"V2"`) or by code and place as
  lint prints it (`"U1 s01[H2]"`). A rule of the whole channel (episodes of
  two minutes, a cover of ten words) is answered once, by code, in the
  `warn_notes` of the channel's `pack/campaign.json` or `pack/series/<name>.json`:
  new campaigns take it into `campaign.json`, where it answers for every
  script. A script's own answer comes first. Move an answer up only when the
  owner settled the rule, not because it was typed three times.
- Words this audience already knows (a country, the title they search for)
  go in `campaign.known_words`, so the stranger checks (U1, U2) skip them; the
  segment's search terms and the brand are skipped already.
- The lint knows the roles hook, context, problem, tension, turn, demo, proof,
  apply, payoff, reaction, beat, cta and end. It uses them to time the first
  value, the apply beat and the CTA; another role only WARNs.
- `recipe` names the material a script stands on (`tools/mvflib/recipes.json`,
  plus extensions).
- A beat's `voice` speaks that line in another voice.
