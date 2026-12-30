"""OmniVoice (k2-fsa/OmniVoice, open weights) as an mvf voice engine: clone a reference
voice or design a new one, voiced locally; tinyasr (Whisper where it has no word times)
times each word for the captions.

No voices ship with it. A clone reference is yours: <campaign>/voices/<name>.wav + .txt
(the words it says), the repo's .babysit/marketing-video/voices/, or ~/.babysit/marketing-video/voices/
for every campaign on this machine (a voice used once is saved there) — or design one with
`mvf voice-design` and pick a candidate.

The worker needs torch, OmniVoice and Whisper, and Node 22+ for tinyasr. By default it runs in an ephemeral uv
environment (first run downloads ~2 GB of wheels and the model weights from Hugging
Face); set MVF_OMNIVOICE_PYTHON to a Python that already has them to skip that.
"""
from __future__ import annotations

import os
from pathlib import Path

from mvflib.extensions import Voice

HERE = Path(__file__).resolve().parent
# torch/torchaudio/torchcodec are pinned as a matching set: unpinned, uv paired torch 2.7
# with torchcodec 0.17, whose dylib fails to load (Symbol not found: _aoti_torch_device_type_mps).
DEPS = ("omnivoice", "torch>=2.7,<2.8", "torchaudio>=2.7,<2.8", "torchcodec>=0.4,<0.5", "transformers", "num2words",
        "regex", "numpy", "soundfile")


def _command() -> list[str]:
    py = os.environ.get("MVF_OMNIVOICE_PYTHON", "").strip()
    if py:
        return [py, str(HERE / "tts_omnivoice.py")]
    return ["uv", "run", "--no-project", "--python", "3.12", *[x for d in DEPS for x in ("--with", d)],
            "python", str(HERE / "tts_omnivoice.py")]


VOICES = {
    "omnivoice": Voice(
        "OmniVoice local TTS (clone a reference or design a voice) + tinyasr/Whisper word timing; needs uv or $MVF_OMNIVOICE_PYTHON",
        modes=("take", "design", "rehear"),
        command=_command(),
        opts={"asr-model": "word timing: tinyasr or a Whisper model (default tinyasr; openai/whisper-small for a language it cannot time)"},
    ),
}
