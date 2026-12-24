"""The anime engine (tools/anime): the pure parts under Node (tracks, blinks, pose mixing by key) and the promises render.mjs makes
about the base figures it downloads (pinned commit, hash, a licence that allows the use). No GPU and no network here: the picture
itself is checked by looking at `render.mjs still`."""
import json
import re
import shutil
import subprocess
import unittest
from pathlib import Path

ANIME = Path(__file__).resolve().parents[1] / "anime"


def node(js: str) -> dict:
    out = subprocess.run(["node", "--input-type=module", "-e", js], capture_output=True, text=True, timeout=30)
    if out.returncode:
        raise AssertionError(out.stderr[-1500:])
    return json.loads(out.stdout)


def lib_without_three() -> str:
    """lib.js with its three.js lines cut: the maths under test needs none of it."""
    src = (ANIME / "src/lib.js").read_text()
    return "\n".join(ln for ln in src.splitlines() if "three" not in ln.lower() or ln.startswith("//"))


@unittest.skipUnless(shutil.which("node"), "node is not installed")
class Maths(unittest.TestCase):
    def test_track_holds_its_ends_and_eases_into_the_key_it_reaches(self):
        r = node(lib_without_three() + """
          const f = track([[1, 0], [2, 10, "lin"], [3, 10], [4, 20, "snap"]]), v = track([[0, [0, 2]], [1, [2, 4], "lin"]]);
          console.log(JSON.stringify({ before: f(0), mid: f(1.5), hold: f(2.5), snap: f(3.01), after: f(9), vec: v(0.5) }));""")
        self.assertEqual(r, {"before": 0, "mid": 5, "hold": 10, "snap": 20, "after": 20, "vec": [1, 3]})

    def test_noise_is_the_same_on_every_run(self):
        js = lib_without_three() + "const r = rng(3); console.log(JSON.stringify([hash(7), noise1(2.4), r(), r()]));"
        self.assertEqual(node(js), node(js))


MTOON = Path.home() / ".cache/mvf/anime/node_modules/@pixiv/three-vrm-materials-mtoon/lib/three-vrm-materials-mtoon.module.js"


@unittest.skipUnless(MTOON.exists(), "the engine's packages are not installed")
class Light(unittest.TestCase):
    def test_the_lines_cel_js_edits_are_still_in_the_pinned_shader(self):
        shader = MTOON.read_text()
        for line in ("gl_FragColor = vec4( col, diffuseColor.a );", "void main() {", "vec3 viewDir = normalize( vViewPosition );",
                     "reflectedLight.directSpecular", "vec4 diffuseColor"):
            self.assertIn(line, shader)


MODEL = Path.home() / ".cache/mvf/anime/models/HairSample_Male.vrm"


@unittest.skipUnless(MODEL.exists() and shutil.which("node"), "the base figures are not downloaded")
class Faces(unittest.TestCase):
    def test_the_parts_of_a_face_are_found_by_name_in_a_vroid_file(self):
        """The names sit on the primitive, where three.js does not look: read as numbers, every brow and mouth order was dropped in silence."""
        line = re.search(r"v\.faceNames = g\.parser\.json(.+?);\n", (ANIME / "src/char.js").read_text()).group(1)
        names = node(f"""import fs from "node:fs"; const b = fs.readFileSync({json.dumps(str(MODEL))}), n = b.readUInt32LE(12), j = JSON.parse(b.subarray(20, 20 + n));
          console.log(JSON.stringify(j{line}));""")
        parts = {x.split("Fcl_")[1] for x in names if "Fcl_" in x}
        self.assertLessEqual({"BRW_Angry", "BRW_Sorrow", "EYE_Joy", "EYE_Angry", "MTH_Fun", "MTH_Down"}, parts)


def act_alone() -> str:
    src = "\n".join(ln for ln in (ANIME / "src/act.js").read_text().splitlines() if not ln.startswith("import"))
    return lib_without_three() + "\n" + src


@unittest.skipUnless(shutil.which("node"), "node is not installed")
class Acting(unittest.TestCase):
    def test_a_move_leans_back_passes_its_mark_and_settles_on_it(self):
        r = node(act_alone() + "const v = Array.from({ length: 101 }, (_, i) => act(i / 100)); "
                 "console.log(JSON.stringify([v[0], Math.min(...v), Math.max(...v), v[100]]));")
        self.assertEqual((r[0], r[3]), (0, 1))
        self.assertAlmostEqual(r[1], -0.05, 2)
        self.assertAlmostEqual(r[2], 1.04, 2)

    def test_the_head_leads_the_hand_and_every_part_ends_on_the_pose(self):
        r = node(act_alone() + """
          const K = [[0, { head: [0], Rh: [0], R: [1, 0, 0] }], [1, { head: [10], Rh: [10], R: [0, 0, 1] }, 0.4, "lin"]], P = ["head", "Rh", "R"];
          console.log(JSON.stringify([blendKeys(K, 1.15, P), blendKeys(K, 2, P)]));""")
        mid, end = r
        self.assertGreater(mid["head"][0], mid["Rh"][0])
        self.assertEqual((end["head"], end["Rh"]), ([10], [10]))
        self.assertGreater(sum(x * x for x in mid["R"]) ** 0.5, 0.98)  # an arc round the shoulder, not a cut through the chest

    def test_a_walking_foot_on_the_ground_stays_where_it_is(self):
        r = node(act_alone() + """
          const z = [0, 0, 0], p = { hips: z, turn: z, chest: z, head: z, L: z, R: z }, o = { period: 1.2, stride: 0.25 }, v = (4 * o.stride) / o.period;
          console.log(JSON.stringify([0.05, 0.2, 0.4, 0.55].map((t) => walk(p, t, o).Lt[2] + v * t)));""")
        for x in r[1:]:
            self.assertAlmostEqual(x, r[0], 6)

    def test_a_statue_does_not_breathe(self):
        js = act_alone() + "const p = { hips: [0, 0, 0] }; console.log(JSON.stringify(alive(p, 3, 1, 0) === p));"
        self.assertTrue(node(js))


class BaseFigures(unittest.TestCase):
    def test_every_model_is_pinned_hashed_and_free_to_use(self):
        d = json.loads((ANIME / "models.json").read_text())
        self.assertIn("CC0", d["licence"])
        for name, m in d["models"].items():
            self.assertRegex(m["url"], r"/[0-9a-f]{40}/", name)
            self.assertRegex(m["sha256"], r"^[0-9a-f]{64}$", name)

    def test_dependencies_are_exact_versions(self):
        deps = json.loads((ANIME / "package.json").read_text())["dependencies"]
        for name, v in deps.items():
            self.assertTrue(re.fullmatch(r"\d+\.\d+\.\d+", v), f"{name} {v}")


@unittest.skipUnless(shutil.which("node"), "node is not installed")
class Usage(unittest.TestCase):
    def test_a_wrong_call_says_how_to_call_it_and_installs_nothing(self):
        env = {"PATH": "/usr/bin:/bin:" + str(Path(shutil.which("node")).parent), "MVF_ANIME_HOME": "/nonexistent/anime"}
        out = subprocess.run(["node", str(ANIME / "render.mjs"), "draw"], capture_output=True, text=True, timeout=30, env=env)
        self.assertEqual(out.returncode, 2)
        self.assertIn("usage: render.mjs still", out.stderr)
        self.assertFalse(Path("/nonexistent/anime").exists())


if __name__ == "__main__":
    unittest.main()
