"""What Clawd wears on his head. (0, 0) is the middle of the top of his head: the head spans x -16..15, his eyes begin at y = 4,
so a hat may come down to y = 3. Sheet "hats", names h_*."""
from px import *

S = Sheet("hats")


def hat(name, draw, frames=1, tpf=8, **meta):
    fs = []
    for i in range(frames):
        c = Canvas(136, 96, 0, (68, 72))
        draw(c, i) if frames > 1 else draw(c)
        fs.append(c)
    S.add("h_" + name, fs, tpf=tpf, **meta)


def new(name, **kw):
    return lambda f: hat(name, f, **kw)


# ---- shapes used by several hats
def dome(c, ramp, lo, hi, rx=13, h=11, y=1, cx=-.5):
    """Half a ball that sits on the head, its lower edge at y."""
    c.ball(cx, y, rx, h, ramp, lo, hi, .5, lambda x, yy: yy < y)
    return c


def brim(c, x, y, w, h, ramp, k):
    c.rrect(x, y, w, h, ramp[k], 1).rect(x + 1, y, w - 2, 1, ramp[k + 1]).rect(x + 1, y + h - 1, w - 2, 1, ramp[k - 1])
    return c


def ears(c, kind, ramp, k, inner=None, x=-15, w=8, h=9):
    """A pair of animal ears."""
    if kind == "point":
        c.poly([(x, 1), (x + 1, -h), (x + w, 1)], ramp[k]).line(x, 0, x + 1, -h, ramp[k + 1]).line(x + 1, -h, x + w, 0, ramp[k - 1])
        if inner:
            c.poly([(x + 2, 0), (x + 2, -h + 4), (x + w - 3, 0)], inner)
    elif kind == "round":
        c.ball(x + w / 2 - .5, -h / 2 + 2, w / 2, h / 2, ramp, k - 1, k + 1)
        if inner:
            c.disc(x + w / 2 - .5, -h / 2 + 3, w / 2 - 2.5, inner)
    elif kind == "long":
        c.rrect(x + 2, -h, 6, h + 1, ramp[k], 2).rect(x + 2, -h + 2, 1, h - 2, ramp[k + 1]).rect(x + 7, -h + 2, 1, h - 2, ramp[k - 1])
        if inner:
            c.rect(x + 4, -h + 3, 2, h - 4, inner)
    elif kind == "drop":
        c.rrect(x - 3, -2, 7, h, ramp[k], 2).rect(x - 3, 0, 1, h - 4, ramp[k + 1]).rect(x + 3, 1, 1, h - 4, ramp[k - 1])
    return c.twin()


def flower(c, x, y, ramp, r=3, mid=None):
    for dx, dy in ((-r + 1, 0), (r - 1, 0), (0, -r + 1), (0, r - 1)):
        c.disc(x + dx, y + dy, r - 1.6, ramp[len(ramp) - 2])
        c.set(x + dx - (dx > 0), y + dy - 1, ramp[len(ramp) - 1])
    c.rect(x - 1, y - 1, 2, 2, mid or gold[4])
    return c


# ---- jobs
@new("toque")
def _(c):
    c.ball(-10, -13, 9, 8, grey, 4, 7).ball(9, -13, 9, 8, grey, 4, 7).ball(-.5, -17, 11, 9, grey, 5, 7)
    c.rect(-13, -10, 26, 6, grey[6]).dither(-13, -8, 26, 4, grey[5], 6).box(-13, -5, 26, 7, grey, 6)
    for x in (-9, -3, 3, 9):
        c.line(x, -12, x, -7, grey[5])


@new("straw")
def _(c):
    c.ball(-.5, 0, 14, 12, sand, 1, 4, .4, lambda x, y: y < 1).ball(-.5, 1, 27, 5, sand, 0, 3, .4).rect(-14, -4, 28, 4, red[3]).rect(-14, -4, 28, 1, red[4])
    for x in range(-24, 24, 5):
        c.line(x, 3, x + 3, -1, sand[1]) if abs(x) > 13 else c.line(x, -6, x + 2, -9, sand[1])
    c.poly([(12, -3), (18, -1), (17, 3), (13, 0)], red[3])


@new("hardhat")
def _(c):
    dome(c, gold, 2, 5, 15, 13)
    c.rrect(-3, -14, 6, 14, gold[4], 1).rect(-3, -13, 1, 12, gold[5]).rect(3, -12, 1, 11, gold[2])
    brim(c, -19, 0, 38, 3, gold, 4)
    c.box(-4, -8, 7, 6, grey, 3).rect(-2, -6, 3, 3, glow[3])


@new("deerstalker")
def _(c):
    dome(c, earth, 2, 4, 15, 13)
    for x in range(-12, 14, 6):
        c.line(x, 0, x, -11, earth[2])
    c.rect(-14, -5, 28, 1, earth[2]).rect(-13, -4, 26, 1, earth[5])
    c.poly([(-15, 0), (-24, 4), (-22, 6), (-8, 3), (-8, 0)], earth[3]).poly([(14, 0), (23, 4), (21, 6), (7, 3), (7, 0)], earth[3])
    c.line(-15, 0, -24, 4, earth[5]).line(14, 0, 22, 3, earth[4])
    c.poly([(-7, -15), (-1, -12), (-7, -10)], red[4]).poly([(6, -15), (0, -12), (6, -10)], red[3]).rect(-2, -13, 3, 3, red[5])


@new("space")
def _(c):
    c.ring(-.5, 11, 25, grey[6], 3, 20).ring(-.5, 11, 25, grey[4], 1, 20)
    c.curve([(-17, 1), (-14, -4), (-8, -6)], grey[7], 2).rect(-19, 5, 2, 3, grey[7]).rect(12, 22, 4, 1, blue[6])
    c.box(-4, -13, 8, 5, red, 4).rect(-1, -19, 1, 6, grey[5]).disc(-.5, -20, 1.5, glow[0])


@new("diver")
def _(c):
    c.ball(-.5, 9, 24, 20, gold, 1, 5, .5, lambda x, y: not (-17 < x < 16 and 1 < y < 17) and y < 22)
    c.ring(-.5, 9, 18, gold[2], 3, 9).ring(-.5, 9, 17, gold[4], 1, 8)
    for a, b in ((-20, 9), (19, 9), (-13, -1), (12, -1), (-1, -4)):
        c.rect(a, b, 2, 2, gold[5])
    c.box(-6, -14, 12, 5, gold, 3).rect(-3, -16, 6, 2, gold[2]).rect(-22, 20, 44, 3, gold[2]).rect(-22, 20, 44, 1, gold[4])


@new("postcap")
def _(c):
    c.poly([(-15, -3), (-19, -10), (-8, -14), (8, -14), (18, -10), (14, -3)], green[4]).rect(-8, -14, 17, 1, green[5]).dither(4, -13, 13, 10, green[3], 8)
    c.box(-15, -4, 30, 5, green, 2)
    brim(c, -12, 1, 24, 3, ink, 1)
    c.poly([(-4, -10), (3, -10), (3, -5), (-4, -5)], gold[4]).line(-4, -10, 0, -7, gold[2]).line(3, -10, 0, -7, gold[2])


@new("beret")
def _(c):
    c.ball(-3, -4, 18, 8, red, 1, 4, .4, lambda x, y: y < 1).box(-13, 0, 26, 3, red, 2).line(-2, -12, 1, -16, red[2], 2)


@new("headphones")
def _(c):
    c.ring(-.5, 3, 19, ink[3], 3, 15).ring(-.5, 3, 18, ink[4], 1, 14)
    c.rect(-22, 5, 44, 14, 0)
    for x in (-22, 15):
        c.rrect(x, 2, 7, 13, sea[4], 2).rect(x + 1, 4, 1, 9, sea[6]).rect(x + 5, 4, 1, 9, sea[2]).rect(x + 2, 6, 3, 5, ink[2])
    c.rect(-20, 14, 2, 3, ink[3]).line(-20, 17, -12, 20, ink[3])


@new("mortarboard")
def _(c):
    c.box(-13, -4, 26, 7, ink, 2).poly([(-1, -15), (-23, -9), (-1, -3), (22, -9)], ink[2]).poly([(-1, -15), (-23, -9), (-1, -12), (22, -9)], ink[3])
    c.line(-23, -9, -1, -3, ink[1]).line(-1, -3, 22, -9, ink[1]).line(-1, -9, 17, -7, gold[4]).line(17, -7, 17, 1, gold[4]).rect(16, 1, 3, 5, gold[3]).rect(16, 1, 3, 1, gold[5])


