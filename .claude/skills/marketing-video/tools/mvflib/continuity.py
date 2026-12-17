"""Continuity on the rendered master, once per export: does each beat (or each planned shot) keep the look of
the rest of its place, and of the key frame, and does a shot planned close come out close. Scene agents
build in parallel, and one that drifts (another palette, another light) is caught here before a viewer
sees it. All WARN: a colour profile stands in for an eye, and the frames are still looked at.

A unit is a planned shot when the beat has a sized shot list (mvflib/shots.py), else the whole beat. Only
units in a named `place` are compared, with the others in that place: across places the colours are meant
to change, and a whole-video comparison only finds the changes of place."""
from __future__ import annotations

import json
import subprocess
from pathlib import Path

import numpy as np

from . import shots as shotlist
from .common import Report

FPS = 2.0
W_PX = 64
# Drift: the distance (0-1, see _tv) of a unit from its place over this bar. On 28 delivered cuts (2026-12-17, none
# naming places) neighbouring beats of one place sat 0.02-0.06 apart, a beat sat a median 0.03-0.14 from the rest of
# its video, and every beat over 0.15 was a change of place or light (a dark explosion in a kitchen story, a
# floating island, a real product screen, a night recolour); a flat grey turned red is 0.36.
DRIFT_FLOOR = 0.15
FLAT_CLOSE = 0.6     # a close shot whose frame is this much one flat colour came out small (picture.py PX6 data)
MIN_GROUP = 3


def _frames(path: Path) -> tuple[np.ndarray, int]:
    from .picture import _probe
    W, H, _ = _probe(path)
    h = max(2, round(W_PX * H / W / 2) * 2)
    raw = subprocess.run(["ffmpeg", "-hide_banner", "-loglevel", "error", "-i", str(path), "-vf",
                          f"fps={FPS:g},scale={W_PX}:{h}", "-pix_fmt", "rgb24", "-f", "rawvideo", "-"],
                         capture_output=True, check=True).stdout
    return np.frombuffer(raw, dtype=np.uint8).reshape(-1, h, W_PX, 3), h


QS = np.linspace(0.02, 0.98, 25)


def _hist(px: np.ndarray) -> np.ndarray:
    """The colours as 25 quantiles of each RGB channel: a shade that moves a little moves the profile a little,
    where a binned histogram jumps when a flat colour crosses a bin edge."""
    return np.quantile(px.reshape(-1, 3).astype(np.float64), QS, axis=0)


def _flat(px: np.ndarray) -> float:
    q = (px.reshape(-1, 3) >> 4).astype(np.int32)
    k = (q[:, 0] << 8) | (q[:, 1] << 4) | q[:, 2]
    return float(np.bincount(k, minlength=4096).max() / k.size)


def _tv(a: np.ndarray, b: np.ndarray) -> float:
    """Per-channel earth mover's distance between two quantile profiles, as a share of the 0-255 range."""
    return float(np.abs(a - b).mean() / 255)


def units(script: dict | None, tl: dict) -> list[dict]:
    """{id, start, end, place, shot} for every planned shot, or every beat without a shot list."""
    by_id = {b["id"]: b for b in (script or {}).get("beats") or []}
    out = []
    for slot in tl.get("beats") or []:
        timed = shotlist.times(by_id.get(slot["id"], {}), slot)
        if not timed:
            out.append({"id": slot["id"], "start": slot["start"], "end": slot["end"], "place": None, "shot": None})
        for k, (s, a, b) in enumerate(timed):
            out.append({"id": f"{slot['id']}.{k + 1}", "start": a, "end": b, "place": s.get("place"), "shot": s})
    return out


