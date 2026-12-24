# Stage 7 - Craft (picture and cut)

What makes a directed short look made rather than assembled. These are
standards to judge a cut by, not a recipe: the direction is yours, and every
check behind them WARNs. Read it with [07-direction](07-direction.md) while you
direct and with [07-review](07-review.md) while you look at the draft.

## Motion
You know easing, anticipation and follow-through; use them by the beat's tone.
What is specific here:
- **One lead.** A third of the frame or less moves at once, the rest waits or
  follows 0.1–0.2 s behind. Several scene agents each adding a little motion
  is how a frame turns to noise.
- **Hold after landing.** A pose, a number or a word that lands holds for at
  least 0.4 s (a key moment 1.5 s), or nobody reads it on a phone.
- The kit already leans big `moves` and rig swings back before they go
  (`antic`, [07-direction](07-direction.md)); do not add a second wind-up.

### A blow, a dash, an impact
- **Frame the contact first.** A hit drawn at a tenth of the frame reads as
  nothing at phone size, whatever the effects: punch in (`keys`) to the fist
  and the head on the blow, and make the target react on the contact frame.
  Do this before adding anything below.
- **Optional, and unproven:** a `snap` to the release pose, a `freeze` on
  contact (0.08–0.2 s), stepped poses (`steps: 12`) and dash after-images
  (`ghosts`, or `speedlines` linear). In a blind A/B on framed-small fights
  (2026-11-10) none of them gave a visible gain, a freeze delayed the payoff
  and ghosts on a short or vertical move read as a smear. Add one only when a
  with/without frame strip shows it helps. A close character's acting is
  different: see [Characters that act](#characters-that-act).
- **Stepped motion needs a matching frame rate.** HyperFrames renders at 30
  fps unless the root sets `data-fps`. Poses held on twos or threes of a
  24 fps count then last 2 frames on some holds and 3 on others, and the
  rhythm wobbles. Set `data-fps="24"` on a cut timed in 24 fps frames.
- A glow washes out on paper: keep it for dark plates, and use ink on paper
  (lines, solid shapes).

### The motion bar
The owner set the smoothness of the 3D anime engine as the floor for every
look (2026-12-24). The engine does all of this by itself
([07-anime](07-anime.md)); any other look builds it in.
- **It moves in its own joints.** A picture that is panned, zoomed or slid
  does not count as animation. A flat figure has at least a head, a torso,
  two-part arms and eyes that move apart.
- **Parts arrive one after another.** The eyes and head lead, the hips
  follow, then the chest, the hand, the wrist, the fingers, over about
  0.25 s in all. A body whose parts all start and stop together is a puppet.
- **A move leans back, passes its mark and settles**: about 5% back, 4%
  past, in one ease. A blow drops the lean and lands in 0.15 s. A hand
  travels on an arc round the shoulder, not on a straight line.
- **Loose things follow later**: hair, cloth, a tail, a strap, a
  shadow, a card's corner. They are still moving when the body has stopped.
- **The camera moves on every frame**, even when the bodies are held on twos,
  and near, middle and far shift by different amounts.
- **Nothing alive freezes.** Breath, a blink, a glance, drifting dust. A
  freeze is a choice at an impact and lasts under 0.2 s.
- **Measure it** on the export:
  `ffmpeg -i out.mp4 -vf freezedetect=n=0.0005:d=0.25 -f null -`. Every
  freeze it prints is one you meant, or a fault.

**Smooth is not the same as acting.** A cut can meet every line above with
its figures standing, breathing and talking. One episode did (2026-12-24):
the owner called it weaker than the one before, and it measured half the
change between frames and a quarter of the strong motion. The standard:
- **Each shot has a verb the whole body does**, or a thing that happens to the
  body. "Stands", "looks" and "talks" are held shots: each is a choice, next to
  shots that move.
- **An action has three parts on screen**: what gathers, what strikes, and what
  it leaves behind (people, objects, ground, light).
- **The peak out-moves everything round it**, and the opening beat is among the
  liveliest.
- **The place changes when the story turns.** A set used again comes back in
  another state, light or view.
- **A cut acts as much as the best one the owner approved.** That cut is the
  bar, kept as numbers.

Audit it, in this order:
1. **On paper.** Go down the shot list and write each shot's verb. Count the
   held ones, and the shots that share a set and a light.
2. **Built against approved.** Lay each finished shot beside the `visual` the
   owner approved. Anything left out or made smaller goes back in, or is told
   to the owner with its reason when the cut is handed over.
3. **By number.** `mvf motion <proj>` prints how much each beat acts beside the
   bar, and export warns under 80% of it (PX9). When the owner approves a
   cut's animation, keep it with `mvf motion <proj> --bar`.
4. **By eye.** It also writes `review/motion.jpg`: the quietest and the
   strongest beats as frames in order. Name what each body does from the first
   frame to the last. The number counts a flash or falling rain as action;
   only the strip shows whether somebody acts.

### Poses
Most frames of a short are held poses, and code draws a straight, mirrored
figure unless told otherwise. Check each pose filled in black: the action
shows in the outline, with daylight between arm and torso. Snapshot the
extreme (the wind-up or the just-after) and push it past what feels natural;
a phone and a chibi body both shrink it.

### Characters that act
A drawn character reads as alive through a few habits, whatever the style.
Numbers are frames at 24 fps. The rates, blink and mouth counts come from
animation references (ANN, Animation Obsessive, Bloop, Clip Studio); the
breath and lag figures are estimates to tune by eye.
- **Hold drawings, do not glide.** Hand animation changes the drawing every 2
  frames (12 a second) for normal action and every 3 (8 a second, the TV
  anime default) for calm or weighty action; only a fast release goes to
  every frame. Quantise a character's transforms to those steps (GSAP
  `steps(n)`), and leave the camera and the scenery smooth. A move can start
  on ones and drop to threes as it settles.
