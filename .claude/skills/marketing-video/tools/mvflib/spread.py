"""Would strangers pass it on: a pitch test of the ideas before a script exists (`mvf pitch`), and a gate on what the
cold readers of the winning script really answered. The writer cannot answer this gate away; only the owner's word
on the script (`mvf approve`) turns it into advice."""
from __future__ import annotations

import json
import random
import re
from pathlib import Path

from . import craft, reach
from .common import Report, load

COLD = ("stranger", "broad", "impatient", "scroller", "casual")  # readers who owe the topic nothing, by file name
READERS = 3
ROUNDS = 3  # rounds of rewording after which the idea is the fault
NO = re.compile(r"^\W*(no|none|nothing|nobody|no one|null|n/a|chẳng có gì|không( có| gửi| lưu| kể)?( gì| ai)?)\s*([.,;:()–—-]|$)", re.I)
PITCHES = "06-pretest/pitch"


def said(v) -> bool:
    """The reader named something, instead of "no", "nothing" or an empty field."""
    return bool(v) and not NO.match(str(v)) and str(v).strip().lower() != "none"


def _nat(p: Path) -> list:
    return [int(x) if x.isdigit() else x for x in re.split(r"(\d+)", p.name)]


def _story_end(md: Path, sp: Path) -> float | None:
    """The second the closing call to action starts: a reader who goes there has seen the whole story."""
    if not md.is_file() or not sp.is_file() or (load(sp).get("beats") or [{}])[-1].get("role") != "cta":
        return None
    starts = re.findall(r"^\|\s*([\d.]+)\s*–", md.read_text(encoding="utf-8"), re.M)
    return float(starts[-1]) if starts else None


def reads(cd: Path, sid: str, hook: str) -> tuple[Path | None, list[dict], int]:
    """(latest round with answers, its readers, how many rounds had answers) for one script and hook."""
    rounds = {}
    for p in (cd / "06-pretest").glob(f"*/coldread/{sid}-{hook}.*.json"):
        rounds.setdefault(p.parent.parent, []).append(p)
    if not rounds:
        return None, [], 0
    last = max(rounds, key=_nat)
    end = _story_end(last / "coldread" / f"{sid}-{hook}.md", cd / "05-scripts" / f"{sid}.json")
    out = []
    for p in sorted(rounds[last]):
        d = load(p)
        if end is not None and isinstance(d.get("swipe_at"), (int, float)) and d["swipe_at"] >= end:
            d["swipe_at"] = None
        out.append({"name": p.name[len(f"{sid}-{hook}."):-len(".json")], "left": d.get("swipe_at"),
                    "tell": d.get("tell_a_friend"), "send": d.get("send_to"), "save": d.get("save") is True,
                    "who": d.get("who_i_followed"), "new": d.get("changed_my_view")})
    return last, out, len(rounds)


def for_insiders(cd: Path, sid: str) -> bool:
    """The script's segment already knows the subject, so people who do not are not the ones it has to hold."""
    sp, ap, gp = cd / "05-scripts" / f"{sid}.json", cd / "04-strategy/angles.json", cd / "02-audience/segments.json"
    if not all(p.is_file() for p in (sp, ap, gp)):
        return False
    seg = next((g.get("segment") for g in load(ap).get("angles") or [] if g.get("id") == load(sp).get("angle")), None)
    return any(x.get("id") == seg and x.get("ring") == "core" for x in load(gp).get("segments") or [])


