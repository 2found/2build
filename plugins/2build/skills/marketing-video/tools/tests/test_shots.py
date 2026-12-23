"""The shot list (mvflib/shots.py): sized shots in film terms, their lint (V2, SH1-SH3), their times on the
voice, the storyboard cell, the `mvf next` step that asks for them and the owner's approval that ignores them;
and the continuity check on a render (mvflib/continuity.py: PX7 drift by place or key frame, PX8 small close)."""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(TOOLS))
sys.path.insert(0, str(TOOLS / "tests"))
os.environ.setdefault("MVF_TODAY", "2026-10-27")

from mvflib import flow, shots  # noqa: E402
from mvflib.common import Report  # noqa: E402
from mvflib.lint import lint  # noqa: E402
from mvflib.scaffold import storyboard_md  # noqa: E402
from test_mvf import CAMPAIGN, REFS, codes, script  # noqa: E402

FF = shutil.which("ffmpeg") and shutil.which("ffprobe")


def warns(beat: dict, dur: float = 3.0) -> list[str]:
    r = Report()
    shots.check_beat(beat, dur, "s.B01", r)
    return codes(r, "WARN")


class Lint(unittest.TestCase):
    def test_words_and_sized_shots_both_count_for_pacing(self):
        self.assertIn("V2", warns({"vo": "a b c"}, 9.0))
        self.assertNotIn("V2", warns({"vo": "a b c", "shots": ["push", {"size": "CU", "subject": "x"}]}, 7.0))
        cu = {"size": "CU", "subject": "x"}
        self.assertNotIn("V2", warns({"vo": "a b c", "shots": [{**cu, "move": "crane-up"}]}, 7.0))  # a new framing
        self.assertIn("V2", warns({"vo": "a b c", "shots": [{**cu, "move": "Drift"}]}, 7.0))  # the same one

    def test_a_shot_that_cannot_be_built_warns(self):
        good = {"size": "cu", "subject": "Lan's face", "fill": 0.7, "angle": "low", "on": "never", "place": "dock",
                "view": "reverse"}
        self.assertEqual(warns({"vo": "I will never go", "shots": [good]}), [])
        for bad in ({"size": "XL", "subject": "x"}, {"size": "CU"}, {"size": "CU", "subject": "x", "fill": 3},
                    {"size": "CU", "subject": "x", "angle": "sideways"}, {"size": "CU", "subject": "x", "on": "ocean"},
                    {"size": "CU", "subject": "x", "view": "reverse"}):
            self.assertIn("SH1", warns({"vo": "I will never go", "shots": [bad]}), bad)

    def test_small_subjects_and_one_setup_held_warn(self):
        s = script()
        wide = [{"size": "WS", "subject": "the yard"}, {"size": "EWS", "subject": "hills"}]
        for b in s["beats"]:
            b["shots"] = list(wide)
        found = codes(lint(s, CAMPAIGN, REFS), "WARN")
        self.assertIn("SH2", found)
        self.assertNotIn("SH3", found)  # sizes alternate
        s["beats"][0]["shots"] = [{"size": "CU", "subject": "face"}] * 3
        s["beats"][1]["shots"] = [{"size": "MCU", "subject": "face", "angle": "low"}, {"size": "CU", "subject": "x"}]
        found = codes(lint(s, CAMPAIGN, REFS), "WARN")
        self.assertIn("SH3", found)
        self.assertNotIn("SH2", found)


    def test_time_spent_wide_held_and_level_warn(self):
        def found(beats, slots):
            r = Report()
            shots.check_video(beats, slots, "s", r)
            self.assertFalse({"SH4", "SH5", "SH7"} & set(codes(r, "WARN")))  # suggestions: nothing to answer
            return codes(r)
        cu, ws = {"size": "CU", "subject": "face"}, {"size": "WS", "subject": "yard"}
        slot = lambda k, d: {"start": 10.0 * k, "end": 10.0 * k + d, "words": []}  # noqa: E731
        beats = [{"id": "B01", "shots": [cu, {**cu, "size": "MS"}, {**cu, "angle": "low"}]}, {"id": "B02", "shots": [ws]}]
        w = found(beats, [slot(0, 6.0), slot(1, 6.0)])  # three of four shots are near, half the time is wide
        self.assertIn("SH4", w)
        self.assertIn("SH5", w)  # B02 is one framing for 6 s
        self.assertNotIn("SH2", w)
        w = found(beats, [slot(0, 9.0), slot(1, 3.0)])
        self.assertFalse({"SH4", "SH5"} & set(w), w)
        beats[1]["shots"] = [{**ws, "move": "push"}]  # the camera ends on another framing
        self.assertNotIn("SH5", found(beats, [slot(0, 9.0), slot(1, 6.0)]))
        beats[1]["shots"] = [ws, "then the gate falls"]  # a planned change with no time of its own
        self.assertNotIn("SH5", found(beats, [slot(0, 9.0), slot(1, 6.0)]))
        beats[1] = {"id": "B02", "key_moment": True, "shots": [ws]}
        self.assertIn("SH6", found(beats, [slot(0, 9.0), slot(1, 3.0)]))
        beats[1]["shots"] = [{**ws, "fill": 0.7}]  # an event that fills the frame is a large picture
        self.assertNotIn("SH6", found(beats, [slot(0, 9.0), slot(1, 3.0)]))
        level = [{"id": f"B{k}", "shots": [cu, {**ws, "angle": "eye"}]} for k in range(4)]
        slots = [slot(k, 3.0) for k in range(4)]
        self.assertIn("SH7", found(level, slots))
        level[0]["shots"][0] = level[1]["shots"][0] = {**cu, "angle": "low"}
        self.assertNotIn("SH7", found(level, slots))

    def test_a_list_out_of_the_voices_order_warns(self):
        a, b = {"size": "CU", "subject": "x", "on": "go"}, {"size": "MS", "subject": "y", "on": "never"}
        self.assertIn("SH1", warns({"vo": "I will never go", "shots": [{"size": "WS", "subject": "z"}, a, b]}))
        self.assertEqual(warns({"vo": "I will never go", "shots": [{"size": "WS", "subject": "z"}, b, a]}), [])


