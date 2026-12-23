// lib.js: three.js, the VRM loader and small maths every other module shares.
export * as THREE from "three";
import * as THREE from "three";
export const V = (x = 0, y = 0, z = 0) => new THREE.Vector3(x, y, z);
export const rad = (d) => (d * Math.PI) / 180;
export const clamp = (x, a = 0, b = 1) => Math.min(b, Math.max(a, x));
export const lerp = (a, b, k) => a + (b - a) * k;
export const smooth = (a, b, x) => {
  const k = clamp((x - a) / (b - a));
  return k * k * (3 - 2 * k);
};
// seeded noise: the same frame twice is the same picture
export const hash = (n) => {
  const s = Math.sin(n * 127.1 + 311.7) * 43758.5453;
  return s - Math.floor(s);
};
export const rng = (seed = 1) => {
  let s = seed * 7919 + 13;
  return () => hash((s += 1.137));
};
export const noise1 = (x) => {
  const i = Math.floor(x),
    f = x - i,
    u = f * f * (3 - 2 * f);
  return lerp(hash(i), hash(i + 1), u) * 2 - 1;
};
export const EASE = {
  lin: (k) => k,
  in: (k) => k * k * k,
  out: (k) => 1 - (1 - k) ** 3,
  io: (k) => (k < 0.5 ? 4 * k ** 3 : 1 - (-2 * k + 2) ** 3 / 2),
  out5: (k) => 1 - (1 - k) ** 5,
  in5: (k) => k ** 5,
  snap: (k) => (k > 0 ? 1 : 0),
  back: (k) => 1 + 2.7 * (k - 1) ** 3 + 1.7 * (k - 1) ** 2,
};
// track([[t, value, ease?], ...]): a number or an array over time; the ease belongs to the key it arrives at
export function track(keys) {
  return (t) => {
    if (t <= keys[0][0]) return keys[0][1];
    for (let i = 1; i < keys.length; i++)
      if (t < keys[i][0]) {
        const [t0, a] = keys[i - 1],
          [t1, b, e] = keys[i],
          k = EASE[e || "io"](clamp((t - t0) / (t1 - t0)));
        return Array.isArray(a) ? a.map((v, j) => lerp(v, b[j], k)) : lerp(a, b, k);
      }
    return keys[keys.length - 1][1];
  };
}
export const GLSL_NOISE = `
float h21(vec2 p){p=fract(p*vec2(123.34,456.21));p+=dot(p,p+45.32);return fract(p.x*p.y);}
float vn(vec2 p){vec2 i=floor(p),f=fract(p);f=f*f*(3.-2.*f);return mix(mix(h21(i),h21(i+vec2(1,0)),f.x),mix(h21(i+vec2(0,1)),h21(i+vec2(1,1)),f.x),f.y);}
float fbm(vec2 p){float a=.5,s=0.;for(int i=0;i<6;i++){s+=a*vn(p);p=mat2(1.6,1.2,-1.2,1.6)*p;a*=.5;}return s;}
`;
