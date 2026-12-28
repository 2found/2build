"""Every part of the building, one sprite each, lit neutrally: the page colours
the light (scene.css, .fx-tone).

  blender -b -P factory.py -- <outdir> <scale> [only,names]

A machine is two sprites: <name>.png and <name>-on.png, which holds only its
screens and lamps and is shown while somebody works there."""
import sys, os, fnmatch; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import *

SCENES = {}                     # name -> (frame, builder, has_on)
EMIT = []                       # objects of the "-on" pass

def scene(name, frame, on=False, catcher=True):
    def deco(fn): SCENES[name] = (frame, fn, on, catcher); return fn
    return deco

CR, T, TD, DK, BR, KR, PA, ST, STL, RB = (None,) * 10
def mats():
    global CR, T, TD, DK, BR, KR, PA, ST, STL, RB
    CR = mat("#efe6d2", .35, coat=.4); T = mat("#12998c", .32, coat=.5); TD = mat("teal_deep", .4, coat=.3); DK = mat("#1d3138", .42, coat=.3)
    BR = mat("brass", .28, 1); KR = mat("kraft", .7); PA = mat("#fdf9ee", .7); ST = mat("#5d7f8b", .38, coat=.4); STL = mat("#a9bcc0", .3, .6); RB = mat("#16232a", .6)

def glow(o, color, k=1.0, off="#20343b"):
    """A part that is dark in the base sprite and bright in the -on sprite."""
    o.data.materials.clear(); o.data.materials.append(mat(off, .25, coat=.6)); EMIT.append((o, color, k)); return o

def legs(xs, y, h, r=2.6, m=None):
    for x in xs: cyl((x, y, h / 2), r, h, m or DK, .5); cyl((x, y, 1.5), r + 1.6, 3, m or DK, .8)

def stage():
    """Floor and back wall that only catch shadow."""
    for o in (box((0, 40, -5), (900, 180, 10), mat("#ffffff"), 0), box((0, 62, 200), (900, 4, 420), mat("#ffffff"), 0)): o.is_shadow_catcher = True

def light(warm=True):
    world("#e6edef", .8)
    area((-70, -150, 230), (0, 0, 70), 90, 1900, "#fff1d8")
    area((130, -140, 90), (0, 0, 60), 120, 420, "#dce9ff")
    area((40, 50, 220), (0, 20, 60), 60, 500, "#ffffff")

# ── the room itself: a stage set, walls splayed so an orthographic camera sees them ──
ROOM = (120, 240)
@scene("room", (0, 0, *ROOM), catcher=False)
def _():
    W, H = ROOM; FR = mat("#1c4a58", .5, coat=.1); D = 60; s = 14
    up, lowm, fl, rail = mat("#f3efe6", .8), mat("#cdbfa8", .6), mat("#c3ab86", .55), mat("#a3937a", .5, coat=.3)
    def quad(pts, m):
        bm = bmesh.new(); bm.faces.new([bm.verts.new(Vector(p) * U) for p in pts]); import common; o = common._obj("q", bm, m, 0)
    L, R, B, C = 4, W - 4, 4, H - 4; bz, cz, wz = 16, H - 34, 92
    far = 900                                         # the middle of the room runs on, so it tiles
    quad([(L + s, D, wz), (R - s, D, wz), (R - s, D, cz), (L + s, D, cz)], up); quad([(L + s, D, bz), (R - s, D, bz), (R - s, D, wz), (L + s, D, wz)], lowm)
    quad([(L, 0, B), (R, 0, B), (R - s, D, bz), (L + s, D, bz)], fl); quad([(L, 0, C), (R, 0, C), (R - s, D, cz), (L + s, D, cz)], up)
    for x0, x1 in ((L, L + s), (R, R - s)):
        wz0 = B + (wz - bz) * 1.12
        quad([(x0, 0, wz0), (x1, D, wz), (x1, D, cz), (x0, 0, C)], up); quad([(x0, 0, B), (x1, D, bz), (x1, D, wz), (x0, 0, wz0)], lowm)
        tube([(x0 + (1 if x1 > x0 else -1), 0, wz0), (x1, D - 1, wz)], 1.7, rail, smooth=False)
    box((W/2, D - 1, wz), (W - 2*s - 6, 3, 3.6), rail, .8); box((W/2, D - 1.4, bz + 3), (W - 2*s - 6, 3, 6), rail, .8)
    tube([(L + s, D - 3, H - 58), (R - s, D - 3, H - 58)], 1.8, rail, smooth=False)
    for x in (L + s + 3, R - s - 3): cyl((x, D - 3, H - 58), 3, 3, BR, .6, rot=(0, 90, 0))
    for x in (-46, W + 46): box((x, -3, H/2), (100, 8, 600), FR, 1.6)  # posts
    for z in (-46, H + 46): box((W/2, -2.9, z), (600, 7.9, 100), FR, 1.6)
