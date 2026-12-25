"""Buildings (sheet "houses", names b2_...), seen from the front and a little from above. Anchor: middle of the lower edge of the wall.
foot: ground that nobody can walk on; door: where one stands to go in; light: lamps x, y, radius, shade of glow, strength, and 1 if a shade
keeps the light from going up, 2 if it goes up and down; clear: a house of glass, one looks into it at night.
Window panes use the ramp glass: in the evening the game puts warm light there."""
from px import *
from pix import grid

S = Sheet("houses")


def new(name, w, h, frames=1, tpf=8, below=3, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h, 0, (w // 2, h - below))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("b2_" + name, fs, tpf=tpf, **meta)
        return f
    return do


# ---- parts
def tiles(c, x, y, w, h, ramp, k, lean=0, row=5, tw=8):
    """A slope of the roof with rows of tiles; lean: how far both sides move out from the top to the bottom."""
    for j in range(h):
        a = x - lean * j // max(1, h - 1)
        b = x + w + lean * j // max(1, h - 1)
        r, q = divmod(j, row)
        c.rect(a, y + j, b - a, 1, ramp[k + 1 if q == 0 else k - 1 if q == row - 1 else k])
        if 0 < q < row - 1:
            for i in range((r % 2) * tw // 2 + x - lean - tw * 2, b, tw):
                if a <= i < b:
                    c.set(i, y + j, ramp[k - 1])
        c.set(a, y + j, ramp[k + 1]).set(b - 1, y + j, ramp[k - 1])
    return c


def wall(c, x, y, w, h, ramp=wood, k=7, beam=(wood, 3), base=4):
    c.rect(x, y, w, h, ramp[k]).rect(x, y, w, 2, ramp[k - 1])
    if beam:
        r, b = beam
        for i in (x, x + w - 3):
            c.rect(i, y, 3, h, r[b]).rect(i, y, 1, h, r[b + 1])
    if base:
        c.rect(x, y + h - base, w, base, stone[3])
        for i in range(x + 3, x + w, 9):
            c.rect(i, y + h - base, 1, base, stone[2])
        c.rect(x, y + h - base, w, 1, stone[4])
    return c


def window(c, x, y, w=14, h=12, ramp=wood, k=3, cross=True, box=None, curtain=None):
    c.rect(x - 1, y - 1, w + 2, h + 2, ramp[k]).rect(x, y, w, h, glass[1]).rect(x, y, w, h // 3, glass[2])
    if curtain:
        c.rect(x, y, 3, h - 3, curtain).rect(x + w - 3, y, 3, h - 3, curtain)
    if cross:
        c.rect(x + w // 2 - 1, y, 1 if w % 2 else 2, h, ramp[k]).rect(x, y + h // 2, w, 1, ramp[k])
    c.rect(x - 2, y + h, w + 4, 2, ramp[k + 1])
    if box:
        c.rect(x - 1, y + h + 1, w + 2, 4, ramp[k - 1])
        for i in range(0, w, 3):
            c.rect(x + i, y + h - 1, 2, 2, box[i // 3 % len(box)]).set(x + i + 1, y + h + 1, green[4])
    return c


def door(c, x, y, w=16, h=22, ramp=sea, k=3, round_=False, glassy=True):
    c.rect(x - 2, y - 2, w + 4, h + 2, wood[3]).rect(x - 2, y - 2, w + 4, 1, wood[4]).rect(x, y, w, h, ramp[k])
    c.rect(x + w // 2, y, 1, h, ramp[k - 1]).rect(x, y, 1, h, ramp[k + 1])
    if glassy:
        c.rect(x + 3, y + 3, w - 6, 6, glass[1]).rect(x + 3, y + 3, w - 6, 2, glass[2]).rect(x + w // 2, y + 3, 1, 6, ramp[k - 1])
    c.rect(x + w - 4, y + h // 2 + 1, 2, 2, gold[4]).rect(x - 3, y + h, w + 6, 2, stone[4]).rect(x - 3, y + h + 1, w + 6, 1, stone[3])
    return c


def gable(c, cx, y, half, h, ramp, k, inner=(wood, 7), t=4):
    """Front of a pointed roof."""
    for j in range(h):
        w = half * j // max(1, h - 1) + 1
        c.rect(cx - w, y + j, w * 2, 1, inner[0][inner[1]])
        c.rect(cx - w - 1, y + j, t, 1, ramp[k + 1 if j % 5 else k]).rect(cx + w + 1 - t, y + j, t, 1, ramp[k if j % 5 else k - 1])
    c.rect(cx - half - 3, y + h - 1, t + 2, 2, ramp[k - 1]).rect(cx + half + 1 - t + 2, y + h - 1, t, 2, ramp[k - 1])
    return c


def sign(c, x, y, w, h, ramp=wood, k=5):
    return c.rect(x, y, w, h, ramp[k]).rect(x, y + h - 1, w, 1, ramp[k - 1]).rect(x + 2, y - 2, 1, 2, wood[2]).rect(x + w - 3, y - 2, 1, 2, wood[2])


def chimney(c, x, y, h, ramp=brick):
    c.rect(x, y, 10, h, ramp[2]).rect(x + 7, y, 3, h, ramp[1]).rect(x - 1, y, 12, 3, ramp[3])
    for j in range(5, h, 4):
        c.rect(x, y + j, 7, 1, ramp[1])


def lamp(c, x, y):
    c.rect(x, y, 4, 6, ink[2]).rect(x + 1, y + 1, 2, 4, G_YELLOW).rect(x, y - 1, 4, 1, ink[1])


# ---- the house of Clawd
@new("home", 124, 96, foot=[-52, -30, 104, 31], door=[24, 4], smoke=[-26, -90], light=[[37, -21, 26, 2, 150]])
def _(c):
    chimney(c, -32, -90, 26)
    wall(c, -50, -36, 100, 36)
    c.rect(-6, -36, 3, 32, wood[3])
    tiles(c, -44, -78, 88, 40, brick, 3, 14)
    c.rect(-58, -38, 116, 2, wood[2]).rect(-50, -36, 100, 2, wood[5])
    gable(c, -24, -66, 24, 30, brick, 3)
    c.rect(-46, -37, 44, 3, wood[4]).disc(-24, -48, 5, glass[1]).ring(-24, -48, 6, wood[3], 1.4).rect(-24, -53, 1, 10, wood[3]).rect(-29, -48, 10, 1, wood[3])
    window(c, -36, -28, 24, 13, box=(red[3], gold[4], pink[3]), curtain=red[5])
    door(c, 16, -25, 16, 24)
    lamp(c, 38, -23)
    for x, y in ((-48, -34), (-47, -29), (-49, -24), (-46, -20), (-48, -14), (-45, -34), (-44, -8), (-47, -9)):
        c.rect(x, y, 3, 3, green[4]).rect(x + 1, y + 2, 2, 1, green[3])


# ---- the farm
@new("barn", 104, 88, foot=[-46, -30, 92, 31], door=[0, 4], light=[[0, -52, 26, 2, 120]])
def _(c):
    c.rect(-44, -38, 88, 38, red[3])
    for x in range(-44, 44, 6):
        c.rect(x, -38, 1, 38, red[2])
    tiles(c, -36, -82, 72, 44, wood, 3, 14, 6, 10)
    c.rect(-51, -39, 102, 2, wood[1]).rect(-44, -37, 88, 2, red[2])
    gable(c, 0, -72, 24, 35, grey, 6, (red, 3), 3)
    c.rect(-7, -58, 14, 12, ink[2]).frame(-8, -59, 16, 14, grey[6], 2).rect(-5, -50, 10, 4, gold[3]).rect(-4, -51, 6, 1, gold[4])
    c.rect(-16, -30, 32, 30, red[2]).frame(-17, -31, 34, 31, grey[6], 2).rect(-1, -30, 2, 30, grey[6])
    for a in (-15, 1):
        c.line(a, -29, a + 13, -2, grey[6], 2).line(a + 13, -29, a, -2, grey[6], 2)
    window(c, -38, -26, 12, 10, grey, 6)
    window(c, 26, -26, 12, 10, grey, 6)


@new("coop", 64, 62, foot=[-28, -20, 56, 21], door=[-8, 4], light=[[-8, -22, 20, 2, 110]])
def _(c):
    c.rect(-26, -28, 52, 25, wood[4])
    for y in range(-24, -4, 5):
        c.rect(-26, y, 52, 1, wood[3])
    c.rect(-26, -28, 2, 28, wood[2]).rect(24, -28, 2, 28, wood[2]).rect(-26, -3, 6, 3, wood[2]).rect(20, -3, 6, 3, wood[2]).rect(-20, -3, 40, 3, ink[2])
    tiles(c, -22, -56, 44, 28, gold, 2, 8, 5, 6)
    c.rect(-31, -28, 62, 2, wood[2])
    c.rect(-14, -20, 12, 17, ink[2]).frame(-15, -21, 14, 18, wood[5], 1).line(-14, 0, -4, -4, wood[5], 2)
    window(c, 6, -20, 12, 9, wood, 5)
    c.rect(-4, -48, 8, 6, wood[5]).rect(-3, -47, 6, 4, grey[7]).set(-1, -46, red[3]).set(0, -46, gold[4])


@new("greenhouse", 92, 62, foot=[-42, -26, 84, 27], door=[0, 4], clear=1, light=[[-24, -25, 21, 2, 150, 1], [24, -25, 21, 2, 150, 1], [0, -27, 15, 1, 110, 1]])
def _(c):
    c.rect(-40, -30, 80, 30, glass[1]).rect(-40, -30, 80, 9, glass[2])
    for j in range(24):
        a = 40 - (23 - j) * 14 // 23
        c.rect(-a, -54 + j, a * 2, 1, glass[2] if j % 12 < 3 else glass[1])
    for x in range(-40, 41, 10):
        c.rect(x, -30, 1, 26, grey[6]).line(x * 26 // 40, -54, x, -31, grey[6])
    for x, h, k in ((-34, 9, 4), (-25, 14, 3), (-17, 8, 5), (16, 12, 4), (25, 8, 5), (33, 15, 3)):
        c.rect(x - 2, -4 - h, 5, h, green[k]).rect(x - 3, -4 - h, 3, 3, green[k + 1]).rect(x + 1, -2 - h, 3, 3, green[k + 1])
    c.rect(-24, -21, 2, 2, red[3]).rect(17, -17, 2, 2, orange[3]).rect(33, -20, 2, 2, pink[3])
    c.rect(-41, -31, 82, 2, grey[7]).rect(-27, -55, 54, 2, grey[7]).rect(-41, -4, 82, 4, stone[3]).rect(-41, -4, 82, 1, stone[4])
    c.rect(-9, -24, 18, 24, glass[2]).frame(-10, -25, 20, 25, grey[7], 2).rect(-1, -24, 2, 24, grey[7])


@new("shed", 58, 62, foot=[-24, -20, 48, 21], door=[-6, 4])
def _(c):
    wall(c, -23, -30, 46, 30, green, 4, (green, 2))
    for x in range(-16, 22, 6):
        c.rect(x, -28, 1, 24, green[3])
    tiles(c, -20, -56, 40, 27, stone, 3, 8, 5, 7)
    c.rect(-28, -30, 56, 2, stone[1])
    door(c, -13, -22, 13, 21, wood, 4, glassy=False)
    window(c, 7, -22, 10, 9)


@new("silo", 30, 74, foot=[-12, -9, 24, 10])
def _(c):
    c.disc(0, -50, 12, red[3], 14).disc(5, -50, 7, red[2], 12).rect(-1, -66, 3, 3, gold[3])
    c.rect(-12, -50, 24, 50, grey[5]).rect(-12, -50, 5, 50, grey[6]).rect(5, -50, 7, 50, grey[4])
    for y in range(-50, 0, 8):
        c.rect(-12, y, 24, 1, grey[3])


@new("well", 34, 42, foot=[-13, -10, 26, 11])
def _(c):
    c.disc(0, -10, 13, stone[4], 5).disc(0, -10, 9, water[1], 3).rect(-13, -10, 27, 8, stone[3]).disc(0, -2, 13, stone[3], 3)
    c.paste(Canvas(27, 5, 0).disc(13, 0, 9, water[2], 3), -13, -10)
    for x, y in ((-10, -7), (-3, -4), (4, -7), (9, -3), (-7, -1), (1, -8)):
        c.rect(x, y, 4, 1, stone[2])
    c.rect(-12, -28, 2, 19, wood[3]).rect(11, -28, 2, 19, wood[2]).rect(-10, -22, 21, 2, wood[4]).rect(-1, -21, 1, 8, wood[5]).rect(-3, -15, 5, 4, wood[4]).rect(-3, -15, 5, 1, grey[4])
    tiles(c, -9, -38, 19, 11, red, 3, 6, 5, 6)


# ---- the town
@new("treeshop", 116, 112, foot=[-34, -20, 68, 21], door=[0, 4], light=[[24, -22, 24, 2, 140], [-26, -40, 18, 2, 90]])
def _(c):
    from nature import crown
    for y in range(-72, 1):
        k = max(0, y + 18) ** 2 // 22
        a = 27 + k
        c.rect(-a, y, a * 2, 1, wood[3]).rect(-a, y, 4, 1, wood[4]).rect(a - 8, y, 8, 1, wood[2])
    for x in range(-22, 22, 7):
        for y in range(-66, -8, 11):
            c.rect(x + y % 5, y, 1, 6, wood[2])
    crown(c, [(-34, -70, 16, 13), (34, -72, 16, 13), (0, -66, 20, 12), (-17, -72, 16, 12), (18, -73, 16, 12), (0, -82, 20, 14), (-18, -84, 18, 14), (20, -86, 18, 14), (0, -98, 16, 12), (-42, -80, 10), (43, -82, 10)], leaf, 4, 9)
    door(c, -9, -28, 18, 27, red, 3, glassy=False)
    c.disc(0, -20, 3, gold[5]).rect(-1, -26, 2, 26, red[2]).disc(0, -20, 2, gold[4])
    window(c, -24, -30, 9, 9)
    c.disc(18, -34, 5, glass[1]).ring(18, -34, 6, wood[4], 1.4).rect(18, -39, 1, 11, wood[4])
    sign(c, -14, -46, 28, 11).paste(grid("""
...666....
.6666666.6
666666666.
.66666.66.
..666.....""".strip().split("\n")), -5, -43)
    lamp(c, 22, -24)
    c.rect(-46, -8, 13, 8, wood[4]).rect(-46, -8, 13, 2, wood[5]).rect(-44, -12, 4, 4, orange[2]).rect(-39, -11, 4, 3, red[3]).rect(-46, -4, 13, 1, wood[2])


@new("post", 84, 76, foot=[-36, -24, 72, 25], door=[-10, 4], light=[[8, -21, 22, 2, 130]])
def _(c):
    wall(c, -34, -34, 68, 34, wood, 7, (blue, 3))
    tiles(c, -30, -68, 60, 34, blue, 3, 10)
    c.rect(-41, -34, 82, 2, blue[1]).rect(-34, -32, 68, 2, wood[6])
    gable(c, -10, -62, 18, 28, blue, 3)
    c.rect(-18, -50, 16, 10, grey[7]).line(-18, -50, -10, -45, red[3]).line(-3, -50, -10, -45, red[3]).frame(-18, -50, 16, 10, grey[4])
    door(c, -18, -24, 16, 23, blue, 4)
    window(c, 10, -26, 18, 12, blue, 3, box=(gold[4], grey[7]))
    lamp(c, 2, -23)
    c.rect(37, -14, 9, 14, red[3]).rect(37, -14, 9, 3, red[4]).rect(39, -9, 5, 1, ink[1]).rect(37, -2, 9, 2, red[2])


@new("tailor", 84, 80, foot=[-36, -24, 72, 25], door=[-20, 4], light=[[-20, -30, 20, 2, 110], [14, -12, 24, 3, 110]])
def _(c):
    wall(c, -34, -36, 68, 36, pink, 5, (purple, 3))
    tiles(c, -30, -70, 60, 34, purple, 3, 10, 5, 6)
    c.rect(-41, -36, 82, 2, purple[1])
    c.rect(-34, -34, 68, 7, grey[7])
    for x in range(-34, 34, 8):
        c.rect(x, -34, 4, 7, pink[2]).rect(x, -27, 4, 1, pink[1]).rect(x + 4, -27, 4, 1, grey[5])
    door(c, -28, -23, 15, 22, purple, 4)
    c.rect(-3, -24, 34, 20, purple[2]).rect(-2, -23, 32, 18, glass[2]).rect(-2, -7, 32, 2, wood[5])
    for x, a, b in ((4, red[3], red[2]), (14, blue[4], blue[3]), (24, gold[4], gold[3])):                              # dresses in the window
        c.rect(x - 1, -20, 3, 4, a).rect(x - 3, -16, 7, 8, a).rect(x + 2, -16, 2, 8, b).rect(x, -22, 1, 2, wood[3])
    c.rect(-8, -60, 16, 13, wood[6]).rect(-8, -48, 16, 1, wood[4]).line(-4, -51, 3, -58, grey[4], 2).line(-4, -58, 3, -51, grey[3], 2)


@new("workshop", 92, 78, foot=[-40, -24, 80, 25], door=[-16, 4], smoke=[26, -78], light=[[14, -20, 28, 1, 130]])
def _(c):
    chimney(c, 21, -76, 34, stone)
    c.rect(-38, -34, 76, 34, brick[3])
    for j, y in enumerate(range(-34, 0, 4)):
        c.rect(-38, y, 76, 1, brick[2])
        for x in range(-38 + j % 2 * 5, 38, 10):
            c.rect(x, y, 1, 4, brick[2])
    for i in range(4):                                                                                             # saw-tooth roof
        x = -42 + i * 21
        c.poly([(x, -36), (x, -52), (x + 20, -38), (x + 20, -36)], stone[3]).rect(x, -50, 3, 13, glass[2]).line(x, -52, x + 20, -38, stone[4], 2)
    c.rect(-43, -37, 86, 3, stone[2])
    door(c, -25, -24, 18, 23, wood, 4, glassy=False)
    c.rect(2, -24, 28, 24, ink[2]).rect(2, -24, 28, 5, stone[4]).rect(2, -21, 28, 1, stone[3]).rect(2, -19, 28, 1, stone[2])
    c.rect(6, -8, 12, 8, stone[3]).rect(8, -10, 8, 2, stone[4]).rect(21, -13, 6, 13, wood[3]).rect(22, -11, 4, 2, G_ORANGE)
    c.disc(-16, -44, 8, gold[3]).disc(-16, -44, 4, stone[1]).disc(-16, -44, 2, gold[4])
    for x, y in ((-26, -45), (-8, -45), (-17, -54), (-17, -36), (-23, -52), (-10, -52), (-23, -38), (-10, -38)):
        c.rect(x, y, 3, 3, gold[3])


@new("library", 104, 104, foot=[-44, -26, 88, 27], door=[-14, 4], light=[[-14, -34, 24, 2, 120], [30, -74, 26, 5, 60]])
def _(c):
    wall(c, -42, -40, 84, 40, stone, 4, (stone, 2), 5)
    for y in range(-36, -6, 8):
        for x in range(-38 + y % 3 * 4, 14, 14):
            c.rect(x, y, 5, 1, stone[3])
    tiles(c, -40, -62, 56, 22, green, 2, 6, 5, 7)
    c.rect(-47, -40, 66, 2, green[1])
    c.rect(14, -66, 34, 66, stone[4]).rect(14, -66, 3, 66, stone[5]).rect(40, -66, 8, 66, stone[3]).rect(14, -5, 34, 5, stone[3])           # tower with a dome
    c.disc(31, -68, 18, sea[3], 20).rect(12, -68, 40, 22, 0)
    c.rect(14, -68, 34, 28, stone[4]).rect(14, -68, 3, 28, stone[5]).rect(40, -68, 8, 28, stone[3]).rect(12, -69, 38, 3, stone[2])
    c.disc(25, -76, 8, sea[4], 9).rect(12, -69, 38, 1, stone[5]).rect(29, -88, 6, 19, ink[2]).line(33, -78, 45, -92, gold[3], 3).rect(44, -94, 4, 3, gold[4])
    window(c, 25, -58, 11, 15, stone, 2)
    window(c, 25, -30, 11, 13, stone, 2)
    door(c, -23, -28, 18, 27, green, 3)
    window(c, -38, -27, 10, 14, stone, 2)
    window(c, 0, -27, 10, 14, stone, 2)
    sign(c, -23, -44, 18, 9).rect(-20, -42, 5, 5, red[3]).rect(-14, -42, 5, 5, blue[4]).rect(-15, -42, 1, 5, wood[7])


@new("teahouse", 92, 76, foot=[-40, -24, 80, 25], door=[0, 4], light=[[-26, -30, 24, 1, 130], [26, -30, 24, 1, 130]])
def _(c):
    wall(c, -36, -32, 72, 32, wood, 7, (red, 2), 4)
    for y in range(-68, -31):                                                                                       # a roof that curves up at the ends
        t = (y + 68) / 36
        a = int(18 + 26 * t ** 1.7)
        k = 3 if (y + 68) % 5 else 4
        c.rect(-a, y, a * 2, 1, sea[k - 1 if (y + 68) % 5 == 4 else k])
    for s in (-1, 1):
        c.line(s * 40, -33, s * 48, -39, sea[2], 3)
    c.rect(-19, -70, 38, 3, gold[3]).rect(-21, -72, 3, 4, gold[4]).rect(18, -72, 3, 4, gold[4]).rect(-42, -33, 84, 2, sea[1])
    c.rect(-10, -26, 20, 26, wood[2]).rect(-9, -25, 18, 25, red[3]).rect(0, -25, 1, 25, red[2])
    for x in (-9, -3, 3):
        c.rect(x, -26, 5, 9, blue[2]).rect(x + 1, -21, 3, 2, grey[7])
    for x in (-32, 16):
        window(c, x, -25, 15, 13, red, 2, cross=False)
        for i in range(3, 15, 4):
            c.rect(x + i, -25, 1, 13, red[2])
        c.rect(x, -19, 15, 1, red[2])
    for x in (-27, 26):
        c.rect(x - 1, -32, 3, 2, wood[1]).disc(x, -27, 3, G_RED, 3).rect(x - 1, -23, 3, 1, gold[4])
    sign(c, -12, -48, 24, 10, wood, 2).rect(-6, -45, 9, 4, grey[7]).rect(3, -44, 2, 2, grey[7]).rect(-4, -47, 1, 1, grey[6]).rect(-1, -47, 1, 1, grey[6])


@new("arcade", 112, 82, foot=[-50, -24, 100, 25], door=[0, 4], light=[[0, -48, 40, 7, 150], [-34, -14, 22, 5, 100], [34, -14, 22, 5, 100]])
def _(c):
    wall(c, -48, -38, 96, 38, brick, 3, (stone, 2), 5)
    for y in range(-34, -5, 5):
        for x in range(-44 + y % 2 * 5, 44, 10):
            c.rect(x, y, 5, 1, brick[2])
    tiles(c, -46, -62, 92, 24, stone, 2, 8, 6, 9)
    c.rect(-54, -38, 108, 3, stone[1])
    c.disc(0, -64, 11, wood[7]).ring(0, -64, 11, wood[2], 2).line(0, -64, 0, -71, ink[1]).line(0, -64, 5, -62, ink[1])                      # the clock of the old station
    c.rect(-36, -52, 72, 12, ink[1]).frame(-36, -52, 72, 12, G_PINK)
    for i, ch in enumerate("ARCADE"):
        c.text(-24 + i * 9, -48, ch, (G_CYAN, G_YELLOW, G_PINK, G_GREEN, G_ORANGE, G_VIOLET)[i])
    door(c, -12, -26, 24, 25, blue, 2)
    for x in (-40, 20):
        c.rect(x - 1, -27, 22, 20, stone[1]).rect(x, -26, 20, 18, ink[2])
        for i, g in enumerate((G_CYAN, G_PINK, G_GREEN)):
            c.rect(x + 2 + i * 6, -20, 5, 12, ink[3]).rect(x + 3 + i * 6, -18, 3, 4, g)


@new("fishhut", 84, 70, foot=[-34, -22, 68, 23], door=[8, 4], light=[[24, -22, 22, 2, 130]])
def _(c):
    c.rect(-32, -30, 64, 26, sea[4])
    for y in range(-26, -4, 5):
        c.rect(-32, y, 64, 1, sea[3])
    c.rect(-32, -30, 2, 26, wood[2]).rect(30, -30, 2, 26, wood[2])
    for x in (-30, -12, 10, 26):
        c.rect(x, -4, 4, 6, wood[2])
    c.rect(-34, -4, 68, 2, wood[4]).rect(-34, -2, 68, 1, wood[2])
    for j in range(30):                                                                                              # a roof of reeds
        a = 25 + j * 14 // 29
        c.rect(-a, -60 + j, a * 2, 1, gold[3 if j % 9 else 2])
        for i in range(-a + j * 3 % 5, a, 5):
            c.set(i, -60 + j, gold[2] if j % 9 < 6 else gold[4])
    c.rect(-39, -30, 78, 2, gold[1]).rect(-26, -62, 52, 3, gold[2])
    door(c, 1, -24, 15, 20, wood, 4, glassy=False)
    c.disc(8, -17, 2, glass[2])
    window(c, -24, -23, 15, 11, wood, 5, box=(grey[7], blue[5]))
    lamp(c, 22, -23)
    c.line(38, -2, 44, -40, wood[4]).line(44, -40, 41, -18, grey[5]).rect(39, -19, 5, 3, blue[5]).rect(43, -20, 2, 2, blue[5])


@new("herbhut", 72, 66, foot=[-28, -20, 56, 21], door=[0, 4], light=[[0, -30, 24, 4, 90]])
def _(c):
    c.disc(0, -14, 27, wood[6], 17).rect(-30, 0, 60, 4, 0).disc(-8, -18, 14, wood[7], 10).rect(-26, -3, 52, 3, wood[4])
    c.disc(0, -36, 33, green[3], 9).disc(0, -39, 31, green[4], 8).disc(-6, -42, 20, green[5], 5)                      # a lotus leaf as a roof
    for x in (-22, -10, 4, 17):
        c.line(0, -44, x * 3 // 2, -34, green[3])
    c.rect(-2, -58, 3, 14, green[3]).disc(0, -58, 5, pink[4], 4).disc(0, -56, 4, pink[3], 2).rect(-1, -60, 2, 3, gold[4])
    c.disc(0, -12, 9, wood[3], 12).rect(-9, -12, 19, 12, wood[3]).disc(0, -12, 7, green[3], 10).rect(-7, -12, 15, 12, green[3]).rect(0, -20, 1, 20, green[2]).rect(3, -9, 2, 2, gold[4])
    c.disc(-18, -14, 4, glass[1]).ring(-18, -14, 5, wood[4], 1.3).disc(18, -14, 4, glass[1]).ring(18, -14, 5, wood[4], 1.3)


# ---- sights
@new("windmill", 60, 92, foot=[-20, -16, 40, 17], door=[0, 4])
def _(c):
    for y in range(-62, 1):
        a = 13 + (y + 62) * 9 // 62
        c.rect(-a, y, a * 2, 1, wood[7]).rect(-a, y, 3, 1, wood[8]).rect(a - 7, y, 7, 1, wood[6])
    for y in range(-54, -6, 12):
        c.rect(-8 + y % 5 * 3, y, 6, 1, wood[6]).rect(3 - y % 3 * 4, y + 5, 5, 1, wood[6])
    c.rect(-22, -4, 44, 4, stone[3]).rect(-22, -4, 44, 1, stone[4])
    c.poly([(-16, -62), (0, -84), (16, -62)], red[3]).poly([(3, -62), (1, -82), (15, -62)], red[2]).rect(-17, -63, 34, 2, red[1])
    door(c, -7, -22, 14, 21, red, 3)
    window(c, -4, -42, 8, 8)
    c.rect(-2, -66, 5, 5, wood[2])


@new("sails", 84, 84, 4, 6, below=42)
def _(c, i):
    for q in range(4):
        a = math.tau * (q / 4 + i / 16) + .2
        u, v = math.cos(a), math.sin(a)
        c.line(0, 0, u * 37, v * 37, wood[3], 2)
        for n in range(9, 37):
            for m in range(1, 9):
                c.set(round(u * n - v * m), round(v * n + u * m), wood[8] if n % 7 and m < 8 else wood[4])
    c.disc(0, 0, 3, wood[2])


@new("lighthouse", 62, 130, foot=[-20, -14, 40, 15], door=[0, 4], lamp=[0, -106])
def _(c):
    for y in range(-92, 1):
        a = 11 + (y + 92) * 8 // 92
        k = (y + 92) // 16 % 2
        r, s = ((red, 3), (grey, 7))[k]
        c.rect(-a, y, a * 2, 1, r[s]).rect(a - 7, y, 7, 1, r[s - 1 - (r is grey)]).rect(-a, y, 2, 1, r[s + (r is red)])
    c.rect(-16, -95, 32, 4, stone[2]).rect(-16, -95, 32, 1, stone[4]).rect(-15, -100, 1, 5, stone[2]).rect(14, -100, 1, 5, stone[2]).rect(-15, -100, 30, 1, stone[2])
    c.rect(-9, -112, 18, 17, ink[2]).rect(-7, -111, 14, 16, glass[2]).rect(-3, -109, 6, 13, G_YELLOW).rect(-1, -111, 2, 16, ink[2])
    c.poly([(-11, -112), (0, -124), (10, -112)], red[2]).poly([(-11, -112), (-1, -124), (-1, -112)], red[3]).rect(-1, -127, 2, 4, red[2])
    door(c, -7, -22, 14, 21, wood, 3)
    window(c, -4, -48, 7, 9, stone, 2)
    window(c, -3, -76, 6, 8, stone, 2)
    c.rect(-22, -3, 44, 3, stone[3]).rect(-22, -3, 44, 1, stone[4])


@new("mine", 80, 72, foot=[-36, -26, 72, 20], door=[0, 0], light=[[0, -30, 30, 2, 150]])
def _(c):
    from nature import rock
    rock(c, [(-37, 0), (-38, -20), (-31, -38), (-20, -52), (-6, -62), (8, -62), (22, -52), (32, -36), (38, -16), (37, 0)], 4, True)
    for x, y, h in ((-28, -34, 9), (-24, -28, 6), (25, -36, 8), (29, -24, 7), (-12, -52, 6), (10, -54, 7)):
        c.rect(x, y, 1, h, stone[2])
    c.rect(-14, -30, 28, 30, ink[0]).rect(-14, -30, 28, 6, ink[1])
    c.rect(-19, -35, 38, 5, wood[4]).rect(-19, -35, 38, 1, wood[5]).rect(-19, -31, 38, 1, wood[2]).rect(-17, -30, 5, 30, wood[3]).rect(-17, -30, 1, 30, wood[4]).rect(12, -30, 5, 30, wood[3]).rect(12, -30, 1, 30, wood[4])
    c.rect(-9, -2, 18, 1, stone[4]).rect(-10, 0, 4, 1, wood[3]).rect(-2, 0, 4, 1, wood[3]).rect(6, 0, 4, 1, wood[3])
    c.rect(0, -30, 1, 4, stone[4]).rect(-2, -26, 5, 5, ink[2]).rect(-1, -25, 3, 3, G_YELLOW)


@new("cottage", 80, 72, foot=[-34, -22, 68, 23], door=[14, 4], smoke=[-20, -70], light=[[26, -20, 20, 2, 120]])
def _(c):
    chimney(c, -26, -68, 20, stone)
    wall(c, -32, -32, 64, 32, sand, 4, (wood, 3))
    tiles(c, -28, -62, 56, 30, green, 3, 10, 5, 7)
    c.rect(-39, -32, 78, 2, green[1])
    window(c, -24, -24, 20, 11, box=(purple[5], grey[7]), curtain=green[6])
    door(c, 7, -23, 14, 22, green, 3)
    c.disc(-6, -46, 6, wood[6]).disc(-6, -46, 4, glass[1])


# ---- stalls
def stall(c, ramp, k, goods, lantern=False):
    c.rect(-24, -30, 2, 30, wood[2]).rect(22, -30, 2, 30, wood[2]).rect(-22, -28, 44, 14, wood[1])
    c.rect(-26, -14, 52, 14, wood[4]).rect(-26, -14, 52, 3, wood[6]).rect(-26, -2, 52, 2, wood[2])
    for x in range(-20, 24, 10):
        c.rect(x, -11, 1, 9, wood[3])
    for i in range(7):
        x = -28 + i * 8
        a, b = (ramp[k], ramp[k - 1]) if i % 2 == 0 else (grey[7], grey[5])
        c.rect(x, -40, 8, 11, a).rect(x, -31, 8, 2, b).rect(x + 1, -29, 6, 1, b)
    c.rect(-28, -41, 56, 2, ramp[k - 1])
    goods(c)


def _fruit(c):
    for i, (a, b) in enumerate(((red[3], red[2]), (orange[3], orange[2]), (green[4], green[3]), (purple[4], purple[3]))):
        x = -23 + i * 12
        c.rect(x, -17, 10, 4, wood[3])
        for q in range(3):
            c.rect(x + q * 3 + 1, -20 + q % 2, 3, 3, a).set(x + q * 3 + 3, -18 + q % 2, b)


def _jars(c):
    for i, a in enumerate((gold[4], pink[3], sea[4], red[3], blue[4], green[5])):
        x = -22 + i * 8
        c.rect(x, -20, 5, 6, a).rect(x + 1, -22, 3, 2, wood[5])


def _toys(c):
    c.rect(-21, -20, 7, 6, red[3]).rect(-19, -23, 3, 3, gold[4]).disc(-7, -18, 3, blue[4]).rect(1, -22, 5, 8, grey[7]).rect(2, -21, 1, 1, ink[1]).rect(4, -21, 1, 1, ink[1]).rect(10, -19, 11, 4, gold[4]).rect(12, -22, 5, 3, gold[4]).rect(11, -15, 2, 2, ink[1]).rect(17, -15, 2, 2, ink[1])


new("stall_red", 60, 46, foot=[-26, -12, 52, 13])(lambda c: stall(c, red, 3, _fruit))
new("stall_blue", 60, 46, foot=[-26, -12, 52, 13])(lambda c: stall(c, blue, 4, _jars))
new("stall_green", 60, 46, foot=[-26, -12, 52, 13])(lambda c: stall(c, green, 4, _toys))


@new("nightstall", 88, 66, foot=[-38, -14, 76, 15], light=[[-30, -38, 34, 1, 190], [30, -38, 34, 1, 190], [0, -24, 40, 2, 140]])
def _(c):
    c.rect(-34, -46, 3, 46, wood[2]).rect(31, -46, 3, 46, wood[2]).rect(-31, -44, 62, 28, wood[1])
    for i, (a, w) in enumerate(((red[3], 6), (sea[4], 5), (gold[3], 6), (grey[6], 5), (purple[4], 6), (red[4], 5), (blue[4], 6), (green[4], 5))):         # shelf with bowls and bottles
        x = -29 + i * 7
        c.rect(x, -31, w, 4, a).rect(x + 1, -37 - i % 3, 2, 5 + i % 3, (green[3], wood[4], glass[1])[i % 3])
    c.rect(-31, -27, 62, 2, wood[4]).rect(-31, -40, 62, 1, wood[3])
    c.rect(-38, -17, 76, 17, wood[3]).rect(-38, -17, 76, 4, wood[5]).rect(-38, -13, 76, 1, wood[2]).rect(-38, -2, 76, 2, wood[1])
    for x in range(-30, 38, 12):
        c.rect(x, -12, 1, 10, wood[2])
    for i in range(8):                                                                                               # short curtains
        c.rect(-34 + i * 9 - (i > 3), -46, 8, 13, blue[2 if i % 2 else 3]).rect(-32 + i * 9 - (i > 3), -42, 4, 4, grey[7] if i in (1, 3, 5) else blue[2 if i % 2 else 3])
    for y in range(-60, -45):
        a = 32 + (y + 60) * 8 // 14
        c.rect(-a, y, a * 2, 1, wood[4 if (y + 60) % 5 == 0 else 3 if (y + 60) % 5 < 4 else 2])
    c.rect(-41, -46, 82, 1, wood[1]).rect(-14, -58, 28, 11, wood[6]).rect(-14, -48, 28, 1, wood[4])
    c.rect(-6, -54, 12, 6, crab[3]).rect(-9, -53, 3, 2, crab[3]).rect(6, -53, 3, 2, crab[3]).rect(-4, -53, 2, 2, ink[1]).rect(2, -53, 2, 2, ink[1])
    for x in (-31, 30):
        c.rect(x, -45, 1, 3, wood[1]).disc(x, -37, 4, G_ORANGE, 5).rect(x - 2, -43, 5, 1, wood[1]).rect(x - 2, -32, 5, 1, wood[1]).rect(x - 3, -37, 7, 1, glow[0])
    c.disc(-20, -19, 6, stone[2], 3).rect(-26, -19, 13, 3, stone[1]).disc(-20, -20, 4, orange[2], 1.4).rect(8, -21, 9, 4, grey[7]).rect(9, -23, 7, 2, wood[5]).rect(22, -20, 3, 3, red[3]).rect(26, -21, 2, 4, wood[1])
