# Stage 8 - Delivery

Output: `08-delivery/<sid>-<canvas>/<platform>/`, holding:
- the video, `captions.srt`, `cover.jpg` (frame 0), `contact.jpg`, the spot
  frames and `qa.json` (or `qa.md` by hand);
- the platform's copy: `caption.txt` (TikTok), `post.txt` plus the thread
  (X), or `title.txt`, `description.txt` and `tags.txt` (YouTube);
- `thumbnail.jpg` for YouTube long-form.

## Bar
- **Nothing ships as a draft.** Do not deliver while placeholders remain,
  timing is estimated, the audio is older than the picture, or the script
  shows unapproved art.
- **Platform specs.** Re-read the source of any number older than 90 days.

| | TikTok | X | YouTube Shorts | YouTube long-form |
| --- | --- | --- | --- | --- |
| Canvas | 1080x1920, 9:16 | 1080x1920 web upload; 720x1280 for API upload | 1080x1920, 9:16 (1:1 allowed) | 1920x1080, 16:9 |
| Length | hard 3 s-10 min; sweet 15-60 s | hard 0.5-140 s (no Premium); sweet 10-45 s | hard 3 min; sweet 15-60 s | 15 min until the channel is verified; sweet 1-8 min |
| File | up to about 287 MB on a phone | up to 512 MB, MP4/MOV H.264 + AAC | H.264 High, closed GOP of half the frame rate, AAC-LC 48 kHz | same; thumbnail JPG/PNG 1280x720+, <= 2 MB |
| Sound default | on | off (autoplay muted) | on | on |
| Copy | caption up to 4000 chars, 3-5 hashtags | 280 weighted chars, 0-2 hashtags | title <= 100, description <= 5000, tags <= 500 chars; first 3 hashtags show, over 60 drops all | same, plus chapters |

| | Instagram Reels | Facebook Reels | LinkedIn video |
| --- | --- | --- | --- |
| Canvas | 1080x1920, 9:16 (min 720 px) | 1080x1920, 9:16 | 1080x1920 here (it takes 1:2.4 to 2.4:1) |
| Length | hard 3 s-15 min; sweet 15-90 s; only reels up to 3 min reach non-followers | no organic limit published; sweet 15-90 s | hard 3 s-10 min (Pages); sweet 15-90 s |
| File | up to 300 MB, H.264, closed GOP, AAC <= 48 kHz | H.264, closed GOP 2-5 s, AAC | up to 5 GB, MP4 |
| Sound default | on | on | off (autoplay muted) |
| Copy | caption up to 2200 chars, at most 5 hashtags; links not clickable | about two lines show before "more"; 0-3 hashtags | post up to 3000 chars; links clickable |

Sources: TikTok ads creative best practices; X media best practices
(docs.x.com); YouTube Help 10059070 (Shorts length), 1722171 (upload
encoding), 6390658 (hashtags) and 72431 (thumbnails); Instagram Graph API media
reference, Meta's Reels publishing guide, LinkedIn Help a548372 and a1311816.
`tools/mvflib/platforms.json` carries the URLs.

- **Encoding.** Every file is H.264 High, yuv420p, at most 60 fps, inside the
  platform's size and aspect (1:3 to 3:1). Audio is AAC LC, mono or stereo.
  Never upscale.
- **Loudness.** Master to -14 LUFS integrated with static gain and a true-peak
  limiter, so the sample peak stays under -1 dBFS after AAC. Do not use a
  dynamic normaliser, which undoes the voice-to-bed balance.
- **QA per file** (`mvf qa`, or ffprobe by hand). It FAILs:
  - a wrong codec, pix_fmt or audio codec;
  - over 60 fps, oversize or an off aspect;
  - no audio, or more than 2 channels;
  - a duration outside the platform's limits or more than 0.2 s off the
    timeline;
  - a file over the size limit;
  - a black frame 0.

  It WARNs on loudness more than 1.5 LU off, a hot peak, a freeze over
  2.5 s, silence inside the voice, and a canvas the player letterboxes.
- **Thumbnail** (long-form). It FAILs if it is not the canvas, smaller than
  1280x720, over 2 MB, or black.
- **Captions** come from the measured word times. With the `files` voice
  engine those times are spread by length, not measured: re-time them from
  the audio (`mvf voice --rehear --engine …`) before delivery. The cover is
  frame 0, or `platforms.<p>.cover_at` (seconds) when the hook builds its
  still: one count-up's frame 0 showed 1,2M where the fact was 4,5M.
- **Watched and heard.** Watch each file once with sound and once muted. Check
  that:
  - the hook reads at 0 s;
  - captions never cover the subject;
  - the real screen is legible;
  - the voice is clear;
  - the CTA matches its fact.

  Keep `PENDING LISTEN` in the QA file until you or the user have heard it.
  Export names the seconds to hear first (LISTEN, also in `qa.json`): the
  hook, each key moment and the ending.
