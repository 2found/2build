// char.js: a VRM figure dressed in code (garments.js) over shells of its own body, with simulated hair, posed by IK.
import { THREE, V, rad, clamp, lerp, hash, smooth } from "./lib.js";
import { GLTFLoader } from "three/examples/jsm/loaders/GLTFLoader.js";
import { VRMLoaderPlugin } from "@pixiv/three-vrm";
import { toon, inked, recolour, draw, col } from "./toon.js";
import { Strands } from "./cloth.js";
import { Garments, SIDES } from "./garments.js";
import { alive, blendKeys } from "./act.js";
import { shine, edge, flatFace, markFace, fringeMat } from "./cel.js";
import { drawBrows } from "./wear.js";

const FINGERS = ["Index", "Middle", "Ring", "Little"];
// one number per finger (index, middle, ring, little, thumb): 0 straight, 1 closed
export const HANDS = {
  relaxed: [0.22, 0.3, 0.36, 0.42, 0.2],
  open: [0, 0, 0, 0.03, 0],
  fist: [1, 1, 1, 1, 0.9],
  grip: [0.86, 0.9, 0.95, 1, 0.7],
  seal: [0, 0, 1, 1, 0.9],
  claw: [0.45, 0.45, 0.45, 0.5, 0.3],
};
// The rest pose every key starts from. Hands are measured from the shoulder in arm lengths, feet in metres from the floor point;
// +z is where the figure faces, +x is its own left. f = where the fingers point, p = where the palm faces, e = where the elbow goes.
export const STAND = {
  hips: [0, 0, 0],
  turn: [0, 0, 0],
  spine: [0, 0, 0],
  chest: [0, 0, 0],
  neck: [0, 0, 0],
  head: [0, 0, 0],
  gaze: [0, 0],
  L: [0.16, -0.95, 0.06],
  Le: [0.5, 0, -1],
  Lf: [0.05, -1, 0.15],
  Lp: [-1, 0, 0],
  R: [-0.16, -0.95, 0.06],
  Re: [-0.5, 0, -1],
  Rf: [-0.05, -1, 0.15],
  Rp: [1, 0, 0],
  Lh: HANDS.relaxed,
  Rh: HANDS.relaxed,
  Lt: [0.1, 0, 0.02],
  Rt: [-0.1, 0, -0.02],
  Ly: [14, 0],
  Ry: [-14, 0],
  Lk: [0.15, 0, 1],
  Rk: [-0.15, 0, 1],
};
const fix = (p) => {
  const o = { ...p };
  for (const k of ["Lh", "Rh"]) if (typeof o[k] === "string") o[k] = HANDS[o[k]];
  return o;
};
export const pose = (...ps) => Object.assign({}, STAND, ...ps.map(fix));
const PARTS = Object.keys(STAND);
export function mixPose(a, b, k) {
  const o = {};
  for (const q in STAND) o[q] = a[q].map((v, i) => lerp(v, b[q][i], k));
  return o;
}

// the triangles of g that lie wholly above height y and within x of the middle
const above = (g, y, x = 9) => {
  const P = g.attributes.position,
    ix = [];
  for (let i = 0; i < g.index.count; i += 3) {
    const t = [0, 1, 2].map((k) => g.index.getX(i + k));
    if (t.every((j) => P.getY(j) > y && Math.abs(P.getX(j)) < x)) ix.push(...t);
  }
  return ix;
};
export async function loadVRM(url) {
  const L = new GLTFLoader();
  L.register((p) => new VRMLoaderPlugin(p));
  const g = await L.loadAsync(url),
    v = g.userData.vrm;
  // VRoid writes the names of the face's morphs on the primitive, where three.js does not look: without this list every part of the face is a number
  v.faceNames = g.parser.json.meshes.flatMap((m) => [m, ...m.primitives]).find((m) => m.extras?.targetNames)?.extras.targetNames;
  return v;
}

