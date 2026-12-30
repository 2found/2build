#!/usr/bin/env python3
"""Voice a marketing script locally with OmniVoice; tinyasr or Whisper times each word.

Runs in its own Python environment for torch, OmniVoice and Whisper (tinyasr runs in Node) — by default an
ephemeral `uv run --with …` env built by extension.py, or $MVF_OMNIVOICE_PYTHON —
through the heavy prefix when one is configured. Its text frontend is the sibling
tts_text.py. `mvf voice --engine omnivoice` and `mvf voice-design` call it; run it by
hand only to debug.

  take   --job cues.json --out <take-dir>          one WAV per cue + manifest.json
  design --job design.json --out <voices-dir>      N candidate reference voices
  rehear --job say.json --out <take-dir>           re-time the words of a take, same audio

Each cue is cleaned and chunked by tts_text.py (chunk_plan), synthesised chunk by
chunk once, and transcribed with word timestamps only to time the script's words.
Nothing checks what was said against the script: listen to every line.

Display words map to spoken words one to many (a brand respelling, a number said
as words), so captions keep the script's spelling with the voice's timing. Vietnamese
written forms (numbers, dates, times, money, percent, ranges) are read by
vi_numbers.py, on the script side and on what the ASR heard.
"""
from __future__ import annotations

import argparse
import difflib
import hashlib
import json
import re
import subprocess
import sys
import time
import unicodedata
import wave
from pathlib import Path

HERE = Path(__file__).resolve().parent
TOOLS = HERE.parents[1]
sys.path[:0] = [str(HERE), str(TOOLS)]
import tts_text  # noqa: E402  (stdlib-only text frontend, sibling file)
from mvflib.common import fold, say_map, words  # noqa: E402  (stdlib-only, safe in this env)
from vi_numbers import SPAN as VI_SPAN, normalize_vi  # noqa: E402

SETTINGS = dict(num_step=32, guidance_scale=2.5, position_temperature=3.0, class_temperature=0.0)
LANG_NAMES = {"vi": "vietnamese", "en": "english", "ja": "japanese", "zh": "chinese", "ko": "korean",
              "fr": "french", "de": "german", "es": "spanish", "pt": "portuguese", "id": "indonesian", "th": "thai"}
PERCENT = {"vi": "phần trăm", "en": "percent"}
SIL_DB = -40.0
TINYASR_LANGS = ("vi", "en", "es", "it", "pt", "fr", "de", "id")  # MODELS in tinyasr.mjs


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


# ---------- text: display → spoken ----------

def _expand_word(w: str, lang: str, say: dict) -> str:
    key = {k.lower(): v for k, v in say.items()}
    if w.lower() in key:
        return key[w.lower()]
    m = re.fullmatch(r"(\d+)(%?)", w)
    if m and lang == "vi":
        return normalize_vi(w)  # the worker's reader; num2words says "hai mươi bốn" for 24
    if m:
        from num2words import num2words
        n = num2words(int(m.group(1)), lang=lang).replace("-", " ")
        return n + (" " + PERCENT.get(lang, "percent") if m.group(2) else "")
    return w


def spoken_text(display: str, lang: str, say: dict) -> tuple[str, list[int]]:
    """The text to synthesise, and how many spoken tokens each display word became.
    A say key or a Vietnamese written form may span several display words
    ("acme2.app", "28/10/2026", "49.000đ"): its spoken tokens are shared out so every
    display word still gets at least one."""
    counts: list[int] = []
    multi = sorted((k for k in say if len(words(k)) > 1), key=len, reverse=True)
    pat = "|".join([re.escape(k) for k in multi] + ([VI_SPAN] if lang == "vi" else []) + [r"[\w'’%]+"])

    def sub(m):
        tok = m.group(0)
        n = len(words(tok))
        out = next((v for k, v in say.items() if k.lower() == tok.lower()), None)
        if out is None and lang == "vi" and re.fullmatch(VI_SPAN, tok, flags=re.I):
            out = normalize_vi(tok)
            if re.search(r"ngày\s*$", m.string[max(0, m.start() - 8):m.start()], flags=re.I):
                out = re.sub(r"^ngày ", "", out)  # "ngày 28/10/2026" must not say "ngày" twice
            if tok[:1].isupper():
                out = out[:1].upper() + out[1:]
        if out is None:
            out = _expand_word(tok, lang, say)
        k = len(fold(out))
        counts.extend([max(1, k - (n - 1))] + [1] * (n - 1))
        return out
    text = re.sub(pat, sub, unicodedata.normalize("NFC", display), flags=re.I)
    return text, counts


