#!/usr/bin/env node
// render.mjs: draws a film's shots in headless Chrome on the GPU and pipes the frames to ffmpeg.
//   node render.mjs still <film.js> <out.jpg> <shot@t> [<shot@t> ...]   one contact sheet (a shot's times share one run)
//   node render.mjs clip  <film.js> <outdir> [<shot> ...] [--jobs 3]    <outdir>/<shot>.mp4, lossless enough to cut from
// Dependencies are installed once into $MVF_ANIME_HOME (default ~/.cache/mvf/anime). Assets the film loads as /assets/... come from
// --assets <dir> (default: the film's folder); base figures as /models/<name>.vrm (models.json).
import { spawn, spawnSync } from "node:child_process";
import fs from "node:fs";
import http from "node:http";
import crypto from "node:crypto";
import os from "node:os";
import path from "node:path";
import { createRequire } from "node:module";
import { fileURLToPath } from "node:url";
const here = path.dirname(fileURLToPath(import.meta.url)),
  home = process.env.MVF_ANIME_HOME || path.join(os.homedir(), ".cache/mvf/anime");
const A = process.argv.slice(2),
  opt = (k, d) => {
    const i = A.indexOf("--" + k);
    if (i < 0) return d;
    const v = A[i + 1];
    A.splice(i, 2);
    return v;
  };
const jobs = +opt("jobs", 3),
  assets = opt("assets", ""),
  scale = +opt("scale", 0.35),
  cols = +opt("cols", 6);
const [cmd, film, out, ...rest] = A;
if (!["still", "clip"].includes(cmd) || !film || !out) {
  console.error("usage: render.mjs still <film.js> <out.jpg> <shot@t>... | clip <film.js> <outdir> [shot...]");
  process.exit(2);
}
const pkg = fs.readFileSync(path.join(here, "package.json"), "utf8"),
  mark = path.join(home, "package.json");
if (!fs.existsSync(path.join(home, "node_modules")) || fs.readFileSync(mark, "utf8") !== pkg) {
  fs.mkdirSync(home, { recursive: true });
  fs.writeFileSync(mark, pkg);
  const r = spawnSync("npm", ["install", "--no-audit", "--no-fund"], { cwd: home, stdio: "inherit" });
  if (r.status) {
    fs.rmSync(mark);
    process.exit(1);
  }
}
const need = createRequire(mark),
  esbuild = need("esbuild"),
  { chromium } = need("playwright-core");
const js = (
  await esbuild.build({
    entryPoints: [path.resolve(film)],
    bundle: true,
    format: "iife",
    write: false,
    nodePaths: [path.join(home, "node_modules")],
    alias: { "@anime": path.join(here, "src/index.js") },
    logLevel: "error",
  })
).outputFiles[0].text;
const root = path.resolve(assets || path.dirname(film)),
  sinks = new Map();
// /models/<name>.vrm: a base figure from models.json, downloaded once and kept only when its hash matches
const MODELS = JSON.parse(fs.readFileSync(path.join(here, "models.json"), "utf8")).models,
  busy = {};
const model = (n) =>
  (busy[n] ||= (async () => {
    const f = path.join(home, "models", n + ".vrm");
    if (fs.existsSync(f)) return f;
    const m = MODELS[n],
      b = Buffer.from(await (await fetch(m.url)).arrayBuffer());
    if (crypto.createHash("sha256").update(b).digest("hex") !== m.sha256)
      throw new Error(`${n}.vrm: the download does not match models.json`);
    fs.mkdirSync(path.dirname(f), { recursive: true });
    fs.writeFileSync(f + ".part", b);
    fs.renameSync(f + ".part", f);
    console.log(`${n}.vrm saved in ${path.dirname(f)}`);
    return f;
  })());
