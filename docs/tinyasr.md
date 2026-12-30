# Speech to text with tinyasr

[tinyasr](https://github.com/dkaraush/tinyasr) (Apache-2.0) turns speech into
text with a time for each word, on the machine it runs on: no API key, no GPU,
30–40 MB per language. This page is for reusing it in another project. Here it
times the captions of `marketing-video` and transcribes videos for
`niche-audit`.

## Take the runner

One file does everything: [tinyasr.mjs](../.claude/skills/marketing-video/tools/extensions/omnivoice/tinyasr.mjs).
Copy it into your project. It has no npm packages and needs Node 22+ and
`ffmpeg`.

```bash
node tinyasr.mjs --language vi talk.mp3            # the text
node tinyasr.mjs --language vi --json a.wav b.mp4  # one JSON line per file
```

```json
{"text": "Xin chào các bạn.", "words": [{"text": "Xin", "start": 0.2, "end": 0.4}]}
```

Times are in seconds. ffmpeg reads the input, so any audio or video file works.
The first use of a language downloads the WebAssembly build, the voice
detector and the model to `~/.cache/tinyasr/` (or `$XDG_CACHE_HOME`), pinned to
one commit and checked by SHA-256. After that it works offline. In a container,
run it once at build time so that the image holds the model.

## Call it from code

Loading the model costs more than a short clip, so load once and send many
files.

**Node:** the call blocks the event loop. In a server, use a worker thread or
the child process below.

```js
import { load } from "./tinyasr.mjs";
const hear = await load("vi");
const { text, words } = hear("talk.mp3");
```

**Bun:** Bun 1.3 cannot load the build the runner uses ("relaxed simd
instructions not supported"). Either start `node` as below, or change `WASM` in
your copy to the plain build, which gave the same text in our test:

```js
const WASM = ["web/tinyasr.wasm", "feaf674f85b66ff80243397f3c10f103d5eef92ffae277490601ea45af2eb0e7"];
```

**Any other language:** keep one process open, write a path per line, read a
JSON line back. No line back means it stopped, with the reason on stderr.

```python
import json, subprocess
p = subprocess.Popen(["node", "tinyasr.mjs", "--language", "vi", "--json"],
                     stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
p.stdin.write("talk.mp3\n"); p.stdin.flush()
result = json.loads(p.stdout.readline())
```

One process handles one file at a time and one language. For more at once, run
more processes.

**Browser, iOS, Android, live audio:** we have not used these. tinyasr has a
[browser demo](https://dkaraush.github.io/tinyasr/web/) and a
[C API](https://github.com/dkaraush/tinyasr/blob/c2e03f26442ab2e4b9e14c3919a85eede2f86d84/include/tinyasr.h)
with streaming. There is no prebuilt native library: you build it with Rust.

## Which languages

| Language | Use |
| --- | --- |
| vi, en | tinyasr. Measured on our own recordings, below |
| es, it, pt, fr, de, id | tinyasr. Checked on one synthetic sentence each |
| ja | Whisper for word times: tinyasr gives one time per sentence. Its text is usable |
| ko | Whisper for word times: tinyasr splits words into syllables |
| zh, th and the rest | Not tried here. tinyasr has models for [75 languages](https://github.com/dkaraush/tinyasr#models) |

You must name the language; tinyasr does not guess it. To add one, put its model
file and SHA-256 in `MODELS`, then look at `words` for a real clip before you
rely on the times.

## What we measured

2026-12-30, voices made by OmniVoice, against the `whisper-small` times saved
with the same recordings. "Start error" is how far the nearest word starts from
the moment sound returns after a silence.

| | Lines, words | Words missed | Start error, median | Start error, 90% within |
| --- | --- | --- | --- | --- |
| vi, whisper-small | 40, 971 | 3 | 30 ms | 90 ms |
| vi, tinyasr | 40, 971 | 2 | 30 ms | 80 ms |
| en, whisper-small | 14, 168 | 2 | 30 ms | 152 ms |
| en, tinyasr | 14, 168 | 3 | 20 ms | 30 ms |

Two minutes of a real Vietnamese YouTube narration also came out readable, with
punctuation; we did not score it. Speed is not in the table because the machine
was busy: 16 s of audio took about 2.3 s of CPU on an M1 Pro, loading included.

## Before you rely on it

- **Word ends are ours.** tinyasr often ends a word 40 ms after it starts.
  `hold()` in the runner extends it until the sound stops or the next word
  starts. If you call the C API or the WebAssembly file yourself, do the same.
- **Numbers and names.** It writes what it hears: "2dear" came back as "two
  deer". If you know the script, align to it instead of showing the raw text.
- **Long files.** The decoded audio is held in memory, about 230 MB per hour.
  Cut anything over 2 hours.
- **Updating.** Change `COMMIT` and every SHA-256 together, then compare a few
  real clips. A new commit may change the model format.
- **Licence.** Code and models are Apache-2.0. If you ship them inside a
  product, include the licence text.
