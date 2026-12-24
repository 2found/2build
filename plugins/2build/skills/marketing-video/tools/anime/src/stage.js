// stage.js: where things really are. A lens, a prop or a hand-over is set from a measured bone, never from a guess.
import * as THREE from "three";
// where a bone is (world space) once the pose at t is on the body: probe(hero, "rightHand", 0.8). Call it after keys and move are set
export function probe(c, bone, t = 0) {
  c.place(t);
  c.root.updateMatrixWorld(true);
  c.apply(c.poseAt(t), t);
  c.vrm.update(0);
  c.root.updateMatrixWorld(true);
  return c.J[bone].getWorldPosition(new THREE.Vector3());
}
// move the whole figure so that its fist (or any bone) lands on the point p
export function fistAt(c, p, t = 0, bone = "rightHand") {
  const m = c.move || (() => ({ at: [0, 0, 0], yaw: 0 })),
    h = probe(c, bone, t),
    d = [p[0] - h.x, p[1] - h.y, p[2] - h.z];
  c.move = (u) => {
    const q = m(u);
    return { ...q, at: (q.at || [0, 0, 0]).map((v, i) => v + d[i]) };
  };
  c.place(t);
  return c;
}
// the silhouette of a dressed figure as one flat shape, taken from its settled cloth: a shadow that grows, a giant against the light.
// Call it in the first update (the cloth has settled by then), then hide c.root and c.world. back: true presses it onto a wall
export function cutout(c, color, back = false) {
  const P = [],
    v = new THREE.Vector3(),
    o0 = c.root.position;
  for (const r of [c.root, c.world]) {
    r.updateMatrixWorld(true);
    r.traverse((o) => {
      if (!o.isMesh || o.isInstancedMesh || !o.geometry.attributes.position) return;
      for (let p = o; p; p = p.parent) if (!p.visible) return;
      const m = [].concat(o.material)[0];
      if (m.isOutline || m.side === THREE.BackSide) return;
      const ix = o.geometry.index,
        at = o.geometry.attributes.position,
        n = ix ? ix.count : at.count;
      for (let i = 0; i < n; i++) {
        const j = ix ? ix.getX(i) : i;
        if (o.isSkinnedMesh) o.getVertexPosition(j, v);
        else v.fromBufferAttribute(at, j);
        v.applyMatrix4(o.matrixWorld);
        P.push(v.x - o0.x, v.y - o0.y, back ? 0 : v.z - o0.z);
      }
    });
  }
  const g = new THREE.BufferGeometry();
  g.setAttribute("position", new THREE.Float32BufferAttribute(P, 3));
  const s = new THREE.Mesh(g, new THREE.MeshBasicMaterial({ color, side: THREE.DoubleSide }));
  s.frustumCulled = false;
  return s;
}