@new("tophat")
def _(c):
    c.tube(-11, -21, 22, 22, ink, 1, 4).rect(-11, -21, 22, 1, ink[5]).rect(-11, -6, 22, 5, red[3]).rect(-11, -6, 22, 1, red[4])
    brim(c, -20, 0, 40, 3, ink, 3)


@new("doctor")
def _(c):
    c.curve([(-16, 2), (-10, -5), (0, -7), (10, -5), (15, 2)], grey[3], 2).ring(6, -6, 5, grey[4], 1).disc(6, -6, 4, grey[6]).disc(6, -6, 1, ink[2]).rect(3, -9, 2, 2, grey[7])


@new("fire")
def _(c):
    dome(c, red, 2, 5, 15, 14)
    c.rrect(-3, -16, 6, 16, red[4], 1).rect(-3, -15, 1, 14, red[6]).poly([(-20, 0), (19, 0), (24, 6), (14, 3), (-15, 3), (-25, 6)], red[3]).rect(-19, 0, 38, 1, red[5])
    c.poly([(-6, -9), (5, -9), (5, -3), (-1, 0), (-6, -3)], gold[4]).text(-4, -8, "F", red[2]).rect(-6, -9, 12, 1, gold[6])


@new("conductor")
def _(c):
    c.tube(-14, -12, 28, 12, blue, 2, 4).ball(-.5, -12, 14, 3, blue, 3, 5).box(-14, -4, 28, 4, ink, 2).rect(-14, -2, 28, 1, gold[4])
    brim(c, -12, 0, 24, 3, ink, 2)
    c.disc(-.5, -8, 3, gold[4]).set(-1, -9, gold[6]).rect(-7, -8, 3, 1, gold[4]).rect(3, -8, 3, 1, gold[4])


@new("pilot")
def _(c):
    dome(c, wood, 2, 5, 17, 14, 2)
    c.rrect(-19, 1, 6, 14, wood[3], 2).rrect(13, 1, 6, 14, wood[3], 2).rect(-18, 2, 1, 11, wood[5]).rect(-17, 13, 2, 5, wood[2]).rect(15, 13, 2, 5, wood[2])
    c.rect(-16, -6, 32, 3, ink[2])
    for x in (-12, 2):
        c.rrect(x, -9, 10, 9, grey[3], 2).rrect(x + 1, -8, 8, 7, sea[4], 2).rect(x + 2, -7, 3, 2, sea[7]).line(x + 5, -3, x + 7, -5, sea[6])


@new("sailor")
def _(c):
    c.ball(-.5, -8, 15, 6, grey, 5, 7).box(-14, -8, 28, 8, grey, 6).rect(-14, -3, 28, 2, blue[3]).rect(-3, -13, 6, 2, grey[5])
    c.poly([(13, -2), (21, 3), (17, 5), (13, 1)], blue[3]).line(13, -2, 21, 3, blue[5])


@new("captain")
def _(c):
    c.poly([(-15, -3), (-21, -11), (-8, -16), (8, -16), (20, -11), (14, -3)], grey[6]).rect(-8, -16, 17, 1, grey[7]).dither(4, -14, 14, 10, grey[5], 9)
    c.box(-15, -5, 30, 5, ink, 2).rect(-15, -3, 30, 1, gold[4])
    brim(c, -13, 0, 26, 3, ink, 1)
    c.rect(-1, -12, 2, 7, gold[4]).rect(-4, -10, 8, 1, gold[4]).curve([(-4, -8), (-1, -5), (3, -8)], gold[4]).disc(-.5, -12, 1, gold[5])


@new("afro_white")
def _(c):
    for x, y, r in ((-17, 1, 7), (16, 1, 7), (-13, -6, 7), (12, -6, 7), (-5, -10, 7), (5, -10, 7)):
        c.ball(x, y, r, r, grey, 4, 7, .6)
    c.rect(-13, 2, 26, 20, 0)


@new("barista")
def _(c):
    c.poly([(-14, 0), (-17, -7), (-6, -11), (8, -11), (16, -7), (13, 0)], green[2]).rect(-6, -11, 15, 1, green[4]).dither(3, -10, 12, 8, green[1], 7)
    brim(c, -15, -1, 30, 4, green, 2)
    c.disc(-.5, -5, 3, wood[7]).rect(-2, -6, 3, 3, wood[2]).set(1, -5, wood[2])


@new("sunhat")
def _(c):
    c.ball(-.5, 0, 13, 11, sand, 2, 5, .4, lambda x, y: y < 1).ball(-.5, 1, 25, 5, sand, 1, 4, .4).rect(-13, -4, 26, 3, green[4])
    flower(c, 9, -3, bloom, 4)
    c.rect(4, -1, 3, 2, green[5])


@new("bandhat")
def _(c):
    c.tube(-10, -20, 20, 18, red, 2, 5).rect(-10, -20, 20, 2, gold[4]).rect(-10, -4, 20, 3, gold[4])
    brim(c, -13, -1, 26, 4, ink, 2)
    c.disc(-.5, -11, 3, gold[5]).line(-9, -16, 8, -7, gold[3]).rect(-1, -30, 2, 10, grey[7]).ball(-.5, -31, 3, 4, grey, 5, 7)


@new("magic")
def _(c):
    c.tube(-11, -20, 22, 21, purple, 0, 3).rect(-11, -20, 22, 1, purple[4]).rect(-11, -5, 22, 4, pink[2]).rect(-11, -5, 22, 1, pink[3])
    brim(c, -19, 0, 38, 3, purple, 1)
    c.rrect(1, -29, 4, 10, grey[6], 1).rrect(6, -31, 4, 12, grey[6], 1).rect(3, -27, 1, 7, pink[3]).rect(8, -29, 1, 9, pink[3])


@new("clown")
def _(c):
    for s, r in ((-1, mint), (1, orange)):
        for x, y in ((17, 2), (14, -4), (20, -2)):
            c.ball(s * x - .5, y, 6, 6, r, 1, 4, .5)
    c.poly([(-7, 0), (-1, -21), (6, 0)], pink[2]).line(-7, 0, -1, -21, pink[4]).ball(-.5, -22, 3, 3, gold, 3, 5)
    for x, y in ((-3, -4), (1, -9), (2, -3), (-2, -13)):
        c.rect(x, y, 2, 2, gold[4])


@new("police")
def _(c):
    c.poly([(-14, -3), (-19, -10), (-7, -15), (7, -15), (18, -10), (13, -3)], blue[2]).rect(-7, -15, 15, 1, blue[4]).dither(3, -13, 14, 10, blue[1], 8)
    c.box(-14, -5, 28, 5, ink, 1)
    brim(c, -12, 0, 24, 3, ink, 1)
    c.poly([(-1, -13), (3, -10), (2, -5), (-1, -3), (-4, -5), (-5, -10)], gold[4]).rect(-2, -10, 3, 3, gold[6])


@new("artist")
def _(c):
    c.ball(-3, -4, 18, 8, ink, 1, 4, .4, lambda x, y: y < 1).box(-13, 0, 26, 3, ink, 2).line(-2, -12, 1, -16, ink[2], 2).line(10, -7, 18, -14, wood[5], 2).rect(17, -17, 3, 4, blue[5])


# ---- adventure and old times
@new("knight")
def _(c):
    c.ball(-.5, 1, 19, 17, grey, 2, 6, .5, lambda x, y: y < 2).rect(-19, 1, 5, 18, grey[4]).rect(14, 1, 5, 18, grey[3]).rect(-19, 1, 1, 18, grey[6]).rect(-14, 1, 1, 18, grey[2])
    c.rect(-19, 1, 38, 2, grey[2]).rect(-19, 0, 38, 1, grey[6]).rect(-1, -15, 2, 16, grey[6])
    for x in (-15, -9, 7, 13):
        c.rect(x, -3, 2, 2, grey[7])
    c.curve([(-1, -15), (6, -24), (17, -22), (23, -13)], red[3], 5).curve([(-1, -16), (6, -25), (17, -23), (22, -15)], red[5], 2)


@new("robin")
def _(c):
    c.poly([(-17, 2), (-14, -9), (3, -13), (24, -2), (15, 3)], green[3]).line(-14, -9, 3, -13, green[5]).line(3, -13, 24, -2, green[4]).rect(-16, 0, 32, 3, green[2])
    c.curve([(-8, -4), (-13, -15), (-22, -23)], red[4], 3).curve([(-8, -4), (-13, -15), (-22, -23)], red[6])