SCENES["room"] += ("room",)

# ── belt ──
@scene("belt", (0, 0, 28, 26), catcher=False)
def _():
    fr = mat("#2b4650", .4, coat=.3)
    box((14, 0, 22), (600, 22, 4.4), mat("#1c2a31", .7), 1.4); box((14, 4, 10), (600, 6, 24), mat("#15242b", .7), 0); box((14, -9, 3), (600, 5, 7), fr, 1.4)
    for i in range(-8, 12): cyl((7 + i * 14, -5, 13), 5, 10, mat("#8ea6ac", .3, .4), 1.2, rot=(90, 0, 0)); cyl((7 + i * 14, -10.4, 13), 1.7, 2, BR, .5, rot=(90, 0, 0))

# ── pendant lamp ──
@scene("lamp", (-24, -40, 24, 8), catcher=False)
def _():
    cyl((0, 0, -2), 1.1, 30, DK, .2); cyl((0, 0, -15), 3.6, 6, BR, .8)
    lathe(curve_profile([(4.5, -17), (8, -20), (17, -26), (20.5, -33)]), T, thick=1.3); lathe([(20, -33.6), (21.2, -33), (20.4, -32)], PA, thick=1.1)
    ball((0, 0, -31), 6.5, mat("#d8d2c2", .3, coat=.5))

# ── beacon ──
@scene("beacon", (-17, -4, 17, 26), catcher=False)
def _():
    cyl((0, 0, 1.5), 13, 6, DK, 1.4); lathe(curve_profile([(10.4, 4), (10.4, 13), (7.5, 20), (0, 22)]), mat("#c3cfd0", .15, coat=1))
    cyl((0, 0, 5), 11.4, 2, BR, .6)
@scene("beacon-red", (-17, -4, 17, 26), catcher=False)
def _():
    cyl((0, 0, 1.5), 13, 6, DK, 1.4); lathe(curve_profile([(10.4, 4), (10.4, 13), (7.5, 20), (0, 22)]), glow_mat("#ff6a4d", "#c91d10", .95, "#5a120c"))
    cyl((0, 0, 5), 11.4, 2, BR, .6)

# ── packages: one box, three proportions, tape as its own colour ──
def package(w, h, tape, paused=False):
    d = w * .8; m = mat("#8fa3a7" if paused else "#d8984f", .75); t = mat(tape, .45)
    box((0, 0, h/2), (w, d, h), m, 1.5); box((0, 0, h/2), (w * .2, d + .5, h + .5), t, 1.2)
    box((w * .29, -d/2 - .2, h * .26), (w * .24, .5, h * .22), PA, .1)
for key, tape in (("box", "#f6ddb4"), ("box-red", "#e0301f"), ("box-amber", "#ffb21c"), ("box-paused", "#cfd8d8")):
    def mk(tape=tape, paused=key == "box-paused"): package(40, 31, tape, paused)
    SCENES[key] = ((-24, -3, 24, 42), mk, False, False)
def pack(tape):
    for x in (-10.6, 10.6): package2(x, 0, 21, 17, tape)
    package2(0, 17, 26, 16, tape)
def package2(x, z, w, h, tape):
    box((x, 0, z + h/2), (w, 24, h), mat("#d8984f", .75), 1.3); box((x, 0, z + h/2), (4.6, 24.5, h + .4), mat(tape, .45), 1)
