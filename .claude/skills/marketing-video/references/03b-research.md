# Stage 3.5 - Topic research and the idea bank

Output: `03-research/research.json`, with transcripts in `03-research/top/`.
A script written from memory repeats what every other video already said.
This stage finds what a stranger would stay for, and what they would take
away, before any angle exists.

## Bar
- **Sources were read.** Every source has an http(s) URL, `says` (what the
  page actually told you) and the date it was read.
- **The top videos were read, not just listed.** Each one in `top_videos` has
  its URL, its measured views, its `subject` (the viewer's problem it is
  about), what it `says` (the answer it gives) and a transcript. If none can
  be read, `top_videos_note` says why.
- **Questions and nuggets are sourced.** Each question is in the audience's
  words, and each nugget is a specific, checkable detail, both with sources
  that exist.
- **The ideas the scripts stand on are picked, and each stands on nuggets.**
  Pick one idea per candidate script (up to `budget.scripts`); the angles in
  [04](04-strategy.md) are built on them. Each pick names its `premise`, its
  `inside` (the scene, twist, line or rule from inside the subject that a
  stranger would tell a friend tomorrow), its `benefit` (lesson, decide,
  answer, match or how-to) and `use_when`, the moment in the viewer's own life
  it is for, in real sentences: a picked idea with filler fields (`"x"`, `"?"`,
  a few words) FAILs.