def check(cd: Path, decision: dict, where: str, told_owner: bool) -> Report:
    """PRE4: strangers finish the winner, retell it and would pass it on. FAIL until the owner has read the script."""
    r = Report()
    win = str(decision.get("winner") or "")
    if decision.get("method") != "agent-panel" or "/" not in win:
        return r  # a simulated or human panel records its own numbers
    sid, hook = win.split("/", 1)
    say = lambda msg: r.add("WARN" if told_owner else "FAIL", "PRE4", where, msg)  # noqa: E731
    rd, rs, n = reads(cd, sid, hook)
    if not rs:
        say(f"no cold-read answer for {win}: nobody has said whether they would finish it or send it (mvf coldread)")
        return r
    cold = [x for x in rs if x["name"].lower().startswith(COLD)]
    if len(rs) < READERS or not cold:
        say(f"{rd.name} has {len(rs)} cold reader(s) of {win}: at least {READERS}, one of them a stranger or an impatient "
            f"scroller (file name <sid>-<hook>.<reader>.json, reader one of {', '.join(COLD)})")
    if for_insiders(cd, sid):
        rs = [x for x in rs if x not in cold]  # an outsider's leaving is shown to the owner, never a reason to thin the script
        if len(rs) < 2:
            say(f"{rd.name}: the script is for people who know the subject, and {len(rs)} of them read it: at least 2")
            return r
        if not any(said(x["new"]) for x in rs):
            say("no reader who knows the subject sees it differently afterwards (`changed_my_view`): the script retells "
                "and explains nothing (references/05-script.md#the-highlight)")
    k = len(rs)
    left = [f"{x['name']} at {x['left']:g} s" for x in rs if isinstance(x["left"], (int, float))]
    again = (f". {n} rounds of rewording have not fixed it: the idea is the fault, go back to the pitch and the research"
             if n >= ROUNDS else "")
    if len(left) * 2 > k:
        say(f"{len(left)} of {k} readers left before the end ({', '.join(left)}){again}")
    if not any(said(x["send"]) or x["save"] for x in rs):
        say(f"none of {k} readers would send it to anyone or save it: it will not travel past its first viewers{again}")
    if sum(said(x["tell"]) for x in rs) * 2 <= k:
        say(f"half of the {k} readers or more have nothing from it to tell a friend{again}")
    asked = [x for x in rs if x["who"] is not None]
    if asked and sum(said(x["who"]) for x in asked) * 2 <= len(asked):
        r.warn("PRE4", where, "most readers followed nobody: a told video needs one person who wants something")
    md, sp = rd / "coldread" / f"{sid}-{hook}.md", cd / "05-scripts" / f"{sid}.json"
    if md.is_file() and sp.is_file() and not told_owner:
        from . import timing
        seen = md.read_text(encoding="utf-8")
        new = [b["id"] for b in timing.variant(load(sp), hook)["beats"] if (b.get("vo") or "").strip() not in seen]
        if new:
            r.warn("PRE5", where, f"{', '.join(new)}: these lines changed after {rd.name}, so no reader has heard them")
    return r


def table(cd: Path, sid: str, hook: str, L) -> list[str]:
    """What each reader answered, for the page the owner reads: the ones who left are shown as plainly as the rest."""
    rd, rs, n = reads(cd, sid, hook)
    if not rs:
        return []
    cell = lambda v: str(v).replace("|", "/").replace("\n", " ") if said(v) else L("không", "no")  # noqa: E731
    out = [f"\n**{L('Người đọc thử lạnh', 'Cold readers')} ({rd.name}, {L('agent đóng vai, không phải người thật', 'agents, not real people')}):**", "",
           f"| {L('Ai', 'Who')} | {L('Bỏ xem lúc', 'Left at')} | {L('Kể lại cho bạn bè', 'Would tell a friend')} | "
           f"{L('Gửi cho ai', 'Would send to')} | {L('Lưu', 'Save')} |", "| --- | ---: | --- | --- | --- |"]
    for x in rs:
        left = f"{x['left']:g} s" if isinstance(x["left"], (int, float)) else L("xem hết", "finished")
        out.append(f"| {x['name']} | {left} | {cell(x['tell'])} | {cell(x['send'])} | "
                   f"{L('có', 'yes') if x['save'] else L('không', 'no')} |")
    return out


# ---------- the pitch, before a script ----------