- **Pose, hold, pose.** Jump between key poses with little in between and
  hold each one (6–12 frames, longer for a reaction) so it reads.
- **Blinks have a half-shut drawing.** Half 2, shut 1–2, half 2, open: about
  6 frames, every 2–6 s at no fixed interval, one extra after a head turn.
  A blink that only swaps open and shut reads as a flicker.
- **A talking mouth moves.** Three mouths (closed, half, open), a new one
  every 2–3 frames while the voice speaks, never the same twice, closed now
  and then; it shuts 2–3 frames after the sentence ends. A still mouth under
  a voice reads as a dub.
- **Never fully still.** A slow breath (scale 1–2%, a 2.5–3 s cycle, on
  threes), and loose parts (hair, a beard, a tail, a flame, a sleeve)
  swaying on their own cycle 2–4 frames behind the body. Keep both small:
  they are noticed only when missing.
- **A take (surprise, a shock, a hit received).** Squash 2 frames, one
  stretched smear frame toward the move, the pose just past its mark, a
  stepped shake that decays (10, −8, 6, −4, 2 px on twos), a hold, then
  settle on threes. The face changes on the smear, not after. For a big
  one, add radial focus lines boiling on twos while it holds, and at most
  one inverted impact frame (1–2 frames). An impact frame is a flash: one
  per shot, never three in a second.
- On a face filling the frame the owner judged these clearly better than
  the same beats on smooth twos with a one-frame blink and a still mouth
  (stacked side-by-side study, 2026-11-18). That contrasts with the fights
  above, framed small, where stepping showed nothing: the habits sell a
  face and a body the viewer can see.

## Devices
A number or a comparison is a relation, and a relation can be shown. The line
"one in thirty passes" is heard once; 30 dots with one lit is seen and kept.
- Match the device to the relation: a count rising (`counter`), a share
  (`dots`), ranks against ranks (`ladder`), sizes side by side (`bars`), two
  options (`compare`), an order (`steps`), anything else (`html` or a drawn
  `svg` layer).
- The device tells what the picture alone could not. If the plate already
  shows the three cups, three dots add nothing: `device: none`.
- It lands on the word that says it and holds until the line is understood.
  One device per beat; two at once compete.
- Every value it shows is a fact the beat cites.
- **A size reference from today is marked as one.** A house cat drawn in
  full colour inside a Cretaceous burrow, to show "cat-sized", read to a
  cold viewer as "cats survived too". Draw the yardstick as a grey ghost
  with a dashed rim and a label, so it is clearly a comparison.
- **One symbol, one meaning per video.** The same cut used "Zzz" for the
  sage's sleep and for a starving dinosaur, and the viewer read the
  starving one as asleep.

## Cuts and rhythm
- Lint measures shots of even length (V6), one camera move twice in a row (V5)
  and one framing across three cuts (SH3). The rest of the cut is your eye.
- **Tempo from the script.** A beat's `tempo` (`fast`, `breath`, `hold`) is the
  writer's note on pace: cut fast beats tight, give a breath beat air, leave a
  hold beat alone.
