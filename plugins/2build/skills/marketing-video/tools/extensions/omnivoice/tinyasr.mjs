#!/usr/bin/env node
// Speech to text on this machine with tinyasr (github.com/dkaraush/tinyasr, Apache-2.0): its WebAssembly build
// run by Node 22+, audio decoded by ffmpeg. The first use of a language downloads its model (30-40 MB, checked
// against the hashes below) to ~/.cache/tinyasr/.
//
//   tinyasr.mjs --language vi <audio or video>...          the text, one line per file
//   tinyasr.mjs --language vi --json <audio or video>...   one line per file: {"text", "words": [{"text","start","end"}]}
//   tinyasr.mjs --language vi --json                       the same, file paths read from stdin one per line
//
// Only languages whose words come back timed one by one are listed. Japanese comes back as whole
// sentences and Korean as syllables.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readFileSync, realpathSync, renameSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { fileURLToPath } from "node:url";
import { parseArgs } from "node:util";
import { gunzipSync } from "node:zlib";

const COMMIT = "c2e03f26442ab2e4b9e14c3919a85eede2f86d84";
const WASM = ["web/tinyasr-relaxed.wasm", "02f5b68c069a71596817992adfdfeb1657e979b39fdb9463c48ecbef7acf1e1d"];
const VAD = ["models/silero_vad.onnx.gz", "4f4fd094f7d05a852d037c5c190c91fd2c0b87047f4f788da63ad7322e7fbc13"];
const ROMANCE = ["models/en-es-it-pt.tzf.gz", "7f2dcfcf16abd076769291aff538afa48ae08697c1ec69b90c7b9896f28b2e20"];
const FR_DE = ["models/fr-de.tzf.gz", "bad824503ae2250abab9004e36e863746e540209e01200a2294314e185a6b226"];
export const MODELS = {
  vi: ["models/vi.tzf.gz", "3181dd5e2382c447fb09e204b90dd43f5cf93d44dab32ee20bb2b162cee139bb"],
  en: ROMANCE, es: ROMANCE, it: ROMANCE, pt: ROMANCE, fr: FR_DE, de: FR_DE,
  id: ["models/id-ms.tzf.gz", "6182c427226c7ac59e92690fb86cde8414eba8ecb41af1d048bfb19d0e552756"],
};
const RATE = 16000, FRAME = RATE / 100, PUSH = RATE * 30;

async function asset([path, sha256]) {
  const dir = join(process.env.XDG_CACHE_HOME || join(homedir(), ".cache"), "tinyasr", COMMIT.slice(0, 12));
  const file = join(dir, path.split("/").pop());
  if (!existsSync(file)) {
    const r = await fetch(`https://raw.githubusercontent.com/dkaraush/tinyasr/${COMMIT}/${path}`);
    if (!r.ok) throw new Error(`tinyasr: ${path}: HTTP ${r.status}`);
    const body = Buffer.from(await r.arrayBuffer());
    const got = createHash("sha256").update(body).digest("hex");
    if (got !== sha256) throw new Error(`tinyasr: ${path}: sha256 ${got}, expected ${sha256}`);
    mkdirSync(dir, { recursive: true });
    writeFileSync(`${file}.${process.pid}`, body);
    renameSync(`${file}.${process.pid}`, file);
  }
  const b = readFileSync(file);
  return path.endsWith(".gz") ? gunzipSync(b) : b;
}

/** Per 10 ms of audio: is there sound (above -40 dB, as wav_info in tts_omnivoice.py)? */
function sound(pcm) {
  const on = [];
  for (let i = 0; i < pcm.length; i += FRAME) {
    const f = pcm.subarray(i, i + FRAME);
    on.push(Math.sqrt(f.reduce((s, v) => s + v * v, 0) / f.length) > 0.01);
  }
  return on;
}

/** tinyasr ends a word where it was sure of it, often 40 ms after it began. Hold each word until the sound stops
 * for 80 ms or the next word begins: captions break a line at the gaps between words. */
export function hold(words, on) {
  return words.map((w, i) => {
    const stop = i + 1 < words.length ? Math.round(words[i + 1].start * 100) : on.length;
    let end = Math.round(w.end * 100);
    for (let k = end; k < stop && k - end < 8; k++) if (on[k]) end = k + 1;
    if (stop - end < 8) end = Math.max(end, stop);
    return { ...w, end: Math.max(w.end, end / 100) };
  });
}

/** The recognizer of one language: a function from a file path to { text, words }. Each call blocks. */
export async function load(lang) {
  const [wasm, vad, model] = await Promise.all([WASM, VAD, MODELS[lang]].map(asset));
  const { instance } = await WebAssembly.instantiate(wasm, { env: { now: () => performance.now() / 1000 } });
  const x = instance.exports;
  const mem = () => new Uint8Array(x.memory.buffer); // the buffer is replaced when the memory grows
  const put = (b) => {
    const p = x.tinyasr_alloc(b.byteLength);
    mem().set(new Uint8Array(b.buffer, b.byteOffset, b.byteLength), p);
    return p;
  };
  const str = (p) => new TextDecoder().decode(mem().subarray(p, mem().indexOf(0, p)));
  const err = x.tinyasr_alloc(512), code = put(Buffer.from(`${lang}\0`)), a = put(model), b = put(vad);
  const m = x.tinyasr_load(a, model.byteLength, b, vad.byteLength, err, 512);
  if (!m) throw new Error(`tinyasr: ${str(err)}`);
  x.tinyasr_dealloc(a, model.byteLength);
  x.tinyasr_dealloc(b, vad.byteLength);

  return (file) => {
    const raw = execFileSync("ffmpeg", ["-v", "error", "-nostdin", "-i", file, "-vn", "-ac", "1", "-ar", String(RATE), "-f", "f32le", "-"],
      { maxBuffer: 2 ** 31 - 1, stdio: ["ignore", "pipe", "inherit"] });
    const pcm = new Float32Array(new Uint8Array(raw).buffer);
    const f = x.tinyasr_file_new(m, code, 0, err, 512);
    if (!f) throw new Error(`tinyasr: ${str(err)}`);
    const words = [];
    const drain = () => { for (let r; (r = x.tinyasr_file_next(f)); ) words.push(...JSON.parse(str(r))); };
    for (let i = 0; i < pcm.length; i += PUSH) {
      const part = pcm.subarray(i, i + PUSH), p = put(part);
      x.tinyasr_file_push(f, p, part.length);
      x.tinyasr_dealloc(p, part.byteLength);
      drain();
    }
    x.tinyasr_file_finish(f);
    drain();
    x.tinyasr_file_free(f);
    return { text: words.map((w) => w.text).join(" "), words: hold(words, sound(pcm)) };
  };
}

async function main() {
  const { values: o, positionals: files } = parseArgs({ allowPositionals: true, options: { language: { type: "string" }, json: { type: "boolean" } } });
  if (!MODELS[o.language]) throw new Error(`tinyasr: --language is one of ${Object.keys(MODELS).join(" ")}`);
  if (!files.length && !o.json) throw new Error("tinyasr: name an audio or video file");
  const hear = await load(o.language);
  for await (const f of files.length ? files : createInterface({ input: process.stdin })) {
    const r = hear(f);
    process.stdout.write(`${o.json ? JSON.stringify(r) : r.text}\n`);
  }
}

if (process.argv[1] && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main().catch((e) => { console.error(e.message); process.exit(1); });
}
