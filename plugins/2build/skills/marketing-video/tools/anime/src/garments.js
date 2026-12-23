// garments.js: what a figure wears, built on its own body: cross collar, belt, pleated skirt, hanging tails, wide sleeves. Char extends this.
import { THREE, V, rad, clamp, lerp, smooth } from "./lib.js";
import { toon, inked, draw } from "./toon.js";
import { Tube, Strands } from "./cloth.js";
import { foldMap } from "./folds.js";
import { edge } from "./cel.js";
import { Wear } from "./wear.js";

export const SIDES = ["left", "right"];
// a sleeve has no line where it leaves the shoulder: its outline grows from nothing over the first rows
let fade;
const fadeIn = () =>
  (fade ||= draw(8, 128, (x) => {
    const g = x.createLinearGradient(0, 0, 0, 128);
    g.addColorStop(0, "#000");
    g.addColorStop(0.08, "#000");
    g.addColorStop(0.3, "#fff");
    x.fillStyle = g;
    x.fillRect(0, 0, 8, 128);
  }));
export class Garments extends Wear {
  // robe cloth: the colour lives in the painted map, so a hem band keeps its own; `shade` tints the unlit side
  cloth(kind, seed, map, mat) {
    const R = this.spec.outfit.robe;
    return edge(toon({
      shade: "#7d88c2",
      ...R,
      ...mat,
      color: "#fff",
      map: foldMap(kind, { base: R.color, seed: (this.spec.seed || 1) + seed, ...map }),
    }), 0.4);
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
  // how far the cloth stands above a point of a strip (negative: below), so a strip lies on a chest instead of cutting through it
  lift(p, n) {
    const h = this.hit(p.clone().addScaledVector(n, 0.05), n.clone().negate());
    return h && h.distance < 0.09 ? 0.05 - h.distance : 0;
  }
  band(pts, half, thick, mat, inkO, lie = false) {
    // pts: [{p, n}] on the cloth; a folded strip along them
    const X = [
      [-1, 0],
      [-1, 1],
      [-0.5, 1.1],
      [0, 1.15],
      [0.5, 1.1],
      [1, 1],
      [1, 0],
    ];
    const N = pts.length,
      W = this.smoothWeights(pts.map((q) => this.weights(q.p))),
      pos = [],
      si = [],
      sw = [],
      ix = [],
      uv = [],
      T = V(),
      B = V(),
      across = pts.map((_, i) => {
        T.copy(pts[Math.min(N - 1, i + 1)].p)
          .sub(pts[Math.max(0, i - 1)].p)
          .normalize();
        return V().crossVectors(T, pts[i].n).normalize();
      }),
      wide = (i) => (typeof half === "function" ? half(i / (N - 1)) : half);
    let up = pts.map((q, i) => X.map(([x]) => (lie ? this.lift(q.p.clone().addScaledVector(across[i], x * wide(i)), q.n) : 0)));
    for (let it = 0; it < (lie ? 3 : 0); it++)
      up = up.map((r, i) =>
        r.map((_, k) => {
          const a = up[Math.max(0, i - 1)],
            b = up[Math.min(N - 1, i + 1)];
          return Math.max(r[k], (a[k] + r[k] * 2 + b[k] + r[Math.max(0, k - 1)] + r[Math.min(6, k + 1)]) / 6);
        }),
      );
    for (let i = 0; i < N; i++) {
      B.copy(across[i]);
      const w = wide(i);
      X.forEach(([x, y], k) => {
        const q = pts[i].p
          .clone()
          .addScaledVector(B, x * w)
          .addScaledVector(pts[i].n, y * thick + up[i][k]);
        pos.push(q.x, q.y, q.z);
        uv.push(k / 6, i / N);
        for (const [b, v] of W[i]) {
          si.push(b);
          sw.push(v);
        }
        if (i < N - 1 && k < 6) {
          const a = i * 7 + k;
          ix.push(a, a + 1, a + 7, a + 1, a + 8, a + 7);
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
    this.band(path(-1, 0.017, 0, 4), 0.013, 0.003, inner, O.ink, true);
    this.band(path(1, 0.017, 0, 5), 0.013, 0.004, inner, O.ink, true);
    this.band(path(-1, 0.002, 0.006, 4), (k) => w * lerp(0.6, 1, clamp(k * 3)), 0.0065, trim, O.ink, true);
    this.band(path(1, 0.002, 0.006, 9), (k) => w * lerp(0.6, 1, clamp(k * 3)), 0.0095, trim, O.ink, true);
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
  // O.skirt: one layer or a list, inner first. A layer: {end: hem height, flare, pleats, open: 0..1 how much of the front is slit, map, mat}
  skirt(O) {
    for (const K of [].concat(O.skirt || [])) this.layer(O, K);
    for (const T of O.tails || []) this.tail(T);
  }
  layer(O, K) {
    const cols = 60,
      rows = 22,
      wy = this.dim.hipY + (O.waist ?? 0.1) - 0.02,
      ring = this.ring(wy, 0.006 + (K.out ?? 0), cols),
      end = K.end ?? 0.07,
      bone = this.J.hips,
      inv = V().copy(this.rest.hips),
      cz = this.rest.hips.z;
    const rest = (i, j, u, v) => {
      // an open layer is a sheet that starts and ends at the front, its gap growing toward the hem
      const gap = K.open ? K.open * (0.12 + 0.88 * v) : 0,
        w = K.open ? (0.5 + gap / 2 + (i / (cols - 1)) * (1 - gap)) * cols : i,
        w0 = Math.floor(w),
        p = ring[w0 % cols].clone().lerp(ring[(w0 + 1) % cols], w - w0),
        d = V(p.x, 0, p.z - cz),
        y = lerp(wy, end, v),
        fl = 1 + (K.flare ?? 1.3) * Math.pow(v, 1.05),
        pl = 1 + (K.pleat ?? 0.07) * Math.min(1, v * 4) * Math.cos(u * Math.PI * 2 * (K.pleats ?? 11));
      const hip = 0.03 * smooth(0, 0.4, v);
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
    if (K.open) {
      // the sheet's two edges meet at the front: leave out the faces that would close it
      t.geo.setIndex([...t.geo.index.array].filter((_, i) => ((i / 6) | 0) % cols !== cols - 1));
    }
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
      // the first rows are the arm's own outline, so the sleeve grows out of the shoulder without a cap
      const fit = Array.from({ length: cols }, (_, i) =>
          [0, 0.1, 0.2, 0.3].map((v) => {
            const a = (i / cols) * Math.PI * 2,
              d = V(0, Math.cos(a), Math.sin(a)),
              h = this.hit(V(s * lerp(from, to, v), U.y, U.z).addScaledVector(d, 0.3), d.clone().negate());
            return h ? 0.3 - h.distance + 0.0025 : (K.r0 ?? 0.05);
          }),
        ),
        arm = (i, v) => {
          const q = Math.min(2.999, v * 10),
            k = q | 0;
          return lerp(fit[i][k], fit[i][k + 1], q - k);
        };
      const rest = (i, j, u, v) => {
        const a = u * Math.PI * 2,
          tie = K.puff ? smooth(0.72, 0.98, v) : 0, // puff: a full sleeve gathered at its end to this radius
          rr = lerp(lerp(arm(i, v), lerp(K.r0 ?? 0.05, K.r ?? 0.075, Math.pow(v, 1.4)), smooth(0.05, 0.4, v)), K.puff || 0, tie),
          drop = (K.drop ?? 0.2) * Math.pow(v, 2) * (1 - tie),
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
        endRows: K.puff ? 2 : 0,
        round: 0.4, // a cuff stays open instead of folding flat
        hold: 0.16, // the upper sleeve keeps to the arm; only what hangs below the elbow is free
        joint: (K.from ?? 0.08) > 0.45 ? null : {
          bone: this.J[side + "LowerArm"],
          off: o.clone().sub(r[side + "LowerArm"]),
          at: (v) => smooth(-0.06, 0.06, lerp(from, to, v) - Math.abs(r[side + "LowerArm"].x)),
        },
        mass: K.mass ?? 1,
        flip: s > 0,
      });
      t.mesh.userData.ink?.outlineWidthMultiplyTexture !== undefined && (t.mesh.userData.ink.outlineWidthMultiplyTexture = fadeIn());
      t.caps = side + "Arm";
      this.sims.push(t);
      this.world.add(t.mesh);
    }
  }
}
