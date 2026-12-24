"""The night stall (sheet "stall", names l_...): the square at night as one sees it from behind the counter, the counter itself, what one
cooks in, and those guests who are drawn for this only. Flat and coarse, no outlines."""
from px import *
from pix import grid

S = Sheet("stall")


def new(name, w, h, frames=1, tpf=8, at=None, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h)
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("l_" + name, fs, at=at or (w // 2, h), tpf=tpf, **meta)
        return f
    return do


# ---- the square, from the counter
@new("far", 320, 44, at=(0, 44))
def _(c):
    for x in range(320):
        h = 16 + (x * 7 % 23 + x * 3 % 11) // 9
        if 40 < x < 130:
            h += 10 - abs(x - 85) // 5
        if 200 < x < 310:
            h += 14 - abs(x - 255) // 4
        c.rect(x // 4 * 4, 44 - h // 2 * 2, 4, h, indigo[1])
    for x in range(0, 320, 13):  # firs
        h = 12 + x * 5 % 9
        for k in range(h // 3):
            c.rect(x + 4 - k, 44 - 16 - h + k * 3, 2 * k + 2, 3, indigo[0])
        c.rect(x, 26, 14, 18, indigo[0])


def window(c, x, y, w, h, on=True, cross=True):
    c.rect(x, y, w, h, G_YELLOW if on else indigo[2])
    if cross:
        c.rect(x + w // 2, y, 1, h, purple[0]).rect(x, y + h // 2, w, 1, purple[0])


@new("town", 320, 72, at=(0, 72), light=[[59, -20, 26, 2, 120], [131, -20, 22, 2, 110], [207, -16, 24, 2, 110], [262, -30, 22, 2, 120], [102, -31, 30, 3, 150], [232, -31, 30, 3, 150]])
def _(c):
    # Pagu's hollow tree
    c.rect(14, 26, 26, 38, purple[1]).rect(10, 56, 34, 8, purple[1]).disc(27, 16, 25, green[0], 15).disc(12, 22, 12, green[0], 9).disc(42, 21, 12, green[0], 9).disc(24, 11, 13, green[1], 6)
    window(c, 18, 34, 6, 6)
    c.rect(27, 42, 9, 22, indigo[0]).rect(28, 43, 7, 21, orange[2]).rect(33, 53, 1, 2, purple[0])
    # the teahouse
    c.rect(48, 32, 42, 32, purple[1]).rect(42, 26, 54, 6, red[1]).rect(46, 20, 46, 6, red[1]).rect(52, 15, 34, 5, red[2]).rect(40, 30, 3, 3, red[2]).rect(95, 30, 3, 3, red[2])
    for x in (51, 60, 72, 81):
        window(c, x, 38, 7, 12)
    c.rect(66, 50, 7, 14, orange[1])
    for x in (47, 90):
        c.rect(x, 33, 1, 3, ink[1]).rect(x - 2, 36, 5, 5, G_RED).rect(x - 1, 35, 3, 7, G_RED)
    # the post office
    c.rect(112, 34, 38, 30, indigo[2]).rect(109, 30, 44, 4, indigo[3]).poly([(110, 30), (131, 16), (152, 30)], indigo[1])
    c.disc(131, 25, 3, grey[4])
    window(c, 116, 40, 8, 8)
    window(c, 138, 40, 8, 8)
    c.rect(127, 46, 9, 18, purple[0]).rect(128, 47, 7, 17, sea[1])
    # the fountain
    c.rect(160, 58, 34, 6, stone[1]).rect(158, 57, 38, 2, stone[2]).rect(174, 44, 6, 14, stone[1]).rect(168, 44, 18, 2, stone[2]).rect(176, 38, 2, 6, water[2])
    for x, y in ((170, 47), (171, 51), (183, 47), (182, 51), (165, 55), (188, 55)):
        c.rect(x, y, 1, 3, water[3])
    # the tailor
    c.rect(192, 38, 32, 26, purple[2]).rect(188, 32, 40, 6, pink[1]).rect(192, 28, 32, 4, pink[1])
    for x in range(188, 228, 8):
        c.rect(x, 38, 4, 3, pink[2])
    window(c, 196, 45, 13, 11, cross=False)
    c.rect(201, 48, 4, 8, purple[1]).rect(213, 46, 8, 18, purple[0])
    # the library, tall and with a dome
    c.rect(244, 18, 38, 46, indigo[2]).disc(263, 18, 16, sea[1], 9).rect(247, 18, 32, 2, sea[2]).rect(262, 4, 2, 6, gold[2]).rect(241, 34, 44, 2, indigo[3])
    for x in (248, 259, 270):
        window(c, x, 23, 6, 9)
    for x in (248, 270):
        window(c, x, 40, 6, 11)
    c.rect(258, 44, 10, 20, purple[0]).rect(259, 45, 8, 19, wood[3])
    # trees at the edge
    c.rect(300, 44, 5, 20, purple[0]).disc(302, 34, 15, green[0], 13).disc(312, 42, 11, green[0], 9).disc(299, 29, 7, green[1], 5)
    # paving, and two lamps
    c.rect(0, 64, 320, 8, purple[2]).rect(0, 64, 320, 1, purple[3])
    for x in range(0, 320, 16):
        c.rect(x + 3, 67, 10, 1, purple[1]).rect(x + 11, 70, 10, 1, purple[1])
    for x in (102, 232):
        c.rect(x, 36, 2, 29, ink[1]).rect(x - 3, 34, 8, 2, ink[1]).rect(x - 2, 28, 6, 6, G_WHITE).rect(x - 1, 26, 4, 2, ink[1]).rect(x - 2, 63, 6, 2, ink[1])


# ---- the stall from the inside
@new("frame", 320, 104, at=(0, 0))
def _(c):
    c.rect(0, 0, 320, 6, wood[2]).rect(0, 5, 320, 1, wood[1]).rect(0, 0, 320, 1, wood[3])
    for i in range(37):  # short curtains, from behind
        x = i * 9 - 4
        c.rect(x, 6, 8, 9 + i * 5 % 3, blue[1 if i % 2 else 2]).rect(x + 2, 9, 4, 4, blue[3] if i % 4 == 1 else blue[1 if i % 2 else 2])
    for x in (0, 312):
        c.rect(x, 0, 8, 104, wood[2]).rect(x + (7 if x == 0 else 0), 0, 1, 104, wood[1]).rect(x + (2 if x == 0 else 5), 8, 1, 90, wood[3])


@new("lantern", 21, 30, at=(10, 0), light=[[0, 15, 96, 1, 230], [0, 15, 24, 2, 160]])
def _(c):
    c.rect(10, 0, 1, 5, ink[1]).rect(6, 5, 9, 2, ink[1]).rect(6, 26, 9, 2, ink[1])
    c.disc(10, 16, 9, G_ORANGE, 9)
    for y in (11, 16, 21):
        c.rect(2, y, 17, 1, orange[2])
    c.rect(7, 13, 7, 5, red[2]).rect(5, 14, 2, 2, red[2]).rect(14, 14, 2, 2, red[2]).rect(8, 14, 1, 2, G_WHITE).rect(12, 14, 1, 2, G_WHITE).rect(8, 18, 1, 2, red[2]).rect(12, 18, 1, 2, red[2])
    c.rect(9, 28, 1, 2, red[3]).rect(11, 28, 1, 2, red[3])


@new("counter", 320, 84, at=(0, 0))
def _(c):
    c.rect(0, 0, 320, 11, wood[5]).rect(0, 0, 320, 1, wood[6]).rect(0, 10, 320, 1, wood[4]).rect(0, 11, 320, 2, wood[2])
    for i in range(26):  # the grain of the plank
        x, y = i * 53 % 316, 2 + i * 7 % 8
        c.rect(x, y, 6 + i * 5 % 13, 1, wood[4])
    c.rect(0, 13, 320, 16, wood[2]).rect(0, 13, 320, 1, wood[1])
    for i in range(20):  # bowls and cups on the board below it
        x = 4 + i * 16
        k = i * 7 % 5
        if k == 0:
            c.rect(x, 20, 9, 5, grey[6]).rect(x + 1, 25, 7, 1, grey[5]).rect(x, 21, 9, 1, blue[3])
        elif k == 1:
            c.rect(x + 1, 18, 5, 8, sea[3]).rect(x + 1, 20, 5, 1, sea[5])
        elif k == 2:
            c.rect(x, 22, 10, 2, red[3]).rect(x + 1, 24, 8, 2, red[2]).rect(x, 19, 10, 2, red[3])
        elif k == 3:
            c.rect(x + 2, 16, 4, 10, green[2]).rect(x + 3, 14, 2, 2, wood[5]).rect(x + 2, 20, 4, 3, wood[7])
        else:
            c.rect(x, 21, 8, 5, wood[6]).rect(x, 21, 8, 1, wood[7])
    c.rect(0, 26, 320, 3, wood[3]).rect(0, 28, 320, 1, wood[1])
    c.rect(0, 29, 320, 9, stone[1]).rect(0, 38, 320, 7, stone[3]).rect(0, 38, 320, 1, stone[4]).rect(0, 45, 320, 2, stone[1])  # the hearth
    for x in range(0, 320, 20):
        c.rect(x + (x // 20 % 2) * 6, 30, 1, 7, stone[0])
    c.rect(0, 47, 320, 37, wood[1])
    for x in range(4, 320, 52):  # doors of the cupboard
        c.rect(x, 50, 48, 26, wood[2]).rect(x + 3, 53, 42, 20, wood[1]).rect(x + 4, 54, 40, 18, wood[2]).rect(x + (40 if x // 52 % 2 == 0 else 5), 61, 2, 4, gold[3])
    c.rect(0, 78, 320, 6, ink[2]).rect(0, 78, 320, 1, ink[3])


@new("stove", 38, 9, at=(19, 9))
def _(c):
    c.rect(0, 4, 38, 5, ink[1]).rect(0, 4, 38, 1, ink[3]).rect(4, 2, 30, 2, ink[2]).rect(9, 0, 4, 2, ink[1]).rect(25, 0, 4, 2, ink[1]).rect(17, 6, 4, 2, red[3])


@new("flame", 26, 6, 4, 5, at=(13, 6))
def _(c, i):
    for k in range(6):
        h = (3, 5, 2, 4, 3, 5)[(k + i) % 6]
        c.rect(1 + k * 4, 6 - h, 3, h, G_ORANGE).rect(2 + k * 4, 6 - h // 2, 1, h // 2, G_YELLOW)


# ---- what one cooks in: the food lies at the height that is given as "top"
def pot(name, top, f):
    c = Canvas(40, 26)
    f(c)
    S.add("l_" + name, [c], at=(19, 26), top=[0, -top, 0, 0])


pot("fry", 7, lambda c: c.rect(5, 18, 28, 3, ink[2]).rect(7, 21, 24, 3, ink[1]).rect(10, 24, 18, 2, ink[1]).rect(4, 17, 30, 1, grey[3]).rect(33, 18, 7, 2, wood[3]))
pot("boil", 15, lambda c: c.rect(6, 10, 26, 14, grey[4]).rect(8, 24, 22, 2, grey[3]).rect(5, 9, 28, 2, grey[5]).rect(6, 13, 26, 1, grey[5]).rect(2, 12, 4, 3, grey[2]).rect(32, 12, 4, 3, grey[2]).rect(28, 11, 4, 13, grey[3]))
pot("steam", 17, lambda c: c.rect(6, 8, 26, 8, wood[6]).rect(6, 12, 26, 1, wood[4]).rect(6, 16, 26, 1, wood[3]).rect(6, 17, 26, 7, wood[5]).rect(6, 20, 26, 1, wood[4]).rect(8, 24, 22, 2, grey[3]).rect(5, 8, 28, 1, wood[7]))
pot("bake", 9, lambda c: c.rrect(3, 4, 32, 22, brick[3], 3).rect(6, 11, 26, 13, ink[0]).rect(6, 11, 26, 1, brick[1]).rect(8, 6, 22, 2, brick[4]).rect(5, 24, 28, 2, brick[1]).rect(8, 22, 22, 2, G_ORANGE))
pot("deep", 13, lambda c: c.rect(5, 12, 28, 10, ink[3]).rect(7, 22, 24, 4, ink[2]).rect(4, 11, 30, 2, grey[4]).rect(6, 13, 26, 2, gold[3]).rect(33, 8, 2, 5, grey[5]).rect(34, 6, 5, 2, grey[5]))
pot("brew", 4, lambda c: c.rrect(3, 9, 19, 14, red[3], 3).rect(8, 6, 9, 3, red[2]).rect(11, 4, 3, 2, ink[2]).rect(21, 12, 5, 3, red[3]).rect(24, 10, 3, 3, red[3]).rect(5, 11, 2, 5, red[5]).rect(5, 23, 15, 3, ink[2]).rect(27, 24, 12, 2, grey[5]))
pot("toss", 11, lambda c: c.rect(5, 14, 28, 5, wood[5]).rect(7, 19, 24, 4, wood[4]).rect(11, 23, 16, 3, wood[4]).rect(4, 13, 30, 2, wood[7]))
pot("blend", 8, lambda c: c.rect(11, 1, 17, 18, glass[1]).rect(12, 2, 15, 17, sea[2]).rect(10, 0, 19, 2, grey[3]).rect(28, 5, 4, 2, glass[1]).rect(30, 5, 2, 9, glass[1]).rect(28, 12, 4, 2, glass[1]).rect(9, 19, 21, 7, ink[3]).rect(17, 21, 5, 3, red[3]))


# ---- small things on the counter
@new("till", 30, 22, at=(15, 22))
def _(c):
    c.rect(1, 6, 28, 16, red[2]).rect(1, 6, 28, 2, red[4]).rect(3, 10, 24, 10, red[1]).rect(5, 12, 20, 6, ink[0])
    c.rect(4, 3, 22, 3, gold[3]).rect(6, 1, 8, 2, gold[4]).rect(15, 2, 7, 1, gold[4]).rect(1, 20, 28, 2, red[1])


@new("censer", 17, 9, at=(8, 9))
def _(c):
    c.rect(1, 2, 15, 5, sea[2]).rect(0, 1, 17, 2, sea[3]).rect(3, 0, 11, 1, wood[6]).rect(3, 7, 3, 2, sea[1]).rect(11, 7, 3, 2, sea[1]).rect(3, 4, 11, 1, sea[4])


@new("cat", 17, 20, 2, 30, at=(8, 20))
def _(c, i):
    c.rect(2, 7, 13, 11, grey[7]).rect(1, 18, 15, 2, red[3]).rect(3, 1, 11, 9, grey[7]).rect(3, 0, 3, 2, grey[7]).rect(11, 0, 3, 2, grey[7]).rect(4, 1, 1, 1, pink[3]).rect(12, 1, 1, 1, pink[3])
    c.rect(5, 4, 2, 1, ink[1]).rect(10, 4, 2, 1, ink[1]).rect(8, 6, 1, 1, pink[3]).rect(3, 10, 11, 1, red[3]).rect(7, 10, 3, 3, gold[4]).rect(5, 13, 7, 4, gold[4]).rect(7, 14, 3, 1, gold[2])
    if i:
        c.rect(14, 2, 3, 7, grey[7]).rect(14, 1, 3, 2, grey[6])
    else:
        c.rect(14, 5, 3, 5, grey[7]).rect(14, 9, 3, 2, grey[6])


@new("sticks", 9, 15, at=(4, 15))
def _(c):
    c.rect(1, 7, 7, 8, wood[3]).rect(1, 7, 7, 1, wood[4]).rect(2, 0, 1, 8, red[3]).rect(4, 1, 1, 7, red[3]).rect(6, 0, 1, 8, red[4]).rect(1, 10, 7, 2, gold[3])


@new("sauce", 7, 13, at=(3, 13))
def _(c):
    c.rect(1, 4, 5, 9, ink[2]).rect(2, 1, 3, 3, ink[2]).rect(2, 0, 3, 1, red[3]).rect(1, 7, 5, 4, wood[7]).rect(2, 8, 3, 1, red[3])


@new("plate", 22, 4, at=(11, 4))
def _(c):
    c.rect(1, 0, 20, 2, grey[7]).rect(4, 2, 14, 2, grey[5])


@new("fame", 9, 11, 2, 1 << 20, at=(4, 0))
def _(c, i):
    c.rect(4, 0, 1, 2, ink[1]).rect(2, 2, 5, 1, ink[1]).rrect(0, 3, 9, 6, G_ORANGE if i else grey[3], 1).rect(0, 5, 9, 1, orange[2] if i else grey[2]).rect(2, 9, 5, 1, ink[1])


# ---- guests who are drawn for this only
@new("critic", 18, 21, 2, 40, at=(9, 21))
def _(c, i):
    # a piece of a puzzle that looks for the place where it fits
    c.rect(2, 7, 13, 12, purple[4]).rect(15, 11, 3, 4, purple[4]).rect(6, 19, 4, 2, purple[4]).rect(2, 11, 2, 4, 0)
    c.rect(4, 0, 9, 5, ink[1]).rect(2, 5, 13, 2, ink[1]).rect(4, 4, 9, 1, red[3])
    c.rect(5, 10, 2, 2 if i == 0 else 1, ink[0]).rect(10, 9, 4, 4, gold[4]).rect(11, 10, 2, 2, grey[7]).rect(11, 11, 1, 1, ink[0]).rect(13, 13, 1, 4, gold[3])
    c.rect(6, 15, 4, 1, ink[1])


@new("esc", 20, 18, 2, 10, at=(10, 18))
def _(c, i):
    c.rrect(1, 0, 18, 14, grey[4], 2).rrect(2, 0, 16, 11, grey[7], 2)
    for x, s in ((4, "555 5.. 55. 5.. 555"), (8, "555 5.. 555 ..5 555"), (12, "555 5.. 5.. 5.. 555")):
        for j, r in enumerate(s.split()):
            for k, q in enumerate(r):
                if q == "5":
                    c.set(x + k, 1 + j, grey[4])
    c.rect(5, 7, 2, 2, ink[1]).rect(12, 7, 2, 2, ink[1])
    a, b = (4, 3) if i else (3, 4)
    c.rect(5, 14, 2, a, ink[2]).rect(12, 14, 2, b, ink[2])


@new("stone", 24, 16, 2, 200, at=(12, 16))
def _(c, i):
    c.disc(12, 11, 11, stone[3], 8).rect(2, 11, 21, 5, stone[3]).disc(9, 7, 6, stone[4], 3).rect(2, 14, 21, 2, stone[2])
    c.rect(4, 2, 7, 3, green[3]).rect(2, 4, 5, 2, green[3]).rect(6, 1, 1, 1, bloom[2]).rect(9, 0, 2, 2, bloom[2])
    c.rect(8, 10, 3, 1, stone[0]).rect(15, 10, 3, 1, stone[0])
    if i:
        c.rect(12, 13, 2, 1, stone[0])