@new("kabuto")
def _(c):
    c.ball(-.5, 0, 17, 15, blue, 0, 3, .4, lambda x, y: y < 1)
    for x in (-11, -6, 5, 10):
        c.line(x, 0, int(x * .6), -13, blue[3])
    c.poly([(-17, 0), (16, 0), (25, 9), (18, 13), (14, 4), (-15, 4), (-19, 13), (-26, 9)], blue[1]).line(-17, 0, -26, 9, gold[3]).line(16, 0, 25, 9, gold[3]).rect(-17, 0, 34, 1, gold[4])
    c.curve([(-3, -4), (-14, -13), (-16, -26)], gold[4], 3).curve([(2, -4), (13, -13), (15, -26)], gold[4], 3).curve([(-3, -5), (-14, -14), (-16, -26)], gold[6]).disc(-.5, -4, 4, red[4]).rect(-2, -6, 2, 2, red[6])


@new("ninja")
def _(c):
    c.rrect(-18, -3, 36, 7, ink[2], 2).rect(-16, -3, 32, 1, ink[4]).rect(-9, -2, 18, 5, grey[4]).rect(-9, -2, 18, 1, grey[6]).ring(-.5, 0, 1.4, grey[2])
    c.poly([(16, 0), (27, -6), (25, 0)], ink[2]).poly([(16, 1), (28, 5), (22, 7)], ink[1]).line(16, 0, 27, -6, ink[4])


@new("pirate")
def _(c):
    c.poly([(-26, 1), (-20, -9), (-9, -12), (-1, -18), (8, -12), (19, -9), (25, 1), (14, -1), (-15, -1)], ink[2]).curve([(-26, 1), (-20, -9), (-9, -12), (-1, -18), (8, -12), (19, -9), (25, 1)], gold[4])
    c.box(-15, -1, 30, 4, red, 3).disc(-.5, -8, 3, wood[8]).rect(-2, -5, 4, 2, wood[8]).rect(-3, -9, 2, 2, ink[1]).rect(1, -9, 2, 2, ink[1])
    c.line(-7, -3, 6, -11, wood[7]).line(-7, -11, 6, -3, wood[7]).disc(-.5, -8, 2.6, wood[8]).rect(-3, -9, 2, 2, ink[1]).rect(1, -9, 2, 2, ink[1])


@new("bandana")
def _(c):
    c.poly([(-17, 3), (-14, -8), (0, -11), (13, -8), (16, 3)], red[4]).line(-14, -8, 0, -11, red[6]).line(0, -11, 13, -8, red[5]).rect(-17, 1, 34, 2, red[3])
    for x, y in ((-10, -5), (-3, -8), (4, -5), (10, -3), (-5, -2), (-13, 0), (0, -2)):
        c.rect(x, y, 2, 2, red[7])
    c.poly([(15, 1), (24, -3), (23, 3)], red[4]).poly([(15, 2), (23, 6), (18, 8)], red[3])


@new("viking")
def _(c):
    dome(c, grey, 2, 5, 16, 14)
    c.rect(-2, -13, 4, 14, gold[3]).rect(-2, -13, 1, 14, gold[5]).box(-17, -2, 34, 5, gold, 3)
    for x in range(-14, 15, 7):
        c.set(x, 0, gold[6])
    c.curve([(-15, -5), (-25, -8), (-27, -19)], wood[7], 5).curve([(-16, -6), (-25, -10), (-27, -20)], wood[8], 2).curve([(-14, -3), (-23, -5), (-28, -13)], wood[5]).curve([(14, -5), (24, -8), (26, -19)], wood[7], 5).curve([(14, -6), (24, -10), (25, -20)], wood[8]).curve([(13, -3), (24, -5), (28, -13)], wood[5])


@new("cowboy")
def _(c):
    c.poly([(-12, 0), (-10, -14), (-5, -16), (-1, -13), (4, -16), (9, -14), (11, 0)], wood[3]).line(-10, -14, -5, -16, wood[5]).line(-1, -13, 4, -16, wood[5]).rect(-12, -5, 24, 4, wood[1]).rect(-2, -5, 4, 3, gold[4])
    c.curve([(-28, -7), (-20, 1), (-10, 2), (0, 2), (10, 2), (19, 1), (27, -7)], wood[3], 3).curve([(-28, -8), (-20, 0), (-10, 1), (0, 1), (10, 1), (19, 0), (27, -8)], wood[5])


@new("boxing")
def _(c):
    c.rrect(-19, -6, 38, 10, red[3], 3).rect(-15, -6, 30, 1, red[5]).rrect(-19, 3, 5, 14, red[3], 1).rrect(14, 3, 5, 14, red[2], 1).rect(-18, 3, 1, 12, red[5]).rect(-5, -4, 10, 5, wood[8]).text(-5, -4, "KO", red[2])


@new("mohawk")
def _(c):
    c.rrect(-17, -1, 34, 3, ink[2], 1)
    for i, x in enumerate(range(-10, 12, 4)):
        h = (13, 18, 21, 21, 18, 13)[i % 6]
        c.poly([(x - 3, 0), (x - 1, -h), (x + 2, 0)], (pink, purple, sea, mint, gold, orange)[i % 6][3 if i < 5 else 4])
        c.line(x - 1, -h, x - 2, 0, (pink, purple, sea, mint, gold, orange)[i % 6][5])


@new("idol")
def _(c):
    c.poly([(-6, -4), (-19, -12), (-20, 1)], pink[3]).poly([(5, -4), (18, -12), (19, 1)], pink[3]).line(-6, -4, -19, -12, pink[5]).line(5, -4, 18, -12, pink[4]).line(-19, 0, -7, -3, pink[2]).line(18, 0, 6, -3, pink[2])
    c.rrect(-5, -8, 10, 8, pink[4], 2).rect(-3, -7, 5, 1, pink[5]).rect(-16, 0, 32, 2, grey[6]).disc(-.5, -4, 1.4, gold[5])


@new("crown", frames=2, tpf=30)
def _(c, i):
    c.poly([(-13, 1), (-15, -11), (-7, -5), (-1, -14), (6, -5), (14, -11), (12, 1)], gold[4]).line(-15, -11, -13, 0, gold[6]).line(-7, -5, -1, -14, gold[6]).line(6, -5, 14, -11, gold[5]).box(-13, -2, 26, 5, gold, 3)
    for x, r in ((-9, red), (-1, sea), (7, red)):
        c.rect(x, -1, 3, 3, r[4]).set(x, -1, r[6])
    for x, y in ((-15, -12), (-1, -15), (14, -12)):
        c.disc(x, y, 1.4, gold[5])
    if i:
        c.rect(5, -13, 1, 5, grey[7]).rect(3, -11, 5, 1, grey[7])


@new("tiara")
def _(c):
    c.curve([(-14, 2), (-8, -3), (-1, -5), (7, -3), (13, 2)], grey[5], 3).curve([(-14, 1), (-8, -4), (-1, -6), (7, -4), (13, 1)], grey[7])
    for x, y in ((-9, -6), (-1, -10), (7, -6)):
        c.poly([(x - 2, y + 3), (x, y - 1), (x + 2, y + 3)], pink[3]).set(x - 1, y + 1, pink[5])


@new("nemes")
def _(c):
    c.poly([(-15, 3), (-18, -4), (-8, -13), (7, -13), (17, -4), (14, 3)], gold[4])
    c.poly([(-15, 0), (-23, 6), (-25, 21), (-16, 23), (-15, 8)], gold[4]).poly([(14, 0), (22, 6), (24, 21), (15, 23), (14, 8)], gold[3])
    for i in range(0, 24, 4):
        c.rect(-26, i, 11, 2, blue[3]).rect(15, i, 11, 2, blue[2])
    c2 = Canvas(136, 96, 0, (68, 72)).poly([(-15, 0), (-23, 6), (-25, 21), (-16, 23), (-15, 8)], 1).poly([(14, 0), (22, 6), (24, 21), (15, 23), (14, 8)], 1)
    for y in range(24):
        for x in range(-30, 30):
            if (y > 3 or not -16 <= x < 16) and not c2.get(x, y):
                c.set(x, y, 0)
    for x in range(-12, 13, 6):
        c.line(x, 0, int(x * .7), -12, blue[3])
    c.rect(-15, 0, 30, 3, gold[5]).rect(-15, 2, 30, 1, gold[2]).curve([(-1, 0), (-3, -5), (0, -9), (2, -12)], green[4], 2).set(2, -13, red[4])


@new("galea")
def _(c):
    dome(c, gold, 1, 4, 16, 14)
    c.box(-17, -1, 34, 4, gold, 3).rrect(-18, 2, 5, 13, gold[3], 1).rrect(13, 2, 5, 13, gold[2], 1)
    c.poly([(-22, -8), (-14, -20), (0, -25), (13, -20), (21, -8), (14, -11), (0, -16), (-15, -11)], red[4])
    for x in range(-19, 20, 3):
        c.line(int(x * .72), int(-15 + abs(x) * .28), x, int(-24 + abs(x) * .72), red[3 if x % 2 else 5])


