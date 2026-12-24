"""Crab Runner (sheet "runner", names r...): four landscapes in layers that join at their sides, what stands in the way, and what helps.
r<k>_far and r<k>_near are 192 wide, r<k>_ground 64; k: 0 beach, 1 forest, 2 circuit city, 3 stars. Everything flat and coarse."""
from px import *
from pix import grid

S = Sheet("runner")


def new(name, w, h, frames=1, tpf=8, at=None, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h)
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("r" + name, fs, at=at or (w // 2, h), tpf=tpf, **meta)
        return f
    return do


def rows(name, *text, **kw):
    S.add("r" + name, [grid(t.strip("\n").split("\n"), name) for t in text], **kw)


def hills(c, y, amp, col, seed, step=4, top=None):
    """A line of hills that joins at the sides, in steps of a few pixels."""
    r = random.Random(seed)
    a = [(r.randint(1, 4), r.random() * 6.28, r.random()) for _ in range(4)]
    for x in range(0, c.w, step):
        h = sum(math.sin(x / c.w * 6.28318 * k + p) * v for k, p, v in a) / 2
        t = int(y - h * amp)
        c.rect(x, t, step, c.h - t, col)
        if top:
            c.rect(x, t, step, 2, top)


# ---- beach
@new("0_far", 192, 44, at=(0, 44))
def _(c):
    hills(c, 34, 9, sea[6], 3, 6)
    c.rect(0, 40, 192, 4, sea[6])
    c.rect(130, 12, 6, 24, grey[6]).rect(130, 18, 6, 4, red[4]).rect(130, 26, 6, 4, red[4]).rect(128, 8, 10, 4, grey[5]).rect(131, 4, 4, 4, gold[4])


@new("0_near", 192, 56, at=(0, 56))
def _(c):
    hills(c, 44, 7, sand[4], 11, 4, sand[5])
    for x, h in ((22, 9), (27, 12), (32, 8), (120, 10), (126, 13), (131, 9), (176, 9), (181, 7)):
        c.rect(x, 46 - h, 2, h, green[5]).rect(x + 1, 44 - h, 2, 3, green[6])
    c.rect(66, 18, 2, 30, wood[4]).poly([(50, 22), (58, 12), (67, 9), (76, 12), (84, 22)], red[4]).poly([(58, 22), (63, 12), (67, 9), (71, 12), (76, 22)], grey[7])
    c.rect(88, 38, 18, 4, sea[4]).rect(86, 42, 22, 2, wood[4]).rect(102, 30, 4, 10, sea[4])


@new("0_ground", 64, 44, at=(0, 0))
def _(c):
    c.rect(0, 0, 64, 44, sand[4]).rect(0, 0, 64, 4, sand[5]).rect(0, 16, 64, 28, sand[3])
    for x in range(0, 64, 8):
        c.rect(x, 4, 4 + x % 3 * 2, 2, sand[5]).rect(x, 16 - x % 5, 8, 2 + x % 5, sand[3])
    for x, y in ((6, 10), (30, 12), (50, 9)):
        c.rect(x, y, 4, 2, sand[3])
    for x, y, k in ((14, 24, sand[2]), (40, 30, sand[2]), (56, 22, sand[2]), (24, 36, grey[6])):
        c.rect(x, y, 6, 3, k)


# ---- forest
def pines(c, base, col, seed, lo, hi, gap):
    r = random.Random(seed)
    x = 0
    while x < c.w:
        h, w = r.randint(lo, hi), r.randint(8, 12) & ~1
        for i in range(h // 4):
            u = min(w, 2 + i * 2 % (w + 2) + i // 3 * 2)
            for d in (-c.w, 0, c.w):
                c.rect(x - u // 2 + d, base - h + i * 4, u, 4, col)
        x += r.randint(gap - 3, gap + 4)
    c.rect(0, base - 4, c.w, c.h - base + 4, col)


@new("1_far", 192, 74, at=(0, 74))
def _(c):
    pines(c, 66, green[6], 5, 30, 58, 11)
    pines(c, 74, green[5], 8, 22, 44, 12)


@new("1_near", 192, 150, at=(0, 150))
def _(c):
    for x, w in ((14, 14), (78, 10), (136, 16)):
        c.rect(x, 0, w, 150, wood[2]).rect(x, 0, 3, 150, wood[3])
        c.rect(x - 4, 142, w + 8, 8, wood[2])
        for y in range(18, 140, 29):
            c.rect(x + 5, y + x % 11, 4, 7, wood[1])
    c.rect(28, 40, 18, 5, wood[2]).rect(66, 66, 14, 4, wood[2]).rect(118, 34, 20, 5, wood[2])
    for x, y, r, k in ((8, 2, 20, 3), (44, -2, 18, 4), (84, 4, 20, 3), (116, -4, 20, 4), (150, 2, 22, 3), (186, -2, 18, 4), (200, 2, 20, 3), (52, 40, 10, 4), (60, 64, 9, 4), (112, 32, 11, 3)):
        for d in (0, -192):
            c.disc(x + d, y, r, green[k], ry=r * 3 // 4)


@new("1_ground", 64, 44, at=(0, 0))
def _(c):
    c.rect(0, 0, 64, 44, earth[3]).rect(0, 0, 64, 6, green[4]).rect(0, 0, 64, 2, green[5])
    for x in range(0, 64, 4):
        c.rect(x, 6, 4, (x * 7 // 4) % 4 + 1, green[3])
    for x, y, w in ((8, 18, 8), (34, 14, 6), (50, 24, 9), (20, 32, 7), (44, 36, 8)):
        c.rect(x, y, w, 4, earth[2]).rect(x + 2, y, w - 4, 1, earth[4])


# ---- circuit city
@new("2_far", 192, 92, at=(0, 92))
def _(c):
    r = random.Random(4)
    x = 0
    while x < 192:
        w = min(r.choice((16, 20, 24, 28)), 192 - x)
        h = r.randint(34, 82)
        c.rect(x, 92 - h, w, h, indigo[2])
        if r.random() < .5:
            c.rect(x + w // 2 - 1, 92 - h - 8, 2, 8, indigo[2]).set(x + w // 2 - 1, 92 - h - 9, red[4])
        for y in range(92 - h + 4, 88, 7):
            for q in range(x + 3, x + w - 4, 5):
                if r.random() < .42:
                    c.rect(q, y, 2, 3, r.choice((gold[4], gold[4], sea[5], pink[4])))
        x += w


@new("2_near", 192, 76, at=(0, 76))
def _(c):
    def chip(x, w, h, k):
        c.rect(x, 76 - h, w, h, ink[2]).rect(x, 76 - h, w, 3, ink[3])
        for y in range(76 - h + 6, 74, 8):
            c.rect(x - 4, y, 4, 3, grey[5]).rect(x + w, y, 4, 3, grey[5])
        c.rect(x + 6, 76 - h + 10, w - 12, 9, k).rect(x + 6, 76 - h + 24, w // 2 - 4, 2, grey[4]).rect(x + 6, 76 - h + 29, w // 3, 2, grey[4])
    chip(10, 40, 52, sea[3])
    chip(76, 28, 38, pink[3])
    chip(128, 46, 62, gold[3])
    c.rect(60, 36, 8, 40, blue[3]).rect(60, 34, 8, 3, grey[6]).rect(65, 40, 2, 34, blue[5])
    c.rect(112, 48, 8, 28, red[2]).disc(116, 46, 5, red[3]).rect(182, 40, 7, 36, blue[3]).rect(182, 38, 7, 3, grey[6])


@new("2_ground", 64, 44, at=(0, 0))
def _(c):
    c.rect(0, 0, 64, 44, green[1]).rect(0, 0, 64, 3, green[3]).rect(0, 3, 64, 2, green[2])
    for y, k in ((11, gold[3]), (19, gold[3]), (31, gold[2])):
        c.rect(0, y, 64, 2, k)
    c.rect(18, 11, 2, 9, gold[3]).rect(44, 19, 2, 13, gold[2])
    for x, y in ((18, 11), (44, 19), (44, 31), (8, 31), (58, 11)):
        c.rect(x - 2, y - 2, 6, 6, gold[4]).rect(x, y, 2, 2, ink[1])


# ---- stars
@new("3_far", 192, 100, at=(0, 100))
def _(c):
    c.disc(48, 40, 22, purple[3]).disc(43, 36, 17, purple[4]).ring(48, 40, 34, gold[3], 2, ry=8)
    c.disc(150, 66, 11, sea[3]).disc(147, 63, 8, sea[4])
    c.disc(112, 18, 5, orange[3])


@new("3_near", 192, 60, at=(0, 60))
def _(c):
    hills(c, 48, 10, indigo[2], 21, 6)
    hills(c, 56, 5, indigo[1], 9, 4)
    for x, y in ((20, 14), (70, 26), (120, 8), (168, 20)):
        c.rect(x, y, 10, 4, indigo[2]).rect(x + 2, y - 2, 6, 2, indigo[2]).rect(x + 3, y + 4, 4, 2, indigo[1])


@new("3_ground", 64, 44, at=(0, 0))
def _(c):
    c.rect(0, 0, 64, 7, purple[4]).rect(0, 0, 64, 2, purple[5]).rect(0, 5, 64, 3, purple[3])
    for x in range(0, 64, 16):
        h = 10 + x * 5 % 13
        c.poly([(x, 8), (x + 15, 8), (x + 8, 8 + h)], purple[2]).poly([(x, 8), (x + 7, 8), (x + 7, 6 + h)], purple[3])
    for x, y in ((6, 2), (28, 3), (50, 2)):
        c.rect(x, y, 3, 2, gold[4])


# ---- in the way
@new("_rock", 18, 13)
def _(c):
    c.rrect(1, 3, 16, 10, stone[2], 2).rect(3, 1, 9, 4, stone[3]).rect(4, 3, 8, 3, stone[4]).rect(1, 11, 16, 2, stone[1])


@new("_castle", 26, 20)
def _(c):
    c.rect(2, 8, 22, 12, sand[3]).rect(2, 8, 22, 2, sand[4]).rect(1, 2, 7, 18, sand[3]).rect(18, 2, 7, 18, sand[3])
    for x in (1, 5, 18, 22):
        c.rect(x, 0, 3, 3, sand[4])
    c.rect(11, 13, 4, 7, sand[1]).rect(12, 0, 1, 8, wood[3]).rect(13, 0, 5, 4, red[4])


@new("_stool", 20, 34)  # of the lifeguard: only a double jump gets over it
def _(c):
    c.rect(2, 0, 3, 34, wood[4]).rect(15, 0, 3, 34, wood[3]).rect(0, 8, 20, 4, red[3]).rect(0, 8, 20, 1, red[4]).rect(4, 18, 12, 2, wood[4]).rect(4, 26, 12, 2, wood[4]).rect(2, 0, 16, 5, grey[7]).rect(8, 0, 4, 5, red[3])


rows("_gull", """
...........66.....
..........666.....
.........6666.....
...66...66666.....
.6666666666666....
6k66666666666665..
EE666666666666....
...666666655......
""", """
..................
..................
...66.............
.666666666666.....
6k6666666666666...
EE66666666666665..
...6666666655.....
......5555........
......555.........
......55..........
""", tpf=9)


@new("_stump", 18, 14)
def _(c):
    c.rect(3, 3, 12, 11, wood[3]).rect(3, 3, 3, 11, wood[4]).rect(1, 11, 16, 3, wood[2]).rrect(2, 0, 14, 5, wood[6], 1).rect(5, 1, 8, 2, wood[5]).rect(7, 2, 3, 1, wood[3]).rect(13, 6, 5, 2, green[4])


@new("_log", 18, 18, frames=4, tpf=5)
def _(c, i):
    c.disc(9, 9, 8, wood[3]).disc(9, 9, 6, wood[6]).ring(9, 9, 4, wood[4]).disc(9, 9, 1, wood[4])
    x, y = ((9, 2), (15, 9), (9, 15), (2, 9))[i]
    c.rect(x - 1, y - 1, 3, 3, green[4])


@new("_thorn", 24, 16)
def _(c):
    c.rrect(1, 6, 22, 10, green[2], 2).rect(3, 4, 8, 5, green[3]).rect(13, 5, 7, 4, green[3])
    for x, y in ((4, 1), (10, 2), (16, 1), (21, 4), (0, 8)):
        c.rect(x, y, 2, 4, green[4])
    for x, y in ((6, 9), (13, 11), (18, 8)):
        c.rect(x, y, 3, 3, red[4])


@new("_nest", 22, 120, at=(11, 120))  # hangs from above: head down
def _(c):
    c.rect(9, 0, 3, 100, green[3]).rect(12, 20, 5, 3, green[4]).rect(4, 48, 5, 3, green[4]).rect(12, 76, 5, 3, green[4])
    c.rrect(2, 98, 18, 20, gold[3], 3).rect(3, 103, 16, 2, gold[2]).rect(3, 109, 16, 2, gold[2]).rect(8, 113, 6, 5, wood[1]).rect(5, 97, 12, 3, gold[4])


@new("_cap", 16, 34)
def _(c):
    c.rrect(2, 0, 12, 28, blue[3], 1).rect(2, 0, 12, 4, grey[6]).rect(10, 5, 3, 22, blue[5]).rect(4, 28, 2, 6, grey[5]).rect(10, 28, 2, 6, grey[5]).rect(11, 12, 1, 5, grey[7])


@new("_fuse", 22, 14)
def _(c):
    c.rect(0, 9, 22, 5, ink[2]).rect(1, 2, 5, 8, grey[5]).rect(16, 2, 5, 8, grey[5]).rect(6, 3, 10, 6, glass[2]).rect(6, 5, 10, 1, red[4])


@new("_post", 10, 70)  # one side of a gate of light
def _(c):
    c.rect(2, 0, 6, 70, ink[3]).rect(0, 64, 10, 6, ink[2]).rect(0, 0, 10, 5, ink[2])
    for y in range(8, 62, 9):
        c.rect(4, y, 2, 4, red[4])


@new("_crystal", 16, 24)
def _(c):
    c.poly([(3, 24), (1, 14), (5, 6), (8, 14), (8, 24)], purple[4]).poly([(7, 24), (7, 8), (10, 0), (14, 9), (13, 24)], pink[4]).rect(10, 5, 2, 15, pink[5]).rect(4, 11, 1, 9, purple[5])


@new("_satellite", 34, 16, at=(17, 16), light=[[0, -14, 14, 0, 160]])
def _(c):
    c.rect(0, 5, 11, 8, blue[3]).rect(23, 5, 11, 8, blue[3])
    for x in (3, 7, 26, 30):
        c.rect(x, 5, 1, 8, blue[5])
    c.rect(0, 9, 34, 1, blue[5]).rrect(11, 3, 12, 12, grey[6], 1).rect(13, 5, 5, 5, gold[3]).rect(16, 0, 2, 3, grey[5]).rect(16, 0, 2, 1, red[4])


@new("_trunk", 22, 36)
def _(c):
    c.rect(5, 4, 12, 32, wood[2]).rect(5, 4, 3, 32, wood[3]).rect(3, 31, 16, 5, wood[2]).rect(4, 0, 4, 8, wood[2]).rect(13, 2, 4, 6, wood[2]).rect(9, 5, 3, 3, wood[1])
    c.rect(9, 15, 5, 8, wood[1]).rect(17, 11, 5, 3, wood[2]).rect(20, 8, 2, 5, wood[2]).rect(1, 9, 5, 4, green[4]).rect(0, 10, 3, 2, green[5]).rect(15, 26, 5, 3, gold[4]).rect(16, 25, 3, 1, gold[4])


@new("_coil", 26, 15)
def _(c):
    c.rect(0, 11, 26, 4, ink[2]).rect(3, 9, 2, 4, grey[5]).rect(21, 9, 2, 4, grey[5])
    for x in range(4, 22, 3):
        c.rect(x, 1, 2, 11, orange[3]).rect(x, 1, 2, 2, gold[4]).rect(x + 2, 2, 1, 9, orange[1])


@new("_spire", 22, 38, light=[[0, -14, 40, 7, 120]])
def _(c):
    c.poly([(3, 38), (1, 26), (5, 16), (9, 26), (9, 38)], purple[3]).poly([(12, 38), (13, 24), (18, 14), (21, 25), (20, 38)], purple[3])
    c.poly([(6, 38), (6, 12), (11, 0), (16, 13), (15, 38)], purple[4]).rect(10, 6, 2, 28, purple[5]).rect(16, 22, 1, 12, purple[4])


@new("_dish", 26, 17)
def _(c):
    c.rect(11, 8, 4, 9, grey[4]).rect(6, 14, 14, 3, grey[3]).poly([(1, 2), (22, 0), (19, 7), (12, 10), (5, 8)], grey[6]).poly([(4, 3), (20, 1), (17, 5), (7, 6)], grey[4]).rect(12, 0, 2, 5, red[4])


# ---- between two landscapes he runs through something
def passage(k, body, dark, light, hole, trim):
    @new(f"{k}_gate", 64, 190, at=(32, 146))
    def _(c):
        r = random.Random(k)
        lx, rx = 4, 60
        for y in range(0, 190, 5):
            c.rect(lx, y, rx - lx, 5, body)
            lx, rx = clamp(lx + r.choice((-1, 0, 0, 1)), 2, 8), clamp(rx + r.choice((-1, 0, 0, 1)), 56, 62)
        for _ in range(26):
            x, y, w, h = r.randrange(8, 44), r.randrange(0, 184), r.randrange(6, 14), r.randrange(3, 6)
            c.rect(x, y, w, h, r.choice((dark, dark, light)))
        c.rect(0, 102, 64, 44, hole).rect(0, 98, 64, 4, trim).rect(0, 97, 64, 1, light)
    return _


passage(0, sand[2], sand[1], sand[3], earth[1], wood[4])
passage(1, wood[2], wood[1], wood[3], wood[0], green[4])
passage(2, ink[2], ink[1], indigo[1], ink[0], sea[4])
passage(3, indigo[1], indigo[0], indigo[2], ink[0], gold[3])


@new("_meteor", 18, 16, frames=2, tpf=5, light=[[0, -7, 34, 1, 170]])
def _(c, i):
    c.disc(7, 9, 6, stone[2]).disc(6, 8, 4, stone[3]).rect(8, 10, 3, 2, stone[1])
    for k, (x, y) in enumerate(((11, 3), (14, 1), (13, 6), (16, 4))):
        c.rect(x, y - (i + k) % 2, 3, 3, (glow[2], glow[1], glow[1], glow[0])[k])


for k, (a, b, d) in enumerate(((red[4], red[2], ink[1]), (green[5], green[3], ink[1]), (sea[5], sea[3], ink[1]), (purple[5], purple[3], gold[4]))):
    @new(f"{k}_bug", 18, 12, frames=2, tpf=7)
    def _(c, i, a=a, b=b, d=d):
        for x in (3, 8, 13):
            c.rect(x + (i + x) % 2, 9, 2, 3, ink[1])
        c.rrect(3, 1, 13, 9, b, 2).rect(4, 1, 10, 6, a).rect(9, 1, 1, 8, b).rect(0, 4, 4, 5, ink[2]).rect(1, 5, 1, 2, grey[7]).rect(0, 1 - i % 2 + 1, 2, 2, ink[2])
        c.rect(6, 3, 2, 2, d).rect(11, 4, 2, 2, d)

for k, (a, b, d) in enumerate(((wood[5], wood[4], wood[2]), (green[5], green[4], earth[2]), (grey[5], grey[4], gold[3]), (gold[5], gold[4], purple[3]))):
    @new(f"{k}_plat", 48, 9, at=(0, 0))
    def _(c, a=a, b=b, d=d):
        c.rect(0, 0, 48, 3, a).rect(1, 3, 46, 3, b).rect(4, 6, 6, 3, d).rect(38, 6, 6, 3, d).rect(20, 6, 8, 2, d)

# ---- what helps
FONT = {"C": ("GGG", "G..", "G..", "G..", "GGG"), "L": ("G..", "G..", "G..", "G..", "GGG"), "A": ("GGG", "G.G", "GGG", "G.G", "G.G"), "W": ("G.G", "G.G", "GGG", "GGG", "G.G"), "D": ("GG.", "G.G", "G.G", "G.G", "GG.")}
for ch, g in FONT.items():
    @new("_l_" + ch, 16, 16, at=(8, 8), light=[[0, 0, 26, 2, 90]])
    def _(c, g=g):
        c.rrect(0, 0, 16, 16, gold[2], 2).rrect(1, 1, 14, 13, gold[4], 2).rect(2, 2, 12, 2, gold[5])
        for y, r in enumerate(g):
            for x, q in enumerate(r):
                if q == "G":
                    c.rect(4 + x * 3 - (x > 1), 3 + y * 2, 3, 2, crab[2])


def item(name, pic):
    @new("_i_" + name, 20, 20, at=(10, 10), light=[[0, 0, 26, 5, 80]])
    def _(c):
        c.disc(9.5, 9.5, 9, sea[5]).disc(9.5, 9.5, 8, sea[3]).rect(4, 4, 4, 2, sea[6])
        p = grid(pic.strip("\n").split("\n"), name)
        c.put(p, 10 - p.w // 2, 10 - p.h // 2)


item("coffee", """
.6.6....
..6.6...
66666666
6bbbb6.6
6bbbb666
666666..
.6666...
""")
item("bubble", """
..aaaa..
.a....a.
a.66...a
a.6....a
a......a
.a....a.
..aaaa..
""")
item("magnet", """
RRR..RRR
RRR..RRR
RRR..RRR
RRRRRRRR
.RRRRRR.
666..666
666..666
""")
item("spring", """
.RRRRRR.
.RRRRRRR
..5555..
.5....5.
..5555..
.5....5.
..5555..
""")
item("shrink", """
....6...
...666..
....6...
CC.CC.CC
.CCCCCC.
.CkCCkC.
.C.CC.C.
""")


@new("_star", 16, 16, at=(8, 8), light=[[0, 0, 30, 2, 110]])
def _(c):
    c.poly([(8, 0), (10, 5), (16, 6), (11, 9), (13, 15), (8, 12), (3, 15), (5, 9), (0, 6), (6, 5)], gold[4])


# ---- the giant gull
@new("_giant", 92, 60, frames=2, tpf=14, at=(46, 40))
def _(c, i):
    a, b, d = grey[7], grey[6], grey[5]
    if i == 0:
        c.poly([(40, 26), (54, 0), (66, 2), (72, 26)], b).poly([(56, 0), (66, 2), (70, 14), (62, 10)], d)
    c.poly([(16, 22), (30, 16), (62, 20), (84, 30), (92, 28), (86, 38), (64, 44), (34, 42), (18, 34)], a).poly([(34, 42), (64, 44), (80, 38), (60, 36), (40, 36)], b)
    c.disc(18, 22, 13, a, ry=12)
    c.rect(10, 16, 8, 8, grey[7]).rect(11, 17, 5, 6, ink[1]).rect(9, 13, 10, 3, d)
    c.poly([(6, 22), (0, 25), (0, 30), (8, 31), (12, 27)], orange[3]).rect(0, 29, 8, 2, orange[2])
    if i == 1:
        c.poly([(36, 32), (50, 58), (64, 56), (70, 32)], b).poly([(48, 54), (50, 58), (64, 56), (66, 46)], d)
    c.rect(44, 43, 3, 7, orange[3]).rect(54, 43, 3, 7, orange[3]).rect(41, 49, 8, 2, orange[3]).rect(51, 49, 8, 2, orange[3])


SHEET = S
