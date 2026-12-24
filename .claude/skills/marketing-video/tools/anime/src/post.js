// post.js: the compositing an anime episode gets after the drawing: focus, bloom, colour gradients laid over the whole
// picture ("para"), grade, radial blur and inverted frames on impacts, grain.
import { THREE } from "./lib.js";
const VS = "varying vec2 v;void main(){v=uv;gl_Position=vec4(position.xy,0.,1.);}";
export const GRADE = {
  bloom: 0.55,
  thresh: 0.85,
  knee: 0.35,
  exposure: 1,
  contrast: 1.05,
  sat: 1.08,
  lift: [0, 0, 0],
  tint: [1, 1, 1],
  paraTop: [0, 0, 0, 0],
  paraBot: [0, 0, 0, 0],
  vig: 0.25,
  grain: 0.018,
  ca: 0,
  radial: 0,
  center: [0.5, 0.5],
  invert: 0,
  white: 0,
  black: 0,
  focus: 0,
  range: 0,
  blur: 0,
  mono: 0,
  drain: 0, // 0..1: every colour leaves the picture but red
};
export class Post {
  constructor(R, W, H) {
    Object.assign(this, { R, W, H });
    const T = (w, h, o = {}) => new THREE.WebGLRenderTarget(w, h, { type: THREE.HalfFloatType, ...o });
    this.rt = T(W, H, { samples: 4, stencilBuffer: true });
    this.rt.depthTexture = new THREE.DepthTexture(W, H, THREE.UnsignedInt248Type);
    this.rt.depthTexture.format = THREE.DepthStencilFormat;
    this.a = T(W >> 1, H >> 1);
    this.b = T(W >> 1, H >> 1);
    this.mips = [];
    for (let i = 2; i < 7; i++) this.mips.push([T(W >> i, H >> i), T(W >> i, H >> i)]);
    this.quad = new THREE.Mesh(new THREE.PlaneGeometry(2, 2));
    this.quad.frustumCulled = false;
    this.sc = new THREE.Scene();
    this.sc.add(this.quad);
    this.cam = new THREE.Camera();
    const M = (u, fs) =>
      new THREE.ShaderMaterial({
        uniforms: u,
        vertexShader: VS,
        fragmentShader: "varying vec2 v;\n" + fs,
        depthTest: false,
        depthWrite: false,
      });
    const u = (o) => Object.fromEntries(Object.entries(o).map(([k, x]) => [k, { value: x }]));
    this.bright = M(
      u({ s: null, t: 1, k: 0.3 }),
      "uniform sampler2D s;uniform float t,k;void main(){vec3 c=min(max(texture2D(s,v).rgb,0.),vec3(12.));if(!(c.r>=0.))c=vec3(0.);float l=max(c.r,max(c.g,c.b));gl_FragColor=vec4(c*smoothstep(t,t+k,l),1.);}",
    );
    this.blurM = M(
      u({ s: null, d: new THREE.Vector2() }),
      "uniform sampler2D s;uniform vec2 d;void main(){vec3 c=texture2D(s,v).rgb*.227;c+=(texture2D(s,v+d*1.385).rgb+texture2D(s,v-d*1.385).rgb)*.316;c+=(texture2D(s,v+d*3.23).rgb+texture2D(s,v-d*3.23).rgb)*.0703;gl_FragColor=vec4(c,1.);}",
    );
    // depth of field: a golden-angle disc whose radius is the circle of confusion; a sharp near pixel never bleeds into the blur
    this.dof = M(
      u({ s: null, z: null, n: 0.1, f: 100, focus: 3, range: 1, blur: 0, px: new THREE.Vector2(1 / W, 1 / H) }),
      `uniform sampler2D s,z;uniform float n,f,focus,range,blur;uniform vec2 px;
      float D(vec2 p){float d=texture2D(z,p).r;return n*f/(f-d*(f-n));}
      float C(float d){return clamp((abs(d-focus)-range)/max(focus,.5),0.,1.)*blur;}
      void main(){float d=D(v),c=C(d);vec3 a=texture2D(s,v).rgb;float w=1.;for(int i=1;i<48;i++){float r=sqrt(float(i)/48.)*blur,t=float(i)*2.39996;vec2 p=v+vec2(cos(t),sin(t))*r*px;float e=D(p),k=C(e);float g=e<d-.05?smoothstep(r-2.,r+2.,k):smoothstep(r-2.,r+2.,min(k,max(c,.0)));a+=min(texture2D(s,p).rgb,vec3(6.))*g;w+=g;}gl_FragColor=vec4(a/w,1.);}`,
    );
    this.fin = M(
      u({
        s: null,
        b0: null,
        b1: null,
        b2: null,
        b3: null,
        b4: null,
        time: 0,
        ar: W / H,
        bloom: 1,
        exposure: 1,
        contrast: 1,
        sat: 1,
        lift: null,
        tint: null,
        paraTop: null,
        paraBot: null,
        vig: 0,
        grain: 0,
        ca: 0,
        radial: 0,
        center: null,
        invert: 0,
        white: 0,
        black: 0,
        mono: 0,
        drain: 0,
      }),
      `
      uniform sampler2D s,b0,b1,b2,b3,b4;uniform float time,ar,bloom,exposure,contrast,sat,vig,grain,ca,radial,invert,white,black,mono,drain;uniform vec3 lift,tint;uniform vec4 paraTop,paraBot;uniform vec2 center;
      float h(vec2 p){p=fract(p*vec2(123.34,456.21));p+=dot(p,p+45.32);return fract(p.x*p.y);}
      vec3 S(vec2 p){if(radial<=0.)return texture2D(s,p).rgb;vec3 a=vec3(0.);for(int i=0;i<14;i++)a+=texture2D(s,p+(center-p)*radial*float(i)/14.).rgb;return a/14.;}
      void main(){vec2 q=v-center;vec3 c=S(v);if(ca>0.){c.r=S(v+q*ca).r;c.b=S(v-q*ca).b;}
      vec3 B=texture2D(b0,v).rgb*.9+texture2D(b1,v).rgb*.8+texture2D(b2,v).rgb*.7+texture2D(b3,v).rgb*.6+texture2D(b4,v).rgb*.5;c+=B*bloom*.45;
      c*=exposure*tint;c=max(c,0.);c=mix(c,1.-exp(-c*1.1),smoothstep(.75,2.,max(c.r,max(c.g,c.b))));
      c=pow(c,vec3(1./2.2));c+=lift;c=(c-.5)*contrast+.5;float l=dot(c,vec3(.3,.59,.11));c=mix(vec3(l),c,sat*(1.-mono));if(drain>0.){float red=smoothstep(.56,.7,(c.r-max(c.g,c.b))/max(c.r,.01))*smoothstep(.34,.48,c.r);c=mix(c,vec3(l)*vec3(.94,.98,1.06),drain*(1.-red));}
      c=mix(c,1.-(1.-c)*(1.-paraTop.rgb),paraTop.a*smoothstep(.35,1.,v.y));c=mix(c,c*paraBot.rgb,paraBot.a*smoothstep(.6,0.,v.y));
      vec2 w=(v-.5)*vec2(ar>1.?1.:.8,1.);c*=1.-vig*smoothstep(.35,.85,length(w));c+=(h(v*vec2(731.,911.)+fract(time*7.3))-.5)*grain;
      c=mix(c,1.-c,invert);c=mix(c,vec3(1.),white);c*=1.-black;gl_FragColor=vec4(clamp(c,0.,1.),1.);}`,
    );
  }
  pass(m, to) {
    this.quad.material = m;
    this.R.setRenderTarget(to);
    this.R.render(this.sc, this.cam);
  }
  render(scene, camera, g0, time) {
    const { R, W, H } = this,
      g = { ...GRADE, ...g0 };
    R.setRenderTarget(this.rt);
    R.clear();
    R.render(scene, camera);
    let src = this.rt.texture;
    if (g.blur > 0) {
      const U = this.dof.uniforms;
      Object.assign(U.s, { value: src });
      U.z.value = this.rt.depthTexture;
      U.n.value = camera.near;
      U.f.value = camera.far;
      U.focus.value = g.focus;
      U.range.value = g.range;
      U.blur.value = g.blur;
      this.full ||= new THREE.WebGLRenderTarget(W, H, { type: THREE.HalfFloatType });
      this.pass(this.dof, this.full);
      src = this.full.texture;
    }
    this.bright.uniforms.s.value = src;
    this.bright.uniforms.t.value = g.thresh;
    this.bright.uniforms.k.value = g.knee;
    this.pass(this.bright, this.a);
    let prev = this.a;
    for (const [x, y] of this.mips) {
      const U = this.blurM.uniforms;
      U.s.value = prev.texture;
      U.d.value.set(1 / x.width, 0);
      this.pass(this.blurM, y);
      U.s.value = y.texture;
      U.d.value.set(0, 1 / x.height);
      this.pass(this.blurM, x);
      prev = x;
    }
    const U = this.fin.uniforms;
    U.s.value = src;
    this.mips.forEach(([x], i) => (U["b" + i].value = x.texture));
    U.time.value = time;
    for (const k of ["bloom", "exposure", "contrast", "sat", "vig", "grain", "ca", "radial", "invert", "white", "black", "mono", "drain"])
      U[k].value = g[k];
    for (const k of ["lift", "tint", "paraTop", "paraBot", "center"]) U[k].value = g[k];
    this.pass(this.fin, null);
  }
}
