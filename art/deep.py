"""What lies and lives below the water (sheet "deep", names d_...): wrecks, corals, a chest, the five great fish.
Anchor: middle of the lower edge; for the great fish the middle of the picture. Fish look to the left, the game lets them wag."""
from px import *
from pix import grid

S = Sheet("deep")


def new(name, w, h, frames=1, tpf=10, below=0, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h, 0, (w // 2, h - below))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("d_" + name, fs, tpf=tpf, **meta)
        return f
    return do


def rows(name, *text, **kw):
    S.add("d_" + name, [grid(t.strip("\n").split("\n"), name) for t in text], **kw)


rows("chest", """
..bbbbbbbbbbbb..
.bwwwwwwwwwwwwb.
bwwwwwwwwwwwwwwb
bwwwwwwGGwwwwwwb
GGGGGGGYYGGGGGGG
ubbbbbbYYbbbbbbu
ubwwwwwGGwwwwwbu
ubwwwwwwwwwwwwbu
ubwwwwwwwwwwwwbu
GGGGGGGGGGGGGGGG
uuuuuuuuuuuuuuuu""")
rows("chest_open", """
..bbbbbbbbbbbb..
.bwwwwwwwwwwwwb.
bwwwwwwwwwwwwwwb
buuuuuuuuuuuuuub
.uYyYGYyYYGYyYu.
GGyYyYYpYyYYpYGG
GGGGGGGYYGGGGGGG
ubbbbbbYYbbbbbbu
ubwwwwwGGwwwwwbu
ubwwwwwwwwwwwwbu
GGGGGGGGGGGGGGGG
uuuuuuuuuuuuuuuu""")
rows("bucket", """
...AA...AA..
...AAA.AAA..
....AAAAA...
.....BBB....
2555BBBB5552
.3444444443.
.3444444443.
.3344444433.
.3222222223.
..34444443..
..34444443..
..33333333..""")
rows("stool", """
oooooooooooo
wwwwwwwwwwww
bbbbbbbbbbbb
.bb......bb.
.bb......bb.
.uuuuuuuuuu.
.bb......bb.
.bb......bb.""")
rows("anchor", """
......222......
.....22222.....
.....2...2.....
.....22222.....
......222......
..22222222222..
..22222222222..
......222......
......222......
......222......
2.....222.....2
22....222....22
222...222...222
.222..222..222.
..22222222222..
...222222222...
.....22222.....""")
rows("sign", """
ooooooooooooooo
oppppppppppRRpo
opppBBBpppRRppo
opBBBBBBpRRppBo
opBkBBBBRRpBBpo
opBBBBBRRBBBBpo
oppBBBRRBBppBBo
oppppRRpppppppo
oppRRRppppppppo
ooooooooooooooo
......wwb......
......wwb......
......wwb......
......wwb......
......wwb......""")
rows("lantern", """
......3......
....33333....
..333333333..
.33333333333.
....44444....
....4+++4....
....4+++4....
....44444....
...3333333...
.....443.....
.....443.....
.....443.....
.....443.....
....44333....
...4443333...""", light=[[0, -9, 26, 3, 120]])
rows("pot", """
...UUUU...
...EEEE...
....UU....
U..EEEE..U
UU.EEEE.UU
.UEEEEEEU.
..EEEEEE..
..ppEppE..
..EEEEEE..
..EpEpEp..
...EEEE...
...EEEE...
....UU....
...UUUU...""")
rows("duck", """
...YYYY..
..YYkYYY.
UUUYYYYY.
UU.YYYY..
...YYYYYY
.YYYYYYYY
YYYYYYYY.
.YYYYYY..""")
rows("eggs", """
......ww......
.....w..w.....
....w....w....
...w......w...
..w.pp.cc..w..
.bbppppccccbb.
.bpppppccccpb.
.bwppwwccwwpb.
..bwwwwwwwwb..
...bbbbbbbb...""")
rows("clam", """
....vvvvvvv....
..vvlvvlvvlvv..
.vvlvvvlvvvlvv.
vvlvvvvlvvvvlvv
vJJJJJJJJJJJJJv
.JJJJJppJJJJJJ.
llllllpplllllll
.lgllgllllgllg.
..lllllllllll..""", """
..vvvvvvvvvvv..
.vvlvvvlvvvlvv.
vvlvvvvlvvvvlvv
lllllllllllllll
.lgllgllllgllg.
..lllllllllll..""", tpf=90)
rows("anemone", """
.I..I...I..I.
.j..j.I.j..j.
.jj.j.j.j.jj.
..jjjjjjjjj..
..ggggggggg..
..ggggggggg..
...lllllll...
...lllllll...""", """
I..I...I..I..
j..j..I.j.j..
jj.jj.j.j.jj.
.jjjjjjjjjj..
..ggggggggg..
..ggggggggg..
...lllllll...
...lllllll...""", tpf=26)
rows("star", """
...E...
...E...
EEEEEEE
.EEoEE.
.EEEEE.
.EE.EE.
EE...EE""")
rows("bottle", """
....bb...
....bb...
...DDD...
...eee...
..eeeee..
..eppee..
..epppe..
..eepee..
..DDDDD..""")
rows("lotus", """
......JJJ......
..J..JjjjJ..J..
..JJJjIIIjJJJ..
...JjIIIIIjJ...
SSSSjjIIIjjSSSS
MMMMMMMMMMMMMMM""")
rows("pad", """
..SSSSSSSSS....
MMMMMMMMMMMMMM.""")


def branch(c, x, y, a, n, col, t, seed):
    """a coral that forks"""
    import math
    x1, y1 = x + math.cos(a) * n, y - math.sin(a) * n
    c.line(round(x), round(y), round(x1), round(y1), col, t)
    if n > 4:
        k = hashed(seed, n, round(x)) % 100 / 100
        branch(c, x1, y1, a + .42 + k * .3, n * .74, col, max(1, t - 1), seed + 1)
        branch(c, x1, y1, a - .38 - k * .3, n * .7, col, max(1, t - 1), seed + 7)


@new("coral_red", 30, 26)
def _(c):
    branch(c, 0, -1, 1.57, 9, red[3], 3, 3)
    c.rect(-3, -2, 7, 2, red[2])


@new("coral_gold", 28, 20)
def _(c):  # pipes
    for x, h, k in ((-11, 8, 3), (-6, 14, 4), (-1, 18, 3), (4, 12, 4), (9, 7, 3)):
        c.rect(x, -h, 4, h, gold[k]).rect(x, -h, 4, 1, gold[k + 1]).rect(x + 1, -h, 2, 1, gold[1])


@new("coral_pink", 24, 15)
def _(c):  # a brain
    c.disc(0, -1, 11, pink[2], 12).rect(-12, 0, 24, 4, 0)
    for y in range(-12, -1, 3):
        for x in range(-9, 10):
            if c.get(x, y) and hashed(x // 3, y, 4) % 3:
                c.set(x, y + (hashed(x // 2, y, 5) % 2), pink[1])


@new("coral_violet", 28, 22)
def _(c):  # a fan
    for i in range(-4, 5):
        c.line(0, -1, i * 3, -20 + abs(i) * 2, purple[4], 2)
    for y in (-8, -13, -17):
        for x in range(-11, 12, 2):
            if c.get(x, y) == 0 and abs(x) < (-y) * .72:
                c.set(x, y, purple[3])
    c.rect(-2, -3, 4, 3, purple[3])


@new("rowboat", 48, 24)
def _(c):
    c.poly([(-23, -15), (20, -11), (14, -1), (-15, 0)], wood[2])
    c.poly([(-23, -15), (20, -11), (18, -8), (-21, -11)], wood[3])
    for x in range(-14, 16, 7):
        c.line(x, -13 + x // 20, x + 1, -1, wood[1], 1)
    c.poly([(-5, -9), (3, -9), (6, -5), (0, -2), (-6, -4)], ink[1])  # the hole
    c.line(6, -12, 16, -22, wood[3], 2).rect(15, -24, 4, 4, wood[3])  # an oar
    c.rect(-18, -16, 5, 2, green[3]).rect(8, -12, 6, 2, green[3]).rect(9, -10, 2, 3, green[2]).rect(-17, -14, 2, 4, green[2])


@new("wreck", 128, 84)
def _(c):
    # the hull lies on its side, its ribs show
    c.poly([(-62, -34), (-44, -44), (30, -38), (58, -26), (52, -4), (30, 0), (-46, 0), (-58, -10)], wood[2])
    c.poly([(-62, -34), (-44, -44), (30, -38), (58, -26), (57, -22), (29, -33), (-44, -38), (-61, -30)], wood[3])
    for y in (-28, -19, -10):
        c.line(-58, y - 3, 54, y + 3, wood[1], 1)
    for x, w in ((-30, 22), (12, 26)):
        c.poly([(x, -30), (x + w, -28), (x + w + 4, -14), (x + w - 5, -7), (x + 2, -8), (x - 4, -18)], ink[1])
        for i in range(3):
            c.rect(x + 4 + i * 7, -30, 2, 23, wood[2])
    c.rect(-52, -26, 7, 7, ink[1]).rect(-52, -26, 7, 1, gold[2]).rect(-52, -20, 7, 1, gold[2]).rect(-53, -26, 1, 7, gold[2]).rect(-45, -26, 1, 7, gold[2])
    # masts
    c.line(-8, -38, -22, -82, wood[3], 4).line(-34, -66, 4, -76, wood[2], 3)
    c.poly([(-30, -64), (-4, -71), (2, -50), (-12, -54), (-20, -44)], wood[7])
    c.poly([(-20, -66), (-12, -68), (-12, -56), (-18, -52)], wood[6])
    c.line(26, -36, 34, -58, wood[3], 3)
    # what grows on it
    for x, y, n in ((-56, -34, 8), (-24, -40, 12), (2, -38, 6), (38, -34, 9), (50, -26, 5)):
        c.rect(x, y - 2, n, 3, green[3])
        for i in range(0, n, 3):
            c.rect(x + i, y, 2, 3 + hashed(x, i) % 5, green[2])
    c.rect(-40, -8, 5, 5, pink[2]).rect(44, -10, 4, 4, orange[3])


@new("bike", 32, 21)
def _(c):
    for x in (-9, 9):
        c.ring(x, -7, 6, grey[2], 1).line(x - 5, -7, x + 5, -7, grey[2]).line(x, -12, x, -2, grey[2])
    c.line(-9, -7, -3, -14, sea[3], 2).line(-3, -14, 7, -14, sea[3], 2).line(-3, -14, 1, -7, sea[3], 2).line(1, -7, 7, -14, sea[3], 2).line(1, -7, -9, -7, sea[3], 1).line(7, -15, 9, -7, sea[2], 2)
    c.rect(-6, -17, 6, 2, wood[2]).rect(5, -18, 5, 2, ink[2]).rect(-10, -13, 5, 2, green[3]).rect(-9, -11, 2, 4, green[2]).rect(3, -15, 3, 2, green[3])


@new("dome", 58, 36, frames=4, tpf=16, light=[[0, -14, 46, 5, 130]])
def _(c, f):
    # a small data centre under glass
    c.disc(0, -4, 26, blue[2], 28).rect(-30, 0, 60, 40, 0).rect(-29, -4, 58, 4, stone[2]).rect(-29, -4, 58, 1, stone[3])
    for i, x in enumerate((-19, -7, 5, 14)):
        h = 18 - abs(i - 1) * 2
        c.rect(x, -4 - h, 9 if i < 3 else 6, h, ink[2])
        for j in range(3, h - 1, 3):
            c.rect(x + 1, -4 - h + j - 1, 7 if i < 3 else 4, 2, ink[0])
            c.set(x + 2 + (f + i + j) % 4, -4 - h + j - 1, (G_CYAN, G_GREEN, G_YELLOW, G_PINK)[(i + j + f) % 4])
    c.ring(0, -4, 27, sea[4], 1, 29)
    for y in range(-3, 40):
        for x in range(-30, 31):
            if y > -4 and c.get(x, y) == sea[4]:
                c.set(x, y, 0)
    c.line(-17, -23, -12, -27, sea[6], 2)


@new("crane", 40, 58)
def _(c):  # an old crane hook with a chain that hangs from nowhere: a pillar of the pier
    c.rect(-4, -58, 8, 58, wood[2]).rect(-4, -58, 3, 58, wood[3])
    for y in range(-52, 0, 13):
        c.rect(-5, y, 10, 2, ink[2])
    c.rect(-6, -30, 3, 4, green[3]).rect(3, -18, 3, 5, green[3])


# ---- the five great fish

def great(name, w=46, h=26):
    def do(f):
        c = Canvas(w, h, 0, (w // 2, h // 2))
        f(c)
        S.add("d_" + name, [c])
        return f
    return do


@great("legend_moss", 50, 30)
def _(c):  # the lake elder: a hill that swims
    c.poly([(13, -5), (24, -11), (22, 0), (24, 9), (13, 4)], green[2])
    c.disc(-3, 1, 20, green[3], 10)
    c.poly([(-22, 2), (14, 5), (6, 11), (-12, 11)], sand[2])
    c.rect(-23, 0, 4, 5, green[3])
    c.poly([(-6, 6), (4, 7), (0, 13), (-6, 12)], green[2])
    c.rect(-22, 4, 7, 1, green[1])                                            # the mouth
    c.rect(-16, -3, 5, 4, wood[8]).rect(-15, -1, 3, 2, ink[1]).rect(-17, -4, 7, 2, green[2])  # a tired eye
    for x, n in ((-14, 5), (-8, 8), (0, 9), (8, 5)):                          # moss
        c.rect(x, -11 + abs(x + 2) // 5, n, 3, green[4])
        c.rect(x + 1, -8 + abs(x + 2) // 5, 2, 3, green[4])
    c.rect(-3, -14, 1, 4, wood[2]).rect(-6, -15, 6, 3, leaf[4]).rect(-4, -15, 3, 1, leaf[5])  # a little tree
    c.rect(4, -13, 1, 3, green[2]).rect(3, -14, 3, 1, pink[3])
    c.line(-20, 6, -25, 10, wood[3]).line(-18, 7, -20, 13, wood[3])
    for x, y in ((-6, 1), (0, -1), (6, 2), (2, 4), (10, -1)):
        c.rect(x, y, 3, 2, green[2])


@great("legend_king", 52, 30)
def _(c):  # the river king
    c.poly([(12, -2), (25, -13), (21, 0), (25, 12), (12, 4)], orange[2])
    c.poly([(15, 0), (22, -6), (19, 1), (22, 7)], orange[3])
    c.disc(-3, 1, 18, gold[3], 9)
    c.poly([(-20, 3), (13, 4), (4, 10), (-12, 10)], gold[5])
    c.poly([(-6, -7), (10, -11), (12, -4), (2, -5)], orange[2])
    c.poly([(-6, 8), (3, 8), (4, 14), (-3, 13)], orange[2])
    for y in range(-5, 5, 3):
        for x in range(-7, 11, 4):
            if c.get(x + y % 2, y) == gold[3]:
                c.rect(x + y % 2, y, 2, 2, gold[2])
    c.rect(-16, -3, 4, 4, wood[8]).rect(-15, -2, 2, 3, ink[1])
    c.rect(-20, 4, 5, 1, gold[1])
    c.rect(-17, -11, 11, 3, gold[4])                                          # the crown
    for x in (-17, -12, -7):
        c.rect(x, -14, 2, 4, gold[4])
    c.rect(-13, -10, 2, 2, red[3]).rect(-9, -10, 2, 2, sea[4])
    c.line(-19, 6, -24, 12, wood[8]).line(-17, 7, -19, 14, wood[8])


@great("legend_fire", 48, 30)
def _(c):  # the ember
    c.poly([(11, -2), (23, -12), (18, -3), (24, 0), (18, 3), (22, 12), (11, 4)], G_ORANGE)
    c.poly([(13, 0), (19, -5), (16, 1), (19, 6)], G_YELLOW)
    for x, h in ((-10, 6), (-5, 9), (1, 8), (7, 5)):                          # flames on its back
        c.poly([(x - 3, -6), (x + 1, -6 - h), (x + 3, -6)], G_ORANGE)
        c.rect(x, -7 - h // 3, 1, h // 3, G_YELLOW)
    c.disc(-2, 1, 17, ink[2], 8)
    c.poly([(-6, 7), (3, 7), (2, 13), (-4, 11)], G_ORANGE)
    for a, b in (((-12, -4), (-7, 1)), ((-7, 1), (-9, 6)), ((-7, 1), (0, -1)), ((0, -1), (3, -5)), ((0, -1), (4, 4)), ((4, 4), (10, 2)), ((4, 4), (2, 7))):
        c.line(*a, *b, G_ORANGE, 1)
    c.rect(-7, 0, 2, 2, G_YELLOW).rect(0, -2, 2, 2, G_YELLOW).rect(4, 3, 2, 2, G_YELLOW)
    c.rect(-16, -2, 4, 3, G_YELLOW).rect(-15, -2, 2, 2, ink[0]).rect(-19, 3, 6, 1, G_RED)


@great("legend_ice", 58, 28)
def _(c):  # the glacier
    c.poly([(16, -2), (28, -10), (24, 0), (28, 10), (16, 4)], blue[5])
    for x, h in ((-14, 6), (-8, 9), (-1, 11), (6, 8), (12, 5)):
        c.poly([(x - 3, -5), (x, -5 - h), (x + 3, -5)], sea[6]).poly([(x, -5), (x, -5 - h), (x + 3, -5)], blue[6])
    c.poly([(-28, 2), (-18, -6), (14, -6), (20, 1), (12, 8), (-14, 9)], blue[6])
    c.poly([(-28, 2), (18, 3), (12, 8), (-14, 9)], sea[7])
    c.poly([(-4, 8), (5, 8), (2, 13), (-5, 12)], blue[5])
    for x, y, n in ((-8, -4, 6), (2, -2, 8), (10, -4, 4), (-2, 5, 6)):
        c.rect(x, y, n, 1, blue[5])
    c.rect(-19, -2, 4, 3, grey[7]).rect(-18, -2, 2, 3, blue[1]).rect(-26, 4, 7, 1, blue[4])
    c.rect(5, -5, 2, 2, grey[7]).rect(-11, 1, 2, 2, grey[7])


@great("legend_void", 50, 26)
def _(c):  # the unindexed: parts of it cannot be found
    c.poly([(12, -3), (23, -10), (20, 0), (23, 9), (12, 4)], purple[1])
    c.disc(-2, 0, 18, purple[0], 9)
    for x, y, w, h, k in ((-14, -4, 5, 2, purple[2]), (-2, -6, 7, 2, purple[1]), (4, 2, 6, 2, purple[2]), (-9, 4, 5, 2, purple[1]), (9, -3, 4, 2, purple[3])):
        c.rect(x, y, w, h, k)
    for x, y, w, h in ((-4, -2, 4, 3), (6, -6, 3, 3), (-12, 6, 4, 4), (13, 1, 3, 2)):
        c.rect(x, y, w, h, 0)
    c.rect(-3, -1, 1, 1, G_VIOLET).rect(7, -5, 1, 1, G_PINK).rect(1, 4, 3, 1, G_VIOLET).rect(-8, -7, 4, 1, G_VIOLET).rect(16, -4, 2, 1, G_PINK)
    c.rect(-16, -3, 4, 4, G_BRIGHT).rect(-15, -2, 2, 2, ink[0])
    c.rect(-24, 2, 3, 2, purple[1]).rect(-21, -6, 2, 2, purple[2]).rect(-22, 3, 8, 1, G_VIOLET)


@great("whale", 104, 44)
def _(c):  # only its shadow is ever seen
    k = blue[1]
    c.disc(-14, 2, 36, k, 17)
    c.poly([(10, -10), (34, -8), (44, -16), (51, -18), (47, -6), (50, 4), (40, 0), (30, 6), (8, 14)], k)
    c.poly([(-18, 12), (-4, 14), (2, 21), (-10, 20)], k)
    c.rect(-38, 2, 3, 2, blue[4])
