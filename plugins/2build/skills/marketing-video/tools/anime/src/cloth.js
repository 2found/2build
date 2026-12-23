// cloth.js: position-based cloth and hair, stepped frame by frame in render order. Every sim warms up before frame 0.
import { THREE, V, clamp, hash, noise1 } from "./lib.js";
import { inked } from "./toon.js";
// how much bigger than life the figure is: cloth lengths and lock widths follow it, so a giant's robe still reaches its feet
const size = (bone) => bone.matrixWorld.getMaxScaleOnAxis();
const SUB = 5,
  G = -9.8;
const a = V(),
  b = V(),
  c = V(),
  n = V();
function capsulePush(p, C) {
  // C: {a, b, r}
  a.copy(C.b).sub(C.a);
  const L = a.lengthSq() || 1e-9;
  const k = clamp(b.copy(p).sub(C.a).dot(a) / L);
  c.copy(C.a).addScaledVector(a, k);
  n.copy(p).sub(c);
  const d = n.length(),
    r = C.r2 != null ? C.r + (C.r2 - C.r) * k : C.r;
  if (d < r && d > 1e-6) p.addScaledVector(n, (r - d) / d);
}
export const WIND = { dir: V(1, 0, 0), k: 0, gust: 0.5, wave: 0.8 };
// z: the figure's size, so one wave spans a giant's robe as it spans a man's
function wind(q, t, out, z = 1) {
  const p = b.copy(q).multiplyScalar(1 / z);
  const g = 1 + WIND.gust * noise1(t * 1.7 + p.x * 1.3 + p.y * 0.9) + 0.35 * noise1(t * 5.1 + p.y * 3);
  // a wave runs down the cloth with the wind: it lifts and drops across the flow, which is what makes hair and hems flutter
  const w = Math.sin(t * 6.3 - (p.x * WIND.dir.x + p.z * WIND.dir.z) * 7 + p.y * 5) * (0.6 + 0.4 * noise1(t * 0.9 + 7)),
    k = WIND.k * WIND.wave;
  out.copy(WIND.dir).multiplyScalar(WIND.k * g);
  out.x += -WIND.dir.z * w * k * 0.7;
  out.z += WIND.dir.x * w * k * 0.7;
  out.y += w * k * 0.55;
  return out;
}

