"""What Clawd holds in his hand (sheet "tools", t_*). The anchor is the grip; the tools point up or to the right and the game turns them."""
from px import *

S = Sheet("tools")


def tool(name, frames=1, tpf=8):
    def deco(f):
        fs = []
        for i in range(frames):
            c = Canvas(96, 96, 0, (48, 60))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("t_" + name, fs, tpf=tpf)
    return deco


def shaft(c, x0, y0, x1, y1, ramp=wood, k=4, t=3):
    return c.line(x0, y0, x1, y1, ramp[k - 1], t).line(x0 - 1, y0, x1 - 1, y1, ramp[k + 1])


@tool("hammer")
def _(c):
    shaft(c, 0, 8, 0, -14).box(-7, -20, 14, 8, grey, 4).rect(5, -19, 3, 6, grey[3])


@tool("saw")
def _(c):
    c.poly([(2, -4), (28, 0), (28, 4), (2, 6)], grey[5]).line(2, -4, 28, 0, grey[7]).rrect(-6, -5, 9, 11, wood[4], 2).rect(-3, -2, 3, 5, 0)
    for x in range(4, 28, 3):
        c.set(x, 6 - (x - 2) // 13, grey[3])


@tool("iron")
def _(c):
    c.rrect(-3, -3, 12, 5, red[4], 1).rect(9, -2, 9, 3, grey[5]).rect(18, -1, 5, 1, glow[1])


@tool("pencil")
def _(c):
    c.line(-2, 4, 9, -9, gold[4], 3).line(-3, 3, 8, -10, gold[6]).rect(9, -12, 3, 3, pink[3]).rect(-4, 5, 2, 2, ink[2])


@tool("brush")
def _(c):
    c.line(-4, 6, 10, -10, wood[4], 2).rect(10, -13, 4, 4, grey[5]).poly([(12, -14), (18, -19), (15, -11)], blue[5])


@tool("book")
def _(c):
    c.poly([(-24, -8), (-13, -6), (-2, -8), (-2, 6), (-13, 8), (-24, 6)], red[3]).poly([(-22, -10), (-13, -8), (-13, 5), (-22, 3)], wood[8]).poly([(-4, -10), (-13, -8), (-13, 5), (-4, 3)], wood[7]).rect(-13, -8, 1, 13, wood[4])
    for y in range(-6, 3, 3):
        c.rect(-20, y, 5, 1, wood[4]).rect(-10, y, 4, 1, wood[4])


@tool("knife")
def _(c):
    c.rrect(-3, -4, 8, 4, ink[2], 1).poly([(5, -6), (19, -6), (21, 1), (5, 1)], grey[6]).rect(5, 0, 16, 1, grey[7]).rect(5, -6, 14, 1, grey[4])


@tool("ladle")
def _(c):
    shaft(c, 0, -16, 0, 8, wood, 4, 2).ball(3, 9, 5, 4, wood, 3, 5)


@tool("pan")
def _(c):
    c.rrect(-3, -2, 14, 4, wood[2], 1).ball(22, 0, 12, 5, ink, 1, 4).rect(11, -4, 22, 2, ink[4]).rect(13, -4, 18, 1, ink[2])


@tool("broom")
def _(c):
    shaft(c, 0, -24, 0, 12).poly([(-4, 12), (4, 12), (8, 24), (-8, 24)], sand[2]).rect(-4, 11, 9, 2, red[4])
    for x in range(-7, 8, 3):
        c.line(x // 2, 13, x, 23, sand[0])


@tool("mop")
def _(c):
    shaft(c, 0, -24, 0, 12, blue, 4).rect(-6, 12, 13, 2, grey[4])
    for x in range(-7, 8, 2):
        c.line(x // 2, 14, x, 22 + x % 3, grey[6 if x % 4 else 5], 2)


@tool("can")
def _(c):
    c.tube(4, -4, 14, 13, sea, 3, 6).rect(4, -4, 14, 1, sea[7]).line(18, 5, 27, -5, sea[4], 2).rect(26, -8, 3, 5, sea[5]).curve([(5, -3), (0, -10), (-5, 0), (4, 8)], sea[2], 2)


@tool("hoe")
def _(c):
    shaft(c, 0, 14, 0, -24).poly([(0, -27), (12, -25), (13, -18), (9, -21), (0, -22)], grey[5]).line(0, -27, 12, -25, grey[7])


@tool("sickle")
def _(c):
    shaft(c, 0, 8, 0, -8).curve([(0, -8), (4, -20), (16, -20), (20, -10)], grey[5], 3).curve([(0, -9), (4, -21), (16, -21), (20, -11)], grey[7])


@tool("axe")
def _(c):
    shaft(c, 0, 12, 0, -20).poly([(1, -22), (10, -26), (13, -17), (10, -9), (1, -13)], grey[5]).line(10, -26, 13, -17, grey[7]).line(13, -17, 10, -9, grey[7]).rect(-3, -21, 4, 8, grey[3])


@tool("pick")
def _(c):
    shaft(c, 0, 12, 0, -20).curve([(-16, -12), (-8, -20), (0, -22), (8, -20), (16, -12)], grey[4], 4).curve([(-16, -13), (-8, -21), (0, -23), (8, -21), (16, -13)], grey[7])


@tool("shovel")
def _(c):
    shaft(c, 0, -20, 0, 6).rect(-4, -23, 9, 3, wood[3]).poly([(-5, 6), (5, 6), (5, 14), (0, 20), (-5, 14)], grey[5]).line(-5, 6, -5, 14, grey[7]).rect(0, 7, 1, 10, grey[3])


@tool("net")
def _(c):
    shaft(c, 0, 12, 0, -18).ring(0, -26, 9, wood[2], 2)
    for x in range(-6, 8, 3):
        c.line(x, -32, x, -20, grey[6])
    for y in range(-32, -19, 3):
        c.line(-7, y, 7, y, grey[6])
    c.ring(0, -26, 9, wood[4], 1)


@tool("rod")
def _(c):
    c.line(0, 6, 5, -10, wood[3], 3).line(5, -10, 24, -38, wood[4], 2).line(24, -38, 28, -42, wood[5]).disc(3, 0, 2.5, grey[4]).set(2, -1, grey[7])


@tool("camera")
def _(c):
    c.box(-10, -7, 20, 13, ink, 3).rect(-6, -10, 8, 3, ink[2]).disc(0, 0, 5, grey[4]).disc(0, 0, 4, blue[2]).set(-2, -2, blue[7]).rect(6, -5, 2, 2, glow[0])


@tool("mic")
def _(c):
    c.line(0, 8, 0, -2, ink[2], 3).ball(0, -6, 4, 4, grey, 2, 5).rect(-3, -3, 7, 1, gold[4])


@tool("guitar")
def _(c):
    c.line(0, 0, 26, -14, wood[2], 3).ball(-6, 4, 10, 9, orange, 1, 4).ball(3, -1, 7, 7, orange, 1, 4).disc(-2, 1, 2, ink[1]).box(24, -19, 7, 6, wood, 3).line(-7, 3, 25, -14, grey[7])


@tool("flute")
def _(c):
    c.line(-2, 0, 22, 5, grey[4], 3).line(-2, -1, 22, 4, grey[7])
    for x in range(6, 22, 4):
        c.set(x, 1 + x // 5, ink[2])


@tool("stick")
def _(c):
    c.line(0, 4, -6, -12, wood[5], 2).disc(-6, -13, 1.6, wood[7])


@tool("baton")
def _(c):
    c.line(0, 0, 8, -16, grey[7]).disc(0, 1, 2, wood[4])


@tool("pad")
def _(c):
    c.rrect(-12, -5, 24, 11, grey[5], 3).rect(-10, -5, 20, 1, grey[7]).rect(-8, -1, 5, 1, ink[2]).rect(-6, -3, 1, 5, ink[2]).rect(4, 0, 2, 2, red[4]).rect(7, -3, 2, 2, blue[4]).line(0, -5, 2, -12, ink[3])


@tool("wand", 2, 10)
def _(c, i):
    c.line(0, 6, 6, -12, wood[2], 2).rect(0, 4, 2, 3, wood[4])
    c.poly([(7, -23), (9, -18), (14, -18), (10, -15), (12, -10), (7, -13), (2, -10), (4, -15), (0, -18), (5, -18)], glow[2]).set(7, -16, glow[9])
    if i:
        c.rect(15, -23, 1, 3, glow[3]).rect(14, -22, 3, 1, glow[3]).set(-2, -12, glow[8])


@tool("fan")
def _(c):
    c.poly([(0, 2), (-13, -13), (-5, -18), (5, -18), (13, -13)], wood[7])
    for x in (-12, -6, 0, 6, 12):
        c.line(0, 2, x, -17 + abs(x) // 3, wood[4])
    c.disc(4, -12, 2, red[4])


@tool("tooth")
def _(c):
    c.line(-8, 1, 12, 1, sea[5], 2).rect(-9, -2, 6, 3, grey[7]).rect(-8, -3, 4, 1, mint[3])


@tool("umbrella")
def _(c):
    c.line(0, 8, 0, -22, wood[2], 2).ball(0, -20, 30, 15, red, 2, 5, .3, lambda x, y: y < -20)
    for x in range(-24, 25, 12):
        c.ball(x, -20, 6, 2.6, red, 3, 5).line(0, -34, x, -21, red[2])
    c.rect(-1, -38, 2, 4, wood[2]).curve([(0, 8), (3, 11), (6, 8)], wood[2], 2)


@tool("hoop")
def _(c):
    c.ring(-20, 18, 26, pink[2], 3, 6).ring(-20, 18, 26, pink[4], 1, 6)


@tool("barbell")
def _(c):
    c.rect(-46, -2, 60, 3, grey[5]).rect(-46, -2, 60, 1, grey[7])
    for x in (-47, -41, 5, 11):
        c.box(x, -10, 4, 18, ink, 3)


@tool("lantern", 2, 14)
def _(c, i):
    c.line(0, 0, 0, -6, wood[2]).line(0, -6, 7, -6, wood[2]).line(7, -6, 7, -2, ink[2]).rrect(2, -2, 11, 13, red[3], 3).rect(5, 0, 5, 9, glow[2 if i else 1]).rect(4, -3, 7, 2, gold[4]).rect(4, 11, 7, 2, gold[4])


@tool("torch", 3, 6)
def _(c, i):
    c.line(0, 8, 0, -6, wood[3], 3).poly([(-5, -6), (i - 1, -20), (5, -6)], glow[0]).poly([(-3, -6), (i, -15), (3, -6)], glow[1]).poly([(-1, -6), (0, -11), (2, -6)], glow[2])


@tool("balloon")
def _(c):
    c.line(0, 4, 4, -26, grey[4]).ball(5, -36, 9, 11, red, 3, 6, .2)


@tool("sparkler", 3, 4)
def _(c, i):
    c.line(0, 4, 5, -8, grey[4])
    for k in range(10):
        a, q = (k + i / 3) / 10 * math.tau, 4 + (k * 5 + i * 3) % 7
        c.line(6, -10, round(6 + math.cos(a) * q), round(-10 + math.sin(a) * q), glow[2 if (k + i) % 2 else 3])


@tool("flag")
def _(c):
    c.line(0, 8, 0, -24, wood[3], 2).poly([(1, -24), (18, -19), (1, -13)], red[4]).line(1, -24, 18, -19, red[6])


@tool("gift")
def _(c):
    c.box(-18, -10, 18, 14, red, 4).rect(-11, -10, 4, 14, gold[4]).rect(-18, -5, 18, 3, gold[4]).curve([(-9, -10), (-15, -17), (-9, -13)], gold[5], 2).curve([(-9, -10), (-3, -17), (-9, -13)], gold[5], 2)


@tool("letter")
def _(c):
    c.box(-18, -8, 18, 12, wood, 7).line(-18, -8, -9, -2, wood[4]).line(-1, -8, -9, -2, wood[4]).disc(-9, -2, 1.6, red[4])


@tool("cookpot")
def _(c):
    c.tube(-22, -8, 24, 14, grey, 3, 6).rect(-23, -9, 26, 3, grey[4]).rect(-23, -9, 26, 1, grey[7]).rect(-26, -5, 4, 3, ink[2]).rect(2, -5, 4, 3, ink[2])


@tool("tray")
def _(c):
    c.poly([(-26, -2), (8, -2), (5, 3), (-23, 3)], wood[4]).rect(-26, -3, 35, 1, wood[6])


@tool("flask")
def _(c):
    c.poly([(-2, -8), (2, -8), (7, 4), (5, 7), (-5, 7), (-7, 4)], purple[4]).rect(-2, -12, 5, 5, grey[6]).rect(-3, -13, 7, 2, wood[4]).rect(-4, 1, 2, 3, purple[7]).rect(1, 3, 2, 2, pink[4])
