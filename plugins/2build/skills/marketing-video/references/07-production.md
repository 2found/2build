# Stage 7 - Production

Output: one video, made from the pre-test's winning script on its winning hook,
as one project per canvas in `07-video/<sid>/<canvas>/` (or the edit file of
whatever editor you used). The other candidates and hooks are never voiced,
drawn or rendered.

How the video is built (the look, the shots, the motion, the edit) is your
call, made for this product, audience and platform. This page sets the bar and
describes the helpers.

## Bar
- **Real product.** Any UI on screen is a captured screenshot or recording,
  never drawn or generated. A missing screen is a labelled placeholder and a
  line in the report.
- **Rights and credits.** Show only material with showable rights (`own`,
  `licensed`, `public-domain`, `official-promo`), with the credit on screen
  while it shows. Clone only a voice whose owner consented. A cloud voice or
  image engine must allow commercial use.
- **Code draws the picture.** Each scene is built in HTML, SVG, CSS, canvas
  and GSAP around the real captures: the place, the cast, the lettering and
  the motion. A scene made of a generated picture with a pan, a zoom or text
  over it is a slideshow. A run of such scenes is a P0 in review
  ([07-review](07-review.md)), and more than two generated full-frame
  pictures in `art.json` WARN (A12).
- **Generated art** is optional, and no scene waits for it: with no image
  engine set up, draw the part in code. When used, it is a part of a coded
  scene: a texture, a far layer behind coded parts, a portrait or a prop the
  code moves, a thumbnail, or a reference. It is never the product UI, a logo, readable words or a real
  person.
  - Only approved art is shown.
  - Art is gated by its upscale (the size shown over the size drawn). A
    full-frame plate or thumbnail passes at 1.5x and fails past 2x. A
    background under text passes at 3x. An inset or sticker is measured at its
    `display` size. A reference is never shown.
  - Never prompt with a real person's name, and never produce their likeness.
- **Draw who the audience already pictures** (see Cast below).
- **Measured timing.** Slot lengths, word times and caption times come from
  the recorded or synthesised audio, not from estimates. A delivery needs
  measured timing.
- **Sound.**
  - Never bake a licensed or trend track into the file. Trend sounds are added
    in the app, and a bed is one the user owns or licensed, or a generated one.
  - The voice stays clear over the bed and the effects. The mix check targets
    8 dB of margin inside every spoken span, and its status stays
    `PENDING LISTEN` until a person has heard it.
- **Looked at before delivery.** Review the draft by looking at its frames
  ([07-review](07-review.md)). The checks cannot see a dull shot or a caption
  over a face.
- **One video at a time.** Heavy jobs (models, renders) run one at a time on a
  shared machine.
- **No spending without a yes.** An engine that costs money runs only with
  `--spend`, and you pass that flag only after the user agreed to that spend.

What the checks refuse:
- `mvf art check` FAILs:
  - a duplicate or malformed job id, an unknown `use`, `look` or `canvas`;
  - an inset or sticker without `display`;
  - an empty prompt;
  - a prompt that asks for a product UI;
  - a prompt that names a real person from the material pack;
  - a `ref` that is neither a job nor a campaign file;
  - the cast errors below.

  It WARNs on text or a logo in the picture, on a sticker that is not
  transparent, and on more than two generated `plate` or `background` jobs
  (A12: draw the place in code, or answer in `warn_notes` why this video
  needs them).
- `mvf art approve` refuses an upscale past the fail line unless you looked at
  it and pass `--force`.
- `mvf art draw` refuses a paid engine without `--spend`, a missing env
  secret, or a transparency or reference request the engine cannot do.
- A delivery `mvf export` refuses while:
  - a placeholder scene remains;
  - timing is estimated;
  - the script changed after scaffold;
  - the script shows unapproved art;
  - `review.json` has an open P0.

  `mvf qa` and the thumbnail gates are in [08](08-delivery.md).

## Direction
- The picture tells the beat with the sound off. X autoplays muted, and many
  viewers on every platform watch that way.
- Something visibly changes every few seconds. A held frame is where thumbs
  move.
- Show what the line names, when it names it. An edit feels intentional when
  the cut, reveal or punch-in lands on the word.
- Frame 0 is the cover. It shows the subject and the hook line, never black, a
  logo or a title card.
- Keep faces, the subject and on-screen text out of the caption band and the
  platform UI zones.
- Sound effects serve a moment and sit off the spoken words. The bed sets the
  mood under the voice and never competes with it.
- Match the look to the product and audience; brand colours and fonts are a
  default, not a cage.
- Motion, devices, cut rhythm, key moments and the cliché test are in
  [07-craft](07-craft.md).

## The shot list
Before the scaffold, after the owner's word, write each beat's `shots` in
the script as sized shots, the numbers a scene agent can check on its own
snapshot. `mvf next` asks for it, and the storyboard prints it.