// Tube: a grid of cols x rows hanging from a pinned ring. rest(i, j) gives its shape in the pin bone's own space.
// joint = {bone, at(v) -> 0..1, off}: past the elbow a sleeve remembers the forearm's space instead, so it bends with the arm.
export class Tube {
  constructor(o) {
    Object.assign(this, { cols: 40, rows: 18, pinRows: 1, memory: 0.02, drag: 0.985, mass: 1 }, o);
    const { cols, rows } = this;
    this.P = [];
    this.Q = [];
    this.R = [];
    for (let j = 0; j < rows; j++)
      for (let i = 0; i < cols; i++) {
        const r = o.rest(i, j, i / cols, j / (rows - 1));
        this.R.push(r);
        this.P.push(r.clone());
        this.Q.push(r.clone());
      }
    if (this.joint) this.R2 = this.R.map((r) => r.clone().add(this.joint.off));
    const E = (this.E = []),
      id = (i, j) => j * cols + ((i + cols) % cols),
      add = (x, y, k) => E.push([x, y, this.R[x].distanceTo(this.R[y]), k]);
    for (let j = 0; j < rows; j++)
      for (let i = 0; i < cols; i++) {
        if (j < rows - 1) {
          add(id(i, j), id(i, j + 1), 1);
          add(id(i, j), id(i + 1, j + 1), 0.4);
          add(id(i + 1, j), id(i, j + 1), 0.4);
        }
        add(id(i, j), id(i + 1, j), 0.9);
        if (j < rows - 2) add(id(i, j), id(i, j + 2), 0.25);
        add(id(i, j), id(i + 2, j), this.round ?? 0.12);
      }
    const g = (this.geo = new THREE.BufferGeometry()),
      N = (cols + 1) * rows;
    this.pos = new Float32Array(N * 3);
    const uv = new Float32Array(N * 2),
      ix = [];
    for (let j = 0; j < rows; j++)
      for (let i = 0; i <= cols; i++) {
        const q = j * (cols + 1) + i;
        uv[q * 2] = i / cols;
        uv[q * 2 + 1] = 1 - j / (rows - 1);
        if (j < rows - 1 && i < cols) {
          const w = q + cols + 1;
          ix.push(q, w, q + 1, q + 1, w, w + 1);
        }
      }
    g.setAttribute("position", new THREE.BufferAttribute(this.pos, 3));
    g.setAttribute("uv", new THREE.BufferAttribute(uv, 2));
    g.setAttribute("normal", new THREE.BufferAttribute(new Float32Array(N * 3), 3));
    g.setIndex(o.flip ? ix.map((_, k) => ix[k - (k % 3) + [0, 2, 1][k % 3]]) : ix);
    this.mesh = new THREE.Mesh(g, o.mat);
    this.mesh.frustumCulled = false;
    if (o.ink) inked(this.mesh, o.ink);
  }
  reset() {
    const M = this.bone.matrixWorld;
    this.R.forEach((r, i) => {
      this.P[i].copy(r).applyMatrix4(M);
      this.Q[i].copy(this.P[i]);
    });
  }
  // where point i would be if the cloth were stiff
  goal(i, out) {
    out.copy(this.R[i]).applyMatrix4(this.bone.matrixWorld);
    if (!this.joint) return out;
    const k = this.joint.at(((i / this.cols) | 0) / (this.rows - 1));
    return k > 0 ? out.lerp(c.copy(this.R2[i]).applyMatrix4(this.joint.bone.matrixWorld), k) : out;
  }
  step(dt, t, caps) {
    const { P, Q, R, E, cols } = this,
      h = dt / SUB,
      M = this.bone.matrixWorld,
      Z = size(this.bone),
      w = V(),
      tgt = V(),
      old = V();
    for (let s = 0; s < SUB; s++) {
      for (let i = 0; i < P.length; i++) {
        const p = P[i],
          j = (i / cols) | 0;
        if (j < this.pinRows) {
          p.copy(R[i]).applyMatrix4(M);
          Q[i].copy(p);
          continue;
        }
        if (this.endRows && j >= this.rows - this.endRows) {
          this.goal(i, p); // a gathered cuff is tied to the wrist
          Q[i].copy(p);
          continue;
        }
        old.copy(p);
        wind(p, t, w, Z).multiplyScalar(this.mass);
        p.x += (p.x - Q[i].x) * this.drag + w.x * h * h;
        p.y += (p.y - Q[i].y) * this.drag + (G + w.y) * h * h;
        p.z += (p.z - Q[i].z) * this.drag + w.z * h * h;
        Q[i].copy(old);
        if (this.memory) {
          const q = j / this.rows;
          p.lerp(this.goal(i, tgt), this.memory * (1 - 0.6 * q) + (this.hold ?? 0) * Math.max(0, 1 - q * 2.2));
        }
      }
      for (let it = 0; it < 4; it++) {
        for (const [x, y, L, k] of E) {
          const p = P[x],
            q = P[y],
            dx = q.x - p.x,
            dy = q.y - p.y,
            dz = q.z - p.z,
            d = Math.sqrt(dx * dx + dy * dy + dz * dz) || 1e-6,
            px = x < cols * this.pinRows,
            py = y < cols * this.pinRows;
          if (px && py) continue;
          const f = ((d - L * Z) / d) * k,
            u = px ? 0 : py ? 1 : 0.5,
            v = px ? 1 : py ? 0 : 0.5;
          p.x += dx * f * u;
          p.y += dy * f * u;
          p.z += dz * f * u;
          q.x -= dx * f * v;
          q.y -= dy * f * v;
          q.z -= dz * f * v;
        }
      }
      for (let i = cols * this.pinRows; i < P.length; i++) {
        for (const C of caps) capsulePush(P[i], C);
        if (this.floor != null && P[i].y < this.floor) {
          P[i].y = this.floor;
        }
      }
    }
  }
  write() {
    const { P, cols, rows, pos } = this;
    for (let j = 0; j < rows; j++)
      for (let i = 0; i <= cols; i++) {
        const p = P[j * cols + (i % cols)],
          q = (j * (cols + 1) + i) * 3;
        pos[q] = p.x;
        pos[q + 1] = p.y;
        pos[q + 2] = p.z;
      }
    const g = this.geo;
    g.attributes.position.needsUpdate = true;
    g.computeVertexNormals();
    const N = g.attributes.normal;
    for (let j = 0; j < rows; j++) {
      const x = j * (cols + 1),
        y = x + cols;
      n.set(N.getX(x) + N.getX(y), N.getY(x) + N.getY(y), N.getZ(x) + N.getZ(y)).normalize();
      N.setXYZ(x, n.x, n.y, n.z);
      N.setXYZ(y, n.x, n.y, n.z);
    }
  }
}

