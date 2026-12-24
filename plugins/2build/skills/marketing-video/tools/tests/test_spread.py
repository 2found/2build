"""Would strangers pass it on: the pitch test before a script, PRE4 on the cold readers' answers, the owner's table."""
import json
import os
import sys
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(TOOLS))
os.environ["MVF_TODAY"] = "2026-10-27"

from mvflib import spread  # noqa: E402
from mvflib.pretest import coldread  # noqa: E402
from test_extensions import mvf, repo  # noqa: E402
from test_mvf import codes, script  # noqa: E402

GOOD = {"swipe_at": None, "tell_a_friend": "the inbox hides mail", "send_to": "my boss: look", "save": False,
        "who_i_followed": "the clerk"}
WIN = {"method": "agent-panel", "winner": "s01-test/H1", "evidence": "x", "retell": "q", "changes": [],
       "decided_at": "2026-10-27"}


class Said(unittest.TestCase):
    def test_a_refusal_is_not_an_answer(self):
        for v in (None, "", "no", "No.", "nothing; it was dull", "không", "không gửi ai", "Không có gì.", "nobody", "None"):
            self.assertFalse(spread.said(v), v)
        for v in ("my sister: this is us", "Không ngờ ông ấy khóc", "Nothing he did worked, he still came", "Notes for Lan"):
            self.assertTrue(spread.said(v), v)