`mvf check research` FAILs on these. It WARNs on thin research, on a pick that
stands only on number and fact nuggets (the subject's packaging), on one
that rides a pattern whose best video has under a quarter of the views of
the strongest pattern in the same scope (topic against topic, benefit against
benefit), on more picks than scripts, on filler ideas, and on a pick
that is off the owner's benefit or off every pattern. Thin research means fewer than
8 sources from 3 sites with 2 community voices, 3 competitors, 5 questions, 8
nuggets, about twice as many ideas as scripts (at least 6), or 5 top videos (2
of them in the benefit scope). The counts are a floor for comparing, not a
quota: when the obvious ideas are found early, say so rather than pad the
bank.

## Direction
Search in every language the topic lives in, and read the community as well as
the official pages. Never log in to read more.

### What the top videos say
Hooks are half of a top video. The other half is what it gives the viewer, and
a writer who reads only the first 3 s misses it. Read the transcripts in two
scopes:
- **topic**: the most-viewed videos about this product or subject;
- **benefit**: the most-viewed videos that give this audience the same benefit,
  often about something else entirely.

Then write the `patterns` they share: the problem, the answer, the order.

The benefit audience is usually far bigger than the topic's fans. Recaps of
a novel may draw a few hundred thousand views while life-advice videos on "how
to handle people who look down on you" draw millions, by using a historical or
fictional figure as the authority while the viewer stays the subject. A budgeting app's best reference may be a money-advice creator, not
another app demo. A campaign that reads only its own topic writes a fan recap.

Look past the campaign's own market too. The most-viewed videos on a subject
are often where it comes from or where its genre is biggest: Douyin
(douyin.com, China's TikTok) and Bilibili for a Chinese novel, drama or game, Japan for anime and manga, the US
and Europe for software and most global formats. Read those where the genre
and the content call for it, note each video's market, and adapt what works
for the campaign's viewer; a move that depends on that market's habits or
language does not carry over. Name a market you could not reach.

### Reach
Write each premise once in the words of someone who has never heard of the
topic: no title, no hero's or product name, no jargon. If it still makes them
need the answer, it reaches. If it only works once the world or the product is
explained, it is an insider video; pick another or find the everyday situation inside it. List the
insider words in `lore_terms`; the lint flags them in hooks and early beats.

### Ideas
- **Inside first, then the use.** Start from what the top videos and the
  community keep retelling: the scenes, twists, lines and rules of the
  subject. Then ask what the viewer keeps from it: something to do or think
  the next time it happens to them, or, for an `answer`, the question
  settled as the audience asked it. Each half fails on its own. Two story
  scripts with nothing to keep were rejected. So was a campaign of guides
  about the product itself (which version to pick, how much to try first,
  what to remember): the guides were useful and nobody had anything to retell.
- **The audience ranks the ideas, not the writer.** Sort the patterns in
  each scope by the views of their best videos, and ride the strongest unless
  `new` says what it misses. Signals the audience leaves on the subject's own
  parts (most-loved passages, most-replayed scenes, most-used features, top
  reviews) count as evidence too. Agents score their own ideas high, so self-scores are not
  kept.
- **Not made before.** `mvf library` lists what every earlier campaign said,
  deleted ones included; list it in `covered`. An idea that re-tells one is out.
- **Shapes that tend to work:**
  - a principle for a moment in the viewer's life, with the subject as the
    proof;
  - an answer to a question the audience already argues about, with
    evidence;
  - help choosing, argued from a scene, twist or rule inside the subject,
    never from its packaging;
  - a misread corrected;
  - one specific detail nobody retells.
- **Shapes that tend to bore:**
  - a guide to the product's packaging (how long, how many parts, which
    edition, where to get it) with nothing from inside it;
  - a system or feature explained in order, like a wiki: names and parts
    with no question pulling them (explaining is fine; a list without a
    reason is not);
  - a top-N list with a line per item;
  - a backstory that needs the world's rules before anyone cares;
  - the product's feature as the topic.
- **Existing depictions.** If the subject already has a look viewers carry in
  their heads (an animation, a drama, a comic, a game, a mascot), list it in
  `adaptations`; the cast drawn in code, and any generated part, follows it.

## Tool
- `mvf top-videos "QUERY" [--platform youtube|tiktok] [--n 6] [--seconds 300] [--max-min 30] [--scope topic|benefit]`
  searches YouTube logged out. It drops results whose title shares no search
  word and results longer than `--max-min` (compilations, livestreams), and
  keeps the first `--seconds` of subtitles (0 = all) in the campaign's
  languages, else English. A video that cannot be read (HTTP 429, removed) is
  skipped and listed for a retry; the rest still land.
  `mvf top-videos --url URL… --scope benefit` reads videos you found by hand.
  Either way it writes `top/<id>.txt` and `top/<id>.json`, most-viewed first.
  It does what it can and prints the rest as `AGENT:` lines, which are also
  kept in the row's `agent` list. Do them before `mvf check research`:
  - `--platform tiktok "QUERY"` prints the `browser-use` steps. First comes a
    paste that writes the stealth `env.sh` once per agent, taken from
    the browser-use skill; put it in a gathering agent's brief as printed. Then:
    from the home page, search through the search box and click into the hashtag, never a
    search URL ([03-trends.md](03-trends.md)), and collect each post's link
    and card text at once (the results swap a few seconds after loading). Then
    pass the links with `--url`. mvf cannot search TikTok itself. It
    downloads each TikTok video and reads 4 at a time, so run a long list in
    the background.
  - When a video has no subtitles (TikTok never has them), mvf cuts
    `top/<id>/read-*.jpg`. These are the whole video in order, large enough to
    read the on-screen text. Write what it shows and says into `top/<id>.txt`,
    which `top_videos[].transcript` names; a rerun keeps what you wrote.
    Speech recognition is not used, because it invents speech over music.
  - TikTok comments need `browser-use`: open the video from its list and read them.
    Keep the ones you use with `mvf gather manual`, as kind `post` (id
    `tiktok:post:<key>`) and rights `unknown`.
  - If TikTok will not open, say so in `top_videos_note`.
- `mvf trend-video URL… [--frames]` reads a competitor's metadata and its hook
  frames.
- `research.json` keys:
  - `topic`
  - `sources: [{id, kind, url, title, lang, fetched_at, says, signal}]`. `kind`
    is a community one (forum, reddit, comments, review, group, qa) or wiki,
    news, official, book, video, interview, article or data.
  - `competitors: [{url, views, posted, hook, what, top_comments, gap}]`,
    `competitors_note`, `covered`
  - `top_videos: [{url, views, scope, title, subject, says, moves, transcript}]`,
    `top_videos_note`, `patterns: [{id, what, videos}]`
  - `adaptations: [{title, kind, url, year}]` (`[]` when there are none),
    `lore_terms`
  - `questions: [{q, sources, heat}]`
  - `nuggets: [{id, type, text, sources, where}]`. `sources` are source ids or
    01-product fact ids. `type` is fact, scene, quote,
    number, controversy, theory, behind-the-scenes, connection or mistake.
  - `ideas: [{id, premise, question, payoff, inside, benefit, use_when, pattern, nuggets, new, pick}]`.
    `patterns[].videos` name top videos by id or url, so their views rank
    the patterns.
- Angles (04) build on a picked idea: `idea: "I3"`.
