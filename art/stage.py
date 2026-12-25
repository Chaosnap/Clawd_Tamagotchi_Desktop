"""What only the title page needs (sheet "stage"): the word CLAWD in thin and thick strokes, one pixel of it is one pixel of the screen
(j_word_...); the wall of the room, a lower stall, the posts of the pier, tufts of grass, and trees and stones under snow (st_...)."""
import math

from px import *
import deep, furniture, houses, nature  # noqa: F401

S = Sheet("stage")
M = 0xFFFFFFFF


def mixed(x, y, seed):
    """The same numbers as hash() of the game."""
    h = (x * 374761393 + y * 668265263 + seed * 2246822519) & M
    h = ((h ^ h >> 13) * 1274126177) & M
    h ^= h >> 16
    return ((h * 2654435769) & M) >> 8 & 0xFFFF


def old(name):
    """A copy of a picture that another sheet holds, its origin at the anchor."""
    for s in Sheet.all:
        for n, fs, _, _ in s.items:
            if n == name:
                f, ax, ay = fs[0]
                c = f.copy()
                c.ox, c.oy = ax, ay
                return c
    raise KeyError(name)


# ---- the word: thick stems, hair-thin joints, all of it drawn by rule
HIGH, STEM, HAIR = 52, 10, 2


def oval(x, y, cx, cy, rx, ry):
    return ((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2 <= 1


def slant(x, y, x0, y0, x1, y1, w):
    """A slanting stem, w wide, measured level."""
    if not min(y0, y1) <= y <= max(y0, y1):
        return False
    c = x0 + (x1 - x0) * (y - y0) / (y1 - y0)
    return c <= x < c + w


def foot(x, y, x0, x1, y0):
    return x0 <= x < x1 and y0 <= y < y0 + HAIR


def corner(x, y, a, b, at, down, r=5):
    """The soft inner corners between a stem and its foot."""
    d = y - at if down else at - y
    if d < 0 or d > r:
        return False
    e = r - math.sqrt(max(0, r * r - (r - d) ** 2))
    return a - e <= x < b + e


def letter_c(x, y):
    if oval(x, y, 23, HIGH / 2, 23, HIGH / 2 + .6) and not oval(x, y, 26.5, HIGH / 2, 15.5, HIGH / 2 - HAIR):
        return not (x > 27 and HIGH * .30 < y < HIGH * .72)
    return 40 <= x < 43 and 0 <= y < HIGH * .30 and x - 40 >= y / (HIGH * .30) * 1.2 - .6


def letter_l(x, y):
    if 6 <= x < 6 + STEM or foot(x, y, 0, 12 + STEM, 0) or foot(x, y, 0, 38, HIGH - HAIR):
        return True
    if corner(x, y, 6, 6 + STEM, HAIR, True) or x < 6 + STEM / 2 and corner(x, y, 6, 6 + STEM, HIGH - HAIR, False):
        return True
    e = HIGH - HAIR - y
    return 38 - 2.2 - max(0, 1 - e / 15) ** 2 * 9 <= x < 38 and 0 <= e <= 15


def letter_a(x, y):
    return slant(x, y, 21.5, 0, 5.5, HIGH - HAIR, 2.6) or slant(x, y, 19, 0, 36, HIGH - HAIR, STEM + 1.2) or foot(x, y, 0, 14, HIGH - HAIR) or foot(x, y, 31, 54, HIGH - HAIR)


def letter_w(x, y):
    if slant(x, y, 5, 0, 18.5, HIGH, STEM + .6) or slant(x, y, 36.5, 0, 23.8, HIGH, 2.6) or slant(x, y, 30.5, 0, 44, HIGH, STEM + .6) or slant(x, y, 63.5, 0, 49.4, HIGH, 2.6):
        return True
    return foot(x, y, 0, 21, 0) or foot(x, y, 26, 46, 0) or foot(x, y, 57, 72, 0)


def letter_d(x, y):
    if 6 <= x < 6 + STEM or foot(x, y, 0, 24, 0) or foot(x, y, 0, 24, HIGH - HAIR):
        return True
    if x < 6 and (corner(x, y, 6, 6 + STEM, HAIR, True) or corner(x, y, 6, 6 + STEM, HIGH - HAIR, False)):
        return True
    return x >= 22 and oval(x, y, 22, HIGH / 2, 26, HIGH / 2 + .3) and not oval(x, y, 22, HIGH / 2, 15.5, HIGH / 2 - HAIR)


for n, wide, inside in (("c", 43, letter_c), ("l", 38, letter_l), ("a", 54, letter_a), ("w", 72, letter_w), ("d", 48, letter_d)):
    c = Canvas(wide, HIGH)
    for j in range(HIGH):
        for i in range(wide):
            if inside(i + .5, j + .5):
                c.set(i, j, wood[8])
    fs = [c]
    if n == "a":  # instead of a bar it has his eyes: open, shut, and left out, for the game lets them look about
        fs = [c.copy().rect(15, 31, 5, 6, wood[8]).rect(24, 31, 5, 6, wood[8]), c.copy().rect(15, 34, 5, 1, wood[8]).rect(24, 34, 5, 1, wood[8]), c]
    S.items.append(("j_word_" + n, [(f, 0, 0) for f in fs], 8, {}))  # not cropped: they stand side by side


# ---- the room: green wall, boards below, a round window that one looks through
def wall():
    w, h, o = 364, 120, 22  # column 22 is the left edge of the picture
    c = Canvas(w, h)
    c.rect(0, 0, w, h, green[2])
    for y in range(h):
        for x in range(w):
            if x % 22 == 5 and y % 18 == 9 or x % 22 == 16 and y % 18 == 0:
                c.set(x, y, green[4])
    c.rect(0, 96, w, 24, wood[3]).rect(0, 94, w, 2, wood[5]).rect(0, 116, w, 4, wood[2])
    for x in range(0, w, 16):
        c.rect(x, 96, 1, 20, wood[2])
    cx, cy, r = o + 160, 90, 21
    for y in range(h):
        for x in range(w):
            d = math.hypot(x - cx + .5, y - cy + .5)
            if d < r:
                c.set(x, y, wood[4] if x in (cx - 1, cx) or y in (cy - 1, cy) else 0)
            elif d < r + 4.2:
                c.set(x, y, wood[5] if d < r + 1.4 else wood[4])
            elif d < r + 5.2:
                c.set(x, y, wood[2])
    c.rect(cx - 38, 112, 76, 3, wood[5]).rect(cx - 38, 115, 76, 2, wood[2])
    for name, x, y in (("u_vase", cx - 28, 112), ("u_bonsai", cx + 29, 112), ("u_photo_tall", o + 108, 90), ("u_cuckoo", o + 211, 82), ("u_shelf_wall", o + 240, 89), ("u_jars", o + 240, 86)):
        c.put(old(name), x, y)
    x, y = o + 100, 68                                                                                 # what hangs in the frame: him, by the sea
    c.rect(x, y, 15, 20, blue[5]).rect(x, y + 11, 15, 9, sea[3]).rect(x + 2, y + 13, 5, 1, sea[4]).rect(x + 8, y + 17, 5, 1, sea[4])
    c.rect(x + 3, y + 5, 9, 6, crab[3]).rect(x + 1, y + 7, 13, 2, crab[3]).rect(x + 5, y + 7, 1, 2, ink[1]).rect(x + 9, y + 7, 1, 2, ink[1])
    for i in (3, 5, 9, 11):
        c.rect(x + i, y + 11, 1, 2, crab[3])
    return c


S.add("st_wall", wall(), at=(182, 119))


# ---- a stall that is lower than the one on the plaza, so that the word has room above it
def stall():
    c = Canvas(88, 52, 0, (44, 51))
    c.rect(-34, -37, 3, 37, wood[2]).rect(31, -37, 3, 37, wood[2]).rect(-31, -36, 62, 24, wood[1])
    for i, (a, w) in enumerate(((red[3], 6), (sea[4], 5), (gold[3], 6), (grey[6], 5), (purple[4], 6), (red[4], 5), (blue[4], 6), (green[4], 5))):         # bowls and bottles
        x = -29 + i * 7
        c.rect(x, -24, w, 3, a).rect(x + 1, -28 - i % 3, 2, 4 + i % 3, (green[3], wood[4], glass[1])[i % 3])
    c.rect(-31, -21, 62, 2, wood[4])
    c.rect(-38, -14, 76, 14, wood[3]).rect(-38, -14, 76, 3, wood[5]).rect(-38, -11, 76, 1, wood[2]).rect(-38, -2, 76, 2, wood[1])
    for x in range(-30, 38, 12):
        c.rect(x, -10, 1, 8, wood[2])
    for i in range(8):                                                                                                                                   # short curtains
        k = blue[2 if i % 2 else 3]
        c.rect(-34 + i * 9 - (i > 3), -37, 8, 10, k).rect(-32 + i * 9 - (i > 3), -34, 4, 4, grey[7] if i in (1, 3, 5) else k)
    for y in range(12):
        a = 32 + y * 9 // 11
        c.rect(-a, y - 49, a * 2, 1, wood[4 if y % 4 == 0 else 3 if y % 4 < 3 else 2])
    c.rect(-41, -37, 82, 1, wood[1]).rect(-14, -48, 28, 10, wood[6]).rect(-14, -39, 28, 1, wood[4])
    c.rect(-6, -46, 12, 6, crab[3]).rect(-9, -45, 3, 2, crab[3]).rect(6, -45, 3, 2, crab[3]).rect(-4, -45, 2, 2, ink[1]).rect(2, -45, 2, 2, ink[1])
    for x in (-31, 30):
        c.rect(x, -36, 1, 2, wood[1]).disc(x, -29, 4, G_ORANGE, 5).rect(x - 2, -35, 5, 1, wood[1]).rect(x - 2, -24, 5, 1, wood[1]).rect(x - 3, -29, 7, 1, glow[0])
    c.disc(-20, -16, 6, stone[2], 3).rect(-26, -16, 13, 3, stone[1]).disc(-20, -17, 4, orange[2], 1.4)
    return c.rect(8, -18, 9, 4, grey[7]).rect(9, -20, 7, 2, wood[5]).rect(22, -17, 3, 3, red[3]).rect(26, -18, 2, 4, wood[1])


S.add("st_stall", stall())


# ---- under snow
def snowed(a, n=2):
    c = a.copy()
    for i in range(a.w):
        for j in range(a.h):
            if a.p[j * a.w + i]:
                for q in range(n):
                    if j + q < a.h and a.p[(j + q) * a.w + i] and j < a.h - 3:
                        c.p[(j + q) * a.w + i] = grey[7] if q < n - 1 else grey[6]
                break
    return c


def snowtree(a):
    c = a.copy()
    p = lambda i, j: a.p[j * a.w + i]
    for j in range(a.h):
        for i in range(a.w):
            if p(i, j) and (j == 0 or not p(i, j - 1) or j > 1 and not p(i, j - 2)) and j < a.h - 10:
                c.p[j * a.w + i] = grey[7] if (j + i) % 5 else grey[6]
            elif p(i, j) and j > 3 and mixed(i // 3, j // 2, 7) % 7 == 0 and j < a.h - 12:
                c.p[j * a.w + i] = grey[6]
    return c


S.add("st_teahouse", snowed(old("b2_teahouse"), 3))
S.add("st_lantern", snowed(old("d_lantern")))
for n in "123":
    S.add("st_rock" + n, snowed(old("n_rock" + n)))
S.add("st_pine", snowtree(old("n_pine")))
S.add("st_pine2", snowtree(old("n_pine2")))

# ---- small things
for k in range(2):
    c = Canvas(9, 7, 0, (4, 6))
    for x, h, s in ((1, 4, 2), (3, 6, 3), (4, 3, 2), (6, 5, 3), (8, 3, 2)):
        for j in range(h):
            c.p[(6 - j) * 9 + (x if j < h - 2 else min(8, x + (x + k) % 2))] = grass[s]
    S.add("st_tuft" + str(k), c)
S.add("st_post", Canvas(5, 13, 0, (2, 13)).rect(-2, -13, 5, 13, wood[2]).rect(-2, -13, 5, 2, wood[4]).rect(-1, -11, 1, 11, wood[3]))


# the camp fire from the moment when it is lit: embers, two small flames, two larger ones; after that y_campfire goes on
def fire(h, i):
    c = Canvas(30, 30, 0, (15, 26))
    for x in (-9, -5, 0, 5, 8):
        c.rect(x - 1, -3 + abs(x) // 5, 4, 3, stone[3 if x % 2 else 2])
    c.line(-6, -2, 5, -5, wood[2], 2).line(6, -2, -5, -5, wood[3], 2)
    if not h:
        return c.rect(-2, -4, 2, 1, G_RED).rect(2, -5, 1, 1, G_RED).rect(-4, -3, 1, 1, G_RED)
    for y in range(h):
        w = int((1 - y / h) * (2 + h / 4) + 1)
        d = round(math.sin(y / 2.5 + i * 1.6) * y / 9)
        c.rect(-w + d, -5 - y, w * 2, 1, G_RED if y > h * .75 else G_ORANGE)
        if y < h * .6:
            c.rect(-w // 2 + d, -5 - y, w, 1, G_YELLOW)
    return c


S.add("st_fire", [fire(h, i) for i, h in enumerate((0, 4, 5, 9, 10))], at=(15, 26), tpf=7)
