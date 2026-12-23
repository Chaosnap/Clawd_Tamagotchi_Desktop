"""Clawd in every outfit of internal/game/look.go, seen from the front: python3 art/dress.py folder. For looking at the art without
the game; the poses are drawn by the game itself (studio sheets)."""
import os, re, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from px import Canvas, INK, RGB, png  # noqa: E402
from palette import *  # noqa: E402,F401,F403
import palette, pix  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))
PARTS = {}
for file, letter, n in (("hats", "hat", 2), ("suits", "suit", 12), ("necks", "neck", 9), ("faces", "face", 6), ("backs", "back", 12)):
    for name, frames, o in pix.pictures(file):
        PARTS[letter, name] = (frames[0], frames[0].w // 2 - o.get("dx", 0), frames[0].h - o.get("n", n), o)


def colour(s):
    m = re.match(r"([a-z]+)(\d+)(\+?)$", s)
    return getattr(palette, m[1])[int(m[2])], m[3] == "+"


def dressed(o, c, x, y):
    """Draws him with the ground between his feet at (x, y)."""
    def put(slot):
        if o.get(slot):
            f, ax, ay, _ = PARTS[slot, o[slot]]
            c.paste(f, x - ax, y - 16 - ay)
    wide = 0
    if o.get("suit"):
        f, ax, ay, _ = PARTS["suit", o["suit"]]
        for j in range(ay + 4, ay + 7):
            for i in range(f.w):
                if 0 <= j < f.h and f.p[j * f.w + i]:
                    wide = max(wide, i - ax - 7)
    wide = min(max(wide, 0), 3)
    put("back")
    skin, dark = crab[3], ink[1]
    legs = o.get("legs", "").split("/")
    for k in (-8, -4, 2, 6):
        c.rect(x + k, y - 4, 2, 4, colour(legs[0])[0] if legs[0] else skin)
        if legs[0]:
            c.rect(x + k, y - 1, 2, 1, colour(legs[-1])[0])
    sleeve, whole = colour(o["arms"]) if o.get("arms") else (skin, True)
    for k in (-12 - wide, 4 + wide):
        c.rect(x + k, y - 12, 8, 4, sleeve)
        if not whole:
            c.rect(x + (k if k < 0 else k + 6), y - 12, 2, 4, skin)
    if not o.get("suit") or PARTS["suit", o["suit"]][3].get("whole") != 1:
        c.rect(x - 8, y - 16, 16, 12, skin)
    put("suit")
    paint = o.get("face") and PARTS["face", o["face"]][3].get("under")
    if paint:
        put("face")
    put("neck")
    blind = PARTS["face", o["face"]][3].get("blind", 0) if o.get("face") else 0
    if o.get("eyes"):
        dark = colour(o["eyes"])[0]
    if blind != 1:
        c.rect(x - 6, y - 14, 2, 2, dark)
        if blind != 2:
            c.rect(x + 4, y - 14, 2, 2, dark)
    if not paint:
        put("face")
    put("hat")


def looks():
    src = open(os.path.join(HERE, "..", "internal", "game", "look.go"), encoding="utf-8").read()
    for name, outfit in re.findall(r'^\tlook\("([a-z0-9_]+)", "[^"]*", "[^"]*", "[a-z]+", \d+, "([^"]*)"\)', src, re.M):
        yield name, dict(p.split("=") for p in outfit.split())


def main(folder):
    os.makedirs(folder, exist_ok=True)
    l, cols, cw, ch, rows = list(looks()), 12, 40, 46, 8
    for page in range(0, len(l), cols * rows):
        c = Canvas(cols * cw, rows * ch)
        for i, (name, o) in enumerate(l[page:page + cols * rows]):
            x, y = i % cols * cw, i // cols * ch
            dressed(o, c, x + cw // 2, y + ch - 8)
            c.text(x + 2, y + ch - 6, name[:9], INK)
        b = c.big(3)
        png(os.path.join(folder, f"dress{page // (cols * rows) + 1}.png"), b.w, b.h, b.p, [(176, 190, 184)] + RGB[1:], False)
    print(len(l), "outfits")


main(sys.argv[1] if len(sys.argv) > 1 else "report")