def _merge_letters(toks: list[str]) -> tuple[list[str], list[int]]:
    """Spelled-out letters ("m t l") and the acronym ASR writes ("mtl") compare as
    one token: merge runs of single letters. Returns merged tokens and, for each
    input token, the index of its merged token."""
    out, idx, run = [], [], False
    for t in toks:
        letter = len(t) == 1 and t.isalpha()
        if letter and run:
            out[-1] += t
        else:
            out.append(t)
        run = letter
        idx.append(len(out) - 1)
    return out, idx


_SPOKEN_SYMBOLS = {"dot", "chấm", "cham"}  # "cham": "chấm" once fold() has dropped the tones
_DIGIT_WORDS = dict(zip("0123456789", "zero one two three four five six seven eight nine".split()))
_DIGIT_WORDS_VI = dict(zip("0123456789", "khong mot hai ba bon nam sau bay tam chin".split()))
_HOMOPHONES = {"to": "two", "too": "two"}  # "2go" is said "to go"


def _same_letters(spoken: list[str], heard: list[str]) -> bool:
    """True when two token runs differ only in spacing, a spoken "dot"/"chấm" or a digit
    written for its word, in English or Vietnamese: "acme two dot app" vs "acme2 app",
    "acme hai cham com" vs "acme2 com"."""
    def squash(toks, digits, homophones):
        s = "".join(homophones.get(t, t) for t in toks if t not in _SPOKEN_SYMBOLS)
        return "".join(digits.get(c, c) for c in s)
    return bool(spoken) and any(squash(spoken, d, h) == squash(heard, d, h)
                                for d in (_DIGIT_WORDS, _DIGIT_WORDS_VI) for h in (_HOMOPHONES, {}))


# Every language is cleaned by tts_text.clean_text, with two exceptions outside
# Vietnamese: written forms are not read in Vietnamese ("15:30" is not "mười lăm giờ ba
# mươi"; spoken_text has already said the numbers), and an apostrophe inside a word
# ("I'm", "don't") survives, carried through the punctuation whitelist as U+02BC, which is
# a letter.
_IN_WORD_APOSTROPHE = re.compile(r"(?<=\w)['’](?=\w)")
_APOSTROPHE_LETTER = "\u02bc"


def _cleaned(fn, texts: list[str], lang: str) -> list:
    """Run a tts_text function that cleans its input, with the language exceptions above."""
    if lang == "vi":
        return fn(texts)
    read = tts_text._READ_WRITTEN_FORMS
    tts_text._READ_WRITTEN_FORMS = lambda t: t
    try:
        return fn([_IN_WORD_APOSTROPHE.sub(_APOSTROPHE_LETTER, t) for t in texts])
    finally:
        tts_text._READ_WRITTEN_FORMS = read


def _apostrophes(text: str) -> str:
    return text.replace(_APOSTROPHE_LETTER, "'")


def clean_for_tts(text: str, lang: str) -> str:
    return _apostrophes(_cleaned(lambda ts: tts_text.clean_text(ts[0]), [text], lang))