```json
"shots": [{"size": "WS", "subject": "the dock at night", "place": "dock", "view": "wide"},
          {"size": "CU", "subject": "Lan's face", "fill": 0.7, "angle": "low", "move": "push",
           "act": "jaw set, chin down, eyes past the lens", "on": "never", "place": "dock", "view": "reverse"}]
```
- `size`: ECU, CU, MCU, MS, MWS, WS or EWS (extreme close-up to extreme
  wide). `fill` is the subject's share of the frame height; it defaults from
  the size (CU 0.7, MS 0.45, WS 0.2).
- `angle`: eye, low, high, top, ots (over the shoulder), pov or dutch,
  chosen by the line: low on whoever holds the power, high on whoever has
  lost it, ots when the line is about the two of them, pov for what someone
  sees, dutch once, when the ground goes. A cut from high to low on the same
  person is the turn. `move` is free text (push, pan-left); any move but
  `hold`, `drift`, `static` or `still` brings a new framing and counts as a
  change of picture.
- `act` is what the body does at the shot's peak, in words a drawing can
  follow (weight, hands, head, where the eyes go). Every shot of someone has
  one: without it a scene agent places the kit's `stand` pose, front-on, arms
  down, and a list with no `act` at all is a video with nobody in it, for
  which `mvf next` skips the key frame and the board.
- `on` is the spoken word the shot cuts in on; the others share the beat's
  time evenly. The first shot opens the beat. List the shots in the order of
  the voice: every time the board and the render checks read comes from here.
- A wide says where we are, in about a second; the time goes to who and what
  the line is about.
- `place` and `view` name a place in the shared drawing code and one of its
  camera setups (below). The continuity check compares a shot only with the
  others in its place.
- A plain string is still a planned change that the pacing check counts. A
  beat that `direction.json` directs plans its shots there. Answer
  `warn_notes.SH0` when a video needs no list.
- Lint: SH1 for a shot that cannot be built as written or is out of the
  voice's order, SH2 when under a quarter of the sized shots are a medium
  shot or closer, SH3 when three cuts in a row keep one size from one setup,
  SH6 for a key moment with no medium shot or closer. Three more are
  suggestions (INFO, no answer needed), because their thresholds come from two
  cuts of one channel: SH4 when over a third of the time is wider than a
  medium shot, SH5 for one framing held over 4 s, SH7 when under a fifth of
  the shots leave eye level. On the render, PX7 flags a shot
  unlike the rest of its named place (or the key frame), and PX8 flags a
  shot planned close that comes out small ([08](08-delivery.md)).

## The key frame
Settle the look on one frame before building every scene. `mvf next` asks for
it when the video has people; a video whose look is already settled (the next
episode of a series, a brand template) answers `warn_notes.KF0`. With nobody
in it, make one when the look is new and several agents will build to it.
- Pick the beat the video turns on, at its hardest moment to draw. When the
  video has people, that is the reaction: the face of whoever takes the blow,
  close, in frame. A page, an object or a figure seen from behind is the easy
  frame; it holds up beside the references and says nothing about the scenes
  that will not. Author that scene by hand in
  `compositions/<beat>.html` (SCENE_GUIDE.md), in free HTML, SVG, CSS and
  GSAP, and finish it: a place with a ground, depth and light, the subject
  large, the lettering at phone size. The place and the subject are drawn
  in code. A generated plate under the frame does not make it a key frame.
- `mvf keyframe <proj> --at <second>` snapshots it and writes
  `review/keyframe.jpg`: your frame on top, then one frame each from the
  most-viewed videos research downloaded. Look at it and rework the frame
  until it holds up beside them. They set the level, not the look. A portrait
  frame also shows in grey: if the subject sinks into the ground there, move
  the ground's lightness, not the outline.
- Settle the light here too, and write it in the scene brief: which side the
  key light comes from, the shadow's colour (the place's cool or dark, never
  black), a contact shadow under every foot, far layers paler, less saturated
  and without ink lines. Draw a figure's shade with its form, in the kit. A
  filter that laid a shade and a rim along the finished silhouette lost all
  four blind pairs to the plain figures (2026-12-22): the shade read as a
  bruise on the cheek, the rim as a sticker's edge.
