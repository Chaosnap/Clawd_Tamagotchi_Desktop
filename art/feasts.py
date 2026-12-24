"""What is put up on feast days (sheet "feasts", names y_...): garlands, a gate, a drum, boxes, a great pumpkin.
Anchor: middle of the lower edge; garlands hang from (16, 0) and join after 33 pixels."""
from px import *
from pix import grid

S = Sheet("feasts")


def new(name, w, h, frames=1, tpf=8, below=3, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h, 0, (w // 2, h - below))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("y_" + name, fs, tpf=tpf, **meta)
        return f
    return do


def rows(name, *text, **kw):
    S.add("y_" + name, [grid(t.strip("\n").split("\n"), name) for t in text], **kw)


# ---- garlands: a cord with little pictures on it
def garland(name, *pics):
    c = Canvas(33, 16)
    cord = lambda x: round(4 * (1 - ((x - 16) / 16) ** 2))
    for x in range(33):
        c.set(x, cord(x), wood[2])
    for i, p in enumerate(pics):
        g = grid(p.strip("\n").split("\n"), name)
        x = 1 + i * 32 // len(pics) + (32 // len(pics) - g.w) // 2
        c.paste(g, x, cord(x + g.w // 2) + 1)
    S.add("y_bunting_" + name, c, at=(16, 0))


HEART = """
R.R
RRR
RRR
.R."""
garland("heart", HEART, HEART.replace("R", "j"), HEART.replace("R", "h"), HEART.replace("R", "I"))
BAT = """
k.k.k
kkkkk
.k.k."""
JACK = """
..P..
EEEEE
EUEUE
EEEEE"""
garland("bat", BAT, JACK, BAT, JACK)
LEAF = """
.R.
RRR
RRR
.w."""
garland("leaf", LEAF, LEAF.replace("R", "E"), LEAF.replace("R", "G"), LEAF.replace("R", "U"))
FLAKE = """
6.6.6
.6a6.
6a6a6
.6a6.
6.6.6"""
garland("flake", FLAKE, FLAKE.replace("6", "a").replace("a6a", "aAa"), FLAKE)
FISH = """
.AAA.A
AkAAAA
.AAA.A"""
garland("fish", FISH, FISH.replace("A", "E"), FISH.replace("A", "z"))
TAG = """
.YYYY
YRYRY
YYRYY
YRYRY
.YYYY"""
garland("tag", TAG, TAG.replace("Y", "6"), TAG, TAG.replace("Y", "6"))
BIT1 = """
####
#*##
#**#
#*##
####"""
BIT0 = """
####
#**#
#~~#
#**#
####"""
garland("bits", BIT1, BIT0, BIT1, BIT1, BIT0)
garland("star", FLAKE.replace("6.6.6", "..Y..").replace(".6a6.", "YYyYY").replace("6a6a6", ".YYY.").replace("YYyYY\n..Y..", "YYyYY\nY...Y"), "\n.y.\nyyy\n.y.", "\n..Y..\nYYYYY\n.YYY.\nY...Y", "\n.6.\n666\n.6.")


# ---- the gate: two red pillars, a painted beam, a roof with turned up corners
@new("gate", 176, 84, foot=[-73, -3, 8, 4])
def _(c):
    for s in (-1, 1):
        x = 66 * s - 4
        c.rect(x, -56, 8, 56, red[3]).rect(x + 6, -56, 2, 56, red[2]).rect(x - 1, -4, 10, 4, stone[3]).rect(x - 1, -4, 10, 1, stone[5]).rect(x, -44, 8, 2, gold[4])
        c.poly([(66 * s - 5 * s, -50), (66 * s - 20 * s, -50), (66 * s - 5 * s, -40)], sea[3])
    c.rect(-74, -58, 149, 8, sea[2]).rect(-74, -58, 149, 1, sea[4]).rect(-74, -51, 149, 1, gold[3])
    for x in range(-66, 74, 11):
        c.rect(x, -56, 5, 3, gold[4]).rect(x + 1, -55, 3, 1, red[3])
    c.rect(-70, -62, 141, 4, red[2])
    for k in range(11):  # rows of tiles, the lowest is the longest and its ends turn up
        w = 84 - k * 3 - (k > 8) * 6
        c.rect(-w, -63 - k, 2 * w + 1, 1, blue[2 if k % 3 else 1])
    for x in range(-80, 84, 5):
        c.rect(x, -72, 1, 9, blue[3])
    c.rect(-54, -76, 109, 3, blue[1]).rect(-54, -76, 109, 1, blue[4])
    for s in (-1, 1):
        c.rect(84 * s - 3, -67, 7, 4, blue[3]).rect(86 * s - 1, -70, 3, 4, blue[3]).rect(54 * s - 2, -80, 5, 5, gold[3]).rect(55 * s - 1, -82, 2, 2, gold[4])
    c.rect(-17, -64, 35, 17, wood[1]).rect(-15, -62, 31, 13, red[3]).rect(-15, -62, 31, 1, gold[4]).rect(-15, -50, 31, 1, gold[4]).rect(-15, -62, 1, 13, gold[4]).rect(15, -62, 1, 13, gold[4])
    c.paste(grid(["..CCCCCC..", "..CkCCkC..", "CCCkCCkCCC", "C.CCCCCC.C", "..CCCCCC..", "..C.CC.C.."], "gate"), -5, -59, only=None)


@new("drum", 26, 26, foot=[-9, -4, 18, 5])
def _(c):
    c.rect(-8, -7, 2, 7, wood[2]).rect(7, -7, 2, 7, wood[2]).rect(-9, -8, 19, 2, wood[3])
    c.rect(-9, -19, 19, 12, red[3]).rect(-10, -16, 21, 6, red[3]).rect(6, -18, 4, 10, red[2])
    c.disc(0, -20, 9, wood[8], 3).disc(0, -19, 9, wood[6], 3).disc(0, -20, 8, wood[8], 2)
    for x in range(-9, 10, 3):
        c.set(x, -15, gold[4]).set(x, -9, gold[4])


@new("snowbody", 22, 22, foot=[-6, -4, 13, 5])
def _(c):
    c.disc(0, -4, 8, grey[7], 5).rect(3, -6, 5, 5, grey[6]).disc(0, -12, 5, grey[7], 5).rect(3, -14, 2, 5, grey[6])


@new("cauldron", 30, 26, frames=2, tpf=20, foot=[-10, -4, 20, 5], light=[[0, 0, 26, 1, 120]])
def _(c, i):
    c.rect(-8, -3, 16, 3, wood[2]).rect(-5 + i, -4, 3, 3, G_ORANGE).rect(1 - i, -5, 4, 4, G_YELLOW).rect(6, -4, 2, 3, G_ORANGE)
    c.disc(0, -11, 11, ink[2], 8).rect(-11, -18, 23, 5, 0).rect(-12, -15, 25, 3, ink[3]).rect(-10, -14, 21, 2, orange[3])
    for k, (x, y) in enumerate(((-6, -16), (1, -17), (6, -16))):
        if (k + i) % 2:
            c.rect(x, y, 3, 2, orange[4])
    c.rect(-4, -10, 3, 3, ink[3]).rect(-9, -10, 2, 4, ink[3])


@new("bonfire", 52, 60, frames=4, tpf=7, foot=[-15, -6, 30, 7], light=[[0, -8, 92, 1, 240]])
def _(c, i):
    for k in range(5):
        c.line(-16 + k * 3, -2 - (k & 1) * 2, 8 + k * 3, -7 + (k & 1) * 4, wood[2 + k % 2], 3)
    for x0, h, w0 in ((-7, 24, 7), (7, 26, 7), (0, 40, 9)):  # three tongues
        h += (0, 4, 1, 5)[(i + x0) % 4]
        for y in range(h):
            w = int((1 - y / h) ** .8 * w0 + 1)
            d = round(math.sin(y / 4 + i * 1.57 + x0) * y / 12)
            c.rect(x0 - w + d, -5 - y, w * 2, 1, G_RED if y > h * .72 else G_ORANGE)
            if y < h * .62:
                c.rect(x0 - w // 2 + d, -5 - y, w, 1, G_YELLOW)
            if y < h * .25 and x0 == 0:
                c.rect(d - 2, -5 - y, 4, 1, G_WHITE)
    for k in range(4):
        c.rect((k * 7 + i * 5) % 24 - 12, -36 - (k * 5 + i * 4) % 16, 1 + k % 2, 1 + k % 2, G_ORANGE)


@new("bigpumpkin", 60, 46, foot=[-22, -8, 45, 9])
def _(c):
    c.disc(0, -17, 25, orange[2], 17)
    for k, (x, w) in enumerate(((-17, 8), (17, 8), (-9, 8), (9, 8), (0, 7))):
        c.disc(x, -17, w, orange[3 if k < 4 else 4], 16)
        c.rect(x - w, -30, 1, 26, orange[2]) if k > 1 else None
    c.rect(-2, -40, 5, 8, green[2]).rect(3, -41, 5, 3, green[2]).rect(-2, -40, 2, 8, green[3])
    c.disc(-11, -33, 6, green[3], 2).rect(-15, -34, 5, 1, green[4])


@new("carton", 26, 20, foot=[-10, -6, 20, 7])
def _(c):
    c.rect(-10, -12, 20, 12, wood[5]).rect(-10, -12, 20, 2, wood[6]).rect(-1, -12, 3, 12, wood[6]).rect(7, -12, 3, 12, wood[4]).rect(-8, -5, 5, 1, wood[3]).rect(-8, -3, 3, 1, wood[3])


@new("carton_open", 34, 24, foot=[-10, -6, 20, 7])
def _(c):
    c.rect(-10, -12, 20, 12, wood[5]).rect(-9, -12, 18, 2, wood[1]).rect(7, -10, 3, 10, wood[4]).rect(-8, -5, 5, 1, wood[3]).rect(-8, -3, 3, 1, wood[3])
    c.poly([(-10, -12), (-15, -17), (-9, -17), (-5, -12)], wood[6]).poly([(9, -12), (14, -17), (8, -17), (4, -12)], wood[6])


@new("giftbox", 26, 28, foot=[-9, -6, 18, 7])
def _(c):
    c.rect(-9, -13, 18, 13, red[3]).rect(-10, -17, 20, 5, red[4]).rect(6, -12, 3, 12, red[2]).rect(-2, -17, 4, 17, gold[4]).rect(-6, -21, 5, 4, gold[4]).rect(1, -21, 5, 4, gold[4]).rect(-4, -20, 2, 2, gold[2]).rect(2, -20, 2, 2, gold[2]).rect(-1, -19, 2, 2, gold[5])


@new("cushion", 30, 20, foot=[-12, -5, 25, 6])
def _(c):
    c.rect(-11, -8, 23, 8, wood[4]).rect(-11, -8, 23, 1, wood[6]).rect(-11, -1, 23, 1, wood[2]).rect(-3, -6, 7, 4, wood[6])
    c.disc(0, -11, 13, red[3], 3).rect(-12, -10, 25, 1, red[2]).rect(-14, -12, 2, 3, gold[4]).rect(13, -12, 2, 3, gold[4])


@new("ledboard", 56, 60, foot=[-22, -3, 45, 4], light=[[0, -36, 40, 5, 130]])
def _(c):
    c.rect(-20, -18, 3, 18, ink[3]).rect(18, -18, 3, 18, ink[3]).rect(-26, -52, 53, 34, ink[2]).rect(-24, -50, 49, 30, ink[0]).rect(-26, -52, 53, 1, ink[4])


@new("signboard", 40, 40, foot=[-2, -3, 4, 4])
def _(c):
    c.rect(-1, -16, 3, 16, wood[2]).rect(-14, -33, 29, 19, wood[2]).rect(-13, -32, 27, 17, wood[7]).rect(-13, -32, 27, 1, wood[8])


rows("magpie", """
.....kkk...
kk..kk6kk..
kkkkk666kko
.kkk6666...
..k........
.k.........""", """
...........
......kkk..
kkkkkkk6kko
.kkkk6666..
...kk666...
...kk......""", tpf=7, at=(5, 3))


@new("hoop", 24, 34, foot=[-2, -2, 4, 3])
def _(c):
    c.ring(0, -20, 10, G_CYAN, 2, 12)


@new("letterheart", 24, 22)
def _(c):
    c.rect(-9, -13, 18, 13, wood[8]).line(-9, -13, 0, -6, wood[5]).line(8, -13, -1, -6, wood[5]).rect(-9, -1, 18, 1, wood[6]).rect(-2, -8, 2, 2, red[3]).rect(1, -8, 2, 2, red[3]).rect(-2, -7, 5, 2, red[3]).rect(-1, -5, 3, 1, red[3]).set(0, -4, red[3])


@new("fairtree", 50, 78, foot=[-7, -4, 14, 5])
def _(c):
    c.rect(-7, -7, 15, 7, red[2]).rect(-7, -7, 15, 2, red[4]).rect(-3, -12, 6, 6, wood[2])
    top, h = -71, 0
    for k, (y, n, w) in enumerate(((-10, 24, 22), (-27, 22, 17), (-43, 18, 12), (-56, 15, 7))):  # four tiers, the lowest first
        for j in range(n):
            q = w - j * w // n
            c.rect(-q, y - j, q * 2 + 1, 1, pine[2] if j % 5 else pine[1])
        for x in range(-w, w + 1, 4):  # the tips of the branches carry some light green
            c.rect(x, y, 3, 2, pine[3]).set(x + 1, y + 2, pine[2])
        c.rect(-w + 3, y - 3, w, 1, pine[3]).rect(-w + 7, y - 9, w * 2 // 3, 1, pine[3])


rows("shard", """
.a.
aAa
.a.""")