def pack_paragraphs(paras: list[str], lang: str) -> list[str]:
    """Synthesis units: engine.pack_paragraphs_for_synthesis, which cleans each paragraph,
    joins one under MIN_SYNTH_CHARS to the next (a short last one to the previous) and ends
    the seam in "." so it is still voiced as a sentence break."""
    units = _cleaned(tts_text.pack_paragraphs_for_synthesis, paras, lang)
    return [_apostrophes(u["text"]) for u in units]


MAX_CHUNK_WORDS = 20
MIN_CHUNK_WORDS = 4


def sentences(text: str, lang: str) -> list[str]:
    """Generation chunks. Vietnamese goes through tts_text's splitter, exactly as the
    worker voices a chapter. That splitter packs short sentences up to 280 chars and
    rewrites '?' as ','; one long chunk in voice-design mode comes out as noise (2026-10-27:
    a 10.8 s chunk was garbage, each sentence alone was clean). Elsewhere: one sentence per
    chunk, a long sentence cut at commas into <= MAX_CHUNK_WORDS words, and — the worker's
    MIN_SYNTH_CHARS idea at sentence scale — a fragment under MIN_CHUNK_WORDS ("Wow.",
    "Okay.") joins the next sentence (the last one joins the previous) so the model never
    voices a one-word input, while the chunk stays within MAX_CHUNK_WORDS."""
    if lang == "vi":
        return tts_text.split_into_sentences(text)
    out = []
    for sent in re.split(r"(?<=[.!?])\s+", text.strip()):
        if not sent:
            continue
        if len(sent.split()) <= MAX_CHUNK_WORDS:
            out.append(sent)
            continue
        cur = ""
        for part in re.split(r"(?<=,)\s+", sent):
            if cur and len((cur + " " + part).split()) > MAX_CHUNK_WORDS:
                out.append(cur)
                cur = part
            else:
                cur = f"{cur} {part}".strip()
        if cur:
            out.append(cur)

    def fits(a: str, b: str) -> bool:
        return len(a.split()) + len(b.split()) <= MAX_CHUNK_WORDS

    i = 0
    while i < len(out) - 1:
        if len(out[i].split()) < MIN_CHUNK_WORDS and fits(out[i], out[i + 1]):
            out[i] = f"{out[i]} {out.pop(i + 1)}"
        else:
            i += 1
    if len(out) >= 2 and len(out[-1].split()) < MIN_CHUNK_WORDS and fits(out[-2], out[-1]):
        last = out.pop()
        out[-1] = f"{out[-1]} {last}"
    return out


def chunk_plan(spoken: str, lang: str) -> list[list[str]]:
    """Generation chunks grouped by paragraph, as a long-form TTS worker voices a chapter
    (worker._split_paragraphs → engine.synthesize_chapter): each line of the cue is a
    paragraph, cleaned and packed into synthesis units (pack_paragraphs), and each unit is
    cut into sentence chunks. Say() puts SENTENCE_GAP_MS between the chunks of one unit
    and PARAGRAPH_GAP_MS between units."""
    paras = tts_text.split_paragraphs(spoken)
    return [s for s in (sentences(u, lang) for u in pack_paragraphs(paras, lang)) if s]


# ---------- audio helpers ----------

def wav_info(path: Path):
    import numpy as np
    with wave.open(str(path)) as w:
        sr, ch, sw = w.getframerate(), w.getnchannels(), w.getsampwidth()
        x = np.frombuffer(w.readframes(w.getnframes()), dtype={2: np.int16, 4: np.int32}[sw]).astype(float)
    x = x.reshape(-1, ch).mean(1) / (2 ** (8 * sw - 1))
    hop = int(sr * 0.01)
    db = np.array([20 * np.log10(np.sqrt(np.mean(x[i:i + hop] ** 2)) + 1e-9) for i in range(0, max(1, len(x) - hop), hop)])
    act = np.where(db > SIL_DB)[0]
    dur = len(x) / sr
    if not len(act):
        return dur, (0.0, dur)
    return dur, (max(0.0, act[0] * 0.01 - 0.03), min(dur, (act[-1] + 1) * 0.01 + 0.05))


