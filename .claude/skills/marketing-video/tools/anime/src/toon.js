// toon.js: one cel material for everything the code sews or builds, with its ink outline.
import { THREE } from "./lib.js";
import { MToonMaterial } from "@pixiv/three-vrm";
export const col = (c) => (c instanceof THREE.Color ? c : new THREE.Color(c));
export function toon(o = {}) {
  const m = new MToonMaterial({ side: o.side ?? THREE.DoubleSide, transparent: !!o.transparent, alphaTest: o.alphaTest || 0 });
  m.color = col(o.color ?? "#fff");
  m.shadeColorFactor = col(o.shade ?? "#8890b8");
  if (o.map) {
    m.map = o.map;
    m.shadeMultiplyTexture = o.shadeMap || o.map;
  }
  m.shadingToonyFactor = o.toony ?? 0.94;
  m.shadingShiftFactor = o.shift ?? -0.05;
  m.giEqualizationFactor = 0.9;
  m.parametricRimColorFactor = col(o.rim ?? "#000");
  m.parametricRimFresnelPowerFactor = o.rimPow ?? 4;
  m.parametricRimLiftFactor = o.rimLift ?? 0;
  m.rimLightingMixFactor = 0;
  if (o.emissive) {
    m.emissive = col(o.emissive);
    m.emissiveIntensity = o.glow ?? 1;
  }
  if (o.opacity != null) {
    m.opacity = o.opacity;
  }
  return m;
}
export function ink(o = {}) {
  const m = new MToonMaterial({ side: THREE.BackSide });
  m.isOutline = true;
  m.outlineWidthMode = "worldCoordinates";
  m.outlineWidthFactor = o.w ?? 0.0014;
  m.outlineColorFactor = col(o.color ?? "#1a1622");
  m.outlineLightingMixFactor = 0;
  return m;
}
// inked(mesh): a second mesh on the same geometry drawing the outline
export function inked(mesh, o) {
  const m = ink(o);
  let k;
  if (mesh.isSkinnedMesh) {
    k = new THREE.SkinnedMesh(mesh.geometry, m);
    k.bind(mesh.skeleton, mesh.bindMatrix);
  } else k = new THREE.Mesh(mesh.geometry, m);
  k.frustumCulled = false;
  mesh.add(k);
  mesh.userData.ink = m;
  return mesh;
}
// recolour a texture through its luminance: stops are [luma, "#hex"] pairs
export function recolour(tex, stops, extra) {
  const im = tex.image,
    c = document.createElement("canvas");
  c.width = im.width;
  c.height = im.height;
  const x = c.getContext("2d");
  x.drawImage(im, 0, 0);
  if (stops) {
    const d = x.getImageData(0, 0, c.width, c.height),
      p = d.data,
      S = stops.map(([l, h]) => {
        const n = parseInt(h.slice(1), 16);
        return [l * 255, n >> 16, (n >> 8) & 255, n & 255];
      }),
      lut = [];
    for (let i = 0; i < 256; i++) {
      let j = 0;
      while (j < S.length - 2 && i > S[j + 1][0]) j++;
      const k = Math.min(1, Math.max(0, (i - S[j][0]) / (S[j + 1][0] - S[j][0] || 1)));
      lut.push([1, 2, 3].map((q) => S[j][q] + (S[j + 1][q] - S[j][q]) * k));
    }
    for (let i = 0; i < p.length; i += 4) {
      const l = lut[(p[i] * 0.3 + p[i + 1] * 0.59 + p[i + 2] * 0.11) | 0];
      p[i] = l[0];
      p[i + 1] = l[1];
      p[i + 2] = l[2];
    }
    x.putImageData(d, 0, 0);
  }
  if (extra) extra(x, c.width, c.height);
  return canvasTex(c, tex.flipY);
}
export function canvasTex(c, flipY = true) {
  const t = new THREE.CanvasTexture(c);
  t.flipY = flipY;
  t.colorSpace = THREE.SRGBColorSpace;
  t.wrapS = t.wrapT = THREE.RepeatWrapping;
  t.anisotropy = 8;
  return t;
}
export function draw(w, h, fn, flipY) {
  const c = document.createElement("canvas");
  c.width = w;
  c.height = h;
  fn(c.getContext("2d"), w, h);
  return canvasTex(c, flipY);
}
