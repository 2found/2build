"""The board (mvflib/board.py): one still per planned shot, its sheets and brief, the `mvf next` steps round it and
the export that refuses a scene still blocked."""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

TOOLS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(TOOLS))
sys.path.insert(0, str(TOOLS / "tests"))
os.environ.setdefault("MVF_TODAY", "2026-10-27")

from mvflib import board, export  # noqa: E402
from test_shots import Next  # noqa: E402

FF = shutil.which("ffmpeg")
SCRIPT = {"id": "s01", "beats": [
    {"id": "B01", "shots": [{"size": "WS", "subject": "yard"}, {"size": "CU", "subject": "THE PLAN", "on": "go"}]},
    {"id": "B02"}]}
TL = {"duration": 8.0, "beats": [
    {"id": "B01", "start": 0.0, "end": 4.0, "words": [{"w": "We", "s": 0.1, "e": 0.3}, {"w": "go", "s": 2.0, "e": 2.4}]},
    {"id": "B02", "start": 4.0, "end": 8.0, "words": [{"w": "home", "s": 4.2, "e": 4.6}]}]}


class Board(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.cd = Path(self.tmp.name)
        self.proj = self.cd / "07-video/s01/9x16"
        for d in ("review", "compositions"):
            (self.proj / d).mkdir(parents=True)
        (self.cd / "s.json").write_text(json.dumps(SCRIPT))
        (self.proj / "mvf.json").write_text(json.dumps({"script": "s.json", "canvas": "9x16"}))
        (self.proj / "timeline.json").write_text(json.dumps(TL))

    def tearDown(self):
        self.tmp.cleanup()

    def test_one_still_per_shot_and_one_for_a_beat_without_a_list(self):
        self.assertEqual([(x["id"], x["at"], x["heard"]) for x in board.stills(SCRIPT, TL)],
                         [("B01.1", 1.0, "We"), ("B01.2", 3.0, "go"), ("B02.1", 6.0, "home")])

    @unittest.skipUnless(FF, "needs ffmpeg")
    def test_the_brief_shows_the_stills_and_never_the_plan(self):
        def shoot(cd, proj, ats):
            out = []
            for k in range(len(ats)):
                p = self.cd / f"{k}.png"
                subprocess.run([FF, "-loglevel", "error", "-y", "-f", "lavfi", "-i", "color=c=red:s=108x192",
                                "-frames:v", "1", str(p)], check=True)
                out.append(p)
            return out
        with mock.patch.object(board, "_snapshot", shoot):
            out, n = board.brief(self.cd, self.proj)
        self.assertEqual((out.name, n), ("board-brief-v1.md", 3))
        self.assertTrue((self.proj / "review/board-v1-1.jpg").is_file())
        text = out.read_text()
        self.assertIn("| B01.2 | 2.0 | go |", text)
        self.assertNotIn("THE PLAN", text)
        self.assertIsNone(board.answer(self.proj))  # the brief's own template line is no verdict
        (self.proj / "review/board-v1.md").write_text("Verdict: FIX\nRed items: B01.2 her face is cut; B02.1 empty\n")
        a = board.answer(self.proj)
        self.assertEqual((a["verdict"], a["round"], [x["what"] for x in a["red"]]),
                         ("FIX", 1, ["B01.2 her face is cut", "B02.1 empty"]))

    @unittest.skipUnless(FF, "needs ffmpeg")
    def test_every_count_of_shots_makes_a_sheet(self):
        png = self.cd / "a.png"
        subprocess.run([FF, "-loglevel", "error", "-y", "-f", "lavfi", "-i", "color=c=red:s=192x108", "-frames:v", "1",
                        str(png)], check=True)
        for n, sheets in ((1, 1), (5, 1), (6, 1), (11, 2)):
            got = board.sheets([png] * n, [f"B{k}" for k in range(n)], self.cd / f"n{n}", 1920, 1080)
            self.assertEqual(len(got), sheets, n)

    def test_a_blocked_scene_is_not_delivered(self):
        (self.proj / "compositions/B01.html").write_text('<div data-mvf="blocked"></div>')
        self.assertEqual(board.blocked(self.proj), ["B01"])
        with self.assertRaisesRegex(SystemExit, "not animated"):
            export.export(self.cd, self.proj, ["tiktok"])


class Steps(Next):
    """`mvf next` from the blocked scenes to the animated ones."""
    test_the_shot_list_comes_before_the_scaffold = test_an_answered_sh0_skips_the_shot_list = None
    test_the_campaign_answers_sh0_for_every_script = None

    def plan(self, shot, **notes):
        s = json.loads(self.sp.read_text())
        for b in s["beats"]:
            b["shots"] = [shot]
        self.sp.write_text(json.dumps({**s, "warn_notes": notes}))

    def test_no_key_frame_or_board_when_nobody_acts_or_the_script_says_why(self):
        proj = self.cd / "07-video/s01-test/9x16"
        (proj / "compositions").mkdir(parents=True)
        (proj / "mvf.json").write_text("{}")
        scene = proj / "compositions/B01.html"
        scene.write_text('<div data-mvf="placeholder"></div>')
        lan = {"size": "CU", "subject": "Lan", "act": "jaw set"}
        self.plan(lan)
        self.assertIn("mvf keyframe", self.nxt()["run"])
        self.plan(lan, KF0="the look of episode 3")
        self.assertIn("block the scenes", self.nxt()["what"])
        for shot, notes in ((lan, {"KF0": "episode 3", "BD0": "one held close-up"}), ({"size": "CU", "subject": "page"}, {})):
            scene.write_text('<div data-mvf="placeholder"></div>')
            self.plan(shot, **notes)
            self.assertIn("build the scenes ['B01']", self.nxt()["what"])
            scene.write_text("<div></div>")
            self.assertIn("mvf score", self.nxt()["run"])

    def test_block_board_fix_board_animate(self):
        proj = self.cd / "07-video/s01-test/9x16"
        for d in ("review", "compositions"):
            (proj / d).mkdir(parents=True)
        (proj / "mvf.json").write_text("{}")
        (proj / "review/keyframe.jpg").write_text("x")
        scene = proj / "compositions/B01.html"
        scene.write_text('<div data-mvf="placeholder"></div>')
        self.assertIn("block the scenes", self.nxt()["what"])
        scene.write_text('<div data-mvf="blocked"></div>')
        self.assertEqual(self.nxt()["run"], "mvf board s01-test/9x16")
        (proj / "review/board-brief-v1.md").write_text("x")
        self.assertIn("one still per shot", self.nxt()["what"])  # the brief is written, nobody has answered it
        (proj / "review/board-v1.md").write_text("Verdict: FIX\nRed items: B01.1 small\n")
        x = self.nxt()
        self.assertEqual((x["run"], "each kind of fault" in x["what"]), ("mvf board s01-test/9x16", True))
        (proj / "review/board-brief-v2.md").write_text("x")
        (proj / "review/board-v2.md").write_text("Verdict: FIX\nRed items: B01.1 small\n")
        self.assertIn("animate the blocked scenes ['B01']", self.nxt()["what"])  # two rounds, then the notes travel on
        scene.write_text("<div></div>")
        self.assertIn("mvf score", self.nxt()["run"])


if __name__ == "__main__":
    unittest.main()
