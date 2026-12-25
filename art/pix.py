"""Pictures that are written with characters: art/pix/*.txt. One character is one pixel, `KEY` says which colour.

A picture begins with a line "name option=value ...", rows follow, an empty line ends it. "--" begins the next frame.
A row that ends with | is the left half of a symmetrical row; it needs no dots on its left.
Options: n=2 the lowest row lies 2 pixels below the top of the head (hats, clothes, glasses: his body has rows 0..11, his legs 12..15);
dx=1 moved to the right; g=3,8 the pixel that is held (tools); t=8 ticks per frame; like=other map=R:B,W:N the same in other colours;
on=other at=7,6 the other one with these rows laid over it, from the pixel (7, 6) on: a dot leaves what is there, _ makes a hole.
Everything else is given to the game: whole (the picture takes the place of the body), blind (hides the eyes), same (an eye that is
not mirrored) ..."""
import os
from px import *

KEY = {
    "k": ink[1], "K": ink[0], "#": ink[1], "n": ink[2], "d": ink[3], "u": wood[1], "b": wood[2], "w": wood[3], "o": wood[4], "t": wood[5], "s": wood[6], "c": wood[7], "p": wood[8],
    "C": crab[3], "H": crab[2], "x": crab[1], "V": red[0], "W": red[1], "X": red[2], "R": red[3], "r": red[5], "h": red[6], "O": gold[2], "G": gold[3], "Y": gold[4], "y": gold[5],
    "U": orange[2], "E": orange[3], "P": green[1], "F": green[2], "M": green[3], "S": green[4], "L": green[5], "m": green[6], "D": sea[1], "e": sea[2], "T": sea[3], "f": sea[5], "i": sea[6],
    "N": blue[1], "B": blue[3], "A": blue[5], "a": blue[6], "q": indigo[1], "Q": indigo[2], "l": purple[1], "g": purple[3], "v": purple[5], "I": pink[2], "j": pink[3], "J": pink[4], "Z": mint[1], "z": mint[2],
    "1": grey[1], "2": grey[2], "3": grey[3], "4": grey[4], "5": grey[5], "6": grey[7], "0": water[1], "7": water[2], "8": water[3], "9": water[4],
    "{": brick[2], "}": brick[3], "(": stone[2], ")": stone[3], "[": stone[4], "]": stone[5], ",": leaf[2], ";": leaf[3], ":": leaf[4],
    "!": glow[0], "@": glow[1], "+": glow[2], "^": glow[3], "*": glow[4], "~": glow[5], "$": glow[6], "%": glow[7], "&": glow[8], "=": glow[9]}
HERE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "pix")
wrong = []


def grid(rows, name=""):
    full = [r for r in rows if not r.endswith("|")]
    w = max([len(r) for r in full] + [2 * len(r) - 2 for r in rows if r.endswith("|")])
    if full and (min(map(len, full)) != w or w % 2 and len(full) < len(rows)):
        wrong.append(f"{name}: rows of {sorted({len(r) for r in full})}, the widest is {w}")
    c = Canvas(w, len(rows))
    for y, r in enumerate(rows):
        if r.endswith("|"):
            r = r[:-1] + r[-2::-1]
        x = (w - len(r)) // 2 if len(r) < w else 0
        for i, ch in enumerate(r):
            if ch not in ". ":
                if ch not in KEY:
                    wrong.append(f"{name}: what is {ch}?")
                c.p[y * w + x + i] = KEY.get(ch, 1)
    return c


def laid(f, rows, x, y, name):
    c = f.copy()
    for j, r in enumerate(rows):
        for i, ch in enumerate(r):
            if ch in ". ":
                continue
            if ch not in KEY and ch != "_" or not (0 <= x + i < c.w and 0 <= y + j < c.h):
                wrong.append(f"{name}: what is {ch} at {x + i}, {y + j}?")
                continue
            c.p[(y + j) * c.w + x + i] = 0 if ch == "_" else KEY[ch]
    return c


def number(v):
    if ":" in v:
        return v
    if "," in v:
        return [number(q) for q in v.split(",")]
    return int(v) if v.lstrip("-").isdigit() else v


def pictures(name):
    with open(os.path.join(HERE, name + ".txt"), encoding="utf-8") as f:
        blocks = [b for b in f.read().split("\n\n") if b.strip()]
    done = {}
    for b in blocks:
        lines = [q for q in b.split("\n") if q and not q.startswith("//")]
        if not lines:
            continue
        head, *opts = lines[0].split()
        o = {k: number(v) if v else 1 for k, _, v in (p.partition("=") for p in opts)}
        if "like" in o:
            fs, old = done[o.pop("like")]
            m = {KEY[a]: KEY[z] for a, z in (p.split(":") for p in o.pop("map").split(","))}
            fs, o = [f.recolor(m) for f in fs], {**old, **o}
        elif "on" in o:
            fs, old = done[o.pop("on")]
            x, y = o.pop("at")
            fs, o = [laid(f, lines[1:], x, y, head) for f in fs], {**old, **o}
        else:
            parts = [[]]
            for r in lines[1:]:
                parts.append([]) if r == "--" else parts[-1].append(r)
            if not all(parts):
                wrong.append(f"{head}: an empty frame")
                continue
            fs = [grid(p, head) for p in parts]
        done[head] = (fs, dict(o))
        yield head, fs, dict(o)


def load(name, letter, n=0, middle=False, at=None, **common):
    """Makes a sheet of a file. The anchor is the middle of the top of his head, n rows above the lowest row; middle: the middle of
    the picture; at: a fixed place in all pictures."""
    sheet = Sheet(name)
    for head, fs, o in pictures(name):
        low, dx, dy, g, t = o.pop("n", n), o.pop("dx", 0), o.pop("dy", 0), o.pop("g", None), o.pop("t", 8)
        if len({(f.w, f.h) for f in fs}) > 1:
            wrong.append(f"{head}: the frames have different sizes")
        a = tuple(g) if g else at or (fs[0].w // 2 - dx, fs[0].h // 2 - dy if middle else fs[0].h - low)
        sheet.add(letter + head, fs, at=a, tpf=t, **{**common, **o})
    return sheet


def check():
    if wrong:
        raise SystemExit("mistakes in art/pix:\n" + "\n".join(wrong))