// Strands: tapered locks (hair, a beard, a ribbon). lock = {at: root, dir, side, len, w, th, n, stiff, curl}; all in the bone's space.
export class Strands {
  constructor(o) {
    Object.assign(this, { drag: 0.97, mass: 0.7 }, o);
    const n0 = 10;
    this.L = [];
    let N = 0,
      ix = [];
    const uv = [];
    for (const l of o.locks) {
      const n = l.path ? l.path.length : l.n || n0,
        R = [];
      let p = l.at.clone(),
        d = l.dir.clone().normalize();
      if (l.path) l.path.forEach((q) => R.push(q.clone()));
      else
        for (let i = 0; i < n; i++) {
          R.push(p.clone());
          d.addScaledVector(l.bend || V(), 1 / n).normalize();
          p.addScaledVector(d, l.len / (n - 1));
        }
      this.L.push({ ...l, n, R, P: R.map((q) => q.clone()), Q: R.map((q) => q.clone()), base: N, seg: l.len / (n - 1) });
      for (let i = 0; i < n; i++) for (let k = 0; k < 4; k++) uv.push(((l.u ?? hash(N)) + [0, 0.05, 0.1, 0.05][k]) % 1, 1 - i / (n - 1));
      for (let i = 0; i < n - 1; i++)
        for (let k = 0; k < 4; k++) {
          const q = N + i * 4 + k,
            r = N + i * 4 + ((k + 1) % 4);
          ix.push(q, r, q + 4, r, r + 4, q + 4);
        }
      N += n * 4;
    }
    const g = (this.geo = new THREE.BufferGeometry());
    this.pos = new Float32Array(N * 3);
    g.setAttribute("position", new THREE.BufferAttribute(this.pos, 3));
    g.setAttribute("normal", new THREE.BufferAttribute(new Float32Array(N * 3), 3));
    g.setAttribute("uv", new THREE.BufferAttribute(new Float32Array(uv), 2));
    g.setIndex(ix);
    this.mesh = new THREE.Mesh(g, o.mat);
    this.mesh.frustumCulled = false;
    if (o.ink) inked(this.mesh, o.ink);
  }
  reset() {
    const M = this.bone.matrixWorld;
    for (const l of this.L)
      l.R.forEach((r, i) => {
        l.P[i].copy(r).applyMatrix4(M);
        l.Q[i].copy(l.P[i]);
      });
  }
  step(dt, t, caps) {
    const h = dt / SUB,
      M = this.bone.matrixWorld,
      Z = size(this.bone),
      w = V(),
      tg = V(),
      old = V(),
      d = V();
    for (const l of this.L)
      if (l.path)
        l.R.forEach((r, i) => {
          l.P[i].copy(r).applyMatrix4(M);
          l.Q[i].copy(l.P[i]);
        });
    for (let s = 0; s < SUB; s++)
      for (const l of this.L) {
        if (l.path) continue;
        for (let i = 0; i < l.n; i++) {
          const p = l.P[i];
          if (i < 1) {
            p.copy(l.R[i]).applyMatrix4(M);
            l.Q[i].copy(p);
            continue;
          }
          old.copy(p);
          wind(p, t + l.base * 0.013, w, Z).multiplyScalar(this.mass);
          p.x += (p.x - l.Q[i].x) * this.drag + w.x * h * h;
          p.y += (p.y - l.Q[i].y) * this.drag + (G + w.y) * h * h;
          p.z += (p.z - l.Q[i].z) * this.drag + w.z * h * h;
          l.Q[i].copy(old);
          const st = (l.stiff ?? 0.06) * (1 - i / l.n) ** 1.5 + (l.keep ?? 0);
          if (st) p.lerp(tg.copy(l.R[i]).applyMatrix4(M), st);
        }
        for (let it = 0; it < 3; it++)
          for (let i = 1; i < l.n; i++) {
            const p = l.P[i - 1],
              q = l.P[i];
            d.copy(q).sub(p);
            const L = d.length() || 1e-6,
              f = (L - l.seg * Z) / L;
            if (i === 1) q.addScaledVector(d, -f);
            else {
              p.addScaledVector(d, f * 0.5);
              q.addScaledVector(d, -f * 0.5);
            }
          }
        for (let i = 1; i < l.n; i++) for (const C of caps) capsulePush(l.P[i], C);
      }
    if (this.clump) this.gather(Z);
  }
  // gather: the locks of one tail stay one mass: none strays further from the middle than the tail is wide there
  gather(Z) {
    const L = this.L,
      n = L[0].n,
      m = V(),
      d = V();
    for (let i = 1; i < n; i++) {
      m.set(0, 0, 0);
      for (const l of L) m.add(l.P[Math.min(i, l.n - 1)]);
      m.multiplyScalar(1 / L.length);
      const R = this.clump * Z * (0.5 + 0.9 * Math.sin((Math.PI * i) / n));
      for (const l of L) {
        if (i >= l.n) continue;
        const D = d.copy(l.P[i]).sub(m).length();
        if (D > R) l.P[i].addScaledVector(d, (R / D - 1) * 0.6);
      }
    }
  }
  write() {
    const M = new THREE.Matrix3().setFromMatrix4(this.bone.matrixWorld),
      Z = size(this.bone),
      T = V(),
      S = V(),
      O = V(),
      pos = this.pos;
    for (const l of this.L)
      for (let i = 0; i < l.n; i++) {
        T.copy(l.P[Math.min(l.n - 1, i + 1)])
          .sub(l.P[Math.max(0, i - 1)])
          .normalize();
        S.copy(l.side).applyMatrix3(M).normalize();
        O.crossVectors(S, T).normalize();
        S.crossVectors(T, O).normalize();
        const k = i / (l.n - 1),
          prof = l.prof ? l.prof(k) : Math.min(1, 0.55 + k * 2.2) * Math.pow(1 - k, 0.62),
          w = l.w * Z * prof,
          h = (l.th ?? l.w * 0.35) * Z * prof,
          p = l.P[i],
          q = (l.base + i * 4) * 3;
        for (let e = 0; e < 4; e++) {
          const sx = [1, 0, -1, 0][e] * w,
            ox = [0, 1, 0, -1][e] * h;
          pos[q + e * 3] = p.x + S.x * sx + O.x * ox;
          pos[q + e * 3 + 1] = p.y + S.y * sx + O.y * ox;
          pos[q + e * 3 + 2] = p.z + S.z * sx + O.z * ox;
        }
      }
    this.geo.attributes.position.needsUpdate = true;
    this.geo.computeVertexNormals();
  }
}