- **The picture changes about every 4 s** (V2, V3): a cut, a camera move to a
  new framing, a reveal or a large pose change. A push so slow that it stays on
  its framing is a `drift` in the shot list, and is not one. Go faster where the tempo asks, and hold
  longer when the hold is the point. A 43 s cut with nine shots (about 5 s
  each, one frame held 9 s) was "about half as dense as a short needs" to its
  cold viewer, who scored it 4.
- **A camera that travels can replace most cuts.** In a scene that stays in
  one place, move to the next framing instead of cutting to it. One channel
  built in this style (20
  videos, about 37,000 frames, measured 2026-12; a reference to check our own
  cuts against, not a rule) averaged one move every 6 s and a median of 3 hard
  cuts a video:
  - a move takes 1–1.3 s on an eased curve and then drifts on, never to a dead stop;
  - most moves are a push or a pull;
  - a hard cut is used only for a change of place, on an impact, and the next shot is already moving the same way;
  - framings are linked by a near layer sweeping across (a `fill` layer at small `z`), a fast `whip`, following a walking character, a push onto the object the line names, a crane back to show scale, or a cut on action.
  With the layered rig this is a `cam` drift plus chained `keys` punch-ins
  with no hold between them; in a room built in 3D (`lt3d.js`,
  [07-production](07-production.md#a-place-built-once-filmed-from-several-sides))
  it is `S.go` then `S.drift`, and `S.cut` for a change of side.
- **The peak gets the biggest picture.** The same cut built its voice to the
  asteroid strike and showed a few brown dots, and the viewer named that the
  moment they would leave. Give the story's peak the frame's full width,
  a flash and a shake; spend the drawing time there first.

## Empty space
A frame with room left over is a framing problem, not a decoration problem.
- **The subject takes the room.** Bring it closer, make it larger or move it
  into the gap (a punch-in, the object the line names drawn big, the next
  thing the voice needs). Scenery added to cover the gap leaves the subject
  as small as it was.
- **A band that never changes is empty too.** One cut filled the lower 40% of
  every frame with the same lantern pond for three minutes after its cold
  viewer named the gap: the frame measured full and the viewer still had
  nothing to look at there. A place earns its area by changing with the
  story or by being where the action happens.
- Room kept on purpose (a breath beat, a held key moment, space the captions
  need) is a choice: say which.

## Key moments
The 2–4 lines marked `key_moment` ([05-script](05-script.md#craft)) are the
ones the viewer should keep. Each gets the picture and the sound at once:
- **Picture:** the clearest framing of the video (a punch-in, a still subject,
  the device landing), on the word, then still for at least 1.5 s after it.
- **Sound:** one hit on the last word, then the bed ducks a further 6 dB over
  the hold, so the line rings in a quiet space. Direction places both; a cue
  of your own within 0.3 s replaces the hit, and `key_sfx: false` drops it.
- Nothing new enters during the hold. A key moment that shares the frame with
  an entrance loses to the entrance.
- **Hold the framing, not the picture.** The voice is silent here, so the
  picture has to carry it: the listener's face changes, dust settles, the
  camera keeps drifting. 16 of 72 cold viewers named a silent gap at the
  second they would swipe.

## Clichés
A frame that could open anyone's video tells the viewer this one is like the
others. The usual ones:
- glowing particles or bokeh over a dark gradient;
- a centred title on a blurred photo;
- a floating phone mock-up turning in space;
- a generic city at night, a starfield or a globe;
- a lens flare or a light leak used as a transition;
- a stock handshake, a lightbulb or a rocket for "an idea" or "growth";
- a scrolling wall of code or numbers;
- text that types itself in for no reason.

Generated design also drifts to the same few choices, and viewers now spot
them: a purple-to-cyan gradient, warm cream with terracotta or indigo, slate
navy, glass cards floating on a neutral ground, neon glow or bloom on
everything, bouncy elastic easing on a serious subject, spotless flat
surfaces, a camera that drifts for no reason, and Inter, Roboto, Montserrat,
Poppins or Space Grotesk as the type. Any of them can be right when this
video's idea asks for it; then say why.

**The test: could this frame belong to another video?** Look at each frame of
the contact sheet and ask it. If it could, replace it with something only this
video has: its character doing the thing, its object, its real screen, its
number shown as a device. The cold viewer asks the same question
([07-review](07-review.md#cold-viewer)).
