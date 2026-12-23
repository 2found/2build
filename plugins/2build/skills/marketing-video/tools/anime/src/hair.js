// hair.js: locks added to a VRM head: a high tail with its tie and pin, loose back hair, a beard. Each returns [{locks, color, shade}] for spec.locks.
import { THREE, V, hash, lerp } from "./lib.js";
import { toon, inked } from "./toon.js";
export const tail = (o) => (r) => {
  const h = r.head,
    up = o.up ?? 0.225,
    back = o.back ?? 0.07,
    top = V(0, h.y + up, h.z + back),
    L = [];
  for (let i = 0; i < (o.n || 13); i++) {
    const a = (i / (o.n || 13)) * Math.PI * 2 * 1.618,
      q = Math.sqrt((i + 0.5) / (o.n || 13));
    L.push({
      at: top.clone().add(V(Math.sin(a) * 0.014 * q, 0.012, Math.cos(a) * 0.014 * q)),
      dir: V(Math.sin(a) * 0.42 * q, 0.7, 0.75 + Math.cos(a) * 0.3 * q),
      bend: V(0, o.bend ?? -3.4, 0.35),
      side: V(1, 0, 0),
      len: (o.len || 0.5) * (0.72 + 0.36 * hash(i + 3)),
      w: (o.w || 0.02) * (0.7 + 0.6 * hash(i + 9)),
      th: 0.011,
      n: 13,
      stiff: o.stiff ?? 0.03,
    });
  }
  return [{ locks: L, color: o.color, shade: o.shade, rim: o.rim, clump: o.clump ?? 0.042 }];
};
// the hairline: its height in degrees round the head, 0 at the face
const hairline = (a, line) => {
  const f = Math.cos(a);
  return f > 0 ? lerp(8, line, Math.pow(f, 0.8)) : lerp(8, -28, -f);
};
// cap: the combed hair close to the skull, as one smooth form with a clean edge; the locks lie on it
function cap(C, line, off = 0.0045) {
  const n = 72,
    m = 14,
    pos = [],
    uv = [],
    ix = [];
  for (let i = 0; i <= n; i++) {
    const a = (i / n) * Math.PI * 2,
      e0 = hairline(a, line) - 3 + 2.2 * Math.cos(a * 2) * Math.max(0, Math.cos(a));
    for (let j = 0; j <= m; j++) {
      const e = (lerp(e0, 90, Math.pow(j / m, 1.15)) * Math.PI) / 180,
        d = V(Math.sin(a) * Math.cos(e), Math.sin(e), -Math.cos(a) * Math.cos(e)),
        p = C.headC
          .clone()
          .sub(C.rest.head)
          .addScaledVector(d, C.skull(d, 0.993) + off * Math.min(1, 0.2 + j * 0.3));
      pos.push(p.x, p.y, p.z);
      uv.push(i / n, j / m);
      if (i < n && j < m) {
        const q = i * (m + 1) + j;
        ix.push(q, q + 1, q + m + 1, q + 1, q + m + 2, q + m + 1);
      }
    }
  }
  const g = new THREE.BufferGeometry();
  g.setAttribute("position", new THREE.Float32BufferAttribute(pos, 3));
  g.setAttribute("uv", new THREE.Float32BufferAttribute(uv, 2));
  g.setIndex(ix);
  g.computeVertexNormals();
  return g;
}
// updo: every lock combed from the hairline over the skull to the knot, so a boy's fringe model can play an elder
export const updo = (o) => (r, C) => {
  C.skull(V(0, 1, 0));
  const L = [],
    K = V(0, o.ky ?? 1.05, o.kz ?? 0.32).normalize(),
    n = o.n || 44;
  for (let i = 0; i < n; i++) {
    const a = (i / n) * Math.PI * 2,
      e = ((hairline(a, o.line ?? 40) + 3 * hash(i + 2)) * Math.PI) / 180,
      S = V(Math.sin(a) * Math.cos(e), Math.sin(e), -Math.cos(a) * Math.cos(e)),
      path = [];
    for (let j = 0; j < 11; j++) {
      const k = j / 10,
        d = S.clone().lerp(K, k).normalize();
      path.push(
        C.headC.clone().addScaledVector(d, C.skull(d, 0.988) + 0.002 + 0.011 * Math.sin(Math.min(1, k * 3) * Math.PI * 0.5) + 0.004 * hash(i)),
      );
    }
    const T = path[2].clone().sub(path[0]),
      N = S.clone();
    L.push({
      at: path[0],
      dir: T,
      side: V().crossVectors(T, N).normalize(),
      len: 0.2,
      path,
      w: (o.w || 0.017) * (0.85 + 0.4 * hash(i + 5)),
      th: 0.006,
      prof: (k) => Math.min(1, 0.1 + k * 4) * (1 - 0.72 * k),
    });
  }
  return [{ cap: cap(C, o.line ?? 40), color: o.color, shade: o.shade }, { locks: L, color: o.color, shade: o.shade, rim: o.rim, caps: "none" }];
};
// a point `off` above the skull at az, el degrees (0 = the face), the parting's shift added
const around = (C, px) => (az, el, off) => {
  const a = (az * Math.PI) / 180,
    e = (el * Math.PI) / 180,
    d = V(Math.sin(a) * Math.cos(e), Math.sin(e), -Math.cos(a) * Math.cos(e));
  return C.headC
    .clone()
    .addScaledVector(d, Math.min(C.skull(d), 0.104) + off) // an ear is not the skull
    .add(V(px, 0, 0));
};
// wisps: thin strands let down over the brow, short in the middle; a bare forehead under combed hair reads as a doll. parted() and swept() add o.wisps of them
function wisps(o, C) {
  const L = [],
    px = 0.012 * (o.part ?? 0),
    on = around(C, px);
  for (let i = 0; i < (o.wisps || 0); i++) {
    const u = (i / (o.wisps - 1)) * 2 - 1 + 0.16 * (hash(i + 71) - 0.5),
      s = Math.sign(u) || 1,
      az = 9 + 45 * Math.abs(u),
      low = lerp(12, -22, Math.abs(u) ** 1.2) - 10 * hash(i + 72),
      path = [];
    for (let j = 0; j < 13; j++) {
      const q = j / 12;
      path.push(on(s * az * Math.pow(q, 0.75) * (1 - 0.2 * q ** 3), lerp(64, low, Math.pow(q, 1.2)), 0.007 + 0.008 * Math.sin(Math.PI * q)));
    }
    const T = path[3].clone().sub(path[0]),
      N = path[6].clone().sub(C.headC).normalize();
    L.push({ at: path[0], dir: T, side: V().crossVectors(T, N).normalize(), len: 0.2, path, w: 0.009 + 0.007 * hash(i + 73), th: 0.003, prof: (t) => Math.min(1, 0.3 + t * 2.6) * Math.pow(1 - t, 0.9) });
  }
  return L;
}
// parted: a parting at the hairline, broad locks swept out over the brow and down past the ears. o.part shifts it to a side (-1..1)
// o.vol lifts the hair off the skull, o.flick turns the tips outward; o.wisps adds that many loose strands over the forehead
export const parted = (o) => (r, C) => {
  C.skull(V(0, 1, 0));
  const L = [],
    px = 0.012 * (o.part ?? 0),
    on = around(C, px);
  for (const s of [-1, 1])
    for (let row = 0; row < 3; row++)
      for (let i = 0; i < (o.n || 6); i++) {
        const k = i / ((o.n || 6) - 1),
          h = hash(i * 3 + row * 11 + (s > 0 ? 50 : 0)),
          a1 = lerp(o.open ?? 40, 108, k) + 6 * h, // where the lock leaves the face
          low = lerp(o.low ?? 6, -30, k) - (o.vary ?? 7) * h - (o.fall ?? 0),
          top = lerp(62, 74, k) - row * 5,
          path = [];
        for (let j = 0; j < 13; j++) {
          const q = j / 12,
            az = a1 * (1 - Math.pow(1 - q, 1.7)),
            el = lerp(top, low, Math.pow(q, 1.35));
          path.push(on(s * lerp(2, az, Math.min(1, q * 1.5)), el, 0.005 + (0.009 + (o.vol ?? 0)) * Math.sin(Math.PI * Math.min(1, 0.12 + q * 0.8)) - 0.003 * row + (o.flick ?? 0) * (0.5 + h) * q ** 4));
        }
        const T = path[3].clone().sub(path[0]),
          N = path[4].clone().sub(C.headC).normalize();
        L.push({
          at: path[0],
          dir: T,
          side: V().crossVectors(T, N).normalize(),
          len: 0.2,
          path,
          w: (o.w || 0.017) * (0.8 + 0.5 * h),
          th: 0.005,
          prof: (t) => Math.min(1, 0.3 + t * 2.6) * Math.pow(1 - t, 0.45),
        });
      }
  L.push(...wisps(o, C));
  return [{ locks: L, color: o.color, shade: o.shade, rim: o.rim, caps: "none" }];
};
// swept: a man's untidy hair. Locks leave the parting, cross the temple close to the skull, then break free past the ear and end in points, no two alike.
// o: {part, open: where the first lock leaves the face (degrees), low: height at the ear, top: where the front lock starts (low = a pointed hairline), free: loose length in metres, out: how far the ends stand off, n, w}
export const swept = (o) => (r, C) => {
  C.skull(V(0, 1, 0));
  const L = [],
    px = 0.012 * (o.part ?? 0),
    n = o.n || 11,
    dirOf = (az, el) => V(Math.sin(az) * Math.cos(el), Math.sin(el), -Math.cos(az) * Math.cos(el)),
    R = Math.PI / 180;
  for (const s of [-1, 1])
    for (let row = 0; row < 2; row++)
      for (let i = 0; i < n; i++) {
        const k = Math.pow(i / (n - 1), 1.3),
          h = hash(i * 5.3 + row * 17 + (s > 0 ? 60 : 0)),
          h2 = hash(i * 2.9 + row * 7 + (s > 0 ? 31 : 3)),
          end = lerp(o.open ?? 42, 128, k) + 8 * (h - 0.5),
          low = lerp(o.low ?? 14, (o.low ?? 14) - 22, k) + 12 * (h2 - 0.5),
          top = lerp(o.top ?? 60, 80, k) - 4 * row,
          path = [];
        for (let j = 0; j < 9; j++) {
          const q = j / 8,
            d = dirOf(s * lerp(3, end, 1 - Math.pow(1 - q, o.arc ?? 1.25)) * R, lerp(top, low, Math.pow(q, 1.15)) * R);
          path.push(C.headC.clone().addScaledVector(d, Math.min(C.skull(d), 0.104) + 0.006 + (0.008 + (o.vol ?? 0.004)) * Math.sin(Math.PI * (0.15 + 0.7 * q)) - 0.003 * row).add(V(px * (1 - q), 0, 0)));
        }
        // the loose end: on along its own way, falling, then turning up and out
        const v = path[8].clone().sub(path[7]).normalize(),
          p = path[8].clone(),
          free = (o.free ?? 0.07) * (0.45 + 1.1 * h) * lerp(0.8, 1.15, k),
          out = V(s * 0.8, 0.1, 0.5).normalize();
        for (let j = 1; j <= 7; j++) {
          v.addScaledVector(out, (o.out ?? 0.16) * (0.4 + 1.2 * h2) * (j > 2 ? 1 : 0.3)).normalize();
          p.addScaledVector(v, free / 7);
          path.push(p.clone());
        }
        const N = path[4].clone().sub(C.headC).normalize();
        L.push({
          at: path[0],
          dir: path[3].clone().sub(path[0]),
          side: V().crossVectors(path[3].clone().sub(path[0]), N).normalize(),
          len: 0.24,
          path,
          w: (o.w || 0.015) * (0.75 + 0.6 * h2),
          th: 0.005,
          prof: (t) => Math.min(1, 0.3 + t * 2.4) * (t < 0.45 ? 1 : Math.pow(1 - (t - 0.45) / 0.55, 0.6)),
        });
      }
  L.push(...wisps(o, C));
  return [{ locks: L, color: o.color, shade: o.shade, rim: o.rim, caps: "none" }];
};
// back hair: rows of flat locks from the back of the skull to the waist
export const back = (o) => (r) => {
  const h = r.head,
    L = [],
    n = o.n || 15;
  for (let i = 0; i < n; i++) {
    const a = lerp(-1.25, 1.25, i / (n - 1)),
      row = i % 2;
    L.push({
      at: V(Math.sin(a) * 0.082, h.y + 0.085 - 0.03 * row - 0.02 * Math.abs(a), h.z + 0.012 + Math.cos(a) * (0.082 + 0.008 * row)),
      dir: V(Math.sin(a) * 0.25, -0.75, Math.cos(a) * 0.55),
      bend: V(0, -1.6, 0),
      side: V(Math.cos(a), 0, -Math.sin(a)),
      len: (o.len || 0.6) * (0.85 + 0.25 * hash(i + 21)),
      w: o.w || 0.022,
      th: 0.007,
      n: 13,
      stiff: 0.02,
    });
  }
  return [{ locks: L, color: o.color, shade: o.shade, rim: o.rim }];
};
export const beard = (o) => (r) => {
  const h = r.head,
    L = [],
    c = V(0, h.y + (o.y ?? -0.03), h.z + (o.z ?? -0.088)),
    n = 9;
  for (let k = 0; k < 2; k++)
    for (let i = 0; i < n; i++) {
      const a = lerp(-1, 1, (i + k * 0.5) / (n - 1)),
        q = a * a;
      if (Math.abs(a) > 1) continue;
      L.push({
        at: c.clone().add(V(a * 0.026, 0.012 * q, 0.022 * q + 0.008 * k)),
        dir: V(a * 0.35, -0.8, -0.5 + 0.2 * q + 0.15 * k),
        bend: V(-a * 1.1, -1.6, 0.55),
        side: V(1, 0, 0),
        len: (o.len || 0.2) * (1 - 0.55 * q) * (0.8 + 0.4 * hash(i + k * 17 + 41)),
        w: 0.0095,
        th: 0.006,
        n: 9,
        stiff: 0.2,
        keep: 0.02,
        prof: (k) => Math.min(1, 0.25 + k * 3.2) * Math.pow(1 - k, 0.7),
      });
    }
  for (const s of o.stache === 0 ? [] : [-1, 1])
    for (let i = 0; i < 3; i++)
      L.push({
        at: c.clone().add(V(s * (0.001 + 0.004 * i), (o.lip ?? 0.05) - 0.0005 * i, -0.0115 + 0.0015 * i)),
        dir: V(s * 0.9, -0.35, 0.22),
        bend: V(-s * 0.7, -2.2, 0.1),
        side: V(0, 1, 0.2),
        len: (o.stache || 0.09) * (1 - 0.18 * i),
        w: 0.0042,
        th: 0.003,
        n: 8,
        stiff: 0.5,
        keep: 0.1,
      });
  return [{ locks: L, color: o.color, shade: o.shade, rim: o.rim, caps: "none", mass: 0.35 }];
};
export const locks =
  (...f) =>
  (r, C) =>
    f.flatMap((g) => g(r, C));
// the tie, the bun and its pin sit on the head bone
export function knot(c, o) {
  const g = new THREE.Group(),
    k = { w: 0.0012 };
  const add = (geo, m, at, rot) => {
    const x = inked(new THREE.Mesh(geo, m), k);
    x.position.set(...at);
    if (rot) x.rotation.set(...rot);
    g.add(x);
  };
  add(new THREE.SphereGeometry(o.bun ?? 0.03, 20, 14), toon({ color: o.color, shade: o.shade }), [0, 0, 0]);
  add(
    new THREE.CylinderGeometry((o.bun ?? 0.03) * 0.86, (o.bun ?? 0.03) * 0.98, 0.02, 24, 1, true),
    toon(o.tie),
    [0, -0.012, -0.004],
    [0.5, 0, 0],
  );
  if (o.pin) {
    add(new THREE.CylinderGeometry(0.0032, 0.0022, 0.15, 8), toon(o.pin), [0, 0.004, 0], [0, 0, 1.45]);
    add(new THREE.SphereGeometry(0.0065, 12, 8), toon(o.pin), [0.0745, -0.005, 0]);
  }
  return c.attach("head", g, [0, o.up ?? 0.225, o.back ?? 0.07]);
}
