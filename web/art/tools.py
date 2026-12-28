"""What a worker holds, one sprite each, in the worker's own 100 x 108 frame
(Worker.tsx: same x, z = 108 - y), so the page stacks them with inset:0.

  blender -b -P tools.py -- <outdir> <scale> [only,names]"""
import sys, os, fnmatch; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import *

TOOLS = {}
def tool(fn): TOOLS["t-" + fn.__name__.replace("_", "-")] = fn; return fn

@tool
def edit():
    b = snap(); L = 40
    cyl((0, 0, 0), 4.1, L, mat("#f0b04a", .45, coat=.3), .5, segs=6); cyl((0, 0, L/2 + 2.4), 4.3, 5.4, mat("brass", .26, 1), .5); ball((0, 0, L/2 + 6), 4.3, mat("#e98a7c", .6), (1, 1, .9))
    cyl((0, 0, -L/2 - 4.6), 1.3, 9.2, mat("#f1d7ae", .6), .1, r2=4.1); cyl((0, 0, -L/2 - 8.2), .3, 3.4, mat("#0f1c22", .3), .05, r2=1.6)
    group(b, (82, 0, 43), (8, 30, 0))
@tool
def run_box():
    DK = mat("#1d3138", .42, coat=.3)
    box((46, 0, 20), (38, 14, 21), mat("#5d7f8b", .38, coat=.4), 3); box((40, -7.4, 21), (21, 1.6, 13), DK, 1.4)
    tube([(33.5, -8.6, 24), (37, -8.6, 21), (33.5, -8.6, 18)], .95, mat("eye", .3, emit=1.2), smooth=False); box((42.5, -8.6, 18), (6, .8, 1.8), mat("eye", .3, emit=1.2), .3)
    ball((57.5, -7.6, 25), 2.5, mat("#ffc94d", .3, emit=.5)); ball((57.5, -7.6, 16.6), 2.5, mat("#fdf9ee", .4))
@tool
def run_lever():
    tube([(62, 4, 22), (79, 4, 46)], 2.1, mat("#c9d6d8", .25, .9), smooth=False); ball((80.5, 4, 48.5), 6.2, mat("#12998c", .28, coat=.7)); ball((62, 4, 22), 4.4, mat("#1d3138", .42))
@tool
def test():
    g = bpy.data.materials.new("glass"); g.use_nodes = True; b = g.node_tree.nodes["Principled BSDF"].inputs
    b["Base Color"].default_value = lin("#e9fbf8"); b["Alpha"].default_value = .4; b["Roughness"].default_value = .06; b["Coat Weight"].default_value = 1
    s = snap()
    lathe([(0, 0), (11.6, 0), (12.8, 2), (4.4, 18), (4.4, 27), (6, 28)], g, thick=.8); lathe([(0, 1), (10.4, 1), (11, 2.4), (6.6, 11.4), (0, 11.4)], mat("#1fc2ae", .2, coat=.6, emit=.6))
    lathe([(4.8, 26.6), (6.8, 27.4), (4.8, 28.4)], mat("paper", .35, coat=.4), thick=1.3)
    for p, r in (((-2, -8, 5), 1.6), ((3, -7, 7.4), 1.1)): ball(p, r, mat("#d8fff6", .2, emit=.9))
    group(s, (86, 0, 44), (0, 6, 0))
@tool
def read():
    for s in (-1, 1):
        box((50 + s * 12.6, 0, 23), (25.6, 2, 27), mat("teal", .5), .8, rot=(-24, 0, s * 20)); box((50 + s * 11.9, -2.4, 23.6), (23, 2.6, 24.6), mat("paper", .35, coat=.4), .9, rot=(-24, 0, s * 20))
        for i in range(4): box((50 + s * 11.9, -5.6 + (30 - 23 - i * 4.6) * .42, 30.5 - i * 4.6), (15 if i < 3 else 9, .5, 1.3), mat("#9db4ba", .7), .1, rot=(-24, 0, s * 20))
@tool
def browse():
    b = snap()
    box((0, 0, 0), (46, 3, 33), mat("#1d3138", .4, coat=.3), 3); box((0, -1.4, -2.6), (41, 1.2, 24), mat("#f4fffd", .3, emit=.75), 1.2)
    box((-9.5, -2.1, -2.6), (17, .8, 17), mat("#5fe3d0", .3, emit=.7), 1)
    for i, w in enumerate((15, 15, 9)): box((3.4 + w/2, -2.1, 4.4 - i * 5.4), (w, .7, 2.6), mat("#33606b", .5), .3)
    for i, c in enumerate(("#ff8f80", "#ffd66b", "#7be0a4")): ball((-18.4 + i * 5, -1.6, 12.9), 1.6, mat(c, .4, emit=.7))
    group(b, (50, 0, 21), (-10, 0, -5))
@tool
def broom():
    b = snap(); K = mat("#d9a25c", .6)
    cyl((0, 0, 10), 2, 86, K, .6); ball((0, 0, 53), 2.3, mat("#12998c", .4)); box((0, 0, -35), (17, 8, 7), mat("#12998c", .35, coat=.5), 2)
    for i in range(9): cyl((-8 + i * 2, (i % 3) - 1, -46), 1.9, 17, mat("#e9c784" if i % 2 else "#d8ae62", .8), .4, r2=1.3, rot=(0, (4 - i) * 2.2, 0))
    group(b, (91, 0, 56), (0, 3, 0))
@tool
def stuck():
    cyl((82, 1, 56), 1.6, 26, mat("#f1d7ae", .5), .4)
    c, r = (82, 81), 19; tri = lambda k: [(c[0] + math.sin(a) * k, c[1] - 3 + math.cos(a) * k) for a in (0, math.tau / 3, 2 * math.tau / 3)]
    for k, m, y, d in ((r, mat("#fff6e2", .4, coat=.3), 0, 3), (r - 3.6, mat("red", .35, coat=.5, emit=.12), -1.2, 2)): plate(tri(k), d, m, y=y, bevel=2)
    W = mat("#fff9ee", .4, emit=.3); box((c[0], -1.8, c[1] + 1), (3.2, 1.4, 9.4), W, .8); ball((c[0], -1.8, c[1] - 7.6), 1.8, W, (1, .5, 1))

def light():
    world("#dbe6ea", .8)
    area((-10, -95, 150), (50, 0, 45), 60, 900, "#ffeccb")
    area((140, -90, 40), (50, 0, 40), 90, 220, "#cfe4ff")
    area((100, 85, 100), (50, 0, 55), 40, 420, "#e4f4ff")

out, scale, *rest = args(); only = rest[0].split(",") if rest else None
for name, fn in TOOLS.items():
    if only and not any(fnmatch.fnmatch(name, o) for o in only): continue
    reset(420 if name == "t-test" else 72); light(); fn()
    camera(0, 0, 112, 108, float(scale)); render(os.path.join(out, name + ".png"))
