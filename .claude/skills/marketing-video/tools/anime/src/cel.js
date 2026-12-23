// cel.js: the two-tone drawing on top of MToon: hard shadows that figures cast on themselves, the fringe's shadow on the
// forehead, a clean face, and the jagged band of light an animator paints across black hair.
import { THREE, V } from "./lib.js";
import { col } from "./toon.js";
// patch(m, tag, fn): edit a material's shader after its own compile step
export function patch(m, tag, fn) {
  const a = m.onBeforeCompile,
    k = m.customProgramCacheKey;
  m.onBeforeCompile = (s, r) => {
    a.call(m, s, r);
    fn(s);
  };
  m.customProgramCacheKey = () => (k ? k.call(m) : "") + "|" + tag;
  m.needsUpdate = true;
  return m;
}
const put = (src, code) => {
  const i = src.lastIndexOf("gl_FragColor = vec4( col, diffuseColor.a );");
  if (i < 0) throw new Error("cel.js: MToon's shader has changed, no output line to patch");
  return src.slice(0, i) + code + "\n" + src.slice(i);
};
// shine(m, {center, color, at, width}): the band. Mesh hair reads its rest position round the skull, strands read their own length (uv.y)
export function shine(m, o = {}) {
  const U = {
    hairC: { value: o.center || V() },
    hairShine: { value: col(o.color ?? "#6f7fb4") },
    hairAt: { value: new THREE.Vector3(o.at ?? 0.62, o.width ?? 0.075, o.k ?? 1) },
  };
  const strand = !o.center;
  return patch(m, "shine" + strand, (s) => {
    Object.assign(s.uniforms, U);
    s.vertexShader = s.vertexShader
      .replace("void main() {", "varying vec3 vHairR;varying vec2 vHairU;\nvoid main() {\n vHairR = position; vHairU = uv;")
    s.fragmentShader = put(
      s.fragmentShader.replace(
        "void main() {",
        `varying vec3 vHairR;varying vec2 vHairU;uniform vec3 hairC,hairShine,hairAt;
        float hTri(float x){return abs(fract(x)-.5)*2.;}
        void main() {`,
      ),
      strand
        ? `{ float e=1.-vHairU.y,j=hTri(vHairU.x*37.)*.05;
             float b=smoothstep(hairAt.y+.012,hairAt.y,abs(e-hairAt.x*.35-j))*smoothstep(.25,.6,dot(normal,viewDir));
             col+=hairShine*b*.36*hairAt.z*min(reflectedLight.directSpecular,vec3(1.4)); }`
        : `{ vec3 q=normalize(vHairR-hairC);float el=asin(clamp(q.y,-1.,1.)),az=atan(q.x,-q.z);
             float j=(hTri(az*4.1)*.45+hTri(az*11.7+.3)*.35+hTri(az*29.+.1)*.2)*.2,lean=viewDir.y*.18;
             float d=el-hairAt.x-lean;float b=smoothstep(-j-.012,-j,d)*smoothstep(hairAt.y+.012-j*.4,hairAt.y-j*.4,d);
             b*=smoothstep(.28,.5,dot(normal,viewDir));
             b*=step(.16,hTri(az*3.3+.2)*.6+hTri(az*8.9)*.4);col+=hairShine*b*.42*hairAt.z*min(reflectedLight.directSpecular,vec3(1.4)); }`,
    );
  });
}
// edge(m, k): the thin hard line of light down the side away from the key. One light behind the figures, shared by every material
export const BACKLIGHT = { dir: { value: V(-1, 0.4, -0.4) }, color: { value: col("#9fc0ff") } };
// max: the most light the surface takes, so a lamp held to a face never burns the eyes out of it
export const edge = (m, k = 0.5, max = 1.6) =>
  patch(m, "edge", (s) => {
    Object.assign(s.uniforms, { edgeDir: BACKLIGHT.dir, edgeCol: BACKLIGHT.color, edgeK: { value: k }, edgeMax: { value: max } });
    s.fragmentShader = put(
      s.fragmentShader.replace("void main() {", "uniform vec3 edgeDir,edgeCol;uniform float edgeK,edgeMax;\nvoid main() {"),
      `col=min(col,diffuseColor.rgb*edgeMax);{ float r=1.-dot(normal,viewDir),l=dot(normal,edgeDir);col+=edgeCol*edgeK*smoothstep(.72,.76,r)*smoothstep(.3,.36,l); }`,
    );
  });
