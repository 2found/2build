// wear.js: what makes a known character known: painted brows, bound forearms, a strap or rope across the chest. Garments extends this.
import { THREE, V, hash, lerp } from "./lib.js";
import { toon, inked, draw } from "./toon.js";
const SIDES = ["left", "right"];

// drawBrows {w: thickness, rise: how far the outer end lifts, arch, from, to, y, color}: brows drawn anew in the base's brow texture (1024 x 256, inner ends at the middle).
// A film face has heavy, almost straight brows; the base's thin arc cannot be scaled into one.
export function drawBrows(mats, o) {
  const { w = 26, rise = 10, arch = 6, from = 52, to = 390, y = 138, color = "#1b161a" } = o;
  const map = draw(1024, 256, (x) => {
    for (const s of [-1, 1]) {
      const at = (k) => [512 + s * lerp(from, to, k), y - rise * Math.min(1, k * 1.5) - arch * Math.sin(Math.PI * k) + (rise * 0.9 + 6) * Math.max(0, k - 0.66) * 3],
        thick = (k) => w * Math.min(1, 0.5 + k * 3) * Math.pow(1 - k, 0.45) * (k < 0.7 ? 1 : 1 - (k - 0.7) * 0.9);
      const P = Array.from({ length: 33 }, (_, i) => i / 32);
      x.fillStyle = color;
      x.beginPath();
      P.forEach((k, i) => x[i ? "lineTo" : "moveTo"](at(k)[0], at(k)[1] - thick(k) / 2));
      P.reverse().forEach((k) => x.lineTo(at(k)[0], at(k)[1] + thick(k) / 2));
      x.fill();
      x.strokeStyle = color;
      x.lineCap = "round";
      for (let i = 0; i < 46; i++) {
        // single hairs leave the edge, up at the root and outward at the end
        const k = 0.02 + 0.8 * hash(i * 3.7),
          [X, Y] = at(k),
          up = hash(i + 5) > 0.35 ? -1 : 1,
          L = w * (0.35 + 0.35 * hash(i + 11));
        x.lineWidth = 2 + 2 * hash(i);
        x.beginPath();
        x.moveTo(X, Y + (up * thick(k)) / 3);
        x.quadraticCurveTo(X + s * L * 0.5, Y + up * thick(k) * 0.5, X + s * L * (0.9 + k), Y + up * (thick(k) * 0.5 + L * 0.22));
        x.stroke();
      }
    }
  }, mats[0]?.map?.flipY);
  for (const m of mats) {
    m.map = m.shadeMultiplyTexture = map;
    m.color?.set("#fff");
    m.shadeColorFactor?.set("#fff");
    m.needsUpdate = true;
  }
}
export class Wear {
  // bracer: cloth or leather bound round the forearm, from `from` (0 = elbow) to `to` (1 = wrist)
  bracers(O) {
    const K = O.bracer;
    if (!K) return;
    const r = this.rest,
      n = 24,
      m = 9;
    for (const side of SIDES) {
      const s = side === "left" ? -1 : 1,
        E = r[side + "LowerArm"],
        W = r[side + "Hand"],
        pos = [],
        uv = [],
        ix = [];
      for (let j = 0; j <= m; j++)
        for (let i = 0; i <= n; i++) {
          const a = (i / n) * Math.PI * 2,
            k = lerp(K.from ?? 0.4, K.to ?? 0.96, j / m),
            d = V(0, Math.cos(a), Math.sin(a)),
            x = lerp(E.x, W.x, k),
            rr = lerp(K.r0 ?? 0.043, K.r ?? 0.034, k) + 0.0016 * ((j * 2 + (i > n / 2 ? 1 : 0)) % 2);
          pos.push(x - E.x, lerp(E.y, W.y, k) - E.y + d.y * rr, lerp(E.z, W.z, k) - E.z + d.z * rr);
          uv.push(i / n, j / m);
          if (i < n && j < m) {
            const q = j * (n + 1) + i,
              w = q + n + 1;
            s < 0 ? ix.push(q, q + 1, w, q + 1, w + 1, w) : ix.push(q, w, q + 1, q + 1, w, w + 1);
          }
        }
      const g = new THREE.BufferGeometry();
      g.setAttribute("position", new THREE.Float32BufferAttribute(pos, 3));
      g.setAttribute("uv", new THREE.Float32BufferAttribute(uv, 2));
      g.setIndex(ix);
      g.computeVertexNormals();
      const map = draw(256, 256, (x, w, h) => {
        x.fillStyle = K.color;
        x.fillRect(0, 0, w, h);
        const N = K.turns ?? 5;
        for (let i = -1; i <= N; i++) {
          // each turn overlaps the last: a dark edge, and a strap over it
          const y = (i / N) * h,
            line = (c, dy, t) => {
              x.strokeStyle = c;
              x.lineWidth = t;
              x.beginPath();
              x.moveTo(0, y + dy);
              x.lineTo(w, y + dy + h / N);
              x.stroke();
            };
          line(K.line || "rgba(0,0,0,.5)", 0, 7);
          if (K.strap) line(K.strap, h / N / 2, 13);
        }
      });
      this.attach(side + "LowerArm", inked(new THREE.Mesh(g, toon({ map, color: "#fff", shade: K.shade || "#7d88b4" })), O.ink));
    }
  }
  // sash: a strap or rope over one shoulder (side: "left" | "right") and across to the other hip, front and back
  sash(O) {
    const K = O.sash;
    if (!K) return;
    const s = K.side === "right" ? 1 : -1,
      top = this.dim.neckY - 0.02,
      wy = this.dim.hipY + (O.waist ?? 0.1),
      line = (z) => {
        const L = [];
        for (let i = 0; i <= 8; i++) {
          const k = i / 8,
            h = this.hit(V(s * lerp(0.074, -0.1, k), lerp(top, wy, k), z * 0.8), V(0, 0, -z));
          if (h) L.push({ p: h.point.clone(), n: h.face.normal.clone().lerp(V(0, 0, z), 0.5).normalize() });
        }
        return L;
      },
      up = this.hit(V(s * 0.078, top + 0.4, this.rest.neck.z), V(0, -1, 0)),
      over = up ? [{ p: up.point.clone(), n: V(0, 1, 0) }] : [],
      map = K.rope
        ? draw(64, 1024, (x, w, h) => {
            x.fillStyle = K.color;
            x.fillRect(0, 0, w, h);
            x.strokeStyle = K.line || "rgba(60,36,20,.7)";
            x.lineWidth = 5;
            for (let y = -40; y < h; y += 22) {
              x.beginPath();
              x.moveTo(0, y + 26);
              x.quadraticCurveTo(w / 2, y + 20, w, y);
              x.stroke();
            }
          })
        : null;
    this.band(this.surf([...line(-1).reverse(), ...over, ...line(1)]), K.w ?? 0.011, K.th ?? 0.014, toon({ color: map ? "#fff" : K.color, map, shade: K.shade }), O.ink, true);
  }
}
