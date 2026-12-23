// garments.js: what a figure wears, built on its own body: cross collar, belt, pleated skirt, hanging tails, wide sleeves. Char extends this.
import { THREE, V, rad, clamp, lerp } from "./lib.js";
import { toon, inked } from "./toon.js";
import { Tube, Strands } from "./cloth.js";
import { foldMap } from "./folds.js";

export const SIDES = ["left", "right"];
export class Garments {
  // robe cloth: the colour lives in the painted map, so a hem band keeps its own; `shade` tints the unlit side
  cloth(kind, seed, map, mat) {
    const R = this.spec.outfit.robe;
    return toon({
      shade: "#7d88c2",
      ...R,
      ...mat,
      color: "#fff",
      map: foldMap(kind, { base: R.color, seed: (this.spec.seed || 1) + seed, ...map }),
    });
  }
  lapel() {
    const n = this.dim.neckY,
      w = this.dim.hipY + (this.spec.outfit.waist ?? 0.1),
      k = (n - w) / 0.348;
    return [
      [-0.05, 0.004],
      [-0.045, 0.04],
      [-0.022, 0.09],
      [0.016, 0.15],
      [0.058, 0.23],
      [0.1, 0.34],
    ].map(([x, y]) => [x * Math.sqrt(k), n - y * k]);
  }
  vee(g, O) {
    // the cloth inside the V of the lapels is the inner robe
    const P = g.attributes.position,
      L = this.lapel(),
      at = (y) => {
        for (let i = 1; i < L.length; i++)
          if (y >= L[i][1]) {
            const k = clamp((L[i - 1][1] - y) / (L[i - 1][1] - L[i][1]));
            return lerp(L[i - 1][0], L[i][0], k);
          }
        return 1;
      },
      A = [],
      B = [],
      ix = g.index;
    for (let i = 0; i < ix.count; i += 3) {
      let x = 0,
        y = 0,
        z = 0;
      for (let k = 0; k < 3; k++) {
        const j = ix.getX(i + k);
        x += P.getX(j) / 3;
        y += P.getY(j) / 3;
        z += P.getZ(j) / 3;
      }
      ((z < 0 && Math.abs(x) > -at(y)) || at(y) >= 0 || z >= 0 ? A : B).push(ix.getX(i), ix.getX(i + 1), ix.getX(i + 2));
    }
    g.setIndex(A);
    const q = new THREE.BufferGeometry();
    for (const k in g.attributes) q.setAttribute(k, g.attributes[k]);
    q.setIndex(B);
    const m = new THREE.SkinnedMesh(q, toon(O.inner || { color: "#f4f2ec", shade: "#a9adcb" }));
    m.bind(this.body.skeleton, this.body.bindMatrix);
    m.frustumCulled = false;
    this.vrm.scene.add(m);
  }
  hit(o, d) {
    this.ray.set(o, d);
    const h = this.ray.intersectObject(this.probe);
    return h.length ? h[0] : null;
  }
  hitTrunk(o, d) {
    this.ray.set(o, d);
    const h = this.ray.intersectObject(this.trunk);
    return h.length ? h[0] : null;
  }
  // skin weights for a point: those of the nearest torso vertices
  weights(p) {
    const G = this.torso.geometry.attributes.position,
      q = V();
    let best = 0,
      bd = 1e9;
    for (let i = 0; i < G.count; i++) {
      const d = q.fromBufferAttribute(G, i).distanceToSquared(p);
      if (d < bd) {
        bd = d;
        best = i;
      }
    }
    const I = this.torso.geometry.attributes.skinIndex,
      W = this.torso.geometry.attributes.skinWeight;
    return [0, 1, 2, 3].map((k) => [I.getComponent(best, k), W.getComponent(best, k)]);
  }
  smoothWeights(list) {
    return list.map((_, i) => {
      const m = new Map();
      for (let j = Math.max(0, i - 2); j <= Math.min(list.length - 1, i + 2); j++)
        for (const [b, w] of list[j]) m.set(b, (m.get(b) || 0) + w);
      const s = [...m].sort((x, y) => y[1] - x[1]).slice(0, 4),
        t = s.reduce((x, y) => x + y[1], 0);
      while (s.length < 4) s.push([0, 0]);
      return s.map(([b, w]) => [b, w / t]);
    });
  }
  band(pts, half, thick, mat, inkO) {
    // pts: [{p, n}] on the cloth; a folded strip along them
    const N = pts.length,
      W = this.smoothWeights(pts.map((q) => this.weights(q.p))),
      pos = [],
      si = [],
      sw = [],
      ix = [],
      uv = [],
      T = V(),
      B = V();
    for (let i = 0; i < N; i++) {
      T.copy(pts[Math.min(N - 1, i + 1)].p)
        .sub(pts[Math.max(0, i - 1)].p)
        .normalize();
      B.crossVectors(T, pts[i].n).normalize();
      const w = typeof half === "function" ? half(i / (N - 1)) : half;
      [
        [-1, 0],
        [-1, 1],
        [0, 1.25],
        [1, 1],
        [1, 0],
      ].forEach(([x, y], k) => {
        const q = pts[i].p
          .clone()
          .addScaledVector(B, x * w)
          .addScaledVector(pts[i].n, y * thick);
        pos.push(q.x, q.y, q.z);
        uv.push(k / 4, i / N);
        for (const [b, v] of W[i]) {
          si.push(b);
          sw.push(v);
        }
        if (i < N - 1 && k < 4) {
          const a = i * 5 + k;
          ix.push(a, a + 5, a + 1, a + 1, a + 5, a + 6);
        }
      });
    }
    const g = new THREE.BufferGeometry();
    g.setAttribute("position", new THREE.Float32BufferAttribute(pos, 3));
    g.setAttribute("uv", new THREE.Float32BufferAttribute(uv, 2));
    g.setAttribute("skinIndex", new THREE.Uint16BufferAttribute(si, 4));
    g.setAttribute("skinWeight", new THREE.Float32BufferAttribute(sw, 4));
    g.setIndex(ix);
    g.computeVertexNormals();
    const m = new THREE.SkinnedMesh(g, mat);
    m.bind(this.body.skeleton, this.body.bindMatrix);
    m.frustumCulled = false;
    this.vrm.scene.add(inked(m, inkO));
    return m;
  }
  surf(list) {
    // smooth curve through surface hits
    const c = new THREE.CatmullRomCurve3(list.map((q) => q.p)),
      nc = new THREE.CatmullRomCurve3(list.map((q) => q.n)),
      out = [];
    for (let i = 0; i <= 44; i++) out.push({ p: c.getPoint(i / 44), n: nc.getPoint(i / 44).normalize() });
    return out;
  }
  collars(O) {
    const { neckY, hipY } = this.dim,
      r = this.rest,
      wY = hipY + (O.waist ?? 0.1),
      zc = r.neck.z;
    // s = +1: from behind the neck, round the wearer's left side, across to the right waist. The other lapel stops where it goes under.
    const path = (s, up, out, last) => {
      const L = [];
      for (const a of [180, 150, 120, 95, 72]) {
        const d = V(-s * Math.sin(rad(a)), 0, -Math.cos(rad(a))),
          h = this.hitTrunk(V(0, neckY + 0.012, zc).addScaledVector(d, 0.4), d.clone().negate());
        if (h)
          L.push({
            p: h.point
              .clone()
              .addScaledVector(d, 0.004 + out)
              .setY(neckY + 0.012 + up - 0.02 * Math.cos(rad(a)) * (a < 90 ? 1 : 0.2)),
            n: d.clone().setY(0.35).normalize(),
          });
      }
      for (const [x, y] of this.lapel().slice(1, last)) {
        const h = this.hit(V(s * (x - up * 0.9), y + up * 0.25, -0.8), V(0, 0, 1));
        if (h)
          L.push({
            p: h.point.clone(),
            n: h.face.normal
              .clone()
              .lerp(V(0, 0, -1), 0.5)
              .normalize(),
          });
      }
      return this.surf(L);
    };
    const inner = toon(O.inner || { color: "#f4f2ec", shade: "#a9adcb" }),
      trim = toon(O.trim || O.robe);
    const w = O.collarW ?? 0.02;
    this.band(path(-1, 0.017, 0, 4), 0.013, 0.004, inner, O.ink);
    this.band(path(1, 0.017, 0, 5), 0.013, 0.006, inner, O.ink);
    this.band(path(-1, 0.002, 0.006, 4), (k) => w * lerp(0.6, 1, clamp(k * 3)), 0.007, trim, O.ink);
    this.band(path(1, 0.002, 0.006, 9), (k) => w * lerp(0.6, 1, clamp(k * 3)), 0.012, trim, O.ink);
  }
  ring(y, out, n = 48) {
    const c = V(0, y, this.rest.hips.z),
      L = [];
    for (let i = 0; i < n; i++) {
      const a = (i / n) * Math.PI * 2,
        d = V(Math.sin(a), 0, Math.cos(a)),
        h = this.hit(c.clone().addScaledVector(d, 0.6), d.clone().negate());
      L.push(h ? h.point.clone().addScaledVector(d, out) : c.clone().addScaledVector(d, 0.13));
    }
    return L.map((p, i) =>
      p
        .clone()
        .multiplyScalar(2)
        .add(L[(i + 1) % n])
        .add(L[(i + n - 1) % n])
        .multiplyScalar(0.25),
    );
  }
  belt(O) {
    const y = this.dim.hipY + (O.waist ?? 0.1),
      h = O.beltH ?? 0.034,
      L = this.ring(y, 0.003),
      c = V(0, y, this.rest.hips.z),
      pts = [...L, L[0], L[1]].map((p) => ({ p, n: p.clone().sub(c).setY(0).normalize() }));
    this.band(pts, h, 0.007, toon(O.belt || { color: "#3a3f58", shade: "#1d2038" }), O.ink);
    if (O.cord) this.band(pts, 0.006, 0.014, toon(O.cord), O.ink);
  }
  skirt(O) {
    const K = O.skirt;
    if (!K) return;
    const cols = 60,
      rows = 22,
      wy = this.dim.hipY + (O.waist ?? 0.1) - 0.02,
      ring = this.ring(wy, 0.006, cols),
      end = K.end ?? 0.07,
      bone = this.J.hips,
      inv = V().copy(this.rest.hips),
      cz = this.rest.hips.z;
    const rest = (i, j, u, v) => {
      const p = ring[i].clone(),
        d = V(p.x, 0, p.z - cz),
        y = lerp(wy, end, v),
        fl = 1 + (K.flare ?? 1.3) * Math.pow(v, 0.85),
        pl = 1 + (K.pleat ?? 0.07) * Math.min(1, v * 4) * Math.cos(u * Math.PI * 2 * (K.pleats ?? 11));
      const hip = 0.03 * Math.sin((Math.min(1, v * 3) * Math.PI) / 2);
      return V(d.x * fl * pl + (d.x / d.length()) * hip, y, cz + d.z * fl * pl + (d.z / d.length()) * hip).sub(inv);
    };
    const t = new Tube({
      cols,
      rows,
      rest,
      bone,
      mat: this.cloth("skirt", 9, K.map, K.mat),
      ink: O.ink,
      memory: K.memory ?? 0.02,
      mass: K.mass ?? 1,
      pinRows: 2,
    });
    t.caps = "legs";
    t.floor = 0.012;
    this.sims.push(t);
    this.world.add(t.mesh);
    this.skirtSim = t;
    for (const T of O.tails || []) this.tail(T);
  }
  tail(T) {
    // a ribbon or pendant cord from the belt: x in metres to the wearer's left, len
    const y = this.dim.hipY + 0.09,
      h = this.hit(V(-(T.x || 0), y, -0.6), V(0, 0, 1)),
      at = (h ? h.point.clone() : V(0, y, -0.12)).add(V(0, 0, -0.022)).sub(this.rest.hips);
    const s = new Strands({
      bone: this.J.hips,
      mat: toon(T.mat),
      ink: this.spec.outfit.ink,
      mass: 0.8,
      locks: [
        { at, dir: V(0, -1, -0.12), side: V(1, 0, 0), len: T.len || 0.45, w: T.w || 0.016, th: 0.003, n: 12, stiff: 0.03, prof: () => 1 },
      ],
    });
    s.caps = "skirt";
    this.sims.push(s);
    this.world.add(s.mesh);
  }
  sleeves(O) {
    const K = O.sleeve;
    if (!K) return;
    const r = this.rest,
      cols = 28,
      rows = 18;
    for (const side of SIDES) {
      const s = side === "left" ? -1 : 1,
        U = r[side + "UpperArm"],
        W = r[side + "Hand"],
        from = lerp(Math.abs(U.x), Math.abs(W.x), K.from ?? 0.08),
        to = Math.abs(W.x) + (K.over ?? 0.02),
        bone = this.J[side + ((K.from ?? 0.08) > 0.45 ? "LowerArm" : "UpperArm")],
        o = r[side + ((K.from ?? 0.08) > 0.45 ? "LowerArm" : "UpperArm")];
      const rest = (i, j, u, v) => {
        const a = u * Math.PI * 2,
          rr = lerp(K.r0 ?? 0.05, K.r ?? 0.075, Math.pow(v, 1.4)),
          drop = (K.drop ?? 0.2) * Math.pow(v, 2),
          ca = Math.cos(a),
          y = ca > 0 ? ca * rr : ca * (rr + drop);
        return V(
          s * lerp(from, to, v),
          U.y + y,
          U.z + Math.sin(a) * rr * (1 + (ca < 0 ? 0.25 * v : 0)) * (1 + 0.1 * v * Math.cos(a * 6)),
        ).sub(o);
      };
      const t = new Tube({
        cols,
        rows,
        rest,
        bone,
        mat: this.cloth("sleeve", s < 0 ? 11 : 12, K.map, K.mat),
        ink: O.ink,
        memory: K.memory ?? 0.012,
        pinRows: 2,
        mass: K.mass ?? 1,
        flip: s < 0,
      });
      t.caps = side + "Arm";
      this.sims.push(t);
      this.world.add(t.mesh);
    }
  }
}