export class Char extends Garments {
  static async make(url, spec) {
    return new Char(await loadVRM(url), spec);
  }
  constructor(vrm, spec) {
    super();
    this.vrm = vrm;
    this.spec = spec;
    this.root = new THREE.Group();
    this.root.add(vrm.scene);
    vrm.scene.rotation.y = Math.PI;
    this.world = new THREE.Group();
    this.sims = [];
    this.H = vrm.humanoid;
    this.h = vrm.expressionManager;
    this.J = {};
    this.root.updateMatrixWorld(true);
    for (const b of [
      "hips",
      "spine",
      "chest",
      "upperChest",
      "neck",
      "head",
      "leftUpperArm",
      "leftLowerArm",
      "leftHand",
      "leftUpperLeg",
      "leftLowerLeg",
      "leftFoot",
      "rightUpperArm",
      "rightLowerArm",
      "rightHand",
      "rightUpperLeg",
      "rightLowerLeg",
      "rightFoot",
    ])
      this.J[b] = this.H.getRawBoneNode(b);
    // rest joints in the mesh's own frame (faces -z, own left at -x)
    this.rest = {};
    const inv = vrm.scene.matrixWorld.clone().invert();
    for (const b in this.J) this.rest[b] = this.J[b].getWorldPosition(V()).applyMatrix4(inv);
    vrm.scene.traverse((o) => {
      if (o.isMesh) o.frustumCulled = false;
    });
    if (spec.age || spec.narrow || spec.browTilt || spec.jaw || spec.eye) this.grow(spec.age || 0);
    this.dress();
    if (spec.scale) this.root.scale.setScalar(spec.scale);
  }
  // grow: an older face from a young one: narrower eyes, a longer jaw and chin, leaner cheeks (k 0 to 1.5)
  grow(k) {
    const eye = this.H.getRawBoneNode("leftEye")?.getWorldPosition(V()).y;
    if (!eye) return;
    const E = 0.02,
      sq = 1 - 0.16 * k - (this.spec.narrow || 0),
      { jaw = 0, eye: small = 0 } = this.spec, // jaw > 0: a squarer jaw; eye > 0: smaller eyes, for a face nearer to life
      ex = Math.abs(this.H.getRawBoneNode("leftEye").getWorldPosition(V()).x),
      tilt = this.spec.browTilt || 0, // > 0: the brows come down toward the nose
      done = new Set();
    this.vrm.scene.traverse((o) => {
      if (!o.isMesh || !/Face|Eye|Mouth/.test([].concat(o.material)[0].name)) return;
      const P = o.geometry.attributes.position;
      if (done.has(P)) return;
      done.add(P);
      // the face's parts may share one set of points, so the brows are found by the triangles that draw them
      const brows = new Set();
      this.vrm.scene.traverse((q) => {
        if (!q.isMesh || q.geometry.attributes.position !== P || !/Brow/.test([].concat(q.material)[0].name)) return;
        for (let k = 0; k < q.geometry.index.count; k++) brows.add(q.geometry.index.getX(k));
      });
      for (let i = 0; i < P.count; i++) {
        if (brows.has(i)) P.setY(i, P.getY(i) + tilt * (Math.abs(P.getX(i)) - 0.034) - 0.004 * Math.min(1, tilt * 4));
        if (small) {
          const x = Math.abs(P.getX(i)) - ex,
            y = P.getY(i) - eye,
            f = small * (1 - smooth(0.02, 0.036, Math.hypot(x, y)));
          P.setX(i, P.getX(i) - Math.sign(P.getX(i)) * x * f);
          P.setY(i, P.getY(i) - y * f);
        }
        const d = P.getY(i) - eye,
          y = d > 0.06 ? d : d > E ? lerp(E * sq, 0.06, (d - E) / (0.06 - E)) : d > -E ? d * sq : -E * sq + (d + E) * (1 + 0.17 * k);
        P.setY(i, eye + y);
        P.setX(i, P.getX(i) * (1 - 0.075 * k * clamp((-d - 0.015) / 0.06) + jaw * smooth(-0.03, -0.075, d)));
      }
      P.needsUpdate = true;
    });
  }
  mats(re) {
    const out = [];
    this.vrm.scene.traverse((o) => {
      if (o.isMesh) for (const m of [].concat(o.material)) if (re.test(m.name)) out.push(m);
    });
    return [...new Set(out)];
  }
  dress() {
    const S = this.spec,
      vs = this.vrm.scene,
      r = this.rest;
    let body = null;
    const tris = [];
    const hide = new RegExp("CLOTH|" + (S.bald ? "HairBack" : "CLOTH") + (S.hide ? "|" + S.hide : ""));
    this.hairs = [];
    vs.traverse((o) => {
      if (!o.isMesh) return;
      const n = [].concat(o.material)[0].name;
      if (hide.test(n)) {
        o.visible = false;
        return;
      }
      if (/Body_00_SKIN/.test(n)) {
        body ||= o;
        const ix = o.geometry.index,
          dr = o.geometry.drawRange,
          g = o.geometry.groups[0] || { start: 0, count: ix.count };
        for (let i = g.start; i < g.start + g.count; i++) tris.push(ix.getX(i));
        this.skins = [...(this.skins || []), o];
      }
      if (/HAIR/.test(n)) this.hairs.push(o);
    });
    if (S.dropHair)
      this.hairs.forEach((o, i) => {
        o.geometry.computeBoundingBox();
        if (S.dropHair(o, i)) o.visible = false;
      });
    this.body = body;
    const P = (this.BP = body.geometry.attributes.position),
      c = V(),
      t = [V(), V(), V()];
    const part = (f) => {
      const out = [];
      for (let i = 0; i < tris.length; i += 3) {
        c.set(0, 0, 0);
        for (let k = 0; k < 3; k++) c.add(t[k].fromBufferAttribute(P, tris[i + k]));
        c.multiplyScalar(1 / 3);
        if (f(c, t)) out.push(tris[i], tris[i + 1], tris[i + 2]);
      }
      return out;
    };
    const hipY = r.hips.y,
      neckY = r.neck.y,
      wristX = Math.abs(r.leftHand.x),
      shX = Math.abs(r.leftUpperArm.x),
      ankY = r.leftFoot.y;
    this.dim = { hipY, neckY, wristX, shX, ankY };
    const arm = (q) => Math.abs(q.x) > shX + 0.02 && q.y > hipY + 0.2;
    // skin that stays: head, neck, hands; bareArm (0 shoulder to 1 wrist) leaves a short sleeve's arm bare
    const { bareArm, bareLeg = 0 } = S.outfit;
    const keepSkin = part((q) =>
      arm(q) ? Math.abs(q.x) > (bareArm == null ? wristX - 0.085 : lerp(shX, wristX, bareArm)) : q.y > neckY - 0.045 && Math.abs(q.x) < (q.y < neckY + 0.02 ? 0.056 : 0.12),
    );
    this.skins.forEach((o, i) => {
      if (i) o.visible = false;
    });
    const sk = this.shell(keepSkin, () => 0, null);
    body.visible = false;
    const sm = body.material;
    sk.material = Array.isArray(sm) ? sm[0] : sm;
    this.skinMesh = sk;
    vs.add(sk);
    const O = S.outfit,
      robe = this.cloth("torso", 5, O.torsoMap),
      wrap = part((q) => (arm(q) ? Math.abs(q.x) < wristX - 0.01 : q.y > hipY - 0.1 && q.y < neckY + 0.004));
    this.trunk = new THREE.Mesh(
      this.shell(
        part((q) => !arm(q)),
        () => 0,
      ).geometry,
      new THREE.MeshBasicMaterial({ side: THREE.DoubleSide }),
    );
    this.torso = this.shell(
      wrap,
      (p) => (Math.abs(p.x) > shX ? 0.012 + 0.012 * clamp((Math.abs(p.x) - shX) / 0.1) : 0.011 + (O.bulk || 0)),
      robe,
      Object.assign((p) => (p.y < hipY + 0.02 ? 0.006 : 0), { top: neckY - 0.012 }),
    );
    this.relax(this.torso.geometry, O.relax ?? 14, O.bulk || 0);
    this.flatUV(this.torso.geometry);
    this.probe = new THREE.Mesh(this.torso.geometry.clone(), new THREE.MeshBasicMaterial({ side: THREE.DoubleSide }));
    this.ray = new THREE.Raycaster(); // the whole trunk: vee() takes the V out of the robe
    // the belt and skirt were measured on the whole trunk; what is drawn stops under the belt, or it shows through the skirt
    // under a gathered sleeve there is no second arm of robe cloth to poke through it
    this.torso.geometry.setIndex(above(this.torso.geometry, hipY + (O.waist ?? 0.1) - 0.045, O.sleeve?.puff ? lerp(shX, wristX, 0.16) : 9));
    this.vee(this.torso.geometry, O);
    vs.add(inked(this.torso, O.ink));
    const legs = part((q) => !arm(q) && q.y <= hipY - 0.02 && q.y > Math.max(ankY - 0.03, bareLeg - 0.02));
    vs.add(
      inked(
        this.shell(
          legs,
          (p) =>
            0.012 * clamp((hipY - 0.12 - p.y) / 0.1) -
            0.004 * clamp((p.y - hipY + 0.2) / 0.1) +
            0.02 * clamp((0.32 - p.y) / 0.2) * clamp((p.y - 0.05) / 0.1),
          toon(O.pants || { color: "#e8e6e0", shade: "#9aa0c0" }),
        ),
        O.ink,
      ),
    );
    // a bare shin is painted, not taken from the base: its skin has socks drawn on
    if (bareLeg) vs.add(inked(this.shell(part((q) => !arm(q) && q.y < bareLeg + 0.03 && q.y > 0.02), () => 0.001, toon(O.shin || { color: "#f6cfb6", shade: S.skinShade || "#d79a88" })), O.ink));
    const feet = part((q) => q.y <= (O.bootTop ?? ankY + 0.09) && !arm(q));
    vs.add(
      inked(
        this.shell(feet, () => 0.013, toon(O.boots || { color: "#23222c", shade: "#12111a" })),
        O.ink,
      ),
    );
    if (O.collar !== false) this.collars(O);
    this.belt(O);
    this.skirt(O);
    this.sleeves(O);
    this.bracers(O);
    this.sash(O);
    if (S.locks) this.addLocks(S.locks);
    for (const m of [sk.material, ...this.mats(/FACE|SKIN/)])
      if (m.shadeColorFactor && !m.isOutline && S.skinShade) m.shadeColorFactor = col(S.skinShade);
    this.recolours(S);
    this.draw(S);
  }
  // draw: how the face and hair take light (cel.js)
  draw(S) {
    const c = this.rest.head.clone().add(V(0, 0.07, 0.0)),
      done = new Set();
    this.fringe = [];
    this.vrm.scene.traverse((o) => {
      if (!o.isMesh || !o.visible) return;
      const m = [].concat(o.material)[0];
      if (/Face_00_SKIN/.test(m.name) && !done.has(o.geometry.attributes.normal)) {
        done.add(o.geometry.attributes.normal);
        flatFace(o.geometry, c, S.flat ?? 0.6);
      }
    });
    for (const m of this.mats(/FACE|SKIN/))
      if (!m.isOutline && m.shadingToonyFactor != null) {
        m.shadingToonyFactor = 0.97;
        m.shadingShiftFactor = /Face/.test(m.name) ? 0.12 : -0.02;
        if (/Face_00_SKIN/.test(m.name)) markFace(m);
      }
    // the base's own soft rim and matcap burn white under bloom: the light behind is edge()'s hard one
    for (const m of this.mats(/./)) {
      if (m.isOutline || !m.parametricRimColorFactor) continue;
      m.parametricRimColorFactor = col("#000");
      if (m.matcapFactor) m.matcapFactor = col("#000");
      if (/SKIN|HAIR/.test(m.name)) edge(m, /SKIN/.test(m.name) ? 0.7 : 0.45, 1.3);
      else if (/EYE|FACE/.test(m.name)) edge(m, 0, 1.3);
    }
    for (const m of this.mats(/HAIR/)) if (!m.isOutline) shine(m, { center: c, color: S.hair?.shine });
    for (const o of this.hairs) {
      if (!o.visible) continue;
      const m = fringeMat(S.fringe || "#c9a0b4"),
        k = new THREE.SkinnedMesh(o.geometry, m);
      k.bind(o.skeleton, o.bindMatrix);
      k.frustumCulled = false;
      k.renderOrder = 5;
      o.parent.add(k);
      this.fringe.push(m);
    }
  }
  // what throws and takes a shadow. The face takes none from the map: only its fringe's (cel.js)
  shadows() {
    const go = (r) =>
      r.traverse((o) => {
        const m = o.isMesh && [].concat(o.material)[0];
        if (!m || m.side === THREE.BackSide || m.isOutline || m.isShaderMaterial === undefined || m.blending !== THREE.NormalBlending) return;
        o.castShadow = !/Eye|Brow|Mouth/.test(m.name);
        o.receiveShadow = !/FACE|Face|Eye/.test(m.name);
      });
    go(this.root);
    go(this.world);
  }
  recolours(S) {
    const swap = (re, stops, extra) => {
      const seen = new Map();
      for (const m of this.mats(re)) {
        if (!m.map) continue;
        const k = m.map.uuid;
        if (!seen.has(k)) seen.set(k, recolour(m.map, stops, extra));
        m.map = seen.get(k);
        if (m.shadeMultiplyTexture) m.shadeMultiplyTexture = seen.get(k);
        m.needsUpdate = true;
      }
    };
    if (S.hair) {
      swap(/HAIR/, S.hair.stops);
      for (const m of this.mats(/HAIR/))
        if (!m.isOutline) {
          m.color = col("#fff");
          m.shadeColorFactor = col(S.hair.shade || "#8a86b0");
          m.shadingToonyFactor = 0.9;
        }
    }
    if (S.iris) swap(/EyeIris/, S.iris);
    if (S.browW) this.brows(S.browW);
    if (S.browDraw) drawBrows(this.mats(/FaceBrow/), S.browDraw);
    if (S.brow) swap(/FaceBrow/, S.brow);
    if (S.lash) swap(/Eyelash|Eyeline/, S.lash);
    if (S.face) swap(/Face_00_SKIN/, null, S.face);
  }
  // brows(px): the brow texture printed again a few pixels up and down: one heavy stroke in place of a hair-thin line
  brows(px) {
    const seen = new Map();
    for (const m of this.mats(/FaceBrow/)) {
      if (!m.map) continue;
      if (!seen.has(m.map.uuid)) {
        const im = m.map.image;
        seen.set(
          m.map.uuid,
          draw(im.width, im.height, (x) => { for (let d = -px; d <= px; d += 1) x.drawImage(im, d * 0.4, d); }, m.map.flipY),
        );
      }
      m.map = m.shadeMultiplyTexture = seen.get(m.map.uuid);
      m.needsUpdate = true;
    }
  }
  // shell(tris, offset, mat, inset): the body's own triangles pushed out along their normals: a garment that already follows every joint
  shell(tris, off, mat, inset) {
    const g0 = this.body.geometry,
      map = new Map(),
      ix = [];
    for (const i of tris) {
      if (!map.has(i)) map.set(i, map.size);
      ix.push(map.get(i));
    }
    const n = map.size,
      g = new THREE.BufferGeometry(),
      A = {};
    for (const k of ["position", "normal", "uv", "skinIndex", "skinWeight"]) {
      const s = g0.attributes[k],
        a = new (k === "skinIndex" ? Uint16Array : Float32Array)(n * s.itemSize);
      for (const [i, j] of map) for (let c = 0; c < s.itemSize; c++) a[j * s.itemSize + c] = s.getComponent(i, c);
      g.setAttribute(k, (A[k] = new THREE.BufferAttribute(a, s.itemSize)));
    }
    const p = V(),
      q = V();
    for (let i = 0; i < n; i++) {
      p.fromBufferAttribute(A.position, i);
      q.fromBufferAttribute(A.normal, i);
      p.addScaledVector(q, off(p) - (inset ? inset(p) : 0));
      A.position.setXYZ(i, p.x, p.y, p.z);
    }
    if (mat && mat.map) this.flatUV(g);
    if (inset && inset.top)
      for (let i = 0; i < n; i++) if (A.position.getY(i) > inset.top && Math.abs(A.position.getX(i)) < 0.09) A.position.setY(i, inset.top);
    g.setIndex(ix);
    const m = new THREE.SkinnedMesh(g, mat || new THREE.MeshBasicMaterial());
    m.bind(this.body.skeleton, this.body.bindMatrix);
    m.frustumCulled = false;
    return m;
  }
  // the painted cloth is laid on from the front; again after relax(), or its folds crack along the triangles that moved
  flatUV(g) {
    const P = g.attributes.position,
      y0 = this.dim.hipY - 0.1,
      y1 = this.dim.neckY + 0.05;
    for (let i = 0; i < P.count; i++) g.attributes.uv.setXY(i, 0.5 - P.getX(i) / 0.62, (P.getY(i) - y0) / (y1 - y0));
  }
  // relax: a garment bridges the body's hollows, so the trunk is smoothed (seam copies move together) and let out a little
  relax(g, n, bulk) {
    const P = g.attributes.position,
      key = new Map(),
      id = [],
      v = V(),
      sh = this.dim.shX,
      pts = [],
      nb = [];
    for (let i = 0; i < P.count; i++) {
      v.fromBufferAttribute(P, i);
      const k = v
        .toArray()
        .map((q) => Math.round(q * 5e3))
        .join();
      if (!key.has(k)) {
        key.set(k, pts.length);
        pts.push(v.clone());
        nb.push(new Set());
      }
      id.push(key.get(k));
    }
    const ix = g.index,
      edge = new Map();
    for (let i = 0; i < ix.count; i += 3)
      for (let k = 0; k < 3; k++) {
        const a = id[ix.getX(i + k)],
          b = id[ix.getX(i + ((k + 1) % 3))];
        nb[a].add(b);
        nb[b].add(a);
        const e = Math.min(a, b) + "_" + Math.max(a, b);
        edge.set(e, (edge.get(e) || 0) + 1);
      }
    const rim = new Set();
    for (const [e, c] of edge) if (c === 1) e.split("_").forEach((q) => rim.add(+q));
    const w = pts.map((p, i) => (rim.has(i) ? 0 : 0.6 * (1 - clamp((Math.abs(p.x) - sh + 0.02) / 0.1) * 0.7)));
    for (let it = 0; it < n; it++) {
      const q = pts.map((p, i) => {
        if (!w[i]) return p;
        const m = V();
        nb[i].forEach((j) => m.add(pts[j]));
        return p.clone().lerp(m.multiplyScalar(1 / nb[i].size), w[i]);
      });
      q.forEach((p, i) => pts[i].copy(p));
    }
    id.forEach((k, i) => P.setXYZ(i, pts[k].x, pts[k].y, pts[k].z));
    g.computeVertexNormals();
    const N = g.attributes.normal,
      sum = pts.map(() => V());
    id.forEach((k, i) => sum[k].add(v.fromBufferAttribute(N, i)));
    id.forEach((k, i) => {
      const q = sum[k].clone().normalize();
      N.setXYZ(i, q.x, q.y, q.z);
      const o = 0.006 + bulk;
      P.setXYZ(i, P.getX(i) + q.x * o, P.getY(i) + q.y * o, P.getZ(i) + q.z * o);
    });
  }
  addLocks(fn) {
    const L = fn(this.rest, this);
    for (const q of L) {
      if (q.cap) {
        const m = new THREE.Mesh(q.cap, shine(toon({ color: q.color, shade: q.shade }), { center: V(0, 0.07, 0), color: this.spec.hair?.shine }));
        this.attach("head", inked(m, this.spec.outfit.ink));
        continue;
      }
      const s = new Strands({
        bone: this.J[q.bone || "head"],
        mat: q.mat || toon({ color: q.color, shade: q.shade, toony: 0.9, rim: q.rim, map: q.map }),
        ink: this.spec.outfit.ink,
        mass: q.mass ?? 0.7,
        clump: q.clump,
        locks: q.locks.map((l) => {
          const o = this.rest[q.bone || "head"];
          return { ...l, at: l.at.clone().sub(o), path: l.path && l.path.map((p) => p.clone().sub(o)) };
        }),
      });
      s.caps = q.caps || "upper";
      if (!q.mat) shine(s.mesh.material, { color: q.shine ?? this.spec.hair?.shine, at: q.at });
      this.sims.push(s);
      this.world.add(s.mesh);
    }
  }
  // skull(d): how far the head's surface is from its centre in direction d (mesh frame: -z is the face); near = how narrow a cone it looks down
  skull(d, near = 0.975) {
    if (!this.headPts) {
      this.headC = this.rest.head.clone().add(V(0, 0.095, 0));
      this.headPts = [];
      const v = V(),
        take = (g) => {
          const P = g.attributes.position;
          for (let i = 0; i < P.count; i++) {
            v.fromBufferAttribute(P, i).sub(this.headC);
            if (v.y > -0.12 && v.length() < 0.2) this.headPts.push(v.clone());
          }
        };
      take(this.body.geometry);
      this.vrm.scene.traverse((o) => {
        if (o.isMesh && [].concat(o.material)[0].name.includes("Face_00_SKIN")) take(o.geometry);
      });
    }
    let r = 0;
    for (const p of this.headPts) {
      const L = p.length();
      if (p.dot(d) / L > near && L > r) r = L;
    }
    return r || (near > 0.975 ? this.skull(d) : 0.1);
  }
  attach(bone, obj, at = [0, 0, 0], rot = [0, 0, 0]) {
    const g = new THREE.Group();
    g.position.set(...at);
    g.rotation.set(...rot.map(rad));
    g.add(obj);
    this.J[bone].add(g);
    return g;
  }