@new("mianguan")
def _(c):
    c.tube(-10, -9, 20, 11, ink, 1, 3).rect(-10, 0, 20, 2, gold[4]).poly([(-20, -14), (19, -14), (22, -10), (-23, -10)], ink[2]).rect(-20, -14, 40, 1, gold[4]).rect(-23, -10, 46, 1, red[3])
    for x in range(-21, 21, 5):
        for y in range(-8, 2, 3):
            c.set(x, y, (red[4], gold[5], mint[2], grey[7])[(x + y) % 4])
            c.set(x, y + 1, gold[3])
    c.rect(-14, -6, 28, 1, gold[5])


@new("scholar")
def _(c):
    c.poly([(-13, 1), (-13, -8), (-8, -8), (-7, -14), (6, -14), (7, -8), (12, -8), (12, 1)], ink[2]).rect(-13, -8, 26, 1, ink[4]).rect(-7, -14, 14, 1, ink[4]).rect(-13, 0, 26, 2, gold[4])
    c.poly([(-13, -4), (-26, -8), (-34, -5), (-30, -1), (-20, -1)], ink[2]).poly([(12, -4), (25, -8), (33, -5), (29, -1), (19, -1)], ink[2]).line(-13, -4, -26, -8, ink[4]).line(12, -4, 25, -8, ink[4])
    c.disc(-.5, -4, 2, red[4]).set(-1, -5, red[6]).curve([(8, -10), (14, -18), (22, -19)], gold[4], 2).disc(9, -9, 2, red[4])


@new("liondance", frames=2, tpf=20)
def _(c, i):
    c.ball(-.5, -4, 23, 14, red, 2, 5, .5, lambda x, y: y < 4)
    for x in range(-22, 23, 4):
        c.ball(x, 2, 2.6, 3, grey, 5, 7)
    for s in (-1, 1):
        x = s * 11 - .5
        c.ball(x, -8 - i, 6, 6, grey, 5, 7).ring(x, -8 - i, 6, gold[4]).disc(x - s, -7 - i, 2.6, ink[1]).set(int(x) - s, -8 - i, grey[7])
        c.curve([(s * 5, -15), (s * 12, -18), (s * 19, -14)], gold[4], 3).ball(s * 20 - .5, -14, 4, 5, gold, 3, 5)
    c.ball(-.5, -21 + i, 4, 4, gold, 3, 6).ball(-.5, -3, 4, 3, pink, 2, 4).rect(-12, 1, 24, 2, gold[4])


@new("wukong")
def _(c):
    c.poly([(-17, 3), (-20, -5), (-12, -11), (0, -13), (11, -11), (19, -5), (16, 3)], wood[4]).dither(-19, -4, 38, 7, wood[3], 6).line(-12, -11, 0, -13, wood[6])
    c.rect(-15, 0, 30, 3, gold[4]).rect(-15, 0, 30, 1, gold[6]).disc(-.5, 0, 2.6, gold[5]).disc(-.5, 0, 1, red[4])
    for s in (-1, 1):
        c.curve([(s * 5, -5), (s * 10, -24), (s * 25, -36), (s * 36, -30)], red[4], 2).curve([(s * 6, -7), (s * 11, -25), (s * 25, -37)], orange[4])


@new("jiangshi")
def _(c):
    c.tube(-13, -8, 26, 9, blue, 0, 3).poly([(-16, 1), (15, 1), (18, -3), (-19, -3)], ink[2]).rect(-18, -3, 36, 1, blue[3]).poly([(-12, -8), (-1, -17), (11, -8)], red[3]).line(-12, -8, -1, -17, red[5]).ball(-.5, -18, 2.5, 2.5, gold, 3, 6)
    c.rect(-3, 0, 6, 13, gold[5]).rect(-3, 0, 6, 1, gold[6]).rect(-2, 2, 4, 1, red[3]).rect(-1, 3, 1, 3, red[3]).rect(-2, 7, 4, 1, red[3]).rect(0, 8, 1, 3, red[3])


# ---- feasts
@new("santa")
def _(c):
    c.poly([(-15, 0), (-10, -12), (2, -20), (16, -17), (24, -6), (15, -9), (14, 0)], red[3]).line(-10, -12, 2, -20, red[5]).line(2, -20, 16, -17, red[5]).dither(4, -13, 12, 12, red[2], 7)
    c.rrect(-18, -2, 36, 6, grey[6], 2).rect(-16, -2, 32, 1, grey[7]).rect(-16, 3, 32, 1, grey[5]).ball(24, -4, 4, 4, grey, 5, 7)


@new("antlers")
def _(c):
    for s in (-1, 1):
        c.curve([(s * 7, 1), (s * 11, -9), (s * 9, -20)], wood[3], 3).curve([(s * 10, -8), (s * 19, -11), (s * 21, -19)], wood[3], 3).line(s * 10, -14, s * 16, -19, wood[3], 2).curve([(s * 7, 0), (s * 11, -10), (s * 9, -21)], wood[5]).line(s * 14, -10, s * 20, -12, wood[5])
    c.rrect(-24, 1, 9, 5, wood[3], 2).rrect(15, 1, 9, 5, wood[3], 2).rect(-22, 3, 5, 1, bloom[2]).rect(17, 3, 5, 1, bloom[2])


@new("xmastree", frames=2, tpf=24)
def _(c, i):
    for y, w in ((3, 19), (-6, 14), (-14, 9)):
        c.poly([(-w, y), (-1, y - 14), (w - 1, y)], pine[2]).line(-w, y, -1, y - 14, pine[4]).dither(0, y - 9, w, 9, pine[1], 6)
        for x in range(-w + 2, w - 1, 4):
            c.rect(x, y, 2, 1, pine[3])
    for k, (x, y) in enumerate(((-12, 1), (-4, 0), (6, 1), (12, 0), (-8, -8), (2, -7), (8, -9), (-3, -15), (3, -17))):
        c.rect(x, y, 2, 2, glow[(k + i) % 6])
    c.poly([(-1, -35), (1, -30), (6, -30), (2, -27), (4, -22), (-1, -25), (-5, -22), (-3, -27), (-7, -30), (-2, -30)], glow[2]).set(-1, -29, glow[9])


@new("witch")
def _(c):
    c.poly([(-13, 0), (-6, -17), (-1, -23), (13, -26), (20, -19), (10, -18), (12, 0)], purple[1]).line(-13, 0, -6, -17, purple[3]).line(-6, -17, -1, -23, purple[3]).line(-1, -23, 13, -26, purple[3]).dither(4, -16, 8, 16, purple[0], 7)
    c.rect(-13, -5, 26, 4, orange[2]).box(-4, -6, 7, 6, gold, 4).rect(-2, -4, 3, 2, purple[1])
    c.ball(-.5, 1, 27, 4, purple, 0, 2, .3)


@new("pumpkin")
def _(c):
    for x, r in ((-13, 6), (12, 6), (-7, 8), (6, 8), (-.5, 8)):
        c.ball(x, -3, r, 10, orange, 1, 4, .4, lambda a, b: b < 4)
    c.poly([(-2, -12), (-4, -18), (3, -18), (2, -12)], green[3]).line(-4, -18, -3, -12, green[5]).curve([(3, -15), (9, -19), (12, -14)], green[4])


@new("bolts")
def _(c):
    c.rrect(-17, -7, 34, 9, ink[1], 2).rect(-15, -7, 30, 1, ink[3])
    for x in range(-15, 16, 5):
        c.poly([(x - 2, 1), (x, 5), (x + 2, 1)], ink[1])
    c.line(6, -4, 12, -1, red[4]).line(7, -1, 9, -4, red[4])