const srv = http
  .createServer((q, r) => {
    const u = decodeURIComponent(q.url.split("?")[0]);
    if (q.method === "POST") {
      const b = [];
      q.on("data", (d) => b.push(d));
      q.on("end", async () => {
        await sinks.get(u)(Buffer.concat(b));
        r.end();
      });
      return;
    }
    if (u === "/") return (r.writeHead(200, { "content-type": "text/html" }), r.end("<!doctype html><body><script src=/film.js></script>"));
    if (u === "/film.js") return (r.writeHead(200, { "content-type": "text/javascript" }), r.end(js));
    const mm = /^\/models\/(\w+)\.vrm$/.exec(u);
    if (mm && MODELS[mm[1]])
      return model(mm[1]).then(
        (f) => {
          r.writeHead(200);
          fs.createReadStream(f).pipe(r);
        },
        (e) => {
          console.log(e.message);
          r.writeHead(502);
          r.end();
        },
      );
    const f = path.join(root, u.replace(/^\/assets\//, ""));
    if (!f.startsWith(root + path.sep) || !fs.existsSync(f) || !fs.statSync(f).isFile()) return (r.writeHead(404), r.end());
    r.writeHead(200);
    fs.createReadStream(f).pipe(r);
  })
  .listen(0, "127.0.0.1");
await new Promise((k) => srv.on("listening", k));
const url = `http://127.0.0.1:${srv.address().port}`;
function chrome() {
  if (process.env.MVF_CHROME) return process.env.MVF_CHROME;
  for (const d of [
    path.join(os.homedir(), "Library/Caches/ms-playwright"),
    path.join(os.homedir(), ".cache/ms-playwright"),
    path.join(os.homedir(), ".cache/hyperframes/chrome"),
  ]) {
    if (!fs.existsSync(d)) continue;
    const f = fs
      .readdirSync(d, { recursive: true })
      .map(String)
      .filter((x) => /(^|\/)(chrome-)?headless[-_]shell$/.test(x) && fs.statSync(path.join(d, x)).isFile())
      .sort()
      .pop();
    if (f) return path.join(d, f);
  }
  console.error("no headless Chrome: run `npx playwright install chromium-headless-shell` or set MVF_CHROME");
  process.exit(1);
}
const browser = await chromium.launch({
  executablePath: chrome(),
  args: ["--use-angle=" + (process.platform === "darwin" ? "metal" : "gl"), "--enable-gpu", "--ignore-gpu-blocklist"],
});
async function page() {
  const p = await browser.newPage({ viewport: { width: 400, height: 400 } });
  p.on("console", (m) => {
    if (/error|warn/.test(m.type()) && !/GPU stall|willReadFrequently|404/.test(m.text())) console.log(m.text().slice(0, 400));
  });
  p.on("pageerror", (e) => console.log("PAGE", e.stack.slice(0, 600)));
  await p.goto(url);
  await p.waitForFunction("window.ready", null, { timeout: 30000 });
  return p;
}
const ff = (args) => spawn("ffmpeg", ["-v", "error", "-y", ...args], { stdio: ["pipe", "inherit", "inherit"] });
const p0 = await page(),
  info = await p0.evaluate(() => ({ W: MVA.W, H: MVA.H, fps: MVA.fps, shots: MVA.shots })),
  raw = ["-f", "rawvideo", "-pix_fmt", "rgba", "-s", `${info.W}x${info.H}`];
let bad = 0;
if (cmd === "still") {
  const by = new Map();
  rest.forEach((s, i) => {
    const [id, t] = s.split("@");
    by.has(id) || by.set(id, []);
    by.get(id).push([+t || 0, i]);
  });
  const N = rest.length,
    buf = [],
    work = [...by];
  await Promise.all(
    Array.from({ length: Math.min(jobs, work.length) }, async () => {
      const p = await page();
      while (work.length) {
        const [id, L] = work.shift();
        try {
          L.sort((a, b) => a[0] - b[0]);
          await p.evaluate((i) => MVA.load(i), id);
          for (const [t, i] of L) {
            sinks.set("/s" + i, (b) => (buf[i] = b));
            await p.evaluate(
              ([f, u]) => {
                MVA.frame(f);
                return MVA.send(u);
              },
              [Math.round(t * info.fps), "/s" + i],
            );
          }
        } catch (e) {
          bad++;
          console.log(id, e.message.slice(0, 500));
        }
      }
    }),
  );
  const w = 2 * Math.round((info.W * scale) / 2),
    c = Math.min(cols, N),
    rws = Math.ceil(N / c),
    f = ff([...raw, "-r", "1", "-i", "-", "-vf", `vflip,scale=${w}:-2:flags=area,tile=${c}x${rws}`, "-frames:v", "1", "-q:v", "2", out]);
  for (let i = 0; i < N; i++) f.stdin.write(buf[i] || Buffer.alloc(info.W * info.H * 4));
  f.stdin.end();
  await new Promise((k) => f.on("close", k));
} else {
  fs.mkdirSync(out, { recursive: true });
  const work = rest.length ? rest : Object.keys(info.shots);
  await Promise.all(
    Array.from({ length: Math.min(jobs, work.length) }, async () => {
      let p = await page();
      while (work.length) {
        const id = work.shift(),
          t0 = Date.now();
        const f = ff([
          ...raw,
          "-r",
          String(info.fps),
          "-i",
          "-",
          "-vf",
          "vflip",
          "-c:v",
          "libx264",
          "-preset",
          "fast",
          "-crf",
          "12",
          "-pix_fmt",
          "yuv420p",
          "-colorspace",
          "bt709",
          "-color_primaries",
          "bt709",
          "-color_trc",
          "bt709",
          path.join(out, id + ".mp4"),
        ]);
        sinks.set("/" + id, (b) => new Promise((k) => (f.stdin.write(b) ? k() : f.stdin.once("drain", k))));
        try {
          const n = await p.evaluate((i) => MVA.load(i), id);
          for (let i = 0; i < n; i++)
            await p.evaluate(
              ([i, u]) => {
                MVA.frame(i);
                return MVA.send(u);
              },
              [i, "/" + id],
            );
          console.log(`${id} ${n} frames ${((Date.now() - t0) / 1000).toFixed(1)}s`);
        } catch (e) {
          bad++;
          console.log(id, e.message.slice(0, 500));
        }
        f.stdin.end();
        await new Promise((k) => f.on("close", k));
        await p.close();
        if (work.length) p = await page();
      }
    }),
  );
}
await browser.close();
srv.close();
process.exit(bad ? 1 : 0);
