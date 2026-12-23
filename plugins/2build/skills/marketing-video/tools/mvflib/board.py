"""The board: every planned shot as one still, in order, before anything is animated. The faults a cold viewer
marks in a finished cut (a small subject, an unreadable face, a crop at the frame edge, lettering over a body)
stand still, so they are visible on a blocked scene, where a fix moves a figure and not a timeline. A fresh
helper who never saw the plan judges the sheets against the voice."""
from __future__ import annotations

import re
import shutil
import subprocess
from pathlib import Path

from . import shots
from .common import HYPERFRAMES, PLATFORMS, heavy_prefix, load, tile_width
from .viewer import VERDICTS, keyframe, read

BLOCKED = 'data-mvf="blocked"'  # a scene with every shot placed and nothing animated yet
COLS, ROWS = 5, 2  # ten shots a sheet: a tile near the size a phone in a hand gives the frame
ROUNDS = 2         # the board, and once more after its fixes; what is left goes to the animating agents


def blocked(proj: Path) -> list[str]:
    return sorted(p.stem for p in (proj / "compositions").glob("B*.html") if BLOCKED in p.read_text(encoding="utf-8"))


def _versions(proj: Path, stem: str) -> list[int]:
    return sorted(int(m.group(1)) for p in (proj / "review").glob(f"{stem}-v*.md")
                  if (m := re.fullmatch(rf"{stem}-v(\d+)", p.stem)))


def answer(proj: Path) -> dict | None:
    """The newest board's verdict ({verdict, red, round}), or None while no helper has answered it."""
    n = max(_versions(proj, "board-brief"), default=0)
    p = proj / "review" / f"board-v{n}.md"
    if not n or not p.is_file():
        return None
    v = read(p)
    return {**v, "round": n} if v["verdict"] in VERDICTS else None


def stills(script: dict, tl: dict) -> list[dict]:
    """One still per sized shot, at its middle; the middle of the beat where the shot list has none."""
    beats = {b["id"]: b for b in script.get("beats") or []}
    out = []
    for slot in tl["beats"]:
        ts = shots.times(beats.get(slot["id"]) or {}, slot) or [(None, float(slot["start"]), float(slot["end"]))]
        for k, (_, a, b) in enumerate(ts, 1):
            heard = [w["w"] for w in slot.get("words") or [] if a - 0.05 <= float(w["s"]) < b]
            out.append({"id": f"{slot['id']}.{k}", "start": a, "end": b, "at": round((a + b) / 2, 2), "heard": " ".join(heard)})
    return out


def _snapshot(cd: Path, proj: Path, ats: list[float]) -> list[Path]:
    tmp, log = proj / "review/.board", proj / "snapshot.log"
    shutil.rmtree(tmp, ignore_errors=True)
    with open(log, "w") as fh:
        r = subprocess.run([*heavy_prefix(cd), "npx", "--yes", f"hyperframes@{HYPERFRAMES}", "snapshot", ".", "--at",
                            ",".join(f"{t:g}" for t in ats), "--no-end", "--describe", "false", "-o", "review/.board"],
                           cwd=proj, stdout=fh, stderr=subprocess.STDOUT)
    pngs = sorted(tmp.glob("frame-*.png")) if tmp.is_dir() else []
    if r.returncode or len(pngs) != len(ats):
        raise SystemExit(f"snapshot gave {len(pngs)} of {len(ats)} stills (see {log}):\n{log.read_text()[-1500:]}")
    return pngs


def sheets(pngs: list[Path], labels: list[str], out: Path, W: int, H: int) -> list[Path]:
    w, per, paths = tile_width(W, H, COLS, ROWS, 320), COLS * ROWS, []
    for k in range(0, len(pngs), per):
        part, p = pngs[k:k + per], out.parent / f"{out.stem}-{k // per + 1}.jpg"
        cmd = ["ffmpeg", "-hide_banner", "-loglevel", "error", "-y"]
        for f in part:
            cmd += ["-i", str(f)]
        cells = ";".join(f"[{i}]scale={w}:-2,drawtext=text='{labels[k + i]}':x=4:y=4:fontsize={max(12, w // 13)}:fontcolor=white:"
                         f"box=1:boxcolor=black@0.7,pad=iw+8:ih+8:4:4[v{i}]" for i in range(len(part)))
        rows = [range(r, min(r + COLS, len(part))) for r in range(0, len(part), COLS)]
        g = cells + "".join(";" + "".join(f"[v{i}]" for i in r) + (f"hstack={len(r)}" if len(r) > 1 else "null")
                            + (f",pad={COLS * (w + 8)}:ih:0:0" if len(rows) > 1 else "") + f"[r{n}]" for n, r in enumerate(rows))
        g += ";" + "".join(f"[r{n}]" for n in range(len(rows))) + (f"vstack={len(rows)}" if len(rows) > 1 else "null")
        subprocess.run([*cmd, "-filter_complex", g, "-frames:v", "1", str(p)], check=True)
        paths.append(p)
    return paths


