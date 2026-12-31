#!/usr/bin/env python3
"""Makes the Google Play icon and feature graphic from the brand files (needs Pillow and numpy).

    python3 assets/play/make_graphics.py

Reads assets/brand/logo-mark.png and the dashboard's own font (internal/web/fonts/geist.woff2).
Writes, next to this script:

  icon-512.png               the app icon: 512 x 512, full square, no alpha (Play rounds it itself)
  feature-graphic-1024x500.png   the feature graphic: 1024 x 500, no alpha
"""
import os, sys
from PIL import Image, ImageDraw, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.join(HERE, "..", "..")
sys.path.insert(0, os.path.join(ROOT, "scripts"))
from make_icons import tile  # noqa: E402  the same tile as every other NestNAS icon

# Dashboard colours (docs/DESIGN.md, dark theme).
BG, TEXT, ACCENT = "#05080c", "#e8f1f8", "#6dc8ff"
W, H = 1024, 500
MARK = 1000                     # the logo's rings are drawn this wide, so they frame the text
# In the 1024 px mark: the round space inside the rings (it holds the server stack).
HOLE_X, HOLE_Y, HOLE_R = 513, 464, 312


def font(size, weight):
    f = ImageFont.truetype(os.path.join(ROOT, "internal/web/fonts/geist.woff2"), size)
    f.set_variation_by_axes([weight])
    return f


def feature_graphic(mark):
    """The rings of the logo as a frame, with the name in the middle.

    Play shows the icon beside this picture, so the whole logo is not repeated here. Play may cut
    off 15% at each edge: the text stays inside that, and only the rings go outside.
    """
    k = MARK / mark.width
    rings = mark.getchannel("A")
    ImageDraw.Draw(rings).ellipse([HOLE_X - HOLE_R, HOLE_Y - HOLE_R, HOLE_X + HOLE_R, HOLE_Y + HOLE_R], fill=0)
    rings = rings.resize((MARK, MARK), Image.LANCZOS)
    img = Image.new("RGB", (W, H), BG)
    img.paste(ACCENT, (round(W / 2 - HOLE_X * k), round(H / 2 - HOLE_Y * k)), rings)

    d = ImageDraw.Draw(img)
    for y, text, size, weight, colour in (
        (196, "NestNAS", 112, 650, TEXT),
        (290, "Your own private cloud,", 35, 400, TEXT),
        (334, "running on your own laptop.", 35, 400, TEXT),
    ):
        d.text((W / 2, y), text, font=font(size, weight), fill=colour, anchor="mm")
    return img


def save(img, name):
    path = os.path.join(HERE, name)
    img.save(path, optimize=True)
    print("wrote %s %dx%d %s %d KB" % ((name,) + img.size + (img.mode, os.path.getsize(path) // 1024)))


if __name__ == "__main__":
    mark = Image.open(os.path.join(ROOT, "assets/brand/logo-mark.png")).convert("RGBA")
    save(tile(mark, 512, rounded=False).convert("RGB"), "icon-512.png")
    save(feature_graphic(mark), "feature-graphic-1024x500.png")
