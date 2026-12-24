"""How much a cut acts, against the best cut this owner approved. PX2 only finds a beat where nothing moves; a film can
pass it with every figure standing still and breathing. So the numbers of an approved cut are kept as the bar
(library/motion.json, `mvf motion <cut> --bar`), and a later cut is compared with it."""
from __future__ import annotations

import datetime
import subprocess
from pathlib import Path

from . import library
from .common import Report, dump, load

FILE = "motion.json"
SHARE = 0.8              # of the bar, under which a number is a WARN
NAMES = {"open": "the opening beat", "mean": "all beats together", "peak": "the strongest quarter of the beats"}
CELLS, FPS, WEAK, STRONG = 8, 8, 3, 2


def numbers(action: dict) -> dict:
    """action: beat id -> share of the frame (%) that acts once the camera's move is taken out (picture.check)."""
    v = list(action.values())
    if len(v) < 2:
        return {}
    top = sorted(v, reverse=True)[:max(1, len(v) // 4)]
    return {"open": round(v[0], 1), "mean": round(sum(v) / len(v), 1), "peak": round(sum(top) / len(top), 1)}


def bar(start) -> dict:
    try:
        d = load(library.root(start) / FILE)
    except (OSError, ValueError):
        return {}
    return d if isinstance(d, dict) else {}


def set_bar(start, name: str, action: dict) -> dict:
    d = {**numbers(action), "from": name, "at": datetime.date.today().isoformat()}
    if "mean" not in d:
        raise SystemExit(f"{name}: fewer than two beats of 1.5 s or more, nothing to keep as a bar")
    p = library.root(start) / FILE
    p.parent.mkdir(parents=True, exist_ok=True)
    dump(p, d)
    return d


def compare(start, where: str, action: dict) -> Report:
    r, got, ref = Report(), numbers(action), bar(start)
    if not got:
        return r
    line = ", ".join(f"{k} {got[k]:g}" + (f" (bar {ref[k]:g})" if k in ref else "") for k in NAMES)
    if not ref:
        r.info("PX9", where, f"motion {line}. No bar yet: when the owner approves a cut's animation, keep it with `mvf motion <cut> --bar`")
        return r
    low = [k for k in NAMES if k in ref and got[k] < SHARE * ref[k]]
    if low:
        flat = ", ".join(f"{b} {v:.1f}" for b, v in sorted(action.items(), key=lambda x: x[1])[:4])
        r.warn("PX9", where, f"moves less than {ref.get('from')}, the approved cut: {line}. Low: {', '.join(NAMES[k] for k in low)}; "
               f"quietest beats {flat}. Give them a physical event (references/07-craft.md, the motion bar), or say in warn_notes why this one is quiet")
    else:
        r.info("PX9", where, f"motion {line}")
    return r


def strip(video: Path, beats: list[dict], action: dict, out: Path) -> tuple[Path | None, list[str]]:
    """One row per beat, CELLS frames 1/FPS s apart from its middle: the quietest beats, then the strongest."""
    order = sorted(action, key=action.get)
    pick = list(dict.fromkeys(order[:WEAK] + order[-STRONG:][::-1]))
    at = {b["id"]: (b["start"] + b["end"]) / 2 - CELLS / FPS / 2 for b in beats}
    rows = []
    for k, b in enumerate(pick):
        t = out.parent / f".{out.stem}-{k}.png"
        subprocess.run(["ffmpeg", "-y", "-hide_banner", "-loglevel", "error", "-ss", f"{max(0, at[b]):.3f}", "-i", str(video),
                        "-vf", f"fps={FPS},scale=112:-2,tile={CELLS}x1", "-frames:v", "1", str(t)], check=True)
        rows.append(t)
    if not rows:
        return None, []
    args = [x for t in rows for x in ("-i", str(t))]
    vf = ["-filter_complex", f"vstack=inputs={len(rows)}"] if len(rows) > 1 else []
    subprocess.run(["ffmpeg", "-y", "-hide_banner", "-loglevel", "error", *args, *vf, "-frames:v", "1", str(out)], check=True)
    for t in rows:
        t.unlink()
    return out, [f"{b} from {max(0, at[b]):.1f} s" for b in pick]


def _cmd(a, where) -> None:
    from . import picture
    cd, proj = where(a)
    video = proj / "renders/master.mp4"
    if not video.is_file():
        raise SystemExit(f"no {video}: render the cut first (`mvf export {a.proj} --draft`)")
    tl = load(proj / "timeline.json")
    act = picture.check(video, tl).action
    if a.bar:
        print(f"the bar is now {set_bar(cd, f'{cd.name}/{a.proj}', act)}")
    compare(cd, a.proj, act).print(f"motion {a.proj}")
    print("   by beat: " + ", ".join(f"{b} {v:.1f}" for b, v in act.items()))
    (proj / "review").mkdir(exist_ok=True)
    out, rows = strip(video, tl.get("beats") or [], act, proj / "review/motion.jpg")
    if out:
        print(f"look at {out} (one row a beat: {'; '.join(rows)})")


def register(sub, where) -> None:
    p = sub.add_parser("motion", help="how much a cut acts, against the approved cut kept as the bar")
    p.add_argument("proj")
    p.add_argument("--bar", action="store_true", help="the owner approved this cut's animation: keep its numbers as the bar")
    p.set_defaults(fn=lambda a: _cmd(a, where))