class Times(unittest.TestCase):
    SLOT = {"start": 2.0, "end": 6.0, "words": [{"w": "I", "s": 2.1, "e": 2.3}, {"w": "will", "s": 2.3, "e": 2.6},
                                                 {"w": "never,", "s": 3.0, "e": 3.4}, {"w": "go", "s": 4.0, "e": 4.3}]}

    def test_a_shot_cuts_on_its_word_and_the_rest_share_the_time(self):
        beat = {"shots": [{"size": "WS", "subject": "a"}, {"size": "CU", "subject": "b", "on": "Never"},
                          {"size": "MS", "subject": "c"}, "a push (not sized)"]}
        t = [(a, b) for _, a, b in shots.times(beat, self.SLOT)]
        self.assertEqual(t, [(2.0, 3.0), (3.0, 4.5), (4.5, 6.0)])
        self.assertEqual(shots.times({"shots": ["push"]}, self.SLOT), [])

    def test_a_list_out_of_order_is_timed_by_the_voice(self):
        beat = {"shots": [{"size": "WS", "subject": "a"}, {"size": "MS", "subject": "c", "on": "go"},
                          {"size": "CU", "subject": "b", "on": "never"}]}
        self.assertEqual([(s["subject"], a, b) for s, a, b in shots.times(beat, self.SLOT)],
                         [("a", 2.0, 3.0), ("b", 3.0, 4.0), ("c", 4.0, 6.0)])

    def test_storyboard_prints_the_shot_list(self):
        beat = {"id": "B01", "role": "hook", "vo": "x", "shots": [
            {"size": "cu", "subject": "Lan's face", "angle": "low", "move": "push", "act": "jaw set", "on": "never",
             "place": "dock", "view": "reverse"}, "then a whip"]}
        self.assertEqual(shots.cell(beat), "CU Lan's face 70% low push (jaw set) @never [dock/reverse]; then a whip")
        md = storyboard_md({"id": "s01", "beats": [beat]}, {"duration": 2.0, "timing": "estimated",
                                                           "beats": [{"start": 0.0, "end": 2.0}]},
                           {"canvas": "9x16", "W": 1080, "H": 1920}, [], "H1")
        self.assertIn("| Shots |", md)
        self.assertIn("[dock/reverse]", md)


class Next(unittest.TestCase):
    def setUp(self):
        from test_extensions import mvf, repo
        self.d, root = repo()
        os.environ["BABYSIT_HOME"] = str(root / "bhome")
        mvf(root, "init", "demo", "--product", "Acme")
        self.cd = root / "marketing/channels/acme/demo"
        c = json.loads((self.cd / "campaign.json").read_text())
        c.pop("_template")
        (self.cd / "campaign.json").write_text(json.dumps(c))
        self.sp = self.cd / "05-scripts/s01-test.json"
        self.sp.write_text(json.dumps(script()))
        for sid in ("s02-b", "s03-c"):
            (self.cd / f"05-scripts/{sid}.json").write_text(json.dumps(script(id=sid)))
        (self.cd / "06-pretest/r1").mkdir(parents=True)
        (self.cd / "06-pretest/r1/decision.json").write_text(json.dumps(
            {"method": "simulated-panel", "winner": "s01-test/H1", "evidence": "x", "retell": "q",
             "decided_at": "2026-10-27"}))
        flow.approve(self.cd, "s01-test", "approved", "", None)

    def tearDown(self):
        os.environ.pop("BABYSIT_HOME", None)
        self.d.cleanup()

    def nxt(self):
        return flow.next_action(self.cd, lambda st: Report(), lambda sid: 0)

    def test_the_shot_list_comes_before_the_scaffold(self):
        x = self.nxt()
        self.assertIn("write the shot list", x["what"])
        self.assertIn("B01, B02, B03", x["what"])
        s = json.loads(self.sp.read_text())
        for b in s["beats"][:2]:
            b["shots"] = [{"size": "MS", "subject": "the phone"}]
        self.sp.write_text(json.dumps(s))
        (self.cd / "07-video/s01-test").mkdir(parents=True)
        (self.cd / "07-video/s01-test/direction.json").write_text(json.dumps({"beats": {"B03": {"shots": []}}}))
        self.assertEqual(self.nxt()["run"], "mvf scaffold s01-test")  # B03 is directed in direction.json
        self.assertIsNone(flow.owner_drift(self.cd, "s01-test"))  # a shot list is not a line the owner read
        s["beats"][0]["vo"] = "A new line."
        self.sp.write_text(json.dumps(s))
        self.assertIn("changed after", flow.owner_drift(self.cd, "s01-test"))

    def test_an_answered_sh0_skips_the_shot_list(self):
        s = json.loads(self.sp.read_text())
        s["warn_notes"] = {"SH0": "one continuous screen recording"}
        self.sp.write_text(json.dumps(s))
        self.assertEqual(self.nxt()["run"], "mvf scaffold s01-test")

    def test_the_campaign_answers_sh0_for_every_script(self):
        c = json.loads((self.cd / "campaign.json").read_text())
        (self.cd / "campaign.json").write_text(json.dumps({**c, "warn_notes": {"SH0": "screen recordings only"}}))
        self.assertEqual(self.nxt()["run"], "mvf scaffold s01-test")


