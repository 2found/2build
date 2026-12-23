"""`mvf doctor`: a machine without the image generator is ready, because code draws the picture."""
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from mvflib import art, doctor  # noqa: E402


class ImageIsOptional(unittest.TestCase):
    def rows(self, setup: str | None):
        with tempfile.TemporaryDirectory() as d:
            if setup is not None:
                for name, body in (("generate-image", ""), ("setup", setup)):
                    (Path(d) / name).write_text(f"#!/bin/sh\n{body}\n")
                    (Path(d) / name).chmod(0o755)
            with mock.patch.object(art, "image_gen_dir", lambda: Path(d)):
                return [x for x in doctor.checks(None, False) if x["area"] == "image"]

    def test_nothing_about_images_blocks_or_asks_for_a_download(self):
        for setup in (None, "exit 1"):
            rows = self.rows(setup)
            self.assertEqual([(x["state"], x["fix"]) for x in rows], [("INFO", "")], setup)
            self.assertIn("optional", rows[0]["what"])

    def test_the_cutout_licence_is_named_once_it_can_be_used(self):
        self.assertEqual([x["state"] for x in self.rows("exit 0")][0], "OK")
        self.assertIn("RMBG-1.4 cutouts", self.rows("exit 0")[1]["what"])


if __name__ == "__main__":
    unittest.main()
