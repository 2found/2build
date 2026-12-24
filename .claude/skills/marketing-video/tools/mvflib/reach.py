"""Reach: what a stranger does not know yet (names, world terms), how fast the script hands it over, and whether the
text on screen and the caption say anything the voice did not."""
from __future__ import annotations

import re

from .common import Report

# Function words carry no content: two lines share meaning when they share content words, not these.
STOP = set("""và là của có không thì mà cho với được này đó những các một cái như khi đã sẽ đang ra vào lại cũng rất
nó họ mình bạn ta tôi chúng người thế vậy nào gì đâu ở trong trên dưới để vì nên hay hoặc nếu rồi chỉ còn từ đến
the a an and or of to in on at is are was were be been it its this that these those for with as by from you your
i we they he she them his her not no do does did so but if then than just very can will would""".split())

OUTER = {"broad", "genre"}
REACH_GOALS = {"awareness", "follow", "launch"}
NEW_WORDS, NEW_WORDS_FAN = 2, 4  # unknown words before half-way: for a stranger, and for someone who knows the topic
ECHO = 0.8  # share of the hook's words found again in the caption's first line
QUOTED = re.compile(r'["“«]([^"”»\n]{2,80})["”»]')
SENT_END = re.compile(r"[.!?…:;\"“”'‘’()\[\]—–\-·•|=/→+]\s*$")  # on-screen lists split on · | = → too


def ring_of(refs: dict, angle: dict | None) -> str | None:
    return (refs.get("segments", {}).get((angle or {}).get("segment")) or {}).get("ring")


def names(text: str) -> list[str]:
    """Runs of capitalised words: the names a stranger has not met yet. One capital at a sentence start is just
    the sentence; a run of two or more there ("Quỷ Bí Chi Chủ: …") is still a name."""
    runs, last, start = [], -2, 0
    for line in re.split(r"\n+", text or ""):
        for m in re.finditer(r"\b\w+", line):
            w = m.group(0)
            if not (w[0].isupper() and not w.isupper()):
                last = -2
                continue
            if last == m.start() - 1 and runs:  # a run of capitals is one name
                runs[-1][0].append(w)
            else:
                runs.append([[w], not m.start() or bool(SENT_END.search(line[:m.start()]))])
            last = m.end()
        last = -2
    out = []
    for ws, at_start in runs:
        if at_start and ws[0].lower() in STOP:  # "Trong Cổ Chân Nhân": the sentence's first word, then the name
            ws = ws[1:]
        elif at_start and len(ws) == 1:
            continue
        if ws:
            out.append(" ".join(ws))
    return out


def plain(x: str) -> str:
    return f" {' '.join(re.findall(r'\w+', x.lower()))} "


def lore(text: str, refs: dict) -> list[str]:
    """The words a stranger may not know: research.lore_terms and names, minus what the audience already knows
    (campaign.known_words, the segment's search terms, the brand)."""
    low = plain(text)
    known = [plain(k) for k in refs.get("known_words") or [] if str(k).strip()]
    hits = [x for x in refs.get("lore_terms") or [] if plain(x) in low and plain(x) not in known]
    return hits + [n for n in names(text) if not any(n.lower() in h.lower() for h in hits)
                   and not any(plain(n) in k for k in known)]


def lore_beat(b: dict, refs: dict) -> list[str]:
    """What the viewer hears or reads: vo, on-screen text, and words quoted in the picture note (a title card, a sign,
    a name tag). They are separate lines: each starts its own sentence."""
    out = []
    for line in (b.get("vo") or "", b.get("onscreen") or "", *QUOTED.findall(b.get("visual") or "")):
        out += [w for w in lore(line, refs) if w.lower() not in {x.lower() for x in out}]
    return out


def outsider_hook(s, tag, refs, r: Report):
    """A hook for people who do not know the topic is in their words: an everyday situation, not the title,
    the hero's name or a world term. The title and search terms go in the caption and the end."""
    b0 = s["beats"][0]
    hits = lore_beat(b0, refs)
    if hits:
        r.warn("U1", tag, f"the hook uses {sorted(set(hits))}: this script is for viewers who do not know the topic, and a "
               "word they do not know reads as 'not for me'. Say the situation in everyday words; "
               "the name or the term can come later. A word this audience already knows (a place, the title they "
               "search for) goes in campaign.known_words")


def check(script, tl, sid, ring, refs, campaign, r: Report):
    _depths(script, sid, campaign, r)
    if not str(sid).startswith("ctl-"):  # a control is written to lose
        _new_words(script, tl, sid, ring, refs, campaign, r)
        _echo(script, sid, r)


def _depths(script, sid, campaign, r: Report):
    """One story, read at several depths: what a stranger gets, what a genre fan gets, what a fan gets."""
    ly = script.get("layers")
    if not isinstance(ly, dict) or not any(str(v).strip() for v in ly.values()):
        r.warn("N6", f"{sid}.layers", "layers: what a stranger (broad), a fan of the genre (genre) and a fan of this "
               "very topic (core) each get from the video (references/05-script.md#several-audiences)")
    elif campaign.get("goal") in REACH_GOALS and not any(
            str(ly.get(k, "")).strip() for k in OUTER):
        r.warn("N6", f"{sid}.layers", "only the core layer is filled: a reach goal needs something for viewers who do "
               "not know the topic yet")


def _new_words(script, tl, sid, ring, refs, campaign, r: Report):
    """Counted for every ring: a fan knows the name but still has to place who does what to whom in one hearing, and a
    reach campaign is shown to people who know none of them."""
    if ring not in OUTER and campaign.get("goal") not in REACH_GOALS:
        return
    cap = NEW_WORDS if ring in OUTER else NEW_WORDS_FAN
    seen = []
    for b, t in zip(script.get("beats") or [], tl["beats"]):
        if t["start"] >= tl["duration"] / 2:
            break
        seen += [w for w in lore_beat(b, refs) if w.lower() not in {x.lower() for x in seen}]
    if len(seen) > cap:
        r.warn("U2", sid, f"{len(seen)} new words before half-way ({', '.join(seen[:8])}), over {cap}: a stranger holds one "
               "new word at a time. Give each word the answer needs its plain meaning when it is first heard, and cut "
               "the rest; never keep a word and drop its meaning")


def _echo(script, sid, r: Report):
    """The captions already print the voice, so a card made only of the line's own words adds nothing."""
    told = lambda x: set(plain(x).split())  # noqa: E731
    cards = [b for b in script.get("beats") or [] if (b.get("onscreen") or "").strip() and (b.get("vo") or "").strip()]
    same = [b["id"] for b in cards if told(b["onscreen"]) <= told(b["vo"])]
    if len(cards) >= 4 and len(same) * 2 > len(cards):
        r.warn("OE1", sid, f"{len(same)} of {len(cards)} cards only repeat the voice ({', '.join(same)}): the captions print "
               "it already. A card adds a number, a name, a contrast or what someone thinks and does not say; else drop it")
    hook = told(script["beats"][0].get("vo") or "") if script.get("beats") else set()
    for p, c in (script.get("platforms") or {}).items():
        first = told(((c or {}).get("caption") or "").strip().split("\n")[0].split("#")[0]) if isinstance(c, dict) else set()
        if len(hook) >= 5 and first and len(hook & first) >= ECHO * len(hook):
            r.warn("OE2", f"{sid}.{p}", "the caption's first line is the hook said again: it is a second hook, so give "
                   "another reason to stay (references/05-script.md#understood-in-one-hearing)")