- **Measured picture and sound** (WARN, once per export on the master; the
  numbers stand in for eyes, they do not replace them):
  - PX1: the first 2 s barely move (under 0.5% of the frame changes per
    quarter second): the open reads as a still.
  - PX2: once the best small zoom or pan is taken out, under 0.25% of the frame
    acts in a beat (or under 30% of the video's median): only the camera
    moves. One line per video, naming the beats.
  - PX3: a beat's middle frame looks like one 6 s or more earlier: a rerun,
    unless the callback is the point.
  - PX4: one frame differs from both neighbours: a flash frame.
  - PX5: a beat more than 3 dB louder or quieter than the median beat, or more
    than 3 dB more 2–5 kHz energy (harsh on phone speakers).
  - PX6: 60% or more of the frame is one flat colour through most of the
    video (the median of one frame a second), naming the beats at 75% or
    more: the subject is small in an empty frame. 13 of the 14 most-viewed
    references of two campaigns measured 7–49%; three cuts with every figure under a
    third of the frame height measured 61–81%.
  - PX7: a planned shot whose colours sit more than 0.15 (a per-channel
    distance; a flat grey turned red is 0.36) from the rest of its named
    `place`, or from the key frame in the key frame's place: a scene agent
    drifted, or the shot's `place` is wrong. Shots with no place are not
    compared: on 28 delivered cuts every beat that far from the rest of its
    video was a change of place or light (2026-12-17).
  - PX8: a shot planned MS or closer whose middle frame is 60% or more one
    flat colour: planned close, rendered small.
  - PX9: the opening beat, the mean of the beats or the strongest quarter acts
    under 80% of the cut the owner approved as the bar (INFO with the numbers
    otherwise). See [the motion bar](07-craft.md#the-motion-bar).
  The caption rows are masked: captions change on every word and are not action.
- **The cold viewer** (WARN): VW1 when no `review/viewer-vN.md` has a verdict,
  or the latest is `UNVERIFIABLE`; VW2 when a `FIX` verdict names red items
  that `review.json` has no issue for within 1.5 s; RV2 when `review.json` has
  no `score`, or one above the viewer's ([07-review](07-review.md#cold-viewer)).

## Copy per channel
- The caption opens with its own hook line: a claim, question or stake that
  makes a stranger need the video. It is never the spoken hook said again
  ([05-script](05-script.md): the caption is a second hook).
- Then 3-5 relevant hashtags (X: 0-2, as the table says).
- **TikTok:** the caption carries no link, because TikTok links do not click.
  Keep any URL out of `caption.txt`: the link goes in the pinned comment the
  Poster adds after posting (the team import moves a caption URL into the
  post's `link`).
- **X and Facebook:** the link goes at the end of the text.
- On the Marketing desk, `cover.jpg` and the spot frames become the owner's
  cover choices; the owner may also pick a TikTok sound there. Keep
  `cover_at` honest, since the cover is what the viewer sees first.

## AI labels
`delivery.json` carries `ai_disclosure`, and export notes it per platform.
- TikTok and YouTube require the label on realistic generated or altered
  picture, sound or video. That means photoreal art, and on TikTok a synthetic
  narrator (a clone, designed or preset voice).
- Illustration, texture, thumbnails and caption help do not need it on
  YouTube. On TikTok it is recommended for any generated art.
- The switch is the owner's call (owner, 2026-12-13). The hand-off says which
  platforms ask for it (TikTok "AI-generated content", YouTube Studio
  "Altered or synthetic content"); no agent, the one that posts included,
  switches it on by itself. It is off by default: a posting agent switches
  it off when the composer shows it on, and on only when the owner asks.
- X has no toggle. Say it in the post when the synthetic part could mislead.

Never hide from the owner what `ai_disclosure` says.

## Tool
- `mvf export <proj>` renders, masters, encodes and QAs for the script's
  platforms on that project's canvas (`--platforms` narrows it, `--draft`
  makes a rough cut, `--skip-render` reuses `renders/master.mp4`). It writes the
  folder above and `delivery.json`; a `--draft` one marks it `draft`, and is not
  a delivery.
- `mvf qa <video> --platform P --proj D` re-measures one file.
- Outside HyperFrames, do the same steps by hand and write `qa.md`.

## After posting
No agent panel knows what a platform will do, so real numbers outrank every
pre-test. The owner sends the link and, when they can, the app's own analytics;
the agent reads the public counts (`mvf trend-video URL`), and fills the row in
the channel's `metrics/videos.csv` at 48 hours and 7 days.
- Compare shares and saves per view and the average watched share with the
  channel's median, never raw views alone.
- Set what the cold readers predicted (where they left, who they would send it
  to) beside what happened. When the two disagree twice the same way, change the
  readers' personas or the bar, and write it down.
- The next campaign's research starts from this file: an idea of the kind that
  travelled here ranks above one that travelled for somebody else. An empty
  file means the ranking still rests on other people's videos; say so.

## Hand-off (the user posts)
Report each file with its path, duration, size, LUFS, QA verdict, what you
watched, and the open limits (unverified trends, placeholder screens, unknown
handles). Posting notes:
- **TikTok:** add the chosen library or trend sound in the app at a low level.
  Use `caption.txt` and `cover.jpg`.
- **X:** upload the file, post `post.txt`, then reply with the thread and the
  link.
- **YouTube:** use `title.txt`, `description.txt` and `tags.txt`. A link in a
  Shorts description does not click, so pin a comment. Long-form also gets
  `thumbnail.jpg` and the chapters; name what `ai_disclosure` says for the
  owner to decide.

Nothing is uploaded by this flow.
