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
      bend: V(0, -3.4, 0.35),
      side: V(1, 0, 0),
      len: (o.len || 0.5) * (0.72 + 0.36 * hash(i + 3)),
      w: (o.w || 0.02) * (0.7 + 0.6 * hash(i + 9)),
      th: 0.011,
      n: 13,
      stiff: o.stiff ?? 0.03,
    });
  }
  return [{ locks: L, color: o.color, shade: o.shade, rim: o.rim }];
};
// updo: every lock combed from the hairline over the skull to the knot, so a boy's fringe model can play an elder
export const updo = (o) => (r, C) => {
  C.skull(V(0, 1, 0));
  const L = [],
    K = V(0, o.ky ?? 1.05, o.kz ?? 0.32).normalize(),
    n = o.n || 44;
  for (let i = 0; i < n; i++) {
    const a = (i / n) * Math.PI * 2,
      f = Math.cos(a),
      el = f > 0 ? lerp(8, o.line ?? 40, Math.pow(f, 0.8)) : lerp(8, -28, -f),
      e = (el * Math.PI) / 180,
      S = V(Math.sin(a) * Math.cos(e), Math.sin(e), -Math.cos(a) * Math.cos(e)),
      path = [];
    for (let j = 0; j < 11; j++) {
      const k = j / 10,
        d = S.clone().lerp(K, k).normalize();
      path.push(
        C.headC.clone().addScaledVector(d, C.skull(d) + 0.002 + 0.011 * Math.sin(Math.min(1, k * 3) * Math.PI * 0.5) + 0.004 * hash(i)),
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
      prof: (k) => Math.min(1, 0.35 + k * 3) * (1 - 0.72 * k),
    });
  }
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
  for (const s of [-1, 1])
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
    add(new THREE.SphereGeometry(0.0065, 12, 8), toon(o.pin), [0.075, 0.013, 0]);
  }
  return c.attach("head", g, [0, o.up ?? 0.225, o.back ?? 0.07]);
}
