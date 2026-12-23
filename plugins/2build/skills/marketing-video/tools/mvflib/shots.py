"""The shot list: each beat's planned shots in film terms (size, subject, fill, angle, move, the word it cuts
on, the place and the view of it), so parallel scene agents build to numbers they can measure on their own
snapshot. A shot may still be a plain string (a planned visible change); only a dict with a `size` is sized.
Script checks are WARN: the list is a plan, and the render is checked against it (mvflib/continuity.py)."""
from __future__ import annotations

import json

from .common import Report, note, words

# Film shot sizes, closest first, with the share of the frame height the subject fills when `fill` is left out.
SIZES = {"ECU": 0.95, "CU": 0.7, "MCU": 0.55, "MS": 0.45, "MWS": 0.33, "WS": 0.2, "EWS": 0.08}
NEAR = ("ECU", "CU", "MCU", "MS")  # a bust or closer: a face reads at phone size
ANGLES = ("eye", "low", "high", "top", "ots", "pov", "dutch")
NEAR_SHARE = 0.25  # three cuts their maker scored 7 had every character under a third of the frame (2026-11-11)
PACE_S = 4.0  # the one number for how often the picture changes: V2 and SH5 here, V3 in direction.py
STILL = ("", "hold", "drift", "static", "still")  # moves that stay on the framing; any other brings a new one
# Suggestions, not standards: SH4, SH5 and SH7 come from two cuts of one channel (2026-12-22), so they are INFO.
WIDE_TIME = 1 / 3
EYE_LEVEL = 0.2


def sized(beat: dict) -> list[dict]:
    return [s for s in beat.get("shots") or [] if isinstance(s, dict) and s.get("size")]


def fill(shot: dict) -> float:
    return float(shot.get("fill") or SIZES.get(str(shot.get("size")).upper(), 0.0))


def moves(shot: dict) -> bool:
    return str(shot.get("move") or "").strip().lower() not in STILL


def people(script: dict, direction: dict) -> bool:
    """Whether someone acts in this video: a shot has an `act`, or a directed layer a `rig`. With nothing planned yet
    nobody can tell, so yes. The key frame and the board are asked for only then (flow.py)."""
    plan = [s for b in script.get("beats") or [] for s in sized(b)]
    return any(s.get("act") for s in plan) or '"rig"' in json.dumps(direction) or not (plan or direction.get("beats"))


def _norm(w: str) -> str:
    return "".join(ch for ch in w.lower() if ch.isalnum())


def _cuts(shots: list[dict], said: list[tuple[str, float]], start: float) -> list[float | None]:
    out, floor = [], start
    for s in shots:
        key = _norm(str(s.get("on") or ""))
        hit = next((t for w, t in said if key and w == key and t >= floor), None)
        out.append(hit)
        floor = hit if hit is not None else floor
    return out


def times(beat: dict, slot: dict) -> list[tuple[dict, float, float]]:
    """(shot, start, end) in video seconds for a beat's sized shots: a shot with `on` starts on the first
    timeline word that matches it at or after the shot before; the others share the time left evenly."""
    shots = sized(beat)
    if not shots:
        return []
    a, b = float(slot["start"]), float(slot["end"])
    said = [(_norm(w["w"]), float(w["s"])) for w in slot.get("words") or []]
    starts = _cuts(shots, said, a)
    if any(s is None and any(w == _norm(str(x.get("on") or "")) for w, _ in said) for x, s in zip(shots, starts)):
        # a word already spoken when its turn came: the list is not in the voice's order (SH1), so take the voice's
        first = {id(x): next((t for w, t in said if w == _norm(str(x.get("on") or ""))), None) for x in shots[1:]}
        after, keys = a, {id(shots[0]): a}
        for x in shots[1:]:  # a shot without a word stays behind the one it was listed after
            after = first[id(x)] if first[id(x)] is not None else after
            keys[id(x)] = after
        shots = sorted(shots, key=lambda x: keys[id(x)])
        starts = _cuts(shots, said, a)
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
    n = max(1, len(b.get("shots") or []) + sum(moves(s) for s in sized(b)))
    if dur / n > PACE_S:
        r.warn("V2", where, f"{dur:.1f}s on {n} change(s) of picture: plan one about every {PACE_S:g}s (a cut, a camera "
               "move to a new framing, a reveal). List the planned changes in the beat's `shots`; never split a sentence to pass this")
    spoken = [_norm(w) for w in words(b.get("vo") or "")]
    vo, late = set(spoken), 0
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
        elif s.get("on"):
            nxt = next((i for i in range(late, len(spoken)) if spoken[i] == _norm(str(s["on"]))), None)
            if nxt is None:
                r.warn("SH1", at, f"on {s['on']!r} is said before the shot above it cuts: list the shots in the order of the voice, "
                       "or every time and check read off this list is wrong")
            late = nxt if nxt is not None else late
        if s.get("view") and not s.get("place"):
            r.warn("SH1", at, "a view is a camera setup of a place: name the place too")


