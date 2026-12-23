// env.js: the places. Everything is drawn from seeds: storm skies, wet stone that mirrors the scene, tiled roofs, karst peaks in mist, rain.
import { THREE, V, GLSL_NOISE, rng, lerp, clamp, hash, rad, noise1 } from "./lib.js";
import { Reflector } from "three/examples/jsm/objects/Reflector.js";
import { toon, inked, draw, col } from "./toon.js";
const U = (o) => Object.fromEntries(Object.entries(o).map(([k, v]) => [k, { value: v }]));
const c3 = (h) => new THREE.Color(h);
// sky: gradient, two banks of painted cloud with a lit rim, a moon, a lightning flash from inside the cloud
export function sky(o = {}) {
  const m = new THREE.ShaderMaterial({
    side: THREE.BackSide,
    depthWrite: false,
    uniforms: U({
      time: 0,
      top: c3(o.top || "#0a1230"),
      mid: c3(o.mid || "#22386a"),
      low: c3(o.low || "#5a7fae"),
      cloud: c3(o.cloud || "#1b2748"),
      lit: c3(o.lit || "#7f9fd0"),
      cover: o.cover ?? 0.5,
      scale: o.scale ?? 1,
      moon: V(...(o.moon || [0, 0, 0])),
      moonC: c3(o.moonColor || "#e8f0ff"),
      moonR: o.moonR ?? 0.035,
      flash: 0,
      flashAt: V(0.2, 0.5, -1),
      stars: o.stars ?? 0,
      speed: o.speed ?? 0.01,
      swirl: 0,
    }),
    vertexShader:
      "varying vec3 d;void main(){d=position;vec4 p=projectionMatrix*mat4(mat3(modelViewMatrix))*vec4(position,1.);gl_Position=p.xyww;}",
    fragmentShader:
      GLSL_NOISE +
      `varying vec3 d;uniform float time,cover,scale,moonR,flash,stars,speed,swirl;uniform vec3 top,mid,low,cloud,lit,moon,moonC,flashAt;
    void main(){vec3 n=normalize(d);float h=n.y;vec3 c=mix(low,mid,smoothstep(-.05,.28,h));c=mix(c,top,smoothstep(.2,.8,h));
      vec2 sp=vec2(atan(n.x,-n.z)*60.,n.y*60.);vec2 si=floor(sp);float st=step(.985,h21(si))*smoothstep(.35,.0,length(fract(sp)-.5));c+=st*stars*(.5+.5*h21(si+3.));
      float md=length(moon)>0.?acos(clamp(dot(n,normalize(moon)),-1.,1.)):9.;c+=moonC*(smoothstep(moonR,moonR*.93,md)*1.6+.30*exp(-md*9.)+.12*exp(-md*2.6));
      vec2 p=n.xz/(max(h,.0)+.32)*1.7*scale;float a=swirl*exp(-length(p)*.8);p=mat2(cos(a),-sin(a),sin(a),cos(a))*p;p+=vec2(time*speed,time*speed*.4);
      float w=fbm(p*1.3+3.),q=fbm(p*1.1+w*1.5),e=fbm(p*1.1+w*1.5+vec2(.10,-.14));float k=smoothstep(1.-cover-.14,1.-cover+.10,q+.22*w);float s=clamp((q-e)*5.+.45,0.,1.);
      s=mix(smoothstep(.38,.46,s)*.55+smoothstep(.62,.68,s)*.45,s,.35);vec3 cc=mix(cloud,lit,s*(.35+.65*exp(-md*1.5)+.25*smoothstep(.5,0.,h)));
      float fl=flash*exp(-3.*acos(clamp(dot(n,normalize(flashAt)),-1.,1.)));cc+=vec3(.75,.85,1.3)*fl*(.4+1.6*s);c=mix(c,cc,k*smoothstep(-.02,.12,h));c+=vec3(.5,.6,1.)*fl*.35;
      gl_FragColor=vec4(c,1.);}`,
  });
  const s = new THREE.Mesh(new THREE.SphereGeometry(100, 48, 32), m);
  s.frustumCulled = false;
  s.renderOrder = -10;
  s.u = m.uniforms;
  return s;
}
// wet ground: flagstones that mirror what stands on them, broken by rings where the rain lands
export function wetGround(o = {}) {
  const size = o.size || 60,
    m = new Reflector(new THREE.PlaneGeometry(size, size), {
      textureWidth: 540,
      textureHeight: 960,
      clipBias: 0.001,
      multisample: 0,
      shader: {
        name: "wet",
        uniforms: U({
          color: null,
          tDiffuse: null,
          textureMatrix: null,
          time: 0,
          base: c3(o.base || "#1c2740"),
          line: c3(o.line || "#0c1224"),
          sheen: c3(o.sheen || "#4c6796"),
          fogC: c3(o.fog || "#2a3d66"),
          fogD: o.fogD ?? 0.05,
          wet: o.wet ?? 0.75,
          rain: o.rain ?? 1,
          tile: o.tile ?? 1.1,
        }),
        vertexShader:
          "uniform mat4 textureMatrix;varying vec4 r;varying vec3 w;void main(){r=textureMatrix*vec4(position,1.);w=(modelMatrix*vec4(position,1.)).xyz;gl_Position=projectionMatrix*viewMatrix*vec4(w,1.);}",
        fragmentShader:
          GLSL_NOISE +
          `uniform sampler2D tDiffuse;uniform vec3 color,base,line,sheen,fogC;uniform float time,fogD,wet,rain,tile;varying vec4 r;varying vec3 w;
    float ring(vec2 p,float s){vec2 g=floor(p*s),f=fract(p*s)-.5;float h=h21(g),t=fract(time*1.4+h*7.);vec2 o=(vec2(h21(g+1.),h21(g+2.))-.5)*.5;float d=length(f-o);return smoothstep(.05,.0,abs(d-t*.42))*(1.-t)*step(.35,h);}
    void main(){vec2 p=w.xz;vec2 q=p/tile;q.x+=.5*mod(floor(q.y),2.);vec2 i=floor(q),f=fract(q);float e=min(min(f.x,1.-f.x)*1.,min(f.y,1.-f.y));float ln=smoothstep(.035,.015,e);float t=h21(i);
      float pud=smoothstep(.42,.56,fbm(p*.35+4.));float rg=(ring(p,1.6)+ring(p+3.3,2.3)+ring(p+7.7,3.1))*rain;vec2 off=(vec2(vn(p*9.+time*2.),vn(p*9.-time*2.+9.))-.5)*.012*(1.+2.*(1.-pud))+rg*.02;
      vec3 R=texture2D(tDiffuse,r.xy/r.w+off).rgb;vec3 V=normalize(cameraPosition-w);float fr=mix(.35,1.,pow(1.-clamp(V.y,0.,1.),2.));vec3 c=mix(base*(.8+.4*t),line,ln);c+=sheen*.18*vn(p*2.5);c=mix(c,R,wet*fr*mix(.55,1.,pud)*(1.-ln*.6));c+=rg*sheen*.9;
      float D=length(cameraPosition-w);c=mix(c,fogC,1.-exp(-D*D*fogD*fogD));gl_FragColor=vec4(c,1.);}`,
      },
    });
  m.rotation.x = -Math.PI / 2;
  m.u = m.material.uniforms;
  return m;
}
// roofTex: rows of half-round tiles running down the slope
const tiles = (a, b, c) =>
  draw(256, 256, (x, w, h) => {
    x.fillStyle = a;
    x.fillRect(0, 0, w, h);
    for (let i = 0; i < 4; i++) {
      const u = i * 64;
      x.fillStyle = b;
      x.fillRect(u + 8, 0, 30, h);
      x.fillStyle = c;
      x.fillRect(u + 40, 0, 7, h);
    }
    x.fillStyle = "rgba(0,0,0,.35)";
    for (let j = 0; j < 4; j++) x.fillRect(0, j * 64, w, 5);
  });