# ---------- word timing (ASR alignment) ----------

def asr_for(model: str | None, lang: str) -> str:
    """The recognizer that times the words: the one asked for, else tinyasr where it times single words."""
    return model or ("tinyasr" if lang in TINYASR_LANGS else "openai/whisper-small")


def ears_for(model: str, lang: str):
    return TinyEars(lang) if model == "tinyasr" else Ears(model)


class TinyEars:
    """tinyasr.mjs kept running for the whole take: one path in, one JSON line out."""

    def __init__(self, lang: str):
        self.p = subprocess.Popen(["node", str(HERE / "tinyasr.mjs"), "--language", lang, "--json"],
                                  stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, encoding="utf-8")

    def hear(self, wav: Path, lang: str) -> dict:
        try:
            self.p.stdin.write(f"{wav}\n")
            self.p.stdin.flush()
            line = self.p.stdout.readline()
        except BrokenPipeError:
            line = ""
        if not line:
            raise SystemExit(f"tinyasr stopped before it timed {wav.name} (its error is above). "
                             "Fix that, or time this take with Whisper: --opt asr-model=openai/whisper-small")
        r = json.loads(line)
        return {"heard": r["text"], "words": [{"w": normalize_vi(w["text"]) if lang == "vi" else w["text"],
                                               "s": w["start"], "e": w["end"]} for w in r["words"]]}


class Ears:
    def __init__(self, model: str):
        import os
        import warnings
        os.environ.setdefault("HF_HUB_OFFLINE", "1")
        warnings.filterwarnings("ignore")
        from transformers import pipeline
        from transformers.utils import logging as hf_logging
        hf_logging.set_verbosity_error()
        self.asr = pipeline("automatic-speech-recognition", model=model, device="cpu")

    def hear(self, wav: Path, lang: str) -> dict:
        # Raw samples, not a path: a path makes transformers import torchcodec, whose
        # wheel can lag the installed torch (dlopen "_aoti_torch_device_type_mps").
        import soundfile as sf
        a, sr = sf.read(str(wav), dtype="float32")
        if a.ndim > 1:
            a = a.mean(axis=1)
        r = self.asr({"raw": a, "sampling_rate": sr}, generate_kwargs={"language": LANG_NAMES.get(lang, lang), "task": "transcribe"},
                     return_timestamps="word")
        ws = []
        for c in r.get("chunks", []):
            s, e = c["timestamp"]
            if s is None:
                continue
            w = c["text"].strip()
            # Whisper writes "1300", "50%", "15:30": read them the way the script was voiced
            ws.append({"w": normalize_vi(w) if lang == "vi" else w, "s": float(s), "e": float(e if e is not None else s + 0.2)})
        return {"heard": r["text"].strip(), "words": ws}