@new("eggshell")
def _(c):
    c.ball(-.5, 2, 18, 17, sand, 3, 5, .4, lambda x, y: y < 0 + (2 if (x // 3) % 2 else -2))
    for x, y, r in ((-8, -7, pink), (3, -11, sea), (9, -5, gold), (-2, -4, mint)):
        c.disc(x, y, 2, r[3])


@new("rabbitband")
def _(c):
    ears(c, "long", grey, 6, pink[3], -14, 8, 22)
    c.curve([(-15, 3), (-10, -2), (0, -4), (9, -2), (14, 3)], pink[3], 2)


@new("halo", frames=2, tpf=40)
def _(c, i):
    c.ring(-.5, -10 - i, 12, glow[2], 2, 4).curve([(-9, -13 - i), (0, -14 - i), (8, -13 - i)], glow[3])


@new("horns")
def _(c):
    for s in (-1, 1):
        c.curve([(s * 9, 1), (s * 13, -6), (s * 10, -14)], red[2], 4).curve([(s * 9, 0), (s * 13, -7), (s * 10, -15)], red[4], 2)
    c.rect(-15, 0, 30, 2, red[1])


# ---- animals: the hood itself belongs to the suit, here are ears and the like
@new("frog")
def _(c):
    for x in (-10.5, 9.5):
        c.ball(x, -4, 7, 7, green, 3, 6).disc(x, -5, 4, grey[7]).disc(x + (1 if x < 0 else -1), -5, 2, ink[1]).set(int(x), -7, grey[7])
    c.rrect(-17, -2, 34, 5, green[4], 2).rect(-15, -2, 30, 1, green[6])


for n, k, r, sh, inn, kw in (("cat", "point", ink, 3, pink[3], {}), ("fox", "point", orange, 2, wood[8], dict(w=9, h=12)), ("shiba", "point", orange, 3, wood[8], dict(w=8, h=8)), ("bear", "round", wood, 3, wood[5], dict(w=9, h=9)),
                         ("panda", "round", ink, 2, ink[1], dict(w=10, h=10)), ("tiger", "round", orange, 3, wood[8], dict(w=9, h=9)), ("koala", "round", grey, 3, pink[4], dict(x=-22, w=14, h=14)), ("pig", "point", pink, 3, pink[2], dict(w=8, h=7)),
                         ("bunny", "long", grey, 6, pink[4], dict(x=-14, h=23)), ("mouse", "round", grey, 4, pink[4], dict(x=-20, w=14, h=16)), ("dog", "drop", wood, 3, None, dict(h=13)), ("wolf", "point", grey, 3, grey[5], dict(w=9, h=12))):
    hat(n, lambda c, a=(k, r, sh, inn), b=kw: ears(c, *a, **b))


@new("cow")
def _(c):
    for s in (-1, 1):
        c.curve([(s * 7, 1), (s * 13, -5), (s * 11, -12)], wood[7], 4).curve([(s * 7, 0), (s * 13, -6), (s * 11, -12)], wood[8])
        c.rrect(-24 if s < 0 else 15, 0, 9, 5, grey[6] if s < 0 else ink[2], 2)
    c.rect(-22, 2, 5, 1, pink[3]).rect(17, 2, 5, 1, pink[3])


@new("chick")
def _(c):
    c.curve([(-1, 1), (-3, -6), (-8, -8)], gold[4], 2).curve([(0, 1), (0, -7), (3, -11)], gold[5], 2).curve([(1, 1), (4, -4), (8, -5)], gold[4], 2)


@new("duck")
def _(c):
    c.curve([(0, 1), (2, -5), (-2, -9)], gold[5], 2).curve([(1, 1), (6, -3), (7, -7)], gold[4], 2)


@new("penguin")
def _(c):
    c.poly([(-7, 1), (-1, -5), (6, 1)], ink[2]).curve([(-16, 3), (-12, -1), (0, -3)], gold[4], 2).curve([(15, 3), (11, -1), (0, -3)], gold[4], 2)


@new("shark")
def _(c):
    c.poly([(-7, 1), (2, -16), (9, -17), (7, 1)], blue[4]).line(-7, 1, 2, -16, blue[6]).line(9, -17, 7, 0, blue[2]).rect(-16, 1, 32, 3, grey[6])
    for x in range(-15, 16, 4):
        c.poly([(x - 1, 3), (x, 6), (x + 2, 3)], grey[7])


@new("lion")
def _(c):
    for i in range(22):
        a = math.pi * (1 + i / 21 * 1.0)
        for r, k in ((24, 1), (21, 2)):
            x, y = math.cos(a) * r, math.sin(a) * r * .72 + 6
            c.ball(x - .5, y, 5.5, 5.5, orange, k - 1, k + 1, .3)
    c.poly([(-15, 5), (-15, 0), (14, 0), (14, 5)], 0).rect(-15, 2, 30, 24, 0)
    for s in (-1, 1):
        c.ball(s * 12 - .5, -5, 5, 5, gold, 2, 4).disc(s * 12 - .5, -4, 2, wood[7])


@new("hedgehog")
def _(c):
    for y, n, w in ((3, 9, 22), (-3, 8, 19), (-8, 6, 13), (-12, 4, 7)):
        for i in range(n):
            x = -w + i * 2 * w / (n - 1)
            c.poly([(x - 4, y), (x * 1.18, y - 10), (x + 3, y)], wood[2 + (i % 2)]).line(int(x - 3), y, int(x * 1.18), y - 10, wood[5])
    c.rect(-15, 2, 30, 6, 0)


@new("ladybug")
def _(c):
    for s in (-1, 1):
        c.curve([(s * 6, 1), (s * 9, -8), (s * 14, -11)], ink[2], 2).ball(s * 14 - .5, -12, 3, 3, ink, 1, 4)
    c.rect(-16, 0, 32, 2, ink[2])


@new("bee", frames=2, tpf=16)
def _(c, i):
    for s in (-1, 1):
        c.curve([(s * 5, 1), (s * 7, -7), (s * (12 + i), -10)], ink[2], 2).ball(s * (12 + i) - .5, -12, 3, 3, gold, 3, 5)


@new("butterfly")
def _(c):
    for s in (-1, 1):
        c.curve([(s * 4, 1), (s * 8, -11), (s * 15, -13), (s * 14, -8)], purple[2], 2)
    c.rect(-16, 0, 32, 2, purple[2])


@new("snail")
def _(c):
    for s in (-1, 1):
        c.line(s * 9, 2, s * 11, -9, sand[3], 3).line(s * 9 - 1, 2, s * 11 - 1, -9, sand[4]).ball(s * 11 - .5, -11, 3.6, 3.6, grey, 5, 7).rect(s * 11 - (1 if s > 0 else 0), -12, 2, 2, ink[1])


@new("octopus")
def _(c):
    c.ball(-.5, 0, 19, 17, purple, 2, 5, .5, lambda x, y: y < 3)
    for x, y, r in ((-9, -9, 2), (-3, -12, 1.5), (8, -10, 2.4), (12, -4, 1.6), (-13, -3, 1.6)):
        c.disc(x, y, r, purple[3]).set(int(x) - 1, int(y) - 1, purple[6])


@new("whale", frames=3, tpf=14)
def _(c, i):
    c.ball(-.5, 0, 18, 8, blue, 2, 5, .4, lambda x, y: y < 3).rect(-2, -9, 3, 2, blue[1])
    for s in (-1, 1):
        c.curve([(0, -9), (s * 3, -18 - i), (s * 9, -18 - i), (s * 11, -11 + i)], sea[6], 2)
    c.rect(-1, -17 - i, 2, 8 + i, sea[7]).set(s * 13, -8 + i, sea[6]).set(-13, -7 + i, sea[6])


@new("unicorn")
def _(c):
    for i, r in enumerate((pink, orange, gold, mint, blue, purple)):
        c.ball(-16 + i * 1.6, -3 - i * 1.7 + (i > 3) * 2, 6, 6, r, 2, 4, .3, lambda x, y: y < 5 and x < 2)
    ears(c, "point", grey, 6, pink[3], -13, 7, 8)
    c.poly([(-3, 0), (1, -21), (4, 0)], gold[4]).line(-3, 0, 1, -21, gold[6])
    for y in range(-16, 0, 5):
        c.line(-1 + (y + 16) // -9, y + 2, 2, y, gold[2])


@new("dragon")
def _(c):
    for s in (-1, 1):
        c.curve([(s * 8, 1), (s * 12, -8), (s * 19, -14)], gold[4], 4).curve([(s * 8, 0), (s * 12, -9), (s * 19, -15)], gold[6])
    for x in (-5, 0, 5):
        c.poly([(x - 4, 1), (x, -7 + abs(x) // 3), (x + 3, 1)], orange[3]).line(x - 4, 0, x, -7 + abs(x) // 3, orange[5])


@new("dino")
def _(c):
    for x, h in ((-12, 7), (-5, 11), (3, 11), (10, 7)):
        c.poly([(x - 4, 1), (x, -h), (x + 4, 1)], orange[3]).line(x - 4, 0, x, -h, orange[5]).line(x, -h, x + 4, 0, orange[1])
    c.rrect(-17, -1, 34, 4, green[4], 1).rect(-15, -1, 30, 1, green[6])


@new("sheep")
def _(c):
    for x, y, r in ((-13, 0, 6), (12, 0, 6), (-7, -5, 7), (6, -5, 7), (-.5, -7, 7)):
        c.ball(x, y, r, r, wood, 6, 8, .7, lambda a, b: b < 4)
    for s in (-1, 1):
        c.rrect(-24 if s < 0 else 15, 1, 9, 5, wood[3], 2)


@new("lobster")
def _(c):
    for s in (-1, 1):
        c.curve([(s * 5, 1), (s * 12, -14), (s * 27, -21)], red[3], 2).curve([(s * 3, 1), (s * 5, -7), (s * 12, -10)], red[4])


# ---- food and plants
@new("sesame")
def _(c):
    c.ball(-.5, 2, 19, 15, orange, 2, 5, .5, lambda x, y: y < 2)
    for x, y in ((-10, -6), (-4, -10), (3, -8), (9, -5), (-13, -1), (-6, -4), (5, -3), (0, -5), (12, -1)):
        c.rect(x, y, 2, 1, wood[8])


@new("scoops")
def _(c):
    c.ball(-7, -6, 10, 10, pink, 2, 5, .5, lambda x, y: y < 3).ball(7, -7, 10, 10, wood, 5, 8, .5, lambda x, y: y < 3).ball(0, -17, 9, 9, mint, 1, 4, .5)
    c.ball(1, -27, 3.4, 3.4, red, 3, 6).curve([(1, -30), (3, -34), (7, -35)], green[3])
    for x, y in ((-3, -19), (3, -15), (-10, -9), (9, -11), (4, -4)):
        c.rect(x, y, 2, 1, (gold[5], red[4], blue[4])[(x + y) % 3])


@new("calyx")
def _(c):
    c.poly([(-17, 2), (-8, -3), (-1, -8), (7, -3), (16, 2), (9, 1), (6, 5), (0, 2), (-6, 5), (-9, 1)], green[4]).line(-8, -3, -1, -8, green[6]).line(-17, 2, -8, -3, green[6]).curve([(-1, -7), (0, -12), (4, -14)], green[3], 2)


@new("pineapple")
def _(c):
    for x, h, k in ((-11, 11, 3), (10, 11, 3), (-7, 17, 4), (6, 17, 4), (-3, 22, 3), (3, 22, 3), (0, 25, 5)):
        c.poly([(x - 4 if x < 0 else x - 3, 1), (int(x * 1.6), -h), (x + 3, 1)], green[k]).line(x - 3, 0, int(x * 1.6), -h, green[k + 1])


@new("mushroom")
def _(c):
    c.ball(-.5, 2, 25, 18, red, 1, 5, .5, lambda x, y: y < 2).rect(-23, 1, 46, 2, wood[6]).rect(-20, 3, 40, 1, wood[4])
    for x, y, r in ((-13, -5, 3.4), (-1, -10, 4), (12, -5, 3.4), (4, -2, 2), (-20, 0, 2), (20, 0, 2)):
        c.ball(x, y, r, r * .8, wood, 6, 8, 0, lambda a, b: b < 2)


@new("frosting")
def _(c):
    for y, w, r in ((0, 19, 5), (-6, 14, 5), (-12, 9, 5), (-17, 4, 4)):
        for x in range(-w, w + 1, 5):
            c.ball(x, y, 5, r, pink, 2, 5, .4, lambda a, b: b < 4)
    c.ball(-.5, -23, 3.6, 3.6, red, 3, 6).curve([(0, -26), (2, -31), (6, -32)], green[3])
    for i, (x, y) in enumerate(((-13, -1), (-5, -4), (4, -1), (11, -4), (-7, -9), (3, -9), (-1, -14))):
        c.rect(x, y, 2, 1, (gold[5], mint[3], grey[7])[i % 3])


@new("straw_tea")
def _(c):
    c.poly([(3, 0), (9, -25), (14, -25), (8, 0)], pink[2]).line(3, 0, 9, -25, pink[4]).rect(9, -25, 6, 1, pink[5]).ball(-.5, 1, 20, 8, grey, 5, 7, .3, lambda x, y: y < 1).rrect(-20, 0, 40, 4, grey[6], 1).rect(-18, 0, 36, 1, grey[7]).rect(-18, 3, 36, 1, grey[4])


@new("caramel")
def _(c):
    c.poly([(-17, 3), (-15, -5), (14, -5), (16, 3)], wood[2]).rect(-14, -5, 28, 2, wood[4])
    for x, h in ((-12, 7), (-4, 5), (3, 9), (11, 6)):
        c.rect(x, 2, 3, h - 3, wood[2]).set(x, 2, wood[4])
    c.ball(-.5, -9, 4, 4, red, 3, 6).curve([(0, -12), (2, -17), (5, -18)], green[3])


@new("cactusflower")
def _(c):
    flower(c, 5, -4, pink, 5)
    c.rect(-13, -3, 1, 4, wood[8]).rect(-6, -4, 1, 5, wood[8]).rect(12, -3, 1, 4, wood[8])


@new("sunflower")
def _(c):
    for i in range(20):
        a = i / 20 * math.tau
        x, y = math.cos(a), math.sin(a)
        c.poly([(x * 17 - y * 4, y * 14 + 11 + x * 4), (x * 28, y * 23 + 11), (x * 17 + y * 4, y * 14 + 11 - x * 4)], gold[4 if i % 2 else 3]).line(int(x * 17), int(y * 14 + 11), int(x * 27), int(y * 22 + 11), gold[5])
    c.rect(-18, 0, 36, 24, 0)


@new("sprout", frames=2, tpf=30)
def _(c, i):
    c.curve([(-1, 1), (0, -5), (-1, -9)], green[4], 2).poly([(0, -8), (6, -14 + i), (13, -12 + i), (8, -7 + i)], green[5]).poly([(-2, -8), (-8, -13 - i), (-14, -11 - i), (-9, -6 - i)], green[4]).line(0, -8, 12, -12 + i, green[6]).line(-2, -8, -13, -11 - i, green[6])


@new("wreath")
def _(c):
    c.curve([(-17, 3), (-11, -2), (0, -4), (10, -2), (16, 3)], green[3], 3)
    for x, y, r in ((-13, 0, pink), (-6, -3, gold), (1, -4, bloom), (8, -3, blue), (14, 1, pink)):
        flower(c, x, y, r, 3, gold[5] if r is not gold else orange[2])


@new("leaf")
def _(c):
    c.poly([(-4, 0), (-13, -5), (-10, -12), (2, -13), (10, -7), (6, -1)], leaf[4]).line(-3, 0, -6, -9, leaf[2]).line(-12, -5, -10, -12, leaf[6]).line(-10, -12, 2, -13, leaf[6]).line(3, 0, 6, 3, leaf[2], 2)


@new("cherry")
def _(c):
    c.ball(-5, -4, 5, 5, red, 2, 6).ball(6, -5, 5, 5, red, 2, 6).curve([(-5, -8), (-2, -15), (3, -18)], green[3]).curve([(6, -9), (5, -14), (3, -18)], green[3]).poly([(3, -18), (10, -21), (13, -17), (7, -15)], green[5])


@new("citrus")
def _(c):
    c.ball(-.5, -6, 9, 7, orange, 2, 5, .4).rect(-1, -14, 2, 2, green[3]).poly([(1, -13), (7, -16), (9, -12), (4, -11)], green[4])


# ---- wonders and machines
@new("wizard", frames=2, tpf=40)
def _(c, i):
    c.poly([(-14, 0), (-6, -20), (4, -32), (9, -24), (6, -20), (13, 0)], blue[2]).line(-14, 0, -6, -20, blue[4]).line(-6, -20, 4, -32, blue[4]).dither(4, -20, 8, 20, blue[1], 7).rect(-14, -4, 28, 3, gold[4])
    c.ball(-.5, 1, 26, 4, blue, 1, 3, .3)
    for x, y, k in ((-6, -9, 0), (2, -14, 1), (6, -7, 0), (0, -23, 1)):
        if (k + i) % 2:
            c.rect(x - 1, y, 3, 1, gold[5]).rect(x, y - 1, 1, 3, gold[5])
        else:
            c.set(x, y, gold[5])


@new("elf")
def _(c):
    c.poly([(-14, 0), (-8, -10), (4, -15), (17, -12), (22, -5), (11, -7), (13, 0)], green[4]).line(-8, -10, 4, -15, green[6]).line(4, -15, 17, -12, green[5]).ball(22, -4, 2.6, 2.6, gold, 3, 6)
    c.rrect(-16, -2, 32, 5, red[3], 1).rect(-15, -2, 30, 1, red[5])
    c.poly([(-15, 3), (-27, -3), (-16, 9)], crab[3]).poly([(14, 3), (26, -3), (15, 9)], crab[3]).line(-15, 3, -27, -3, crab[5])


@new("turban")
def _(c):
    c.ball(-.5, -4, 18, 11, purple, 3, 6, .4, lambda x, y: y < 3)
    for x in (-11, -4, 4, 11):
        c.curve([(int(x * 1.3), 2), (x, -6), (int(x * .4), -13)], purple[3])
    c.disc(-.5, -3, 3, gold[4]).disc(-.5, -3, 1.6, red[4]).curve([(0, -6), (2, -17), (8, -22)], blue[4], 3).curve([(0, -7), (2, -18), (8, -23)], blue[6])


@new("robot", frames=2, tpf=30)
def _(c, i):
    c.box(-9, -4, 18, 5, grey, 4).rect(-1, -13, 2, 9, grey[3]).disc(-.5, -15, 3, glow[0] if i else red[2]).set(-2, -16, red[7])
    for x in (-21, 16):
        c.box(x, 4, 5, 9, grey, 3)


@new("alien", frames=2, tpf=30)
def _(c, i):
    for s in (-1, 1):
        c.curve([(s * 6, 1), (s * 8, -8), (s * 13, -13)], green[4], 2).disc(s * 13 - .5, -14, 2.6, glow[4 if i else 5])


@new("ufo", frames=3, tpf=8)
def _(c, i):
    c.ball(-.5, -33, 10, 8, sea, 3, 7, .3, lambda x, y: y < -30).ball(-.5, -29, 25, 5, grey, 2, 6, .4).rect(-8, -25, 16, 2, grey[2])
    for k, x in enumerate(range(-20, 21, 8)):
        c.rect(x, -29, 2, 2, glow[(0, 2, 5)[(k + i) % 3]])
    for y in range(-22, 24):
        w = 9 + (y + 22) // 3
        for x in range(-w, w):
            if (x + y * 2 + i * 3) % 5 == 0 and (y & 1):
                c.set(x, y, glow[3])


@new("moon")
def _(c):
    c.poly([(-15, 1), (-12, -9), (0, -14), (12, -8), (15, 1)], blue[1]).line(-12, -9, 0, -14, blue[3]).curve([(0, -14), (12, -18), (17, -10)], blue[1], 4).ball(18, -7, 3.6, 3.6, gold, 4, 6).rrect(-17, -2, 34, 5, grey[6], 2).rect(-15, -2, 30, 1, grey[7])
    for x, y in ((-7, -6), (2, -9), (8, -5)):
        c.set(x, y, gold[5])


@new("star", frames=2, tpf=24)
def _(c, i):
    for s in (-1, 1):
        c.curve([(s * 7, 1), (s * 9, -7), (s * (13 + i), -12)], gold[3])
        x, y = s * (13 + i), -15
        c.poly([(x, y - 5), (x + 1, y - 1), (x + 5, y - 1), (x + 2, y + 1), (x + 3, y + 5), (x, y + 3), (x - 4, y + 5), (x - 3, y + 1), (x - 6, y - 1), (x - 2, y - 1)], glow[2])


@new("hero")
def _(c):
    c.poly([(-15, 1), (-14, -6), (-5, -11), (7, -11), (15, -5), (15, 1)], ink[2]).line(-14, -6, -5, -11, ink[4]).line(-5, -11, 7, -11, ink[4]).curve([(-5, -9), (-10, -3), (-4, 1)], ink[4], 2)


@new("cyber", frames=2, tpf=12)
def _(c, i):
    c.rrect(-18, 2, 36, 9, ink[1], 2).rect(-16, 3, 32, 6, blue[2])
    for x in range(-15, 15, 3):
        c.rect(x, 3 + (x * 5 + i * 2) % 4, 2, 2, glow[7 if (x // 3 + i) % 3 else 5])
    c.rect(-16, 3, 32, 1, glow[5]).rect(-22, 3, 4, 7, ink[3]).rect(18, 3, 4, 7, ink[3]).rect(20, 5, 1, 3, glow[8])


@new("tv")
def _(c):
    c.line(-1, -2, -12, -17, grey[4], 2).line(0, -2, 10, -14, grey[4], 2).disc(-12, -18, 2, grey[6]).disc(10, -15, 2, grey[6]).ball(-.5, 0, 6, 4, ink, 2, 4, 0, lambda x, y: y < 1)


@new("teapot", frames=3, tpf=16)
def _(c, i):
    c.ball(-.5, 0, 13, 5, sea, 3, 6, .3, lambda x, y: y < 2).ball(-.5, -7, 3, 3, sea, 4, 7).rect(-13, 1, 26, 2, sea[2])
    for k in range(3):
        y = -12 - k * 6 - i * 2
        c.rect(3 + (k + i) % 2 * 3, y, 2, 3, grey[7 if k == 0 else 6])


@new("fishbowl")
def _(c):
    c.ring(-.5, -10, 17, sea[6], 2, 15).ball(-.5, -8, 15, 12, water, 3, 5, .3, lambda x, y: y > -14).rect(-15, -14, 30, 1, sea[7]).rect(-10, -26, 20, 3, sea[6])
    c.ball(-2, -7, 5, 3.4, orange, 2, 5).poly([(3, -7), (8, -11), (8, -3)], orange[3]).rect(-5, -8, 1, 1, ink[1]).disc(7, -11, 1, sea[7]).rect(-10, 1, 20, 2, sand[2])
    c.curve([(-12, 2), (-13, -4), (-10, -8)], green[4])


@new("lighthouse", frames=2, tpf=30)
def _(c, i):
    c.tube(-8, -14, 16, 15, grey, 5, 7).rect(-8, -9, 16, 4, red[4]).rect(-8, -1, 16, 3, red[4]).box(-10, -17, 20, 3, ink, 3).rect(-6, -24, 12, 7, glow[2 if i else 3]).frame(-6, -24, 12, 7, ink[3]).poly([(-8, -24), (-1, -31), (7, -24)], red[3]).line(-8, -24, -1, -31, red[5])


@new("bulb", frames=2, tpf=40)
def _(c, i):
    c.ball(-.5, -13, 9, 9, gold, 4 if i else 2, 6 if i else 4).tube(-4, -5, 8, 6, grey, 2, 5).rect(-4, -3, 8, 1, grey[2]).curve([(-3, -8), (-3, -13), (0, -11), (2, -13), (2, -8)], orange[2] if i else ink[3])
    if i:
        for a, b in ((-15, -13), (14, -13), (-10, -23), (9, -23), (-1, -27)):
            c.rect(a, b, 2, 2, glow[2])


@new("propeller", frames=4, tpf=3)
def _(c, i):
    for k, (x0, x1) in enumerate(((-15, -8), (-8, -1), (-1, 7), (7, 14))):
        c.ball(-.5, 1, 15, 11, (red, gold, blue, green)[k], 3, 5, .2, lambda x, y, a=x0, b=x1: y < 1 and a <= x < b)
    brim(c, -13, 0, 26, 3, red, 3)
    w = (13, 8, 2, 8)[i]
    c.rect(-1, -14, 2, 4, grey[4]).rect(-w - 1, -15, w * 2 + 2, 2, gold[4]).rect(-w - 1, -15, w + 1, 1, gold[6])


# ---- everyday
@new("nightcap")
def _(c):
    c.poly([(-15, 1), (-10, -10), (3, -16), (17, -10), (24, 2), (18, 4), (12, -5), (14, 1)], blue[4]).line(-10, -10, 3, -16, blue[6]).line(3, -16, 17, -10, blue[6])
    for x, y in ((-7, -6), (1, -10), (8, -7), (0, -3), (15, -5)):
        c.rect(x, y, 2, 2, gold[5])
    c.rrect(-17, -2, 34, 5, grey[6], 2).rect(-15, -2, 30, 1, grey[7]).ball(22, 5, 4, 4, grey, 5, 7)


@new("beanie")
def _(c):
    dome(c, red, 2, 5, 16, 14)
    for x in range(-12, 14, 4):
        c.line(x, -1, int(x * .75), -10, red[3])
    c.rrect(-17, -3, 34, 7, red[3], 2)
    for x in range(-15, 16, 3):
        c.rect(x, -2, 1, 5, red[5])
    c.ball(-.5, -15, 5, 5, wood, 6, 8, .6)


@new("beanie_blue")
def _(c):
    dome(c, sea, 2, 5, 16, 14)
    for x in range(-14, 14, 4):
        c.rect(x, -6, 2, 2, wood[8]).rect(x + 2, -8, 2, 2, wood[8])
    c.rrect(-17, -3, 34, 7, sea[2], 2)
    for x in range(-15, 16, 3):
        c.rect(x, -2, 1, 5, sea[4])
    c.ball(-.5, -15, 5, 5, wood, 6, 8, .6)


@new("rainhood")
def _(c):
    c.ball(-.5, 4, 20, 17, gold, 2, 5, .4, lambda x, y: y < 4 and not (-14 <= x <= 13 and y > 1)).rect(-14, 1, 28, 1, gold[2]).rect(-20, 4, 6, 16, gold[4]).rect(14, 4, 6, 16, gold[3]).rect(-20, 4, 1, 16, gold[5])


@new("cap")
def _(c):
    dome(c, red, 2, 5, 15, 12)
    c.rect(-1, -10, 1, 11, red[3]).rect(-2, -12, 3, 2, red[5]).poly([(-14, 0), (10, 0), (23, 2), (22, 4), (-14, 3)], red[3]).rect(-14, 0, 26, 1, red[5]).disc(-6, -5, 3, wood[8]).rect(-7, -6, 2, 2, crab[3])


@new("cap_back")
def _(c):
    dome(c, sea, 2, 5, 15, 12)
    c.rect(-6, -5, 12, 5, sea[1]).rect(-5, 0, 10, 2, grey[5]).rrect(-16, 1, 32, 3, sea[3], 1)


@new("sweatband")
def _(c):
    c.rrect(-17, -1, 34, 5, grey[6], 1).rect(-16, 0, 32, 1, red[4]).rect(-16, 2, 32, 1, blue[4])


@new("party")
def _(c):
    c.poly([(-9, 1), (-1, -24), (8, 1)], mint[2]).line(-9, 1, -1, -24, mint[4])
    for y, k in ((-3, pink), (-9, gold), (-15, pink)):
        w = (y + 24) // 3
        c.line(-w, y, w - 1, y - 2, k[3], 2)
    c.ball(-1, -25, 4, 4, gold, 3, 6).rect(-9, 0, 18, 2, mint[1])


@new("cake", frames=2, tpf=14)
def _(c, i):
    c.tube(-14, -8, 28, 10, wood, 5, 8).rect(-14, -8, 28, 3, pink[4]).rect(-14, -3, 28, 1, pink[2])
    for x in range(-13, 13, 5):
        c.rect(x, -5, 2, 2, pink[4])
    c.tube(-9, -16, 18, 8, wood, 5, 8).rect(-9, -16, 18, 3, pink[4])
    for x in (-6, 0, 5):
        c.rect(x, -22, 2, 6, blue[5]).rect(x, -25 + (i ^ (x == 0)), 2, 3, glow[2]).set(x, -26 + (i ^ (x == 0)), glow[1])


@new("snowpile")
def _(c):
    c.ball(-.5, 1, 16, 7, blue, 6, 7, .3, lambda x, y: y < 2).ball(4, -5, 8, 5, blue, 6, 7, .3).dither(-15, 0, 30, 2, blue[6], 8)


@new("bird", frames=2, tpf=40)
def _(c, i):
    c.ball(-.5, -4, 7, 6 - i * .5, gold, 3, 5).ball(3, -10 + i, 5, 4.6, gold, 3, 5).rect(5, -11 + i, 1, 2, ink[1]).poly([(7, -10 + i), (11, -9 + i), (7, -8 + i)], orange[2]).poly([(-6, -5), (-12, -8), (-8, -2)], gold[2]).rect(-3, 1, 2, 2, orange[2]).rect(2, 1, 2, 2, orange[2])


@new("kitten", frames=2, tpf=40)
def _(c, i):
    c.ball(-3, -4, 11, 6, grey, 3, 5).ball(7, -8, 6, 5.4, grey, 3, 5).poly([(2, -11), (3, -17), (6, -12)], grey[4]).poly([(8, -12), (11, -17), (12, -11)], grey[4]).rect(5, -8, 2, 1, ink[1]).rect(9, -8, 2, 1, ink[1]).set(8, -6, pink[3]).curve([(-13, -4), (-18, -8 - i * 2), (-15, -13 - i * 2)], grey[4], 3)


@new("cone")
def _(c):
    c.poly([(-13, 0), (-3, -28), (2, -28), (12, 0)], orange[2]).line(-13, 0, -3, -28, orange[4]).poly([(-9, -10), (-6, -17), (5, -17), (8, -10)], grey[7]).rrect(-20, 0, 40, 4, orange[1], 1).rect(-18, 0, 36, 1, orange[3])


@new("bucket")
def _(c):
    c.poly([(-17, 3), (-13, -19), (12, -19), (16, 3)], sea[4]).line(-17, 3, -13, -19, sea[6]).rect(-13, -19, 26, 2, sea[2]).rect(-17, 1, 34, 2, sea[2]).dither(4, -16, 10, 16, sea[3], 8).curve([(-15, -3), (0, 7), (14, -3)], grey[4])


@new("pot")
def _(c):
    c.tube(-15, -11, 30, 12, grey, 2, 5).rect(-17, 0, 34, 3, grey[4]).rect(-17, 0, 34, 1, grey[6]).rect(-24, -8, 8, 3, ink[2]).rect(16, -8, 8, 3, ink[2]).rect(-15, -11, 30, 1, grey[6])


@new("paperboat")
def _(c):
    c.poly([(-24, -6), (-1, -21), (22, -6), (14, 2), (-15, 2)], grey[6]).poly([(-1, -21), (-13, -5), (11, -5)], grey[7]).line(-24, -6, 22, -6, grey[4]).line(-1, -21, -1, -6, grey[5]).dither(0, -5, 20, 7, grey[5], 8)


@new("bow_red")
def _(c):
    c.poly([(2, -4), (-7, -10), (-8, 1)], red[4]).poly([(4, -4), (13, -10), (14, 1)], red[4]).line(2, -4, -7, -10, red[6]).line(4, -4, 13, -10, red[5]).rrect(0, -7, 6, 6, red[3], 1).rect(1, -6, 2, 2, red[6])


@new("clip")
def _(c):
    c.line(6, 0, 14, -4, gold[4], 2)
    flower(c, 9, -1, bloom, 4)


@new("curls")
def _(c):
    for x, y, r in ((-14, -2, 6), (13, -2, 6), (-7, -7, 7), (6, -7, 7), (-.5, -10, 7), (-18, 5, 5), (17, 5, 5)):
        c.ball(x, y, r, r, wood, 1, 4, .7, lambda a, b: b < 3 or abs(a + .5) > 15)


@new("bun")
def _(c):
    c.ball(-.5, -9, 7, 6, ink, 1, 4, .4).ball(-.5, 1, 17, 6, ink, 1, 3, .4, lambda x, y: y < 2).line(-10, -13, 9, -6, gold[4], 2).disc(-11, -14, 2, red[4]).rect(-6, -5, 12, 2, red[3])


@new("satellite", frames=2, tpf=30)
def _(c, i):
    c.rect(-1, -8, 2, 9, grey[3]).ball(2, -14, 10, 8, grey, 4, 7, .3, lambda x, y: x + y < -9).line(4, -12, 10, -19, grey[4]).disc(10, -20, 1.6, glow[0] if i else red[3])


@new("chip", frames=2, tpf=20)
def _(c, i):
    for x in range(-12, 13, 6):
        c.rect(x, -5, 2, 6, gold[4]).rect(x, -7 - (x // 6 + i) % 2 * 3, 2, 2, glow[5 if (x // 6 + i) % 2 else 2])


@new("snowhat")
def _(c):
    c.tube(-10, -18, 20, 17, ink, 1, 4).rect(-10, -6, 20, 4, red[3]).rect(-10, -18, 20, 1, ink[5])
    brim(c, -17, -1, 34, 3, ink, 2)
    c.disc(8, -5, 1.6, red[4]).poly([(8, -6), (14, -11), (16, -6), (11, -4)], green[4]).disc(11, -4, 1, red[5])


@new("gingerbow")
def _(c):
    c.curve([(-14, 2), (-9, -1), (-4, 2), (1, -1), (6, 2), (12, -1)], grey[7], 2)


@new("icecrown")
def _(c):
    for x, h in ((-12, 9), (-6, 15), (0, 21), (6, 15), (12, 9)):
        c.poly([(x - 3, 1), (x, -h), (x + 3, 1)], blue[6]).line(x - 3, 0, x, -h, blue[7]).line(x, -h, x + 3, 0, blue[5])
    c.rect(-15, 0, 30, 3, blue[5]).rect(-15, 0, 30, 1, blue[7])


@new("flamehair", frames=3, tpf=6)
def _(c, i):
    for k, x in enumerate((-12, -6, 0, 6, 12)):
        h = 12 + (k * 7 + i * 5) % 9 - abs(x) // 3
        c.poly([(x - 5, 2), (x + (i + k) % 3 - 1, -h), (x + 5, 2)], glow[0]).poly([(x - 3, 2), (x + (i + k) % 3 - 1, -h + 6), (x + 3, 2)], glow[1]).poly([(x - 1, 2), (x, -h + 11), (x + 2, 2)], glow[2])
