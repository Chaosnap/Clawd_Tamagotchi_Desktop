"""The kitchen from close by (sheet "kitchen", names c_...): what he cooks with. In the game a pixel of these is 4 x 4 pixels of the
window, as in the rooms. Flat colours, two or three shades, no outlines. Anchor: middle of the lower edge."""
from px import *

S = Sheet("kitchen")


def new(name, w, h, frames=1, tpf=8, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h, 0, (w // 2, h))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("c_" + name, fs, tpf=tpf, **meta)
        return f
    return do


@new("board", 46, 8)
def board(c):
    c.rect(-23, -8, 46, 5, wood[6]).rect(-23, -3, 46, 3, wood[4]).rect(-23, -8, 46, 1, wood[7])
    c.rect(17, -7, 3, 2, wood[4])
    for x, y, w in ((-18, -6, 12), (-3, -5, 14), (-14, -4, 9)):
        c.rect(x, y, w, 1, wood[5])


@new("knife", 28, 10)
def knife(c):
    c.poly([(-14, -8), (5, -8), (5, -1), (-10, -1)], grey[5]).rect(-10, -2, 16, 2, grey[7]).rect(-13, -9, 19, 1, grey[4])
    c.rect(6, -9, 8, 4, wood[3]).rect(6, -9, 8, 1, wood[4]).rect(5, -9, 1, 6, grey[3])


def pan_body(c, w, h, ramp, k):
    c.rrect(-w // 2, -h, w, h, ramp[k], 3).rect(-w // 2, -h, w, 3, ramp[k])
    c.rect(-w // 2 + 3, -h + 4, 4, h - 7, ramp[k + 1]).rect(w // 2 - 4, -h + 3, 4, h - 5, ramp[k - 1])


@new("pot", 48, 22)
def pot(c):
    for s in (-1, 1):
        c.rect(s * 21 - 2, -17, 5, 3, crab[1]).rect(s * 22 - 1, -16, 3, 5, crab[1])
    pan_body(c, 38, 20, red, 3)
    c.rect(-20, -21, 40, 3, red[4]).rect(-18, -20, 36, 1, red[1])


@new("lid", 40, 10)
def lid(c):
    c.poly([(-19, -2), (-12, -6), (11, -6), (18, -2)], red[4]).rect(-19, -2, 39, 2, red[2]).rect(-12, -6, 8, 1, red[5])
    c.rect(-3, -9, 6, 3, ink[2]).rect(-3, -9, 6, 1, ink[3])


@new("wok", 64, 14)
def wok(c):
    c.poly([(-23, -11), (22, -11), (14, -1), (-15, -1)], grey[1]).rect(-15, -2, 30, 2, grey[0])
    c.rect(-25, -13, 50, 3, grey[3]).rect(-23, -12, 46, 1, grey[0]).poly([(-21, -9), (-17, -9), (-11, -3), (-13, -3)], grey[2])
    c.rect(24, -13, 5, 2, grey[2]).rect(28, -14, 4, 3, wood[3]).rect(28, -14, 4, 1, wood[4])


@new("steamer", 40, 24)
def steamer(c):
    for j in (0, 1):
        y = -12 - j * 10
        c.rect(-19, y, 38, 10, sand[2]).rect(-19, y, 38, 2, sand[4]).rect(-19, y + 8, 38, 2, sand[1])
        for x in range(-17, 18, 5):
            c.rect(x, y + 2, 1, 6, sand[1])
    c.rect(-20, -2, 40, 2, wood[3])


@new("steamlid", 40, 9)
def steamlid(c):
    c.poly([(-18, -2), (-13, -6), (12, -6), (17, -2)], sand[3]).rect(-19, -2, 38, 2, sand[1]).rect(-13, -6, 26, 1, sand[4])
    for x in range(-10, 11, 5):
        c.rect(x, -5, 1, 3, sand[2])
    c.rect(-2, -9, 5, 3, wood[3])


@new("oven", 62, 44)
def oven(c):
    c.rect(-31, -44, 62, 44, brick[3]).rect(-31, -44, 62, 3, brick[4]).rect(-31, -3, 62, 3, brick[1])
    for j in range(7):
        for i in range(-31 + (j % 2) * 5, 31, 10):
            c.rect(i, -41 + j * 6, 1, 6, brick[2])
        c.rect(-31, -36 + j * 6, 62, 1, brick[2])
    c.rrect(-23, -36, 46, 31, grey[2], 5).rect(-23, -16, 46, 11, grey[2])
    c.rrect(-20, -33, 40, 27, grey[0], 4).rect(-20, -14, 40, 8, grey[0])
    c.rect(-25, -5, 50, 2, grey[4])


@new("fryer", 52, 20)
def fryer(c):
    c.rect(-24, -16, 48, 16, grey[4]).rect(-24, -16, 48, 1, grey[6]).rect(18, -15, 6, 13, grey[3]).rect(-24, -2, 48, 2, grey[2])
    c.rect(-26, -19, 52, 4, grey[5]).rect(-23, -18, 46, 2, orange[2]).rect(-23, -18, 46, 1, orange[3])
    c.rect(-8, -9, 16, 5, grey[2]).rect(-6, -7, 3, 1, glow[2]).rect(-1, -7, 3, 1, glow[4])


@new("teapot", 34, 24)
def teapot(c):
    c.rrect(-12, -18, 22, 17, sea[4], 5).rect(-9, -17, 6, 12, sea[5]).rect(5, -15, 4, 12, sea[3]).rect(-8, -2, 14, 2, sea[2])
    c.poly([(-12, -8), (-16, -14), (-13, -15), (-9, -9)], sea[4]).rect(-17, -16, 5, 2, sea[5])
    c.ring(12, -10, 5, sea[3], 2).rect(-7, -20, 12, 3, sea[5]).rect(-3, -23, 4, 3, wood[4])


@new("cup", 16, 15)
def cup(c):
    c.rect(-7, -14, 1, 13, grey[7]).rect(6, -14, 1, 13, grey[6]).rect(-6, -2, 12, 1, grey[6]).rect(-7, -1, 14, 1, grey[4])


@new("blender", 30, 44)
def blender(c):
    c.poly([(-9, -14), (8, -14), (11, 0), (-12, 0)], crab[3]).rect(-12, -2, 24, 2, crab[1]).rect(-7, -13, 4, 9, crab[4])
    c.disc(0, -7, 3, wood[8]).rect(0, -9, 1, 2, ink[1])
    c.rect(-10, -37, 1, 22, grey[7]).rect(9, -37, 1, 22, grey[6]).rect(-9, -16, 18, 2, grey[4])
    c.rect(-11, -40, 22, 3, ink[2]).rect(-3, -43, 6, 3, ink[2]).rect(-11, -40, 22, 1, ink[3]).rect(10, -34, 3, 2, grey[5]).rect(12, -34, 1, 14, grey[5]).rect(10, -21, 3, 2, grey[5])


@new("bowl", 42, 18)
def bowl(c):
    c.poly([(-19, -14), (18, -14), (11, -2), (-12, -2)], blue[5]).rect(-10, -2, 20, 2, blue[3]).rect(-21, -17, 42, 4, blue[6]).rect(-19, -16, 38, 1, blue[3])
    c.poly([(-16, -11), (-13, -11), (-9, -5), (-11, -5)], blue[6])
    for x in range(-13, 14, 6):
        c.rect(x, -9, 2, 2, wood[8])


@new("salt", 12, 16)
def salt(c):
    c.rrect(-5, -16, 10, 5, grey[5], 2).rect(-3, -15, 1, 1, ink[2]).rect(0, -15, 1, 1, ink[2]).rect(3, -14, 1, 1, ink[2])
    c.rect(-5, -11, 10, 11, wood[8]).rect(3, -11, 2, 11, wood[7]).rect(-5, -7, 10, 3, sea[4]).rect(-5, -1, 10, 1, wood[6])


@new("plate", 38, 6)
def plate(c):
    c.rect(-19, -5, 38, 2, grey[7]).rect(-15, -3, 30, 2, grey[5]).rect(-8, -1, 16, 1, grey[4]).rect(-19, -5, 38, 1, wood[8])


@new("stove", 68, 12)
def stove(c):
    c.rect(-34, -12, 68, 12, grey[1]).rect(-34, -12, 68, 2, grey[3]).rect(-26, -14 + 2, 52, 2, grey[0])
    for x in range(-24, 25, 8):
        c.rect(x, -12, 3, 2, grey[4])
    for x, k in ((-26, 5), (-14, 5), (12, 5), (24, 5)):
        c.rect(x - 1, -7, 4, 4, grey[k]).rect(x, -7, 1, 2, red[3])


@new("window", 50, 40)
def window(c):
    c.rect(-23, -34, 46, 2, wood[4])
    for x in (-23, -1, 21):
        c.rect(x, -34, 2, 32, wood[4])
    c.rect(-23, -18, 46, 2, wood[4]).rect(-25, -3, 50, 3, wood[5]).rect(-25, -1, 50, 1, wood[3])
    c.rect(-25, -38, 50, 2, wood[3])
    for i in range(12):
        x = -24 + i * 4
        k = red[4] if i % 2 else wood[8]
        c.rect(x, -36, 4, 8 + (i % 2), k).rect(x, -36, 4, 1, wood[5])


@new("shelf", 58, 24)
def shelf(c):
    c.rect(-29, -5, 58, 3, wood[5]).rect(-29, -3, 58, 1, wood[3])
    for x in (-22, 19):
        c.rect(x, -2, 3, 2, wood[3])
    for x, w, h, r, k in ((-26, 9, 11, red, 3), (-15, 8, 9, gold, 3), (-5, 9, 13, green, 4), (6, 8, 10, blue, 5), (16, 9, 12, crab, 3)):
        c.rect(x, -5 - h, w, h, r[k]).rect(x + w - 2, -5 - h, 2, h, r[k - 1]).rect(x + 1, -7 - h, w - 2, 2, wood[3]).rect(x + 1, -1 - h, w - 3, 3, wood[8])


@new("rail", 60, 22)
def rail(c):
    c.rect(-30, -21, 60, 2, grey[4])
    c.rect(-24, -19, 1, 4, grey[4]).rect(-25, -15, 3, 6, wood[4]).rrect(-27, -9, 7, 7, grey[5], 3)
    c.rect(-10, -19, 1, 4, grey[4]).rect(-11, -15, 3, 7, wood[4]).rect(-13, -8, 7, 8, grey[5]).rect(-11, -7, 1, 5, grey[3]).rect(-9, -7, 1, 5, grey[3])
    c.rect(4, -19, 1, 4, grey[4]).disc(4, -8, 6, grey[2]).disc(4, -8, 4, grey[1]).rect(3, -16, 3, 3, wood[3])
    c.rect(19, -19, 9, 14, red[4]).rect(19, -14, 9, 2, wood[8]).rect(19, -9, 9, 2, wood[8]).rect(27, -19, 1, 14, red[2])