def is_near(shot: dict) -> bool:
    return str(shot["size"]).upper() in NEAR or fill(shot) >= SIZES["MS"]


def check_time(beats: list[dict], slots: list[dict], sid: str, r: Report):
    """SH4: how long the subject is small, since a share of shots hides one long wide; SH5: one framing held too long."""
    ts = [(b, s, t0, t1) for b, slot in zip(beats, slots) for s, t0, t1 in times(b, slot)]
    total = sum(t1 - t0 for *_, t0, t1 in ts)
    wide = [(b["id"], t1 - t0) for b, s, t0, t1 in ts if not is_near(s)]
    if len(ts) >= 4 and total and sum(d for _, d in wide) / total > WIDE_TIME:
        worst = ", ".join(f"{bid} {d:.1f}s" for bid, d in sorted(wide, key=lambda x: -x[1])[:4])
        r.info("SH4", sid, f"{sum(d for _, d in wide) / total:.0%} of the time the subject is smaller than a medium shot "
               f"(longest: {worst}): a wide says where we are in about a second, then the cut goes to who or what the line is about")
    # a plain string beside the sized shots is a planned change whose time is not known: that beat is left to V2
    held = [f"{b['id']} {str(s['size']).upper()} {t1 - t0:.1f}s" for b, s, t0, t1 in ts
            if t1 - t0 > PACE_S and not moves(s) and len(sized(b)) == len(b.get("shots") or [])]
    if held:
        r.info("SH5", sid, f"one framing for over {PACE_S:g}s: {', '.join(held[:6])}. Unless the hold is the point, cut on a "
               "word inside it (the reaction, the hand, the thing named), move the camera to a new framing, or list the change")


def check_video(beats: list[dict], slots: list[dict], sid: str, r: Report):
    """SH2: the subject is large often enough to read; SH3: one framing held across three cuts; SH6: a key moment
    seen from afar; SH7: every shot from eye level; and check_time's SH4, SH5."""
    check_time(beats, slots, sid, r)
    flat = [(b["id"], s) for b in beats for s in sized(b)]
    far = [b["id"] for b in beats if b.get("key_moment") and sized(b) and not any(is_near(s) for s in sized(b))]
    if far:
        r.warn("SH6", sid, f"key moment with no medium shot or closer: {', '.join(far)}. The line to remember gets the largest "
               "picture of its stretch: the face it lands on, or the event at `fill` 0.6 and up")
    if len(flat) >= 8:
        turned = [s for _, s in flat if s.get("angle") not in (None, "", "eye")]
        if len(turned) / len(flat) < EYE_LEVEL:
            r.info("SH7", sid, f"{len(turned)} of {len(flat)} shots leave eye level: choose the camera's height by who holds "
                   "the power in the line (07-production, The shot list)")
    if len(flat) >= 4:
        near = [s for _, s in flat if is_near(s)]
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
    """The storyboard's Shots cell: `CU Lan's face 70% low push (jaw set, eyes down) @word [dock/reverse]` per shot."""
    out = []
    for s in beat.get("shots") or []:
        if not isinstance(s, dict):
            out.append(str(s))
            continue
        bits = [str(s.get("size") or "?").upper(), str(s.get("subject") or "")]
        if fill(s):
            bits.append(f"{fill(s):.0%}")
        bits += [str(s[k]) for k in ("angle", "move") if s.get(k)]
        if s.get("act"):
            bits.append(f"({s['act']})")
        if s.get("on"):
            bits.append(f"@{s['on']}")
        if s.get("place"):
            bits.append(f"[{s['place']}{'/' + str(s['view']) if s.get('view') else ''}]")
        out.append(" ".join(x for x in bits if x))
    return "; ".join(out)


def missing(script: dict, directed: set[str], campaign: dict | None = None) -> list[str]:
    """Beats with no sized shot that direction.json does not direct: the shot list is not written for them."""
    if note("SH0", script, campaign):
        return []
    return [b["id"] for b in script.get("beats") or [] if b["id"] not in directed and not sized(b)]
