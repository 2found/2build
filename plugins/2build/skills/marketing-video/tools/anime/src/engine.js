// engine.js: runs a film. A film is {W, H, fps, shots: {id: {dur, twos?, build(ctx) -> {scene, camera, chars, update(t, dt), grade(t)}}}}.
import { THREE, V } from "./lib.js";
import { Post } from "./post.js";
import { WIND } from "./cloth.js";
import { Shadows } from "./cel.js";
export function runFilm(film) {
  const W = film.W || 1080,
    H = film.H || 1920,
    fps = film.fps || 24,
    cv = document.createElement("canvas");
  document.body.style.margin = 0;
  document.body.appendChild(cv);
  const R = new THREE.WebGLRenderer({ canvas: cv, antialias: false, preserveDrawingBuffer: true, powerPreference: "high-performance" });
  R.setPixelRatio(1);
  R.setSize(W, H);
  R.outputColorSpace = THREE.LinearSRGBColorSpace;
  R.autoClear = true;
  const post = new Post(R, W, H);
  let cur = null;
  const api = (window.MVA = {
    W,
    H,
    fps,
    shots: Object.fromEntries(Object.entries(film.shots).map(([k, s]) => [k, s.dur])),
    async load(id, t0 = 0) {
      Object.assign(WIND, { k: 1.2, gust: 0.5, wave: 0.8 }).dir.set(1, 0, 0); // one shot's gale does not blow in the next
      const S = film.shots[id],
        b = await S.build({ THREE, V, W, H, R });
      cur = { S, b, i: Math.round(t0 * fps) - 1, body: -1, sh: new Shadows(R, b.scene, b.chars || [], b.shadow) };
      for (const c of b.chars || []) {
        b.scene.add(c.root);
        b.scene.add(c.world);
        c.warm(t0, S.warm ?? 1.6);
      }
      return Math.round(S.dur * fps);
    },
    frame(i, keep = true) {
      // frames run in order: the cloth remembers the frame before
      const { S, b } = cur,
        every = S.twos === false ? 1 : 2;
      while (cur.i < i) {
        cur.i++;
        const t = cur.i / fps;
        if (cur.i % every === 0 || cur.body < 0) {
          for (const c of b.chars || []) c.step(t, every / fps);
          cur.body = cur.i;
        }
        b.update?.(t, 1 / fps);
      }
      const t = i / fps;
      b.camera.updateMatrixWorld(true);
      cur.sh.fit(b.camera);
      if (b.before) b.before(R, t);
      post.render(b.scene, b.camera, b.grade ? b.grade(t) : {}, t);
    },
    async send(url) {
      const g = R.getContext(),
        px = new Uint8Array(W * H * 4);
      g.bindFramebuffer(g.FRAMEBUFFER, null);
      g.readPixels(0, 0, W, H, g.RGBA, g.UNSIGNED_BYTE, px);
      await fetch(url, { method: "POST", body: px });
    },
  });
  window.ready = 1;
  return api;
}
// camera from tracks: {from: [x, y, z], at: [x, y, z], fov, roll}; each a value or a function of t
export function camera(o, W = 1080, H = 1920) {
  const c = new THREE.PerspectiveCamera(30, W / H, o.near || 0.05, o.far || 400),
    f = (v, t) => (typeof v === "function" ? v(t) : v);
  c.go = (t) => {
    const p = f(o.from, t),
      a = f(o.at, t),
      sh = o.shake ? f(o.shake, t) : 0;
    c.position.set(...p);
    c.up.set(0, 1, 0);
    c.lookAt(...a);
    c.rotateZ((f(o.roll || 0, t) * Math.PI) / 180);
    if (sh) {
      c.position.x += Math.sin(t * 91.7) * sh;
      c.position.y += Math.sin(t * 77.3 + 1) * sh;
    }
    const v = f(o.fov || 30, t);
    if (c.fov !== v) {
      c.fov = v;
    }
    c.updateProjectionMatrix();
    c.updateMatrixWorld(true);
  };
  c.go(0);
  return c;
}