export function roof(a, b, H, o = {}) {
  // half width, half depth, rise: a hipped roof with a sag and lifted corners
  const N = 48,
    M = 30,
    pos = [],
    uv = [],
    ix = [],
    ridge = o.ridge ?? 0.45,
    map = tiles(o.tile || "#33466b", o.tile2 || "#4a6390", o.gap || "#1a2440");
  const Y = (x, z) => {
    const dx = (a - Math.abs(x)) / (a * (1 - ridge)),
      dz = (b - Math.abs(z)) / b,
      d = clamp(Math.min(dx, dz));
    return H * Math.pow(d, 1.45) + (o.lift ?? 0.5) * Math.pow(Math.abs(x) / a, 7) * Math.pow(Math.abs(z) / b, 7) + 0.06 * (1 - d);
  };
  for (let j = 0; j <= M; j++)
    for (let i = 0; i <= N; i++) {
      const x = lerp(-a, a, i / N),
        z = lerp(-b, b, j / M),
        side = (a - Math.abs(x)) / (a * (1 - ridge)) < (b - Math.abs(z)) / b;
      pos.push(x, Y(x, z), z);
      uv.push((side ? z : x) * 0.8, (side ? Math.abs(x) : Math.abs(z)) * 0.8);
      if (i < N && j < M) {
        const q = j * (N + 1) + i;
        ix.push(q, q + N + 1, q + 1, q + 1, q + N + 1, q + N + 2);
      }
    }
  const g = new THREE.BufferGeometry();
  g.setAttribute("position", new THREE.Float32BufferAttribute(pos, 3));
  g.setAttribute("uv", new THREE.Float32BufferAttribute(uv, 2));
  g.setIndex(ix);
  g.computeVertexNormals();
  const G = new THREE.Group();
  G.add(inked(new THREE.Mesh(g, toon({ map, shade: "#7a86c0", shift: -0.2 })), { w: 0.02, color: "#070a16" }));
  const R = toon({ color: o.rib || "#5d78a8", shade: "#2a3a62" }),
    bar = (p, q, r) => {
      const k = 14,
        pts = [];
      for (let i = 0; i <= k; i++) {
        const x = lerp(p[0], q[0], i / k),
          z = lerp(p[1], q[1], i / k);
        pts.push(V(x, Y(x, z) + r * 0.6, z));
      }
      G.add(inked(new THREE.Mesh(new THREE.TubeGeometry(new THREE.CatmullRomCurve3(pts), 24, r, 6), R), { w: 0.015, color: "#070a16" }));
    };
  bar([-a * ridge, 0], [a * ridge, 0], 0.15);
  for (const s of [-1, 1]) for (const z of [-1, 1]) bar([s * a * ridge, 0], [s * a * 0.99, z * b * 0.99], 0.1);
  return G;
}
export function hall(o = {}) {
  // a temple hall: platform, steps, columns, lit paper doors, two eaves
  const G = new THREE.Group(),
    w = o.w || 9,
    d = o.d || 5,
    h = o.h || 3.6,
    ink = { w: 0.014, color: "#070a16" },
    box = (x, y, z, X, Y, Z, m) => {
      const b = inked(new THREE.Mesh(new THREE.BoxGeometry(x, y, z), m), ink);
      b.position.set(X, Y, Z);
      G.add(b);
      return b;
    };
  const stone = toon({ color: "#53648c", shade: "#27345a" }),
    wood = toon({ color: "#3b2f4a", shade: "#191630" }),
    red = toon({ color: "#6d2f3c", shade: "#2f1730" });
  box(w * 2 + 2.4, 0.9, d * 2 + 2.4, 0, 0.45, 0, stone);
  for (let i = 0; i < 5; i++) box(4.2, 0.18, 0.4, 0, 0.09 + 0.18 * i, d + 1.2 + 0.4 * (4.5 - i), stone);
  const lat = draw(256, 512, (x, W, H) => {
    const g = x.createLinearGradient(0, 0, 0, H);
    g.addColorStop(0, "#ffb861");
    g.addColorStop(1, "#ffe2a0");
    x.fillStyle = g;
    x.fillRect(0, 0, W, H);
    x.fillStyle = "#2a1420";
    x.fillRect(0, H * 0.66, W, H * 0.34);
    x.strokeStyle = "#2a1420";
    x.lineWidth = 9;
    for (let i = 0; i <= 6; i++) {
      x.beginPath();
      x.moveTo((i * W) / 6, 0);
      x.lineTo((i * W) / 6, H * 0.66);
      x.stroke();
    }
    for (let j = 0; j <= 7; j++) {
      x.beginPath();
      x.moveTo(0, (j * H * 0.66) / 7);
      x.lineTo(W, (j * H * 0.66) / 7);
      x.stroke();
    }
    x.lineWidth = 22;
    x.strokeRect(0, 0, W, H);
  });
  const paper = new THREE.MeshBasicMaterial({ map: lat, color: new THREE.Color(o.glow ?? 1.5, o.glow ?? 1.5, o.glow ?? 1.5) });
  G.paper = paper;
  const bays = 7;
  for (let i = 0; i < bays; i++) {
    const X = lerp(-w, w, (i + 0.5) / bays),
      q = new THREE.Mesh(new THREE.PlaneGeometry((2 * w) / bays - 0.3, h - 0.5), paper);
    q.position.set(X, 0.9 + (h - 0.5) / 2, d - 0.45);
    G.add(q);
  }
  box(w * 2, h, d * 2 - 1, 0, 0.9 + h / 2, -0.02, wood);
  for (let i = 0; i <= bays; i++) {
    const c = inked(new THREE.Mesh(new THREE.CylinderGeometry(0.2, 0.22, h, 16), red), ink);
    c.position.set(lerp(-w, w, i / bays), 0.9 + h / 2, d + 0.2);
    G.add(c);
  }
  box(w * 2 + 0.6, 0.5, 0.35, 0, 0.9 + h - 0.1, d + 0.2, red);
  const r1 = roof(w + 2, d + 2.1, 2.5, o.roof);
  r1.position.y = 0.9 + h;
  G.add(r1);
  box(w * 1.5, 1.6, d * 1.1, 0, 0.9 + h + 2.4, 0, wood);
  const r2 = roof(w * 0.95, d * 0.95, 2.7, o.roof);
  r2.position.y = 0.9 + h + 3.1;
  G.add(r2);
  return G;
}
export function lantern(o = {}) {
  const G = new THREE.Group(),
    m = new THREE.Mesh(
      new THREE.SphereGeometry(0.22, 20, 14),
      new THREE.MeshBasicMaterial({ color: new THREE.Color(o.color || "#ff9a4a").multiplyScalar(o.k ?? 2.2) }),
    );
  m.scale.y = 1.15;
  G.add(m);
  const w = toon({ color: "#2a1a2a", shade: "#120c1c" });
  for (const y of [0.25, -0.25]) {
    const c = new THREE.Mesh(new THREE.CylinderGeometry(0.12, 0.12, 0.05, 12), w);
    c.position.y = y;
    G.add(c);
  }
  G.add(glow(o.color || "#ff8a3a", o.size ?? 2.4, o.a ?? 0.45));
  return G;
}
let soft;
export const softTex = () =>
  (soft ||= draw(128, 128, (x) => {
    const g = x.createRadialGradient(64, 64, 0, 64, 64, 64);
    g.addColorStop(0, "rgba(255,255,255,1)");
    g.addColorStop(0.25, "rgba(255,255,255,.45)");
    g.addColorStop(0.6, "rgba(255,255,255,.1)");
    g.addColorStop(1, "rgba(255,255,255,0)");
    x.fillStyle = g;
    x.fillRect(0, 0, 128, 128);
  }));