- With no preset, the look is a choice. Before finishing the frame, rough out
  two or three different directions for it (a palette, a way of drawing, a
  type) as quick stills and pick one for the whole video. Take the palette
  and the type from this video's world (the place, the material, the era,
  the product's own art), not from habit
  ([07-craft](07-craft.md#clichés)).
- Write the chosen palette and fonts into `direction.json` as `look`
  (`colors`, `fonts`; a font that ships as a file is `{"family", "file"}`).
  The file may hold only that: scaffold then loads the fonts in every scene
  and sets the captions in them, and the scenes stay yours to write.
- Every other scene is built to that frame. Write it by hand too, or generate
  it from `direction.json` ([07-direction](07-direction.md)) where the kit
  reaches the same level; a generated scene that looks poorer than the key
  frame is rewritten by hand (`"custom"`). `mvf next` asks for the key
  frame, and the other scenes are then built in parallel
  (SKILL.md § Contexts).

The same three beats were built both ways. The kit version, written as data
without looking, was a small rig on a flat ground. The hand-written one had a
night dock with a moon, lamps, a ship and planks, figures filling the frame,
a counted "1-2-3" and a sound-effect burst. It also put captions across
bodies and a figure over the caption at the punch, which the zones and the
review are here to catch.

**A scene guide made of numbers is what keeps parallel agents together.** A
guide that said "fill the frame" and "keep it lively" gave four styles. One
that gave each agent the voice table with its seconds, a shot list with times
and sizes ("the fireball about 60% of the frame width", "a cut every 2.5 s or
less"), the bands where subjects and captions go, and the shared drawing
code's poses and parts gave three chapters that matched on the first pass.
Put each rule as something an agent can measure on its own snapshot.

A later video took a manuscript page beside a figure seen from behind as its
key frame, and it held up. The scenes built after it had round heads a few
pixels tall and a faceless silhouette for the lead, and a cold viewer scored
the cut 6: "faceless silhouettes where reactions are the story".

## The board
Between the key frame and the animation, every planned shot is looked at once
as a still. 72 cold-viewer reports on finished cuts (to 2026-12) held 485 red
items and no APPROVE: about half were a subject small or lost in the frame, a
fifth a crop at the edge, a fifth a face that could not be read, a seventh
lettering over a body. All of these show on a still, and were found after
every scene had been animated and rendered. `mvf next` asks for it when the
video has people. Answer `warn_notes.BD0` when a still would show nothing the
draft does not (one held setup, a screen recording, one agent building the
whole cut and looking at each shot): the scenes are then built finished in one
pass. No board has yet been shown to raise a cold viewer's score, so spend it
where a wrong staging is expensive.
- **Block.** Each scene agent places every shot of its beats: the real
  figures in their `act`, the place and view, the cards and labels, a hard cut
  on each `on` word, no tweens. The root carries `data-mvf="blocked"`, which
  keeps a delivery export closed until the scene is animated.
- **Board.** `mvf board <proj>` takes one still per shot at its middle, with
  the captions on, and writes `review/board-brief-vN.md` for a fresh helper
  who sees the sheets and the voice, never the plan. Read the sheets yourself
  as well: with the voice covered, do the pictures alone tell the story?
- **Fix the kind, then animate.** A kind of fault is fixed in every shot that
  has it, named or not. After fixes, board once more; what the second board
  still marks goes into the animating agents' briefs. Those are fresh agents:
  the blocked file, its board tiles and the notes are their brief.

## Characters drawn in code
- The default cast is 3D and cel-shaded ([07-anime](07-anime.md)). The rules
  below are for a video that names a flat look, and it still meets the
  [motion bar](07-craft.md#the-motion-bar).
- Code draws realistic people and animals badly, however long it takes.
  Stylise them (simple shapes, a few clear features), or show them through
  what they do and touch.
- Design each character once and reuse the same drawing in every scene: one
  colour nobody else wears, and a silhouette (height, build, hair) that
  differs from the others as a shape, not only in colour. Heights keep one
  ratio between shots.
- **The shared drawing code lives with the channel, one file per
  character.** A series' cast outlives its first campaign, so its code goes
  under the channel's `brand/` (for example `brand/<series>/kit/`), not in a
  campaign. Split the source by what changes alone: a core (palette, line
  helpers, eyes, texture), one file per character (both forms of one
  character in one file, so their shared marks stay in step), animals,
  places, motion, and a short export list. A build step joins them into the
  one bundle every scene loads, and each project's copy step runs the build
  first. A scene agent then reads only the file of the character it draws, and
  an edit to one character touches one file. A prop or animal used by one
  episode stays in that episode; move it into the kit when a second one needs
  it. One series split an 800-line kit this way, and the joined bundle
  matched the old file byte for byte, so no scene changed.
- **A character that gets close shots needs a body drawn for them**, in the kit,
  before the scenes: neck, shoulders, collar, sleeves and hands from the head
  to the thigh. A full figure zoomed in shows a cut neck and sleeves that miss
  the shoulders, and each scene agent then redraws them its own way. Draw a
  limb from its joint: a far arm goes behind the torso, not onto it.
- Put the cast on one frame before any scene: each character from the angles
  the video uses, with the expressions it needs. Read it at phone size and
  fix the design there, not in the scenes.
- **Ask a cold viewer what each shape is before the look is locked.** You
  know who the character is; a stranger reads the shape. One series' fire
  spirit, a round orange face ringed with rays, read as the sun in a story
  about the sun going dark, and its sage's red horns over a red robe read as
  a demon to a child. Change the shape (a flame cap instead of rays, ivory
  horns), then ask again.
- **One character in two forms needs a shared prop and an on-screen change**
  early in the first video, or viewers take the second form for a pet.
- **Judge texture and colour on a compressed render at phone size.** A paper
  grain that looked like hand-made paper on a desktop sheet read as fog on a
  phone, and a warm cast on a warm ground did not stand out in a bright feed.
  Keep the grain felt rather than seen, and put the cast on a ground of the
  opposite temperature.
- **Lay an SVG filter texture once, over the whole video.** In the
  HyperFrames renderer a rect painted with an SVG filter (feTurbulence
  grain) showed over the shapes drawn after it and through clips that were
  hidden, so a grain drawn per shot stacked into blotches on every frame.
  Put one grain overlay in a top-level composition and none in the shots.
- **A signature view stays in the video's style.** An x-ray view drawn as
  thin teal lines on black read as a stock infographic dropped into a crayon
  cartoon. Keep the drawing and its colours and lay the view over them (a
  tint, an outline, a cut-away).
- A face needs about 120 px of figure height on a 1080 px-wide frame before
  its expression reads. Smaller than that, use a silhouette or a back.
- **Set the line weight on screen, not in the drawing.** A figure drawn once
  and scaled per shot scales its outline too: one series put a 15 px
  outline beside an 8 px one in the same cut. Pass the drawing code the
  scale it is placed at and divide every line width (and print offset) by it,
  so all figures share one outline in px (about 10 on a 1080-wide frame;
  sets and props thinner, so figures stand off the ground). Measured on the
  same six figures: median outline 8–15 px before, 9–10 px after
  (2026-11-18).
- **Give every expression a mark.** Brows, eyes and mouth alone read as the
  wrong feeling about half the time at phone size, the quiet ones (happy,
  curious, smug, pensive) worst. Draw a mark beside the face: a vein for
  anger, a tear for sadness, purple lines and a sweat drop for fear, shock
  lines for surprise, "?" for curiosity, "…" for thinking, a sparkle for
  joy, a puff of breath for smugness. Blind agent readers (not children)
  named 19 of 36 unmarked faces and 46 of 48 marked ones (2026-11-18). A
  mouth hidden by a beard or a muzzle then stops mattering.
- **Shift a style through the face first.** Asked for a look "a little more
  anime", three directions were drawn on one sheet (same characters, same
  two expressions): the current one, the same print look with an anime face
  (tall irises dark at the top, two highlights on the light side, a heavy
  upper lid thinning to the inner corner, hatched blush, one hard cel
  shadow), and full clean cel. The owner took the middle one: it moved the
  feeling and kept what made the series its own. Lashes flicked upward made
  an old man and a dragon read feminine; a heavy lid without lashes did not.
- **Judge motion side by side.** Stills cannot show timing. Stack the same
  beats twice in one frame, the current way on top and the candidate below,
  with the same words and times, and label each half with what it does.
- **Keep a log of what went wrong beside the cast code** (a table: the
  error, the fix) and read it before the next scene. A series' errors
  repeat: a glow disc that turned a character into a sun, a caption over
  the feet, a mark clipped by the head's frame.
- The person the story follows has a face, shown clearly the first time the
  voice names them. A silhouette cannot react, so it is for a stranger, a
  crowd or a threat, never for the one whose reaction is the beat.
- A beat about how someone takes it is shot on that face: cut in until it
  fills most of the frame's width and change the expression on the word. A
  wide shot of small figures tells where people stand, not what they feel.
- One feeling per beat, changed on its word. A crowd is a few varied figures
  in front and silhouettes behind, never one design copied in a row.

### A place built once, filmed from several sides
A place that holds more than one shot is drawn once in the shared code,
like a character, and filmed from named views, never redrawn per scene,
since parallel scene agents each drawing it would give one place several
looks.
- The place's file exports its layers (far, mid, floor, near, light) and a
  `views` map. Each view is a camera setup on those same layers (a scale, a
  focus point and which layer sits nearest), so `wide`, `reverse` and
  `close-<subject>` are three framings of one place.
- **A room filmed from more than one side** is built in CSS 3D with
  `assets/kit/lt3d.js` (the scaffold ships it; its header is the API): flat
  2D drawing on planes and boxes, figures as cards that turn to face the
  lens, the camera one object the timeline tweens. Ep 6 of a chibi series
  built a bamboo room once and filmed it wide, low, over the shoulder and
  up the stair (2026-12-17). What it taught:
  - Place every view with `S.check(view)` before the first snapshot: each
    figure's lens scale `p`, screen centre, height and `fill` (its share of
    the frame height). `p` of 50 means the figure is at or behind the lens;
    aim for 1.2–3.
  - Give each view its shot's size: `frame: { ba: "MS" }` (or a fill share).
    `S.views` logs a console error when the subject fills under 0.9 of that
    size, and `npx hyperframes check` fails on it. In ep 6 the cold viewer's
    main item was a subject too small, found after every scene was built;
    that fix round cost about 485k tokens.
  - A change of side is a cut (`S.cut`). A tween between two sides walks
    the lens through the walls and the figures.
  - Cards always show their front, so an over-the-shoulder shot draws the
    near person as a silhouette (`back: true`) at the frame edge. The rig
    darkens and blurs it (`back: { dim, blur }`, blur in screen px, default
    10): only darkened, its eye still showed and it read as facing the lens.
    Never set its CSS filter by hand: a blur in the card's own pixels shrank
    by `rez` on screen, and 5px at `rez: 6` left the face readable.
  - A card is rasterized at its layout size, then magnified: at p 3 it
    went soft and blocky. `S.views` lays each card out `rez` times bigger,
    one more than its closest view's `p` (3 to 8). Set `rez` yourself only
    for a card a drift takes closer than any view.
  - Something right at the lens (his fist in a point-of-view shot) is a 2D
    layer over the set with its edge leaving the frame: as a 3D card it
    either floated or sank into the floor plane.
  - Push in on a card by moving the camera, never by scaling the card: the
    rig keeps the outline's px (`--lw = 1/p`). Without it, a push to p 2.8
    doubled a 10 px outline into a solid mass.
- **A reverse shot turns the camera, not the world.** The far wall becomes
  what was behind the camera, the light keeps its side in the world (so it
  crosses the screen), and the two people keep their screen sides across
  the cut (the 180° line): if Lan looks right in the wide, she looks right
  in her close-up. So the reverse stands on the wide's side of the line
  between them, over a shoulder: a camera swung 180° behind them swaps
  their sides.
- Name the place and view in the shot list. The continuity check compares
  shots only inside a named place, so a shot with no `place` is never
  checked for drift.

## Art
Art supports a coded scene and never replaces it (Bar). Reach for it only
when code cannot give the part at the level the key frame needs, such as a
painted texture or a portrait with a face that has to act. Even then the
scene around it stays in code.

`07-video/art/art.json` is `{preset?, style, cutout_style?, engine, cast, jobs: [{id, use, prompt |
image, canvas?, display?, ref?, cast?, transparent?, look?, style?}]}`.
- `style` goes on every job; `cutout_style` replaces it on a sticker or a
  `transparent` job (a subject alone on a flat ground, no scenery); a job's own
  `style` beats both.
- `preset` (`stickman`, `ink`, `anime`, from `tools/mvflib/styles.json`) fills
  `style` and `cutout_style` when the file leaves them empty. Without one, it
  takes the campaign's `style` (campaign.json, `none` for a new campaign). `stickman` and `ink` draw stickers as line art on white,
  shown with `blend: multiply` (07 Direction), so they do not ask for
  `transparent`. An unknown preset FAILs (A0). An unknown `look` WARNs and is
  passed through.
- `use` is `plate`, `background`, `inset`, `sticker`, `thumbnail` or
  `reference`. `look` is `illustration` (the default), `texture` or
  `photoreal`; photoreal needs the AI label.
- `mvf art check` validates the file.
- `mvf art draw [ID…] [--seed N] [--spend]` draws references first. Drafts go
  to `draft/<ID>-s<seed>.png` with a receipt and are never overwritten.
- `mvf art approve ID [--draft P] [--focus x,y] [--upscaler
  esrgan|blend|lanczos] [--force]` fits a draft to its display size. For the
  gate, `esrgan` counts as 2x, `blend` as 1.6x and `lanczos` as 1x.
- `transparent: true` asks for a cut-out. An opaque result is cleared from the
  flat border background at approve, and approve refuses one less than 5%
  clear.
- `image: "<path in the campaign>"` in place of `prompt` starts from a picture
  the campaign already has, such as the founder, a product photo or a real
  cover. With `transparent: true`, `draw` cuts it out with RMBG-1.4 (image-gen
  `remove-bg`, about 2 s on CPU); otherwise it takes the picture as it is.
  Approve fits it like any draft. Nothing is generated, so it never counts
  toward the AI label.
- **RMBG-1.4 is licensed for non-commercial use.** A product video needs a Bria
  agreement. The owner records it once in config as `rmbg_license:
  bria-agreement` (or `non-commercial`). Export WARNs (LIC1) when shown art was
  cut by RMBG and no agreement is recorded. Qwen's own alpha (`cutout:
  model-alpha` in the receipt) is not affected.
- The `qwen` engine is the local `image-gen` skill (Qwen Image 2.1 Turbo).
  It draws up to a whole 1088x1920 frame on a 16 GB machine, about 7 min a
  megapixel. A job is drawn at the size it is shown (a background at half of
  it, a reference at 512x512); `"draw": "WxH"` on a job is your own size, when
  time or sharpness matters more.
  `$MVF_IMAGE_GEN` points at another generator, and any other engine is an
  `IMAGES` extension.

### Layered art (2.5D)
Prefer a place drawn in `svg` layers with the generated parts set into it.
A generated plate counts toward A12. A layered shot needs its parts drawn
apart, in the same `style` and light:
- the plate (`use: plate`) with the place and nobody in it, the prompt naming
  the empty spot where the character will stand;
- each character or prop as a `sticker` with `transparent: true` and the
  `display` it is shown at, on a flat background far from its colours, in the
  pose and camera angle the plate implies, with the `cast` it shows. Give it
  `cutout_style` (or its own `style`): the shared one describes a whole
  picture, so the model paints scenery and the cut leaves its colour on the
  edges (A9 WARNs).
- a character that changes pose or expression mid-shot as one sticker per
  drawing (same `cast`, `display` and framing, the feet at the same spot),
  shown through the layer's `swaps`.
- a small prop with a large `display` (a pebble at 400x400, shown at about a
  fifth of the frame): the cut-out keeps its margin, so a tight display makes
  it a dot.

Draw the plate first and look at its horizon and light before prompting the
cut-outs. A cut-out lit from the other side, or seen from another height,
reads as pasted on.

Per style. No preset is the default: the look comes from the key frame, and
a preset is a shortcut for a video that wants that look. No check asks for
one:
- **Stickman comic** (`preset: stickman`). This is the look of
  Vietnamese webcomic explainers:
  - a bold, even black outline on everything;
  - big chibi heads with an angular jaw and C ears;
  - a strong-coloured hair silhouette;
  - flat T-shirts, single-line arms with round hands;
  - faces that act: thick brows, dot eyes, red open mouths, blush.

  The characters are not art jobs. They are `rig` layers with `body: chibi`
  drawn in code (07 Direction), so every limb moves, the eyes blink and the
  mouth talks. Props and places are `svg` layers in the same ink and line, or
  line-art stickers multiplied onto the paper. Draw the place (a floor
  line, a wall, a window, a prop or two): a plain `color: ground` plate is
  for a beat that is only lettering. What makes it read as a comic:
  - **Frame close.** The face carries the comic, and a chibi head is about
    45% of the figure and as wide as it is tall. On 9:16 one figure fills the
    width at `h` 0.6–0.7 and two at about 0.5, feet near `y` 0.92, so the
    captions cross the body, not the face. Three do not fit side by side:
    stage them in depth, or cut between them. A figure at `h` 0.3 is for a
    walk or a set-up; a cut made only of those is small people in an empty
    frame (D16 at scaffold, PX6 on the render).
  - **One loud trait per character.** That is the hair silhouette and its
    colour, then one costume colour or prop. Two characters in one frame never
    share a hair shape.
  - **Push the face.** Every beat has an expression, and the brows do most of
    the work. `shout`, `shocked` and `laugh` open the red mouth wide.
  - **Letter the frame.** `pointer` names a thing in uppercase with a leader
    line and a dot, `stamp` gives a sound effect, and the `comic` captions box
    each word in ink.
  - Draw set pieces once in `07-video/props.json` and place them by name
    (`prop`), so every shot of a place is the same place. A chibi head hides
    an arm raised straight up, so a reach or a hand-over goes forward and up
    (about 110°), clear of the head.
- **Ink** (`preset: ink`): the plain stick figure on warm paper. It has a round
  head and bare lines (`body: stick`), for a minimal or a calligraphic tone.
- **Anime** (`preset: anime`): cel-shaded cut-outs over places drawn in
  code. Its painted plates are the A12 exception, used for one or two
  establishing beats at most. Limited
  animation sells it: hold, then a fast action on the word, `speedlines` and a
  `flash` on the hit, and a held pose `swap` instead of a tween between
  drawings.
- **Anything else.** Set `"preset": "none"` (or a campaign `style` of `none`)
  and write the look yourself (`look.colors`, `fonts`, `css`), or author the
  scenes by hand.

A rig that plays a cast character must be recognisable without its name:
someone who knows the adaptation names them from one frame. Take two or three
signature traits from the cast image and draw them as parts and colours. The
hair silhouette comes first (it reads at thumbnail size), then the costume
colours and one mark or prop. Draw the character once in `07-video/rigs.json`
with its `cast`, and compare a rendered frame with the cast image side by side
before the full render. A generic figure in the right colours is not enough
(D15).

### Cast: follow the adaptation
When a character, mascot or world already has a look its audience knows (an
animation, a comic, a game, a drama, official art), art drawn from text alone
reads as the wrong person and a cheap video. Research lists the `adaptations`
(03b). `art.json` then carries a `cast`, and every job that shows a character
lists it (`"cast": ["HERO"]`):

```json
"cast": {"HERO": {"name": "the character as the audience calls them",
                  "source": {"kind": "animation", "title": "the adaptation", "url": "https://…",
                             "image": "07-video/art/cast/hero.jpg"},
                  "design": "build, age, hair, eyes, costume, colours and props as the adaptation shows them"}}
```
- `design` is required (20+ characters) and goes into the prompt of every job
  that shows the character.
- `source.kind` is one of `animation`, `comic`, `game`, `official-art`,
  `live-action` or `none`. Every kind except `none` needs a `title` and an
  http `url`.
  - For `animation`, `comic`, `game` and `official-art`, the `image` (a
    reference still, never shown in the video) is passed to the engine as
    pixels when the job has no `ref` of its own. Without an image this WARNs,
    and an engine without reference support falls back to the design text.
  - For `live-action`, the still is an actor's face. It is never passed to a
    model (A11 FAIL), and the actor is never named. The design keeps costume,
    hair, colours and props only.
- A job naming an unknown cast id, a bad kind, a short design or a missing
  image file FAILs (A10). Research listing an adaptation while the art has no
  cast WARNs.

## Tool
HyperFrames renders the coded scenes to video (HTML to video, `npx
hyperframes`, Node 22+); `SCENE_GUIDE.md` holds the contract a scene must
keep. Use, adapt or skip any step below.

- **Voice.** `mvf voice <sid>` makes a take in `07-video/<sid>/takes/tNN/`: one
  WAV per line and `manifest.json` (speech spans and word times). It voices
  only changed lines, plus the script's `hook` variant; `--all` voices every
  line again.
  - The engine comes from `--engine`, then `voice.engine`, then the campaign's
    `voice_engine`, then `.babysit/marketing-video/config.json`.
  - `files` (built in) uses the user's recordings in
    `07-video/<sid>/recordings/<cue>.wav|mp3|m4a`. Run it without recordings to
    list the lines to record.
  - `omnivoice` (shipped extension, no voices included) clones `voice.ref` or
    designs a voice (`mvf voice-design`, `mvf voice-pick`), and tinyasr
    times each word (Whisper for ja, zh, ko, th). `--rehear --engine omnivoice`
    re-times any take. When the ASR could not hear words of a line (a WARN names the cue and the second),
    listen to it, and `mvf voice <sid> --redo B07` voices that line again on
    a new seed, keeping every other line of the take.
  - Reference voices (`<name>.wav` with a `.txt` of its words) are found in
    `<campaign>/voices/`, then the repo's `.babysit/marketing-video/voices/`,
    then the user's library `~/.babysit/marketing-video/voices/`. A voice
    found in a campaign or repo is copied into the library the first time it
    is used (and `mvf voice-pick` saves there too), so the user gives each
    voice once. A different voice under a library name stays in its campaign.
  - OmniVoice has no stock voices: `mode: preset` fails on it. Use `clone`
    with `voice.ref`.
  - Spoken spellings go in `brand.say`; captions keep the display spelling.
    Listen to every line.
  - **No voice** (`voice.mode: none`, e.g. a trend sound the owner adds in
    the app): skip `mvf voice`. Each beat lasts its `min_s` (`gap: 0` keeps
    them back to back), so set them from the sound's line starts. That timing
    counts as measured, and the master gets a silent AAC track; the sound is
    never baked in.
- **Scaffold.** `mvf scaffold <sid> [--hook H2] [--canvas 9x16] [--from DIR]`
  writes one project per canvas on the latest matching take:
  - generated files: `index.html`, `compositions/captions.html`,
    `timeline.json`, `STORYBOARD.md`, `SCENE_GUIDE.md` and `mvf.json`;
  - authored scenes: `compositions/<beat>.html`, created as placeholders and
    never overwritten.

  Re-run it after a re-voice: every slot, clip and caption moves and your
  scenes are kept.

  Two `campaign.json` settings reach the project:
  - A brand font HyperFrames does not bundle is written
    `brand.fonts.<role>: {"family", "file", "weight"}`. The file path is
    relative to the campaign. Scaffold copies the file and declares it for the
    captions. Without the file, the captions fall back to another font.
  - `fps` (24 to 60) sets a look drawn on frames, such as anime held on
    threes at 24. The project renders at that rate and every delivery file
    keeps it. Left out, the rate is 30.

  A project switched to another hook keeps the old opening as
  `<beat>.<hook>.html`. `--from` copies body scenes from another project, and
  a copy follows its source until you edit it.
- **Direction** (optional). `07-video/<sid>/direction.json` describes shots
  and effects as data, and scaffold renders them as generated scenes
  ([07-direction](07-direction.md)). Hand-authored scenes need none of it.
- **Sound.** `mvf score <proj> [--bed FILE | --bed auto:<mood> | --none]
  [--sfx none] [--seed N]` builds the track and re-scaffolds:
  - effect cues come from the direction (campaign `sfx/<kind>.wav`, then a
    library one-shot, then a synth), dipped under speech;
  - the bed is looped to the runtime, 7 dB under the voice between lines and
    ducked under speech;
  - it writes `assets/music/mixcheck.json`, which names any beat under the
    8 dB margin;
  - `--product-audio FILE[@IN] [--product-at S-E,S-E]` adds the product's
    own recorded sound (a narration, a player, a game) as a third stem,
    `product.wav`: at the voice's level in its windows (default: the pauses
    of the first 5 s), silent under every spoken line, rebuilt on each
    score; the bed ducks under its windows as it does under speech, and the
    cold viewer's brief marks them as the product's sound, not a silence. The report says the second it is first heard. Leave a pause for
    it (a beat's `gap`): under a spoken line it would have to sit 8 dB down,
    where nobody hears it. A hand-made `assets/music/product.wav` is mixed
    and measured the same way.
- **Thumbnail.** `mvf thumbnail <sid> [--canvas 16x9] [--art T1] [--text LINE]` writes
  `07-video/<sid>/thumb-<canvas>/index.html` once, then snapshots it to
  `thumbnail-<canvas>.jpg`. With no art, draw the picture in that page in
  code, or reuse the video's strongest scene. Edit the page and re-run. YouTube long-form needs
  one; a TikTok or Shorts cover is frame 0.
- **HyperFrames traps met in drawn scenes.**
  - GSAP moving an SVG `<g>` that carries a `transform` attribute replaces
    that attribute, and the figure jumps or vanishes. Put the static
    transform on an inner group and animate the outer one.
  - A nested composition counts its clips' `data-start` from its own start.
  - `svgOrigin` given only in a `fromTo`'s from-vars was ignored, and a
    rotation about `svgOrigin` drifted. Give the origin in both, or rotate a
    wrapper group about `transformOrigin`.
  - Shared drawing code (a channel's cast and places) can live in
    `assets/kit/*.js`. A scene loads it with `<script src="assets/kit/….js">`
    inside its own `<template>`, before the scene script. The generated
    `index.html` never needs editing for it.
- **A draft built before the voice** (estimated times, one file per
  chapter) moves into the scaffolded project one beat at a time:
  - every moment re-anchors to `MV.beat(id).words`, never to the draft's
    typed seconds. A draft timed by estimate had its picture land 3 s behind
    the words once it was voiced;
  - a shot that crosses a beat boundary is cut there, and the next beat
    redraws it and carries on the motion;
  - the scaffold's caption band and platform zones replace whatever band the
    draft kept clear.
- **Draft and export.** `mvf export <proj> --draft`, then `mvf export <proj>`
  and `mvf qa` ([08](08-delivery.md)).

## Extensions
`mvf extensions init` creates `.babysit/marketing-video/` (`extensions/`,
`voices/` and `config.json`, all gitignored). A campaign's own `extensions/`
is gitignored too. An extension is `<name>.py`, or `<name>/extension.py` when it
has helper files. It exports any of:

- `SOURCES = {"ns.name": Source(about, kinds, fetch, params, needs)}`. Its
  `fetch(params)` returns material Items (stage 0.5) and only reads.
- `VOICES = {"name": Voice(about, modes, command=[…] | run=fn, cwd, opts,
  needs)}`.
  - A command is run as `[*command, take|design|rehear, --job job.json,
    --out DIR, --opt-name value…]`, and `run(mode, job, out, opts)` runs in
    process.
  - The job is `{language, say, voice: {mode, ref_wav?, ref_txt?, name?,
    speed}, cues: [{id, text, voice?}], workdir}`.
  - The engine writes `<cue>.wav` and `manifest.json`, which is `{cues: [{id,
    text, path, duration_s, speech: [s, e], words: [{w, s, e}]}]}`.
- `IMAGES = {"name": Image(about, command=[…] | run=fn, max_pixels, step,
  sides, refs, transparent, paid, heavy, needs)}`.
  - A command is run as `[*command, prompt, -o out.png, --size WxH, --seed N,
    [--ref path], [--transparent]]`. It may print a JSON receipt (`seconds`,
    `cost_usd`) as its last stdout line.
  - `run(req, out)` gets `{prompt, size, seed, ref, transparent}`.
  - The draw size is the largest `step` multiple inside `sides` and
    `max_pixels` at the canvas aspect. An engine marked `paid` runs only with
    `--spend`.
- `KINDS` (extra material kinds) and `RECIPES` (the same shape as
  `recipes.json`).

Search order, where the first definition wins: the campaign, then
`.babysit/marketing-video`, then `$MVF_EXTENSIONS`, then the skill's own.
`mvf extensions` lists what loaded and from where. Secrets come from the
environment variables named in `needs`, never from files. Set `$MVF_HEAVY` (or
config `"heavy"`) to a queue or lock command so model and render jobs run one at
a time. Extensions read; they never post, log in or spend.
