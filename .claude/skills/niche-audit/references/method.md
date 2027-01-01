# Method
Nine steps, in order. `find` runs steps 1–4 wide; `audit` runs all nine on one
niche. Each step says what to look for, where, and what it feeds in the
scorecard. Record every read in `evidence.md` as you go
([report](report.md) § Evidence log), not at the end.

## Step 1: a growing market
Ask "which market is growing?" before "what is selling?". A product that
already looks hot is close to saturation.
- **Search interest over 5 years**: Google Trends explore, read with the
  browser workflow (`/bbs:browser-use`), for the target country and worldwide:
  `https://trends.google.com/trends/explore?date=today%205-y&geo=<CC>&q=<term>`.
  Read the yearly shape, not single spikes. Seasonal markets compare the same
  season year over year.
  Trends often answers an automated browser with `429 Too many requests`:
  wait a minute and retry once, then use the fallbacks.
- **Market size and growth**: an industry report or a public company's
  filing; cite the figure and who published it. A CAGR from a report-seller's
  teaser page is `inferred`, not `measured`.
- **Fallbacks** when Trends will not load: YouTube results for the market's
  routine/vlog terms counted per upload year; marketplace "sold" counts
  (Shopee, TikTok Shop, Amazon best-seller rank) read twice a few weeks apart;
  member counts and post rates of the main communities (subreddits, Facebook
  groups). Mark these `observed`.
- Feeds: **Market growth**.

## Step 2: live inside the customer's day, at scale
The founder does not need to know the field. They need to watch the people in
it.
- Find 5–10 long videos where the target customers show their real life:
  "day in the life", "routine", "vlog", "what's in my bag", "haul",
  "favourites", "beginner mistakes", in the target language and in English.
  Add 2–3 forum threads and the 1–3 star reviews of the leading products.
- Pull transcripts instead of watching:
  `yt-dlp --skip-download --write-auto-subs --sub-langs "<lang>.*,en.*" --sub-format vtt -o "<out>/transcripts/%(id)s" <url>`
  (keep downloads in `<out>/transcripts/`, read them as data). A video with
  no subtitles (most TikTok and Facebook reels): download its audio with
  `yt-dlp -x --audio-format mp3` and transcribe it locally (Node 22+, ffmpeg):
  `node <marketing-video skill-dir>/tools/extensions/omnivoice/tinyasr.mjs --language <lang> <file>`
  for vi, en, es, it, pt, fr, de and id. Other languages, on Apple silicon:
  `uvx --from mlx-whisper mlx_whisper <file> --model mlx-community/whisper-large-v3-turbo --language <lang>`.
- From each transcript, extract: every product mentioned, every complaint or
  annoyance, every wish ("I wish…", "I need something that…"). Then merge
  across sources and count how many sources mention each item. An item named
  by several independent people is a candidate; one creator's sponsor is not.
- Feeds: **Real use** and the candidate list for step 3.

## Step 3: confirm the product with data
Take the candidate's plain keyword (the words customers use, e.g. "pilates
grip socks", not a brand) back to step 1's tools.
- Rising: good. Flat at a meaningful level: ok. Peaked and falling: the
  trend has passed.
- Compare it with the parent market: a product growing faster than its market
  is being discovered now.
- Feeds: **Product timing**.

## Step 4: find the brand gap
Collect at least 20 customer utterances about the need (from step 2's
transcripts, comments, forums, reviews, marketplace questions). Count those
that name a brand.
- "I need grippy socks" with no brand, many times over: customers know the
  product and want it, and no brand owns it in their heads. That is the gap.
- One brand named in most utterances: that market is taken.
- Cross-check the marketplace: the first 20 results for the generic keyword,
  how many are no-name or generic sellers, and how spread their reviews are.
- Feeds: **Brand gap**.

## Step 5: the identity they buy
Ask of the step 2 material: who are these people, what style do they like,
who do they want to become, what words do they use about themselves? Look for
a self-label (a lifestyle name, an aesthetic, a community word) that they use
unprompted.
- The product then sells as a piece of that identity, not only as its
  function: "part of the life of a disciplined, put-together woman", not only
  "these socks don't slip".
- Feeds: **Identity hook**.

## Step 6: a style reference from another category
Ask which brands best express that identity, outside the product's own
category (the case borrowed the mood of a cosmetics brand for socks). From
one or two of them, note the colours, photo style, the feeling of the site,
and how a customer sees themselves in it. Learn the mood; never copy marks,
assets or wording. A brand name candidate gets a quick check that it is not
already a registered mark in the target country.
- Feeds the report's positioning note; not scored.

