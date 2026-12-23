"""What Clawd wears on his body, face and back. (0, 0) is the ground between his feet; his body spans x -16..15, y -32..-9, his eyes are
4 x 4 pixels at (-12, -28) and (8, -28), his legs reach from y = -8 to the ground. The game stretches suits together with the body.
Sheets: "suits" (s_*, in front of the body), "backs" (b_*, behind it), "faces" (f_*, glasses and beards), "necks" (n_*)."""
from px import *

SUITS, BACKS, FACES, NECKS = Sheet("suits"), Sheet("backs"), Sheet("faces"), Sheet("necks")


def part(sheet, letter):
    def new(name, frames=1, tpf=8, **meta):
        def deco(f):
            fs = []
            for i in range(frames):
                c = Canvas(136, 104, 0, (68, 80))
                f(c, i) if frames > 1 else f(c)
                fs.append(c)
            sheet.add(letter + "_" + name, fs, tpf=tpf, **meta)
            return f
        return deco
    return new


suit, back, face, neck = part(SUITS, "s"), part(BACKS, "b"), part(FACES, "f"), part(NECKS, "n")
L, T, R, B = -16, -32, 15, -9


def cloth(c, ramp, k, y=-20, h=None):
    """Cloth over the lower part of the body, light on top and left, dark below."""
    h = h or -8 - y
    c.rect(L, y, 32, h, ramp[k]).rect(L, y, 32, 1, ramp[k + 1]).rect(L, y + 1, 1, h - 2, ramp[k + 1]).rect(R, y + 1, 1, h - 1, ramp[k - 1]).rect(L, y + h - 1, 32, 1, ramp[k - 1])
    return c


def full(c, ramp, k):
    return cloth(c, ramp, k, T)


def window(c):
    """Leaves his face free."""
    c.rect(-13, -29, 26, 11, 0).rect(-14, -28, 1, 9, 0).rect(13, -28, 1, 9, 0)
    return c


def kigu(ramp, k, belly=None, bk=0):
    """An animal suit with a hole for the face."""
    def f(c):
        full(c, ramp, k)
        c.rect(-14, -30, 28, 1, ramp[k - 1]).rect(-15, -29, 1, 11, ramp[k - 1]).rect(-14, -18, 28, 1, ramp[k + 1])
        window(c)
        if belly:
            c.rrect(-8, -17, 16, 9, belly[bk], 3).rect(-6, -17, 12, 1, belly[bk + 1])
        return c
    return f


def buttons(c, x, ys, col, light):
    for y in ys:
        c.rect(x, y, 2, 2, col).set(x, y, light)
    return c


def stripes(c, y0, y1, step, col, h=1, x=L, w=32):
    for y in range(y0, y1, step):
        c.rect(x, y, w, h, col)
    return c


# ---- animal suits
for _n, _r, _k, _b, _bk in (("cat", ink, 3, grey, 5), ("fox", orange, 2, wood, 7), ("shiba", orange, 3, wood, 7), ("bear", wood, 3, wood, 5), ("koala", grey, 3, grey, 5), ("pig", pink, 3, pink, 4), ("bunny", grey, 6, pink, 4), ("mouse", grey, 4, grey, 6),
                         ("dog", wood, 4, wood, 7), ("wolf", grey, 3, grey, 5), ("frog", green, 4, green, 6), ("chick", gold, 4, gold, 5), ("duck", gold, 4, gold, 5), ("dragon", red, 3, gold, 4), ("dino", green, 4, gold, 5), ("shark", blue, 4, grey, 6),
                         ("lion", gold, 3, gold, 5), ("hedgehog", wood, 3, wood, 6), ("octopus", purple, 3, purple, 5), ("whale", blue, 3, blue, 6), ("snail", sand, 3, sand, 4), ("lobster", red, 3, red, 5), ("unicorn", grey, 6, pink, 5), ("butterfly", purple, 3, pink, 4)):
    suit(_n)(kigu(_r, _k, _b, _bk))


@suit("panda")
def _(c):
    full(c, grey, 6)
    window(c).rect(L, -17, 32, 5, ink[2]).rect(-13, -30, 7, 4, ink[2]).rect(6, -30, 7, 4, ink[2]).rrect(-7, -13, 14, 5, grey[7], 1)


@suit("tiger")
def _(c):
    kigu(orange, 3, wood, 7)(c)
    for y in (-30, -25, -20, -15, -11):
        c.poly([(L, y), (-11, y + 1), (L, y + 2)], ink[2]).poly([(R, y), (10, y + 1), (R, y + 2)], ink[2])
    window(c).rect(-3, -32, 2, 3, ink[2]).rect(1, -32, 2, 3, ink[2])


@suit("cow")
def _(c):
    kigu(grey, 6, pink, 4)(c)
    for x, y, w, h in ((-16, -20, 6, 6), (9, -14, 7, 6), (-9, -32, 9, 3), (11, -27, 5, 5)):
        c.rrect(x, y, w, h, ink[2], 1)
    window(c)


@suit("penguin")
def _(c):
    full(c, ink, 2)
    c.ball(-.5, -13, 13, 12, grey, 5, 7, .2, lambda x, y: y < -8).rect(L, -32, 32, 4, ink[2]).rect(-14, -32, 28, 1, ink[4])
    c.rect(-13, -29, 11, 10, 0).rect(2, -29, 11, 10, 0).rect(-2, -26, 4, 7, 0).poly([(-3, -21), (2, -21), (0, -18), (-1, -18)], orange[3])


@suit("sheep")
def _(c):
    full(c, wood, 7)
    for i in range(46):
        x, y = L + 2 + int(hashed(i, 1) * 29), -31 + int(hashed(i, 2) * 21)
        c.curve([(x, y), (x + 2, y - 1), (x + 3, y + 1)], wood[6 if i % 3 else 8])
    window(c)


@suit("ladybug")
def _(c):
    full(c, red, 4)
    c.rect(-1, -18, 2, 10, ink[1])
    for x, y in ((-13, -15), (-7, -12), (7, -15), (11, -11), (-13, -31), (10, -31)):
        c.rrect(x, y, 4, 4, ink[1], 1)
    window(c)


@suit("bee")
def _(c):
    full(c, gold, 4)
    for y in (-30, -23, -16, -10):
        c.rect(L, y, 32, 3, ink[2])
    window(c)


# ---- food: he is the food, the eyes look out of it
@suit("toast")
def _(c):
    c.rrect(-19, -37, 38, 30, wood[3], 3).rrect(-18, -36, 36, 28, wood[4], 3).rrect(-16, -34, 32, 25, wood[7], 2).speckle(-15, -33, 30, 23, wood[6], .06, 3).rect(-15, -34, 30, 1, wood[8])
    c.rrect(2, -18, 9, 7, gold[4], 1).rect(3, -18, 7, 1, gold[6]).rect(3, -11, 3, 2, gold[4])


@suit("sushi")
def _(c):
    c.rrect(-17, -31, 34, 23, grey[6], 3)
    for i in range(60):
        c.rect(-16 + int(hashed(i, 7) * 31), -30 + int(hashed(i, 8) * 21), 2, 1, grey[7 if i % 2 else 5])
    c.rrect(-21, -39, 42, 10, orange[3], 4).rect(-18, -39, 36, 1, orange[5])
    for x in range(-18, 19, 7):
        c.line(x, -31, x + 5, -39, orange[5])
    c.rect(-5, -39, 10, 31, ink[2]).rect(-5, -39, 1, 31, ink[3]).rect(4, -39, 1, 31, ink[1])


@suit("burger")
def _(c):
    c.rrect(-19, -32, 38, 14, orange[3], 2).rect(-19, -19, 38, 2, orange[2])
    for i, x in enumerate(range(-20, 19, 4)):
        c.rect(x, -17, 4, 2 + i % 2, green[5]).rect(x, -17, 4, 1, green[6])
    c.rect(-19, -14, 38, 1, red[4]).rrect(-19, -13, 38, 4, wood[2], 1).rect(-18, -13, 36, 1, wood[3]).poly([(-14, -13), (0, -13), (-7, -9)], gold[4]).rrect(-19, -9, 38, 5, orange[3], 2).rect(-18, -9, 36, 1, orange[4])