def measure(fr: np.ndarray, keep: np.ndarray, us: list[dict]) -> list[dict]:
    """Each unit's mean colour histogram over its frames (0.2 s in from each edge) and its middle frame's flat share."""
    n = len(fr)
    out = []
    for u in us:
        i0 = int(np.ceil((u["start"] + 0.2) * FPS))
        i1 = int(np.floor((u["end"] - 0.2) * FPS))
        mid = min(n - 1, max(0, int(round((u["start"] + u["end"]) / 2 * FPS))))
        idx = [i for i in range(i0, i1 + 1) if 0 <= i < n] or [mid]
        h = _hist(np.concatenate([fr[i][keep] for i in idx]))
        out.append({**u, "hist": h, "flat": _flat(fr[mid][keep])})
    return out


def drift(ms: list[dict], key: tuple[float, np.ndarray] | None) -> list[tuple[dict, float, float, str]]:
    """(unit, distance, bar, reference) for each unit unlike its group. The reference is the key frame for the
    group that holds it, else the median histogram of the group's other units."""
    groups: dict = {}
    for m in ms:
        if m["place"]:
            groups.setdefault(m["place"], []).append(m)
    hits = []
    for place, g in groups.items():
        ref, name = None, f"the rest of place {place!r}"
        if key and any(m["start"] <= key[0] < m["end"] for m in g):
            ref, name = key[1], f"the key frame (place {place!r})"
        elif len(g) < MIN_GROUP:
            continue
        for m in g:
            v = _tv(m["hist"], ref if ref is not None else _median([x["hist"] for x in g if x is not m]))
            if v > DRIFT_FLOOR:
                hits.append((m, v, DRIFT_FLOOR, name))
    seen, out = set(), []
    for h in sorted(hits, key=lambda x: -x[1]):
        if h[0]["id"] not in seen:
            seen.add(h[0]["id"])
            out.append(h)
    return out


def _median(hs: list[np.ndarray]) -> np.ndarray:
    return np.median(np.array(hs), axis=0)


def check(path: Path, tl: dict, script: dict | None, cap_band: tuple[float, float] | None = None,
          keyframe: Path | None = None) -> Report:
    r = Report()
    where = Path(path).name
    try:
        fr, h = _frames(path)
    except (subprocess.CalledProcessError, OSError, ValueError, KeyError, IndexError) as e:
        r.warn("PX7", where, f"could not read the frames for the continuity check: {e}")
        return r
    keep = np.ones((h, W_PX), dtype=bool)
    if cap_band:
        keep[int(cap_band[0] * h):int(np.ceil(cap_band[1] * h)), :] = False
    ms = measure(fr, keep, units(script, tl))
    key = None
    if keyframe and keyframe.is_file():
        at = float(json.loads(keyframe.read_text()).get("at") or 0)
        key = (at, _hist(fr[min(len(fr) - 1, int(round(at * FPS)))][keep]))

    hits = drift(ms, key)
    for m, v, bar, name in hits[:6]:
        r.warn("PX7", f"{where}.{m['id']}", f"{m['start']:.1f}–{m['end']:.1f}s does not look like {name} "
               f"(colour distance {v:.2f}, bar {bar:.2f}): a scene agent drifted (palette, light, ground), or the "
               "shot is somewhere else and its `place` is wrong. Lay its snapshot beside the key frame; fix the "
               "scene, or the shot list")

    close = [m for m in ms if m["shot"] and (str(m["shot"]["size"]).upper() in shotlist.NEAR
                                             or shotlist.fill(m["shot"]) >= shotlist.SIZES["MS"])]
    small = [m for m in close if m["flat"] >= FLAT_CLOSE]
    if small:
        r.warn("PX8", where, "planned close, rendered small: " + ", ".join(
            f"{m['id']} {str(m['shot']['size']).upper()} {m['shot'].get('subject', '')} ({m['flat']:.0%} one flat colour)"
            for m in small[:8]) + ". Cut in until the subject reaches its fill, or change the shot list")
    named = [m for m in ms if m["place"]]
    r.info("PX7", where, f"continuity on {len(named)} of {len(ms)} units in {len({m['place'] for m in named})} named "
           "place(s) (a shot without a `place` is not compared)"
           + (", against the key frame" if key else "") + f"; {len(hits)} drifted, {len(small)} of {len(close)} close shots small")
    return r