def check_angles(cd: Path, angles: list[dict], lore: list, known: list) -> Report:
    """STR5: the idea stands in two plain sentences, and strangers picked it before anyone wrote it."""
    r = Report()
    told = [g for g in angles if g.get("format") not in craft.SHOW_FORMATS]
    for g in told:
        text = str(g.get("pitch") or "").strip()
        if not text:
            r.warn("STR5", f"angles.{g.get('id')}", "pitch is empty: in one or two sentences a stranger follows, who wants "
                   "what, the choice they make and what it costs them (references/04-strategy.md#the-pitch)")
        elif hits := reach.lore(text, {"lore_terms": lore, "known_words": known}):
            r.warn("STR5", f"angles.{g.get('id')}", f"the pitch needs {hits}: if it does not pull without the subject's own "
                   "names, only people who know the subject will stay")
    if any(g.get("pitch") for g in told) and not any((cd / PITCHES).glob("pitch-*.*.json")):
        r.warn("STR5", "angles", "no stranger has picked between the pitches: `mvf pitch`, before a script is written")
    return r


def pitch(ideas: list[dict], bench: list[dict], seed: int) -> tuple[str, dict]:
    """One shuffled list for one reader: our pitches between titles people really clicked, nothing marked."""
    rows = [{"id": g["id"], "kind": "idea", "text": " ".join(str(g["pitch"]).split())} for g in ideas]
    rows += [{"id": b.get("url"), "kind": "bench", "views": b.get("views"),
              "text": re.sub(r"\s*#\S+", "", str(b.get("title") or "")).strip()} for b in bench]
    random.Random(seed).shuffle(rows)
    key = {str(i): {k: v for k, v in x.items() if k != "text"} for i, x in enumerate(rows, 1)}
    lines = "\n".join(f"{i}. {x['text']}" for i, x in enumerate(rows, 1))
    return f"""# {len(rows)} videos you could watch tonight

You are on your phone at night. Each line is all you know about one short video. Some are bare titles, some are a
sentence or two: judge what happens in it, not how well the line is written. You do not know who made any of them.

{lines}

Answer as JSON only:
{{"videos": {{"<number>": {{"watch": true|false, "i_need_to_know": "the question you would stay for; empty if none",
               "feel": "what you expect to feel, or nothing", "send_to": "who you would send it to and the words, or no",
               "unclear": ["each word or step you did not follow"]}}}},
  "rank": ["all the numbers, the one you would most want to watch and pass on first"], "why_first": "", "why_last": ""}}
""", key


def register(sub, campaign_dir) -> None:
    p = sub.add_parser("pitch", help="before writing: fresh readers rank the angles' pitches among real top videos")
    p.add_argument("--readers", type=int, default=READERS)
    p.add_argument("--bench", type=int, default=4, help="how many real titles to mix in, most viewed first")
    p.set_defaults(fn=lambda a: _cmd(campaign_dir(a), a.readers, a.bench))


def _cmd(cd: Path, readers: int, n: int) -> None:
    ideas = [g for g in load(cd / "04-strategy/angles.json").get("angles") or [] if str(g.get("pitch") or "").strip()]
    if len(ideas) < 2:
        raise SystemExit("write a `pitch` on at least 2 angles first (references/04-strategy.md#the-pitch)")
    rp = cd / "03-research/research.json"
    tops = sorted((load(rp).get("top_videos") or []) if rp.is_file() else [], key=lambda v: -(v.get("views") or 0))
    bench = [v for v in tops if v.get("title")][:n]
    out = cd / PITCHES
    out.mkdir(parents=True, exist_ok=True)
    for i in range(1, readers + 1):
        text, key = pitch(ideas, bench, i)
        (out / f"pitch-{i}.md").write_text(text, encoding="utf-8")
        (out / f"pitch-{i}.key.txt").write_text(json.dumps(key, ensure_ascii=False, indent=1), encoding="utf-8")
        print(out / f"pitch-{i}.md")
    print(f"give pitch-N.md (never the key) to fresh reader N, a stranger to the subject; save the answer as\n"
          f"{out}/pitch-N.<reader>.json, then read it against pitch-N.key.txt (references/04-strategy.md#the-pitch)")