class People(unittest.TestCase):
    def test_only_a_plan_with_nobody_in_it_says_no(self):
        page, lan = {"size": "CU", "subject": "the page"}, {"size": "CU", "subject": "Lan", "act": "jaw set"}
        self.assertFalse(shots.people({"beats": [{"id": "B01", "shots": [page]}]}, {}))
        self.assertTrue(shots.people({"beats": [{"id": "B01", "shots": [page, lan]}]}, {}))
        self.assertTrue(shots.people({"beats": [{"id": "B01"}]}, {}))  # nothing planned: nobody can tell
        directed = {"beats": {"B01": {"shots": [{"layers": [{"rig": "chibi"}]}]}}}
        self.assertTrue(shots.people({"beats": [{"id": "B01", "shots": [page]}]}, directed))
        self.assertFalse(shots.people({"beats": [{"id": "B01"}]}, {"beats": {"B01": {"shots": [{"effects": ["bars"]}]}}}))


@unittest.skipUnless(FF, "needs ffmpeg")
class Continuity(unittest.TestCase):
    TL = {"duration": 8.0, "beats": [{"id": f"B0{i + 1}", "start": 2.0 * i, "end": 2.0 * i + 2, "words": []}
                                     for i in range(4)]}

    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory()
        cls.video = Path(cls.tmp.name) / "master.mp4"
        cols = ["0x808080", "0x858585", "0x7c7c7c", "0xd02020"]  # three of one grey, then a red beat
        ins = [a for c in cols for a in ("-f", "lavfi", "-i", f"color=c={c}:s=180x320:r=30:d=2")]
        subprocess.run(["ffmpeg", "-hide_banner", "-loglevel", "error", "-y", *ins, "-filter_complex",
                        "concat=n=4:v=1:a=0", "-pix_fmt", "yuv420p", str(cls.video)], check=True)

    @classmethod
    def tearDownClass(cls):
        cls.tmp.cleanup()

    def run_check(self, beats=None, keyframe_at=None):
        from mvflib import continuity
        kf = None
        if keyframe_at is not None:
            kf = Path(self.tmp.name) / "keyframe.json"
            kf.write_text(json.dumps({"at": keyframe_at}))
        return continuity.check(self.video, self.TL, {"beats": beats or []}, None, kf)

    def where(self, rep, code):
        return [i["where"] for i in rep.items if i["code"] == code and i["level"] == "WARN"]

    def test_without_places_nothing_is_compared(self):
        self.assertEqual(self.where(self.run_check(), "PX7"), [])  # across places the colours are meant to change

    def test_a_named_place_is_grouped_apart(self):
        beats = [{"id": f"B0{i}", "shots": [{"size": "WS", "subject": "x", "place": "yard"}]} for i in (1, 2, 3)]
        beats.append({"id": "B04", "shots": [{"size": "WS", "subject": "x", "place": "forge"}]})
        self.assertEqual(self.where(self.run_check(beats), "PX7"), [])
        beats[3]["shots"][0]["place"] = "yard"  # the red beat now claims the grey place
        self.assertEqual(self.where(self.run_check(beats), "PX7"), ["master.mp4.B04.1"])
        self.assertEqual(self.where(self.run_check(beats, keyframe_at=1.0), "PX7"), ["master.mp4.B04.1"])
        self.assertIn("the key frame", next(i["msg"] for i in self.run_check(beats, 1.0).items if i["code"] == "PX7"))

    def test_a_close_shot_on_an_empty_frame_is_small(self):
        beats = [{"id": "B02", "shots": [{"size": "CU", "subject": "Lan's face"}]},
                 {"id": "B03", "shots": [{"size": "WS", "subject": "the yard"}]}]
        rep = self.run_check(beats)
        msg = next(i["msg"] for i in rep.items if i["code"] == "PX8")
        self.assertIn("B02.1 CU Lan's face", msg)
        self.assertNotIn("B03", msg)


if __name__ == "__main__":
    unittest.main()