  // ---- posing
  bone(n) {
    return this.H.getNormalizedBoneNode(n);
  }
  setE(n, e) {
    const b = this.bone(n);
    if (!b) return;
    const q = new THREE.Quaternion().setFromEuler(new THREE.Euler(rad(e[0]), rad(e[1]), rad(e[2] || 0), "YXZ"));
    b.quaternion.set(-q.x, q.y, -q.z, q.w);
  }
  dirW(v) {
    return V(...v).transformDirection(this.root.matrixWorld);
  }
  aim(b, dirW, hingeW, r, h) {
    // turn bone b so that its rest direction r points along dirW and its rest hinge h along hingeW
    const X = dirW.clone().normalize(),
      Z = V().crossVectors(X, hingeW).normalize(),
      Y = V().crossVectors(Z, X).normalize(),
      A = new THREE.Matrix4().makeBasis(X, Y, Z),
      z = V().crossVectors(r, h).normalize(),
      B = new THREE.Matrix4().makeBasis(r, V().crossVectors(z, r), z);
    const q = new THREE.Quaternion().setFromRotationMatrix(A.multiply(B.transpose())),
      p = b.parent.getWorldQuaternion(new THREE.Quaternion()).invert();
    b.quaternion.copy(p.multiply(q));
    b.updateMatrixWorld(true);
  }
  limb(up, lo, target, pole, r, h) {
    const U = this.bone(up),
      L = this.bone(lo),
      A = U.getWorldPosition(V()),
      l1 = L.getWorldPosition(V()).distanceTo(A),
      end = L.children[0].getWorldPosition(V()),
      l2 = end.distanceTo(L.getWorldPosition(V())),
      d = target.clone().sub(A),
      D = clamp(d.length(), 0.05, (l1 + l2) * 0.999);
    d.normalize();
    const ca = clamp((l1 * l1 + D * D - l2 * l2) / (2 * l1 * D), -1, 1),
      pl = pole.clone().addScaledVector(d, -pole.dot(d)).normalize(),
      K = A.clone()
        .addScaledVector(d, l1 * ca)
        .addScaledVector(pl, l1 * Math.sqrt(1 - ca * ca)),
      hinge = V().crossVectors(pl, d).normalize(),
      T = A.clone().addScaledVector(d, D);
    this.aim(U, K.clone().sub(A), hinge, r, h);
    this.aim(L, T.clone().sub(K), hinge, r, h);
  }
  apply(p, t = 0) {
    const br = this.breath === 0 ? 0 : Math.sin(t * 2.1 + (this.spec.seed || 0)) * (this.breath ?? 1),
      hipN = this.bone("hips");
    this.hip0 ||= hipN.position.clone();
    hipN.position.set(this.hip0.x - p.hips[0], this.hip0.y + p.hips[1] + br * 0.0015, this.hip0.z - p.hips[2]);
    this.setE("hips", p.turn);
    this.setE("spine", p.spine);
    this.setE(
      "chest",
      p.chest.map((v, i) => v * 0.5 + (i ? 0 : -br * 0.6)),
    );
    this.setE(
      "upperChest",
      p.chest.map((v) => v * 0.5),
    );
    this.setE("neck", p.neck);
    this.setE("head", [p.head[0] + br * 0.4, p.head[1], p.head[2]]);
    this.root.updateMatrixWorld(true);
    for (const [S, side, s] of [
      ["L", "left", 1],
      ["R", "right", -1],
    ]) {
      const r = V(-s, 0, 0),
        h = V(0, -s, 0),
        U = this.bone(side + "UpperArm"),
        A = U.getWorldPosition(V()),
        len = (this.armLen ||=
          this.rest.leftUpperArm.distanceTo(this.rest.leftLowerArm) + this.rest.leftLowerArm.distanceTo(this.rest.leftHand)),
        k = len * this.root.scale.x;
      this.setE(side + "Shoulder", [0, 0, s * clamp((p[S][1] + 0.1) * 22, 0, 22)]);
      this.root.updateMatrixWorld(true);
      U.getWorldPosition(A);
      this.limb(
        side + "UpperArm",
        side + "LowerArm",
        A.clone().add(this.dirW(p[S]).multiplyScalar(k * Math.hypot(...p[S]))),
        this.dirW(p[S + "e"]),
        r,
        h,
      );
      this.aim(this.bone(side + "Hand"), this.dirW(p[S + "f"]), this.dirW(p[S + "p"]), r, V(0, -1, 0));
      const cur = p[S + "h"];
      FINGERS.forEach((f, i) =>
        [
          ["Proximal", 78],
          ["Intermediate", 95],
          ["Distal", 60],
        ].forEach(([j, m]) => this.setE(side + f + j, [0, 0, -s * m * cur[i]])),
      );
      // the thumb folds toward the fingers and under the palm; even at rest it lies along the hand (straight out it reads as a thumbs-up)
      const th = cur[4];
      this.setE(side + "ThumbMetacarpal", [-6 - 24 * th, s * (16 + 14 * th), 0]);
      this.setE(side + "ThumbProximal", [-10 * th, s * (8 + 34 * th), 0]);
      this.setE(side + "ThumbDistal", [0, s * (6 + 50 * th), 0]);
      const ft = p[S + "t"],
        ank = this.rest.leftFoot.y,
        yaw = rad(p[S + "y"][0]),
        pit = rad(p[S + "y"][1]),
        foot = V(ft[0], ft[1] + ank, ft[2]).applyMatrix4(this.root.matrixWorld);
      this.limb(side + "UpperLeg", side + "LowerLeg", foot, this.dirW(p[S + "k"]), V(0, -1, 0), V(-1, 0, 0));
      const fb = this.bone(side + "Foot"),
        q = this.root
          .getWorldQuaternion(new THREE.Quaternion())
          .multiply(new THREE.Quaternion().setFromEuler(new THREE.Euler(pit, yaw + Math.PI, 0, "YXZ")));
      fb.quaternion.copy(fb.parent.getWorldQuaternion(new THREE.Quaternion()).invert().multiply(q));
    }
    if (this.vrm.lookAt) {
      this.vrm.lookAt.target = null;
      this.vrm.lookAt.yaw = p.gaze[0];
      this.vrm.lookAt.pitch = p.gaze[1];
    }
  }
  // expressions by VRM name (blink, aa, angry…), or one part of the face by its VRoid morph: BRW_Angry, EYE_Angry, MTH_Down…
  face(o) {
    this.part = {};
    for (const e of this.h.expressions) this.h.setValue(e.expressionName, 0);
    for (const k in o)
      if (/^[A-Z]+_/.test(k)) this.part[k] = o[k];
      else this.h.setValue(k, o[k]);
  }
  parts() {
    if (!this.morphs) {
      this.morphs = [];
      this.on = [];
      this.vrm.scene.traverse((m) => {
        for (const k in m.morphTargetDictionary || {})
          this.morphs.push([(this.vrm.faceNames?.[k] || k).split("Fcl_")[1], m.morphTargetInfluences, m.morphTargetDictionary[k]]);
      });
    }
    for (const n in this.part) if (!this.morphs.some(([m]) => m === n)) throw new Error(`no part of this face is called ${n}: ${[...new Set(this.morphs.map(([m]) => m))].join(" ")}`);
    for (const [, I, i] of this.on) I[i] = 0;
    this.on = this.morphs.filter(([n]) => this.part[n]);
    for (const [n, I, i] of this.on) I[i] = this.part[n];
  }
  capsules() {
    const w = (b) => this.J[b].getWorldPosition(V()),
      k = this.root.scale.x,
      C = (a, b, r, r2) => ({ a, b, r: r * k, r2: (r2 ?? r) * k }),
      out = {};
    const hp = w("hips"),
      ch = w("upperChest"),
      nk = w("neck"),
      hd = w("head"),
      up = V(0, 0.09 * k, 0).applyQuaternion(this.J.head.getWorldQuaternion(new THREE.Quaternion()));
    const toe = (s) => V(0, -0.05 * k, -0.15 * k).applyQuaternion(this.J[s + "Foot"].getWorldQuaternion(new THREE.Quaternion())).add(w(s + "Foot"));
    const L = (s) => [C(w(s + "UpperLeg"), w(s + "LowerLeg"), 0.08, 0.085), C(w(s + "LowerLeg"), w(s + "Foot"), 0.09, 0.09), C(w(s + "Foot"), toe(s), 0.085, 0.06)];
    out.legs = [...L("left"), ...L("right"), C(hp.clone().sub(V(0, 0.1 * k, 0)), hp.clone().add(V(0, 0.03 * k, 0)), 0.142, 0.118)];
    for (const s of SIDES)
      out[s + "Arm"] = [C(w(s + "UpperArm"), w(s + "LowerArm"), 0.05, 0.046), C(w(s + "LowerArm"), w(s + "Hand"), 0.046, 0.036)];
    const torso = [C(hp, ch, 0.125, 0.125), C(ch, nk, 0.12, 0.075), C(w("leftUpperArm"), w("rightUpperArm"), 0.07)];
    out.upper = [...torso, C(hd.clone().add(up), hd.clone().addScaledVector(up, 0.9), 0.098), ...out.leftArm, ...out.rightArm];
    out.skirt = [C(hp, hp.clone().add(V(0, 0.1, 0)), 0.15), ...out.legs.map((c) => ({ ...c, r: c.r + 0.04, r2: c.r2 + 0.04 }))];
    out.none = [];
    return out;
  }
  // act: {keys: [[t, pose, dur?, ease?]], expr(t) -> {expr: v}, move(t) -> {at, yaw}, life, over(p, t) -> pose}; a key's pose is reached dur s after t
  poseAt(t) {
    const p = alive(blendKeys(this.keys, t, PARTS), t, this.spec.seed || 1, this.life ?? 1);
    return this.over ? this.over(p, t) : p;
  }
  place(t) {
    const m = this.move ? this.move(t) : null;
    if (m) {
      if (m.at) this.root.position.set(...m.at);
      if (m.yaw != null) this.root.rotation.y = rad(m.yaw);
      if (m.pitch != null) this.root.rotation.x = rad(m.pitch);
    }
  }
  step(t, dt) {
    this.place(t);
    this.root.updateMatrixWorld(true);
    this.apply(this.poseAt(t), t);
    this.face(this.expr ? this.expr(t) : {});
    this.vrm.update(dt);
    this.parts();
    this.root.updateMatrixWorld(true);
    const C = this.capsules();
    for (const s of this.sims) {
      s.step(dt, t, C[s.caps]);
      s.write();
    }
  }
  warm(t0 = 0, sec = 1.6) {
    // from the T-pose into the first pose, then let the cloth settle
    const dt = 1 / 24,
      p1 = this.poseAt(t0),
      T = pose({ L: [0.98, 0, 0], Lf: [1, 0, 0], Lp: [0, -1, 0], R: [-0.98, 0, 0], Rf: [-1, 0, 0], Rp: [0, -1, 0] });
    this.place(t0);
    this.apply(T);
    this.vrm.update(0);
    this.root.updateMatrixWorld(true);
    this.vrm.springBoneManager?.reset();
    for (const s of this.sims) s.reset();
    const n = Math.round(sec / dt);
    for (let i = 0; i <= n; i++) {
      this.apply(mixPose(T, p1, clamp(i / (n * 0.5))), 0);
      this.vrm.update(dt);
      this.root.updateMatrixWorld(true);
      const C = this.capsules();
      for (const s of this.sims) s.step(dt, t0 - (n - i) * dt, C[s.caps]);
    }
    for (const s of this.sims) s.write();
  }
}
// natural blinks: half, shut, half; every 2-5 s from a seed
export function blink(t, seed = 1) {
  let s = 0.6 + hash(seed) * 1.8,
    i = 0;
  while (s < t - 0.3) s += 1.9 + hash(seed * 3.1 + ++i) * 3;
  const k = t - s;
  return k < 0 || k > 0.25 ? 0 : k < 0.042 ? 0.5 : k < 0.125 ? 1 : k < 0.17 ? 0.6 : 0.2;
}