SCENES["load"] = ((-20.8, -.5, 20.8, 36), lambda: package(40, 31, "#f6ddb4"), False, False)      # one box of a row: it tiles
SCENES["pack"] = ((-26, -3, 26, 42), lambda: pack("#f6ddb4"), False, False)
SCENES["pack-amber"] = ((-26, -3, 26, 42), lambda: pack("#ffb21c"), False, False)

# ── gate: a passage, two posts and two barred leaves as high as a worker. The page swings the leaves ──
def stripes(x0, x1, z, h, y, n):
    """A hazard board, amber and dark, slanted."""
    w = (x1 - x0) / n
    box(((x0 + x1) / 2, y + .8, z), (x1 - x0, 1.6, h), mat("amber", .4, coat=.4), .5)
    for i in range(n):
        a = x0 + i * w; k = h * .5; lo, hi = max(x0, a - k * .5 + w * .1), a - k * .5 + w * .6
        plate([(lo, z - h/2 + .4), (min(x1, hi), z - h/2 + .4), (min(x1, hi + k), z + h/2 - .4), (min(x1, lo + k), z + h/2 - .4)], .8, DK, y=y - .3, bevel=.1)
@scene("gate", (-38, 0, 38, 124), True)
def _():
    box((0, 56, 58), (66, 3, 116), mat("#33525e", .5), 2); box((0, 53, 56), (56, 2, 108), mat("#0f2027", .8), 1)      # the way through, unlit
    for i in range(3): plate([(-9, 30 + i * 22), (0, 38 + i * 22), (9, 30 + i * 22), (9, 36 + i * 22), (0, 44 + i * 22), (-9, 36 + i * 22)], .6, mat("#35535e", .6), y=51, bevel=.2)
    for s in (-1, 1):
        box((s * 32, 4, 50), (9, 11, 100), DK, 1.8); box((s * 32, -2, 2.5), (12, 15, 5), mat("#10222a", .6), 1)
        for i in range(3): box((s * 32, 3.6, 26 + i * 26), (9.6, 11.6, 11), mat("amber", .4, coat=.4), 1)
        cyl((s * 32, 3, 101.5), 5, 4, BR, .8); glow(ball((s * 32, 3, 105), 4.6, DK, (1, 1, 1.25)), "#ffc648", 1.15, "#8c8570")
def leaf(s):
    A = mat("amber", .34, coat=.6); x0, x1 = 1.2, 26.4                       # x grows from the middle to the hinge
    X = lambda x: s * x
    tube([(X(x0 + 1.6), 0, 7), (X(x0 + 1.6), 0, 92), (X(x1), 0, 92), (X(x1), 0, 7)], 2, A, cyclic=True, smooth=False)
    for i in range(1, 5): tube([(X(x0 + 1.6 + i * (x1 - x0 - 1.6) / 5), .4, 8), (X(x0 + 1.6 + i * (x1 - x0 - 1.6) / 5), .4, 91)], 1.15, A, smooth=False)
    stripes(*sorted((X(x0), X(x1 + 1))), 50, 15, -3.4, 4)
    for z in (20, 80): cyl((X(x1 + 1.6), 0, z), 2.2, 7, STL, .5)
@scene("gate-l", (-38, 0, 38, 124), catcher=False)
def _(): leaf(-1)
@scene("gate-r", (-38, 0, 38, 124), catcher=False)
def _():
    leaf(1); box((1.4, -7, 50), (15, 5, 19), CR, 2); cyl((1.4, -9.8, 51), 5.2, 1.6, DK, .5, rot=(90, 0, 0)); cyl((1.4, -10.8, 51), 3.7, 2.4, mat("#ffc648", .3, emit=.5), .7, rot=(90, 0, 0))