def align(display: str, counts: list[int], spoken: str, heard: dict, speech: tuple[float, float]) -> list:
    """Display words with times: matched words take the ASR's, the rest are interpolated."""
    sp_raw = fold(spoken)
    sp, sp_map = _merge_letters(sp_raw)
    h_raw, h_times_raw = [], []
    for w in heard["words"]:
        for t in fold(w["w"]):
            h_raw.append(t)
            h_times_raw.append((w["s"], w["e"]))
    htoks, h_map = _merge_letters(h_raw)
    htimes = [None] * len(htoks)
    for i, j in enumerate(h_map):
        a, b = h_times_raw[i]
        htimes[j] = (a, b) if htimes[j] is None else (htimes[j][0], b)
    times: list = [None] * len(sp)
    for op, i1, i2, j1, j2 in difflib.SequenceMatcher(None, sp, htoks, autojunk=False).get_opcodes():
        if op == "equal":
            for k in range(i2 - i1):
                times[i1 + k] = htimes[j1 + k]
        elif op == "replace" and (i2 - i1) == (j2 - j1):  # misheard tones/spellings: same length, keep times
            for k in range(i2 - i1):
                times[i1 + k] = htimes[j1 + k]
        elif op == "replace" and _same_letters(sp[i1:i2], htoks[j1:j2]):
            # Spacing only: "two go dot app" heard as "twogo.app". Spread the heard span.
            a, b = htimes[j1][0], htimes[j2 - 1][1]
            step = (b - a) / (i2 - i1)
            for k in range(i2 - i1):
                times[i1 + k] = (a + step * k, a + step * (k + 1))
    heard_tok = [t is not None for t in times]
    # Interpolate unmatched tokens between known neighbours (or the speech span).
    known = [(i, t) for i, t in enumerate(times) if t]
    n = len(sp)
    for i in range(n):
        if times[i]:
            continue
        prev = max((k for k in known if k[0] < i), default=None, key=lambda k: k[0])
        nxt = min((k for k in known if k[0] > i), default=None, key=lambda k: k[0])
        a_i, a_t = (prev[0], prev[1][1]) if prev else (-1, speech[0])
        b_i, b_t = (nxt[0], nxt[1][0]) if nxt else (n, speech[1])
        step = (b_t - a_t) / max(1, b_i - a_i)
        times[i] = (a_t + step * (i - a_i - 1) + 0.0, a_t + step * (i - a_i))
    times = [times[j] for j in sp_map]  # back to one entry per spoken token
    heard_tok = [heard_tok[j] for j in sp_map]
    # Display words take the span of their spoken tokens.
    out, k = [], 0
    for w, c in zip(words(display), counts):
        span = times[k:k + c] or [(speech[1], speech[1])]
        out.append({"w": w, "s": round(span[0][0], 3), "e": round(max(span[-1][1], span[0][0] + 0.05), 3)})
        if c and not any(heard_tok[k:k + c]):
            out[-1]["unheard"] = True  # the ASR did not hear it: interpolated, maybe never said
        k += c
    # Monotonic, inside the speech span.
    last = speech[0]
    for w in out:
        w["s"] = max(w["s"], last)
        w["e"] = max(w["e"], w["s"] + 0.05)
        last = w["s"]
    return out


# ---------- synthesis ----------

class Voice:
    def __init__(self):
        import torch
        from omnivoice import OmniVoice
        self.torch = torch
        device = "mps" if torch.backends.mps.is_available() else "cpu"
        t0 = time.time()
        self.model = OmniVoice.from_pretrained("k2-fsa/OmniVoice", device_map=device,
                                               dtype=torch.float16 if device != "cpu" else torch.float32,
                                               attn_implementation="eager")
        print(f"OmniVoice loaded on {device} in {time.time() - t0:.0f}s", flush=True)
        self.prompt = None

    def clone(self, wav: Path, text: str):
        self.prompt = self.model.create_voice_clone_prompt(ref_audio=str(wav), ref_text=text, preprocess_prompt=True)

    def use(self, wav: Path | None, text: str | None):
        """Switch the clone prompt; prompts are kept, so lines alternating two voices build each once."""
        cache = self.__dict__.setdefault("_prompts", {})
        if wav is None:
            self.prompt = cache.get(None)
            return
        key = str(wav)
        if key not in cache:
            self.clone(wav, text)
            cache[key] = self.prompt
        self.prompt = cache[key]

    def say(self, plan: list[list[str]], lang: str, speed: float, seed: int, instruct: str | None = None):
        """Voice a chunk_plan: chunks of a paragraph SENTENCE_GAP_MS apart, paragraphs PARAGRAPH_GAP_MS."""
        from tts_text import PARAGRAPH_GAP_MS, SAMPLE_RATE, SENTENCE_GAP_MS
        torch = self.torch
        torch.manual_seed(seed)
        parts = []
        gaps = {ms: torch.zeros(int(SAMPLE_RATE * ms / 1000)) for ms in (SENTENCE_GAP_MS, PARAGRAPH_GAP_MS)}
        for unit in plan:
            for i, chunk in enumerate(unit):
                kw = dict(text=chunk, language=lang, speed=speed, **SETTINGS)
                if self.prompt is not None:
                    kw["voice_clone_prompt"] = self.prompt
                elif instruct:
                    kw["instruct"] = instruct
                audio = torch.cat([torch.as_tensor(a) for a in self.model.generate(**kw)], dim=-1)  # omnivoice >= 0.2 returns numpy
                if audio.dim() == 2:
                    audio = audio.squeeze(0)
                if parts:
                    parts.append(gaps[SENTENCE_GAP_MS if i else PARAGRAPH_GAP_MS])
                parts.append(audio.float().cpu())
        return torch.cat(parts), SAMPLE_RATE

    def save(self, path: Path, audio, sr: int):
        # 16-bit PCM via stdlib: newer torchaudio writes float WAV, which `wave` cannot read back
        import wave
        pcm = (audio.clamp(-1, 1) * 32767).round().to(self.torch.int16).numpy().tobytes()
        with wave.open(str(path), "wb") as w:
            w.setnchannels(1)
            w.setsampwidth(2)
            w.setframerate(sr)
            w.writeframes(pcm)