// flatFace: an animator lights a face as one simple form, so its normals lean toward a smooth ball around the head
export function flatFace(geo, c, k = 0.55) {
  const P = geo.attributes.position,
    N = geo.attributes.normal,
    p = V(),
    n = V();
  for (let i = 0; i < P.count; i++) {
    p.fromBufferAttribute(P, i).sub(c);
    p.y *= 0.55;
    n.fromBufferAttribute(N, i).lerp(p.normalize(), k).normalize();
    N.setXYZ(i, n.x, n.y, n.z);
  }
  N.needsUpdate = true;
}
// The fringe's shadow: the hair drawn once more, slid a little away from the light and only where the face has marked the stencil.
export const FACE_MARK = 1;
export function markFace(m) {
  Object.assign(m, { stencilWrite: true, stencilRef: FACE_MARK, stencilFunc: THREE.AlwaysStencilFunc, stencilZPass: THREE.ReplaceStencilOp });
}
export function fringeMat(tint) {
  const m = new THREE.ShaderMaterial({
    uniforms: { slide: { value: new THREE.Vector3(0, -0.012, 0.012) }, tint: { value: col(tint) } },
    vertexShader: `uniform vec3 slide;\n#include <common>\n#include <skinning_pars_vertex>\nvoid main(){\n#include <skinbase_vertex>\n#include <begin_vertex>\n#include <skinning_vertex>
      vec4 p=modelViewMatrix*vec4(transformed,1.);float z=length(modelMatrix[1].xyz);p.xy+=slide.xy*z;p.z+=slide.z*z;gl_Position=projectionMatrix*p;}`,
    fragmentShader: "uniform vec3 tint;void main(){gl_FragColor=vec4(tint,1.);}",
    side: THREE.DoubleSide,
    transparent: true,
    depthWrite: false,
    blending: THREE.CustomBlending,
    blendSrc: THREE.DstColorFactor,
    blendDst: THREE.ZeroFactor,
    stencilWrite: true,
    stencilRef: FACE_MARK,
    stencilFunc: THREE.EqualStencilFunc,
    stencilZPass: THREE.IncrementStencilOp, // each pixel is shaded once, however many locks cover it
  });
  return m;
}
// the slide follows the key light as the camera sees it
const L = V();
export function slideFringe(m, light, camera) {
  L.copy(light.position).sub(light.target.position).normalize().transformDirection(camera.matrixWorldInverse);
  m.uniforms.slide.value.set(-L.x * 0.012, -0.006 - Math.max(0, L.y) * 0.012, 0.012);
}
// Shadows: the key light's map is wrapped round the figures on screen every frame, so its edge stays as sharp as a drawn one
export class Shadows {
  constructor(R, scene, chars, o = {}) {
    this.o = o;
    this.chars = chars;
    scene.traverse((x) => {
      if (!this.key && x.isDirectionalLight) this.key = x;
    });
    if (!this.key || !chars.length || o.off) return;
    R.shadowMap.enabled = true;
    R.shadowMap.type = THREE.PCFShadowMap;
    const k = this.key;
    k.castShadow = true;
    k.shadow.mapSize.set(4096, 4096);
    k.shadow.radius = 1.2;
    k.shadow.intensity = o.intensity ?? 1;
    this.dir = k.position.clone().sub(k.target.position).normalize();
    scene.add(k.target);
    for (const c of chars) c.shadows?.();
  }
  fit(camera) {
    const k = this.key;
    // the light behind stands opposite the key, seen by the camera; a shot sets its colour or turns it off with shadow: {edge}
    if (k) {
      L.copy(this.dir || k.position).normalize().transformDirection(camera.matrixWorldInverse);
      BACKLIGHT.dir.value.set(-Math.sign(L.x || 1), 0.35, -0.25).normalize();
      BACKLIGHT.color.value.copy(col(this.o.edge ?? "#a9c4ff"));
    }
    if (!k?.castShadow) return;
    const f = new THREE.Frustum().setFromProjectionMatrix(
        new THREE.Matrix4().multiplyMatrices(camera.projectionMatrix, camera.matrixWorldInverse),
      ),
      B = new THREE.Box3(),
      s = new THREE.Sphere();
    for (const c of this.chars) {
      if (!c.root.visible) continue;
      const z = c.root.scale.x;
      s.set(c.root.getWorldPosition(V()).add(V(0, 0.9 * z, 0)), 1.15 * z);
      if (f.intersectsSphere(s)) B.union(s.getBoundingBox(new THREE.Box3()));
    }
    if (B.isEmpty()) return;
    const S = B.getBoundingSphere(new THREE.Sphere()),
      r = S.radius,
      q = k.shadow.camera;
    k.target.position.copy(S.center);
    k.position.copy(S.center).addScaledVector(this.dir, r * 2);
    k.target.updateMatrixWorld();
    k.updateMatrixWorld();
    Object.assign(q, { left: -r, right: r, top: r, bottom: -r, near: 0.01, far: r * 4 });
    q.updateProjectionMatrix();
    k.shadow.bias = -0.0006;
    k.shadow.normalBias = Math.max(0.006, (r / 4096) * 12);
    for (const c of this.chars) c.fringe?.forEach((m) => slideFringe(m, k, camera));
  }
}