# ── machines ──
# brief, design and plan stand in the narrow rooms: they keep to the left, the worker stands on the right
@scene("m-brief", (-72, 0, 72, 172), True)
def _():
    b = snap()
    box((0, 26, 42), (100, 34, 8), KR, 2); legs((-42, 42), 18, 40); box((-28, 22, 24), (34, 26, 30), ST, 3)
    box((0, 26, 62), (88, 32, 32), T, 8); box((0, 8.6, 58), (58, 4, 14), DK, 2)
    for r in range(2):
        for i in range(9): cyl((-24 + i * 6, 5.6, 54.6 + r * 6.4), 2.1, 3, CR, .7, rot=(90, 0, 0))
    cyl((0, 30, 84), 9, 84, DK, 1.6, rot=(0, 90, 0)); [cyl((s * 46, 30, 84), 6.6, 9, BR, 1.4, rot=(0, 90, 0)) for s in (-1, 1)]
    box((0, 34, 118), (62, 1.4, 74), PA, .4, rot=(-6, 0, 0))
    for i, w in enumerate((34, 46, 46, 28)): box((-23 + w/2, 28.6 + i * 1.15, 142 - i * 11), (w, .8, 3.6), mat("#2f4c57" if i == 0 else "#a9bcc0", .7), .3, rot=(-6, 0, 0))
    group(b, (-19, 0, 0)); glow(ball((17, 9, 72), 3, DK), "eye", 1.3)
    for i, (x, z) in enumerate(((36, 150), (60, 143), (47, 118))): box((x, 57, z), (20, 1, 25), PA if i != 1 else mat("#f3cf86", .7), .3, rot=(0, (-5, 4, -3)[i], 0)); ball((x, 55.6, z + 10), 1.7, mat("teal", .4))

@scene("m-design", (-72, 0, 72, 172), True)
def _():
    for s in (-1, 1): tube([(s * 44 - 12, 14, 0), (s * 14 - 12, 40, 158)], 2.8, KR, smooth=False)
    tube([(-46, 21, 46), (22, 21, 46)], 2.6, KR, smooth=False); box((-12, 16, 49), (104, 12, 4), KR, 1.4)
    b = snap(); box((0, 0, 0), (108, 3, 84), mat("#c78a45", .6), 1.4); box((0, -2, 0), (100, 1, 76), PA, .5)
    box((-21, -3, 12), (46, .8, 36), mat("#bfe6df", .7), 1.6); ball((-32, -3.6, 18), 5.6, mat("#ffc94d", .6), (1, .15, 1)); plate([(-43, -5), (-30, 9), (-21, 1), (-13, 12), (1, -5)], .9, T, y=-4)
    for z, w in ((26, 34), (17, 26), (8, 34)): box((8 + w/2, -3, z), (w, .8, 4), mat("#2f58c7" if z == 26 else "#b7c6c9", .7), .6)
    for i, c in enumerate(("#12998c", "#2f58c7", "#f0b04a", "#1d3138")): box((-36 + i * 15, -3, -22), (12, .9, 12), mat(c, .6), 1.8)
    box((31, -3, -20), (24, .8, 14), T, 3)
    e = empty(); parent([o for o in newest(b) if o != e], e); e.location = Vector((-12, 26, 96)) * U; rot(e, -10)
    tube([(60, 46, 0), (60, 46, 120), (56, 40, 138), (40, 30, 150)], 1.9, DK); o = lathe(curve_profile([(3, 8), (6, 6), (12, -4)]), T, (38, 28, 148), rot=(20, 38, 0), thick=1.2)
    glow(ball((35.6, 25, 144.6), 4.6, DK), "#ffe7a8", 1.1, "#cfc7b2"); cyl((60, 46, 2), 9, 4, DK, 1)

@scene("m-plan", (-72, 0, 72, 172), True)
def _():
    for s in (-1, 1): tube([(s * 46, 30, 0), (s * 46, 34, 60)], 2.8, DK, smooth=False); box((s * 46, 26, 2), (8, 34, 4), DK, 1.4)
    tube([(-46, 30, 26), (46, 30, 26)], 2, DK, smooth=False)
    box((0, 36, 102), (126, 6, 92), CR, 3); box((0, 32.4, 102), (116, 2, 82), mat("#235a86", .5), 1); BL = mat("#dff1fb", .6)
    for i in range(1, 8): box((-58 + i * 14.5, 31.2, 102), (.7, .5, 82), mat("#4d86b0", .6), 0)
    for i in range(1, 6): box((0, 31.2, 61 + i * 13.6), (116, .5, .7), mat("#4d86b0", .6), 0)
    N = [(-42, 102), (-8, 124), (-8, 80), (30, 102)]
    for a, b in ((0, 1), (0, 2), (1, 3), (2, 3)):
        (x0, z0), (x1, z1) = N[a], N[b]; xm = (x0 + x1) / 2
        tube([(x0, 30, z0), (xm, 30, z0), (xm, 30, z1), (x1, 30, z1)], 1.1, BL, smooth=False)
    for i, (x, z) in enumerate(N): box((x, 29.4, z), (22, 3, 14), BL if i != 3 else T, 2)
    glow(box((50, 29, 134), (7, 2.4, 7), DK, 1), "eye", 1.2)
    box((0, 28, 57), (96, 9, 3.5), CR, 1); [cyl((x, 25, 61), 1.6, 12, mat(c, .5), .4, rot=(0, 90, 0)) for x, c in ((-30, "#f0b04a"), (-12, "#12998c"))]
    for i in range(3): cyl((-60 + i * 7, 20 + i * 3, 25), 4.2, 50, (PA, mat("#7db3d6", .7), PA)[i], .8, rot=(0, (i - 1) * 5, 0))
    cyl((-53, 22, 11), 14, 22, ST, 1.6)