def voice_cue(v: Voice, ears: Ears | TinyEars, cue: dict, lang: str, speed: float, say: dict, out: Path,
              instruct: str | None = None) -> dict:
    spoken, counts = spoken_text(cue["text"], lang, say)
    plan = chunk_plan(spoken, lang)
    if not plan:
        raise SystemExit(f"{cue['id']}: nothing left to say after cleaning")
    tts_text = "\n".join(" ".join(unit) for unit in plan)
    # the same line gives the same audio; a redo (`mvf voice --redo`) salts the seed with its take
    seed = int(hashlib.sha1(f"{cue['id']}{cue.get('salt', '')}".encode()).hexdigest()[:6], 16)
    audio, sr = v.say(plan, lang, speed, seed=seed, instruct=instruct)
    wav = out / f"{cue['id']}.wav"
    v.save(wav, audio, sr)
    dur, speech = wav_info(wav)
    ws = align(cue["text"], counts, spoken, ears.hear(wav, lang), speech)
    print(f"  {cue['id']}: {dur:.2f}s", flush=True)
    return {"id": cue["id"], "text": cue["text"], "spoken": tts_text, "path": wav.name, "sha256": sha(wav),
            "duration_s": round(dur, 3), "speech": [round(speech[0], 3), round(speech[1], 3)], "words": ws}


def run_take(job: dict, out: Path, asr_model: str | None) -> None:
    lang, voice, say = job["language"], job["voice"], say_map(job.get("say"))
    asr_model = asr_for(asr_model, lang)
    speed = float(voice.get("speed", 1.0))
    if voice["mode"] != "clone" and not voice.get("instruct"):
        # no clone prompt and no instruct: OmniVoice draws a new speaker for every cue (each has its own seed)
        raise SystemExit(f"OmniVoice has no stock voices: voice.mode {voice['mode']!r}"
                         + (f" ({voice['name']!r})" if voice.get("name") else "")
                         + " would give every line a different speaker. Set voice.mode clone with voice.ref "
                         "(<name>.wav + .txt in the campaign's voices/ or ~/.babysit/marketing-video/voices/), or fix one first "
                         "with `mvf voice-design`")
    if out.exists() and any(out.iterdir()):
        raise SystemExit(f"{out} is not empty: voice into a new take dir")
    out.mkdir(parents=True, exist_ok=True)
    ref = None
    if voice["mode"] == "clone":
        ref = Path(voice["ref_wav"])
        ref_text = Path(voice["ref_txt"]).read_text(encoding="utf-8").strip()
    v = Voice()
    if ref:
        v.clone(ref, ref_text)
    v.__dict__.setdefault("_prompts", {})[None] = v.prompt
    ears = ears_for(asr_model, lang)
    cues = []
    for c in job["cues"]:
        # a cue with its own reference (a second voice) speaks as a clone of it; the rest keep the script voice
        own = c.get("ref_wav")
        v.use(Path(own) if own else None, Path(c["ref_txt"]).read_text(encoding="utf-8").strip() if own else None)
        rec = voice_cue(v, ears, c, lang, speed, say, out, instruct=None if own else voice.get("instruct"))
        if c.get("voice"):
            rec["voice"] = c["voice"]
            rec["voice_reference"] = {"wav_sha256": sha(Path(own))}
        cues.append(rec)
    manifest = {"engine": "local-omnivoice", "language": lang, "voice": voice, "settings": {**SETTINGS, "speed": speed},
                "asr_model": asr_model, "voice_reference": {"wav_sha256": sha(ref), "transcript": ref_text} if ref else None,
                "cues": cues, "qa": "PENDING LISTEN"}
    (out / "manifest.json").write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"VOICED {len(cues)} cues → {out}; listen to every line")


