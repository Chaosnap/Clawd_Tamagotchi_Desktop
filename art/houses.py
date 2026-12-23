"""Houses, stalls and other big things of the world (sheet "houses", names w_...). Anchor: middle of the lower edge of the front wall.
foot as in nature.py. door: x of the door, width. light: x, y, radius, colour, strength. smoke: x, y of a chimney."""
from px import *

S = Sheet("houses")


def new(name, w, h, frames=1, tpf=8, base=4, **meta):
    def deco(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h, 0, (w // 2, h - base))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("w_" + name, fs, tpf=tpf, **meta)
    return deco


# ---- pieces
def pane(c, x, y, w, h, frame=wood, k=6, cross=True, box=None):
    """A window with its frame; box: ramp of the flowers under it."""
    c.rect(x - 2, y - 2, w + 4, h + 4, frame[k - 3]).rect(x - 2, y - 2, w + 4, 1, frame[k - 1]).rect(x - 1, y - 1, w + 2, h + 2, frame[k])
    c.rect(x, y, w, h, glass[1]).rect(x, y, w, 2, glass[0])
    for i in range(w):
        for j in range(h):
            if 3 <= (i + j) % (w + 2) <= 5 and j > 1:
                c.set(x + i, y + j, glass[2])
    if cross:
        c.rect(x + w // 2 - (w % 2 == 0), y, 1 + (w % 2 == 0), h, frame[k]).rect(x, y + h // 2, w, 1, frame[k])
    c.rect(x - 3, y + h + 2, w + 6, 2, frame[k - 1]).rect(x - 3, y + h + 3, w + 6, 1, frame[k - 3])
    if box:
        c.rect(x - 2, y + h + 2, w + 4, 5, wood[3]).rect(x - 2, y + h + 2, w + 4, 1, wood[5]).rect(x - 2, y + h + 6, w + 4, 1, wood[1])
        for i in range(-2, w + 2):
            c.set(x + i, y + h + 1 - int(hashed(i, x) * 3), green[4 + (i % 3 == 0)]).set(x + i, y + h + 1, green[3])
        for i in range(-1, w + 1, 4):
            c.rect(x + i, y + h - 2 - int(hashed(i, x, 2) * 2), 2, 2, box[len(box) - 2]).set(x + i, y + h - 2 - int(hashed(i, x, 2) * 2), box[len(box) - 1])
    return c


def door(c, x, y, w, h, ramp=wood, k=3, arch=True, hole=True):
    """(x, y): lower middle."""
    l = x - w // 2
    r = 5 if arch else 1
    c.rrect(l - 2, y - h - 2, w + 4, h + 2, wood[1], r + 1).rect(l - 2, y - 6, w + 4, 6, wood[1])
    c.rrect(l, y - h, w, h, ramp[k], r).rect(l, y - 6, w, 6, ramp[k])
    for i in range(l + 4, l + w, 4):
        c.rect(i, y - h + 1, 1, h - 1, ramp[k - 1])
    c.rect(l, y - h + 5, 1, h - 5, ramp[k + 1]).rect(l + w - 1, y - h + 5, 1, h - 5, ramp[k - 2])
    if hole:
        c.disc(x - .5, y - h + 8, 3, wood[1]).disc(x - .5, y - h + 8, 2, glass[1]).set(x - 1, y - h + 7, glass[2])
    c.rect(l + w - 4, y - h // 2 + 1, 2, 2, gold[5]).set(l + w - 3, y - h // 2 + 2, gold[2])
    return c


def plaster(c, x, y, w, h, ramp=wood, k=7, seed=1, beams=wood, shade=5):
    """A wall in daylight: shadow under the roof, stains, timber."""
    c.rect(x, y, w, h, ramp[k]).speckle(x, y, w, h, ramp[k - 1], .03, seed, size=2).speckle(x, y, w, h, ramp[k + 1], .03, seed + 1, size=2)
    c.rect(x, y, w, shade, ramp[k - 2]).dither(x, y + shade, w, 2, ramp[k - 2], 8).rect(x + w - 2, y, 2, h, ramp[k - 1])
    if beams:
        c.rect(x, y, 3, h, beams[3]).rect(x, y, 1, h, beams[4]).rect(x + w - 3, y, 3, h, beams[2])
    return c


def footing(c, x, y, w, h=7, seed=2):
    """Stones under a wall; y is the ground."""
    return c.bricks(x, y - h, w, h, stone, 3, 9, 4, seed).rect(x, y - 1, w, 1, stone[0])


def gable(c, x, y, w, h, ramp, k, over=8, tw=8, th=6, seed=1, slope=None):
    """A roof seen from the front: ridge at y, eaves at y + h; w is the width of the ridge."""
    out = slope if slope is not None else over
    c.shingles(x, y, w, h, ramp, k, tw, th, seed, out, out)
    c.rect(x - 1, y - 2, w + 2, 3, ramp[k + 1]).rect(x - 1, y - 2, w + 2, 1, ramp[k + 2]).rect(x - 1, y + 1, w + 2, 1, ramp[k - 2])
    c.rect(x - out - 1, y + h, w + 2 * out + 2, 2, ramp[k - 1]).rect(x - out - 1, y + h + 1, w + 2 * out + 2, 1, ramp[k - 3])
    return c


def chimney(c, x, y, h, w=10):
    c.bricks(x, y - h, w, h, brick, 2, 6, 4, x).rect(x - 1, y - h - 3, w + 2, 3, stone[3]).rect(x - 1, y - h - 3, w + 2, 1, stone[5]).rect(x + 2, y - h - 4, w - 4, 1, ink[1]).shade(x + w - 2, y - h, 2, h)
    return c


def lampion(c, x, y, ramp=red, k=4, lit=glow[2]):
    """A small hanging lantern."""
    return c.rect(x, y - 3, 1, 3, wood[1]).rrect(x - 3, y, 7, 8, ramp[k], 2).rect(x - 1, y + 1, 3, 6, lit).rect(x - 2, y, 5, 1, gold[4]).rect(x - 2, y + 7, 5, 1, gold[4]).rect(x, y + 8, 1, 3, gold[3])


def wood_wall(c, x, y, w, h, ramp=wood, k=4, n=6, seed=1, upright=False):
    return c.planks(x, y, w, h, ramp, k, n, seed, upright).shade(x, y, w, 4, -1).dither(x, y + 4, w, 2, ramp[k - 1], 8)


# ---- Clawd's home: the roof has his colour and two windows like his eyes
@new("home", 212, 176, foot=[-82, -30, 164, 32], door=[-28, 20], smoke=[62, -150], light=[[-28, -30, 70, glow[2], 150], [30, -26, 60, glow[2], 130], [74, -22, 44, glow[2], 110], [-22, -96, 40, glow[2], 80], [18, -96, 40, glow[2], 80]])
def _(c):
    # kitchen wing on the right
    plaster(c, 58, -44, 40, 44, seed=5)
    footing(c, 58, 0, 40)
    chimney(c, 58, -100, 44, 12)
    gable(c, 54, -78, 40, 34, crab, 3, 10, seed=5)
    pane(c, 70, -31, 14, 13, box=bloom)
    # the main house
    plaster(c, -72, -58, 132, 58, seed=3)
    footing(c, -72, 0, 132, 8)
    for x in (-50, 4):
        c.rect(x, -58, 3, 50, wood[3]).rect(x, -58, 1, 50, wood[5])
    c.rect(-72, -34, 22, 2, wood[3]).rect(7, -10, 53, 2, wood[3])
    gable(c, -62, -118, 112, 62, crab, 3, 20, 10, 7, 3)
    c.shade(-82, -62, 152, 6, -1, 8)
    # dormer windows like eyes
    for x in (-32, 8):
        c.rect(x - 3, -107, 26, 27, crab[1]).rect(x - 2, -106, 24, 25, wood[7]).rect(x - 2, -106, 24, 2, wood[8])
        c.rect(x + 2, -102, 16, 16, ink[1]).rect(x + 3, -101, 14, 14, glass[0]).rect(x + 3, -101, 14, 3, glass[1]).rect(x + 4, -100, 4, 4, glass[2]).rect(x + 9, -101, 2, 14, wood[7]).rect(x + 3, -95, 14, 1, wood[7])
        c.poly([(x - 8, -106), (x + 10, -120), (x + 28, -106)], crab[4]).line(x - 8, -106, x + 10, -120, crab[6]).line(x + 10, -120, x + 28, -106, crab[2]).rect(x - 8, -106, 37, 2, crab[1])
        c.disc(x + 9.5, -111, 2, crab[2])
    # door with a small porch
    c.rect(-46, -4, 40, 4, wood[4]).rect(-46, -4, 40, 1, wood[6]).rect(-48, 0, 44, 4, wood[3]).rect(-48, 0, 44, 1, wood[5])
    door(c, -26, -4, 22, 34, sea, 3)
    c.poly([(-48, -42), (-26, -53), (-4, -42)], crab[3]).line(-48, -42, -26, -53, crab[5]).rect(-50, -42, 49, 3, crab[1]).rect(-50, -42, 49, 1, crab[4])
    for x in (-46, -8):
        c.rect(x, -39, 3, 35, wood[4]).rect(x, -39, 1, 35, wood[6])
    lampion(c, -26 + 16, -38, gold, 3)
    # window, bench and pots
    pane(c, 18, -40, 26, 18, box=pink)
    c.rect(-68, -28, 14, 14, wood[2]).rect(-67, -27, 12, 12, glass[1]).rect(-67, -27, 12, 2, glass[0]).line(-66, -18, -60, -26, glass[2], 2).rect(-62, -27, 2, 12, wood[5])
    for x, r in ((-66, bloom), (14, gold), (48, red)):
        c.poly([(x, -7), (x + 10, -7), (x + 8, 1), (x + 2, 1)], orange[1]).rect(x - 1, -8, 12, 2, orange[2]).foliage([(x + 5, -12, 6, 5)], green, x + 99, 3, 6)
        for i in range(3):
            c.rect(x + 1 + i * 3, -14 + i % 2 * 3, 2, 2, r[len(r) - 2])
    c.foliage([(56, -40, 5, 9), (57, -54, 4, 8), (55, -28, 5, 8), (56, -14, 6, 9)], green, 7, 2, 6)


# ---- the farm
@new("barn", 184, 164, foot=[-78, -30, 156, 32], door=[0, 34], light=[[0, -70, 60, glow[2], 110]])
def _(c):
    wood_wall(c, -76, -70, 152, 70, red, 3, 8, 3, True)
    footing(c, -76, 0, 152)
    c.shingles(-46, -140, 92, 24, stone, 3, 9, 6, 5, 26, 26).shingles(-72, -116, 144, 46, stone, 3, 9, 6, 6, 14, 14)
    c.rect(-48, -142, 96, 3, stone[5]).rect(-87, -70, 174, 3, stone[1])
    c.poly([(-38, -70), (-38, -100), (-1, -124), (37, -100), (37, -70)], red[3])
    for x in range(-36, 37, 8):
        c.rect(x, -100 - max(0, 18 - abs(x) // 2), 1, 30 + max(0, 18 - abs(x) // 2), red[2])
    c.line(-38, -100, -1, -124, wood[8], 3).line(-1, -124, 37, -100, wood[8], 3).rect(-39, -100, 3, 31, wood[7]).rect(36, -100, 3, 31, wood[7]).rect(-39, -72, 78, 3, wood[8])
    c.rrect(-10, -104, 20, 20, wood[8], 2).rect(-8, -102, 16, 16, ink[2]).rect(-8, -102, 16, 5, glass[0]).rect(-1, -102, 2, 16, wood[8]).rect(-8, -95, 16, 2, wood[8])
    c.rect(-32, -52, 64, 52, wood[8]).rect(-29, -49, 28, 49, red[2]).rect(1, -49, 28, 49, red[2])
    for x in (-29, 1):
        c.line(x, -49, x + 27, -1, wood[7], 3).line(x + 27, -49, x, -1, wood[7], 3).frame(x, -49, 28, 49, wood[7], 2)
    pane(c, -64, -42, 18, 16, wood, 7)
    pane(c, 46, -42, 18, 16, wood, 7)
    c.ball(-52, -4, 12, 7, sand, 0, 3, .6).ball(58, -5, 14, 9, sand, 0, 3, .6)


@new("coop", 108, 96, foot=[-42, -20, 84, 22], door=[-14, 14], light=[[18, -26, 36, glow[2], 110]])
def _(c):
    for x in (-38, 34):
        c.rect(x, -8, 4, 8, wood[2])
    wood_wall(c, -42, -44, 84, 38, wood, 5, 6, 4)
    gable(c, -36, -76, 72, 32, gold, 3, 14, 8, 6, 4)
    c.rrect(-21, -26, 14, 20, wood[1], 4).rect(-20, -8, 12, 2, wood[1]).poly([(-20, -6), (-8, -6), (-2, 3), (-28, 3)], wood[4])
    for y in (-3, 0):
        c.rect(-25, y, 21, 1, wood[2])
    pane(c, 10, -30, 16, 12, wood, 7)
    c.disc(-14, -60, 5, wood[7]).disc(-14, -60, 4, wood[2]).ball(32, -4, 8, 5, sand, 0, 3, .6)


@new("greenhouse", 168, 124, foot=[-72, -34, 144, 36], door=[0, 20], light=[[-30, -40, 60, glow[3], 90], [30, -40, 60, glow[3], 90]])
def _(c):
    footing(c, -72, 0, 144, 12)
    c.rect(-72, -60, 144, 48, glass[1])
    c.poly([(-72, -60), (-46, -100), (45, -100), (71, -60)], glass[1])
    c.foliage([(-52, -22, 16, 12), (-28, -26, 14, 15), (34, -24, 16, 14), (56, -22, 12, 11)], green, 5, 2, 6)
    for x, y, r in ((-54, -28, red), (-30, -36, gold), (36, -34, red), (52, -28, pink), (-42, -20, orange)):
        c.disc(x, y, 2, r[4]).set(x, y - 1, r[5])
    for y in range(-100, -12):
        for x in range(-72, 72):
            if c.get(x, y) in glass and (x + y * 2) % 46 in (3, 4, 5, 9):
                c.set(x, y, glass[2])
    for x in range(-72, 73, 24):
        c.line(int(x * .635), -100, x, -60, grey[6], 2).rect(x - 1, -60, 2, 48, grey[6]).rect(x + 1, -60, 1, 48, grey[4])
    for y in (-100, -80, -60, -36):
        w = 46 + int(max(0, (min(y, -60) + 100)) * .65)
        c.rect(-w, y, 2 * w, 2, grey[7]).rect(-w, y + 2, 2 * w, 1, grey[4])
    c.rect(-13, -48, 26, 48, grey[6]).rect(-10, -45, 20, 45, glass[1]).rect(-10, -45, 20, 4, glass[2]).rect(-1, -45, 2, 45, grey[6]).rect(3, -22, 2, 4, gold[4])


@new("silo", 64, 156, foot=[-22, -16, 44, 18])
def _(c):
    c.tube(-22, -112, 44, 112, grey, 3, 6)
    for y in range(-108, 0, 10):
        c.rect(-22, y, 44, 1, grey[3])
    c.ball(-.5, -112, 22, 22, red, 2, 5, .4, lambda x, y: y < -110).rect(-23, -112, 46, 3, red[1]).rect(-2, -138, 4, 5, red[5]).rect(6, -106, 7, 106, grey[3])
    for y in range(-104, 0, 5):
        c.rect(7, y, 5, 1, grey[6])
    footing(c, -23, 0, 46, 8)


@new("seedshop", 128, 124, foot=[-50, -24, 100, 26], door=[-20, 18], light=[[-20, -28, 50, glow[2], 130], [26, -28, 50, glow[2], 120]])
def _(c):
    wood_wall(c, -50, -52, 100, 52, wood, 5, 7, 7)
    footing(c, -50, 0, 100)
    gable(c, -40, -98, 80, 46, green, 4, 18, 9, 6, 7)
    door(c, -20, -2, 18, 32, green, 3)
    pane(c, 10, -40, 28, 18, wood, 7, box=gold)
    c.rrect(-26, -84, 50, 20, wood[2], 2).rrect(-25, -83, 48, 18, wood[6], 2).line(-6, -68, -6, -76, green[3], 2).poly([(-5, -75), (3, -81), (6, -77)], green[5]).poly([(-7, -74), (-15, -79), (-17, -75)], green[4]).disc(14, -73, 3, gold[4]).disc(-20, -71, 2, orange[3])
    for x, r in ((-44, orange), (42, red)):
        c.rect(x - 6, -9, 13, 10, wood[4]).rect(x - 6, -9, 13, 1, wood[6]).rect(x - 6, -4, 13, 1, wood[2])
        for i in range(4):
            c.disc(x - 4 + i * 3, -11 - i % 2, 2, r[3 + i % 2])


@new("well", 60, 72, foot=[-20, -14, 40, 16])
def _(c):
    for x in (-19, 15):
        c.rect(x, -46, 4, 36, wood[3]).rect(x, -46, 1, 36, wood[5])
    c.shingles(-14, -62, 28, 18, crab, 3, 6, 5, 2, 12, 12).rect(-15, -63, 30, 2, crab[5]).rect(-26, -45, 53, 2, crab[1])
    c.tube(-16, -36, 32, 5, wood, 2, 5, True).line(0, -32, 0, -20, sand[1]).box(-4, -21, 9, 7, wood, 4)
    c.ball(-.5, -12, 20, 7, stone, 2, 4).ball(-.5, -12, 15, 4, water, 0, 2).bricks(-20, -11, 40, 12, stone, 3, 9, 5, 5).rect(-20, 0, 40, 1, stone[0])


@new("shipbox", 52, 40, foot=[-20, -12, 40, 14])
def _(c):
    c.slab(-20, -26, 40, 11, 15, wood, 4).planks(-19, -14, 38, 12, wood, 4, 6, 4, False).rect(-21, -26, 42, 3, wood[6]).rect(-3, -17, 6, 5, gold[4]).rect(-1, -15, 2, 2, wood[1])
    c.text(-13, -9, "OUT", wood[1])


@new("beehive", 36, 44, foot=[-12, -8, 24, 10])
def _(c):
    c.rect(-9, -5, 3, 5, wood[2]).rect(6, -5, 3, 5, wood[2])
    for i, y in enumerate((-29, -21, -13)):
        c.box(-12, y, 24, 8, wood, 6 if i != 1 else 5)
    c.rect(-14, -33, 28, 4, grey[5]).rect(-14, -33, 28, 1, grey[7]).rect(-5, -8, 10, 2, ink[1]).rect(-6, -6, 12, 1, wood[7])


@new("windmill", 132, 188, 4, 10, foot=[-30, -20, 60, 22], door=[0, 16], light=[[0, -60, 40, glow[2], 100]])
def _(c, i):
    c.poly([(-32, 0), (31, 0), (21, -112), (-22, -112)], wood[7]).poly([(6, 0), (31, 0), (21, -112), (8, -112)], wood[6]).dither(0, -112, 8, 112, wood[6], 8).line(-32, 0, -22, -112, wood[8])
    for y in range(-104, -6, 12):
        c.rect(-24 + y // -14, y, 48 + (y + 104) // 6, 1, wood[5])
    footing(c, -33, 0, 66, 9)
    c.poly([(-27, -110), (26, -110), (16, -134), (-17, -134)], sea[3]).shingles(-17, -134, 34, 24, sea, 3, 8, 6, 3, 10, 10).rect(-18, -136, 36, 3, sea[5])
    door(c, 0, 0, 16, 28, wood, 3)
    pane(c, -7, -62, 13, 13, wood, 5)
    for q in range(4):
        a = math.tau * (q / 4 + i / 16)
        dx, dy = math.cos(a), math.sin(a)
        for s in range(8, 62):
            for t in range(0, 11):
                x, y = dx * s - dy * t, dy * s + dx * t
                if t < 2:
                    c.set(x, y - 116, wood[3])
                elif s > 14:
                    c.set(x, y - 116, wood[8] if (s % 8 and t % 5) else wood[4])
    c.disc(0, -116, 5, wood[2]).disc(-.5, -116.5, 3, wood[4])


# ---- the town
@new("pagu", 240, 232, base=6, foot=[-62, -28, 124, 30], door=[-14, 24], light=[[-14, -34, 70, glow[2], 150], [32, -40, 56, glow[2], 130], [-54, -46, 40, glow[1], 110], [14, -92, 36, glow[2], 90]])
def _(c):
    """A hollow giant tree: the shop of the hermit crab."""
    for y in range(-126, 5):
        t = -y / 126
        w = 52 + (max(0, 1 - t * 3.4) ** 2) * 42 + math.sin(y / 9) * 2 - t * 10
        for x in range(round(-w), round(w)):
            u = x / w
            s = 3.4 - u * 1.5 + math.sin((x + math.sin(y / 17) * 5) / 3.6) * .55 + (hashed(x // 2, y // 7) - .5) * 1.2
            c.set(x, y, wood[int(clamp(s, 1, 5))])
    for x0, x1, x2 in ((-40, -74, -96), (38, 70, 92), (-20, -44, -60), (24, 40, 58)):
        c.curve([(x0, -8), (x1, 0), (x2, 4)], wood[2], 5).curve([(x0, -10), (x1, -2), (x2, 2)], wood[4], 2)
    c.foliage([(-78, -128, 32, 24), (76, -132, 32, 25), (-46, -160, 38, 32), (42, -164, 38, 32), (0, -142, 44, 34), (-4, -194, 36, 26), (-88, -150, 20, 16), (90, -156, 20, 16), (52, -196, 22, 17), (-50, -196, 22, 17), (0, -118, 34, 15)], leaf, 8, 1, 6, .42, 4)
    door(c, -14, 0, 26, 40, orange, 2)
    c.ring(32, -42, 15, wood[2], 3).disc(32, -42, 12, glass[1]).rect(20, -52, 24, 4, glass[0]).line(25, -36, 35, -50, glass[2], 3).rect(31, -54, 2, 25, wood[5]).rect(20, -43, 25, 2, wood[5])
    c.ring(14, -94, 9, wood[2], 2).disc(14, -94, 7, glass[1]).line(11, -90, 16, -98, glass[2], 2)
    # sign: a shell
    c.rect(-68, -72, 26, 3, wood[2]).rrect(-68, -66, 28, 22, wood[3], 3).rrect(-67, -65, 26, 20, wood[7], 3).line(-64, -69, -64, -66, ink[1]).line(-45, -69, -45, -66, ink[1])
    c.ball(-54, -55, 8, 7, orange, 2, 5).curve([(-60, -55), (-54, -61), (-49, -56), (-53, -52)], orange[1])
    # awning and goods
    for i, x in enumerate(range(-34, 8, 6)):
        c.poly([(x, -50), (x + 6, -50), (x + 6, -40), (x + 3, -38), (x, -40)], (red if i % 2 else wood)[4 if i % 2 else 8])
    c.rect(-35, -52, 43, 3, wood[2])
    for x, r in ((44, orange), (58, green), (-52, red)):
        c.slab(x - 7, -14, 14, 5, 9, wood, 4)
        for i in range(4):
            c.disc(x - 5 + i * 3, -14 - i % 2 * 2, 2, r[3 + i % 2]).set(x - 6 + i * 3, -15 - i % 2 * 2, r[5])
    lampion(c, 10, -48)


@new("lumi", 132, 176, foot=[-48, -24, 96, 26], door=[-18, 18], light=[[-18, -28, 56, glow[2], 130], [24, -30, 60, glow[2], 140], [0, -112, 50, glow[3], 150], [50, -56, 40, glow[1], 120]])
def _(c):
    """Lumi's lamps and clothes: narrow, violet, with a moon window."""
    plaster(c, -48, -84, 96, 84, purple, 6, 4, wood)
    footing(c, -48, 0, 96)
    c.rect(-48, -46, 96, 3, wood[3]).rect(-48, -46, 96, 1, wood[5])
    gable(c, -26, -156, 52, 72, purple, 3, 34, 8, 7, 9)
    c.disc(0, -114, 15, wood[2]).disc(0, -114, 13, wood[7]).disc(0, -114, 11, glass[1]).disc(4, -117, 9, glass[0]).rect(-11, -114, 23, 1, wood[7]).rect(0, -125, 1, 23, wood[7])
    door(c, -20, -2, 20, 34, purple, 2)
    c.rect(4, -38, 40, 28, wood[2]).rect(6, -36, 36, 24, glass[1]).rect(6, -36, 36, 4, glass[0]).line(10, -14, 28, -34, glass[2], 3)
    for x, r in ((14, red), (26, sea), (36, gold)):
        c.rect(x - 1, -30, 2, 4, wood[3]).poly([(x - 4, -26), (x + 4, -26), (x + 5, -15), (x - 5, -15)], r[4])
    for i, x in enumerate(range(2, 48, 6)):
        c.poly([(x, -46), (x + 6, -46), (x + 6, -38), (x + 3, -36), (x, -38)], (pink if i % 2 else wood)[4 if i % 2 else 8])
    pane(c, -34, -74, 14, 16, wood, 6, box=purple)
    pane(c, 18, -74, 14, 16, wood, 6, box=purple)
    c.rect(48, -64, 12, 2, wood[2])
    lampion(c, 56, -60, orange, 3)


@new("post", 112, 132, foot=[-40, -22, 80, 24], door=[-14, 18], light=[[-14, -28, 50, glow[2], 130], [22, -30, 46, glow[2], 120]])
def _(c):
    plaster(c, -40, -56, 80, 56, blue, 6, 6, wood)
    footing(c, -40, 0, 80)
    gable(c, -26, -106, 52, 50, blue, 3, 22, 8, 6, 11)
    door(c, -16, -2, 18, 32, red, 3)
    pane(c, 8, -42, 20, 18, wood, 7, box=red)
    c.disc(0, -84, 9, wood[2]).disc(0, -84, 7, ink[1]).rect(-10, -76, 20, 2, wood[4])
    c.rrect(-19, -72, 40, 14, wood[7], 2).frame(-19, -72, 40, 14, wood[2]).rect(-6, -69, 13, 8, grey[7]).line(-6, -69, 0, -65, red[4]).line(6, -69, 0, -65, red[4])
    c.tube(34, -26, 13, 26, red, 2, 5).ball(40, -26, 7, 5, red, 3, 6).rect(36, -20, 9, 2, ink[1])


@new("bolt", 148, 132, foot=[-58, -24, 116, 26], door=[-24, 28], smoke=[46, -112], light=[[-24, -26, 60, glow[1], 140], [32, -32, 50, glow[5], 120]])
def _(c):
    """Bolt's workshop: tin roof, gears, an aerial."""
    c.rect(-58, -58, 116, 58, sea[2])
    for x in range(-58, 58, 6):
        c.rect(x, -58, 1, 58, sea[1]).rect(x + 1, -58, 2, 58, sea[3])
    c.shade(-58, -58, 116, 6)
    footing(c, -58, 0, 116)
    c.rect(-66, -88, 132, 32, grey[4])
    for x in range(-66, 66, 5):
        c.rect(x, -88, 2, 32, grey[5]).rect(x + 4, -88, 1, 32, grey[3])
    c.rect(-66, -88, 132, 2, grey[7]).rect(-66, -58, 132, 2, grey[2]).rrect(-20, -82, 30, 14, orange[1], 1).rect(-18, -80, 26, 2, orange[2])
    c.tube(40, -114, 11, 28, grey, 2, 5).rect(38, -116, 15, 3, grey[3])
    c.line(-46, -88, -46, -126, grey[5], 2).line(-54, -118, -38, -118, grey[5]).line(-52, -110, -40, -110, grey[5]).disc(-46, -127, 2, glow[0])
    c.rect(-42, -46, 36, 46, ink[2]).rect(-40, -44, 32, 14, grey[4])
    for y in range(-44, -30, 4):
        c.rect(-40, y, 32, 1, grey[2])
    c.rect(-38, -28, 28, 26, ink[1]).rect(-34, -12, 12, 10, orange[1]).rect(-20, -16, 8, 14, blue[3]).rect(-19, -14, 6, 4, glow[5])
    pane(c, 18, -44, 26, 18, grey, 5)
    for x, y, r, k in ((54, -78, 9, 4), (42, -70, 7, 3)):
        for a in range(8):
            c.line(x, y, x + math.cos(a * .785) * (r + 2), y + math.sin(a * .785) * (r + 2), gold[k - 1], 3)
        c.disc(x, y, r, gold[k - 1]).disc(x - 1, y - 1, r - 2, gold[k]).disc(x, y, 2, ink[2])
    c.box(12, -12, 14, 12, wood, 4).ball(52, -5, 7, 6, ink, 1, 4).ball(52, -5, 3, 2.6, grey, 3, 5)


@new("museum", 224, 172, foot=[-90, -30, 180, 32], door=[0, 26], light=[[0, -36, 70, glow[3], 140], [-54, -40, 50, glow[2], 120], [54, -40, 50, glow[2], 120]])
def _(c):
    c.rect(-90, -84, 180, 84, stone[4]).bricks(-90, -84, 180, 84, stone, 4, 16, 8, 3)
    c.rect(-90, -84, 180, 6, stone[2]).rect(-96, -92, 192, 10, stone[5]).rect(-96, -83, 192, 1, stone[2]).rect(-96, -92, 192, 1, wood[8])
    c.poly([(-56, -92), (0, -124), (55, -92)], stone[4]).line(-56, -92, 0, -124, wood[8], 3).line(0, -124, 55, -92, stone[2], 3).rect(-58, -92, 116, 3, stone[5])
    c.shingles(-78, -112, 40, 20, sea, 3, 8, 5, 3, 14, 0).shingles(38, -112, 40, 20, sea, 3, 8, 5, 4, 0, 14)
    c.ball(0, -124, 24, 26, sea, 2, 6, .5, lambda x, y: y < -118).rect(-26, -119, 52, 4, stone[5]).rect(-1, -160, 2, 10, gold[4]).disc(-.5, -161, 2, gold[5])
    c.disc(-.5, -103, 7, wood[7]).poly([(-6, -103), (3, -107), (3, -99)], blue[3]).poly([(3, -103), (7, -107), (7, -99)], blue[3]).set(-3, -104, wood[8])
    for x in (-40, -22, 14, 32):
        c.tube(x, -82, 9, 76, wood, 5, 8).rect(x - 2, -84, 13, 4, stone[5]).rect(x - 2, -7, 13, 5, stone[5]).rect(x - 2, -3, 13, 1, stone[2])
    c.rect(-13, -50, 26, 48, wood[1]).rect(-11, -48, 10, 46, wood[3]).rect(1, -48, 10, 46, wood[3]).rect(-9, -44, 6, 16, wood[4]).rect(3, -44, 6, 16, wood[4]).rect(-3, -26, 2, 3, gold[5]).rect(1, -26, 2, 3, gold[5])
    for x in (-74, 56):
        c.rrect(x - 2, -66, 22, 44, stone[2], 6).rrect(x, -64, 18, 40, glass[1], 5).rect(x, -58, 18, 2, glass[0]).line(x + 3, -30, x + 14, -54, glass[2], 3).rect(x + 8, -64, 2, 40, stone[5]).rect(x, -44, 18, 2, stone[5])
    c.rect(-52, -4, 104, 3, stone[5]).rect(-56, -1, 112, 3, stone[4]).rect(-60, 2, 120, 3, stone[3]).rect(-60, 4, 120, 1, stone[1])


@new("clock", 84, 212, foot=[-26, -18, 52, 20], dial=[0, -128], light=[[0, -128, 60, glow[3], 150]])
def _(c):
    """The clock tower; the game draws the hands."""
    c.bricks(-24, -104, 48, 104, brick, 2, 10, 5, 4).shade(12, -104, 12, 104, -1, 8).rect(-24, -104, 2, 104, brick[3])
    footing(c, -27, 0, 54, 12)
    c.rect(-28, -108, 56, 5, stone[5]).rect(-28, -104, 56, 1, stone[2]).rect(-26, -152, 52, 44, brick[2]).bricks(-26, -152, 52, 44, brick, 2, 10, 5, 6)
    c.disc(-.5, -128, 20, wood[2]).disc(-.5, -128, 18, gold[4]).disc(-.5, -128, 16, wood[8])
    for i in range(12):
        x, y = math.sin(i * math.tau / 12) * 13, -math.cos(i * math.tau / 12) * 13
        c.rect(round(x - .5), round(y - 128), 2 if i % 3 == 0 else 1, 2 if i % 3 == 0 else 1, wood[1])
    c.rect(-30, -156, 60, 5, stone[5]).rect(-30, -152, 60, 1, stone[2])
    c.shingles(-6, -196, 12, 40, crab, 3, 8, 6, 3, 24, 24).rect(-1, -206, 2, 12, gold[4]).poly([(1, -206), (10, -202), (1, -199)], red[4])
    door(c, 0, 0, 16, 28, wood, 3)
    pane(c, -5, -78, 10, 18, stone, 4)
    pane(c, -5, -46 + 0, 10, 10, stone, 4)


@new("fountain", 112, 92, 4, 9, foot=[-44, -26, 88, 28])
def _(c, i):
    c.ball(-.5, -13, 46, 17, stone, 1, 4, .3).ball(-.5, -16, 41, 14, water, 1, 3, .5)
    c.bricks(-46, -12, 92, 12, stone, 3, 12, 6, 7)
    for y in range(-14, 4):
        for x in list(range(-50, -20)) + list(range(20, 50)):
            if ((x + .5) / 46.4) ** 2 + ((y + 13) / 17.0) ** 2 > 1 and y > -13:
                c.set(x, y, 0)
    c.ball(-.5, -15, 41, 13, water, 1, 3, .5, lambda x, y: y < -4)
    c.ring(-.5, -15, 44, stone[5], 3, 15)
    c.tube(-5, -46, 10, 32, stone, 2, 5).ball(-.5, -46, 20, 6, stone, 2, 5).ball(-.5, -48, 17, 4, water, 2, 4).tube(-3, -62, 6, 14, stone, 2, 5).ball(-.5, -64, 6, 5, crab, 2, 5).rect(-4, -66, 2, 2, ink[1]).rect(2, -66, 2, 2, ink[1])
    for s in (-1, 1):
        for q in range(9):
            t = (q + i / 4) / 9
            c.rect(s * (4 + t * 17), -70 + t * t * 26 - math.sin(t * 3.1) * 7, 2, 3, water[5 if q % 2 else 4])
            c.rect(s * (18 + t * 12), -44 + t * t * 30, 2, 3, water[5 if q % 2 else 4])
    for k in range(7):
        x = -34 + k * 11
        c.rect(x + i * 2 % 5, -14 + (k * 5 + i * 3) % 8, 5, 1, water[5])


@new("stall_red", 88, 84, foot=[-34, -14, 68, 16], light=[[0, -40, 60, glow[2], 130]])
def _(c):
    stall(c, red)


@new("stall_blue", 88, 84, foot=[-34, -14, 68, 16], light=[[0, -40, 60, glow[2], 130]])
def _(c):
    stall(c, blue)


@new("stall_green", 88, 84, foot=[-34, -14, 68, 16], light=[[0, -40, 60, glow[2], 130]])
def _(c):
    stall(c, green)


def stall(c, r):
    for x in (-34, 31):
        c.rect(x, -62, 3, 62, wood[3]).rect(x, -62, 1, 62, wood[5])
    c.rect(-31, -46, 62, 24, ink[2]).slab(-36, -28, 72, 10, 18, wood, 4).planks(-35, -17, 70, 16, wood, 4, 7, 5)
    for i, x in enumerate(range(-40, 40, 8)):
        q = r[4] if i % 2 else wood[8]
        c.poly([(x * .85, -74), ((x + 8) * .85, -74), (x + 8, -52), (x + 4, -49), (x, -52)], q)
    c.rect(-35, -76, 70, 3, wood[4]).rect(-35, -76, 70, 1, wood[6]).shade(-40, -56, 80, 2)
    for x, q in ((-26, orange), (-13, red), (0, green), (13, gold), (26, pink)):
        for i in range(3):
            c.disc(x - 3 + i * 3, -27 - i % 2 * 2, 2.4, q[3 + i % 2]).set(x - 4 + i * 3, -28 - i % 2 * 2, q[5])


@new("nightstall", 148, 116, foot=[-58, -18, 116, 20], light=[[0, -40, 90, glow[1], 190], [-50, -62, 50, glow[1], 150], [50, -62, 50, glow[1], 150]])
def _(c):
    """The night food cart."""
    for x in (-56, 53):
        c.rect(x, -76, 4, 76, wood[2]).rect(x, -76, 1, 76, wood[4])
    c.rect(-52, -60, 104, 30, ink[1]).rect(-50, -58, 100, 2, wood[3]).rect(-50, -47, 100, 2, wood[3])
    for i, x in enumerate(range(-46, 47, 8)):
        c.rrect(x, -56, 5, 9, (sea, orange, wood, green, purple)[i % 5][4], 1).rect(x + 1, -57, 3, 2, wood[7])
    c.slab(-60, -34, 120, 12, 22, wood, 3).planks(-59, -21, 118, 19, wood, 3, 8, 9)
    c.tube(-30, -44, 26, 11, grey, 2, 5).rect(-32, -45, 30, 3, grey[4]).ball(-17, -45, 13, 3, orange, 1, 3).box(14, -40, 26, 7, ink, 3).rect(16, -41, 22, 2, glow[0])
    for x in range(17, 38, 5):
        c.line(x, -46, x + 1, -40, wood[4]).rrect(x - 1, -45, 3, 4, orange[2], 1)
    for i, x in enumerate(range(-64, 64, 8)):
        c.poly([(x * .9, -96), ((x + 8) * .9, -96), (x + 8, -74), (x + 4, -70), (x, -74)], (red if i % 2 else red)[4 if i % 2 else 3])
    c.rect(-59, -98, 118, 3, wood[4]).rect(-59, -98, 118, 1, wood[6])
    for x, ch in ((-34, 0), (-8, 1), (18, 2)):
        c.rect(x, -70, 18, 22, blue[2]).rect(x, -70, 18, 2, blue[1]).disc(x + 8.5, -58, 5, wood[8]).rect(x + 6, -61, 6, 1, red[3]).rect(x + 5, -58, 8, 1, red[3]).rect(x + 8, -62, 1, 8, red[3])
    lampion(c, -54, -70)
    lampion(c, 54, -70)
    c.ball(-46, 0, 9, 9, wood, 1, 4).ball(-46, 0, 3, 3, wood, 4, 6).ball(46, 0, 9, 9, wood, 1, 4).ball(46, 0, 3, 3, wood, 4, 6)


# ---- lake, sea, mountain
@new("otto", 156, 136, foot=[-60, -26, 120, 28], door=[-10, 20], smoke=[44, -116], light=[[-10, -28, 56, glow[2], 130], [32, -30, 50, glow[2], 120]])
def _(c):
    wood_wall(c, -58, -52, 116, 52, wood, 4, 7, 12)
    footing(c, -58, 0, 116)
    chimney(c, 38, -76, 38, 11)
    gable(c, -48, -100, 96, 48, blue, 3, 18, 9, 7, 12)
    door(c, -10, -2, 20, 34, wood, 5)
    pane(c, 20, -40, 26, 17, wood, 7, box=blue)
    c.disc(-38, -26, 9, wood[7]).disc(-38, -26, 7, glass[1]).line(-41, -22, -36, -30, glass[2], 2).ring(-38, -26, 9, wood[2])
    c.poly([(-10, -84), (6, -89), (12, -84), (6, -79)], sea[5]).poly([(-9, -84), (-16, -89), (-16, -79)], sea[4]).set(7, -85, ink[1])
    c.line(52, -4, 66, -48, wood[5], 2).line(56, -4, 72, -44, wood[5], 2)
    for x in range(-56, -30, 4):
        c.line(x, -14, x + 9, -2, sand[2]).line(x + 9, -14, x, -2, sand[2])
    c.ball(-30, -3, 5, 4, red, 2, 5)


@new("fern", 92, 92, foot=[-26, -16, 52, 18], door=[0, 14], light=[[0, -20, 44, glow[4], 120]])
def _(c):
    """Fern's hut under a lotus leaf."""
    plaster(c, -24, -36, 48, 36, green, 6, 8, green)
    door(c, 0, 0, 14, 26, green, 3)
    c.ball(-.5, -38, 42, 18, green, 2, 6, .4, lambda x, y: y < -30)
    for a in range(-4, 5):
        c.line(0, -56, a * 10, -32 - abs(a) // 2, green[3])
    c.rect(-36, -31, 72, 2, green[2]).ball(18, -60, 8, 8, pink, 2, 5).poly([(12, -58), (18, -72), (24, -58)], pink[4])
    pane(c, 11, -24, 8, 8, green, 5, False)


@new("moss", 96, 80, foot=[-30, -16, 60, 18], door=[-12, 14], light=[[-12, -18, 40, glow[2], 110]])
def _(c):
    """Moss's house: a big empty shell."""
    c.ball(6, -28, 34, 30, orange, 1, 5, .5, lambda x, y: y < 1).rect(-28, -10, 68, 11, orange[1]).ball(6, -28, 34, 30, orange, 1, 5, .5, lambda x, y: y < 1)
    c.curve([(-20, -16), (-22, -40), (0, -54), (26, -46), (32, -24), (18, -10), (0, -16), (-4, -30), (8, -38), (18, -28), (8, -22)], orange[1], 3)
    c.ball(-22, -12, 17, 14, sand, 2, 4, .3, lambda x, y: y < 1)
    door(c, -22, 0, 14, 22, green, 4)
    c.foliage([(28, -48, 10, 6), (4, -56, 12, 5)], grass, 4, 2, 6)
    for x, y in ((20, -54), (30, -52), (2, -61)):
        c.rect(x, y, 2, 2, gold[5])


@new("lighthouse", 112, 244, foot=[-30, -20, 60, 22], door=[0, 16], beam=[0, -192], light=[[0, -192, 90, glow[2], 220]])
def _(c):
    c.poly([(-28, 0), (27, 0), (17, -168), (-18, -168)], grey[7])
    for y0, y1 in ((-32, -62), (-92, -122), (-150, -168)):
        c.poly([(-28 + -y0 // 17, y0), (27 - -y0 // 17, y0), (27 - -y1 // 17, y1), (-28 + -y1 // 17, y1)], red[4])
    for y in range(-168, 0):
        w = 28 + y // 17
        for x in range(w // 3, w):
            if x > w * .72 or BAYER[(y & 3) * 4 + (x & 3)] < 7:
                c.shade(x, y, 1, 1)
        c.set(-w + 1, y, grey[7] if c.get(-w + 1, y) == grey[7] else red[6])
    footing(c, -31, 0, 62, 12)
    c.rect(-25, -174, 50, 6, stone[4]).rect(-25, -174, 50, 1, stone[5]).rect(-25, -169, 50, 1, stone[1])
    for x in range(-24, 25, 6):
        c.rect(x, -184, 1, 10, ink[3])
    c.rect(-25, -185, 50, 1, ink[3]).rect(-14, -204, 28, 30, ink[2]).rect(-12, -202, 24, 26, glow[2]).rect(-12, -202, 24, 5, glow[3]).rect(-5, -202, 2, 26, ink[2]).rect(4, -202, 2, 26, ink[2]).disc(-.5, -189, 5, glow[9])
    c.ball(-.5, -204, 18, 14, red, 2, 5, .3, lambda x, y: y < -203).rect(-19, -205, 38, 3, red[1]).rect(-1, -226, 2, 9, ink[2]).disc(-.5, -227, 2, gold[5])
    door(c, 0, 0, 16, 28, blue, 3)
    for y in (-78, -136):
        pane(c, -4, y, 8, 12, grey, 5, False)


@new("observatory", 156, 148, foot=[-56, -26, 112, 28], door=[-18, 18], light=[[-18, -26, 50, glow[2], 120], [24, -30, 40, glow[5], 110]])
def _(c):
    c.bricks(-54, -56, 108, 56, stone, 3, 12, 6, 8).rect(-54, -56, 108, 4, stone[1])
    footing(c, -56, 0, 112)
    c.ball(-.5, -58, 52, 50, blue, 1, 5, .5, lambda x, y: y < -57).rect(-56, -60, 112, 6, stone[4]).rect(-56, -60, 112, 1, stone[5]).rect(-56, -55, 112, 1, stone[1])
    c.poly([(2, -108), (18, -104), (34, -66), (10, -66)], ink[1]).line(2, -108, 10, -66, blue[5]).line(18, -104, 34, -66, blue[2])
    c.line(16, -76, 44, -116, grey[3], 11).line(13, -78, 41, -118, grey[6], 4).line(38, -112, 48, -126, gold[3], 13).line(36, -114, 45, -127, gold[5], 3)
    door(c, -18, -2, 18, 32, blue, 2)
    pane(c, 14, -42, 20, 16, stone, 4)
    for x, y in ((-30, -86), (-16, -96), (-38, -70), (-8, -80)):
        c.set(x, y, gold[5])


@new("mine", 132, 108, foot=[-52, -20, 104, 22], door=[0, 34], light=[[-26, -50, 50, glow[1], 150]])
def _(c):
    pts = [(-60, 0), (-56, -34), (-44, -60), (-24, -80), (2, -88), (28, -80), (46, -58), (56, -30), (60, 0)]
    c.poly(pts, stone[2]).poly([(-52, -30), (-42, -56), (-22, -76), (2, -84), (10, -60), (-18, -56), (-34, -28)], stone[3]).poly([(-40, -54), (-22, -74), (0, -81), (-10, -66)], stone[4])
    for i in range(16):
        x, y = -50 + int(hashed(i, 3) * 100), -70 + int(hashed(i, 4) * 60)
        if c.get(x, y):
            c.line(x, y, x + 5 - int(hashed(i, 5) * 10), y + 9, stone[1])
    c.foliage([(-20, -82, 16, 5), (14, -85, 18, 5), (42, -62, 11, 5)], grass, 5, 2, 6)
    c.rrect(-24, -52, 48, 52, ink[0], 4).rect(-24, -8, 48, 8, ink[0]).dither(-24, -52, 48, 26, ink[1], 6)
    for x in (-28, 22):
        c.rect(x, -56, 7, 56, wood[3]).rect(x, -56, 2, 56, wood[5]).rect(x + 6, -56, 1, 56, wood[1])
    c.rect(-32, -62, 64, 8, wood[4]).rect(-32, -62, 64, 2, wood[6]).rect(-32, -55, 64, 1, wood[1])
    c.line(-12, 2, -5, -26, stone[3], 2).line(11, 2, 4, -26, stone[3], 2)
    for y in (0, -7, -13, -18, -22):
        w = 14 + y // 3
        c.rect(-w, y, 2 * w, 2, wood[2])
    c.rrect(-13, -76, 26, 12, wood[5], 2).rect(-11, -74, 22, 8, wood[6]).line(-6, -68, 4, -74, grey[4], 2).line(-6, -74, 4, -68, wood[2], 2)
    lampion(c, -21, -50, gold, 3)


@new("onsen", 200, 132, 3, 16, foot=[-92, -88, 184, 12])
def _(c, i):
    """A hot spring between stones."""
    c.ball(-.5, -44, 74, 34, water, 2, 4, .6)
    c.ball(-.5, -44, 60, 26, sea, 4, 6, .8)
    for k in range(9):
        x, y = -46 + int(hashed(k, 1) * 88), -62 + int(hashed(k, 2) * 36)
        c.rect(x + i * 2, y, 9, 1, sea[7])
    from nature import rock
    for k in range(22):
        a = k / 22 * math.tau
        x, y = math.cos(a) * 80, math.sin(a) * 38 - 40
        if not (1.1 < a < 2.05):
            rock(c, x, y + 6, 10 + hashed(k, 3) * 6, 11 + hashed(k, 4) * 7, seed=k + 3)
    c.rect(-22, -10, 44, 10, wood[4])
    for y in range(-10, 1, 4):
        c.rect(-22, y, 44, 1, wood[2]).rect(-22, y + 1, 44, 1, wood[6])
    c.box(56, -26, 16, 14, wood, 5).rect(60, -30, 8, 5, grey[7])


@new("null", 128, 116, foot=[-46, -22, 92, 24], door=[-12, 18], light=[[26, -34, 40, glow[5], 90]])
def _(c):
    """The empty house in the wood."""
    wood_wall(c, -46, -52, 92, 52, stone, 2, 7, 13)
    footing(c, -46, 0, 92)
    c.shingles(-34, -96, 68, 44, ink, 4, 9, 6, 13, 18, 18).rect(-35, -98, 70, 3, ink[5]).rect(-53, -52, 106, 2, ink[2])
    c.poly([(8, -80), (22, -84), (26, -70), (12, -68)], ink[1]).line(6, -80, 28, -72, wood[3], 3)
    door(c, -12, -1, 18, 32, stone, 2)
    c.rect(18, -42, 20, 18, ink[1]).rect(20, -40, 16, 14, glass[0]).line(16, -40, 40, -27, wood[3], 3).line(17, -26, 38, -40, wood[2], 3)
    c.line(-40, -40, -30, -30, stone[4]).line(-30, -40, -40, -30, stone[4])
    c.foliage([(-42, -8, 8, 10), (40, -10, 8, 12)], leaf, 3, 0, 4)


@new("owltree", 200, 212, base=6, foot=[-32, -16, 64, 18], light=[[0, -96, 50, glow[2], 130]])
def _(c):
    """Hoot's old oak with a round door high up and a ladder."""
    for y in range(-120, 4):
        t = -y / 120
        w = 27 + (max(0, 1 - t * 4) ** 2) * 24 - t * 5
        for x in range(round(-w), round(w)):
            u = x / w
            s = 3 - u * 1.4 + math.sin((x + math.sin(y / 15) * 4) / 3.1) * .6 + (hashed(x // 2, y // 6, 2) - .5) * 1.2
            c.set(x, y, wood[int(clamp(s, 1, 5))])
    c.curve([(-14, -98), (-40, -114), (-62, -118)], wood[2], 8).curve([(-14, -101), (-40, -117), (-62, -121)], wood[4], 3).curve([(12, -104), (36, -122), (58, -128)], wood[2], 8).curve([(12, -107), (36, -125), (58, -131)], wood[4], 3)
    c.foliage([(-64, -124, 30, 22), (62, -132, 30, 23), (-38, -152, 34, 27), (36, -156, 34, 28), (0, -138, 34, 22), (0, -178, 32, 23), (-74, -144, 16, 13), (74, -152, 16, 13)], leaf, 18, 0, 5, .42, 4)
    c.disc(0, -84, 14, wood[1]).disc(0, -84, 12, wood[4]).disc(0, -84, 10, ink[1]).disc(0, -82, 7, glow[1]).disc(0, -81, 5, glow[2])
    c.rect(-17, -71, 34, 3, wood[5]).rect(-17, -69, 34, 2, wood[2])
    for x in (-6, 5):
        c.rect(x, -68, 2, 68, wood[6])
    for y in range(-64, 0, 7):
        c.rect(-6, y, 13, 2, wood[5]).rect(-6, y + 1, 13, 1, wood[2])
    c.rect(20, -58, 12, 2, wood[2])
    lampion(c, 28, -54, gold, 3)


@new("station", 184, 116, foot=[-70, -20, 140, 22], light=[[-40, -36, 60, glow[2], 130], [40, -36, 60, glow[2], 130]])
def _(c):
    """The old railway stop, where visitors arrive."""
    wood_wall(c, -44, -52, 88, 52, wood, 6, 7, 15)
    footing(c, -44, 0, 88)
    for x in (-78, 74):
        c.rect(x, -54, 4, 54, wood[3]).rect(x, -54, 1, 54, wood[5])
    c.shingles(-74, -82, 148, 26, orange, 1, 9, 6, 15, 12, 12).rect(-75, -84, 150, 3, orange[3]).rect(-87, -56, 174, 2, wood[1])
    c.rect(-16, -34, 32, 30, ink[2]).rect(-14, -32, 28, 14, glass[1]).rect(-14, -32, 28, 3, glass[0]).rect(-18, -18, 36, 4, wood[5]).rect(-1, -32, 2, 14, wood[5])
    c.rrect(-28, -76, 56, 14, wood[7], 2).frame(-28, -76, 56, 14, wood[2]).text(-20, -72, "STATION", wood[1])
    c.disc(58, -44, 8, wood[2]).disc(58, -44, 6, wood[8]).line(58, -44, 58, -48, ink[1]).line(58, -44, 61, -43, ink[1])
    c.rect(-66, -14, 20, 3, wood[5]).rect(-66, -22, 20, 3, wood[4]).rect(-64, -11, 2, 11, wood[2]).rect(-50, -11, 2, 11, wood[2])


# ---- small things of streets and gardens
@new("lamp", 28, 80, foot=[-4, -3, 8, 5], light=[[0, -58, 88, glow[2], 200]])
def _(c):
    c.rect(-4, -4, 8, 4, ink[2]).rect(-4, -4, 8, 1, ink[4]).rect(-1, -50, 3, 46, ink[3]).rect(-1, -50, 1, 46, ink[5]).rect(-6, -52, 13, 3, ink[2]).poly([(-6, -53), (6, -53), (8, -66), (-8, -66)], glow[2]).poly([(-3, -53), (3, -53), (4, -66), (-4, -66)], glow[3]).line(-6, -53, -8, -66, ink[2]).line(6, -53, 8, -66, ink[2]).rect(-9, -68, 19, 2, ink[3]).poly([(-6, -69), (6, -69), (0, -75)], ink[2])


@new("lantern_stone", 36, 52, foot=[-9, -7, 18, 9], light=[[0, -28, 60, glow[1], 170]])
def _(c):
    c.box(-9, -5, 19, 5, stone, 3).tube(-3, -20, 7, 15, stone, 2, 4).box(-7, -24, 15, 4, stone, 3).box(-6, -34, 13, 10, stone, 3).rect(-3, -32, 7, 7, glow[2]).poly([(-13, -34), (0, -44), (13, -34)], stone[3]).line(-13, -34, 0, -44, stone[5]).rect(-13, -34, 27, 2, stone[1]).rect(-1, -47, 3, 4, stone[4])


@new("bench", 52, 36, foot=[-20, -8, 40, 10], seat=[0, -9])
def _(c):
    for x in (-19, 15):
        c.rect(x, -24, 3, 24, ink[3]).rect(x, -24, 1, 24, ink[5])
    for y in (-23, -17):
        c.box(-22, y, 44, 5, wood, 5)
    c.box(-22, -11, 44, 5, wood, 6).rect(-22, -7, 44, 1, wood[2])


@new("mailbox", 28, 48, foot=[-4, -3, 8, 5])
def _(c):
    c.rect(-1, -22, 3, 22, wood[3]).rect(-1, -22, 1, 22, wood[5]).tube(-10, -36, 21, 15, red, 2, 5, True).rrect(-10, -37, 8, 16, red[3], 3).rect(-8, -31, 4, 2, ink[1]).rect(10, -42, 2, 9, gold[4]).rect(8, -42, 4, 4, gold[5])


@new("mailbox_full", 28, 48, 2, 24, foot=[-4, -3, 8, 5])
def _(c, i):
    c.rect(-1, -22, 3, 22, wood[3]).rect(-1, -22, 1, 22, wood[5]).tube(-10, -36, 21, 15, red, 2, 5, True).rrect(-10, -37, 8, 16, red[3], 3).rect(-9, -33 - i, 7, 5, grey[7]).line(-9, -33 - i, -6, -31 - i, red[4]).line(-3, -33 - i, -6, -31 - i, red[4]).rect(10, -47, 2, 14, gold[4]).rect(5, -47, 7, 5, glow[2])


@new("board", 64, 60, foot=[-24, -5, 48, 7])
def _(c):
    for x in (-23, 20):
        c.rect(x, -42, 4, 42, wood[3]).rect(x, -42, 1, 42, wood[5])
    c.box(-26, -44, 52, 30, wood, 5).rect(-23, -41, 46, 24, wood[4]).shingles(-24, -54, 48, 9, crab, 3, 7, 4, 3, 5, 5).rect(-24, -55, 48, 2, crab[5])
    for x, y, w, h, r in ((-20, -39, 12, 14, wood[8]), (-5, -38, 10, 11, gold[5]), (9, -40, 11, 15, blue[6]), (-4, -25, 11, 7, pink[4])):
        c.rect(x, y, w, h, r).rect(x + w // 2, y, 2, 2, red[4]).rect(x + 2, y + 4, w - 4, 1, wood[3]).rect(x + 2, y + 7, w - 5, 1, wood[3])


@new("sign", 40, 44, foot=[-3, -3, 6, 5])
def _(c):
    c.rect(-1, -34, 3, 34, wood[3]).rect(-1, -34, 1, 34, wood[5]).poly([(-14, -32), (10, -32), (16, -27), (10, -22), (-14, -22)], wood[6]).line(-14, -32, 10, -32, wood[8]).line(-14, -22, 10, -22, wood[3]).rect(-10, -29, 14, 1, wood[3]).rect(-10, -26, 11, 1, wood[3])
    c.poly([(12, -19), (-10, -19), (-15, -15), (-10, -11), (12, -11)], wood[5]).line(-10, -19, 12, -19, wood[7]).rect(-6, -15, 13, 1, wood[2])


@new("scarecrow", 52, 64, foot=[-4, -3, 8, 5], sway=1)
def _(c):
    c.rect(-1, -44, 3, 44, wood[3]).rect(-20, -31, 41, 3, wood[3]).poly([(-14, -34), (14, -34), (11, -14), (-11, -14)], blue[3]).rect(-20, -34, 7, 6, blue[3]).rect(14, -34, 7, 6, blue[3]).rect(-14, -34, 28, 1, blue[5]).box(-8, -26, 6, 6, red, 4).box(3, -21, 6, 5, gold, 4)
    c.ball(0, -42, 9, 8, sand, 2, 5).rect(-4, -44, 2, 2, ink[1]).rect(3, -44, 2, 2, ink[1]).line(-3, -39, 3, -39, ink[2]).ball(0, -49, 9, 6, wood, 2, 5, 0, lambda x, y: y < -48).ball(0, -48, 15, 3, wood, 2, 4)
    for x in (-21, -19, 20, 22):
        c.line(x, -32, x + (-3 if x < 0 else 3), -27, sand[3])


@new("trough", 60, 32, foot=[-24, -8, 48, 10])
def _(c):
    c.slab(-24, -18, 48, 8, 9, wood, 4).rect(-21, -17, 42, 6, water[3]).rect(-16, -15, 9, 1, water[5]).rect(4, -14, 11, 1, water[5]).rect(-20, -1, 4, 3, wood[1]).rect(16, -1, 4, 3, wood[1])


@new("haystack", 60, 48, foot=[-22, -10, 44, 12])
def _(c):
    c.ball(0, -14, 24, 24, sand, 0, 3, .8, lambda x, y: y < 1)
    for i in range(40):
        x, y = -20 + int(hashed(i, 1) * 40), -34 + int(hashed(i, 2) * 32)
        if c.get(x, y):
            c.line(x, y, x + 3 - int(hashed(i, 3) * 6), y + 3, sand[4 if i % 3 else 0])


@new("fence", 24, 36, foot=[-8, -5, 16, 7])
def _(c):
    for y in (-18, -10):
        c.rect(-12, y, 24, 4, wood[5]).rect(-12, y, 24, 1, wood[6]).rect(-12, y + 3, 24, 1, wood[2])
    c.rrect(-3, -25, 6, 25, wood[4], 1).rect(-3, -24, 1, 24, wood[6]).rect(2, -24, 1, 24, wood[2])


@new("fence_side", 12, 36, foot=[-3, -15, 6, 17])
def _(c):
    c.rrect(-3, -25, 6, 25, wood[4], 1).rect(-3, -24, 1, 24, wood[6]).rect(2, -24, 1, 24, wood[2]).rect(-1, -22, 3, 6, wood[5])


@new("picket", 24, 28, foot=[-8, -4, 16, 6])
def _(c):
    c.rect(-12, -14, 24, 3, grey[5]).rect(-12, -7, 24, 2, grey[5])
    for x in (-11, -5, 1, 7):
        c.rect(x, -18, 4, 18, grey[7]).rect(x + 3, -18, 1, 18, grey[5]).set(x, -18, 0).set(x + 3, -18, 0).rect(x + 1, -20, 2, 2, grey[7])


@new("gate", 40, 40, foot=[0, 0, 0, 0])
def _(c):
    for x in (-18, 14):
        c.rrect(x, -28, 5, 28, wood[4], 1).rect(x, -27, 1, 27, wood[6])


@new("arch", 72, 88, foot=[0, 0, 0, 0])
def _(c):
    c.curve([(-26, 0), (-26, -44), (-14, -64), (0, -70), (14, -64), (26, -44), (26, 0)], wood[3], 5)
    c.foliage([(-27, -14, 7, 12), (-26, -38, 8, 12), (-18, -60, 11, 9), (0, -70, 14, 8), (18, -60, 11, 9), (27, -38, 8, 12), (27, -14, 7, 12)], leaf, 5, 1, 6)
    for i in range(18):
        a = math.pi * (.98 + i / 17 * 1.04)
        x, y = math.cos(a) * 26, -40 + math.sin(a) * 31 if i not in (0, 17) else -18
        c.disc(x, y, 2.6, bloom[2]).disc(x - .5, y - .5, 1.5, bloom[3]).set(x, y, gold[5])


@new("bridge", 144, 72, base=8, foot=[0, 0, 0, 0])
def _(c):
    """A bridge from left to right; people walk on the planks between the rails."""
    c.planks(-68, -44, 136, 44, wood, 5, 9, 4)
    for y in (-46, -2):
        c.rect(-70, y - 14, 140, 4, wood[4]).rect(-70, y - 14, 140, 1, wood[6]).rect(-70, y - 11, 140, 1, wood[2])
        for x in range(-70, 71, 28):
            c.rect(x - 2, y - 18, 5, 22, wood[3]).rect(x - 2, y - 18, 1, 22, wood[5]).rect(x - 3, y - 20, 7, 3, wood[5])
    c.rect(-68, 0, 136, 3, wood[2])


@new("campfire", 44, 40, 4, 6, foot=[-14, -8, 28, 10], light=[[0, -8, 110, glow[1], 220]])
def _(c, i):
    for a in range(9):
        c.ball(math.cos(a * .7) * 15, -3 + math.sin(a * .7) * 5, 4, 3, stone, 1, 4)
    c.line(-9, -2, 8, -7, wood[2], 4).line(9, -2, -8, -7, wood[3], 4)
    for col, h, w in ((glow[0], 24, 8), (glow[1], 17, 6), (glow[2], 10, 3)):
        s = (0, 2, -1, -2)[i]
        c.poly([(-w, -5), (-w // 2 + s, -h * .6), (s, -h - i % 2 * 3), (w // 2 + s // 2, -h * .55), (w, -5)], col)


@new("tent", 92, 72, foot=[-32, -18, 64, 20], seat=[0, -4])
def _(c):
    c.poly([(-36, 0), (0, -56), (36, 0)], orange[3]).poly([(0, -56), (36, 0), (10, 0)], orange[2]).line(-36, 0, 0, -56, orange[5]).poly([(-14, 0), (0, -44), (10, 0)], ink[2]).poly([(-14, 0), (0, -44), (-6, 0)], orange[4]).rect(-1, -60, 2, 6, wood[3]).poly([(1, -60), (10, -57), (1, -54)], red[4])


@new("telescope", 44, 60, foot=[-9, -6, 18, 8])
def _(c):
    for x in (-11, 1, 11):
        c.line(0, -24, x, 0, wood[3], 2)
    c.line(-10, -22, 14, -42, sea[2], 7).line(-11, -25, 12, -44, sea[5], 2).line(10, -38, 17, -45, gold[3], 9).line(-13, -19, -8, -24, gold[3], 5)


@new("statue", 48, 76, foot=[-18, -12, 36, 14])
def _(c):
    c.box(-18, -16, 36, 16, stone, 3).box(-15, -20, 30, 5, stone, 4)
    c.rect(-12, -40, 24, 18, stone[4]).rect(-12, -40, 24, 1, stone[5]).rect(-12, -23, 24, 1, stone[2]).rect(-18, -34, 6, 6, stone[4]).rect(12, -34, 6, 6, stone[3]).rect(-8, -37, 3, 3, stone[1]).rect(6, -37, 3, 3, stone[1])
    for x in (-12, -6, 3, 9):
        c.rect(x, -23, 3, 4, stone[3])
    c.rect(14, -44, 4, 11, stone[4]).poly([(10, -44), (22, -44), (16, -54)], stone[5]).rect(-6, -11, 12, 5, stone[4])


@new("wreck", 140, 96, foot=[-54, -16, 108, 18])
def _(c):
    c.poly([(-62, -10), (-56, -34), (30, -30), (58, -46), (50, -6), (36, 0), (-48, 0)], wood[3])
    for y in (-28, -20, -12):
        c.line(-58, y, 50, y + 3 - 6, wood[1]).line(-58, y + 1, 50, y - 2, wood[4])
    c.line(-56, -34, 30, -30, wood[5], 2).line(30, -30, 58, -46, wood[5], 2).line(-16, -32, -26, -84, wood[3], 5).line(-18, -34, -28, -84, wood[5]).line(-44, -66, -4, -72, wood[2], 3).poly([(-40, -62), (-8, -68), (-6, -46), (-20, -40), (-34, -46)], wood[7]).poly([(-30, -58), (-24, -60), (-24, -50)], 0)
    c.disc(8, -16, 7, ink[1]).disc(-34, -14, 4, ink[1]).foliage([(-50, -2, 14, 5), (30, -2, 18, 5)], sand, 3, 1, 4)


@new("picnic", 72, 44, foot=[0, 0, 0, 0], seat=[0, -14])
def _(c):
    c.poly([(-32, -2), (-24, -30), (26, -30), (33, -2)], red[4])
    for i in range(7):
        for j in range(4):
            if (i + j) % 2:
                y0, y1 = -30 + j * 7, -23 + j * 7
                xa, xb = -24 - j * 2 + i * (50 + j * 4) / 7, -24 - j * 2 + (i + 1) * (50 + j * 4) / 7
                c.poly([(xa, y0), (xb, y0), (xb, y1 - 1), (xa, y1 - 1)], wood[8])
    c.box(12, -32, 14, 10, wood, 4).curve([(13, -32), (19, -40), (25, -32)], wood[3], 2).ball(-12, -18, 5, 3, grey, 5, 7).ball(-12, -20, 3, 3, red, 3, 6)


@new("swing", 84, 92, 4, 14, foot=[-34, -5, 68, 7], seat=[0, -14])
def _(c, i):
    for s in (-1, 1):
        c.line(s * 34, 0, s * 28, -76, wood[3], 4).line(s * 34 - 1, 0, s * 28 - 1, -76, wood[5])
    c.rect(-32, -80, 64, 5, wood[4]).rect(-32, -80, 64, 1, wood[6])
    d = (0, 3, 0, -3)[i]
    c.line(-10, -76, -10 + d, -14, sand[1]).line(10, -76, 10 + d, -14, sand[1]).box(-14 + d, -14, 28, 4, wood, 5)


@new("boat", 88, 48, 2, 40, base=8, foot=[0, 0, 0, 0])
def _(c, i):
    c.poly([(-38, -14 + i), (38, -14 + i), (28, 2 + i), (-28, 2 + i)], wood[4]).line(-38, -14 + i, 38, -14 + i, wood[6], 2).line(-34, -6 + i, 34, -6 + i, wood[2]).poly([(-32, -14 + i), (32, -14 + i), (26, -10 + i), (-26, -10 + i)], wood[2]).box(-8, -14 + i, 16, 4, wood, 5).line(6, -18 + i, 34, 2 + i, wood[5], 2)
    c.rect(-30, 3 + i, 60, 1, water[5])


@new("rack", 72, 60, foot=[-26, -6, 52, 8])
def _(c):
    for x in (-28, 25):
        c.rect(x, -44, 3, 44, wood[3]).rect(x, -44, 1, 44, wood[5])
    c.rect(-30, -44, 60, 3, wood[4])
    for i, x in enumerate(range(-22, 24, 9)):
        c.rect(x, -41, 1, 4, sand[1]).poly([(x - 2, -37), (x + 3, -37), (x + 4, -26), (x + 1, -20), (x - 2, -26)], sea[4 + i % 2]).poly([(x - 2, -18), (x + 1, -21), (x + 4, -18)], sea[4]).set(x, -34, ink[1])


@new("antenna", 60, 140, 2, 40, foot=[-12, -8, 24, 10], light=[[0, -124, 40, glow[0], 160]])
def _(c, i):
    for s in (-1, 1):
        c.line(s * 14, 0, s * 3, -112, grey[3], 2)
    for k, y in enumerate(range(-6, -108, -14)):
        w = 13 - k * 1.4
        c.line(-w, y, w - 1.4, y - 14, grey[4]).line(w, y, -w + 1.4, y - 14, grey[4])
    c.rect(-1, -128, 2, 18, grey[5]).disc(0, -129, 2.4, glow[0] if i else red[2]).ball(10, -96, 11, 11, grey, 3, 7, 0, lambda x, y: x + y > -88).line(6, -98, 14, -106, grey[5])


@new("rails", 32, 24, base=4, foot=[0, 0, 0, 0])
def _(c):
    for x in range(-16, 16, 8):
        c.rect(x + 1, -16, 5, 17, wood[2]).rect(x + 1, -16, 5, 1, wood[3])
    for y in (-13, -3):
        c.rect(-16, y, 32, 2, grey[4]).rect(-16, y, 32, 1, grey[6])


@new("train", 260, 112, foot=[-120, -16, 240, 18], door=[34, 18], light=[[-100, -30, 60, glow[2], 180], [40, -40, 60, glow[2], 130]])
def _(c):
    """The little train that brings visitors."""
    c.tube(-116, -52, 70, 36, green, 2, 5, True).rect(-48, -78, 34, 62, green[3]).rect(-52, -82, 42, 5, green[2]).rect(-52, -82, 42, 1, green[5]).tube(-104, -76, 13, 26, ink, 1, 4).rect(-107, -79, 19, 4, ink[3]).ball(-76, -54, 8, 7, gold, 2, 5).rect(-118, -20, 106, 6, red[3]).rect(-118, -20, 106, 1, red[5]).poly([(-118, -14), (-128, -2), (-104, -2), (-104, -14)], red[2]).disc(-116, -36, 6, gold[3]).disc(-116, -36, 4, glow[2])
    pane(c, -42, -70, 20, 18, green, 5)
    c.rrect(0, -70, 118, 54, red[3], 3).rect(2, -70, 114, 1, red[5]).rect(0, -44, 118, 3, wood[8]).rect(-4, -76, 126, 7, wood[3]).rect(-4, -76, 126, 1, wood[5])
    for x in (8, 58, 84):
        pane(c, x, -64, 18, 16, red, 5)
    c.rrect(34, -62, 16, 44, wood[4], 1).rect(36, -60, 12, 14, glass[1])
    for x, r in ((-100, 9), (-78, 9), (-54, 9), (-28, 9), (16, 7), (34, 7), (88, 7), (106, 7)):
        c.disc(x, -8, r, ink[2]).disc(x, -8, r - 3, red[2]).disc(x, -8, 1.6, gold[4])
    c.rect(-100, -9, 74, 2, grey[5])
