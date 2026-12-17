"""The CSS 3D set rig (templates/kit/lt3d.js) under Node with a stub DOM: the rez S.views picks per card, the
silhouette's blur kept in screen px, the framing gate that logs a console error `hyperframes check` fails on,
and its size table kept equal to the shot list's (mvflib/shots.py SIZES)."""
import json
import re
import shutil
import subprocess
import sys
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(TOOLS))

from mvflib import shots  # noqa: E402

RIG = TOOLS / "templates/kit/lt3d.js"

# A DOM just wide enough for the rig's build and frame(): elements with style, attributes and children; a figure's
# bounding box from the scale LT.put was given (100 x 300 at s 1, feet at the origin).
STUB = r"""
const errors = [];
console.error = (m) => errors.push(String(m));
class El {
  constructor() { this.children = []; this.attrs = {}; this.dataset = {};
    const st = {}; st.setProperty = (k, v) => { st[k] = v; }; this.style = st; }
  appendChild(c) { this.children.push(c); return c; }
  insertBefore(c) { this.children.unshift(c); return c; }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return this.attrs[k]; }
  removeAttribute(k) { delete this.attrs[k]; }
  querySelectorAll() { return []; }
  set innerHTML(h) { this._s = lastS; } get innerHTML() { return ""; }
  getBBox() { const s = this._s || 1; return { x: -50 * s, y: -300 * s, width: 100 * s, height: 300 * s }; }
}
let lastS = 1;
globalThis.document = { createElement: () => new El(), createElementNS: () => new El() };
globalThis.window = globalThis;
globalThis.LT = { CAST: { kid: { size: { h: 300 } } }, put: (k, o, x, y, s) => { lastS = s; return "<g/>"; } };
"""


def run(body: str) -> dict:
    js = STUB + RIG.read_text() + "\n" + body
    out = subprocess.run(["node", "-e", js], capture_output=True, text=True, timeout=30)
    if out.returncode:
        raise AssertionError(out.stderr)
    return json.loads(out.stdout)


SET = """
const S = LT3D.stage(new El(), { id: "T", w: 1080, h: 1920, P: 1500 });
const kid = S.card("kid", { key: "kid", at: [0, 0, 0], height: 300 });
const sharp = S.card("sharp", { key: "kid", at: [0, 0, 0], height: 300, rez: 4 });
const sil = S.card("sil", { key: "kid", at: [0, 0, 0], height: 300, back: true });
"""


@unittest.skipUnless(shutil.which("node"), "node is not installed")
class Lt3dTest(unittest.TestCase):
    def test_rez_follows_the_closest_view(self):
        r = run(SET + """
S.views({ far: { z: 1400, h: 150 }, near: { z: 700, h: 150 } });
S.views();  // a read of the map, as a set's views are spread into a scene's own
const p = S.check("near").kid.p;
console.log(JSON.stringify({ k: kid.k, sharp: sharp.k, p }));""")
        self.assertEqual(r["k"], min(8, max(3, -(-r["p"] // 1) + 1)))
        self.assertGreater(r["k"], 3)  # the near view magnifies the card past the old fixed 3
        self.assertEqual(r["sharp"], 4)  # an explicit rez is kept

    def test_rez_ignores_a_view_the_card_is_behind(self):
        r = run(SET + """
S.views({ far: { z: 1400, h: 150 }, past: { z: -200, h: 150 } });
console.log(JSON.stringify({ k: kid.k }));""")
        self.assertEqual(r["k"], 3)

    def test_silhouette_blur_is_screen_px(self):
        r = run(SET + """
S.views({ far: { z: 1400, h: 150 }, near: { z: 700, h: 150 } });
const out = {};
for (const v of ["far", "near"]) { S.view(v); out[v] = { f: sil.svg.style.filter, k: sil.k, p: sil.p }; }
console.log(JSON.stringify(out));""")
        for v in ("far", "near"):
            css = float(re.search(r"blur\(([\d.]+)px\)", r[v]["f"]).group(1))
            self.assertIn("brightness(0.12)", r[v]["f"])
            self.assertAlmostEqual(css * r[v]["p"] / r[v]["k"], 10, delta=0.05)

    def test_frame_gate_logs_a_subject_under_its_size(self):
        r = run(SET + """
S.views({ far: { z: 1400, h: 150, frame: { kid: "MS" } }, near: { z: 300, h: 150, frame: { kid: "WS" } },
          typo: { z: 700, h: 150, frame: { kidd: "MS", kid: "XX" } } });
console.log(JSON.stringify({ errors, far: S.check("far").kid.fill, near: S.check("near").kid.fill }));""")
        errs = r["errors"]
        self.assertLess(r["far"], 0.45 * 0.9)
        self.assertGreater(r["near"], 0.2)
        self.assertTrue(any('view "far": kid fills' in e and "MS wants 45%" in e for e in errs), errs)
        self.assertFalse(any('view "near"' in e for e in errs), errs)
        self.assertTrue(any('no card "kidd"' in e for e in errs), errs)
        self.assertTrue(any("size XX" in e for e in errs), errs)
        self.assertTrue(all(e.startswith("lt3d T ") for e in errs), errs)

    def test_size_table_matches_the_shot_list(self):
        m = re.search(r"const SIZES = (\{[^}]*\})", RIG.read_text())
        js = json.loads(re.sub(r"(\w+):", r'"\1":', m.group(1)))
        self.assertEqual(js, shots.SIZES)


if __name__ == "__main__":
    unittest.main()
