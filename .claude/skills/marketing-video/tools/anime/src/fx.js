// fx.js: what a sword does to the air: the sword, its trail, swarms, lightning, shock rings, the cage of light, drifting debris.
import { THREE, V, GLSL_NOISE, rng, lerp, clamp, hash, rad, noise1 } from "./lib.js";
import { toon, inked, col } from "./toon.js";
import { glow, softTex } from "./env.js";
const U = (o) => Object.fromEntries(Object.entries(o).map(([k, v]) => [k, { value: v }]));
const add = (o) => ({ transparent: true, depthWrite: false, blending: THREE.AdditiveBlending, side: THREE.DoubleSide, ...o });
export const hot = (c, k) => new THREE.Color(c).multiplyScalar(k);
// blade along +y, guard at the origin, grip below
export function bladeGeo(L = 0.72, W = 0.019, T = 0.006) {
  const g = new THREE.BufferGeometry(),
    y = [0, 0.02, L * 0.86, L * 0.95, L],
    w = [W, W, W * 0.82, W * 0.52, 0],
    p = [],
    ix = [];
  y.forEach((Y, i) => {
    for (const [a, b] of [
      [1, 0],
      [0, 1],
      [-1, 0],
      [0, -1],
    ])
      p.push(a * w[i], Y, b * T * (i === 4 ? 0 : 1));
  });
  for (let i = 0; i < 4; i++)
    for (let k = 0; k < 4; k++) {
      const a = i * 4 + k,
        b = i * 4 + ((k + 1) % 4);
      ix.push(a, b, a + 4, b, b + 4, a + 4);
    }
  g.setAttribute("position", new THREE.Float32BufferAttribute(p, 3));
  g.setIndex(ix);
  const n = g.toNonIndexed();
  n.computeVertexNormals();
  return n;
}
export function sword(o = {}) {
  const G = new THREE.Group(),
    L = o.len || 0.74,
    ink = { w: o.ink ?? 0.0012, color: "#0f1424" };
  const put = (g, m, y) => {
    const x = inked(new THREE.Mesh(g, m), ink);
    x.position.y = y;
    G.add(x);
    return x;
  };
  G.blade = put(
    bladeGeo(L, o.w || 0.018),
    toon({ color: o.steel || "#eef4ff", shade: o.steelShade || "#7f93c4", shift: 0.05, emissive: o.glow || "#000", glow: o.glowK ?? 1 }),
    0,
  );
  if (o.grip !== false) {
    put(new THREE.BoxGeometry(0.075, 0.018, 0.022), toon(o.guard || { color: "#d8b25a", shade: "#7a5a2a" }), -0.009);
    put(new THREE.CylinderGeometry(0.0105, 0.0115, 0.17, 10), toon(o.handle || { color: "#26364f", shade: "#121b30" }), -0.1);
    put(new THREE.SphereGeometry(0.0165, 12, 8), toon(o.guard || { color: "#d8b25a", shade: "#7a5a2a" }), -0.19);
  }
  if (o.aura) {
    const a = new THREE.Mesh(
      new THREE.PlaneGeometry(0.16 * (o.auraW || 1), L * 1.35),
      new THREE.MeshBasicMaterial(add({ map: softTex(), color: hot(o.aura, o.auraK ?? 1.2) })),
    );
    a.position.y = L * 0.5;
    G.add(a);
    const b = a.clone();
    b.rotation.y = Math.PI / 2;
    G.add(b);
    G.aura = a.material;
  }
  return G;
}
// ribbon: a trail behind a moving point; path(t) -> [x, y, z]
export function ribbon(o) {
  const n = o.n || 48,
    g = new THREE.BufferGeometry(),
    pos = new Float32Array(n * 6),
    k = new Float32Array(n * 4),
    ix = [];
  for (let i = 0; i < n; i++) {
    k.set([i / (n - 1), 0, i / (n - 1), 1], i * 4);
    if (i < n - 1) ix.push(i * 2, i * 2 + 1, i * 2 + 2, i * 2 + 1, i * 2 + 3, i * 2 + 2);
  }
  g.setAttribute("position", new THREE.BufferAttribute(pos, 3));
  g.setAttribute("uv", new THREE.BufferAttribute(k, 2));
  g.setIndex(ix);
  const m = new THREE.ShaderMaterial(
      add({
        uniforms: U({ c: hot(o.color || "#8fd0ff", o.k ?? 2), core: hot(o.core || "#ffffff", o.k ?? 2), a: 1, time: 0 }),
        vertexShader: "varying vec2 v;void main(){v=uv;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}",
        fragmentShader:
          GLSL_NOISE +
          "uniform vec3 c,core;uniform float a,time;varying vec2 v;void main(){float d=abs(v.y-.5)*2.;float w=1.-v.x;float e=smoothstep(1.,.2,d);float s=.65+.35*vn(vec2(v.x*30.+time*40.,v.y*9.));gl_FragColor=vec4((c*e*s+core*smoothstep(.32,.0,d))*w*w*a,1.);}",
      }),
    ),
    x = new THREE.Mesh(g, m);
  x.frustumCulled = false;
  x.u = m.uniforms;
  x.go = (t, cam) => {
    const P = [],
      T = V(),
      S = V();
    for (let i = 0; i < n; i++) P.push(V(...o.path(t - (i / (n - 1)) * (o.tail || 0.35))));
    for (let i = 0; i < n; i++) {
      T.copy(P[Math.max(0, i - 1)]).sub(P[Math.min(n - 1, i + 1)]);
      if (T.lengthSq() < 1e-10) T.set(0, 1e-5, 0);
      S.crossVectors(T, V().copy(cam.position).sub(P[i]))
        .normalize()
        .multiplyScalar((o.w || 0.05) * (1 - 0.7 * (i / n)));
      pos.set([P[i].x + S.x, P[i].y + S.y, P[i].z + S.z, P[i].x - S.x, P[i].y - S.y, P[i].z - S.z], i * 6);
    }
    g.attributes.position.needsUpdate = true;
    x.u.time.value = t;
  };
  return x;
}
// swarm: n flying swords, each a lit blade with a streak behind it. path(i, t, out{p, d}) places one; k scales it (0 hides it)
export function swarm(n, o) {
  const geo = bladeGeo(o.len || 0.9, o.w || 0.03, 0.009),
    M = new THREE.InstancedMesh(geo, new THREE.MeshBasicMaterial({ color: hot(o.steel || "#dff0ff", o.kSteel ?? 1.1) }), n),
    sg = new THREE.PlaneGeometry(1, 1);
  sg.translate(0, -0.5, 0);
  const mk = () =>
    new THREE.InstancedMesh(
      sg,
      new THREE.ShaderMaterial(
        add({
          uniforms: U({ c: hot(o.color || "#5fb4ff", o.k ?? 1.4) }),
          vertexShader: "varying vec2 v;void main(){v=uv;gl_Position=projectionMatrix*modelViewMatrix*instanceMatrix*vec4(position,1.);}",
          fragmentShader:
            "uniform vec3 c;varying vec2 v;void main(){float d=abs(v.x-.5)*2.;float e=pow(max(1.-d,0.),2.5),y=clamp(v.y,0.,1.);gl_FragColor=vec4(c*e*y*y+vec3(1.)*pow(max(1.-d*2.,0.),3.)*y*y*y*.7,1.);}",
        }),
      ),
      n,
    );
  const S1 = mk(),
    S2 = mk(),
    G = new THREE.Group();
  G.add(M, S1, S2);
  for (const x of [M, S1, S2]) x.frustumCulled = false;
  const Q = new THREE.Quaternion(),
    Y = V(0, 1, 0),
    m = new THREE.Matrix4(),
    q2 = new THREE.Quaternion().setFromAxisAngle(Y, Math.PI / 2),
    out = { p: V(), d: V(0, 1, 0), k: 1, tail: 1 };
  G.go = (t) => {
    for (let i = 0; i < n; i++) {
      out.k = 1;
      out.tail = 1;
      o.path(i, t, out);
      Q.setFromUnitVectors(Y, out.d.normalize());
      const s = out.k * (o.s ? o.s(i) : 1);
      m.compose(out.p, Q, V(s, s, s));
      M.setMatrixAt(i, m);
      const L = (o.tail || 2.5) * out.tail * s,
        w = (o.tw || 0.16) * s;
      m.compose(out.p.clone().addScaledVector(out.d, (o.len || 0.9) * 0.7 * s), Q, V(w, L, 1));
      S1.setMatrixAt(i, m);
      m.compose(out.p.clone().addScaledVector(out.d, (o.len || 0.9) * 0.7 * s), Q.multiply(q2), V(w, L, 1));
      S2.setMatrixAt(i, m);
    }
    for (const x of [M, S1, S2]) x.instanceMatrix.needsUpdate = true;
  };
  G.steel = M.material;
  G.streak = [S1.material.uniforms, S2.material.uniforms];
  return G;
}
// bolt: a branching lightning stroke, redrawn every 1/12 s
export function bolt(o = {}) {
  const G = new THREE.Group(),
    mat = new THREE.MeshBasicMaterial(add({ color: hot(o.color || "#bcd8ff", o.k ?? 5) })),
    halo = new THREE.MeshBasicMaterial(add({ color: hot(o.halo || "#4f7dff", o.kh ?? 0.7), opacity: 1 }));
  G.mat = mat;
  G.halo = halo;
  G.go = (t, a, b, seed = 1) => {
    G.clear();
    const k = Math.floor(t * 12) + seed * 31,
      seg = (p, q, r, dep) => {
        const n = 14,
          P = [],
          D = q.clone().sub(p),
          L = D.length(),
          A = V(D.y, D.z, D.x).cross(D).normalize(),
          B = V().crossVectors(D, A).normalize();
        for (let i = 0; i <= n; i++) {
          const e = Math.sin((i / n) * Math.PI) * L * (o.jag ?? 0.09);
          P.push(
            p
              .clone()
              .lerp(q, i / n)
              .addScaledVector(A, (hash(k + i * 3.1 + dep * 77 + p.x) - 0.5) * 2 * e)
              .addScaledVector(B, (hash(k + i * 5.7 + dep * 55 + p.y) - 0.5) * 2 * e),
          );
        }
        const c = new THREE.CatmullRomCurve3(P, false, "catmullrom", 0.05);
        G.add(new THREE.Mesh(new THREE.TubeGeometry(c, 40, r, 5), mat), new THREE.Mesh(new THREE.TubeGeometry(c, 40, r * 5, 6), halo));
        if (dep < 2)
          for (let j = 0; j < 3 - dep; j++) {
            const s = P[2 + Math.floor(hash(k + j * 9 + dep) * 9)],
              e = D.clone()
                .multiplyScalar(0.28 + 0.2 * hash(k + j))
                .applyAxisAngle(A, (hash(k + j * 13) - 0.5) * 2)
                .applyAxisAngle(B, (hash(k + j * 17) - 0.5) * 2);
            seg(s, s.clone().add(e), r * 0.5, dep + 1);
          }
      };
    seg(V(...a), V(...b), o.r || 0.03, 0);
  };
  return G;
}
// ring: a shock front, flat on the ground or facing the lens
export function ring(o = {}) {
  const m = new THREE.ShaderMaterial(
      add({
        uniforms: U({ c: hot(o.color || "#a8dcff", o.k ?? 2.5), r: 0, a: 1, w: o.w ?? 0.09, time: 0 }),
        vertexShader: "varying vec2 v;void main(){v=uv*2.-1.;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}",
        fragmentShader:
          GLSL_NOISE +
          "uniform vec3 c;uniform float r,a,w,time;varying vec2 v;void main(){float d=length(v),n=vn(vec2(atan(v.y,v.x)*7.,time*6.))*.05;float e=smoothstep(w,0.,abs(d-r+n))+smoothstep(w*3.,0.,r-d)*step(d,r)*.25;gl_FragColor=vec4(c*e*a*smoothstep(1.,.9,d),1.);}",
      }),
    ),
    x = new THREE.Mesh(new THREE.PlaneGeometry(2 * (o.size || 4), 2 * (o.size || 4)), m);
  if (o.flat) x.rotation.x = -Math.PI / 2;
  x.u = m.uniforms;
  x.frustumCulled = false;
  return x;
}
// cage: the bird cage: bars of light bowing up to one crown, with hoops; `k` grows it from the ground
export function cage(o = {}) {
  const G = new THREE.Group(),
    n = o.n || 22,
    R = o.r || 14,
    H = o.h || 20,
    mats = [],
    mk = (pts, r, i) => {
      const m = new THREE.ShaderMaterial(
        add({
          side: THREE.FrontSide,
          uniforms: U({ c: hot(o.color || "#ffd98a", o.k ?? 1.6), g: 0, time: 0, s: hash(i + 0.3) }),
          vertexShader:
            "varying vec2 v;varying vec3 n,e;void main(){v=uv;vec4 p=modelViewMatrix*vec4(position,1.);n=normalMatrix*normal;e=-p.xyz;gl_Position=projectionMatrix*p;}",
          fragmentShader:
            GLSL_NOISE +
            "uniform vec3 c;uniform float g,time,s;varying vec2 v;varying vec3 n,e;void main(){float f=pow(clamp(dot(normalize(n),normalize(e)),0.,1.),1.5);float k=step(v.x,g);float tip=smoothstep(.08,0.,g-v.x)*k*step(g,.999);float fl=.7+.3*vn(vec2(v.x*18.-time*3.,s*9.));gl_FragColor=vec4(c*f*k*fl+vec3(4.)*tip*f,1.);}",
        }),
      );
      mats.push(m);
      const x = new THREE.Mesh(new THREE.TubeGeometry(new THREE.CatmullRomCurve3(pts), 60, r, 8), m);
      x.frustumCulled = false;
      G.add(x);
    };
  for (let i = 0; i < n; i++) {
    const a = (i / n) * Math.PI * 2,
      P = [];
    for (let j = 0; j <= 14; j++) {
      const k = j / 14,
        q = Math.cos((k * Math.PI) / 2) ** 0.55;
      P.push(V(Math.cos(a) * R * q, k * H, Math.sin(a) * R * q));
    }
    mk(P, o.bar || 0.07, i);
  }
  for (const y of o.hoops || [0.02, 0.3, 0.58]) {
    const q = Math.cos((y * Math.PI) / 2) ** 0.55,
      P = [];
    for (let j = 0; j <= 40; j++) {
      const a = (j / 40) * Math.PI * 2;
      P.push(V(Math.cos(a) * R * q, y * H, Math.sin(a) * R * q));
    }
    mk(P, (o.bar || 0.07) * 0.8, 90 + y * 10);
  }
  G.go = (g, t) =>
    mats.forEach((m, i) => {
      m.uniforms.g.value = clamp(g * 1.35 - 0.35 * hash(i * 1.7));
      m.uniforms.time.value = t;
    });
  return G;
}
const rock = () => {
  const g = new THREE.DodecahedronGeometry(1, 0),
    P = g.attributes.position;
  for (let i = 0; i < P.count; i++) {
    const v = V().fromBufferAttribute(P, i),
      k = 0.7 + 0.6 * hash(Math.round(v.x * 9) + Math.round(v.y * 9) * 7 + Math.round(v.z * 9) * 31);
    P.setXYZ(i, v.x * k, v.y * k, v.z * k);
  }
  g.computeVertexNormals();
  return g;
};
// debris: rocks or sparks thrown from a point. go(t): t seconds since the burst
export function debris(o = {}) {
  const n = o.n || 120,
    geo = o.geo || rock(),
    M = new THREE.InstancedMesh(geo, o.mat || toon({ color: "#6b80ab", shade: "#2a3a62" }), n),
    r = rng(o.seed || 3),
    D = [];
  for (let i = 0; i < n; i++) {
    const a = r() * Math.PI * 2,
      e = lerp(o.lo ?? 0.1, 1, r());
    D.push({
      v: V(Math.cos(a) * (1 - e * 0.6), e, Math.sin(a) * (1 - e * 0.6)).multiplyScalar((o.v || 9) * (0.4 + r())),
      s: (o.s || 0.12) * (0.3 + r() * r() * 1.6),
      w: r() * 9,
      p: V((r() - 0.5) * (o.spread || 1), r() * (o.rise || 0.3), (r() - 0.5) * (o.spread || 1)),
    });
  }
  const m = new THREE.Matrix4(),
    e = new THREE.Euler(),
    q = new THREE.Quaternion();
  M.frustumCulled = false;
  M.go = (t) => {
    D.forEach((d, i) => {
      const p = d.p.clone();
      if (t > 0) {
        p.addScaledVector(d.v, (1 - Math.exp(-t * (o.drag ?? 0.6))) / (o.drag ?? 0.6));
        p.y -= 0.5 * (o.g ?? 7) * t * t;
      }
      e.set(d.w * t, d.w * 1.3 * t, 0);
      q.setFromEuler(e);
      const s = t < 0 ? 0 : d.s;
      m.compose(p, q, V(s * (0.6 + 0.9 * hash(i)), s * (0.6 + 0.9 * hash(i + 0.4)), s * (0.6 + 0.9 * hash(i + 0.8))));
      M.setMatrixAt(i, m);
    });
    M.instanceMatrix.needsUpdate = true;
  };
  return M;
}
// speed: focus lines painted on the glass in front of the lens (parent it to the camera)
export function focusLines(o = {}) {
  const m = new THREE.ShaderMaterial({
      transparent: true,
      depthTest: false,
      depthWrite: false,
      uniforms: U({
        time: 0,
        a: 0,
        c: col(o.color || "#ffffff"),
        in0: o.inner ?? 0.42,
        ctr: new THREE.Vector2(...(o.center || [0.5, 0.5])),
        ar: 0.5625,
      }),
      vertexShader: "varying vec2 v;void main(){v=uv;gl_Position=vec4(position.xy*2.,0.,1.);}",
      fragmentShader:
        GLSL_NOISE +
        "uniform float time,a,in0,ar;uniform vec3 c;uniform vec2 ctr;varying vec2 v;void main(){vec2 p=(v-ctr)*vec2(ar,1.);float th=atan(p.y,p.x)*38.,k=floor(time*12.);float n=h21(vec2(floor(th),k));float f=abs(fract(th)-.5)*2.;float d=length(p);float s=in0*(.75+.6*n);float w=smoothstep(s,s+.5,d);float l=step(.45,n)*smoothstep(w,w*.6,f)*step(s,d);gl_FragColor=vec4(c,l*a);}",
    }),
    x = new THREE.Mesh(new THREE.PlaneGeometry(1, 1), m);
  x.frustumCulled = false;
  x.renderOrder = 999;
  x.u = m.uniforms;
  return x;
}
// slash: a crescent cut drawn on over `dur`
export function slash(o = {}) {
  const g = new THREE.RingGeometry((o.r || 1.6) * 0.62, o.r || 1.6, 80, 1, 0, o.arc || 2.6),
    P = g.attributes.position,
    uv = g.attributes.uv;
  for (let i = 0; i < P.count; i++) {
    const a = Math.atan2(P.getY(i), P.getX(i)),
      r = Math.hypot(P.getX(i), P.getY(i));
    uv.setXY(i, ((a + Math.PI * 2) % (Math.PI * 2)) / (o.arc || 2.6), (r / (o.r || 1.6) - 0.62) / 0.38);
  }
  const m = new THREE.ShaderMaterial(
      add({
        uniforms: U({ c: hot(o.color || "#7fd0ff", o.k ?? 2.4), k: 0, fade: 1 }),
        vertexShader: "varying vec2 v;void main(){v=uv;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}",
        fragmentShader:
          GLSL_NOISE +
          "uniform vec3 c;uniform float k,fade;varying vec2 v;void main(){float h=k*1.25-v.x;float t=step(0.,h)*exp(-h*2.6);float th=sin(clamp(v.x,0.,1.)*3.1416);float e=smoothstep(1.-th,1.,v.y);float n=.6+.4*vn(vec2(v.x*5.,v.y*24.));gl_FragColor=vec4((c*n*e+vec3(3.)*smoothstep(.93,1.,v.y)*th)*t*fade,1.);}",
      }),
    ),
    x = new THREE.Mesh(g, m);
  x.u = m.uniforms;
  x.frustumCulled = false;
  return x;
}
export { glow };
