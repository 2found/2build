"""Rendered PNGs -> WebP sheets and sprites.css.

  python3 pack.py <png dir> <out dir>

A sprite's class places the trimmed picture inside its original frame, in
percent, so a box of any size with the frame's aspect shows it right."""
import os, sys, subprocess
from PIL import Image, ImageFilter
import numpy as np

src, out = sys.argv[1:3]; os.makedirs(out, exist_ok=True)
QUALITY = {"tools": 84, "parts": 82, "machines": 80, "shade": 40}
SOLO = ("room", "belt", "plinth", "roof", "roof-on", "rack", "load")       # tiled or stretched: a file each
css = []

def shadow(im):
    """Only the shadow itself: drop the even ambient part and fade out before the frame ends."""
    a = np.asarray(im.convert("RGBA").getchannel("A"), float) / 255
    h, w = a.shape; base = np.percentile(a, 12); a = np.clip((a - base) / (1 - base), 0, 1) * .85
    x = np.minimum(np.arange(w), np.arange(w)[::-1]) / (w * .09); y = np.arange(h) / (h * .1)
    a *= np.clip(x, 0, 1)[None, :] * np.clip(y, 0, 1)[:, None]
    r = Image.new("RGBA", im.size, (44, 30, 22, 0)); r.putalpha(Image.fromarray((a * 255).astype("uint8")).filter(ImageFilter.GaussianBlur(1.6))); return r

def webp(png, name, *flags):
    subprocess.run(["cwebp", "-quiet", "-m", "6", *flags, png, "-o", os.path.join(out, name + ".webp")], check=True)

def sheet(name, names, width):
    todo = []
    for n in names:
        im = Image.open(os.path.join(src, n + ".png")).convert("RGBA")
        if name == "shade": im = shadow(im)
        box = im.getchannel("A").point(lambda v: 255 if v > (3 if name == "shade" else 5) else 0).getbbox()
        if box: todo.append((n, im.size, box, im.crop(box)))                # a machine with nothing that glows has no "on" picture
    todo.sort(key=lambda t: -t[3].height); x = y = row = 0; pos = []
    for t in todo:
        w, h = t[3].size
        if x + w > width: x, y, row = 0, y + row + 2, 0
        pos.append((x, y)); x += w + 2; row = max(row, h)
    H = y + row; big = Image.new("RGBA", (width, H))
    for t, p in zip(todo, pos): big.paste(t[3], p)
    png = os.path.join(src, "_sheet.png"); big.save(png)
    webp(png, name, "-q", str(QUALITY[name]), "-alpha_q", "90" if name == "shade" else "70", "-sharp_yuv"); os.remove(png)
    pc = lambda v: f"{v:.3f}".rstrip("0").rstrip(".") + "%"
    css.append(",".join(f".fx-s-{t[0]}" for t in todo) + f"{{background-image:url({name}.webp)}}")
    for (n, (fw, fh), b, im), (px, py) in zip(todo, pos):
        w, h = im.size
        css.append(f".fx-s-{n}{{left:{pc(b[0]/fw*100)};top:{pc(b[1]/fh*100)};width:{pc(w/fw*100)};height:{pc(h/fh*100)};background-size:{pc(width/w*100)} {pc(H/h*100)};background-position:{pc(px/max(1,width-w)*100)} {pc(py/max(1,H-h)*100)}}}")

names = sorted(f[:-4] for f in os.listdir(src) if f.endswith(".png"))
shades = [n for n in names if n.endswith("-sh")]
machines = [n for n in names if n.startswith("m-") and n not in shades]
tools = [n for n in names if n.startswith("t-")]
sheet("machines", machines, 1100); sheet("shade", shades, 420); sheet("tools", tools, 480)
sheet("parts", [n for n in names if n not in SOLO + tuple(machines + shades + tools)], 900)
for n in SOLO:
    webp(os.path.join(src, n + ".png"), n, "-q", "84", "-alpha_q", "80")
    css.append(f".fx-s-{n}{{{'border-image-source' if n == 'room' else 'background-image'}:url({n}.webp)}}")
open(os.path.join(out, "sprites.css"), "w").write("/* written by web/art/pack.py */\n" + "\n".join(css) + "\n")
for f in sorted(os.listdir(out)): print(f"{os.path.getsize(os.path.join(out, f)) / 1024:7.1f} KiB  {f}")