def brief(cd: Path, proj: Path) -> tuple[Path, int]:
    meta, tl = load(proj / "mvf.json"), load(proj / "timeline.json")
    script, canvas = load(cd / meta["script"]), PLATFORMS["canvases"][meta["canvas"]]
    rows = stills(script, tl)
    (proj / "review").mkdir(exist_ok=True)
    pngs = _snapshot(cd, proj, [x["at"] for x in rows])
    n = max(_versions(proj, "board-brief"), default=0) + 1
    paths = sheets(pngs, [x["id"] for x in rows], proj / "review" / f"board-v{n}", canvas["width"], canvas["height"])
    shutil.rmtree(proj / "review/.board", ignore_errors=True)
    out = proj / "review" / f"board-brief-v{n}.md"
    table = "\n".join(f"| {x['id']} | {x['end'] - x['start']:.1f} | {x['heard'] or '(no voice)'} |" for x in rows)
    out.write_text(f"""# Board: {proj.parent.name}/{proj.name} (v{n}, {len(rows)} shots, {tl['duration']:.0f} s)

A short vertical or wide video before it is animated: one still per shot, in order, the shot's id stamped on it. Movement
is not there yet, so never mark a still for being still. Judge the staging, which animation cannot repair. Open no
other file in the project: no script, no plan.

Stills: {', '.join(f'`{p.relative_to(proj)}`' for p in paths)}

| shot | seconds on screen | the voice during it |
| --- | --- | --- |
{table}

1. Cover the voice column. For each shot write what you see in under ten words: who, doing what, feeling what. Then
   uncover it: mark a shot whose picture does not show what the voice says in it.
2. Mark a shot where:
   - the people or the thing named are small in an empty frame, or the frame edge cuts a head, a face or the hands at work;
   - someone reacts or is talked about and their face cannot be read (too small, turned away, a silhouette, no features);
   - a caption, title, card or label lies on a face or on the action, or lettering is too small for a phone;
   - a figure stands front-on with its arms at its sides while the voice says it does or feels something;
   - the figure and the ground are the same lightness, so its outline is lost when you squint.
3. Across the sheet: runs of shots with the same size, height and set-up; the same strip of scenery again and again;
   the biggest moment of the story drawn smaller than the shots before it. Name the shots.
4. The first three shots: would they stop you? If they are lettering, a page or a phone screen, say what you would
   rather have seen first.

Budget: at most 8 tool calls. Write your notes to `review/board-v{n}.md` in this project folder, ending with exactly:
Verdict: APPROVE | FIX | UNVERIFIABLE
Red items: <shot id> <what>; <shot id> <what>  (or none; the worst first, at most 12: the ones that lose the story or the viewer)
Reply with at most 5 lines: the file path, the verdict and the kinds of fault, each with its shots.
""", encoding="utf-8")
    return out, len(rows)


def register(sub, where) -> None:
    """The two looks before the scenes are animated. `where(args)` gives (campaign dir, project dir)."""
    p = sub.add_parser("keyframe", help="one finished frame beside the most-viewed references: settle the look before every scene")
    p.add_argument("proj")
    p.add_argument("--at", type=float, required=True, help="the second of the frame (absolute, STORYBOARD.md)")
    p.set_defaults(fn=lambda a: _keyframe(*where(a), a.at))
    p = sub.add_parser("board", help="every planned shot as one still, and a brief for a fresh helper: fix the staging before animating")
    p.add_argument("proj")
    p.set_defaults(fn=lambda a: _board(*where(a)))


def _keyframe(cd: Path, proj: Path, at: float) -> None:
    out, notes = keyframe(cd, proj, at)
    refs = f"this video's frame on top, the most-viewed references under it ({'; '.join(notes)})" if notes else \
        "no reference video was downloaded (03-research/top/<id>/still.jpg), so the frame stands alone"
    print(f"{out}\n{refs}. Look at it: is the place drawn, is the subject large, does the lettering read at phone size, and in "
          "the grey copy does the subject still stand off the ground? Rework the frame until it holds up beside them, then "
          "build every scene to it.")


def _board(cd: Path, proj: Path) -> None:
    out, n = brief(cd, proj)
    ans = out.with_name(out.name.replace("board-brief-", "board-"))
    print(f"{out} ({n} shots)\ngive it to a fresh helper (no other context: not the script, not the plan); it writes {ans}. "
          "Fix each kind of fault in every shot that has it, on the blocked scenes, before anything is animated.")
