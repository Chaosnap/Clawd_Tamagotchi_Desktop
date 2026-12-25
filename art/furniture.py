"""Furniture (sheet "furniture", names u_...). Anchor: middle of the lower edge of the front.
on: floor (default), wall (hangs; y counts from its lower edge), rug (lies under everything), table (small, may stand on a top).
foot: ground that it takes; top: a surface for small things x, y, w, h; seat: where he sits or lies; light: x, y, radius, shade of glow, strength."""
import math
from px import *
from pix import grid

S = Sheet("furniture")


def new(name, w, h, frames=1, tpf=10, below=2, foot=None, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h, 0, (w // 2, h - below))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        if foot:
            meta["foot"] = [-foot[0] // 2, -foot[1], foot[0], foot[1]]
        S.add("u_" + name, fs, tpf=tpf, **meta)
        return f
    return do


def rows(name, *text, foot=None, **kw):
    if foot:
        kw["foot"] = [-foot[0] // 2, -foot[1], foot[0], foot[1]]
    S.add("u_" + name, [grid(t.strip("\n").split("\n"), name) for t in text], **kw)


def cab(c, x, y, w, d, h, ramp=wood, k=4, feet=0):
    """A block: top face d deep, front h high, its lower edge at y."""
    if feet:
        c.rect(x + 1, y - feet, 3, feet, ramp[k - 2]).rect(x + w - 4, y - feet, 3, feet, ramp[k - 2])
        y -= feet
    return c.rect(x, y - h - d, w, d, ramp[k + 1]).rect(x, y - h, w, h, ramp[k]).rect(x, y - h, w, 1, ramp[k - 1]).rect(x, y - 1, w, 1, ramp[k - 1])


def drawers(c, x, y, w, h, nx, ny, ramp=wood, k=4, knob=None):
    for i in range(nx):
        for j in range(ny):
            a, b, ww, hh = x + i * w // nx, y + j * h // ny, w // nx - 1, h // ny - 1
            c.frame(a, b, ww, hh, ramp[k - 1]).rect(a + ww // 2 - 1, b + hh // 2, 2, 1, knob or gold[4])
    return c


# ---- beds, seen from the side: his head lies on the pillow at the left
def bed(name, frame, k, sheet, dots, w=50, canopy=None):
    @new(name, w + 8, 62, foot=(w, 12), seat=[-w // 2 + 15, -12], blanket=1)
    def _(c):
        h = w // 2
        if canopy:
            c.rect(-h, -52, 3, 52, frame[k]).rect(h - 3, -52, 3, 52, frame[k - 1]).rect(-h - 2, -56, w + 4, 6, canopy[3]).rect(-h - 2, -51, w + 4, 1, canopy[2])
            for x in range(-h, h, 6):
                c.rect(x, -50, 4, 2, canopy[3])
            c.rect(-h + 3, -50, 5, 30, canopy[3]).rect(-h + 7, -50, 1, 28, canopy[2])
        c.rect(-h, -25, 4, 25, frame[k]).rect(-h, -25, 4, 2, frame[k + 1]).rect(-h + 4, -22, 2, 14, frame[k - 1]).rect(h - 4, -17, 4, 17, frame[k]).rect(h - 4, -17, 4, 2, frame[k + 1])
        c.rect(-h + 4, -7, w - 8, 4, frame[k]).rect(-h + 4, -4, w - 8, 1, frame[k - 1]).rect(-h + 4, -12, w - 8, 5, grey[7]).rect(-h + 4, -8, w - 8, 1, grey[6])
        c.rect(-h + 6, -16, 12, 5, grey[7]).rect(-h + 6, -12, 12, 1, grey[6]).rect(-h + 5, -15, 1, 3, grey[6])
        dots(c, -h + 17, -14, w - 21, 10)
        c.rect(-h + 17, -14, 3, 10, sheet)


def patch(c, x, y, w, h):
    cols = (red[3], sea[3], gold[4], wood[7], orange[3], blue[4], pink[3])
    for j in range(0, h, 5):
        for i in range(0, w, 6):
            c.rect(x + i, y + j, min(6, w - i), min(5, h - j), cols[(i // 6 * 3 + j // 5 * 2) % 7])


def plain(a, b, step=0):
    def f(c, x, y, w, h):
        c.rect(x, y, w, h, a).rect(x, y + h - 3, w, 3, b)
        if step:
            for j in range(2, h - 3, 4):
                for i in range(2 + j % 8 // 4 * 3, w - 1, 6):
                    c.rect(x + i, y + j, 1 if step == 1 else 2, 1, b if step == 1 else gold[4])
    return f


bed("bed_patch", wood, 3, wood[7], patch)
bed("bed_blue", wood, 5, grey[7], plain(blue[4], blue[3], 1))
bed("bed_star", indigo, 2, indigo[3], plain(indigo[1], indigo[0], 2))
bed("bed_pink", grey, 6, pink[4], plain(pink[3], pink[2], 1))
bed("bed_royal", gold, 3, gold[5], plain(purple[3], purple[2], 2), 56, red)


@new("futon", 56, 16, foot=(50, 12), seat=[-11, -6], blanket=1)
def _(c):
    c.rect(-25, -5, 50, 5, grey[7]).rect(-25, -2, 50, 2, grey[5]).rect(-23, -9, 13, 5, wood[7]).rect(-23, -5, 13, 1, wood[6]).rect(-10, -8, 35, 7, green[4]).rect(-10, -8, 3, 7, green[5])
    for x in range(-4, 24, 6):
        c.rect(x, -6, 2, 2, green[5]).rect(x + 3, -3, 2, 1, green[5])


@new("hammock", 60, 40, foot=(52, 8), seat=[0, -12])
def _(c):
    c.line(-26, 0, -26, -32, wood[3], 3).line(26, 0, 26, -32, wood[2], 3)
    for x in range(-25, 26):
        y = round(-27 + (1 - (x / 25) ** 2) * 18)
        c.rect(x, y, 1, 6 if abs(x) < 20 else 2, (red[3], wood[7], sea[3])[(x + 25) // 5 % 3])


# ---- seats
def sofa(name, r, k, w=44):
    @new(name, w + 6, 30, foot=(w, 13), seat=[0, -9])
    def _(c):
        h = w // 2
        c.rect(-h + 3, -25, w - 6, 14, r[k]).rect(-h + 3, -25, w - 6, 2, r[k + 1]).rect(-h + 4, -12, w - 8, 5, r[k + 1]).rect(-h + 4, -7, w - 8, 5, r[k])
        c.rect(-h, -17, 6, 15, r[k]).rect(h - 6, -17, 6, 15, r[k]).rect(-h, -17, 6, 2, r[k + 1]).rect(h - 6, -17, 6, 2, r[k + 1]).rect(-h + 4, -3, w - 8, 1, r[k - 1])
        for x in range(-h + 5 + (w - 10) // max(1, w // 20), h - 8, max(12, (w - 10) // max(1, w // 20))):
            c.rect(x, -23, 1, 19, r[k - 1])
        c.rect(-h + 2, -2, 3, 2, wood[2]).rect(h - 5, -2, 3, 2, wood[2])


sofa("sofa_red", red, 3)
sofa("sofa_green", green, 3)
sofa("sofa_blue", blue, 3)
sofa("sofa_cream", wood, 6)
sofa("armchair", orange, 1, 26)
sofa("armchair_sea", sea, 3, 26)
for n, r, k in (("bean_blue", blue, 4), ("bean_red", red, 3), ("bean_green", green, 4)):
    new(n, 30, 22, foot=(24, 10), seat=[0, -7])(lambda c, r=r, k=k: c.disc(0, -7, 13, r[k], 7).disc(-2, -13, 8, r[k], 5).disc(-1, -11, 9, r[k + 1], 3).rect(-10, -2, 21, 2, r[k - 1]))
new("chair", 18, 28, foot=(12, 8), seat=[0, -8])(lambda c: c.rect(-6, -23, 12, 3, wood[4]).rect(-6, -18, 12, 2, wood[4]).rect(-6, -23, 2, 23, wood[3]).rect(4, -23, 2, 23, wood[2]).rect(-6, -10, 12, 4, wood[5]).rect(-6, -6, 12, 1, wood[3]).rect(-5, -5, 2, 5, wood[3]).rect(3, -5, 2, 5, wood[3]))
new("stool", 14, 14, foot=(10, 7), seat=[0, -9])(lambda c: c.rect(-5, -11, 10, 4, red[3]).rect(-5, -8, 10, 1, red[2]).rect(-4, -7, 2, 7, wood[3]).rect(2, -7, 2, 7, wood[2]))
new("chair_office", 20, 30, foot=(12, 8), seat=[0, -9])(lambda c: c.rect(-7, -27, 14, 13, ink[2]).rect(-7, -27, 14, 2, ink[3]).rect(-7, -12, 14, 4, ink[3]).rect(-1, -8, 2, 5, grey[4]).rect(-6, -3, 12, 2, grey[2]).rect(-7, -2, 3, 2, ink[1]).rect(4, -2, 3, 2, ink[1]).rect(-9, -16, 2, 5, grey[2]).rect(7, -16, 2, 5, grey[2]))
new("chair_game", 22, 36, foot=(14, 8), seat=[0, -10])(lambda c: c.rect(-7, -34, 14, 20, ink[1]).rect(-7, -34, 3, 20, red[3]).rect(4, -34, 3, 20, red[3]).rect(-4, -32, 8, 4, grey[7]).rect(-8, -14, 16, 5, ink[2]).rect(-8, -14, 3, 5, red[3]).rect(5, -14, 3, 5, red[3]).rect(-1, -9, 2, 6, grey[3]).rect(-7, -3, 14, 2, grey[2]).rect(-8, -2, 3, 2, ink[1]).rect(5, -2, 3, 2, ink[1]))


@new("chair_rock", 26, 32, foot=(16, 9), seat=[-1, -9])
def _(c):
    c.line(-9, 0, 9, 0, wood[2], 2).line(-10, -2, -9, -1, wood[2], 2).line(9, -1, 11, -3, wood[2], 2).rect(-7, -28, 14, 4, wood[4]).rect(-7, -10, 15, 4, wood[4])
    for x in range(-6, 7, 3):
        c.rect(x, -24, 1, 15, wood[3])
    c.rect(-7, -28, 2, 28, wood[3]).rect(6, -14, 2, 13, wood[3]).rect(-5, -13, 12, 3, red[3])


@new("throne", 34, 48, foot=(24, 12), seat=[0, -11])
def _(c):
    c.rect(-11, -40, 22, 40, gold[3]).rect(-9, -37, 18, 24, red[3]).rect(-9, -37, 18, 2, red[2]).rect(-13, -18, 5, 18, gold[3]).rect(8, -18, 5, 18, gold[2]).rect(-13, -18, 5, 2, gold[4]).rect(8, -18, 5, 2, gold[4]).rect(-9, -13, 18, 6, red[4]).rect(-9, -7, 18, 6, red[2])
    for x in (-10, -1, 8):
        c.rect(x, -44, 3, 5, gold[4])


# ---- tables
def table(name, w, r=wood, k=4, h=9, cloth=None, d=9):
    @new(name, w + 4, 30, foot=(w, d + 2), top=[-w // 2, -h - d - 2, w, d])
    def _(c):
        a = w // 2
        c.rect(-a + 2, -h, 3, h, r[k - 1]).rect(a - 5, -h, 3, h, r[k - 2]).rect(-a, -h - d, w, d, r[k + 1]).rect(-a, -h, w, 3, r[k]).rect(-a, -h + 2, w, 1, r[k - 1])
        if cloth:
            for x in range(-a, a, 4):
                c.rect(x, -h - d, 4, d + 4, cloth[(x + a) // 4 % 2])
            c.rect(-a, -h + 3, w, 1, grey[5])


table("table", 38)
table("table_dark", 38, wood, 3)
table("table_cloth", 42, cloth=(red[3], grey[7]))
table("table_long", 60)
table("table_small", 20)
table("table_white", 38, grey, 5)
new("table_round", 34, 28, foot=(26, 10), top=[-13, -21, 26, 8])(lambda c: c.rect(-2, -10, 4, 10, wood[2]).rect(-7, -2, 14, 2, wood[2]).disc(0, -13, 14, wood[3], 5).disc(0, -15, 14, wood[5], 5))


@new("kotatsu", 50, 30, foot=(44, 18), top=[-17, -22, 34, 10], seat=[0, -8])
def _(c):
    c.rect(-22, -16, 44, 16, red[3]).rect(-22, -3, 44, 3, red[2]).rect(-22, -16, 44, 2, red[4])
    for x in range(-18, 20, 8):
        c.rect(x, -8, 3, 3, gold[4]).rect(x + 4, -12, 2, 2, wood[7])
    c.rect(-17, -23, 34, 10, wood[5]).rect(-17, -14, 34, 2, wood[3])


@new("desk", 48, 34, foot=(42, 12), top=[-20, -22, 40, 8])
def _(c):
    cab(c, -21, 0, 42, 9, 13)
    c.rect(-8, -11, 16, 11, wood[1])
    drawers(c, -19, -12, 11, 12, 1, 2)
    drawers(c, 9, -12, 11, 12, 1, 2)


@new("desk_pc", 62, 46, foot=(56, 12), top=[14, -22, 12, 8], light=[[-6, -30, 26, 5, 110]], seat=[0, 4])
def _(c):
    cab(c, -28, 0, 56, 9, 13)
    c.rect(-10, -11, 20, 11, wood[1])
    drawers(c, -26, -12, 14, 12, 1, 2)
    drawers(c, 12, -12, 14, 12, 1, 2)
    for x, w in ((-25, 20), (-3, 20)):
        c.rect(x, -40, w, 17, ink[2]).rect(x + 1, -39, w - 2, 14, ink[0]).rect(x + w // 2 - 2, -23, 4, 3, grey[3]).rect(x + w // 2 - 5, -20, 10, 1, grey[3])
    for i, (x, w, g) in enumerate(((-23, 6, G_GREEN), (-21, 9, G_WHITE), (-21, 6, G_CYAN), (-19, 10, G_GREEN), (-23, 5, G_ORANGE))):
        c.rect(x, -37 + i * 2, w, 1, g)
    for i, (x, w, g) in enumerate(((0, 8, G_PINK), (2, 5, G_YELLOW), (2, 11, G_WHITE), (0, 7, G_CYAN))):
        c.rect(x, -37 + i * 3, w, 1, g)
    c.rect(-14, -17, 20, 4, grey[4]).rect(-13, -16, 18, 1, grey[6]).rect(8, -17, 3, 3, grey[6])


@new("workbench", 50, 44, foot=(44, 12), top=[-20, -22, 14, 8], light=[[10, -26, 20, 2, 90]])
def _(c):
    c.rect(-21, -13, 3, 13, stone[2]).rect(18, -13, 3, 13, stone[2]).rect(-22, -22, 44, 9, wood[5]).rect(-22, -13, 44, 3, wood[3]).rect(4, -10, 13, 10, red[3])
    drawers(c, 5, -9, 12, 9, 1, 3, red, 3, grey[6])
    c.line(16, -22, 14, -34, grey[4]).line(14, -34, 6, -38, grey[4]).rect(1, -40, 9, 4, sea[3]).rect(3, -36, 5, 1, G_YELLOW).rect(-3, -21, 12, 5, green[3]).rect(-1, -20, 3, 2, ink[1]).rect(5, -19, 2, 1, gold[4]).rect(-17, -20, 6, 2, grey[4]).rect(-18, -24, 2, 4, red[3]).rect(-14, -24, 2, 4, blue[4])


@new("till", 34, 34, top=[8, -16, 8, 6], light=[[-3, -25, 9, 6, 60]])
def _(c):  # the counter of a shop: whoever stands before it can buy something
    c.rect(-14, -13, 28, 13, wood[3]).rect(-14, -3, 28, 3, wood[2]).rect(-16, -16, 32, 3, wood[5]).rect(-14, -13, 28, 1, wood[2])
    for x in (-10, -1, 8):
        c.rect(x, -10, 4, 5, wood[4])
    c.rect(-10, -23, 15, 7, red[3]).rect(-10, -17, 15, 1, red[2]).rect(-8, -28, 11, 5, grey[2]).rect(-7, -27, 9, 3, sea[1]).rect(-5, -26, 2, 1, G_GREEN).rect(-1, -26, 2, 1, G_GREEN)
    for i in range(6):
        c.rect(-8 + i % 3 * 4, -21 + i // 3 * 2, 2, 1, wood[8])
    c.rect(10, -20, 1, 4, wood[2]).rect(8, -25, 5, 5, gold[4]).rect(10, -24, 1, 3, gold[2])


@new("vanity", 36, 50, foot=(30, 10), use="mirror")
def _(c):
    c.disc(0, -34, 12, wood[5], 14).disc(0, -34, 10, glass[1], 12).line(-5, -30, 3, -42, glass[2], 2)
    cab(c, -15, 0, 30, 7, 13, pink, 4)
    drawers(c, -13, -12, 26, 10, 2, 1, pink, 4)
    c.rect(-12, -22, 3, 4, red[3]).rect(-7, -21, 3, 3, purple[4]).rect(8, -23, 4, 5, blue[5])


# ---- cupboards and shelves
def books(c, x, y, w, h, seed):
    r, i = random.Random(seed), 0
    while i < w - 1:
        b, t = r.choice((2, 2, 3)), r.randrange(h - 3, h)
        if r.random() < .14:
            i += 2
            continue
        b = min(b, w - i)
        a = r.choice((red[3], blue[4], green[3], gold[3], purple[3], sea[3], wood[6], pink[2]))
        c.rect(x + i, y + h - t, b, t, a).rect(x + i, y + h - t + 1, b, 1, UP[a])
        i += b


def shelf(name, w, h, floors, fill, r=wood, k=3, top=None):
    @new(name, w + 4, h + 4, foot=(w, 8), **({"top": top} if top else {}))
    def _(c):
        a, s = w // 2, (h - 3) // floors
        c.rect(-a, -h, w, h, r[k]).rect(-a, -h, w, 2, r[k + 1]).rect(a - 1, -h, 1, h, r[k - 1])
        for i in range(floors):
            c.rect(-a + 2, -h + 2 + i * s, w - 4, s - 2, r[k - 2]).rect(-a + 2, -h + i * s + s, w - 4, 1, r[k + 1])
            fill(c, -a + 2, -h + 2 + i * s, w - 4, s - 2, i)


def _books(c, x, y, w, h, i):
    books(c, x + 1, y + 1, w - 2, h - 1, i * 7 + w)


def _things(c, x, y, w, h, i):
    r = random.Random(i + w)
    for q in range(x + 1, x + w - 5, 7):
        a = r.choice((red, blue, gold, purple, sea, pink, green))
        k = r.randrange(3)
        if k == 0:
            c.rect(q, y + h - 6, 5, 6, a[3]).rect(q + 1, y + h - 8, 3, 2, wood[5])
        elif k == 1:
            c.rect(q + 1, y + h - 5, 4, 5, a[4]).rect(q, y + h - 2, 6, 2, a[3])
        else:
            c.rect(q, y + h - 4, 6, 4, a[3]).rect(q + 2, y + h - 7, 2, 3, a[4])


def _plants(c, x, y, w, h, i):
    for q in range(x + 1, x + w - 5, 8):
        c.rect(q + 1, y + h - 4, 4, 4, brick[3]).rect(q, y + h - 8, 6, 4, green[4 - (q + i) % 2]).rect(q + 1, y + h - 9, 3, 1, green[5])


shelf("bookshelf", 30, 48, 4, _books)
shelf("bookshelf_wide", 46, 48, 4, _books)
shelf("bookshelf_low", 34, 22, 2, _books, top=[-17, -27, 34, 6])
shelf("shelf_things", 30, 46, 4, _things)
shelf("shelf_plants", 30, 40, 3, _plants, wood, 4)
shelf("shelf_goods", 44, 46, 4, _things, wood, 2)


@new("wardrobe", 40, 56, foot=(34, 9), use="wardrobe")
def _(c):
    cab(c, -17, 0, 34, 4, 48, wood, 4, 2)
    c.rect(-16, -48, 15, 38, wood[5]).rect(1, -48, 15, 38, wood[5]).frame(-16, -48, 15, 38, wood[3]).frame(1, -48, 15, 38, wood[3]).rect(-4, -30, 2, 4, gold[4]).rect(2, -30, 2, 4, gold[4])
    drawers(c, -16, -9, 32, 7, 2, 1)


new("dresser", 36, 34, foot=(30, 9), top=[-15, -30, 30, 7])(lambda c: drawers(cab(c, -15, 0, 30, 7, 20, wood, 5, 2), -13, -21, 27, 18, 1, 3, wood, 5))
new("chest", 28, 24, foot=(22, 10), top=[-11, -19, 22, 6])(lambda c: c.rect(-11, -18, 22, 8, wood[4]).rect(-11, -10, 22, 10, wood[3]).rect(-11, -11, 22, 1, wood[1]).rect(-11, -18, 2, 18, gold[3]).rect(9, -18, 2, 18, gold[2]).rect(-2, -12, 4, 5, gold[4]).set(0, -10, ink[1]))
new("safe", 26, 30, foot=(20, 9))(lambda c: cab(c, -10, 0, 20, 4, 20, stone, 3, 2).rect(-8, -20, 16, 16, stone[2]).disc(1, -12, 4, stone[4]).disc(1, -12, 1, ink[1]).rect(-6, -13, 2, 5, stone[4]))


@new("cabinet", 34, 50, foot=(28, 8))
def _(c):
    c.rect(-14, -46, 28, 46, wood[3]).rect(-14, -46, 28, 2, wood[4]).rect(-12, -43, 24, 27, glass[0]).rect(-12, -30, 24, 1, wood[4])
    for i, (x, y) in enumerate(((-10, -30), (-2, -30), (6, -30), (-9, -17), (0, -17), (7, -17))):
        c.rect(x, y - 6, 4, 6, (grey[7], gold[4], sea[5], pink[4], grey[6], blue[5])[i]).rect(x - 1, y - 2, 6, 1, (grey[5], gold[3], sea[4], pink[3], grey[5], blue[4])[i])
    c.line(-11, -34, -4, -42, glass[2]).rect(0, -43, 1, 27, wood[3])
    drawers(c, -12, -13, 24, 11, 2, 1, wood, 3)


# ---- the kitchen
@new("fridge", 28, 54, foot=(22, 9), use="fridge")
def _(c):
    c.rect(-11, -48, 22, 47, grey[6]).rect(-11, -48, 22, 2, grey[7]).rect(8, -46, 3, 45, grey[5]).rect(-11, -32, 22, 1, grey[4]).rect(5, -44, 2, 8, grey[4]).rect(5, -29, 2, 9, grey[4]).rect(-9, -1, 4, 1, ink[1]).rect(5, -1, 4, 1, ink[1])
    c.rect(-7, -44, 4, 4, gold[4]).rect(-1, -42, 3, 3, red[3]).rect(-8, -28, 7, 7, wood[7]).rect(-6, -26, 1, 1, ink[1]).rect(-3, -26, 1, 1, ink[1]).rect(-6, -24, 4, 1, crab[3]).rect(-5, -17, 2, 2, sea[4])


@new("stove", 34, 44, foot=(28, 11), use="cook", light=[[0, -7, 16, 1, 90]])
def _(c):
    c.rect(-14, -22, 28, 9, ink[3]).rect(-14, -13, 28, 13, ink[2]).rect(-14, -13, 28, 3, grey[3]).rect(-10, -9, 20, 7, ink[0]).rect(-8, -5, 16, 2, G_ORANGE).rect(-10, -9, 20, 1, grey[4])
    for x in (-11, -6, 3, 8):
        c.rect(x, -12, 2, 1, grey[6])
    c.disc(-7, -18, 4, ink[1], 2).disc(7, -18, 4, ink[1], 2).rect(-12, -27, 11, 8, brick[3]).rect(-13, -28, 13, 2, brick[4]).rect(-7, -30, 2, 2, ink[1]).rect(-3, -27, 2, 8, brick[2])


new("sink", 40, 34, foot=(34, 11), use="wash")(lambda c: drawers(cab(c, -17, 0, 34, 9, 13), -15, -12, 32, 11, 2, 1).rect(-10, -21, 18, 6, grey[5]).rect(-9, -20, 16, 4, grey[3]).rect(-2, -28, 2, 8, grey[4]).rect(-2, -29, 6, 2, grey[5]).rect(3, -28, 1, 3, grey[4]))
new("counter", 40, 28, foot=(34, 11), top=[-17, -22, 34, 8])(lambda c: drawers(cab(c, -17, 0, 34, 9, 13), -15, -12, 32, 11, 2, 1))
new("counter_white", 40, 28, foot=(34, 11), top=[-17, -22, 34, 8])(lambda c: drawers(cab(c, -17, 0, 34, 9, 13, grey, 5), -15, -12, 32, 11, 2, 1, grey, 5, grey[3]))


@new("oven_brick", 44, 50, foot=(36, 13), use="cook", light=[[0, -14, 34, 1, 170]])
def _(c):
    c.disc(0, -20, 18, brick[3], 20).rect(-18, -20, 37, 20, brick[3]).rect(-20, -4, 41, 4, stone[3]).rect(-5, -48, 10, 12, brick[2])
    for y in range(-36, -4, 5):
        for x in range(-16 + y % 2 * 5, 16, 10):
            if c.get(x, y) == brick[3]:
                c.rect(x, y, 5, 1, brick[2])
    c.disc(0, -14, 10, ink[0], 8).rect(-10, -14, 21, 9, ink[0]).disc(0, -8, 7, G_ORANGE, 4).disc(0, -7, 4, G_YELLOW, 3).rect(-10, -5, 21, 2, stone[4])


rows("coffee", """
.RRRRRRR.
.RRRRRRR.
.XX66rXX.
.R..5..R.
.R.n5n.R.
.R.666.R.
.R.666.R.
XXXXXXXXX""", on="table", use="coffee")
rows("kettle", """
...4..
..444.
.44444
4444.4
4444.4
44444.
.333..""", on="table")
rows("ricecooker", """
..6666..
.666666.
66666666
5555!555
66666666
.555555.""", on="table")
rows("toaster", """
.ssss.ss.
4444444444
4555555554
4555555533
4444444444
.2......2.""".replace(".ssss.ss.\n", "..sss.ss..\n"), on="table")
rows("jars", """
.oo..oo..oo.
RRRR.oo.GGGG
RrRRSSSSGYGG
RRRRSLSSGGGG
RRRRSSSSGGGG""", on="table")
rows("fruitbowl", """
...RR.EE..
..RRREEEE.
.YYRREEMM.
ffffffffff
.TTTTTTTT.
..TTTTTT..""", on="table")
rows("steamer", """
...oooooo...
..ssssssss..
.oooooooooo.
.ssssssssss.
.oooooooooo.
.ssssssssss.
333333333333
.2222222222.""", on="table", use="cook")

# ---- music, games, machines
new("arcade", 32, 56, foot=(24, 10), use="arcade", light=[[0, -34, 26, 5, 120]])(lambda c: c.rect(-12, -50, 24, 50, blue[2]).rect(-12, -50, 24, 8, orange[2]).rect(-9, -48, 18, 4, orange[4]).rect(-10, -41, 20, 18, ink[0]).rect(-6, -36, 4, 4, G_GREEN).rect(2, -32, 3, 3, G_PINK).rect(-7, -27, 14, 1, G_CYAN).rect(-13, -22, 26, 6, blue[3]).rect(-8, -21, 2, 3, red[3]).rect(0, -20, 2, 2, G_YELLOW).rect(4, -20, 2, 2, G_CYAN).rect(8, -20, 2, 2, G_RED).rect(-6, -11, 3, 4, red[3]).rect(3, -11, 3, 4, red[3]).rect(-12, -2, 24, 2, ink[1]))
new("arcade_pink", 32, 56, foot=(24, 10), use="arcade", light=[[0, -34, 26, 8, 120]])(lambda c: c.rect(-12, -50, 24, 50, pink[1]).rect(-12, -50, 24, 8, purple[3]).rect(-9, -48, 18, 4, pink[4]).rect(-10, -41, 20, 18, ink[0]).rect(-8, -28, 16, 2, G_GREEN).rect(-3, -34, 6, 4, G_ORANGE).rect(5, -38, 2, 2, G_WHITE).rect(-13, -22, 26, 6, pink[2]).rect(-8, -21, 2, 3, gold[4]).rect(0, -20, 2, 2, G_YELLOW).rect(4, -20, 2, 2, G_CYAN).rect(-6, -11, 3, 4, ink[1]).rect(3, -11, 3, 4, ink[1]).rect(-12, -2, 24, 2, ink[1]))


@new("claw", 36, 60, foot=(28, 12), light=[[0, -36, 26, 8, 120]], use="claw")
def _(c):
    c.rect(-14, -54, 28, 54, red[3]).rect(-14, -54, 28, 6, gold[4]).rect(-11, -47, 22, 26, glass[1]).rect(-11, -47, 22, 2, G_PINK).rect(-1, -45, 2, 8, grey[4]).rect(-4, -37, 8, 2, grey[5]).rect(-4, -35, 1, 3, grey[5]).rect(3, -35, 1, 3, grey[5])
    for i, x in enumerate(range(-10, 9, 5)):
        c.rect(x, -26 - i % 2, 5, 5 + i % 2, (crab[3], green[4], pink[3], blue[5])[i])
    c.rect(-14, -21, 28, 3, red[4]).rect(-9, -16, 3, 3, ink[1]).rect(-2, -16, 3, 2, G_GREEN).rect(3, -14, 8, 9, ink[1]).rect(-14, -2, 28, 2, red[2])


@new("piano", 50, 38, foot=(42, 12), use="piano", seat=[0, 6], top=[-20, -36, 40, 5])
def _(c):
    c.rect(-21, -33, 42, 33, wood[2]).rect(-21, -33, 42, 5, wood[3]).rect(-22, -17, 44, 6, wood[3]).rect(-19, -17, 38, 4, grey[7])
    for x in range(-18, 19, 3):
        c.rect(x, -17, 1, 4, grey[4])
    for x in (-17, -14, -8, -5, -2, 4, 7, 13, 16):
        c.rect(x, -17, 2, 2, ink[1])
    c.rect(-7, -27, 14, 7, wood[7]).rect(-5, -25, 10, 1, ink[3]).rect(-5, -23, 8, 1, ink[3]).rect(-21, -2, 5, 2, wood[1]).rect(16, -2, 5, 2, wood[1])


@new("drums", 50, 36, foot=(40, 12), use="drums")
def _(c):
    c.disc(0, -12, 11, red[2], 11).disc(0, -12, 9, wood[7], 9).disc(0, -12, 3, red[3], 3)
    for x in (-16, 10):
        c.rect(x, -20, 12, 8, red[3]).rect(x, -21, 12, 2, wood[7]).rect(x + 1, -12, 1, 12, grey[4]).rect(x + 10, -12, 1, 12, grey[4])
    for x in (-20, 20):
        c.rect(x, -30, 1, 30, grey[4]).rect(x - 6, -31, 13, 2, gold[4])


rows("gramophone", """
.......GGGG.
.....GGGYYG.
....GGYYYYG.
....G.GYYG..
....G..GG...
..kkkkkk....
.kkkRkkkk...
oooooooooooo
otttttttttto
bwwwwGwwwwwb
bbbbbbbbbbbb""", foot=(12, 6), use="music", on="table")
rows("radio", """
.......4..
......4...
.....4....
ooooooooo.
otttt222o.
obtbt2+2o.
otbtb222o.
bbbbbbbbb.""", on="table", use="music")
new("jukebox", 32, 48, foot=(24, 10), use="music", light=[[0, -28, 28, 2, 140]])(lambda c: c.disc(0, -32, 12, red[2], 12).rect(-12, -32, 25, 32, red[2]).disc(0, -32, 9, G_YELLOW, 9).rect(-9, -32, 19, 8, G_ORANGE).disc(0, -30, 5, ink[1], 5).disc(0, -30, 1, red[3]).rect(-10, -21, 21, 3, gold[4]).rect(-8, -16, 17, 12, ink[2]).rect(-6, -14, 13, 1, gold[3]).rect(-6, -11, 13, 1, gold[3]).rect(-6, -8, 13, 1, gold[3]).rect(-12, -2, 25, 2, wood[1]))


@new("tv", 38, 38, 2, 30, foot=(30, 9), use="tv", light=[[0, -20, 28, 5, 120]])
def _(c, i):
    c.rect(-15, -10, 30, 10, wood[3]).rect(-15, -10, 30, 2, wood[4]).rect(-13, -28, 26, 18, ink[2]).rect(-11, -26, 19, 14, blue[4]).rect(-11, -17, 19, 5, green[4]).rect(-7 + i * 3, -21, 5, 4, crab[3]).rect(3, -25, 3, 3, G_YELLOW).rect(10, -25, 2, 2, red[3]).rect(10, -21, 2, 2, grey[5]).line(-4, -29, -9, -35, grey[4]).line(3, -29, 8, -35, grey[4])


@new("tank", 40, 40, 2, 20, foot=(32, 9), use="tank", light=[[0, -24, 26, 5, 110]])
def _(c, i):
    c.rect(-15, -9, 3, 9, ink[2]).rect(12, -9, 3, 9, ink[2]).rect(-16, -34, 32, 25, wood[3]).rect(-15, -32, 30, 21, blue[3]).rect(-15, -32, 30, 2, G_CYAN).rect(-15, -14, 30, 3, sand[3])
    for x, h in ((-12, 9), (-9, 6), (9, 11), (12, 7)):
        c.rect(x + i % 2, -14 - h, 2, h, green[4])
    c.rect(-6 + i, -25, 5, 3, orange[3]).rect(-8 + i, -26, 2, 5, orange[3]).rect(2 - i, -20, 5, 3, gold[4]).rect(7 - i, -21, 2, 5, gold[4]).rect(3, -28 + i, 1, 1, glass[2]).rect(-2, -16, 4, 2, stone[3])


rows("globe", """
...BBB..
..BSSBB.
.BSSBBBB
.BBSSBSB
.BBBSSSB
..BBSBB.
...BBB.4
....444.
....w...
..wwwww.""", on="table")
rows("trainset", """
.......22........
.RRR...22.BBBB...
.RaRRRRRR.BaaB.ww
RRRRRRRRR4BBBB4ww
.kk.kk.k..kk.k..k
44444444444444444""", on="table", use="toy")
rows("rubik", """
RRYYB
RWYYB
MMRRA
MMRRA""", on="table", use="toy")
rows("chess", """
...6......k...
..66.6..k.kk..
..66.6..k.kk..
sksksksksksks.
ksksksksksksk.
.wwwwwwwwwww..
......ww......
......ww......
......ww......
.....wwww.....""", foot=(14, 7), use="chess")


@new("rack", 34, 60, foot=(26, 10), light=[[0, -30, 24, 4, 80]])
def _(c):
    c.rect(-13, -56, 26, 56, ink[2]).rect(-13, -56, 26, 2, ink[4]).rect(11, -54, 2, 54, ink[1])
    for i, y in enumerate(range(-52, -6, 8)):
        c.rect(-11, y, 22, 6, ink[1]).rect(-9, y + 2, 2, 1, (G_GREEN, G_CYAN, G_ORANGE)[i % 3]).rect(-6, y + 2, 2, 1, G_GREEN)
        for x in range(-2, 10, 2):
            c.rect(x, y + 2, 1, 2, grey[3])


rows("scope", """
TTTTTTTTTTTTTT
TkkkkkkkkTT.TT
Tk*kkkkkkTRTYT
Tkk*k**kkTTTTT
Tkkk*kk*kTGTGT
TkkkkkkkkTTTTT
TTTTTTTTTTTTTT
.D..........D.""".replace("TT.TT", "TTTTT"), on="table", light=[[-3, -5, 14, 4, 90]])
rows("printer3d", """
33333333333
3.........3
3...444...3
3....4....3
3...CCC...3
3..CCCCC..3
32222222223
33333333333
2222222*222""", on="table")
new("washer", 30, 34, foot=(24, 10))(lambda c: c.rect(-12, -28, 24, 28, grey[6]).rect(-12, -28, 24, 6, grey[7]).rect(-12, -22, 24, 1, grey[4]).disc(0, -11, 8, grey[4]).disc(0, -11, 6, glass[0]).disc(-1, -10, 4, glass[1], 3).rect(6, -26, 3, 2, red[3]).rect(-9, -26, 8, 2, grey[4]))

# ---- light
new("lamp", 20, 44, foot=(8, 5), use="lamp", light=[[0, -33, 42, 2, 190, 2]])(lambda c: c.rect(-1, -30, 2, 28, wood[3]).rect(-5, -3, 10, 3, wood[2]).rect(-4, -40, 8, 3, wood[7]).rect(-6, -37, 12, 4, gold[5]).rect(-7, -33, 14, 4, G_YELLOW))
rows("lamp_desk", """
...TTT..
..TTTTT.
..TTTTT.
.++++..e
......e.
.....e..
....ee..
...eeee.""", on="table", use="lamp", light=[[-2, -4, 30, 2, 170, 1]])
rows("lamp_lava", """
.444.
.%%%.
%&%%%
%%%&%
%&&%%
%%%%%
.444.
.444.""", on="table", use="lamp", light=[[0, -4, 24, 7, 150]])
rows("lamp_moon", """
.+++...
+++....
++^....
++^...+
+++++++
.+++++.
...w...
..www..""", on="table", use="lamp", light=[[0, -5, 30, 3, 160]])
rows("candles", """
.+....+..
.@.+..@..
.s.@..s..
.s.s..s..
.s.s..s..
wwwwwwwww""", on="table", use="lamp", light=[[0, -6, 26, 1, 170]])


@new("fireplace", 54, 50, 3, 8, foot=(46, 11), use="fire", light=[[0, -10, 60, 1, 220]], top=[-22, -46, 44, 5])
def _(c, i):
    c.rect(-21, -38, 42, 38, brick[3]).rect(-24, -43, 48, 6, wood[4]).rect(-24, -38, 48, 1, wood[2]).rect(-23, -3, 46, 3, stone[3])
    for y in range(-34, -4, 5):
        for x in range(-20 + y % 2 * 5, 20, 10):
            c.rect(x, y, 5, 1, brick[2])
    c.rect(-13, -24, 26, 21, ink[0]).rect(-9, -6, 18, 3, wood[2])
    for x, h in ((-6, 9), (0, 14), (5, 8)):
        h += (x + i * 2) % 3
        c.rect(x - 2, -5 - h, 4, h, G_ORANGE).rect(x - 3, -5 - h * 2 // 3, 6, h * 2 // 3, G_ORANGE).rect(x - 1, -5 - h // 2, 3, h // 2, G_YELLOW)


# ---- plants
def pot(c, r=brick, k=3):
    return c.rect(-5, -8, 10, 8, r[k]).rect(-6, -9, 12, 2, r[k + 1]).rect(2, -7, 3, 7, r[k - 1])


@new("plant_big", 34, 46, foot=(12, 6), sway=1)
def _(c):
    for x, y, r in ((-9, -26, 6), (8, -28, 6), (-4, -36, 6), (5, -38, 5), (0, -22, 6)):
        c.line(0, -8, x, y, green[2]).disc(x, y, r, green[3], r - 1).disc(x - 1, y - 1, r - 2, green[4], r - 3).line(x - 3, y + 1, x + 3, y - 1, green[3])
    pot(c, grey, 6)


new("plant_cactus", 20, 32, foot=(10, 6))(lambda c: pot(c).rect(-3, -24, 6, 16, green[4]).rect(1, -24, 2, 16, green[3]).rect(-8, -20, 3, 6, green[4]).rect(-6, -16, 4, 2, green[4]).rect(5, -22, 3, 6, green[3]).rect(3, -18, 3, 2, green[3]).rect(-1, -26, 3, 2, pink[3]))
new("plant_palm", 34, 44, foot=(12, 6), sway=1)(lambda c: [c.line(0, -10, x, y, green[k], 2) for x, y, k in ((-13, -24, 3), (13, -24, 3), (-9, -36, 4), (9, -36, 4), (0, -40, 5), (-14, -31, 4), (14, -32, 3))] and pot(c, wood, 4))
rows("bonsai", """
...SSSS....
..SLLSSSS..
...SS.SSSS.
....w..w...
.SS.ww.w...
SLSSS.ww...
....wwww...
.BBBBBBBBB.
..BBBBBBB..""", on="table")
rows("terrarium", """
...ooo...
..aaaaa..
.aaaaaaa.
aaaaSaaaa
aaSaSSaaa
aSSSSRSaa
aMMwwwMMa
.uuuuuuu.""", on="table")
rows("vase", """
.R...Y.
RRR.YYY
.R.I.Y.
.SIIIS.
..SIS..
..BBB..
.BB6BB.
.BB6BB.
..BBB..""", on="table")
rows("plant_hang", """
...n...
..n.n..
.n...n.
oooooooo
ooooooo.
SLSSLSS.
SS.SS.L.
.L..S.S.
.S....S.
......L.""".replace("...n...\n..n.n..\n.n...n.\noooooooo\nooooooo.", "...nn...\n..n..n..\n.n....n.\noooooooo\n.oooooo."), on="wall", sway=1)


# ---- rugs
def rug(name, w, h, f, round_=False):
    @new(name, w + 2, h + 2, below=h // 2 + 1, on="rug")
    def _(c):
        for y in range(-h // 2, h // 2):
            for x in range(-w // 2, w // 2):
                u, v = (x + .5) / (w / 2), (y + .5) / (h / 2)
                if not round_ or u * u + v * v <= 1:
                    e = (1 - math.hypot(u, v)) * w / 2 if round_ else min(x + w // 2, w // 2 - 1 - x, y + h // 2, h // 2 - 1 - y)
                    c.set(x, y, f(x + w // 2, y + h // 2, e))


rug("rug_red", 56, 26, lambda x, y, e: wood[7] if x < 2 or x > 53 else red[2] if e < 3 else gold[4] if abs((x % 14) - 7) + abs(y - 13) < 4 else red[3])
rug("rug_blue", 56, 30, lambda x, y, e: blue[2] if e < 3 else blue[5] if e < 4 else blue[5] if (x + y) % 12 < 2 or (x - y) % 12 < 2 else blue[3])
rug("rug_round", 44, 26, lambda x, y, e: wood[7] if int(e) // 4 % 2 else orange[2], True)
rug("rug_green", 44, 26, lambda x, y, e: green[3] if int(e) // 5 % 2 else green[5], True)
rug("rug_star", 48, 30, lambda x, y, e: indigo[3] if e < 2 else gold[4] if hashed(x // 2, y // 2, 4) > .95 else indigo[1])
rug("rug_check", 56, 32, lambda x, y, e: wood[7] if (x // 8 + y // 8) % 2 else ink[2])
rug("rug_heart", 40, 28, lambda x, y, e: pink[4] if e < 3 else pink[2] if ((x - 20) / 9) ** 2 + ((y - 13) / 7 - (abs(x - 20) / 9) ** .6 * .6) ** 2 < 1 else pink[3])
rug("tatami", 64, 40, lambda x, y, e: green[2] if x % 32 < 2 or x % 32 > 29 else green[5] if y % 3 else green[4])
rug("mat", 26, 12, lambda x, y, e: wood[2] if e < 1 else wood[4] if (x + y) % 4 else wood[5])


# ---- on the wall
def win(c, x, y, w, h, r=wood, k=4):
    c.rect(x - 2, y - 2, w + 4, h + 4, r[k]).rect(x, y, w, h, glass[1]).rect(x, y, w, h // 3, glass[2]).rect(x + w // 2 - 1, y, 2, h, r[k]).rect(x, y + h // 2, w, 1, r[k]).rect(x - 3, y + h + 2, w + 6, 2, r[k + 1])


new("window", 44, 36, on="wall", window=1)(lambda c: win(c, -11, -28, 22, 20) or c.rect(-20, -34, 40, 2, gold[3]).rect(-18, -32, 7, 29, red[3]).rect(11, -32, 7, 29, red[3]).rect(-16, -32, 1, 29, red[2]).rect(13, -32, 1, 29, red[2]).rect(-18, -14, 7, 2, gold[4]).rect(11, -14, 7, 2, gold[4]))
new("window_plain", 34, 30, on="wall", window=1)(lambda c: win(c, -11, -25, 22, 19))
new("window_round", 26, 26, on="wall", window=1)(lambda c: c.disc(0, -12, 11, wood[4]).disc(0, -12, 9, glass[1]).rect(-9, -19, 19, 5, 0).disc(0, -12, 9, glass[1]).rect(0, -21, 1, 19, wood[4]).rect(-9, -12, 19, 1, wood[4]))
new("window_shop", 60, 34, on="wall", window=1)(lambda c: win(c, -26, -28, 52, 22, wood, 3))


def frame(name, w, h, f, r=wood, k=4):
    @new(name, w + 2, h + 2, below=1, on="wall")
    def _(c):
        c.rect(-w // 2, -h, w, h, r[k])
        f(c, -w // 2 + 2, -h + 2, w - 4, h - 4)


frame("poster_night", 26, 18, lambda c, x, y, w, h: c.rect(x, y, w, h, blue[2]).rect(x + 14, y + 2, 4, 4, gold[5]).rect(x + 3, y + 9, 14, 5, blue[5]).rect(x + 5, y + 8, 4, 1, blue[5]).rect(x + 4, y + 3, 1, 1, G_WHITE).rect(x + 9, y + 5, 1, 1, G_WHITE).rect(x + 20, y + 8, 1, 1, G_WHITE), grey, 5)
frame("poster_crab", 18, 24, lambda c, x, y, w, h: c.rect(x, y, w, h, wood[7]).rect(x + 3, y + 5, 8, 6, crab[3]).rect(x + 1, y + 7, 2, 2, crab[3]).rect(x + 11, y + 7, 2, 2, crab[3]).rect(x + 4, y + 7, 1, 1, ink[1]).rect(x + 9, y + 7, 1, 1, ink[1]).rect(x + 3, y + 11, 1, 2, crab[3]).rect(x + 10, y + 11, 1, 2, crab[3]).rect(x + 2, y + 15, 10, 2, red[3]), orange, 2)
frame("poster_wave", 28, 20, lambda c, x, y, w, h: c.rect(x, y, w, h, wood[7]).disc(x + 18, y + 5, 3, red[3]).rect(x, y + 9, w, 7, blue[4]).disc(x + 6, y + 9, 5, blue[4], 5).disc(x + 8, y + 10, 3, wood[7], 3).rect(x + 2, y + 4, 6, 1, grey[7]))
frame("poster_code", 20, 26, lambda c, x, y, w, h: c.rect(x, y, w, h, ink[1]) and [c.rect(x + 1 + a, y + 2 + i * 3, b, 1, g) for i, (a, b, g) in enumerate(((0, 8, G_PINK), (2, 10, G_CYAN), (4, 7, G_GREEN), (4, 9, G_YELLOW), (2, 5, G_ORANGE), (0, 3, G_PINK)))], ink, 3)
frame("painting", 24, 20, lambda c, x, y, w, h: c.rect(x, y, w, h, grey[7]), wood, 5)
for _n, _w, _h, _r, _k in (("photo", 31, 22, wood, 6), ("photo_square", 22, 22, wood, 6), ("photo_tall", 19, 24, wood, 6), ("photo_wide", 36, 20, wood, 6), ("picture", 33, 24, gold, 3)):
    frame(_n, _w, _h, lambda c, x, y, w, h: c.rect(x, y, w, h, grey[5]), _r, _k)
frame("painting_wide", 36, 22, lambda c, x, y, w, h: c.rect(x, y, w, h, grey[7]), gold, 3)
frame("map", 38, 26, lambda c, x, y, w, h: c.rect(x, y, w, h, wood[6]).disc(x + 11, y + 11, 8, green[5], 6).disc(x + 24, y + 9, 7, green[5], 5).rect(x + 14, y + 16, 16, 4, water[4]).rect(x + 22, y + 7, 2, 2, red[3]).line(x + 10, y + 11, x + 22, y + 9, red[2]))
frame("board", 38, 26, lambda c, x, y, w, h: c.rect(x, y, w, h, wood[5]).rect(x + 2, y + 2, 9, 8, wood[8]).rect(x + 14, y + 3, 7, 7, pink[4]).rect(x + 24, y + 2, 8, 6, gold[5]).rect(x + 4, y + 13, 10, 7, sea[6]).rect(x + 18, y + 13, 6, 7, wood[8]).rect(x + 26, y + 11, 6, 9, blue[6]), wood, 3)
frame("neon", 40, 20, lambda c, x, y, w, h: c.rect(x, y, w, h, ink[1]).rect(x + 14, y + 4, 8, 6, G_ORANGE).rect(x + 15, y + 5, 6, 4, ink[1]).rect(x + 12, y + 6, 2, 2, G_ORANGE).rect(x + 22, y + 6, 2, 2, G_ORANGE).rect(x + 16, y + 6, 1, 1, G_CYAN).rect(x + 19, y + 6, 1, 1, G_CYAN).rect(x + 2, y + 13, 32, 1, G_PINK).rect(x + 2, y + 2, 8, 1, G_CYAN).rect(x + 26, y + 2, 8, 1, G_CYAN), ink, 2)
rows("clock", """
..wwwwww..
.wppppppw.
wpppkppppw
wpppkppppw
wpppkkkppw
wppppppppw
wppppppppw
.wppppppw.
..wwwwww..""", on="wall", use="clock")
rows("cuckoo", """
.....ww.....
...wwwwww...
.wwwwbbwwww.
wwwwbYYbwwww
.wwwbbbbwww.
.wwppppppww.
.wwppkpppww.
.wwppkkppww.
.wwppppppww.
..wwwwwwww..
...4....4...
...4....4...
...G....4...
........G...""", on="wall", use="clock")
rows("shelf_wall", """
.RR.GG.BB.v..S..
.RR.GG.BB.vv.SS.
.RRRGG.BBBvv.oo.
oooooooooooooooo
.b............b.""", on="wall")
rows("pots", """
4444444444444444
.3...3...3...3..
.3...3...3...3..
.o..OOO..o..RRR.
.o..OOO..o..RRR.
RRR.OOO.222.RRR.
RRR.....222.....""", on="wall")
rows("mirror", """
..GGGGGG..
.GaaaaaaG.
GaaaaaiaaG
GaaaaiaaaG
GaaaiaaaaG
GaaaaaaaaG
GaaaaaaaaG
.GaaaaaaG.
..GGGGGG..""", on="wall", use="mirror")
rows("dartboard", """
..kkkkkk..
.kRRppRRk.
kpprRRrppk
kRpRppRpRk
kRpRR!pRRk
kpprRRrppk
.kRRppRRk.
..kkkkkk..""", on="wall", use="darts")
rows("calendar", """
RRRRRRRR
RrRRRRrR
pppppppp
p4p4p4pp
p4pRp4pp
p4p4p4pp
pppppppp""", on="wall", use="calendar")
rows("flag", """
w.............
wRRRRRppppBBBB
wRRRRRppppBBBB
wRRRRRppppBBBB
wRRRRRppppBBBB
wRRRRRppppBBB.
w.............""", on="wall")
S.add("u_lights", next(c for n, c in ((n, f[0][0]) for s in Sheet.all if s.name == "yard" for n, f, _, _ in s.items) if n == "y_lights"), on="wall", light=[[-10, 0, 20, 2, 80], [10, 0, 20, 2, 80]])

# ---- for the bath
new("bathtub", 46, 30, foot=(38, 14), seat=[0, -9], use="bath")(lambda c: c.rect(-19, -17, 38, 15, grey[6]).rect(-19, -17, 38, 7, grey[7]).rect(-16, -16, 32, 5, water[4]).rect(-15, -17, 8, 3, grey[7]).rect(-9, -18, 6, 3, grey[7]).rect(4, -17, 7, 3, grey[7]).rect(-17, -2, 4, 2, gold[3]).rect(13, -2, 4, 2, gold[3]).rect(15, -24, 2, 7, gold[3]).rect(12, -24, 4, 2, gold[3]))
new("toilet", 20, 30, foot=(14, 9), seat=[0, -9])(lambda c: c.rect(-7, -24, 14, 9, grey[7]).rect(-7, -16, 14, 1, grey[5]).rect(-6, -14, 12, 5, grey[7]).rect(-4, -13, 8, 3, water[4]).rect(-5, -9, 10, 9, grey[6]).rect(4, -22, 2, 2, grey[4]))
rows("duck", """
..YYY..
..YkY..
.EEYY..
Y..YYYY
YYYYYYY
.YYYYY.""", on="table")

# ---- festive
rows("snowglobe", """
..iiii..
.i6iiii.
iiiFii6i
i6FFFiii
iiFFFFii
.i6666i.
.RRRRRR.
RRRRRRRR""", on="table")
new("xmas", 38, 52, 2, 30, foot=(14, 7), light=[[0, -24, 34, 2, 140]])(lambda c, i: __import__("nature").pine_tree(c, ((-6, 15, 17), (-18, 11, 15), (-29, 7, 13)), 2).rect(-6, -6, 12, 6, red[3]).rect(-6, -6, 12, 2, gold[4]) and [c.rect(x, y, 2, 2, glow[(n + i) % 9]) for n, (x, y) in enumerate(((-10, -9), (-3, -11), (5, -9), (11, -10), (-7, -20), (1, -22), (7, -19), (-3, -31), (3, -33)))] and c.rect(-1, -46, 3, 5, G_YELLOW).rect(-2, -45, 5, 2, G_YELLOW))
rows("stocking", """
66666...
66666...
RRRRR...
RRRRR...
RRRRRR..
RRRRRRRR
.RRRRRRR
..RRRRR.""", on="wall")
rows("couplets", """
RRRRR....RRRRR
RYRYR....RYRYR
RRYRR....RRYRR
RYRYR....RYRYR
RRRRR....RRRRR
RRYRR....RYYYR
RYYYR....RRYRR
RRYRR....RYYYR
RRRRR....RRRRR
RYRRR....RRRYR
RRYYR....RYYRR
RRRRR....RRRRR""", on="wall")
rows("fu", """
....R....
...RRR...
..RYYRR..
.RRRYRRR.
RRYYYYYRR
.RRYRYRR.
..RYYYR..
...RRR...
....R....""", on="wall")
rows("wreath", """
..FMMF..
.MFFFMF.
MF*..FFM
FM....MF
MF!..FFM
FFMRRMF.
.FRRRRM.
...R.R..""", on="wall")
rows("rabbitlamp", """
.6..6...
.6I.6I..
.66666..
66k66k6.
6666666+
.66I66++
..666666
R..++++R
.RRRRRR.""", on="table", light=[[0, -4, 26, 3, 160]])
rows("cake", """
...!.!...
...6.6...
..jjjjj..
.6666666.
.sssssss.
jjjjjjjjj
666666666
sssssssss
555555555""", on="table")
new("presents", 34, 26, foot=(26, 9))(lambda c: c.rect(-13, -12, 14, 12, red[3]).rect(-7, -12, 2, 12, gold[4]).rect(-13, -7, 14, 2, gold[4]).rect(2, -9, 11, 9, sea[3]).rect(7, -9, 2, 9, grey[7]).rect(-9, -21, 11, 9, purple[4]).rect(-4, -21, 2, 9, gold[4]).rect(-6, -23, 6, 2, gold[4]).rect(5, -11, 6, 2, grey[7]))
rows("crabdoll", """
.CCCCCCCC.
.CkCCCCkC.
CCCCCCCCCC
CCCCCCCCCC
.CCCCCCCC.
.C.C..C.C.""", on="table", use="hug")
rows("trophy", """
GGGGGGG
G.YYY.G
.GYYYG.
..GGG..
...G...
..GGG..
.wwwww.""", on="table")
rows("robot", """
...!...
...4...
.55555.
.5~5~5.
.55555.
4544454
4555554
.55555.
.4...4.""", on="table", use="toy")
rows("cushion", """
.RRRRRRRR.
RRRRRRRRRR
RrRRRRRRRR
.XXXXXXXX.""", on="table", seat=[0, -3])


# ---- things of the story
def hatch(c):
    c.disc(0, -23, 23, stone[0]).disc(0, -24, 22, stone[2]).disc(-1, -25, 20, stone[3]).disc(0, -24, 18, stone[1])
    for k in range(12):
        x, y = round(20 * math.cos(k * math.pi / 6 + .26)), round(20 * math.sin(k * math.pi / 6 + .26)) - 24
        c.rect(x - 1, y - 1, 2, 2, stone[5] if k % 3 else gold[4])


@new("rounddoor", 52, 52, below=3)
def _(c):
    # a hatch without a handle; the four holes are filled by the game
    hatch(c)
    c.disc(0, -24, 16, sea[1]).disc(0, -24, 15, sea[0])
    for x0, y0, w, h in ((-14, -24, 7, 1), (8, -24, 7, 1), (0, -38, 1, 7), (0, -17, 1, 7), (-10, -34, 1, 5), (10, -34, 1, 5), (-10, -19, 1, 5), (10, -19, 1, 5)):
        c.rect(x0, y0, w, h, sea[2])
    for j, r in enumerate(("..########..", "..#.####.#..", "############", "############", "..########..", "..#.#..#.#..")):
        for k, q in enumerate(r):
            if q == "#":
                c.set(k - 6, j - 27, sea[2])
    for x, y in ((-10, -32), (9, -32), (-10, -17), (9, -17)):
        c.rect(x - 2, y - 2, 5, 5, stone[4]).rect(x - 1, y - 1, 3, 3, ink[0])


@new("roundopen", 52, 52, frames=8, tpf=6, below=3)
def _(c, i):
    # the same, open: rings of light come out of the depth
    hatch(c)
    c.disc(0, -24, 16, green[0])
    for r in range(16, 0, -1):
        k = (r * 2 - i * 2) % 16
        q = G_GREEN if k == 0 else G_CYAN if k == 1 and r < 11 else green[2] if k in (2, 3) else green[1] if k < 8 else green[0]
        c.disc(0, -24, r, q)
    c.disc(0, -24, 2, G_BRIGHT)


new("gauge", 14, 40, foot=(8, 6))(lambda c: c.rect(-4, -4, 8, 4, stone[1]).rect(-5, -2, 10, 2, stone[2]).rect(-3, -32, 6, 28, ink[2]).rect(-2, -31, 4, 26, ink[0]).rect(-4, -34, 8, 2, gold[3]).rect(-1, -36, 2, 2, gold[4]))
