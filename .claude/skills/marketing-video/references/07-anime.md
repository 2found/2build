# Stage 7c - Anime in code (`tools/anime`)

The default look (owner's decision, 2026-12-24): cel-shaded 3D figures in
cloth that moves, real camera work, light, weather and impact frames. All of
it is code, rendered on this machine's GPU; no picture is generated. A video
leaves it when the owner, the brief or the channel's brand names another
look, or when nobody is in it. What it does for motion is the floor for every
other look too: [the motion bar](07-craft.md#the-motion-bar). The bar for
faces, light and movement is a Japanese studio's anime film (owner,
2026-12-24): judge a sheet against that, not against the last cut.

The engine draws the **shots**; `mvf scaffold` still owns the edit: the voice,
the captions, the titles, the sound and the export.

```
node tools/anime/render.mjs still film.js sheet.jpg s01@0.5 s02@1.2 …   # one contact sheet, a few seconds
node tools/anime/render.mjs clip  film.js clips [s01 …]                 # one mp4 per shot, for direction.json
```
The first run installs pinned packages into `~/.cache/mvf/anime`
(`MVF_ANIME_HOME`) and downloads each base figure it needs. Needs node,
ffmpeg and a headless Chrome (Playwright's or HyperFrames', or `MVF_CHROME`).

## Order of work
1. **Voice first.** `mvf voice`, then `mvf scaffold`, gives `timeline.json`:
   the measured time of every word. An edit script in the campaign turns it
   into `cuts.json` (each shot's length and the words said in it) and into
   `direction.json` (each shot a `{video, at}`). Poses, impacts and mouths then
   land on words, and a re-voice moves them all.
2. **Cast sheet.** A character viewers already know from a film or a series
   keeps that design ([below](#a-known-character-keeps-its-known-look)). Dress each figure and look at it full, bust, face and back
   before any shot. A collar or hair fault repeats in every shot after it.
3. **Every shot as a still**, two or three times each, on contact sheets.
   Staging is fixed here: a still costs a second, a clip a minute.
4. **Clips**, then `mvf scaffold`, `score`, and the review by looking.
   Re-render only the shots that changed.

## A film
```js
import { runFilm, camera, pose, blink, Char, sword } from "@anime";
runFilm({ W: 1080, H: 1920, fps: 24, shots: { s01: { dur: 2.4, async build() {
  const a = await hero(), set = temple(), cam = camera({ from: (t) => [0.4, 1.5, 2 - t * 0.1], at: [0, 1.5, 0], fov: 30 });
  a.keys = [[0, STANCE], [0.8, PUNCH, 0.15, "out5"]];          // [when, pose, how long it takes, ease]
  a.expr = (t) => ({ blink: blink(t), BRW_Angry: 0.8 });       // VRM names, or one part of the face
  a.move = (t) => ({ at: [0, 0, 0], yaw: 20 });
  return { scene: set.scene, camera: cam, chars: [a], update(t) { cam.go(t); set.go(t, cam); },
           grade: (t) => ({ bloom: 0.8, focus: 2, range: 0.6, blur: 7 }) };
} } } });
```
| File | What it holds |
| --- | --- |
| `char.js`, `garments.js`, `wear.js` | the figure: `Char.make(url, spec)`, `pose`, `STAND`, `HANDS`, `blink`; robe, collar, belt, skirts, sleeves; drawn brows, bound forearms, a rope or strap across the chest |
| `act.js` | what makes a pose act: `LAG`, the `act` ease, `alive`, `walk` |
| `cel.js` | the two-tone light: shadows a figure casts on itself, the fringe's shadow on the forehead, the band of light on hair, the hard line of light behind; on by itself |
| `hair.js`, `cloth.js`, `folds.js` | ponytail, back hair, combed-up hair with a clean hairline, a parting, untidy hair swept past the ears, topknot, beard; the cloth and hair simulation, `WIND`; painted folds |
| `env.js` | sky, wet ground with reflections, temple hall, lanterns, karst peaks, mist, rain |
| `fx.js` | swords, swarms, ribbons, lightning, shock rings, a cage of light, debris, focus lines, slashes |
| `stage.js` | `probe` (where a bone is at a time), `fistAt` (a figure placed by its fist), `cutout` (a silhouette that can grow) |
| `post.js` | focus blur, bloom, colour gradients over the frame, impact frames (`invert`, `mono`, `white`), radial blur, `drain` (0 to 1: every colour leaves but red) |

- The figure faces `+z`, its own left is `+x`. Hands are placed in arm lengths
  from the shoulder, feet in metres; elbows and knees follow.
- **Acting comes with the keys.** Name no ease and a move leans back, passes
  the pose and settles, with each part starting in its own time and the hands
  on arcs. Name `"out5"` or `"snap"` for a blow. A figure at rest breathes,
  shifts and glances: `char.life` is 0 for a statue, 1 by default, up to 2
  for someone tired or drunk.
- `outfit.skirt` is one layer or a list, inner first; `open` (0 to 0.4) slits
  a layer down the front, so give it `pants` and `bootTop`. `sleeve.puff` is the
  wrist radius a full sleeve is gathered to, and `bracer` binds the forearm
  below it. `bareArm` (0 shoulder to 1 wrist) and `bareLeg` (metres from the
  floor) show skin past a short sleeve or a rolled trouser. A short or open layer needs `memory: 0.07` or a gust turns it inside out.
- `char.over = (p, t) => walk(p, t, { period, stride })` walks. The root must
  travel `4 * stride / period` metres a second, or the feet slide.
- `spec.age` (0 to 1.5) narrows the eyes and lengthens the jaw, so a young
  base plays a grown man. `narrow` (0 to 0.3) and `browTilt` (0 to 0.4) make a
  stern face, `browW` (pixels) a heavy brow. `eye` (0 to 0.2) makes smaller
  eyes and `jaw` (0 to 0.15) a squarer jaw, for a face nearer to life;
  `browDraw: { w, rise, arch, y }` paints new brows, thick and straight if asked. With hair combed up (`updo`), set
  `bald: true` so the base's own ragged hairline goes. `root.scale` makes a giant: cloth, hair and
  collisions grow with it.
- **The key is the first `DirectionalLight` in the scene.** Shadows and the
  line of light behind follow it. A shot returns `shadow: { edge: "#colour" }`
  to tint that line, or `shadow: { off: true }` for none.
- A light breeze blows in every shot. Give open ground more (`WIND.k` 3 to 5,
  set while the scene is built): hair, sleeves and hems then live through a
  held pose.
- **After a change to a garment, look at a bulky figure and a giant too.** The
  belt, skirt and sleeves are measured on the body, so a fault may show on one
  build only.
- Bodies move on twos (12 drawings a second) and the camera on ones: that
  pairing is much of the anime feel. `twos: false` on an impact shot.
- Frames must run in order, because cloth remembers. The same film renders the
  same frames every time.

## Base figures
`models.json` lists sample models whose own metadata says CC0 with commercial
use allowed. They are downloaded by commit and hash, and never committed. Read
the licence inside any other VRM before using it: samples in the same
collection are marked "Other". The base gives a face, hands and a skeleton;
the clothes, hair, colours, wrinkles and props are yours, so two figures from
one base do not look alike. Keep each character's dress function with the
channel's brand files and import it from every episode.

## A known character keeps its known look
Viewers of an adaptation already carry the hero's face from its series, and a
new design reads as a stranger or as a mistake (owner, 2026-12-24). So before
dressing one:
1. Find two or three stills of the series' design: a face close up, a full
   figure, a side. Write down what a viewer would name: the hairline and
   parting, how the hair is tied, the brow's weight and angle, the eye's width
   and colour, facial hair, each layer of clothing, what is worn or carried.
2. Build those in code, in this order: hair silhouette, brows, eyes, facial
   hair, clothes, props. The first three decide whether the character is
   recognised at phone size.
3. Put the cast sheet beside the stills and name what still differs. Ask for
   the name from someone who knows the series and was not told, when you can.

The stills are for looking only. They never enter the video, a texture or the
repository, and no pose or composition is traced from one. Invent a design
only for a character who has none on screen.

## What makes it read as anime (learned on Kiếm Lai ep 7, 2026-12-24)
- **Faces by part.** The ready-made `angry` and `surprised` also open the
  mouth, and a hero showing teeth reads as a smirk. Use `BRW_`, `EYE_` and
  `MTH_` parts; open the mouth only for a line or a shout.
- **Shadows with an edge are most of the look.** A chin on a neck, a fringe on
  a forehead, an arm across a chest. Soft shading on skin reads as a game model.
  Put the key above and to one side, never behind the camera.
- **Black hair is not black**: a jagged band of light round the crown, and a
  tail that swings as one mass. Loose threads read as a broken simulation.
- **Light is quiet, then loud.** A glow sprite in front of a face at strength
  1 or more burns the face white. Glows sit near 0.2 to 0.5; only an impact
  goes over 1, for two or three frames.
- **An impact is four things on one word**: a held wind-up, a pose reached in
  0.15 s, an inverted frame two frames later, and a camera kick that decays.
- **In 9:16, put two people in depth, not side by side.** A camera about 50°
  off the line between them holds both; from the side one is always cut off.
- **Scale is staging.** A giant is a giant beside a small back in the same
  frame, seen from knee height, with his head in the clouds' colour. Alone he
  is a man.
- **Look at every new figure from behind and from the side.** A base's own
  hair hides a bare crown until the camera goes round.
- **Show the verb.** When the voice says they die and come back, they burst
  and stand up again on those words. A cold viewer called a line said over a
  standing figure the weakest moment of the film.
- **A number said is a number seen.** Seven strikes land one at a time, about
  0.14 s apart, not in one flash.
- **The first second has one event**: something falls, stops or breaks before
  the title has been read.
- **Two old men with white beards are one man** to a stranger. Give the second
  a name plate, or another silhouette.
- **Give a long line two shots.** Past about 3 s on one framing the picture
  waits for the voice. Cut on a word, to a new size or a new side.
- **Dark clothes under the robe.** A lunge parts the skirt, and pale legs read
  as bare skin.
- **Depth of field on every close shot.** It hides the simple set and points
  at the eyes.
- A real product screen is a texture on a phone in the scene, always a capture.

- **A face carries the shot, so bring the camera to it.** A cold viewer rated the
  strongest entry below the weakest one because its victim was a small figure
  under a big sky. Open a payoff on the face, cut once per blow, and end waist-up.
- A woman with combed-back hair needs `parted({ wisps: 6 })`, a painted nose
  shadow, dark lashes and a mouth colour, or she reads as a shop dummy.
- A sword is a blade first. A light beam alone reads as a ray: put a `sword()` at
  its head, and keep the `swarm` glow (`tw`, `k`) below the steel.
- What is left after a blow (a skeleton, a broken wall) wears pieces of what it
  was: rags, a cracked plate, the weapon.

## The standard, and how to check it
Each line is a thing to look for on a sheet, a strip or the cut. How to reach
it is the film's own business.
- **Every face can act.** One sheet of each figure with six or seven
  expressions, before any shot: a stranger names each feeling without the line.
  A smile is warm and shows no fangs, and a mouth that is speaking is not also
  smiling.
- **Every shot is framed on what it is about.** The head, the hand and the
  prop that the line names are inside the frame at the moment they matter,
  measured from the figure (`probe`), not guessed.
- **A line about the hero shows the hero's face.** A silhouette reads as
  "somebody".
- **Every shot has a verb** that the body does, with a cause before it and a
  trace after it: [the motion bar](07-craft.md#the-motion-bar).

## Limits
- Faces come from the base's face shape: `age`, `eye`, `jaw`, brows, folds and
  a beard carry it some way, and a round young face stays a little young.
- Cloth passes through itself in fast turns; cut before it shows. A long walk
  shows the trousers at the front of the robe: frame it above the knee.
- An inked outline does not follow an `InstancedMesh`: every copy is drawn at
  the origin. Leave instanced props without one.
- A film of about 60 s in 28 shots took about 10 minutes to render on an M1
  Pro (0.6 to 1 s a frame, three shots at once). One
  render at a time on a shared machine, and not while a voice take runs.
- Hands hold a sword or a phone; two hands on one prop, or two people
  touching, need posing by eye.