def run_rehear(job: dict, take: Path, asr_model: str | None) -> None:
    """Re-time the words of an existing take (recorded lines, an alignment fix): same audio."""
    mp = take / "manifest.json"
    manifest = json.loads(mp.read_text(encoding="utf-8"))
    lang, say = manifest["language"], say_map(job.get("say"))
    asr_model = asr_for(asr_model, lang)
    ears = ears_for(asr_model, lang)
    for c in manifest["cues"]:
        spoken, counts = spoken_text(c["text"], lang, say)
        wav = take / c["path"]
        _, speech = wav_info(wav)
        c["words"] = align(c["text"], counts, spoken, ears.hear(wav, lang), speech)
        print(f"  {c['id']}: timed", flush=True)
    manifest["asr_model"] = asr_model
    mp.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"RETIMED {len(manifest['cues'])} cues in {take}")


def run_design(job: dict, out: Path) -> None:
    """Candidates for a designed voice; the picked one becomes a clone reference."""
    out.mkdir(parents=True, exist_ok=True)
    v = Voice()
    lang, text = job["language"], job["sample"]
    # the sample is read like a cue: "1.300", "15:30" said as words
    spoken, _ = spoken_text(text, lang, say_map(job.get("say")))
    plan = chunk_plan(spoken, lang)
    rows = []
    for k in range(job.get("n", 3)):
        name = f"{job['name']}.cand{k + 1}"
        audio, sr = v.say(plan, lang, 1.0, seed=1000 + k, instruct=job["instruct"])
        wav = out / f"{name}.wav"
        v.save(wav, audio, sr)
        (out / f"{name}.txt").write_text(text + "\n", encoding="utf-8")
        dur, _ = wav_info(wav)
        rows.append({"name": name, "duration_s": round(dur, 2)})
        print(f"  {name}: {dur:.1f}s", flush=True)
    (out / f"{job['name']}.candidates.json").write_text(json.dumps({"instruct": job["instruct"], "language": lang,
                                                                    "sample": text, "candidates": rows}, ensure_ascii=False, indent=2) + "\n")
    print(f"DESIGNED {len(rows)} candidates → {out}")


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("mode", choices=["take", "design", "rehear"])
    ap.add_argument("--job", type=Path, required=True)
    ap.add_argument("--out", type=Path, required=True)
    ap.add_argument("--asr-model", help="tinyasr or a Whisper model; default: asr_for()")
    a = ap.parse_args()
    job = json.loads(a.job.read_text(encoding="utf-8"))
    if a.mode == "take":
        run_take(job, a.out.resolve(), a.asr_model)
    elif a.mode == "rehear":
        run_rehear(job, a.out.resolve(), a.asr_model)
    else:
        run_design(job, a.out.resolve())


if __name__ == "__main__":
    main()
