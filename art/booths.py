"""Small games (sheet "booths"): darts and the claw machine (names o_...), and the soft toys that can be won (u_plush_...). Flat and
coarse, no outlines."""
import math
from px import *
from pix import grid

S = Sheet("booths")


def new(name, w, h, frames=1, tpf=8, at=None, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h)
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("o_" + name, fs, at=at or (w // 2, h), tpf=tpf, **meta)
        return f
    return do


def rows(name, *text, **kw):
    l = [grid(t.strip("\n").split("\n"), "o_" + name) for t in text]
    kw.setdefault("at", (l[0].w // 2, l[0].h // 2))
    S.add("o_" + name, l, **kw)


# ---- darts
ORDER = (20, 1, 18, 4, 13, 6, 10, 15, 2, 17, 3, 19, 7, 16, 8, 11, 14, 9, 12, 5)
DIGITS = {"0": "777 5.5 5.5 5.5 777", "1": ".5. 55. .5. .5. 555", "2": "555 ..5 555 5.. 555", "3": "555 ..5 .55 ..5 555", "4": "5.5 5.5 555 ..5 ..5",
          "5": "555 5.. 555 ..5 555", "6": "555 5.. 555 5.5 555", "7": "555 ..5 ..5 .5. .5.", "8": "555 5.5 555 5.5 555", "9": "555 5.5 555 ..5 555"}


def digits(c, s, x, y, col):
    for ch in s:
        for j, r in enumerate(DIGITS[ch].split()):
            for i, q in enumerate(r):
                if q != ".":
                    c.set(x + i, y + j, col)
        x += 4


def board(c, numbers=True):
    c.disc(60, 60, 60, ink[0]).disc(60, 60, 58, ink[1])
    for y in range(121):
        for x in range(121):
            dx, dy = x - 60, y - 60
            r = math.hypot(dx, dy)
            if r >= 46.5:
                continue
            k = int(((math.degrees(math.atan2(dx, -dy)) + 9) % 360) // 18) % 20
            dark = k % 2 == 0
            col = ink[2] if dark else wood[7]
            if 42.5 <= r or 24.5 <= r < 28.5:
                col = red[3] if dark else green[4]
            c.set(x, y, col)
    c.disc(60, 60, 5, green[4]).disc(60, 60, 2, red[3])
    for k, n in enumerate(ORDER if numbers else ()):
        a = math.radians(k * 18)
        s = str(n)
        x, y = 60 + math.sin(a) * 52.5, 60 - math.cos(a) * 52.5
        digits(c, s, round(x - (len(s) * 4 - 1) / 2 + .01), round(y - 2.5 + .01), wood[8])


new("board", 121, 121, at=(60, 60))(board)
new("boardblank", 121, 121, at=(60, 60))(lambda c: board(c, False))


@new("pub", 320, 180, at=(0, 0))
def _(c):
    c.rect(0, 0, 320, 146, brick[0])
    for x in range(0, 320, 20):  # planks
        c.rect(x, 0, 19, 146, wood[2]).rect(x + 19, 0, 1, 146, wood[1])
        c.rect(x + (x * 7) % 13 + 2, 20 + (x * 11) % 90, 2, 6, wood[1])
    c.rect(0, 108, 320, 3, wood[4]).rect(0, 111, 320, 32, wood[3])
    for x in range(0, 320, 40):
        c.rect(x + 4, 115, 32, 24, wood[2]).rect(x + 6, 117, 28, 20, wood[3])
    c.rect(0, 143, 320, 3, wood[1])
    c.rect(0, 146, 320, 34, wood[4])
    for y, o in ((146, 0), (157, 34), (169, 12)):
        c.rect(0, y + 10, 320, 1, wood[3])
        for x in range(o, 320, 72):
            c.rect(x, y, 1, 10, wood[3])
    # the cabinet of the board
    c.rect(94, 4, 132, 136, wood[1]).rect(97, 7, 126, 130, earth[2]).rect(97, 7, 126, 4, earth[1])
    for x in (100, 214):
        c.rect(x, 126, 6, 6, earth[1])
    # chalk
    c.rect(6, 12, 82, 92, wood[1]).rect(8, 14, 78, 86, wood[5]).rect(11, 17, 72, 80, sea[0]).rect(8, 98, 78, 4, wood[6]).rect(20, 96, 8, 2, grey[7]).rect(58, 96, 10, 2, pink[3])
    # a window and what stands about
    c.rect(238, 14, 72, 50, wood[1]).rect(241, 17, 66, 44, blue[1]).disc(290, 31, 8, gold[5]).disc(287, 29, 7, blue[1])
    for x, y in ((250, 24), (262, 40), (276, 22), (300, 50), (248, 52), (270, 54)):
        c.rect(x, y, 1, 1, grey[6])
    c.rect(273, 17, 2, 44, wood[1]).rect(241, 38, 66, 2, wood[1]).rect(236, 62, 76, 4, wood[4])
    c.rect(236, 92, 76, 3, wood[5]).rect(240, 95, 3, 5, wood[1]).rect(304, 95, 3, 5, wood[1])
    for x, k in ((244, gold), (262, grey), (296, orange)):  # cups
        c.rect(x, 79, 10, 6, k[4]).rect(x - 2, 80, 2, 3, k[3]).rect(x + 10, 80, 2, 3, k[3]).rect(x + 4, 85, 2, 4, k[3]).rect(x + 2, 89, 6, 3, k[2])
    c.rect(280, 80, 8, 12, green[3]).rect(282, 76, 4, 4, green[3]).rect(280, 84, 8, 4, wood[7])
    c.rect(110, 173, 100, 2, wood[7])


@new("doors", 126, 130, at=(63, 0))
def _(c):  # the cabinet is shut for the balloons
    c.rect(0, 0, 126, 130, wood[4])
    for x in (0, 64):
        c.rect(x, 0, 62, 130, wood[3]).rect(x + 5, 6, 52, 118, wood[2]).rect(x + 8, 9, 46, 112, wood[3])
        c.rect(x + 8, 9, 46, 1, wood[1]).rect(x + 8, 9, 1, 112, wood[1])
        for y in (24, 58, 92):
            c.rect(x + 9, y, 45, 1, wood[2])
    c.rect(62, 0, 2, 130, wood[1])
    for y in (14, 108):
        c.rect(0, y, 5, 8, gold[2]).rect(121, y, 5, 8, gold[2])
    # he himself, let into the wood
    for x, y, w, h in ((-24, 0, 48, 28), (-32, 10, 8, 8), (24, 10, 8, 8), (-20, 28, 4, 10), (-10, 28, 4, 10), (6, 28, 4, 10), (16, 28, 4, 10)):
        c.rect(63 + x, 44 + y, w, h, wood[5])
    c.rect(63 - 14, 52, 4, 8, wood[2]).rect(63 + 10, 52, 4, 8, wood[2]).rect(62, 40, 2, 46, wood[1])
    c.rect(56, 92, 4, 12, gold[4]).rect(66, 92, 4, 12, gold[4])


@new("lampbar", 60, 12, at=(30, 0), light=[[-20, 9, 60, 3, 150], [0, 9, 70, 3, 170], [20, 9, 60, 3, 150]])
def _(c):
    c.rect(0, 3, 60, 4, gold[2]).rect(0, 3, 60, 1, gold[4]).rect(28, 0, 4, 3, gold[1])
    for x in (6, 26, 46):
        c.rect(x, 6, 9, 3, gold[2]).rect(x + 1, 9, 7, 2, G_WHITE)


rows("dart", """
6.......
.65.....
.5445...
..445RR.
...5RRRR
...RRRRR
...RRRR.
....RR..""", at=(0, 0))
rows("dartfly", """
...........66
.........554.
.......554...
R.RR.554.....
RRRR54.......
.RRRR........
RRRRRR.......
..RR.........
..R..........""", """
.........6
.......54.
.....554..
RR.554....
RRR54.....
RRRR......
.RR.......""", """
......66
.....54.
RR.554..
RRR4....
RRR.....
.R......""", """
....6
R.54.
RR4..
.RR..""", at=(6, 4))
rows("oche", """
sssssssssssssssssssssssss
wwwwwwwwwwwwwwwwwwwwwwwww
bbbbbbbbbbbbbbbbbbbbbbbbb
.b.....................b.""", at=(12, 0))


rows("bug", """
6...6
.222.
22222
.222.""", """
.6.6.
.222.
22222
.222.""", tpf=5)
rows("sock", """
22......
2.......
RR......
WW......
RR......
WW......
RR......
.R......""", """
22......
2.RR....
2.RWW...
...WRR..
....RWW.
.....W..
........
........""", """
22......
2.RRWWRR
2.RRWWRR
..RRWW..
........
........
........
........""", at=(0, 0), tpf=1 << 20)


# ---- balloons, for a party
@new("balloon", 19, 30, at=(9, 11))
def _(c):
    c.disc(9, 11, 9, red[4], ry=11).disc(5, 6, 2, red[6], ry=3).poly([(9, 21), (6, 24), (12, 24)], red[3]).line(9, 25, 9, 27, grey[4]).line(10, 28, 10, 29, grey[4])


@new("balloonheart", 21, 30, at=(10, 11))
def _(c):
    c.disc(5, 7, 5, pink[3]).disc(15, 7, 5, pink[3]).poly([(0, 9), (20, 9), (10, 22)], pink[3]).rect(3, 4, 3, 3, pink[5]).rect(9, 22, 3, 2, pink[2]).line(10, 24, 10, 29, grey[4])


@new("balloonbomb", 21, 32, 2, 10, at=(10, 13))
def _(c, i):
    c.disc(10, 13, 10, ink[2]).disc(6, 9, 2, ink[4]).rect(8, 1, 5, 3, grey[3]).rect(12, 0, 2, 2, (G_ORANGE, G_YELLOW)[i])
    c.rect(6, 12, 3, 3, grey[7]).rect(12, 12, 3, 3, grey[7]).rect(7, 18, 7, 1, grey[7]).line(10, 24, 10, 31, grey[4])


@new("balloonstar", 23, 32, at=(11, 11))
def _(c):
    p = []
    for k in range(10):
        a, r = math.radians(k * 36), 11 if k % 2 == 0 else 5.2
        p.append((11 + math.sin(a) * r, 11 - math.cos(a) * r))
    c.poly(p, G_YELLOW).rect(9, 9, 2, 2, G_WHITE).line(11, 20, 11, 31, grey[4])


rows("pop", """
R...R...R
.R..R..R.
.........
.........
RR.....RR
.........
.........
.R..R..R.
R...R...R""", """
R.......R
.........
.........
.........
.........
.........
.........
.........
R.......R""", tpf=5)


# ---- the claw machine: a case that takes the whole picture
@new("caseback", 320, 180, at=(0, 0))
def _(c):
    c.rect(0, 0, 320, 180, purple[1])
    for j in range(8):
        for i in range(14):
            x, y = i * 26 - j % 2 * 13, 18 + j * 18
            c.disc(x, y, 5, purple[2]) if (i + j) % 3 else c.rect(x - 4, y - 1, 9, 3, indigo[1]).rect(x - 1, y - 4, 3, 9, indigo[1])
    c.rect(0, 20, 320, 5, purple[0]).rect(0, 25, 320, 1, ink[1])
    c.rect(0, 146, 320, 34, red[1])
    c.rect(12, 92, 46, 88, ink[0])


@new("case", 320, 180, 2, 24, at=(0, 0))
def _(c, i):
    c.rect(0, 0, 320, 180, red[3])
    c.rect(12, 24, 296, 126, 0)
    c.rect(8, 20, 304, 4, red[2]).rect(8, 24, 4, 126, red[2]).rect(308, 24, 4, 126, red[4]).rect(0, 0, 320, 2, red[5])
    c.rect(56, 90, 3, 60, glass[2]).rect(54, 88, 7, 3, grey[5])  # the wall of the chute
    c.rect(0, 150, 320, 30, red[3]).rect(0, 150, 320, 3, red[5]).rect(0, 153, 320, 2, red[2])
    c.rect(12, 157, 46, 21, red[1]).rect(15, 160, 40, 18, ink[0]).rect(15, 160, 40, 3, ink[2])  # the flap
    for k in range(20):
        x = 8 + k * 16
        c.rect(x, 6, 6, 6, (G_YELLOW, G_WHITE)[(k + i) % 2] if (k + i) % 2 == 0 else orange[4])
    c.rect(4, 14, 312, 2, red[2])


@new("trolley", 25, 9, at=(12, 0))
def _(c):
    c.rect(0, 0, 25, 6, grey[4]).rect(0, 0, 25, 1, grey[6]).rect(3, 6, 5, 3, grey[2]).rect(17, 6, 5, 3, grey[2]).rect(10, 5, 5, 4, gold[4])


@new("claw", 31, 26, 4, 1 << 20, at=(15, 0))
def _(c, i):
    c.rect(13, 0, 5, 4, grey[4]).rect(9, 4, 13, 7, gold[4]).rect(9, 9, 13, 2, gold[3]).rect(14, 6, 3, 3, red[3])
    a = [((9, 10), (1, 16), (5, 24)), ((9, 10), (3, 17), (7, 24)), ((9, 10), (5, 18), (10, 24)), ((9, 10), (6, 18), (13, 24))][i]
    for s in (0, 1):
        f = (lambda x: 30 - x) if s else (lambda x: x)
        for (x0, y0), (x1, y1) in zip(a, a[1:]):
            for d in (0, 1):
                c.line(f(x0 + d), y0, f(x1 + d), y1, grey[5] if d == 0 else grey[4])
        c.rect(f(a[2][0]) - (1 if s else 0), a[2][1] - 1, 2, 2, grey[6])


@new("stick", 21, 24, 3, 1 << 20, at=(10, 23))
def _(c, i):
    c.disc(10, 20, 9, ink[1], ry=3).disc(10, 19, 7, ink[2], ry=2)
    x = 10 + (i - 1) * 5
    c.line(10, 19, x, 8, grey[4], 2).disc(x, 6, 4, red[4]).rect(x - 2, 4, 2, 2, red[6])


@new("push", 23, 14, 2, 1 << 20, at=(11, 13))
def _(c, i):
    c.disc(11, 10, 11, ink[1], ry=3).disc(11, 7 + i * 2, 8, gold[3], ry=3).disc(11, 5 + i * 2, 8, gold[4], ry=3)


# ---- soft toys: a large head, a small belly
def plush(name, col, belly, extra, face=True, own=False):
    c = Canvas(21, 21, 0, (10, 20))
    if not own:
        c.rrect(-6, -9, 13, 8, col, 2).rect(-6, -2, 5, 2, col).rect(2, -2, 5, 2, col)
        c.rrect(-3, -7, 7, 6, belly, 1)
        c.rrect(-8, -18, 17, 11, col, 3)
    extra(c)
    if face:
        c.rect(-5, -13, 2, 2, ink[1]).rect(4, -13, 2, 2, ink[1])
    S2.add("u_plush_" + name, [c], at=(10, 20), on="table", use="hug")


S2 = S


def _(c):
    c.rect(-8, -20, 4, 3, earth[4]).rect(5, -20, 4, 3, earth[4]).rect(-7, -19, 2, 2, earth[5]).rect(6, -19, 2, 2, earth[5]).rrect(-3, -12, 7, 4, earth[5], 1).rect(-1, -12, 3, 2, ink[1])


plush("bear", earth[4], earth[5], _)


def _(c):
    c.rect(-6, -21, 3, 6, grey[7]).rect(4, -21, 3, 6, grey[7]).rect(-5, -20, 1, 4, pink[4]).rect(5, -20, 1, 4, pink[4]).rect(0, -11, 1, 1, pink[2]).rect(-7, -11, 2, 1, pink[4]).rect(6, -11, 2, 1, pink[4])


plush("bunny", grey[7], pink[5], _)


def _(c):
    c.rect(-8, -20, 2, 3, grey[4]).rect(-8, -19, 4, 2, grey[4]).rect(7, -20, 2, 3, grey[4]).rect(5, -19, 4, 2, grey[4]).rect(0, -11, 1, 1, pink[3]).rect(-1, -18, 1, 3, grey[3]).rect(1, -18, 1, 3, grey[3]).rect(-8, -11, 3, 1, grey[6]).rect(6, -11, 3, 1, grey[6])


plush("cat", grey[4], grey[6], _)


def _(c):
    c.rect(-10, -17, 4, 7, wood[3]).rect(7, -17, 4, 7, wood[3]).rrect(-3, -12, 7, 5, wood[8], 1).rect(-1, -12, 3, 2, ink[1]).rect(0, -8, 1, 1, red[4])


plush("dog", wood[6], wood[8], _)


def _(c):
    c.rect(-9, -20, 5, 4, ink[2]).rect(5, -20, 5, 4, ink[2]).rrect(-6, -15, 4, 5, ink[2], 1).rrect(3, -15, 4, 5, ink[2], 1).rect(-6, -9, 2, 6, ink[2]).rect(5, -9, 2, 6, ink[2]).rect(-6, -2, 5, 2, ink[2]).rect(2, -2, 5, 2, ink[2]).rect(0, -10, 1, 1, ink[1])
    c.rect(-5, -13, 2, 2, grey[7]).rect(4, -13, 2, 2, grey[7])


plush("panda", grey[7], grey[7], _, False)


def _(c):
    c.poly([(-8, -21), (-8, -16), (-3, -17)], orange[2]).poly([(8, -21), (8, -16), (3, -17)], orange[2]).rrect(-8, -11, 7, 4, wood[8], 1).rrect(2, -11, 7, 4, wood[8], 1).rect(-1, -10, 3, 2, ink[1]).rect(7, -7, 4, 5, orange[2]).rect(8, -8, 3, 2, wood[8])


plush("fox", orange[2], wood[8], _)


def _(c):
    c.rect(-7, -20, 4, 3, pink[3]).rect(4, -20, 4, 3, pink[3]).rrect(-3, -12, 7, 4, pink[2], 1).rect(-2, -11, 1, 2, red[1]).rect(2, -11, 1, 2, red[1])


plush("pig", pink[3], pink[4], _)


def _(c):
    c.rrect(-8, -21, 6, 6, green[4], 1).rrect(3, -21, 6, 6, green[4], 1).rect(-6, -19, 2, 2, ink[1]).rect(5, -19, 2, 2, ink[1]).rect(-5, -11, 11, 1, green[2]).rect(-7, -12, 2, 1, pink[3]).rect(6, -12, 2, 1, pink[3])


plush("frog", green[4], green[6], _, False)


def _(c):
    c.rrect(-6, -15, 13, 8, grey[7], 2).rect(-1, -11, 3, 2, orange[3]).rect(-6, -2, 5, 2, orange[3]).rect(2, -2, 5, 2, orange[3]).rect(-8, -9, 2, 6, blue[2]).rect(7, -9, 2, 6, blue[2])


plush("penguin", blue[2], grey[7], _)


def _(c):
    c.rrect(-3, -12, 7, 3, orange[3], 1).rect(-1, -20, 2, 2, gold[4]).rect(1, -21, 2, 2, gold[4]).rect(-6, -2, 5, 2, orange[3]).rect(2, -2, 5, 2, orange[3])


plush("duck", gold[4], gold[5], _)


def _(c):
    c.disc(-8, -17, 3, grey[4]).disc(8, -17, 3, grey[4]).disc(-8, -17, 1, pink[4]).disc(8, -17, 1, pink[4]).rrect(-1, -13, 3, 5, ink[1], 1)


plush("koala", grey[4], grey[6], _)


def _(c):
    c.rect(-7, -20, 3, 3, orange[3]).rect(5, -20, 3, 3, orange[3]).rect(-1, -18, 1, 3, ink[1]).rect(1, -18, 1, 3, ink[1]).rect(-8, -14, 2, 1, ink[1]).rect(7, -14, 2, 1, ink[1]).rect(-8, -12, 2, 1, ink[1]).rect(7, -12, 2, 1, ink[1]).rrect(-3, -11, 7, 3, wood[8], 1).rect(0, -11, 1, 1, pink[2]).rect(-6, -6, 2, 1, ink[1]).rect(5, -6, 2, 1, ink[1])


plush("tiger", orange[3], wood[8], _)


def _(c):
    for x, y in ((-7, -18), (-3, -20), (1, -20), (5, -18), (-9, -14), (8, -14)):
        c.disc(x, y, 3, wood[8])
    c.rrect(-6, -16, 13, 9, earth[4], 2).rect(-9, -13, 3, 2, earth[4]).rect(7, -13, 3, 2, earth[4]).rect(-6, -2, 4, 2, earth[2]).rect(3, -2, 4, 2, earth[2])


plush("sheep", wood[8], wood[8], _)


def _(c):
    c.rect(-8, -20, 2, 3, wood[3]).rect(7, -20, 2, 3, wood[3]).disc(-4, -13, 4, wood[7]).disc(4, -13, 4, wood[7]).poly([(-1, -11), (1, -11), (0, -8)], orange[3]).rect(-8, -8, 3, 6, wood[2]).rect(6, -8, 3, 6, wood[2]).rect(-2, -5, 1, 1, wood[4]).rect(0, -3, 1, 1, wood[4]).rect(2, -5, 1, 1, wood[4])


plush("owl", wood[3], wood[6], _)


def _(c):
    c.rrect(-8, -18, 17, 13, purple[4], 4)
    for i, x in enumerate((-9, -5, -1, 3, 7)):
        c.rect(x, -6, 3, 4 + i % 2, purple[4]).rect(x + (-1 if i < 2 else 1 if i > 2 else 0), -2 + i % 2, 3, 2, purple[4])
    c.rect(-2, -10, 5, 1, purple[1]).rect(-7, -11, 2, 1, pink[3]).rect(6, -11, 2, 1, pink[3]).rect(3, -17, 3, 2, purple[6])


plush("octopus", purple[4], purple[4], _, own=True)


def _(c):
    c.rrect(-10, -13, 17, 13, blue[5], 4).rect(-9, -4, 14, 3, grey[7]).rect(6, -9, 3, 5, blue[5]).rect(7, -14, 3, 5, blue[5]).rect(9, -16, 2, 4, blue[5]).rect(-3, -16, 2, 3, water[4]).rect(-6, -18, 3, 2, water[4]).rect(-1, -18, 3, 2, water[4])
    c.rect(-7, -8, 2, 2, ink[1]).rect(-9, -5, 3, 1, blue[3])


plush("whale", blue[5], blue[5], _, False, True)


def _(c):
    c.rrect(-7, -19, 15, 18, grey[6], 4).rect(-7, -6, 15, 5, grey[6])
    for x in (-7, -1, 5):
        c.rect(x, -1, 3, 1, grey[6])
    c.rect(-1, -10, 3, 3, ink[1]).rect(-7, -11, 2, 1, pink[4]).rect(6, -11, 2, 1, pink[4])


plush("ghost", grey[6], grey[6], _, own=True)


def _(c):
    c.disc(2, -9, 8, orange[2]).disc(2, -9, 5, orange[3]).disc(3, -9, 2, orange[2]).rrect(-10, -4, 20, 4, gold[5], 1).rrect(-10, -12, 6, 10, gold[5], 1).rect(-10, -15, 1, 3, gold[4]).rect(-6, -15, 1, 3, gold[4])
    c.rect(-9, -10, 1, 2, ink[1]).rect(-6, -10, 1, 2, ink[1])


plush("snail", gold[5], gold[5], _, False, True)


def _(c):
    c.poly([(-3, -17), (3, -21), (4, -15)], blue[3]).rect(-5, -10, 11, 2, grey[7])
    for x in range(-5, 6, 2):
        c.rect(x, -9, 1, 1, blue[4])
    c.rect(-9, -8, 3, 3, blue[4]).rect(7, -8, 3, 3, blue[4])


plush("shark", blue[4], grey[7], _)


def _(c):
    for x in range(-8, 9, 3):
        c.rect(x, -20 + abs(x) // 4, 2, 4, wood[2])
    c.rect(-9, -16, 2, 5, wood[2]).rect(8, -16, 2, 5, wood[2]).rrect(-6, -15, 13, 8, wood[7], 2).rect(-1, -11, 3, 2, ink[1])


plush("hedgehog", wood[3], wood[7], _)


def _(c):
    c.rect(0, -21, 1, 3, grey[3]).rect(-1, -21, 3, 1, G_RED).rect(-6, -15, 13, 6, ink[1]).rect(-4, -14, 2, 3, G_CYAN).rect(3, -14, 2, 3, G_CYAN).rect(-9, -15, 1, 5, grey[3]).rect(9, -15, 1, 5, grey[3]).rect(-1, -6, 3, 2, G_GREEN).rect(-8, -8, 2, 5, grey[4]).rect(7, -8, 2, 5, grey[4])


plush("robot", grey[5], grey[4], _, False)


def _(c):
    c.rect(-6, -21, 2, 4, gold[4]).rect(5, -21, 2, 4, gold[4]).poly([(-9, -9), (-6, -10), (-6, -4)], red[4]).poly([(9, -9), (6, -10), (6, -4)], red[4]).rect(-1, -20, 3, 2, red[4]).rect(-2, -10, 1, 1, green[1]).rect(2, -10, 1, 1, green[1]).rect(-3, -6, 7, 1, gold[4]).rect(-3, -4, 7, 1, gold[4])


plush("dragon", green[4], gold[5], _)


def _(c):
    c.poly([(-1, -17), (1, -17), (0, -21)], gold[4]).rect(-8, -19, 3, 5, G_PINK).rect(-9, -15, 3, 6, pink[4]).rect(6, -19, 3, 5, mint[3]).rect(7, -15, 3, 6, blue[6]).rect(-7, -11, 2, 1, pink[3]).rect(6, -11, 2, 1, pink[3]).rect(0, -10, 1, 1, pink[2])


plush("unicorn", grey[7], pink[5], _)


def _(c):  # himself, in gold
    c.rect(-8, -16, 17, 11, gold[4]).rect(-10, -12, 2, 3, gold[4]).rect(9, -12, 2, 3, gold[4])
    for x in (-7, -4, 3, 6):
        c.rect(x, -5, 2, 5, gold[3])


plush("clawd", gold[4], gold[4], _, own=True)