class Gate(unittest.TestCase):
    def setUp(self):
        self.d, self.root = repo()
        os.environ["BABYSIT_HOME"] = str(self.root / "bhome")
        mvf(self.root, "init", "demo", "--product", "Acme")
        self.cd = self.root / "marketing/channels/acme/demo"
        c = json.loads((self.cd / "campaign.json").read_text())
        c.pop("_template")
        (self.cd / "campaign.json").write_text(json.dumps(c))
        self.s = script(warn_notes={"L1": "it needs the seconds"})
        (self.cd / "05-scripts/s01-test.json").write_text(json.dumps(self.s))

    def tearDown(self):
        os.environ.pop("BABYSIT_HOME", None)
        self.d.cleanup()

    def read(self, rnd="r1", **by):
        out = self.cd / "06-pretest" / rnd / "coldread"
        out.mkdir(parents=True, exist_ok=True)
        (out / "s01-test-H1.md").write_text(coldread(self.s, "H1", None))
        for name, a in by.items():
            (out / f"s01-test-H1.{name}.json").write_text(json.dumps({**GOOD, **a}))

    def got(self, told=False):
        return spread.check(self.cd, WIN, "pretest.r1", told)

    def test_a_script_strangers_finish_and_send_passes(self):
        self.read(stranger={}, fan={"send_to": "no"}, genre={"swipe_at": 20})
        self.assertEqual(self.got().items, [])

    def test_no_reader_too_few_or_no_stranger_fails(self):
        self.assertIn("nobody has said", self.got().items[0]["msg"])
        self.read(fan={}, genre={}, donghua={})
        self.assertIn("stranger", self.got().items[0]["msg"])
        self.read(impatient={})
        self.assertEqual(self.got().items, [])

    def test_leaving_at_the_closing_ask_is_not_leaving_the_story(self):
        self.assertEqual(self.s["beats"][-1]["role"], "cta")
        self.read(stranger={"swipe_at": 999}, fan={"swipe_at": 999}, genre={})
        self.assertEqual(self.got().items, [])
        self.read(stranger={"swipe_at": 3}, fan={"swipe_at": 3})
        self.assertIn("2 of 3 readers left", self.got().items[0]["msg"])

    def test_a_script_for_insiders_is_held_to_insiders_and_must_explain_something(self):
        for p, v in (("04-strategy/angles.json", {"angles": [{"id": self.s["angle"], "segment": "A1"}]}),
                     ("02-audience/segments.json", {"segments": [{"id": "A1", "ring": "core"}]})):
            (self.cd / p).parent.mkdir(exist_ok=True)
            (self.cd / p).write_text(json.dumps(v))
        out, new = {"swipe_at": 2, "send_to": "no"}, {"changed_my_view": "he had to do it"}
        self.read(stranger=out, casual=out, fan=new, viewer={})
        self.assertEqual(self.got().items, [])
        self.read(fan={"changed_my_view": "nothing"})
        self.assertIn("explains nothing", self.got().items[0]["msg"])
        self.read("r2", stranger={}, casual={}, fan=new)
        self.assertIn("1 of them read it", self.got().items[0]["msg"])
        self.read("r3", fan={**new, "swipe_at": 2}, viewer={"swipe_at": 3}, stranger={})
        self.assertIn("2 of 2 readers left", self.got().items[0]["msg"])

    def test_readers_who_leave_keep_quiet_and_send_nothing_fail_it(self):
        dull = {"swipe_at": 2, "tell_a_friend": "nothing", "send_to": "no", "who_i_followed": "nobody"}
        self.read(stranger=dull, fan=dull, genre=dull)
        msgs = " ".join(i["msg"] for i in self.got().items)
        self.assertEqual(codes(self.got(), "FAIL"), ["PRE4"] * 3)
        for part in ("left before the end", "send it to anyone", "tell a friend", "followed nobody"):
            self.assertIn(part, msgs)
        self.assertNotIn("the idea is the fault", msgs)
        for r in ("r2", "r10"):  # r10 is later than r2
            self.read(r, stranger=dull, fan=dull, genre=dull)
        self.assertIn("the idea is the fault", self.got().items[0]["msg"])
        self.assertEqual(spread.reads(self.cd, "s01-test", "H1")[0].name, "r10")

    def test_the_writer_cannot_waive_it_and_the_owner_can(self):
        self.read(stranger={"swipe_at": 3, "send_to": "no"}, fan={"swipe_at": 9, "send_to": "no"}, genre={"send_to": "no"})
        (self.cd / "06-pretest/r1/decision.json").write_text(json.dumps(WIN))
        self.s["warn_notes"]["PRE4"] = "readers were tired"
        (self.cd / "05-scripts/s01-test.json").write_text(json.dumps(self.s))
        r = mvf(self.cd, "check", "pretest", ok=False)
        self.assertIn("FAIL PRE4", r.stdout)
        sheet = mvf(self.cd, "sheet", "s01-test").stdout
        self.assertIn("| stranger | 3 s |", sheet)
        self.assertIn("it needs the seconds", sheet)  # a waived warning is shown, not hidden
        mvf(self.cd, "approve", "s01-test", "--verdict", "approved")
        r = mvf(self.cd, "check", "pretest", ok=False)
        self.assertNotIn("FAIL PRE4", r.stdout)
        self.assertIn("WARN PRE4", r.stdout)

    def test_a_line_changed_after_the_last_read_is_named(self):
        self.read(stranger={}, fan={}, genre={})
        self.s["beats"][1]["vo"] = "A line no reader heard."
        (self.cd / "05-scripts/s01-test.json").write_text(json.dumps(self.s))
        self.assertIn("B02", next(i["msg"] for i in self.got().items if i["code"] == "PRE5"))

    def test_pitches_are_shuffled_among_real_titles_with_nothing_marked(self):
        angles = [{"id": "G1", "format": "story", "pitch": "A man comes to stop the teacher he admires."},
                  {"id": "G2", "format": "story", "pitch": "Trần Bình An mở quán."}, {"id": "G3", "format": "demo"}]
        r = spread.check_angles(self.cd, angles, [], [])
        self.assertEqual([i["where"] for i in r.items], ["angles.G2", "angles"])  # a name in G2; nobody has read them
        (self.cd / "04-strategy").mkdir(exist_ok=True)
        (self.cd / "04-strategy/angles.json").write_text(json.dumps({"angles": angles}))
        (self.cd / "03-research").mkdir(exist_ok=True)
        (self.cd / "03-research/research.json").write_text(json.dumps({"top_videos": [
            {"url": "https://x/1", "title": "He tasted the earth #recap #fyp", "views": 4625151}]}))
        mvf(self.cd, "pitch", "--readers", "2")
        text = (self.cd / "06-pretest/pitch/pitch-1.md").read_text()
        self.assertIn("He tasted the earth\n", text)
        for hidden in ("G1", "4625151", "https://x/1", "#recap"):
            self.assertNotIn(hidden, text)
        (self.cd / "06-pretest/pitch/pitch-1.stranger.json").write_text("{}")
        self.assertEqual(len(spread.check_angles(self.cd, angles, [], []).items), 1)


if __name__ == "__main__":
    unittest.main()
