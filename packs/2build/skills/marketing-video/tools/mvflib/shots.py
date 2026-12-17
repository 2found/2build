"""The shot list: each beat's planned shots in film terms (size, subject, fill, angle, move, the word it cuts
on, the place and the view of it), so parallel scene agents build to numbers they can measure on their own
snapshot. A shot may still be a plain string (a planned visible change); only a dict with a `size` is sized.
Script checks are WARN: the list is a plan, and the render is checked against it (mvflib/continuity.py)."""
from __future__ import annotations

from .common import Report, words

# Film shot sizes, closest first, with the share of the frame height the subject fills when `fill` is left out.
SIZES = {"ECU": 0.95, "CU": 0.7, "MCU": 0.55, "MS": 0.45, "MWS": 0.33, "WS": 0.2, "EWS": 0.08}
NEAR = ("ECU", "CU", "MCU", "MS")  # a bust or closer: a face reads at phone size
ANGLES = ("eye", "low", "high", "top", "ots", "pov", "dutch")
NEAR_SHARE = 0.25  # three cuts their maker scored 7 had every character under a third of the frame (2026-11-11)
PACE_S = 4.0


def sized(beat: dict) -> list[dict]:
    return [s for s in beat.get("shots") or [] if isinstance(s, dict) and s.get("size")]


def fill(shot: dict) -> float:
    return float(shot.get("fill") or SIZES.get(str(shot.get("size")).upper(), 0.0))


def _norm(w: str) -> str:
    return "".join(ch for ch in w.lower() if ch.isalnum())


def times(beat: dict, slot: dict) -> list[tuple[dict, float, float]]:
    """(shot, start, end) in video seconds for a beat's sized shots: a shot with `on` starts on the first
    timeline word that matches it at or after the shot before; the others share the time left evenly."""
    shots = sized(beat)
    if not shots:
        return []
    a, b = float(slot["start"]), float(slot["end"])
    ws = slot.get("words") or []
    starts: list[float | None] = []
    floor = a
    for s in shots:
        key = _norm(str(s.get("on") or ""))
        hit = next((float(w["s"]) for w in ws if key and _norm(w["w"]) == key and float(w["s"]) >= floor), None)
        starts.append(hit)
        floor = hit if hit is not None else floor
    starts[0] = a  # the first shot opens the beat, whatever word it names
    for i, s in enumerate(starts):  # fill the gaps between known starts evenly
        if s is None:
            j = next((k for k in range(i + 1, len(starts)) if starts[k] is not None), len(starts))
            lo, hi = starts[i - 1], (starts[j] if j < len(starts) else b)
            step = (hi - lo) / (j - i + 1)
            for k in range(i, j):
                starts[k] = lo + step * (k - i + 1)
    ends = [*starts[1:], b]
    return [(s, round(t0, 3), round(t1, 3)) for s, t0, t1 in zip(shots, starts, ends)]


def check_beat(b: dict, dur: float, where: str, r: Report):
    """V2 (pacing, any shot counts) and SH1 (a sized shot that cannot be built or measured as written)."""
    n = max(1, len(b.get("shots") or []))
    if dur / n > PACE_S:
        r.warn("V2", where, f"{dur:.1f}s on {n} shot(s): plan a visible change about every 3.5s (cut, push, "
               "reveal). List the planned changes in the beat's `shots`; never split a sentence to pass this")
    vo = {_norm(w) for w in words(b.get("vo") or "")}
    for k, s in enumerate(b.get("shots") or []):
        if not isinstance(s, dict):
            continue
        at = f"{where}.shots[{k}]"
        size = str(s.get("size") or "").upper()
        if size not in SIZES:
            r.warn("SH1", at, f"size {s.get('size')!r}: one of {', '.join(SIZES)} (extreme close-up to extreme wide)")
        if not str(s.get("subject") or "").strip():
            r.warn("SH1", at, "no subject: name what the shot is on (whose face, which screen, which object)")
        f = s.get("fill")
        if f is not None and not (isinstance(f, (int, float)) and 0.05 <= f <= 1):
            r.warn("SH1", at, f"fill {f!r}: the subject's share of the frame height, 0.05–1")
        if s.get("angle") and s["angle"] not in ANGLES:
            r.warn("SH1", at, f"angle {s['angle']!r}: one of {', '.join(ANGLES)}")
        if s.get("on") and _norm(str(s["on"])) not in vo:
            r.warn("SH1", at, f"on {s['on']!r} is not a word of this beat's vo: the cut lands on a spoken word")
        if s.get("view") and not s.get("place"):
            r.warn("SH1", at, "a view is a camera setup of a place: name the place too")


def check_video(beats: list[dict], sid: str, r: Report):
    """SH2: the subject is large often enough to read; SH3: one framing held across three cuts."""
    flat = [(b["id"], s) for b in beats for s in sized(b)]
    if len(flat) >= 4:
        near = [s for _, s in flat if str(s["size"]).upper() in NEAR or fill(s) >= SIZES["MS"]]
        if len(near) / len(flat) < NEAR_SHARE:
            r.warn("SH2", sid, f"{len(near)} of {len(flat)} planned shots are a medium shot or closer: a subject "
                   "under a third of the frame is a small figure in an empty phone. Plan the beats about how "
                   "someone takes it as CU/MCU on that face, and the thing a line names as a close shot")
    run = 1
    for (ba, a), (bb, b) in zip(flat, flat[1:]):
        same = (str(a["size"]).upper(), a.get("angle"), a.get("place"), a.get("view")) == \
               (str(b["size"]).upper(), b.get("angle"), b.get("place"), b.get("view"))
        run = run + 1 if same else 1
        if run == 3:
            r.warn("SH3", f"{sid}.{bb}", f"three cuts in a row at {str(b['size']).upper()} from one setup: they read "
                   "as a jump cut; change the size or the angle on the cut (wide, then closer on the word)")


def cell(beat: dict) -> str:
    """The storyboard's Shots cell: `CU Lan's face 70% low push @word [dock/reverse]` per shot."""
    out = []
    for s in beat.get("shots") or []:
        if not isinstance(s, dict):
            out.append(str(s))
            continue
        bits = [str(s.get("size") or "?").upper(), str(s.get("subject") or "")]
        if fill(s):
            bits.append(f"{fill(s):.0%}")
        bits += [str(s[k]) for k in ("angle", "move") if s.get(k)]
        if s.get("on"):
            bits.append(f"@{s['on']}")
        if s.get("place"):
            bits.append(f"[{s['place']}{'/' + str(s['view']) if s.get('view') else ''}]")
        out.append(" ".join(x for x in bits if x))
    return "; ".join(out)


def missing(script: dict, directed: set[str]) -> list[str]:
    """Beats with no sized shot that direction.json does not direct: the shot list is not written for them."""
    if "SH0" in (script.get("warn_notes") or {}):
        return []
    return [b["id"] for b in script.get("beats") or [] if b["id"] not in directed and not sized(b)]