@suit("icecream")
def _(c):
    c.poly([(-17, -32), (16, -32), (12, -8), (-13, -8)], orange[3])
    for i in range(-20, 30, 6):
        c.line(i, -32, i - 12, -8, orange[2]).line(i - 12, -32, i, -8, orange[2])
    for y in range(-32, -7):
        for x in list(range(-24, -16 + (y + 32) // 6)) + list(range(16 - (y + 32) // 6, 24)):
            c.set(x, y, 0)
    c.rect(-17, -32, 34, 2, orange[4])


@suit("strawberry")
def _(c):
    c.poly([(-18, -30), (-14, -33), (13, -33), (17, -30), (17, -19), (8, -8), (-9, -8), (-18, -19)], red[4]).line(-14, -33, 13, -33, red[6]).dither(6, -30, 12, 22, red[3], 8)
    for x, y in ((-14, -20), (-5, -17), (4, -20), (12, -18), (-9, -12), (0, -12), (7, -13), (-1, -29), (14, -27), (-16, -26)):
        c.rect(x, y, 1, 2, gold[5])


@suit("melon")
def _(c):
    c.poly([(-22, -31), (21, -31), (16, -16), (7, -8), (-8, -8), (-17, -16)], green[3]).poly([(-20, -31), (19, -31), (14, -17), (6, -10), (-7, -10), (-15, -17)], green[6]).poly([(-18, -31), (17, -31), (12, -18), (5, -12), (-6, -12), (-13, -18)], red[4])
    c.rect(-18, -31, 36, 1, red[6])
    for x, y in ((-3, -26), (3, -19), (-8, -20), (13, -28), (-15, -29), (-2, -15)):
        c.rect(x, y, 1, 2, ink[1])


@suit("pineapple")
def _(c):
    c.rrect(-18, -33, 36, 26, gold[3], 4)
    for i in range(-40, 40, 7):
        c.line(i, -33, i + 25, -8, gold[1]).line(i, -33, i - 25, -8, gold[1])
    for i in range(-40, 40, 7):
        for y in range(-33, -8, 7):
            c.set(i, y + 3, gold[5])
    for y in range(-34, -6):
        for x in list(range(-68, -18)) + list(range(18, 68)):
            c.set(x, y, 0)
    c.rrect(-13, -29, 26, 9, gold[4], 1)


@suit("avocado")
def _(c):
    c.poly([(-13, -34), (12, -34), (18, -24), (19, -12), (13, -7), (-14, -7), (-20, -12), (-19, -24)], green[2]).poly([(-12, -33), (11, -33), (16, -23), (17, -12), (12, -9), (-13, -9), (-18, -12), (-17, -23)], green[5]).poly([(-10, -31), (9, -31), (14, -22), (14, -13), (10, -10), (-11, -10), (-15, -13), (-15, -22)], green[6])
    c.ball(-.5, -14, 7, 5.6, wood, 2, 5, .4)


@suit("friedegg")
def _(c):
    c.poly([(-24, -20), (-20, -31), (-8, -35), (6, -33), (18, -36), (24, -25), (21, -13), (12, -7), (-4, -9), (-16, -6), (-23, -12)], grey[6]).poly([(-22, -20), (-18, -30), (-8, -33), (6, -31), (17, -34), (22, -25), (19, -14), (11, -9), (-4, -11), (-15, -8), (-21, -13)], grey[7])
    c.ball(-.5, -15, 9, 7, gold, 3, 5, .3).rect(-5, -19, 3, 2, gold[6])


@suit("mushroom")
def _(c):
    c.rrect(-14, -32, 28, 24, wood[7], 2).rect(-14, -32, 28, 3, wood[5]).rect(11, -30, 3, 21, wood[6]).rect(-13, -29, 1, 19, wood[8]).rect(-12, -10, 24, 2, wood[5]).rect(L, -32, 2, 24, 0).rect(14, -32, 2, 24, 0)


@suit("cupcake")
def _(c):
    c.poly([(-18, -20), (17, -20), (13, -8), (-14, -8)], sea[4])
    for x in range(-15, 17, 5):
        c.line(x, -20, int(x * .8), -8, sea[2]).line(x + 1, -20, int(x * .8) + 1, -8, sea[6])
    c.rect(-18, -32, 36, 12, pink[4]).rect(-18, -22, 36, 2, pink[3])


@suit("bubbletea")
def _(c):
    c.poly([(-18, -33), (17, -33), (14, -7), (-15, -7)], wood[5]).rect(-17, -33, 34, 3, wood[7]).dither(-17, -30, 34, 5, wood[6], 8).line(-18, -33, -15, -7, wood[7]).line(17, -33, 14, -7, wood[3])
    for x, y in ((-12, -10), (-7, -11), (-2, -10), (3, -11), (8, -10), (-10, -14), (-4, -15), (5, -15), (10, -14), (0, -13)):
        c.disc(x, y, 1.6, ink[2]).set(x - 1, y - 1, ink[4])


@suit("onigiri")
def _(c):
    c.poly([(-7, -39), (6, -39), (20, -12), (17, -7), (-18, -7), (-21, -12)], grey[6]).line(-7, -39, 6, -39, grey[7]).line(-7, -39, -21, -12, grey[7])
    for i in range(50):
        x, y = -19 + int(hashed(i, 3) * 37), -36 + int(hashed(i, 4) * 27)
        if c.get(x, y) and c.get(x + 1, y):
            c.rect(x, y, 2, 1, grey[5 if i % 2 else 7])
    c.rect(-9, -18, 18, 11, ink[2]).rect(-9, -18, 18, 1, ink[4])


@suit("bao")
def _(c):
    c.ball(-.5, -18, 21, 13, wood, 5, 8, .4, lambda x, y: y < -6)
    for x in range(-15, 16, 5):
        c.curve([(int(x * 1.1), -20), (int(x * .8), -28), (int(x * .15), -34)], wood[5])
    c.ball(-.5, -33, 5, 4, wood, 5, 8, .3).rect(-1, -36, 2, 2, wood[4])


@suit("pudding")
def _(c):
    c.poly([(-15, -33), (14, -33), (18, -7), (-19, -7)], gold[4]).line(-15, -33, -19, -7, gold[6]).line(14, -33, 18, -7, gold[2]).dither(8, -30, 10, 23, gold[3], 8).rect(-19, -8, 38, 1, gold[2])


@suit("cactus")
def _(c):
    c.rrect(-17, -33, 34, 26, green[4], 4)
    for x in range(-13, 15, 5):
        c.rect(x, -32, 1, 24, green[2]).rect(x + 1, -31, 1, 22, green[5])
    for x in range(-15, 15, 5):
        for y in range(-30 + x % 3, -9, 6):
            c.set(x, y, wood[8])


@suit("sunflower")
def _(c):
    c.rrect(-16, -32, 32, 16, wood[2], 2)
    for i in range(46):
        c.set(-14 + int(hashed(i, 1) * 28), -31 + int(hashed(i, 2) * 14), wood[4 if i % 3 else 1])
    c.rect(-16, -16, 32, 8, green[4]).rect(-16, -16, 32, 1, green[6]).poly([(-14, -9), (-24, -17), (-12, -14)], green[5]).poly([(13, -9), (23, -17), (11, -14)], green[4])


@suit("sapling")
def _(c):
    cloth(c, earth, 3, -16).speckle(-15, -15, 30, 6, earth[2], .12, 1).speckle(-15, -15, 30, 6, earth[5], .05, 2)
    c.rect(-18, -17, 36, 3, orange[2]).rect(-18, -17, 36, 1, orange[4])


# ---- work clothes
@suit("chef")
def _(c):
    cloth(c, grey, 6, -20).line(-1, -20, -4, -9, grey[4]).poly([(-6, -20), (-1, -15), (4, -20)], red[4])
    buttons(c, 2, (-18, -14, -11), ink[2], ink[4])
    buttons(c, 8, (-18, -14, -11), ink[2], ink[4])


@suit("overalls")
def _(c):
    cloth(c, red, 4, -20)
    stripes(c, -18, -9, 4, red[6])
    for x in range(-13, 15, 5):
        c.rect(x, -20, 1, 11, red[2])
    c.rect(-9, -18, 18, 10, blue[3]).rect(-9, -18, 18, 1, blue[5]).rect(L, -13, 32, 5, blue[3]).rect(L, -13, 7, 1, blue[5]).rect(9, -13, 7, 1, blue[5]).rect(-9, -20, 3, 4, blue[3]).rect(6, -20, 3, 4, blue[3]).rect(-8, -17, 1, 1, gold[5]).rect(7, -17, 1, 1, gold[5]).frame(-4, -15, 8, 5, blue[2])


@suit("vest")
def _(c):
    cloth(c, orange, 2, -20).rect(-4, -20, 8, 12, 0).rect(-12, -20, 3, 12, glow[3]).rect(9, -20, 3, 12, glow[3]).rect(L, -13, 12, 2, glow[3]).rect(4, -13, 12, 2, glow[3])


@suit("trench")
def _(c):
    cloth(c, sand, 1, -21).poly([(-9, -21), (-1, -13), (8, -21)], grey[6]).line(-9, -21, -1, -13, sand[0], 2).line(8, -21, 0, -13, sand[0], 2).poly([(-9, -21), (-13, -19), (-5, -14)], sand[2]).poly([(8, -21), (12, -19), (4, -14)], sand[2]).rect(L, -12, 32, 2, earth[2]).rect(-2, -12, 4, 2, gold[4])
    buttons(c, -7, (-16,), earth[2], earth[4])
    buttons(c, 6, (-16,), earth[2], earth[4])


@suit("space")
def _(c):
    cloth(c, grey, 6, -18).rect(L, -13, 32, 2, grey[4]).box(-6, -16, 12, 7, blue, 4).rect(-4, -14, 2, 2, glow[0]).rect(-1, -14, 2, 2, glow[2]).rect(2, -14, 2, 2, glow[4]).rect(-4, -11, 8, 1, grey[6]).rect(-14, -17, 5, 3, orange[2]).rect(9, -17, 5, 3, red[4]).rect(9, -16, 5, 1, grey[7])


@suit("diver")
def _(c):
    cloth(c, sand, 1, -14).box(-7, -13, 14, 5, gold, 3).rect(L, -14, 32, 2, gold[2])
    buttons(c, -4, (-12,), gold[5], gold[6])
    buttons(c, 3, (-12,), gold[5], gold[6])


@suit("post")
def _(c):
    cloth(c, green, 3, -20).poly([(-5, -20), (-1, -15), (4, -20)], grey[6]).rect(-1, -18, 2, 5, ink[2])
    buttons(c, -1, (-13, -10), gold[5], gold[6])
    c.line(-15, -20, 9, -10, wood[2], 2).box(5, -15, 12, 8, wood, 3).rect(5, -15, 12, 3, wood[2]).rect(10, -12, 2, 2, gold[5])


@suit("smock")
def _(c):
    cloth(c, wood, 7, -20)
    for x, y, r in ((-12, -16, red), (-5, -12, blue), (6, -17, gold), (10, -11, green), (1, -14, pink), (-10, -11, sea)):
        c.rrect(x, y, 4, 3, r[4], 1).set(x + 1, y + 3, r[4])
    c.rect(-6, -20, 2, 3, wood[5]).rect(4, -20, 2, 3, wood[5])


@suit("hoodie")
def _(c):
    cloth(c, sea, 3, -20).curve([(-13, -21), (-6, -16), (0, -15), (6, -16), (12, -21)], sea[2], 3).curve([(-13, -22), (-6, -17), (0, -16), (6, -17), (12, -22)], sea[5]).rect(-4, -15, 1, 5, wood[8]).rect(3, -15, 1, 5, wood[8]).rrect(-9, -13, 18, 5, sea[2], 2)


@suit("hoodie_red")
def _(c):
    cloth(c, red, 3, -20).curve([(-13, -21), (-6, -16), (0, -15), (6, -16), (12, -21)], red[2], 3).curve([(-13, -22), (-6, -17), (0, -16), (6, -17), (12, -22)], red[5]).rect(-4, -15, 1, 5, wood[8]).rect(3, -15, 1, 5, wood[8]).text(-5, -13, "404", wood[8])


@suit("gown")
def _(c):
    cloth(c, ink, 2, -21).poly([(-6, -21), (-1, -12), (5, -21)], grey[6]).line(-7, -21, -1, -11, gold[4], 2).line(6, -21, 0, -11, gold[4], 2).rect(-1, -18, 2, 5, red[4])


@suit("tux")
def _(c):
    cloth(c, ink, 2, -21).poly([(-7, -21), (-1, -9), (6, -21)], grey[7]).line(-8, -21, -1, -9, ink[4]).line(7, -21, 0, -9, ink[4])
    buttons(c, -1, (-15, -12), ink[2], ink[3])
    c.poly([(-6, -21), (-1, -19), (-6, -16)], ink[1]).poly([(5, -21), (0, -19), (5, -16)], ink[1]).rect(-1, -20, 2, 3, ink[3]).rect(8, -17, 4, 2, red[4])


@suit("office")
def _(c):
    cloth(c, blue, 2, -21).poly([(-7, -21), (-1, -10), (6, -21)], grey[7]).line(-8, -21, -1, -9, blue[4]).line(7, -21, 0, -9, blue[4]).poly([(-2, -20), (1, -20), (2, -12), (0, -9), (-3, -12)], red[4]).rect(-2, -20, 4, 2, red[3]).rect(8, -17, 4, 1, grey[6])


@suit("labcoat")
def _(c):
    cloth(c, grey, 6, -21).rect(-4, -21, 8, 13, sea[4]).line(-5, -21, -4, -9, grey[4]).line(4, -21, 3, -9, grey[4]).rect(8, -14, 6, 4, grey[5]).rect(9, -17, 1, 4, blue[4]).rect(11, -17, 1, 4, red[4]).rect(-13, -14, 6, 4, grey[5])


@suit("fire")
def _(c):
    cloth(c, red, 3, -20)
    for y in (-16, -11):
        c.rect(L, y, 32, 3, gold[4]).rect(L, y + 1, 32, 1, grey[7])
    c.rect(-1, -20, 2, 12, ink[2])
    buttons(c, 3, (-18, -13), grey[5], grey[7])


@suit("conductor")
def _(c):
    cloth(c, blue, 2, -20)
    for x in range(-13, 15, 4):
        c.rect(x, -20, 1, 11, blue[4])
    c.rect(-1, -20, 2, 12, blue[1])
    for y in (-18, -14, -10):
        c.rect(-5, y, 2, 2, gold[5]).rect(4, y, 2, 2, gold[5])
    c.curve([(4, -14), (8, -11), (13, -13)], gold[4]).disc(13, -13, 1.6, gold[5])


@suit("bomber")
def _(c):
    cloth(c, wood, 3, -20).rect(-1, -20, 2, 12, wood[1]).rect(L, -10, 32, 2, wood[2])
    for x in range(-15, 16, 3):
        c.ball(x, -20, 2.6, 2.4, wood, 6, 8, .4)
    c.box(-13, -15, 8, 4, blue, 3).rect(-10, -14, 2, 2, gold[5])


@suit("sailor")
def _(c):
    cloth(c, grey, 6, -20).poly([(-15, -20), (14, -20), (6, -13), (-7, -13)], blue[3]).poly([(-6, -20), (5, -20), (0, -14), (-1, -14)], grey[7]).line(-14, -19, -7, -14, grey[7]).line(13, -19, 6, -14, grey[7]).poly([(-1, -15), (-6, -11), (-2, -9)], red[4]).poly([(0, -15), (5, -11), (1, -9)], red[4]).rect(-1, -16, 2, 3, red[5])


@suit("captain")
def _(c):
    cloth(c, blue, 1, -21).poly([(-7, -21), (-1, -13), (6, -21)], grey[7]).rect(-1, -20, 2, 6, ink[2]).rect(L, -21, 6, 3, gold[4]).rect(10, -21, 6, 3, gold[4])
    for y in (-16, -12):
        c.rect(-7, y, 2, 2, gold[5]).rect(5, y, 2, 2, gold[5])


@suit("apron")
def _(c):
    cloth(c, green, 2, -17).rect(-10, -20, 2, 4, green[2]).rect(8, -20, 2, 4, green[2]).rect(-10, -20, 20, 3, green[3]).disc(-.5, -13, 3, wood[7]).rect(-2, -14, 3, 3, wood[2]).set(1, -13, wood[2])


@suit("waiter")
def _(c):
    cloth(c, grey, 7, -21).rect(L, -18, 11, 10, ink[2]).rect(5, -18, 11, 10, ink[2]).line(-6, -18, -3, -9, ink[4]).line(5, -18, 2, -9, ink[4]).poly([(-6, -21), (-1, -19), (-6, -16)], red[3]).poly([(5, -21), (0, -19), (5, -16)], red[3]).rect(-1, -20, 2, 3, red[5])


@suit("magician")
def _(c):
    cloth(c, purple, 1, -21).poly([(-6, -21), (-1, -11), (5, -21)], grey[7]).line(-7, -21, -1, -10, pink[3]).line(6, -21, 0, -10, pink[3]).rect(8, -18, 4, 3, grey[7]).set(9, -19, grey[7])
    buttons(c, -1, (-15,), pink[2], pink[4])


@suit("clown")
def _(c):
    cloth(c, gold, 4, -20).rect(0, -20, 16, 12, sea[4])
    for x, y, k in ((-12, -16, red), (-5, -12, blue), (5, -16, pink), (11, -12, gold)):
        c.disc(x, y, 2, k[4])
    for i, x in enumerate(range(-15, 16, 5)):
        c.ball(x, -20, 3.4, 3, (pink, mint, orange)[i % 3], 2, 4)
    buttons(c, -1, (-16, -12), red[4], red[6])


@suit("photo")
def _(c):
    cloth(c, earth, 4, -20).rect(-4, -20, 8, 12, grey[6]).box(-14, -14, 8, 5, earth, 3).box(6, -14, 8, 5, earth, 3).box(-13, -19, 6, 3, earth, 3)


@suit("robe_pajama")
def _(c):
    cloth(c, blue, 5, -20)
    for x, y in ((-12, -17), (-5, -12), (7, -17), (11, -12), (-14, -11), (2, -11)):
        c.disc(x, y, 1.4, gold[5]).set(x + 1, y - 1, blue[5])
    c.rect(-1, -20, 1, 12, blue[3]).poly([(-6, -20), (-1, -16), (4, -20)], blue[6])
    buttons(c, 1, (-16, -12), wood[8], grey[7])


@suit("raincoat")
def _(c):
    cloth(c, gold, 4, -19).rect(-1, -19, 2, 11, gold[2]).rect(-12, -13, 7, 1, gold[2]).rect(5, -13, 7, 1, gold[2])
    buttons(c, 2, (-17, -13, -10), ink[2], ink[4])


@suit("sweater")
def _(c):
    cloth(c, red, 3, -19)
    for x in range(-14, 15, 4):
        c.rect(x, -16, 2, 2, wood[8]).rect(x + 2, -14, 2, 2, wood[8]).rect(x, -11, 1, 1, green[5])
    c.rect(-8, -19, 16, 2, red[5])


@suit("track")
def _(c):
    cloth(c, sea, 3, -20).rect(-1, -20, 2, 12, wood[8]).rect(-14, -20, 2, 12, wood[8]).rect(12, -20, 2, 12, wood[8]).rect(-6, -20, 12, 2, sea[5]).text(4, -15, "7", gold[5])


@suit("uniform")
def _(c):
    cloth(c, grey, 6, -20).poly([(-9, -20), (8, -20), (2, -14), (-3, -14)], blue[4]).poly([(-1, -15), (-5, -10), (-1, -11)], red[4]).poly([(0, -15), (4, -10), (0, -11)], red[4]).rect(L, -10, 32, 2, blue[3])


@suit("jersey")
def _(c):
    cloth(c, red, 4, -20)
    for x in range(-16, 16, 8):
        c.rect(x, -20, 4, 12, wood[8])
    c.text(-3, -16, "10", ink[2]).rect(-6, -20, 12, 1, red[2])


@suit("boxer")
def _(c):
    cloth(c, blue, 3, -14).rect(L, -14, 32, 3, gold[4]).rect(L, -14, 32, 1, gold[6]).rect(-4, -14, 8, 3, red[4])


@suit("leather")
def _(c):
    cloth(c, ink, 2, -21).poly([(-5, -21), (-1, -9), (4, -21)], grey[6]).line(-6, -21, -2, -9, grey[5]).poly([(-12, -21), (-5, -21), (-4, -14)], ink[3]).poly([(11, -21), (4, -21), (3, -14)], ink[3])
    for x, y in ((-13, -17), (-13, -14), (12, -17), (12, -14), (-10, -11), (9, -11)):
        c.rect(x, y, 1, 1, grey[7])


@suit("idol")
def _(c):
    cloth(c, pink, 3, -20)
    for x in range(-16, 16, 6):
        c.poly([(x, -13), (x + 3, -7), (x + 6, -13)], pink[4]).line(x, -13, x + 3, -7, pink[5])
    c.rect(L, -14, 32, 2, grey[7]).rect(-3, -20, 6, 6, grey[7]).disc(-.5, -17, 1.6, gold[5]).rect(-13, -18, 2, 2, gold[5]).rect(11, -18, 2, 2, gold[5])


# ---- old times
@suit("armor")
def _(c):
    cloth(c, grey, 4, -20).rect(-1, -20, 2, 12, grey[6]).curve([(-14, -14), (0, -11), (13, -14)], grey[2])
    for x in (-13, -6, 5, 11):
        c.set(x, -18, grey[7]).set(x, -10, grey[7])
    c.poly([(-5, -17), (4, -17), (4, -13), (0, -10), (-5, -13)], red[4]).rect(-1, -16, 1, 5, gold[5]).rect(-3, -15, 5, 1, gold[5])


@suit("robin")
def _(c):
    cloth(c, green, 3, -20).poly([(-5, -20), (-1, -14), (4, -20)], wood[6]).line(-4, -18, 2, -15, wood[2]).line(3, -18, -3, -15, wood[2]).rect(L, -12, 32, 2, wood[2]).rect(-2, -12, 4, 2, gold[4])
    for x in range(-15, 16, 5):
        c.poly([(x - 2, -9), (x, -6), (x + 2, -9)], green[3])


@suit("samurai")
def _(c):
    cloth(c, blue, 1, -20)
    for y in (-19, -15, -11):
        c.rect(-14, y, 28, 3, red[3]).rect(-14, y, 28, 1, red[5])
        for x in range(-12, 14, 4):
            c.rect(x, y, 1, 3, gold[4])
    c.box(-20, -21, 6, 8, red, 3).box(14, -21, 6, 8, red, 3)


@suit("ninja")
def _(c):
    full(c, ink, 2)
    c.rect(-14, -29, 28, 7, 0).line(-6, -21, 1, -12, ink[4]).line(5, -21, -1, -15, ink[4]).rect(L, -12, 32, 2, red[3])


@suit("pirate")
def _(c):
    cloth(c, wood, 7, -20)
    stripes(c, -18, -9, 4, blue[3], 2)
    c.rect(L, -20, 9, 12, red[2]).rect(7, -20, 9, 12, red[2]).rect(-8, -20, 1, 12, gold[4]).rect(7, -20, 1, 12, gold[4]).rect(L, -11, 32, 3, ink[2]).box(-3, -12, 6, 5, gold, 4)


@suit("fur")
def _(c):
    cloth(c, wood, 3, -20)
    for i in range(30):
        c.rect(-15 + int(hashed(i, 5) * 30), -19 + int(hashed(i, 6) * 9), 1, 3, wood[2 if i % 2 else 5])
    for x in range(-15, 16, 3):
        c.ball(x, -20, 2.6, 2.6, wood, 5, 7, .5)
    c.rect(L, -12, 32, 2, wood[1]).box(-3, -13, 6, 4, gold, 3)


@suit("cowboy")
def _(c):
    cloth(c, wood, 7, -20)
    for x in range(-14, 15, 5):
        c.rect(x, -20, 1, 12, blue[5])
    c.rect(L, -20, 9, 12, wood[3]).rect(7, -20, 9, 12, wood[3]).rect(-8, -20, 1, 12, wood[5])
    for x in list(range(-15, -7, 2)) + list(range(8, 16, 2)):
        c.rect(x, -9, 1, 3, wood[4])
    c.disc(-12, -15, 2, gold[5])


@suit("king")
def _(c):
    cloth(c, red, 3, -20).rect(-4, -20, 8, 12, grey[7]).rect(-6, -20, 2, 12, gold[4]).rect(4, -20, 2, 12, gold[4])
    for x in range(-15, 16, 4):
        c.ball(x, -20, 2.6, 2.6, grey, 6, 7).set(x, -20, ink[2])
    for y in (-16, -12):
        c.rect(-1, y, 2, 1, ink[2])


@suit("queen")
def _(c):
    cloth(c, purple, 3, -20).poly([(-7, -20), (-1, -9), (6, -20)], pink[4]).line(-8, -20, -1, -9, gold[5]).line(7, -20, 0, -9, gold[5])
    for x in range(-15, 16, 5):
        c.ball(x, -9, 3, 2.4, pink, 3, 5)
    c.disc(-.5, -17, 1.6, red[4])


@suit("toga")
def _(c):
    cloth(c, grey, 6, -20)
    for i in range(5):
        c.line(-16 + i * 6, -20, -9 + i * 6, -9, grey[4 if i % 2 else 7])
    c.line(-16, -20, 6, -9, red[3], 3).line(-16, -21, 6, -10, red[5])


@suit("pharaoh")
def _(c):
    cloth(c, grey, 7, -12).curve([(-15, -20), (-8, -14), (0, -12), (8, -14), (14, -20)], blue[3], 4).curve([(-14, -21), (-8, -16), (0, -14), (8, -16), (13, -21)], gold[4], 2).curve([(-15, -18), (-8, -12), (0, -10), (8, -12), (14, -18)], gold[4]).rect(-3, -11, 6, 4, gold[4]).rect(-1, -10, 2, 2, red[4])


@suit("dragonrobe")
def _(c):
    cloth(c, gold, 3, -21).curve([(-10, -11), (-6, -17), (0, -13), (6, -18), (11, -12)], red[3], 2).curve([(-10, -12), (-6, -18), (0, -14), (6, -19)], orange[3]).rect(-1, -21, 2, 5, red[3]).rect(L, -10, 32, 2, sea[3])
    for x in range(-14, 16, 6):
        c.ball(x, -9, 3, 2, sea, 3, 6)
    c.disc(10, -18, 1.4, grey[7])


@suit("scholar")
def _(c):
    cloth(c, red, 3, -21).poly([(-6, -21), (-1, -15), (5, -21)], grey[7]).line(-7, -21, -1, -14, red[1]).line(6, -21, 0, -14, red[1]).rect(L, -12, 32, 2, gold[4]).disc(-.5, -15, 3, red[4]).ring(-.5, -15, 3, gold[4])


@suit("scholarflower")
def _(c):
    cloth(c, red, 3, -21).rect(L, -12, 32, 2, gold[4]).ball(-.5, -16, 6, 5, red, 4, 7, .4).line(-5, -12, -8, -7, red[4], 2).line(4, -12, 7, -7, red[4], 2)


@suit("liondance")
def _(c):
    cloth(c, red, 4, -22)
    for r, y in ((gold, -22), (green, -17), (pink, -12)):
        for x in range(-15, 16, 4):
            c.ball(x, y, 2.6, 2.6, r, 3, 5)
    c.rect(-2, -20, 4, 11, grey[7])


@suit("wukong")
def _(c):
    cloth(c, gold, 3, -20)
    for y in range(-18, -9, 3):
        for x in range(-15, 15, 3):
            c.set(x + y % 2, y, gold[5]).set(x + 1 + y % 2, y + 1, gold[1])
    c.poly([(-9, -20), (8, -20), (5, -16), (-6, -16)], red[4]).rect(L, -11, 32, 3, red[3]).rect(-3, -12, 6, 5, gold[5]).rect(-1, -10, 2, 2, red[3])


@suit("tangsuit")
def _(c):
    cloth(c, red, 3, -21).rect(-4, -21, 8, 2, red[5]).rect(-1, -19, 1, 11, red[1])
    for y in (-17, -13, -10):
        c.rect(-4, y, 7, 1, gold[5]).set(-1, y, gold[6])
    for x, y in ((-11, -15), (9, -15)):
        c.ring(x, y, 3, gold[4]).set(x, y, gold[5])
    c.rect(L, -9, 32, 1, gold[4])


@suit("yukata")
def _(c):
    cloth(c, blue, 3, -21).line(-7, -21, 3, -10, grey[7], 2).line(6, -21, -1, -14, grey[7], 2).rect(L, -14, 32, 4, red[4]).rect(L, -14, 32, 1, red[6])
    for x, y in ((-12, -18), (10, -18), (-6, -10), (7, -10)):
        c.disc(x, y, 1.6, bloom[3]).set(x, y, gold[5])


@suit("hanfu")
def _(c):
    cloth(c, mint, 2, -21).line(-8, -21, 3, -9, grey[7], 2).line(7, -21, -2, -12, grey[7], 2).rect(L, -13, 32, 2, sea[2]).rect(-1, -12, 2, 6, sea[4]).curve([(8, -20), (10, -17), (13, -18)], sea[4])


# ---- feasts and frights
@suit("santa")
def _(c):
    cloth(c, red, 3, -20).rect(-3, -20, 6, 12, grey[7]).rect(L, -13, 32, 3, ink[1]).box(-4, -14, 8, 5, gold, 4).rect(-2, -12, 4, 1, ink[1]).rect(L, -9, 32, 1, grey[7]).rect(-12, -21, 24, 2, grey[7])


@suit("reindeer")
def _(c):
    kigu(wood, 3, wood, 6)(c)
    c.curve([(-14, -18), (-6, -15), (0, -14), (6, -15), (13, -18)], red[4], 2).ball(-.5, -12, 3, 3, gold, 3, 6).rect(-2, -11, 3, 1, gold[2])


@suit("xmastree", frames=2, tpf=24)
def _(c, i):
    c.poly([(-17, -32), (16, -32), (23, -8), (-24, -8)], pine[2]).line(-17, -32, -24, -8, pine[4]).dither(6, -30, 18, 22, pine[1], 7).curve([(-18, -20), (-6, -16), (8, -17), (19, -21)], gold[4]).curve([(-20, -13), (-6, -10), (8, -10), (21, -14)], gold[4])
    for k, (x, y) in enumerate(((-17, -19), (-9, -16), (0, -15), (9, -16), (17, -19), (-18, -11), (-10, -9), (2, -9), (12, -11), (-13, -31), (11, -31))):
        c.rect(x, y, 2, 2, glow[(k + i) % 6])


@suit("snowman")
def _(c):
    c.rrect(-18, -34, 36, 27, grey[7], 5).dither(8, -32, 10, 24, grey[6], 8).rect(-15, -8, 30, 1, grey[5])
    buttons(c, -1, (-17, -12), ink[1], ink[3])
    c.poly([(-2, -25), (8, -23), (-2, -22)], orange[2]).line(-2, -25, 7, -23, orange[4])


@suit("ginger")
def _(c):
    full(c, wood, 3).curve([(-14, -10), (-9, -12), (-4, -10), (1, -12), (6, -10), (12, -12)], grey[7]).curve([(-14, -30), (-8, -31), (0, -30), (8, -31), (13, -30)], grey[7])
    for y, r in ((-18, red), (-14, green)):
        c.disc(-.5, y, 1.6, r[4])
    c.speckle(-15, -31, 30, 22, wood[2], .03, 4)


@suit("birthday")
def _(c):
    cloth(c, mint, 3, -20)
    for i, (x, y) in enumerate(((-13, -17), (-8, -12), (-3, -17), (4, -12), (8, -17), (12, -12))):
        c.rect(x, y, 3, 2, (pink[2], gold[4], blue[4])[i % 3])
    c.rect(-6, -20, 12, 1, pink[3])


@suit("pumpkin")
def _(c):
    for x, r in ((-14, 7), (13, 7), (-8, 9), (7, 9), (-.5, 9)):
        c.ball(x, -20, r, 14, orange, 1, 4, .4, lambda a, b: b < -7)
    c.poly([(-10, -15), (-6, -16), (-3, -14), (2, -14), (5, -16), (9, -15), (4, -10), (-5, -10)], ink[1]).rect(-3, -14, 2, 2, orange[3]).rect(2, -12, 2, 2, orange[3])


@suit("sheet", frames=2, tpf=24)
def _(c, i):
    c.rrect(-19, -36, 38, 32, grey[6], 6).rect(-14, -36, 28, 1, grey[7]).rect(-18, -31, 1, 24, grey[7]).dither(9, -32, 10, 27, grey[5], 7)
    for x in range(-18, 19, 6):
        c.poly([(x - 3, -5), (x + (1 if i else -1), 0), (x + 3, -5)], grey[6])
    c.rrect(-14, -30, 8, 8, ink[1], 2).rrect(6, -30, 8, 8, ink[1], 2)


@suit("vampire")
def _(c):
    cloth(c, ink, 1, -21).poly([(-6, -21), (-1, -10), (5, -21)], grey[7]).rect(-7, -18, 2, 9, red[3]).rect(5, -18, 2, 9, red[3]).poly([(-16, -21), (-7, -21), (-16, -13)], red[3]).poly([(15, -21), (6, -21), (15, -13)], red[3]).disc(-.5, -18, 1.4, red[5])


@suit("witch")
def _(c):
    cloth(c, purple, 1, -20).rect(L, -13, 32, 2, orange[2]).box(-3, -14, 6, 4, gold, 4)
    for x, y in ((-11, -17), (9, -17), (-7, -10), (7, -10)):
        c.set(x, y, gold[5])
    for x in range(-15, 16, 5):
        c.poly([(x - 2, -9), (x, -6), (x + 2, -9)], purple[1])


@suit("mummy")
def _(c):
    full(c, wood, 7)
    for i, y in enumerate(range(-31, -9, 4)):
        c.line(L, y, R, y + (2 if i % 2 else -1), wood[5]).line(L, y + 1, R, y + 1 + (2 if i % 2 else -1), wood[8])
    c.rect(-14, -29, 28, 6, ink[1]).rect(-13, -29, 26, 6, crab[2]).line(12, -10, 21, -6, wood[7], 2)


@suit("skeleton")
def _(c):
    full(c, ink, 1)
    c.rect(-15, -31, 30, 13, wood[8]).rect(-14, -31, 28, 1, grey[7]).rect(-15, -20, 4, 2, ink[1]).rect(11, -20, 4, 2, ink[1])
    for x in range(-9, 10, 4):
        c.rect(x, -20, 1, 2, ink[1])
    c.rect(-1, -17, 2, 8, wood[8])
    for y in (-16, -13, -10):
        c.rect(-9, y, 18, 1, wood[8])


@suit("franken")
def _(c):
    full(c, green, 5).rect(L, -18, 32, 10, ink[3]).rect(L, -18, 32, 1, ink[4]).poly([(-6, -18), (-1, -10), (5, -18)], wood[6]).rect(-20, -19, 4, 4, grey[4]).rect(16, -19, 4, 4, grey[4]).line(4, -31, 10, -30, green[2])
    c.rect(L, -32, 32, 3, ink[1])


@suit("jiangshi")
def _(c):
    cloth(c, blue, 1, -21).box(-7, -19, 14, 10, gold, 3).box(-5, -17, 10, 6, blue, 3).curve([(-3, -13), (0, -16), (3, -13)], gold[5]).rect(L, -10, 32, 2, red[3])


@suit("easter")
def _(c):
    c.rrect(-18, -35, 36, 28, sand[5], 6)
    for y, r in ((-20, pink), (-13, sea)):
        for x in range(-17, 17, 4):
            c.line(x, y, x + 2, y - 2, r[3], 2).line(x + 2, y - 2, x + 4, y, r[3], 2)
    c.rect(-17, -10, 34, 2, gold[4])


@suit("cupid")
def _(c):
    cloth(c, grey, 7, -14).line(-16, -20, 8, -13, grey[7], 3).line(-16, -21, 8, -14, pink[4])
    c.art(5, -19, (".#.#.", "#####", "#####", ".###.", "..#.."), {"#": red[4]})


# ---- wonders and machines
@suit("wizard")
def _(c):
    cloth(c, blue, 2, -20).rect(-2, -20, 4, 12, blue[4]).rect(L, -12, 32, 2, gold[4])
    for x, y in ((-12, -17), (-7, -10), (8, -17), (11, -10)):
        c.set(x, y - 1, gold[5]).rect(x - 1, y, 3, 1, gold[5]).set(x, y + 1, gold[5])


@suit("angel")
def _(c):
    cloth(c, grey, 7, -19).rect(L, -12, 32, 2, gold[4]).line(-10, -19, -11, -9, grey[5]).line(9, -19, 10, -9, grey[5]).rect(-1, -10, 1, 4, gold[4])


@suit("devil")
def _(c):
    cloth(c, red, 2, -18).poly([(-7, -18), (-1, -10), (6, -18)], red[4]).rect(L, -11, 32, 2, ink[1]).poly([(-3, -12), (2, -12), (0, -8), (-1, -8)], gold[4])


@suit("elf")
def _(c):
    cloth(c, green, 3, -19)
    for x in range(-15, 16, 5):
        c.poly([(x - 2, -19), (x, -15), (x + 2, -19)], red[4]).set(x, -14, gold[5])
    c.rect(L, -12, 32, 2, wood[2]).rect(-2, -12, 4, 2, gold[5])


@suit("genie")
def _(c):
    cloth(c, purple, 4, -13).rect(L, -13, 32, 2, gold[4]).poly([(-14, -20), (-8, -20), (-10, -13), (-16, -13)], red[3]).poly([(13, -20), (7, -20), (9, -13), (15, -13)], red[3]).line(-8, -20, -10, -13, gold[5]).line(7, -20, 9, -13, gold[5])


@suit("robot", frames=2, tpf=20)
def _(c, i):
    full(c, grey, 4).rect(-14, -30, 28, 8, ink[1]).rect(-14, -30, 28, 1, grey[2])
    for x, y in ((-15, -31), (13, -31), (-15, -11), (13, -11)):
        c.rect(x, y, 2, 2, grey[6])
    c.box(-9, -19, 18, 9, grey, 5).rect(-7, -17, 6, 4, ink[1])
    for x in range(5):
        c.rect(-6 + x, -14 - (x * 3 + i * 2) % 3, 1, 1 + (x * 3 + i * 2) % 3, glow[4])
    c.rect(2, -17, 2, 2, glow[0] if i else red[2]).rect(5, -17, 2, 2, glow[2] if not i else gold[2]).rect(2, -13, 5, 1, grey[3])


@suit("alien")
def _(c):
    full(c, green, 5).rect(L, -18, 32, 10, purple[2]).rect(L, -18, 32, 1, purple[5]).disc(-.5, -13, 3, glow[4]).ring(-.5, -13, 4, purple[5])


@suit("hero")
def _(c):
    cloth(c, blue, 3, -20).rect(L, -11, 32, 3, gold[4]).poly([(-7, -19), (6, -19), (8, -16), (0, -10), (-1, -10), (-9, -16)], gold[4]).poly([(-5, -18), (4, -18), (6, -16), (0, -11), (-1, -11), (-7, -16)], red[4]).rect(-2, -17, 4, 1, gold[5]).rect(-3, -17, 1, 3, gold[5]).rect(-2, -14, 4, 1, gold[5])


@suit("cyber", frames=2, tpf=16)
def _(c, i):
    cloth(c, ink, 2, -20).rect(-9, -20, 2, 12, glow[8]).rect(7, -20, 2, 12, glow[5]).rect(L, -13, 32, 1, glow[7] if i else purple[3]).box(-4, -18, 8, 6, ink, 3).rect(-2, -16, 4, 2, glow[5 if i else 8])


@suit("tv", frames=3, tpf=10)
def _(c, i):
    c.rrect(-19, -35, 38, 28, wood[3], 2).rect(-18, -35, 36, 1, wood[5]).rrect(-15, -32, 27, 21, ink[1], 2).rrect(-14, -31, 25, 19, sea[3], 2)
    for y in range(-31, -12, 3):
        c.rect(-14, y + i, 25, 1, sea[4])
    c.rect(-13, -30, 6, 2, sea[6]).rect(13, -30, 3, 3, gold[4]).rect(13, -25, 3, 3, gold[4]).rect(13, -20, 3, 1, wood[1]).rect(13, -18, 3, 1, wood[1]).rect(13, -16, 3, 1, wood[1])


@suit("teapot")
def _(c):
    c.ball(-.5, -20, 21, 14, sea, 3, 6, .4, lambda x, y: y < -7).curve([(18, -24), (28, -26), (27, -14), (18, -13)], sea[4], 3).poly([(-17, -14), (-30, -27), (-26, -29), (-17, -21)], sea[4]).line(-17, -21, -26, -29, sea[6])
    for x, y in ((-6, -12), (6, -12), (0, -10)):
        c.disc(x, y, 1.6, grey[7]).set(x, y, gold[4])
    c.rect(-15, -9, 30, 2, sea[2])


@suit("bowl")
def _(c):
    c.rect(L, -14, 32, 6, sand[3]).speckle(L, -14, 32, 6, sand[1], .1, 2).speckle(L, -14, 32, 6, sea[5], .05, 3)


@suit("ragdoll")
def _(c):
    full(c, wood, 6)
    c.box(-15, -31, 12, 10, blue, 5).box(4, -20, 11, 10, pink, 3).box(-12, -16, 9, 8, green, 5)
    for x in range(-15, 15, 4):
        c.rect(x, -20, 2, 1, red[3])
    for y in range(-30, -10, 4):
        c.rect(3, y, 1, 2, red[3])


@suit("chip", frames=2, tpf=20)
def _(c, i):
    full(c, green, 2)
    for x, y, w, h in ((-13, -12, 9, 1), (-13, -16, 1, 4), (4, -11, 10, 1), (13, -18, 1, 7), (-6, -31, 1, 3), (5, -31, 1, 3)):
        c.rect(x, y, w, h, gold[4])
    c.box(-4, -18, 8, 8, ink, 2).rect(-2, -16, 4, 4, glow[5] if i else sea[4])
    for y in (-30, -25, -20, -15, -10):
        c.rect(-19, y, 3, 2, gold[4]).rect(16, y, 3, 2, gold[4])


@suit("lighthouse")
def _(c):
    c.poly([(-15, -33), (14, -33), (18, -7), (-19, -7)], grey[7]).poly([(-17, -19), (16, -19), (17, -13), (-18, -13)], red[4]).dither(8, -31, 10, 24, grey[5], 7).rect(-3, -12, 6, 5, wood[2]).set(1, -10, gold[5])


@suit("moonrobe")
def _(c):
    cloth(c, blue, 1, -20).curve([(4, -18), (-3, -17), (-3, -12), (4, -11)], gold[5], 2)
    for x, y in ((-12, -17), (-9, -11), (10, -16), (12, -11)):
        c.set(x, y, glow[3])


@suit("cloud")
def _(c):
    for x, y, r in ((-16, -14, 8), (15, -14, 8), (-9, -26, 10), (8, -26, 10), (-.5, -16, 13), (-10, -13, 8), (9, -13, 8)):
        c.ball(x, y, r, r * .85, blue, 6, 7, .5)


@suit("star")
def _(c):
    c.poly([(-1, -48), (6, -34), (24, -33), (11, -21), (16, -6), (0, -14), (-1, -14), (-17, -6), (-12, -21), (-25, -33), (-7, -34)], gold[4]).line(-1, -48, -7, -34, gold[6]).line(-25, -33, -7, -34, gold[6]).dither(2, -40, 18, 34, gold[3], 6)


@suit("ice")
def _(c):
    full(c, blue, 6).line(-14, -12, -4, -20, blue[7]).line(6, -30, 14, -24, blue[7]).dither(4, -20, 12, 11, blue[5], 6)


@suit("box")
def _(c):
    c.box(-20, -33, 40, 26, wood, 5).rect(-2, -33, 4, 26, wood[6]).rect(-15, -30, 12, 9, ink[1]).rect(3, -30, 12, 9, ink[1]).rect(-14, -29, 10, 7, crab[3]).rect(4, -29, 10, 7, crab[3]).grain(-19, -20, 38, 12, wood, 5, 3)
    c.text(5, -15, "THIS", wood[2]).line(-14, -11, -10, -17, wood[2]).line(-10, -17, -6, -11, wood[2])


@suit("bag")
def _(c):
    c.poly([(-18, -38), (17, -38), (19, -7), (-20, -7)], wood[5]).line(-18, -38, -20, -7, wood[6]).dither(8, -34, 11, 27, wood[4], 7)
    for x in range(-18, 17, 4):
        c.poly([(x, -38), (x + 2, -41), (x + 4, -38)], wood[5])
    c.rrect(-14, -30, 8, 8, ink[1], 1).rrect(6, -30, 8, 8, ink[1], 1).rrect(-13, -29, 6, 6, crab[3], 1).rrect(7, -29, 6, 6, crab[3], 1).curve([(-5, -14), (0, -12), (5, -14)], wood[2])


@suit("cone")
def _(c):
    full(c, orange, 2).rect(L, -20, 32, 6, grey[7]).rect(L, -20, 32, 1, glow[3])


@suit("swimring")
def _(c):
    c.ball(-.5, -11, 26, 7, pink, 2, 5, .3)
    for x in range(-22, 23, 11):
        c.rect(x - 2, -15, 5, 9, grey[7])
    c.rect(-13, -16, 26, 4, 0)


@suit("duckring")
def _(c):
    c.ball(-.5, -11, 25, 7, gold, 3, 5, .3).rect(-13, -17, 26, 5, 0).ball(19, -21, 7, 7, gold, 3, 5, .3).rect(20, -23, 2, 2, ink[1]).poly([(24, -21), (31, -20), (24, -17)], orange[2])


@suit("superpants")
def _(c):
    cloth(c, grey, 6, -13).rect(L, -13, 32, 2, red[4])
    for x, y in ((-11, -10), (-3, -10), (6, -10), (12, -10)):
        c.art(x - 1, y - 1, ("#.#", "###", ".#."), {"#": red[4]})


@suit("bathrobe")
def _(c):
    cloth(c, pink, 4, -21).line(-9, -21, 1, -10, pink[5], 3).line(8, -21, -1, -12, pink[5], 3).rect(L, -12, 32, 2, pink[3]).line(1, -11, 4, -6, pink[3], 2)


@suit("rags")
def _(c):
    cloth(c, earth, 4, -18).box(-12, -16, 7, 6, blue, 4).box(5, -14, 7, 5, green, 4)
    for x in range(-14, 16, 6):
        c.rect(x, -9, 3, 2, 0)


# ---- behind the body
@back("cape_red")
def _(c):
    c.poly([(-15, -22), (14, -22), (22, -1), (-23, -1)], red[3]).line(-15, -22, -23, -1, red[5]).line(-6, -20, -9, -1, red[2]).line(6, -20, 9, -1, red[2])


@back("cape_black")
def _(c):
    c.poly([(-18, -34), (17, -34), (24, -1), (-25, -1)], ink[1]).poly([(-16, -31), (15, -31), (21, -3), (-22, -3)], red[3]).line(-18, -34, -25, -1, ink[4]).poly([(-18, -34), (-23, -40), (-12, -33)], ink[1]).poly([(17, -34), (22, -40), (11, -33)], ink[1])


@back("cape_blue")
def _(c):
    c.poly([(-15, -22), (14, -22), (22, -1), (-23, -1)], blue[2]).line(-15, -22, -23, -1, blue[5])
    for x, y in ((-17, -7), (-19, -14), (17, -8), (19, -4), (18, -15)):
        c.set(x, y, gold[5])


@back("cape_king")
def _(c):
    c.poly([(-15, -22), (14, -22), (25, 0), (-26, 0)], red[3]).line(-15, -22, -26, 0, red[5])
    for x in range(-25, 25, 4):
        c.ball(x, -1, 3, 2.4, grey, 6, 7).set(x, -2, ink[2])


def wings(ramp, lo, hi, pts, frames=2):
    def f(c, i):
        for s in (-1, 1):
            for x, y, rx, ry in pts:
                c.ball(s * (x - i * 2) - .5, y + i * 2, rx, ry, ramp, lo, hi, .3)
    return f


back("wings_angel", 2, 24)(wings(grey, 5, 7, ((20, -26, 8, 6), (26, -30, 8, 5), (24, -20, 7, 4), (21, -15, 5, 3))))
back("wings_bee", 2, 5)(wings(blue, 6, 7, ((22, -27, 9, 6), (20, -19, 7, 4))))


@back("wings_butterfly", 2, 14)
def _(c, i):
    for s in (-1, 1):
        w = 1 - i * .25
        c.ball(s * 24 * w - .5, -29, 13 * w, 12, blue, 2, 5, .3).ball(s * 21 * w - .5, -12, 9 * w, 8, purple, 2, 5, .3).ring(s * 24 * w - .5, -29, 13 * w, ink[2], 1, 12)
        c.disc(s * 27 * w - .5, -31, 3, gold[5]).disc(s * 21 * w - .5, -12, 2.4, pink[4])


@back("wings_devil", 2, 20)
def _(c, i):
    for s in (-1, 1):
        c.poly([(s * 14, -20), (s * 24, -36 + i * 4), (s * 35, -28 + i * 4), (s * 31, -23), (s * 27, -17), (s * 22, -18), (s * 18, -12)], red[2]).line(s * 14, -20, s * 24, -36 + i * 4, red[5]).line(s * 24, -36 + i * 4, s * 35, -28 + i * 4, red[5]).line(s * 24, -36 + i * 4, s * 27, -17, red[1])


@back("wings_dragon", 2, 20)
def _(c, i):
    for s in (-1, 1):
        c.poly([(s * 14, -18), (s * 22, -38 + i * 5), (s * 37, -34 + i * 5), (s * 33, -26), (s * 34, -19), (s * 27, -19), (s * 22, -13)], orange[2]).line(s * 14, -18, s * 22, -38 + i * 5, red[3], 2).line(s * 22, -38 + i * 5, s * 37, -34 + i * 5, red[3], 2).line(s * 22, -37 + i * 5, s * 33, -26, red[2]).line(s * 22, -37 + i * 5, s * 27, -19, red[2])


@back("wings_mech", 2, 10)
def _(c, i):
    for s in (-1, 1):
        for k in range(3):
            c.poly([(s * 15, -24 + k * 4), (s * (34 - k * 4), -36 + k * 9 + i), (s * (33 - k * 4), -31 + k * 9 + i), (s * 15, -20 + k * 4)], grey[4 + (k == 0)]).line(s * 16, -23 + k * 4, s * (34 - k * 4), -36 + k * 9 + i, glow[5])


@back("jetpack", 3, 5)
def _(c, i):
    for s in (-1, 1):
        x = s * 20 - 4
        c.tube(x, -29, 8, 17, grey, 3, 6).ball(x + 3.5, -29, 4, 4, red, 3, 5).rect(x + 1, -12, 6, 2, grey[2]).poly([(x + 1, -10), (x + 3 + i % 2, -1 - i), (x + 6, -10)], glow[1]).poly([(x + 2, -10), (x + 3, -5 - i), (x + 5, -10)], glow[2])


@back("pack")
def _(c):
    c.rrect(-20, -31, 40, 22, green[3], 3).rect(-18, -31, 36, 1, green[5]).tube(-19, -37, 38, 6, wood, 3, 6, True).rect(-14, -37, 2, 6, red[3]).rect(12, -37, 2, 6, red[3])


@back("tank")
def _(c):
    for x in (-24, 17):
        c.tube(x, -30, 7, 22, gold, 2, 5).ball(x + 3, -30, 3.4, 3, gold, 3, 6).rect(x + 2, -35, 3, 3, grey[4])


@back("shell_snail")
def _(c):
    c.ball(-.5, -24, 25, 23, orange, 1, 5, .5).curve([(-20, -30), (-8, -43), (10, -42), (19, -28), (14, -14)], orange[1], 2).curve([(-12, -30), (-3, -38), (8, -34), (10, -26)], orange[1], 2)


@back("shell_turtle")
def _(c):
    c.ball(-.5, -21, 24, 18, green, 2, 5, .5).ring(-.5, -21, 24, wood[4], 3, 18)


@back("spines")
def _(c):
    for i in range(17):
        a = math.pi * (.93 + i / 16 * 1.14)
        x, y = math.cos(a), math.sin(a)
        c.poly([(x * 15 - y * 5, -20 + y * 12 + x * 5), (x * 27, -20 + y * 25), (x * 15 + y * 5, -20 + y * 12 - x * 5)], wood[2 + i % 2]).line(int(x * 16), int(-20 + y * 13), int(x * 26), int(-20 + y * 24), wood[5])


def tail(ramp, k, tip=None, thick=5, pts=((14, -11), (24, -9), (29, -17), (25, -25))):
    def f(c, i):
        p = [(x + (i * 2 if n > 1 else 0), y + (i if n > 1 else 0)) for n, (x, y) in enumerate(pts)]
        c.curve(p, ramp[k], thick).curve([(x - 1, y - thick // 2) for x, y in p], ramp[k + 1])
        if tip:
            c.ball(p[-1][0], p[-1][1], thick * .6, thick * .7, tip, len(tip) - 3, len(tip) - 1)
    return f


back("tail_cat", 2, 30)(tail(ink, 3))
back("tail_fox", 2, 30)(tail(orange, 2, wood, 9))
back("tail_shiba", 2, 14)(tail(orange, 3, wood, 7, ((14, -14), (22, -16), (25, -23), (19, -26))))
back("tail_tiger", 2, 30)(tail(orange, 3, ink))
back("tail_dog", 2, 10)(tail(wood, 4, None, 5, ((14, -13), (22, -18), (24, -26))))
back("tail_pig", 2, 20)(tail(pink, 2, None, 2, ((14, -14), (20, -17), (18, -21), (22, -19), (24, -23))))
back("tail_mouse", 2, 30)(tail(pink, 3, None, 2, ((14, -10), (23, -6), (30, -12), (34, -9))))
back("tail_lion", 2, 30)(tail(gold, 3, orange, 3, ((14, -11), (24, -9), (30, -18), (29, -25))))
back("tail_dragon", 2, 24)(tail(red, 3, orange, 7))
back("tail_dino", 2, 24)(tail(green, 4, None, 8, ((13, -12), (22, -8), (31, -6))))
back("tail_shark", 2, 14)(tail(blue, 4, None, 7, ((13, -12), (22, -14), (27, -22))))
back("tail_devil", 2, 20)(tail(red, 3, red, 2))
back("tail_wolf", 2, 30)(tail(grey, 3, grey, 8))
back("tail_wukong", 2, 24)(tail(wood, 4, None, 3))
back("tail_cow", 2, 20)(tail(grey, 5, ink, 2))
back("tail_unicorn", 2, 24)(tail(pink, 3, blue, 7))


@back("fluff")
def _(c):
    c.ball(19, -12, 6, 5, grey, 5, 7, .6)


@back("quiver")
def _(c):
    c.poly([(12, -38), (20, -35), (12, -12), (4, -15)], wood[3])
    for x, y in ((14, -44), (18, -43), (21, -40)):
        c.line(x, y, x - 3, y + 8, wood[5]).poly([(x - 2, y - 1), (x + 2, y - 2), (x, y + 3)], red[4])


@back("flags")
def _(c):
    for x0, x1, y1 in ((-8, -26, -52), (-3, -10, -60), (2, 9, -60), (7, 25, -52)):
        c.line(x0, -20, x1, y1, wood[3], 2)
        s = -1 if x1 < 0 else 1
        c.poly([(x1, y1), (x1 + s * 13, y1 + 4), (x1 + s * 9, y1 + 11), (x1 - (x1 - x0) // 4, y1 + 12)], red[4]).line(x1, y1, x1 + s * 13, y1 + 4, gold[4])


@back("guitar")
def _(c):
    c.line(-10, -14, 24, -44, wood[2], 3).ball(-13, -11, 9, 8, orange, 1, 4).ball(-5, -18, 6, 6, orange, 1, 4).disc(-10, -14, 2, ink[1]).box(22, -48, 6, 7, wood, 3).line(-10, -15, 23, -45, grey[6])


@back("sword")
def _(c):
    c.line(16, -44, -12, -10, grey[5], 3).line(15, -44, -13, -10, grey[7]).line(10, -44, 20, -36, gold[4], 3).line(16, -41, 21, -48, wood[3], 3).disc(22, -49, 2, red[4])


@back("surfboard")
def _(c):
    c.ball(-.5, -30, 13, 34, sea, 4, 6, .2).rect(-2, -62, 3, 58, wood[8]).ball(-.5, -30, 13, 34, sea, 4, 6, .2, lambda x, y: x < -3 or x > 1).poly([(-12, -46), (11, -46), (12, -40), (-13, -40)], orange[3])


@back("balloons", 2, 40)
def _(c, i):
    for x, y, r in ((-14, -62, red), (0, -68, gold), (14, -61, sea)):
        c.line(0, -30, x, y + 8, grey[4]).ball(x, y + i, 7, 9, r, 3, 6, .2).set(x, y + 10 + i, r[3])


@back("kite", 2, 30)
def _(c, i):
    c.line(4, -26, 26, -52 + i, grey[5]).poly([(28, -66 + i), (36, -56 + i), (28, -44 + i), (20, -56 + i)], pink[3]).line(28, -66 + i, 28, -44 + i, pink[1]).line(20, -56 + i, 36, -56 + i, pink[1]).curve([(28, -44 + i), (31, -38), (27, -34)], gold[4], 2)


@back("cage")
def _(c):
    c.rrect(-21, -36, 42, 29, wood[2], 3)
    for x in range(-19, 20, 6):
        c.rect(x, -34, 2, 26, wood[4])


@back("crescent")
def _(c):
    for y in range(-68, 1):
        for x in range(-40, 30):
            if (x + 4) ** 2 + (y + 30) ** 2 < 31 ** 2 and (x - 9) ** 2 + (y + 36) ** 2 > 27 ** 2:
                c.set(x, y, gold[5 if (x + 4) ** 2 + (y + 30) ** 2 < 29 ** 2 else 3])


# ---- on the face (over the eyes) --------------------------------------------------------------------------------------------
def frames_(c, w, h, y, rim, glass=0, bridge=True):
    for x in (-10, 10):
        c.rrect(x - w // 2, y, w, h, rim, 2)
        c.rrect(x - w // 2 + 1, y + 1, w - 2, h - 2, glass, 1)
    if bridge:
        c.rect(-10 + w - w // 2, y + 2, 20 - w, 1, rim)
    return c


@face("round")
def _(c):
    frames_(c, 10, 10, -31, ink[2])


@face("gold")
def _(c):
    frames_(c, 10, 9, -30, gold[3])


@face("shades")
def _(c):
    for x in (-15, 5):
        c.rrect(x, -29, 10, 7, ink[1], 2).rect(x + 1, -29, 8, 1, ink[3]).line(x + 2, -24, x + 5, -28, ink[4])
    c.rect(-15, -29, 30, 2, ink[1])


@face("deal", 2, 40)
def _(c, i):
    for x in (-15, 4):
        c.rect(x, -29, 11, 3, ink[1]).rect(x + 1, -26, 9, 2, ink[1]).rect(x + 2, -24, 7, 1, ink[1]).rect(x + 2 + i * 2, -28, 2, 1, grey[7]).rect(x + 4 + i * 2, -27, 2, 1, grey[7])
    c.rect(-17, -30, 34, 2, ink[1])


@face("heart")
def _(c):
    for x in (-15, 5):
        c.art(x, -30, (".##...##..", "####.####.", "#########.", "#########.", ".#######..", "..#####...", "...###....", "....#....."), {"#": pink[2]}).rect(x + 2, -28, 2, 2, pink[4])
    c.rect(-6, -28, 11, 1, pink[2])


@face("star")
def _(c):
    for x in (-10, 10):
        c.poly([(x, -33), (x + 2, -28), (x + 7, -28), (x + 3, -25), (x + 4, -20), (x, -23), (x - 5, -20), (x - 4, -25), (x - 8, -28), (x - 3, -28)], gold[4]).disc(x - .5, -26, 2.4, ink[2])
    c.rect(-3, -28, 6, 1, gold[4])


@face("monocle")
def _(c):
    c.ring(9.5, -26, 6, gold[4]).curve([(14, -22), (17, -16), (13, -11)], gold[3])


@face("patch")
def _(c):
    c.rrect(-14, -30, 9, 8, ink[1], 2).rect(-13, -30, 7, 1, ink[3]).line(-14, -30, -16, -31, ink[1]).line(-6, -30, 15, -32, ink[1])


@face("moustache")
def _(c):
    c.curve([(-1, -21), (-6, -19), (-11, -21)], ink[2], 3).curve([(0, -21), (5, -19), (10, -21)], ink[2], 3).set(-12, -23, ink[2]).set(11, -23, ink[2])


@face("chaplin")
def _(c):
    c.rrect(-3, -22, 6, 3, ink[1], 1)


@face("beard")
def _(c):
    c.poly([(-15, -23), (-8, -21), (7, -21), (14, -23), (13, -13), (5, -6), (0, -3), (-1, -3), (-6, -6), (-14, -13)], grey[6]).dither(-14, -20, 28, 16, grey[5], 4).curve([(-1, -21), (-6, -19), (-12, -21)], grey[7], 3).curve([(0, -21), (5, -19), (11, -21)], grey[7], 3).rect(-2, -17, 4, 2, red[4])


@face("beard_brown")
def _(c):
    c.poly([(-15, -22), (-8, -21), (7, -21), (14, -22), (13, -14), (6, -8), (-7, -8), (-14, -14)], wood[2]).curve([(-1, -21), (-6, -19), (-12, -21)], wood[3], 3).curve([(0, -21), (5, -19), (11, -21)], wood[3], 3).rect(-2, -17, 4, 2, red[4])


@face("goatee")
def _(c):
    c.curve([(-3, -20), (-9, -17), (-12, -9)], ink[2]).curve([(2, -20), (8, -17), (11, -9)], ink[2]).line(-1, -16, -1, -5, ink[2], 2)


@face("mask")
def _(c):
    c.rrect(-10, -23, 20, 8, blue[6], 2).rect(-8, -23, 16, 1, blue[7]).rect(-9, -20, 18, 1, blue[5]).line(-10, -22, -16, -25, blue[6]).line(9, -22, 15, -25, blue[6])


@face("ninjamask")
def _(c):
    c.rect(L, -23, 32, 6, ink[2]).rect(L, -23, 32, 1, ink[4])


@face("goggles")
def _(c):
    c.rect(L, -27, 32, 3, ink[2])
    frames_(c, 11, 10, -31, wood[4], 0, False).rect(-5, -27, 9, 2, wood[4])


@face("nose")
def _(c):
    c.ball(-.5, -22, 3.4, 3.4, red, 3, 6)


@face("reindeer", 2, 40)
def _(c, i):
    c.ball(-.5, -22, 3.4, 3.4, red, 3, 6) if not i else c.disc(-.5, -22, 3.4, glow[0]).rect(-2, -24, 2, 1, glow[9])


@face("snout")
def _(c):
    c.rrect(-6, -24, 12, 7, pink[2], 2).rect(-4, -24, 8, 1, pink[4]).rect(-3, -22, 2, 3, pink[0]).rect(1, -22, 2, 3, pink[0])


@face("dognose")
def _(c):
    c.rrect(-6, -23, 12, 7, wood[7], 2).rrect(-3, -24, 6, 3, ink[1], 1).rect(-1, -21, 1, 3, ink[2])


@face("whiskers")
def _(c):
    c.rect(-1, -22, 2, 1, pink[2])
    for s in (-1, 1):
        for y in (-22, -20):
            c.line(s * 12, y, s * 20, y - 1 + (y + 22), ink[2])


@face("bill")
def _(c):
    c.poly([(-7, -22), (6, -22), (8, -19), (0, -17), (-1, -17), (-9, -19)], orange[3]).line(-7, -22, 6, -22, orange[4]).rect(-6, -19, 12, 1, orange[1])


@face("beak")
def _(c):
    c.poly([(-3, -22), (2, -22), (0, -18), (-1, -18)], orange[3]).rect(-3, -22, 6, 1, orange[4])


@face("koalanose")
def _(c):
    c.rrect(-3, -25, 6, 8, ink[2], 2).rect(-2, -24, 1, 3, ink[4])


@face("three_d")
def _(c):
    c.rect(-16, -30, 32, 8, grey[7]).rect(-14, -29, 11, 6, glow[0]).rect(3, -29, 11, 6, glow[5]).rect(-3, -24, 6, 2, 0)


@face("vr", 2, 20)
def _(c, i):
    c.rrect(-17, -32, 34, 12, ink[2], 2).rect(-15, -32, 30, 1, ink[4]).rect(-13, -28, 26, 4, ink[1]).rect(-13 + i * 9, -27, 9, 2, glow[5])


@face("visor", 2, 12)
def _(c, i):
    c.rrect(-17, -30, 34, 8, ink[1], 2).rect(-15, -28, 30, 3, red[2]).rect(-13 + i * 12, -28, 10, 3, glow[0])


@face("cucumber")
def _(c):
    for x in (-10, 10):
        c.disc(x - .5, -26, 5, green[4]).disc(x - .5, -26, 4, green[6]).set(x - 2, -27, green[7]).set(x + 1, -25, green[7])
    c.rect(-15, -20, 30, 2, 0)


@face("snorkel")
def _(c):
    c.rrect(-16, -32, 32, 12, sea[2], 3).rrect(-14, -30, 28, 8, 0, 2).line(-12, -24, -8, -29, sea[7]).rect(18, -42, 3, 26, orange[3]).rect(18, -42, 3, 3, red[4]).line(3, -17, 18, -16, orange[3], 2)


@face("fangs")
def _(c):
    c.rect(-4, -20, 8, 1, ink[1]).rect(-4, -19, 1, 2, grey[7]).rect(3, -19, 1, 2, grey[7])


@face("paint")
def _(c):
    c.rect(-15, -23, 6, 1, red[4]).rect(-15, -21, 6, 1, red[4]).rect(9, -23, 6, 1, red[4]).rect(9, -21, 6, 1, red[4])


@face("wukong")
def _(c):
    c.poly([(-1, -32), (-13, -31), (-14, -23), (-8, -20), (-1, -24)], red[4]).twin().rect(-13, -29, 6, 6, wood[7]).rect(7, -29, 6, 6, wood[7]).rect(-2, -23, 4, 4, wood[6])


@face("opera")
def _(c):
    full(c, grey, 7).rect(L, -17, 32, 10, 0).poly([(-15, -31), (-5, -29), (-6, -22), (-15, -23)], red[4]).twin().rect(-1, -32, 2, 9, ink[1]).rect(-3, -19, 6, 2, red[4])


@face("tears_paint")
def _(c):
    c.poly([(9, -23), (11, -18), (8, -18)], blue[4]).rect(-11, -23, 1, 5, blue[4])


@face("bubblegum", 3, 24)
def _(c, i):
    r = (2, 4, 6)[i]
    c.ball(-.5, -19, r, r, pink, 2, 5, .2)


@face("bandaid")
def _(c):
    c.line(-15, -20, -10, -23, wood[6], 3).set(-13, -21, wood[4])


# ---- round the neck -----------------------------------------------------------------------------------------------------------
def scarf(ramp, k, ramp2=None, k2=0):
    def f(c, i):
        c.rrect(-17, -21, 34, 6, ramp[k], 1).rect(-16, -21, 32, 1, ramp[k + 1]).rect(-16, -16, 32, 1, ramp[k - 1])
        c.poly([(8, -17), (14, -17), (16 + i, -6), (10 + i, -6)], ramp[k]).line(8, -17, 10 + i, -6, ramp[k + 1])
        if ramp2:
            for x in range(-13, 15, 7):
                c.rect(x, -21, 3, 5, ramp2[k2])
            c.rect(9, -12, 6, 2, ramp2[k2])
        for x in range(10, 17, 2):
            c.set(x + i, -5, ramp[k - 1])
    return f


neck("scarf_red", 2, 30)(scarf(red, 3))
neck("scarf_stripe", 2, 30)(scarf(sea, 3, wood, 8))
neck("scarf_long", 2, 30)(scarf(gold, 3, red, 3))
neck("scarf_green", 2, 30)(scarf(green, 3, red, 4))


@neck("tie")
def _(c):
    c.poly([(-2, -20), (1, -20), (3, -12), (0, -8), (-1, -8), (-4, -12)], red[4]).rect(-2, -20, 4, 2, red[2]).line(-3, -13, 2, -16, gold[4])


@neck("bow")
def _(c):
    c.poly([(-8, -21), (-1, -18), (-8, -14)], red[4]).poly([(7, -21), (0, -18), (7, -14)], red[4]).rect(-2, -19, 4, 3, red[2]).line(-8, -21, -1, -18, red[6])


@neck("bell")
def _(c):
    c.rect(L, -19, 32, 2, red[4]).rect(L, -19, 32, 1, red[6]).ball(-.5, -15, 4, 3.6, gold, 3, 6).rect(-2, -14, 3, 1, gold[1])


@neck("pearls")
def _(c):
    for x, y in ((-13, -20), (-9, -18), (-5, -17), (-1, -16), (3, -17), (7, -18), (11, -20)):
        c.rect(x, y, 3, 3, grey[7]).set(x + 2, y + 2, grey[5])


@neck("medal")
def _(c):
    c.line(-10, -20, -1, -14, blue[4], 2).line(9, -20, 0, -14, blue[4], 2).disc(-.5, -11, 3, gold[4]).ring(-.5, -11, 3, gold[2]).rect(-1, -12, 1, 3, gold[6])


@neck("camera")
def _(c):
    c.line(-12, -20, -6, -15, ink[2]).line(11, -20, 5, -15, ink[2]).box(-7, -16, 14, 8, ink, 3).disc(-.5, -12, 3, grey[4]).disc(-.5, -12, 2, blue[2]).set(-1, -13, blue[7]).rect(4, -15, 2, 1, glow[0])


@neck("lei")
def _(c):
    for i, (x, y) in enumerate(((-15, -20), (-11, -17), (-7, -15), (-2, -14), (3, -15), (7, -17), (11, -20))):
        c.ball(x + 1, y, 3, 3, (pink, gold, orange)[i % 3], 2, 5)


@neck("kerchief")
def _(c):
    c.poly([(-15, -21), (14, -21), (0, -11), (-1, -11)], red[4]).line(-15, -21, 14, -21, red[6])
    for x, y in ((-8, -19), (0, -16), (6, -19), (-3, -18)):
        c.set(x, y, grey[7])


@neck("steth")
def _(c):
    c.curve([(-9, -21), (-8, -14), (-1, -11), (6, -14), (8, -21)], ink[3]).line(-1, -11, 4, -7, ink[3]).disc(5, -7, 2, grey[5])


@neck("ruff")
def _(c):
    for x in range(-16, 17, 4):
        c.ball(x, -19, 3, 3.4, grey, 5, 7).line(x, -20, x, -17, grey[4])


@neck("garland")
def _(c):
    c.curve([(-15, -21), (-7, -15), (0, -14), (7, -15), (14, -21)], green[4], 3)
    for x, y, r in ((-12, -19, pink), (-5, -15, gold), (3, -15, bloom), (10, -18, blue)):
        c.disc(x, y, 1.6, r[3])


@neck("key")
def _(c):
    c.curve([(-12, -21), (-6, -15), (0, -14), (6, -15), (11, -21)], gold[3]).ring(-.5, -12, 2, gold[4]).rect(-1, -10, 1, 5, gold[4]).rect(0, -7, 2, 1, gold[4])