@scene("m-build", (-160, 0, 160, 172), True)
def _():
    # bench and pegboard
    box((-78, 24, 46), (136, 36, 7), KR, 2); legs((-138, -18), 14, 43, 3); box((-108, 24, 26), (46, 28, 32), T, 3); [cyl((-108, 9, z), 1.6, 16, BR, .5, rot=(0, 90, 0)) for z in (20, 34)]
    box((-82, 54, 110), (124, 4, 74), CR, 2.5)
    for x in range(-134, -26, 13):
        for z in range(82, 144, 13): cyl((x, 51.8, z), 1, 1, mat("#b8ab92", .6), .2, rot=(90, 0, 0))
    def tool(b, x, z, a): e = empty(); parent([o for o in newest(b) if o != e], e); e.location = Vector((x, 48, z)) * U; rot(e, 0, a, 0)
    b = snap(); cyl((0, 0, -9), 2.4, 34, KR, .8); box((0, 0, 11), (22, 7, 10), DK, 2); tool(b, -122, 116, 6)
    b = snap(); box((0, 0, -4), (5.4, 3, 32), STL, 1.4); o = lathe([(5, -2), (8.6, -2), (8.6, 2), (5, 2), (5, -2)], STL, (0, 0, 16), rot=(90, 0, 0)); tool(b, -96, 113, -8)
    b = snap(); plate([(-14, -4), (16, -10), (16, 2), (-14, 5)], 2, STL); box((-20, 1, 0), (13, 4, 13), T, 3); tool(b, -62, 124, 0)
    b = snap(); [lathe([(7, -1.6), (10, -1.6), (10, 1.6), (7, 1.6), (7, -1.6)], T if i else BR, (i * 9, i * 2, -i * 7), rot=(90, 0, 0)) for i in (0, 1)]; tool(b, -46, 100, 0)
    box((-66, 20, 56), (22, 16, 14), DK, 3); box((-66, 20, 64), (30, 9, 5), STL, 1); cyl((-54, 12, 56), 1.4, 20, STL, .4, rot=(90, 0, 40))
    # press column on the right
    box((118, 34, 74), (44, 34, 148), ST, 6); box((118, 15, 118), (34, 3, 36), DK, 3); glow(box((118, 13, 122), (27, 1.4, 20), DK, 2), "eye", .95)
    for i, c in enumerate(("#f0b04a", "#12998c", "#fdf9ee")): cyl((108 + i * 10, 13, 104), 2.8, 3, mat(c, .4), .7, rot=(90, 0, 0))
    box((118, 14, 60), (30, 3, 52), CR, 3)
    for i in range(5): box((118, 12, 42 + i * 8.6), (20, 1.4, 3), DK, .6)
    # overhead rail
    box((0, 34, 164), (316, 9, 8), DK, 1.6)
@scene("m-build-arm", (-44, -84, 44, 8), catcher=False)
def _():
    box((0, 0, 0), (36, 14, 11), T, 3); cyl((0, 0, -16), 4, 24, STL, .8); cyl((0, -1, -27), 8.4, 12, CR, 2, rot=(90, 0, 0)); tube([(0, 0, -27), (-20, 0, -46)], 5.6, T, smooth=False)
    cyl((-20, -1, -46), 7.4, 12, CR, 2, rot=(90, 0, 0)); tube([(-20, 0, -46), (-6, 0, -62)], 4.8, T, smooth=False); cyl((-6, 0, -65), 6, 6, DK, 1)
    for s in (-1, 1): tube([(-6 + s * 3, 0, -66), (-6 + s * 9, 0, -71), (-6 + s * 5, 0, -79)], 1.9, STL)
    for z, x in ((-27, 0), (-46, -20)): cyl((x, -7.4, z), 3, 2, BR, .6, rot=(90, 0, 0))
