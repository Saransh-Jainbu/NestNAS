#!/usr/bin/env python3
"""Makes the test files shown in the Play Store screenshots (needs Pillow, numpy and ffmpeg).

    python3 assets/play/make_test_files.py <new folder>

Everything is drawn or written here, so nothing private or from someone else can show up in a
screenshot: landscape pictures, four short videos with posters, and a few plain documents.
"""
import os, subprocess, sys, time
import numpy as np
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..")

# name: sky top, sky bottom, sun colour, far hills, near hills
SCENES = {
    "Blue hills": ("#1d4e89", "#a9d6f5", "#fff4d6", "#5b8db8", "#16324f"),
    "Red dunes": ("#f08a4b", "#ffd9a0", "#fff1cf", "#d9653b", "#7a2e1d"),
    "Calm sea": ("#0b3954", "#7fc8d8", "#fefae0", "#3a7d92", "#0a2a3c"),
    "Snow field": ("#6b8fb3", "#e8f1f8", "#ffffff", "#c3d6e6", "#f7fbff"),
    "Green valley": ("#5aa9c9", "#dff3e4", "#fff8d6", "#7fb685", "#2f5d3a"),
    "Evening light": ("#2d1e54", "#f29e8e", "#ffe2b8", "#7a4a7e", "#24163d"),
    "Morning fog": ("#8fa7b8", "#f3ede2", "#fffdf5", "#b4c2c6", "#5c7178"),
    "Night sky": ("#050b1f", "#27406e", "#e9eefc", "#1b2d52", "#080f22"),
    "Yellow field": ("#4a90c2", "#e6f2f7", "#fffbe0", "#c9b458", "#a8821c"),
    "Pink dawn": ("#8a5a9e", "#ffd1c9", "#fff3e6", "#c98aa8", "#5a3560"),
    "Lake shore": ("#2a6f97", "#cfe9ee", "#fffbe6", "#4f8f8b", "#1f4a45"),
    "Autumn hills": ("#7ba7bc", "#f6e7cb", "#fff7e0", "#c97b3c", "#6b3318"),
}
FILMS = ["Blue hills", "Red dunes", "Calm sea", "Night sky"]


def rgb(h):
    return np.array([int(h[i:i + 2], 16) for i in (1, 3, 5)], float)


def scene(name, w, h):
    """A simple landscape: sky, sun and three rows of hills."""
    top, low, sun, far, near = (rgb(c) for c in SCENES[name])
    rnd = np.random.default_rng(list(SCENES).index(name))
    yy, xx = np.mgrid[0:h, 0:w].astype(float)
    t = np.clip(yy / (h * 0.7), 0, 1)[..., None]
    img = top * (1 - t) + low * t
    sx, sy, r = w * rnd.uniform(0.25, 0.75), h * rnd.uniform(0.2, 0.38), min(w, h) * 0.075
    edge = np.clip(r - np.hypot(xx - sx, yy - sy) + 0.5, 0, 1)[..., None]
    img = img * (1 - edge) + sun * edge
    for i in range(3):
        x = xx[0] / w * 2 * np.pi
        line = h * (0.55 + 0.14 * i) + h * sum(
            rnd.uniform(0.01, 0.05) / k * np.sin(k * x * rnd.uniform(0.6, 1.2) + rnd.uniform(0, 6)) for k in (1, 2, 4))
        m = np.clip(yy - line + 0.5, 0, 1)[..., None]
        img = img * (1 - m) + (far + (near - far) * i / 2) * m
    return Image.fromarray(img.astype(np.uint8))


def poster(name):
    img = scene(name, 600, 900)
    f = ImageFont.truetype(os.path.join(ROOT, "internal/web/fonts/geist.woff2"), 76)
    f.set_variation_by_axes([650])
    ImageDraw.Draw(img).text((300, 760), name.replace(" ", "\n"), font=f, fill="#ffffff", anchor="mm", align="center")
    return img


def main(out):
    if os.path.exists(out):
        sys.exit("%s already exists. Give the name of a new folder." % out)
    P = lambda *p: os.path.join(out, *p)
    for d in ("Photos", "Movies", "Documents"):
        os.makedirs(P(d))
    for name in SCENES:
        scene(name, 1600, 1200).save(P("Photos", name + ".jpg"), quality=88)
    for name in FILMS:
        poster(name).save(P("Movies", name + ".jpg"), quality=90)
        frame = P("Movies", "frame.png")
        scene(name, 1600, 900).save(frame)
        # 20 seconds of slow movement to the right across the picture.
        subprocess.run(["ffmpeg", "-loglevel", "error", "-loop", "1", "-framerate", "24", "-i", frame, "-t", "20",
                        "-vf", "crop=1280:720:x='(iw-ow)*t/20':y=90", "-c:v", "libx264", "-pix_fmt", "yuv420p",
                        "-movflags", "+faststart", P("Movies", name + ".mp4")], check=True)
        os.remove(frame)
    texts = {
        "Documents/Packing list.txt": "Packing list\n\nWater bottle\nTorch\nRain jacket\nMap\n",
        "Documents/Plant care.txt": "Plant care\n\nWater twice a week.\nTurn the pot towards the light once a month.\n",
        "Documents/Reading list.csv": "Topic,Pages,Done\nGardening,120,yes\nWoodwork,240,no\nAstronomy,310,no\n",
        "Shopping list.txt": "Shopping list\n\nRice\nTomatoes\nTea\nSoap\n",
        "Soup recipe.txt": "Soup recipe\n\n1. Chop the vegetables.\n2. Boil for 20 minutes.\n3. Add salt and serve.\n",
    }
    for name, text in texts.items():
        with open(P(*name.split("/")), "w") as f:
            f.write(text)
    # Fixed, even times, so the dates in the screenshots say nothing about when they were made.
    day = time.mktime((2026, 6, 1, 10, 0, 0, 0, 0, -1))
    for base, _, names in os.walk(out):
        for i, name in enumerate(sorted(names)):
            os.utime(os.path.join(base, name), (day + i * 60,) * 2)
        os.utime(base, (day, day))
    print("wrote", out)


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    main(sys.argv[1])