export function glow(c, size, a = 1) {
  const s = new THREE.Sprite(
    new THREE.SpriteMaterial({
      map: softTex(),
      color: c,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
      transparent: true,
      opacity: a,
    }),
  );
  s.scale.setScalar(size);
  return s;
}
// peak: a karst tower: a ridged column with ledges, painted in three tones that sink into mist at its foot
export function peak(o = {}) {
  const g = new THREE.CylinderGeometry(1, 1, 1, o.seg || 96, o.rows || 80, false),
    P = g.attributes.position,
    s = o.seed || 1,
    v = V(),
    H = o.h || 20,
    R = o.r || 5;
  const R2 = (a, y) => {
    let q = 0,
      k = 1;
    for (let i = 0; i < 4; i++) {
      q +=
        (1 -
          Math.abs(
            noise1(s * 17 + (Math.cos(a) * 1.7 + 3) * k * 1.9 + y * 0.9 * k) *
              noise1(s * 5 + (Math.sin(a) * 1.7 + 3) * k * 1.9 - y * 0.5 * k),
          ) *
            2) /
        k;
      k *= 2;
    }
    return q;
  };
  for (let i = 0; i < P.count; i++) {
    v.fromBufferAttribute(P, i);
    const a = Math.atan2(v.z, v.x),
      y = v.y + 0.5,
      rr = Math.hypot(v.x, v.z),
      top = 1 - Math.pow(y, o.pow ?? 3.2) * (o.taper ?? 0.82),
      n = R2(a, y * 5),
      led = 0.09 * noise1(y * 14 + s * 3 + 2 * noise1(a * 1.3));
    P.setXYZ(
      i,
      Math.cos(a) * rr * R * top * (0.62 + 0.26 * n + led),
      y * H + (rr < 0.99 && y > 0.5 ? (1 - rr) * R * 0.5 : 0),
      Math.sin(a) * rr * R * top * (0.62 + 0.26 * n + led),
    );
  }
  g.computeVertexNormals();
  const m = new THREE.ShaderMaterial({
    uniforms: U({
      hi: c3(o.hi || "#9fb8d8"),
      mid: c3(o.mid || "#4f6c98"),
      lo: c3(o.lo || "#22335c"),
      moss: c3(o.moss || "#2f5a5c"),
      mist: c3(o.mist || "#8fb0d4"),
      L: V(...(o.light || [0.5, 0.7, 0.4])).normalize(),
      h: H,
      base: o.fade ?? 0.45,
      far: o.far ?? 0,
      flash: 0,
    }),
    vertexShader:
      "varying vec3 n,p;void main(){n=normalize(mat3(modelMatrix)*normal);p=position;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}",
    fragmentShader:
      GLSL_NOISE +
      `varying vec3 n,p;uniform vec3 hi,mid,lo,moss,mist,L;uniform float h,base,far,flash;void main(){vec3 N=normalize(n);float t=vn(p.xz*1.3+p.y*.7)*.5+vn(vec2(atan(p.z,p.x)*9.,p.y*.35))*.5;float d=dot(N,L)+(t-.5)*.9;vec3 c=mix(lo,mid,smoothstep(-.05,.02,d));c=mix(c,hi,smoothstep(.52,.58,d));float mo=smoothstep(.35,.5,N.y+(vn(p.xz*2.+p.y)-.5)*.7);c=mix(c,moss*(.6+.8*step(0.,d)),mo*.85);c+=flash*vec3(.6,.75,1.1)*smoothstep(.1,.3,d);float f=1.-smoothstep(0.,h*base,p.y);c=mix(c,mist,max(f,far));gl_FragColor=vec4(c,1.);}`,
  });
  const x = new THREE.Mesh(g, m);
  x.frustumCulled = false;
  x.u = m.uniforms;
  if (o.ink !== 0) {
    const k = new THREE.Mesh(
      g,
      new THREE.ShaderMaterial({
        side: THREE.BackSide,
        uniforms: U({
          c: c3(o.inkC || "#131c36"),
          w: o.ink || 0.05,
          mist: c3(o.mist || "#8fb0d4"),
          h: H,
          base: o.fade ?? 0.45,
          far: o.far ?? 0,
        }),
        vertexShader:
          "uniform float w;varying float y;void main(){y=position.y;gl_Position=projectionMatrix*modelViewMatrix*vec4(position+normal*w,1.);}",
        fragmentShader:
          "uniform vec3 c,mist;uniform float h,base,far;varying float y;void main(){gl_FragColor=vec4(mix(c,mist,max(1.-smoothstep(0.,h*base,y),far)),1.);}",
      }),
    );
    k.frustumCulled = false;
    x.add(k);
  }
  return x;
}
// mist: soft sheets that cross the frame at different speeds
export function mist(o = {}) {
  const m = new THREE.ShaderMaterial({
      transparent: true,
      depthWrite: false,
      side: THREE.DoubleSide,
      uniforms: U({ time: 0, c: c3(o.color || "#a9c4e6"), a: o.a ?? 0.7, seed: o.seed || 1, sx: (o.w || 40) / 10 }),
      vertexShader: "varying vec2 v;void main(){v=uv;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}",
      fragmentShader:
        GLSL_NOISE +
        "varying vec2 v;uniform float time,a,seed,sx;uniform vec3 c;void main(){vec2 p=vec2(v.x*sx+time*.06+seed*7.,v.y*1.8);float n=fbm(p*1.4+fbm(p)*1.2);float k=smoothstep(.3,.62,n+(.5-abs(v.y-.45))*.7-.2)*smoothstep(0.,.22,v.y)*smoothstep(1.,.45,v.y)*smoothstep(0.,.1,v.x)*smoothstep(1.,.9,v.x);gl_FragColor=vec4(c*(.85+.3*n),k*a);}",
    }),
    x = new THREE.Mesh(new THREE.PlaneGeometry(o.w || 40, o.h || 8), m);
  x.u = m.uniforms;
  x.frustumCulled = false;
  return x;
}
// rain: streaks in a box around the camera; `stop` 1 freezes them into drops
export function rain(o = {}) {
  const n = o.n || 2600,
    g = new THREE.InstancedBufferGeometry(),
    q = new THREE.PlaneGeometry(1, 1);
  g.index = q.index;
  g.setAttribute("position", q.attributes.position);
  const a = new Float32Array(n * 4),
    r = rng(o.seed || 7);
  for (let i = 0; i < n * 4; i++) a[i] = r();
  g.setAttribute("a", new THREE.InstancedBufferAttribute(a, 4));
  g.instanceCount = n;
  const m = new THREE.ShaderMaterial({
    transparent: true,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
    uniforms: U({
      time: 0,
      box: V(...(o.box || [14, 12, 16])),
      c: c3(o.color || "#a9c6f2"),
      k: o.k ?? 0.5,
      len: o.len ?? 0.55,
      w: o.w ?? 0.006,
      speed: o.speed ?? 15,
      slant: o.slant ?? 0.08,
      at: V(),
      phase: 0,
    }),
    vertexShader: `attribute vec4 a;uniform float len,w,slant,phase;uniform vec3 box,at;varying float o;varying vec2 v;void main(){v=uv;vec3 p=vec3(a.x,fract(a.y-phase*(.8+.4*a.w)),a.z)*box-box*.5;p+=at;p.x+=slant*(p.y-at.y);vec3 D=normalize(vec3(slant,1.,0.));vec3 S=normalize(cross(D,cameraPosition-p));vec3 q=p+D*position.y*len*(.6+.8*a.w)+S*position.x*w*(1.+a.w);float z=length(cameraPosition-p);o=smoothstep(.6,1.6,z)*(.35+.65*a.w);gl_Position=projectionMatrix*viewMatrix*vec4(q,1.);}`,
    fragmentShader:
      "uniform vec3 c;uniform float k;varying float o;varying vec2 v;void main(){float e=smoothstep(0.,.3,v.y)*smoothstep(1.,.8,v.y)*smoothstep(.0,.35,v.x)*smoothstep(1.,.65,v.x);gl_FragColor=vec4(c*k*o*e,1.);}",
  });
  const x = new THREE.Mesh(g, m);
  x.frustumCulled = false;
  x.u = m.uniforms;
  x.go = (t, cam, slow) => {
    x.u.phase.value = ((slow ? slow(t) : t) * x.u.speed.value) / x.u.box.value.y;
    if (cam) {
      x.u.at.value.copy(cam.position);
    }
  };
  return x;
}