@scene("m-join", (-100, 0, 100, 172), True)
def _():
    for s in (-1, 1):
        box((s * 66, 34, 66), (28, 32, 132), ST, 5); box((s * 66, 17, 78), (18, 2.4, 76), CR, 3)
        for i in range(4): plate([(s * 66 - s * 6, 48 + i * 17), (s * 66 + s * 6, 56 + i * 17), (s * 66 - s * 6, 64 + i * 17)], 1.4, T, y=14.4, bevel=.3)
    box((0, 34, 142), (172, 38, 30), T, 8); box((0, 14, 142), (70, 3, 18), DK, 4)
    for i in range(6): glow(box((-25 + i * 10, 12, 142), (6.6, 1.6, 9), DK, 1), "eye", 1.0)
    for x in (-64, 64): cyl((x, 14, 142), 5.4, 5, BR, 1.4, rot=(90, 0, 0))
    cyl((0, 34, 116), 13, 24, STL, 1.6); cyl((0, 34, 98), 22, 10, DK, 2.4); cyl((0, 34, 92), 17, 4, BR, 1)
    box((0, 34, 8), (92, 36, 16), DK, 3); box((-17, 30, 26), (30, 24, 20), mat("#d8984f", .75), 1.5); box((17, 30, 26), (30, 24, 20), mat("#d8984f", .75), 1.5)

@scene("m-inspect", (-100, 0, 100, 172), True)
def _():
    cyl((-62, 36, 4), 26, 8, DK, 2); tube([(-62, 38, 4), (-62, 38, 128), (-52, 38, 152), (-28, 38, 162), (-6, 38, 150)], 6, T)
    for z in (30, 100): cyl((-62, 38, z), 8, 8, BR, 1.4)
    lathe([(36, -5), (43, -5), (43, 5), (36, 5), (36, -5)], CR, (-6, 30, 104), rot=(90, 0, 0)); lathe([(35, -6), (37, -6), (37, 6), (35, 6), (35, -6)], BR, (-6, 30, 104), rot=(90, 0, 0))
    ball((-6, 33, 104), 36, mat("#bfe9e4", .08, coat=1), (1, .12, 1)); ball((-20, 28, 120), 7, mat("#f4fffd", .2, emit=.6), (1.5, .1, .7), (0, -40, 0))
    cyl((-6, 32, 150), 5, 10, DK, 1)
    box((70, 34, 112), (52, 22, 54), ST, 6); box((70, 22, 118), (42, 3, 32), DK, 3); glow(box((70, 20, 118), (37, 1.4, 27), DK, 2), "#5fe3d0", .8)
    for i, w in enumerate((24, 16, 28)): glow(box((56 + w/2 - 3, 19, 126 - i * 8), (w, .8, 3), DK, .4), "#f2fffc", 1, "#20343b")
    for i, c in enumerate(("#f0b04a", "#12998c", "#fdf9ee")): cyl((56 + i * 14, 21, 93), 3.8, 4, mat(c, .4), 1, rot=(90, 0, 0))
    cyl((70, 36, 44), 5, 86, DK, 1); cyl((70, 36, 3), 20, 6, DK, 2)