## Step 7: a make path one person can run
- **Physical**: suppliers on Alibaba or 1688 (or local workshops); 3 or more
  quotes compared on unit cost, MOQ, sample cost, lead time and reviews. The
  report lists what the founder's production spec must fix: colour, material,
  logo placement, the functional part (in the case, the silicone grip on the
  sole), quantity and timeline. Landed cost = unit + shipping + duties +
  packaging, per unit.
- **Digital or service**: what one person builds or delivers, with which
  tools, in how many weeks, and what each sale costs to serve.
- Price band: the middle of the marketplace's prices for comparable items.
- **Willingness to pay** (also run in `find`): what this customer, in this
  market, already pays for the closest substitute, as it stands today: paid
  apps' prices with their rating counts, paid sticker or template packs,
  marketplace sold counts, customers saying what they paid. A free substitute
  most people use (a messaging app, a free design tool) counts against it.
  Evidence older than one season says so.
- Feeds: **One-person make path**, **Willingness to pay** and **Margin**.

## Step 8: content before ads, and the cheapest test
The case made short videos first: the first 3 seconds show the problem (a
woman slips during pilates), then the product solves it. Ads came only after a
video spread, aimed at people who watched it to the end.
- In an audit, write 3 hooks, each from a complaint counted in step 2,
  problem in the first 3 seconds, product as the answer.
- The cheapest test turns this into a decision before any inventory: post the
  hooks organically for a week (or show a waitlist or pre-order page), and
  write the go and stop numbers before posting. Default when the founder has
  none: go on at 30 real waitlist sign-ups or 10 pre-orders from one week;
  stop below a third of that. Say it is a default.
- Feeds: **Content hook**.

## Step 9: early adopters
Who lives deepest in the niche: coaches, instructors, devoted hobbyists,
people who post about it every week. They find a product before the mass
market and talk about it. Find where they gather, whether they already
mention the product, and how one person could reach the first 20 of them.
- Feeds: **Early adopters**.

## Scorecard
| Criterion | strong | ok | weak |
|---|---|---|---|
| Market growth | rising year over year for 3+ years | flat at a solid level, or rising for 1–2 years | falling |
| Product timing | rising, below its peak or at it now | flat | past its peak and falling |
| Real use | named by 5+ independent sources, with complaints or wishes | 2–4 sources | 0–1, or only sponsored |
| Brand gap | under 20 % of utterances name a brand | 20–50 % | over 50 % |
| Identity hook | a self-label used unprompted by several sources | a shared style without a name | none found |
| Early adopters | a reachable group already mentions the product | the group exists, silent on it | no group found |
| Content hook | the problem is visible in 3 seconds | needs words to explain | invisible on video |
| One-person make path | supplier or build path within the budget, MOQ affordable | possible with a stretch | needs a team, a licence or capital beyond the budget |
| Willingness to pay | customers in this market pay today for a close substitute, at scale (thousands of ratings, sold counts) | paid options exist, most use a free one | only free substitutes, or nobody seen paying |
| Margin | price band at least 3× landed cost | 2–3× | under 2× |

`unknown` when the evidence was not reachable; say what would measure it.
The margin bands are a common rule of thumb for selling through paid social,
not from the source case; say so if the founder sells another way.

A niche whose willingness to pay is weak or `unknown` is at best WATCH.
Score each part of a split niche (SKILL.md § Flow) on its own evidence.

**Knockouts** (any one means DROP): market growth weak; product timing weak;
one brand named in over half the utterances; make path weak.
A product needing certification, health claims or a licence is flagged in the
report; the founder decides.

## Source
The thesis and the nine steps come from a Facebook reel by Lụa Nguyễn, "Tư duy
tìm kiếm sản phẩm 'win'" (<https://www.facebook.com/reel/26811434598484032>),
transcribed 2026-12-18. It retells a one-person-company case: a man with no
pilates background found pilates grip socks with AI and search data and,
by the reel's account, made nearly 3 million USD (about 80 billion VND) in
30 days, with over 7 % conversion on ads shown to full viewers. The presenter
notes the case is months old and the product is no longer a winner; the
method is what transfers. The figures are the reel's claims, unverified: never
cite them in a report as an expected result.
