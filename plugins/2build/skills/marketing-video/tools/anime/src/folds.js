// folds.js: the folds an animator paints on a garment. White = the cloth's own colour; the wedges multiply it toward the shade.
import { draw } from "./toon.js";
import { rng, lerp } from "./lib.js";
const wedge = (x, x0, y0, x1, y1, w0, w1, bend, a) => {
  // a hard-edged fold, thin at one end
  const nx = -(y1 - y0),
    ny = x1 - x0,
    L = Math.hypot(nx, ny) || 1,
    mx = (x0 + x1) / 2 + (nx / L) * bend,
    my = (y0 + y1) / 2 + (ny / L) * bend,
    X = nx / L,
    Y = ny / L;
  x.fillStyle = `rgba(${a})`;
  x.beginPath();
  x.moveTo(x0 - X * w0, y0 - Y * w0);
  x.quadraticCurveTo(mx, my, x1 - X * w1, y1 - Y * w1);
  x.lineTo(x1 + X * w1, y1 + Y * w1);
  x.quadraticCurveTo(mx + X * (w0 + w1), my + Y * (w0 + w1), x0 + X * w0, y0 + Y * w0);
  x.fill();
};
export const FOLD = { deep: "104,112,168,0.62", mid: "150,156,200,0.5", line: "60,62,110,0.75", light: "255,255,255,0.35" };
const band = (x, w, h, B) => {
  if (!B) return;
  const y = h * (1 - B.w);
  x.fillStyle = B.color;
  x.fillRect(0, y, w, h - y);
  if (B.line) {
    x.fillStyle = B.line;
    x.fillRect(0, y - h * 0.008, w, h * 0.008);
    x.fillRect(0, h * 0.992, w, h * 0.008);
  }
  if (B.motif) B.motif(x, w, h, y);
};
// a garment that carries its own colours keeps `color: "#fff"` on the material and passes base here
export function foldMap(kind, o = {}) {
  const r = rng(o.seed || 1),
    F = { ...FOLD, ...o.fold };
  return draw(1024, 1024, (x, w, h) => {
    x.fillStyle = o.base || "#fff";
    x.fillRect(0, 0, w, h);
    if (o.grad) {
      const g = x.createLinearGradient(0, 0, 0, h);
      o.grad.forEach(([k, c]) => g.addColorStop(k, c));
      x.fillStyle = g;
      x.fillRect(0, 0, w, h);
    }
    if (o.pattern) o.pattern(x, w, h);
    if (kind === "skirt") {
      const n = o.n || 15;
      for (let i = 0; i < n; i++) {
        const u = ((i + r() * 0.7) / n) * w,
          top = r() < 0.55 ? 0 : h * r() * 0.4,
          d = (r() - 0.5) * w * 0.05,
          q = r();
        for (const s of [0, -w, w]) {
          wedge(x, u + s, top, u + d + s, h, 2, 9 + 17 * q, (r() - 0.5) * 14, q > 0.4 ? F.deep : F.mid);
          if (q > 0.6) wedge(x, u + s + 13 + 20 * q, top + 90, u + d + s + 22 + 20 * q, h, 0.5, 2.2, 5, F.line);
        }
      }
    }
    if (kind === "sleeve")
      for (let i = 0; i < 12; i++) {
        const u = r() * w,
          v = r() * h * 0.45,
          len = h * (0.25 + 0.5 * r()),
          d = (r() - 0.5) * w * 0.22;
        for (const s of [0, -w, w])
          wedge(x, u + s, v, u + d + s, v + len, 1.5, 7 + 12 * r(), (r() - 0.5) * 60, r() > 0.45 ? F.deep : F.mid);
      }
    if (kind === "torso") {
      // from the belt up, from the armpits in, along the lapel
      for (let i = 0; i < 11; i++) {
        const u = lerp(0.18, 0.82, (i + r() * 0.6) / 11) * w;
        wedge(
          x,
          u,
          h * 0.93,
          u + (u / w - 0.5) * 130 + (r() - 0.5) * 60,
          h * (0.74 - 0.22 * r()),
          8 + 6 * r(),
          1,
          (r() - 0.5) * 24,
          r() > 0.4 ? F.deep : F.mid,
        );
      }
      for (const s of [1, -1])
        for (let i = 0; i < 6; i++) {
          const X = w * (0.5 - s * 0.31),
            Y = h * (0.26 + 0.05 * i);
          wedge(x, X, Y, X + s * w * (0.09 + 0.13 * r()), Y + h * (0.05 + 0.17 * r()), 8, 1, s * 18, r() > 0.45 ? F.deep : F.mid);
        }
    }
    band(x, w, h, o.band);
  });
}