@scene("m-test", (-100, 0, 100, 172), True)
def _():
    box((-8, 38, 66), (132, 36, 132), CR, 9); box((-8, 19, 54), (92, 4, 94), DK, 6)
    for i in range(9): cyl((-46 + i * 9.5, 16, 72), 4.6, 56, T, 1.6)                       # the curtain of the test cell
    box((-8, 15, 101), (96, 5, 7), BR, 1.6)
    box((-8, 34, 148), (92, 26, 30), ST, 7)
    for i, c in enumerate(("#ffcf5a", "#ffcf5a", "#5fe08e")): cyl((-36 + i * 28, 20, 148), 10, 5, DK, 1.6, rot=(90, 0, 0)); o = glow(ball((-36 + i * 28, 18, 148), 7.4, DK), c, .95 if i == 2 else .0001, "#41585f"); 
    cyl((40, 17, 117), 12.6, 5, BR, 1.4, rot=(90, 0, 0)); cyl((40, 14.6, 117), 10.6, 2, PA, .6, rot=(90, 0, 0))
    for a in range(-60, 61, 30): r = math.radians(a); box((40 + math.sin(r) * 8, 13.2, 117 + math.cos(r) * 8), (1.3, .6, 3), DK, .1, rot=(0, a, 0))
    box((80, 36, 54), (24, 26, 108), ST, 5); box((80, 22, 70), (15, 2, 56), DK, 2)
    for i in range(5): glow(box((80, 20.6, 50 + i * 10), (11, 1.2, 5), DK, 1), "eye" if i < 3 else "#ffd66b", .9 if i < 4 else .0001)
    tube([(68, 36, 92), (62, 30, 100), (56, 34, 96)], 2.6, DK)

@scene("m-generic", (-100, 0, 100, 172), True)
def _():
    box((-10, 30, 20), (118, 34, 40), ST, 6); box((-10, 12, 20), (100, 2, 26), CR, 3); [cyl((-46 + i * 24, 10, 20), 4, 3, BR, 1, rot=(90, 0, 0)) for i in range(4)]
    box((-10, 32, 78), (110, 26, 72), T, 9); box((-10, 18, 82), (84, 3, 50), DK, 5); glow(box((-10, 16, 82), (76, 1.4, 42), DK, 3), "#5fe3d0", .7)
    for i, w in enumerate((30, 50, 40)): glow(box((-42 + w/2, 15, 94 - i * 11), (w, .8, 4), DK, .5), "#f2fffc", 1)
    tube([(-10, 32, 114), (-10, 32, 140)], 2.2, DK, smooth=False); ball((-10, 32, 144), 6, BR); box((74, 36, 40), (30, 26, 80), CR, 5); [box((74, 22, 20 + i * 12), (20, 1.6, 4), DK, 1) for i in range(5)]

@scene("m-ship", (-130, 0, 130, 172), True)
def _():
    # dock door behind
    box((-46, 57, 84), (124, 5, 168), DK, 3)
    for i in range(12): box((-46, 53.6, 158 - i * 13), (112, 2.4, 12), STL, 1.6)
    for s in (-1, 1): box((-46 + s * 61, 52, 84), (8, 8, 168), ST, 2)
    # truck
    TR = mat("#f6eedb", .35, coat=.5)
    box((-40, 24, 20), (164, 34, 9), DK, 2); box((-52, 24, 29), (136, 44, 6), ST, 2)
    box((-119, 24, 74), (5, 44, 88), TR, 2); box((-52, 44, 74), (134, 4, 88), mat("#33505a", .6), 1); box((13, 24, 74), (5, 44, 88), TR, 2); box((-52, 26, 118), (138, 46, 6), T, 2.4)
    pts = [(20, 22), (84, 22), (86, 34), (83, 58), (66, 98), (60, 102), (20, 102)]; plate(pts, 42, T, y=3, bevel=5)
    plate([(36, 62), (74, 62), (61, 92), (36, 92)], 2, mat("#bfe3e6", .06, coat=1), y=1.4, bevel=1.2); box((30, 2, 44), (6, 1.6, 2), BR, .5); box((52, 1.4, 42), (48, 1.4, 4), CR, .8)
    for x in (-92, -60, 58): cyl((x, 2, 15), 15, 12, RB, 3, rot=(90, 0, 0)); cyl((x, -4.6, 15), 7.4, 3, CR, 1.2, rot=(90, 0, 0)); cyl((x, -6.4, 15), 2.6, 2, BR, .6, rot=(90, 0, 0))
    box((86, 20, 26), (7, 40, 8), CR, 2); glow(ball((86, 5, 37), 4.4, DK, (.6, 1, 1)), "#ffe7a8", 1.1, "#d9d2bd")

# ── racks ──
@scene("rack", (0, 0, 100, 172), catcher=False)
def _():
    for x in (5, 95): box((x, 14, 86), (6, 6, 170), DK, 1.4); box((x, 44, 86), (6, 6, 170), DK, 1.4)
    for z in (8, 62, 116): box((50, 29, z), (92, 34, 4), CR, 1); box((50, 11.4, z), (96, 3.4, 7), T, 1.2)
    box((50, 29, 169), (96, 34, 3), DK, 1)

# ── roof, chimney ──
@scene("roof", (0, 0, 118, 62), True, catcher=False)
def _():
    FR = mat("shell", .4, coat=.3); GLS = mat("#6f8f98", .12, coat=1)
    for k in (-1, 0, 1):
        x = k * 118
        plate([(x, -40), (x, 12), (x + 5, 12), (x + 15, 57), (x + 21, 57), (x + 113, 12), (x + 118, 12), (x + 118, -40)], 60, FR, y=0, bevel=1.6)
        tube([(x + 4, -1, 12), (x + 14.6, -1, 58), (x + 21, -1, 58), (x + 114, -1, 12.6)], 2, mat("#4d717d", .35, coat=.4), smooth=False)
        top = lambda q: 57 - (q - 21) * 45 / 92 - 7
        panes = [(18, 34), (37, 53), (56, 72), (75, 88)]
        g, g2, g3, g4 = [plate([(x + a, 15), (x + a, top(a) if a > 18 else 48), (x + b, top(b)), (x + b, 15)], 1, GLS, y=-1.2, bevel=.5) for a, b in panes]
        for q in (g, g2, g3, g4): glow(q, "#ffce66", .95, "#6f8f98")
@scene("chimney", (-24, 0, 24, 84), catcher=False)
def _():
    BK = mat("#a9654a", .8); cyl((0, 0, 30), 15, 100, mat("#5d7f8b", .5, coat=.2), 1, r2=13); [cyl((0, 0, z), 15.4 - z * .018, 6, CR, 1) for z in (24, 48)]; cyl((0, 0, 76), 17, 8, T, 2); cyl((0, 0, 79.6), 11, 2, RB, .3)
@scene("plinth", (0, 0, 120, 26), catcher=False)
def _(): box((60, 0, 12), (800, 40, 24), mat("#b98a55", .55, coat=.15), 3); box((60, -21, 13), (800, 3, 9), mat("#8d6237", .6), 1)

def main():
    out, scale, *rest = args(); only = rest[0].split(",") if rest else None
    for name, (frame, fn, on, catcher, *kind) in SCENES.items():
        if only and not any(fnmatch.fnmatch(name, o) for o in only): continue
        s = reset(80); mats(); EMIT.clear(); light()
        if kind:                                     # the room: light comes from its lamp and from the open front
            for o in list(s.objects): bpy.data.objects.remove(o)
            world("#f2f5f5", .75); area((60, -160, 210), (60, 30, 90), 160, 1500, "#ffffff"); area((60, 14, 205), (60, 40, 40), 50, 130, "#ffffff")
        fn()
        # the style sheet cuts the tiled pictures by the pixel, at twice the size
        camera(*frame, 2 if name in ("belt", "roof", "room", "plinth") else float(scale)); render(os.path.join(out, name + ".png"))
        if catcher:
            real = [o for o in s.objects if o.type in ("MESH", "CURVE")]; stage()
            for o in real: o.visible_camera = False
            s.render.resolution_percentage = 25; render(os.path.join(out, name + "-sh.png"), 120); s.render.resolution_percentage = 100
            for o in real: o.visible_camera = True
        if on:                                       # only what glows, everything else cut out
            lit = {o: (c, k) for o, c, k in EMIT}
            for o in list(s.objects):
                if o.type in ("LIGHT", "CAMERA", "EMPTY"): continue
                if o in lit:
                    c, k = lit[o]; o.is_holdout = k < .01
                    if k >= .01: o.data.materials.clear(); o.data.materials.append(mat(c, .4, emit=k))
                elif o.is_shadow_catcher: o.hide_render = True
                else: o.is_holdout = True
            world("#000000", 0); [setattr(o, "hide_render", True) for o in s.objects if o.type == "LIGHT"]
            render(os.path.join(out, name + "-on.png"), 24)
main()
