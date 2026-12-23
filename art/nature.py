"""Trees, bushes, flowers, stones and things of the shore (sheet "nature", names n_...), in the grain of Clawd: flat, two to four shades,
no outlines. Anchor: middle of the lower edge. foot: the ground that nobody can walk on, x, y, w, h from the anchor.
Leaves use the ramps leaf, pine, bloom and grass, which change with the seasons; a tree that loses its leaves has a sister ..._bare."""
from px import *
from pix import grid

S = Sheet("nature")


def new(name, w, h, frames=1, tpf=8, below=2, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h, 0, (w // 2, h - below))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("n_" + name, fs, tpf=tpf, **meta)
        return f
    return do


def puff(c, cx, cy, r, ramp, k, ry=None):
    """A clump of leaves: lit from the upper left, three flat shades, a border of leaves."""
    ry = ry or r
    for y in range(-ry - 1, ry + 2):
        for x in range(-r - 1, r + 2):
            a = math.atan2(y / ry, x / r)
            j = (.0, .1, .16, .06)[int((a + math.pi) * r * .8) % 4]
            d = math.hypot(x / r, y / ry)
            if d <= 1.04 - j:
                v = x / r * .55 + y / ry
                c.set(cx + x, cy + y, ramp[k + 1 if v < -.42 and d < .93 else k if v < .38 else k - 1])
    return c


def crown(c, puffs, ramp, k=4, marks=0):
    """Clumps from the back to the front; the lower ones are darker."""
    y0, y1 = min(p[1] - p[2] for p in puffs), max(p[1] + p[2] for p in puffs)
    for p in sorted(puffs, key=lambda p: p[1]):
        x, y, r = p[:3]
        puff(c, x, y, r, ramp, k - (1 if y - y0 > (y1 - y0) * .66 else 0), p[3] if len(p) > 3 else None)
    rnd = random.Random(marks)
    for _ in range(marks and 14):
        x, y = rnd.randrange(-c.ox + 4, c.w - c.ox - 6), rnd.randrange(y0, y1)
        v = c.get(x, y)
        if v and v == c.get(x + 2, y) and v == c.get(x, y + 1):
            c.rect(x, y, 2, 1, DOWN[v]).set(x + 2, y + 1, DOWN[v])
    return c


def trunk(c, h, w=6, ramp=wood, k=3, x=0):
    """Three flat strips, a foot that spreads, a few marks of bark."""
    a = x - w // 2
    c.rect(a, -h, w, h, ramp[k]).rect(a, -h, max(1, w // 4), h, ramp[k + 1]).rect(a + w - max(1, w // 3), -h, max(1, w // 3), h, ramp[k - 1])
    for i, y in enumerate(range(-h + 3, -3, 5)):
        c.rect(a + 1 + i * 2 % max(1, w - 2), y, 1, 2, ramp[k - 1])
    if w > 4:
        c.rect(a - 1, -2, w + 2, 2, ramp[k]).rect(a - 2, -1, w + 4, 1, ramp[k - 1]).set(a - 1, -2, ramp[k + 1])
    return c


TREE = dict(foot=[-5, -4, 10, 5], sway=1)


@new("oak", 52, 58, **TREE)
def _(c):
    trunk(c, 24, 8)
    crown(c, [(-13, -26, 9), (13, -27, 9), (0, -24, 9), (-7, -36, 10), (9, -37, 10), (0, -46, 8), (-17, -35, 7), (18, -36, 6)], leaf, 4, 1)


@new("oak_bare", 52, 58, **TREE)
def _(c):
    trunk(c, 30, 8)
    for a in ([(0, -26), (-9, -34), (-16, -38)], [(0, -28), (9, -36), (17, -40)], [(0, -28), (-2, -40), (-5, -50)], [(1, -34), (6, -44), (9, -50)], [(-9, -34), (-11, -42)], [(9, -36), (13, -46)]):
        for p, q in zip(a, a[1:]):
            c.line(*p, *q, wood[2], 2)
            c.line(p[0], p[1] - 1, q[0], q[1] - 1, grey[6])


@new("oak2", 68, 70, foot=[-7, -5, 14, 6], sway=1)
def _(c):
    trunk(c, 28, 10)
    crown(c, [(-18, -30, 10), (18, -31, 10), (0, -28, 11), (-10, -42, 12), (12, -43, 12), (0, -56, 10), (-23, -42, 8), (24, -43, 8), (-14, -53, 8), (15, -54, 7)], leaf, 4, 2)


@new("oak2_bare", 68, 70, foot=[-7, -5, 14, 6], sway=1)
def _(c):
    trunk(c, 34, 10)
    for a in ([(0, -30), (-12, -40), (-24, -44)], [(1, -32), (12, -42), (24, -48)], [(0, -32), (-3, -48), (-8, -60)], [(1, -40), (8, -52), (10, -62)], [(-12, -40), (-15, -52)], [(12, -42), (18, -56)]):
        for p, q in zip(a, a[1:]):
            c.line(*p, *q, wood[2], 2)
            c.line(p[0], p[1] - 1, q[0], q[1] - 1, grey[6])


def birch(c, bare=False):
    c.rect(-2, -44, 5, 44, grey[6]).rect(1, -44, 2, 44, grey[5]).rect(-3, -1, 7, 1, grey[4])
    for y, x, w in ((-5, -2, 2), (-10, 0, 3), (-16, -2, 3), (-21, 1, 2), (-27, -2, 2), (-33, 0, 2)):
        c.rect(x, y, w, 1, ink[2])
    if bare:
        for a in ([(0, -30), (-8, -38)], [(1, -32), (9, -41)], [(0, -40), (-4, -50)], [(1, -40), (4, -52)]):
            c.line(*a[0], *a[1], grey[4])
    else:
        crown(c, [(-7, -30, 6), (8, -32, 6), (-4, -39, 7), (6, -42, 7), (0, -49, 6), (1, -34, 6)], leaf, 5)


new("birch", 34, 60, **TREE)(birch)
new("birch_bare", 34, 60, **TREE)(lambda c: birch(c, True))


@new("maple", 54, 56, **TREE)
def _(c):
    trunk(c, 22, 7, wood, 2)
    crown(c, [(-15, -26, 9, 7), (15, -27, 9, 7), (0, -26, 10, 7), (-8, -36, 10, 8), (9, -37, 10, 8), (0, -45, 9, 7), (-20, -33, 6, 5), (20, -34, 6, 5)], leaf, 3, 5)


@new("cherry", 60, 54, **TREE)
def _(c):
    trunk(c, 20, 7, wood, 2)
    c.line(-1, -18, -14, -28, wood[2], 3).line(1, -18, 14, -28, wood[2], 3)
    crown(c, [(-18, -28, 8, 7), (18, -29, 8, 7), (0, -28, 9, 7), (-9, -36, 10, 8), (10, -37, 10, 8), (0, -43, 9, 7), (-23, -34, 5), (24, -35, 5)], bloom, 2, 7)


@new("willow", 60, 60, foot=[-6, -4, 12, 5], sway=2)
def _(c):
    trunk(c, 30, 8, wood, 2)
    crown(c, [(-11, -40, 11, 9), (11, -41, 11, 9), (0, -47, 11, 8)], leaf, 4)
    for i, x in enumerate(range(-26, 27, 3)):
        h = 14 + int(hashed(i, 6) * 14) - abs(x) // 5
        y0 = -38 - int((1 - (x / 28) ** 2) * 6)
        c.rect(x, y0, 2, h, leaf[4 - i % 2]).rect(x, y0 + h - 4, 2, 4, leaf[5 - i % 2])


def fruit_tree(name, cols, k=4):
    def tree(c, fruit=False):
        trunk(c, 18, 6)
        crown(c, [(-11, -22, 8), (11, -23, 8), (0, -20, 8), (-7, -31, 8), (8, -32, 8), (0, -38, 7)], leaf, k, 3)
        for x, y in ((-15, -23), (-8, -18), (1, -24), (9, -20), (15, -27), (-9, -32), (3, -34), (12, -35)) if fruit else ():
            c.rect(x, y, 3, 3, cols[0]).rect(x + 1, y + 2, 2, 1, cols[1]).set(x + 1, y - 1, wood[1])
    new(name, 46, 48, **TREE)(lambda c: tree(c, True))
    new(name + "_plain", 46, 48, **TREE)(tree)


fruit_tree("apple", (red[3], red[2]))
fruit_tree("orange", (orange[3], orange[2]))
fruit_tree("peach", (pink[4], pink[3]), 5)


def pine_tree(c, floors, k=2):
    """Storeys of a fir, each with a ragged hem in the darkest shade."""
    trunk(c, 8, 5, wood, 2)
    for i, (y, w, h) in enumerate(floors):
        for r in range(h):
            half = 1 + r * w // h + (1 if r % 4 == 3 else 0)
            for x in range(-half, half):
                e = 1 if hashed(x // 2, i, 5) > .5 else 0
                if r == h - 1 and e:
                    continue
                s = k + 1 if x < -half // 3 and r % 4 != 3 else k - 1 if r > h - 4 or x > half // 2 else k
                c.set(x, y - h + r, pine[s])
    return c


new("pine", 40, 64, **TREE)(lambda c: pine_tree(c, ((-6, 17, 20), (-19, 14, 18), (-31, 11, 17), (-43, 7, 15))))
new("pine2", 30, 46, **TREE)(lambda c: pine_tree(c, ((-5, 12, 15), (-15, 10, 14), (-25, 7, 13)), 3))


def palm(c, h, lean, r):
    for y in range(h):
        x = round(lean * (y / h) ** 1.7)
        c.rect(x - 2, -y, 5 if y < 6 else 4, 1, wood[4] if y % 5 < 4 else wood[2]).set(x + 2 - (y >= 6), -y, wood[3 if y % 5 < 4 else 2])
    x0, y0 = lean, -h
    for dx, dy, k in ((-r, 7, 2), (r, 8, 2), (-r - 1, -3, 3), (r + 1, -3, 3), (-r * 2 // 3, -11, 4), (r * 2 // 3, -11, 4), (0, -13, 3)):
        last = None
        for n in range(13):
            t = n / 12
            x, y = round(x0 + dx * t), round(y0 + dy * t + 9 * t * t - 5 * t * (1 - t))
            if last:
                c.line(*last, x, y, green[k], 2)
            if n % 2 and 1 < n < 12:
                c.rect(x, y + 1, 2, 3 if n < 9 else 2, green[k - 1])
            last = (x, y)
    c.rect(x0 - 3, y0 + 1, 3, 3, wood[2]).rect(x0 + 2, y0 + 1, 3, 3, wood[3])


new("palm", 54, 66, foot=[-4, -3, 8, 4], sway=2)(lambda c: palm(c, 42, 7, 21))
new("palm2", 46, 48, foot=[-4, -3, 8, 4], sway=2)(lambda c: palm(c, 25, -6, 17))


@new("dead", 40, 42, **TREE)
def _(c):
    trunk(c, 24, 6, stone, 2)
    c.line(0, -20, -9, -28, stone[2], 2).line(-9, -28, -14, -28, stone[2], 2).line(1, -22, 7, -32, stone[2], 2).line(7, -32, 13, -36, stone[1], 2).line(-9, -28, -11, -36, stone[1], 2).rect(-1, -12, 3, 3, ink[1])


@new("sprout", 10, 10, sway=1)
def _(c):
    c.rect(0, -5, 1, 5, green[3]).rect(-3, -6, 3, 2, leaf[5]).rect(1, -7, 3, 2, leaf[4])


@new("sapling", 24, 28, foot=[-2, -2, 4, 3], sway=1)
def _(c):
    c.rect(-1, -13, 3, 13, wood[3]).rect(1, -13, 1, 13, wood[2])
    crown(c, [(-4, -14, 5), (5, -15, 5), (0, -20, 5)], leaf, 5)


# ---- bushes, flowers, grass
def bush(c, r=8, k=4, ramp=leaf, dots=()):
    crown(c, [(-r + 2, -5, r - 3, 5), (r - 2, -5, r - 3, 5), (0, -7, r - 1, 6)], ramp, k)
    for x, y, a, b in dots:
        c.rect(x, y, 2, 2, a).set(x + 1, y + 1, b)


BUSH = dict(foot=[-7, -4, 14, 4], sway=1)
DOTS = [(-7, -7), (-2, -11), (3, -6), (7, -9), (-4, -4), (1, -9)]
new("bush", 26, 18, **BUSH)(lambda c: bush(c))
new("bush2", 34, 20, foot=[-11, -4, 22, 4], sway=1)(lambda c: crown(c, [(-10, -6, 6, 5), (10, -6, 6, 5), (0, -8, 9, 7)], leaf, 4))
new("berrybush", 26, 18, **BUSH)(lambda c: bush(c, 8, 3, leaf, [(x, y, red[3], red[2]) for x, y in DOTS]))
new("bluebush", 26, 18, **BUSH)(lambda c: bush(c, 8, 3, leaf, [(x, y, blue[4], blue[2]) for x, y in DOTS]))
new("rosebush", 26, 18, **BUSH)(lambda c: bush(c, 8, 3, leaf, [(x, y, pink[3], pink[2]) for x, y in DOTS]))
new("hydrangea", 26, 18, **BUSH)(lambda c: bush(c, 8, 3, leaf) or [c.rect(x - 1, y - 1, 4, 3, a).rect(x, y - 1, 2, 1, b) for x, y, a, b in ((-7, -6, purple[5], purple[6]), (0, -10, blue[5], blue[6]), (5, -6, purple[4], purple[5]))])
new("hedge", 18, 16, foot=[-8, -8, 16, 8])(lambda c: c.rect(-8, -13, 16, 13, leaf[3]).rect(-8, -13, 16, 5, leaf[4]).rect(-8, -3, 16, 3, leaf[2]) and [c.rect(x, y, 3, 1, leaf[k]) for x, y, k in ((-7, -12, 5), (-1, -11, 5), (4, -12, 5), (-5, -6, 2), (2, -7, 2), (-1, -4, 4))])


def rows(name, *text, **kw):
    S.add("n_" + name, [grid(t.strip("\n").split("\n"), name) for t in text], **kw)


for _n, _a, _b in (("red", red[3], red[2]), ("yellow", gold[4], gold[3]), ("white", grey[7], grey[5]), ("pink", pink[3], pink[2]), ("blue", blue[5], blue[3]), ("violet", purple[5], purple[4]), ("orange", orange[3], orange[2])):
    c = grid("""
..R.......
.RYR...R..
..R...RYR.
..S.R..R..
.SSRYR.S..
..S.R.SS..
..SSS.S...""".strip("\n").split("\n")).recolor({red[3]: _a, gold[4]: gold[4] if _n != "yellow" else orange[2]})
    S.add("n_flowers_" + _n, [c], sway=1)
    c = grid("""
.RRR.
RRYRR
RYYYR
RRYRR
.RRR.
..S..
.SS..
..SS.
..S..""".strip("\n").split("\n")).recolor({red[3]: _a, gold[4]: gold[4] if _n != "yellow" else wood[3]})
    S.add("n_flower_" + _n, [c], sway=1)
rows("tulips", """
R.R...G.G
RRR...GGG
.R..I..G.
.S.III.S.
.S..I..S.
SS..S.SS.
.SSSS.S..""", sway=1)
rows("sunflower", """
..YYYYY..
.YYwwwYY.
.YwwwwwY.
.YwwwwwY.
.YYwwwYY.
..YYYYY..
....S....
.SS.S....
..SSS.SS.
....SSS..
....S....
....S....""", sway=1)
rows("lavender", """
.v..v..v.
.g.vg.vg.
vg.gg..g.
.gv.gv.gv
.S..S..S.
.S.SS.SS.
..SSS.S..""", sway=1)
rows("grass1", """
.L...L..
.S.L.S.L
SS.S.SS.
.SSSSS..""", sway=1)
rows("grass2", """
L..L....
.S.S..L.
.SSS.S..""", sway=1)
rows("grass3", """
...L.....
.L.S..L..
.S.S.LS.L
SS.SSS.SS
.SSSSSSS.""", sway=1)
rows("reeds", """
...bb.....bb..
...bb..bb.bb..
...bb..bb.bb..
.L.bb..bb.bb.L
.L..S..bb..S.L
..L.S..S...SL.
..L.S.LS.L.SS.
..SLS.SS.L.S..
...SS.SS.SSS..
...SSSSSSSS...""", sway=1)
rows("fern", """
..L......L..
.LSL....LSL.
LS.SL..LS.SL
S...SLLS...S
..LL.SS.LL..
.LS.SSSS.SL.
.S...SS...S.""", sway=1)
rows("clover", """
.S...S.
SSS.SSS
.S.S.S.
..SSS..""")
rows("lily", """
...SSSSS....
.SSLLLLSSS..
SSLLLSSSSSSS
SLLLSS..SSSS
.SSSS....SS.""")
rows("lotus", """
......jj......
...jj.JJ.jj...
...jJJJJJJj...
..jjJJYYJJjj..
.SSjjJJJJjjSS.
SSLLjjjjjjSSSS
SLLLLSSSSSSSSS
.SSSSSSSSSSSS.""")
rows("mushroom", """
..RRRR..
.RpRRRR.
RRRRRpRR
RpRRRRRR
..cccc..
..csss..
..csss..""")
rows("mushroom2", """
...oo....
..oooo...
.oooooo..
...cc.oo.
...ccoooo
..Scc.cc.
...cc.cc.""")
rows("mushroom3", """
..vvvv..
.vvJvvv.
vvvvvvJv
.gggggg.
...cc...
...cs...
...cs...""", light=[[0, -4, 14, 0, 120]])
rows("clover4", """
.SS.SS.
.SSSSS.
..SLS..
.SSSSS.
.SS.SS.
...S...""")
rows("leafpile", """
......UU......
...EEUUOEE....
..UUEEOOUUEE..
.EEOOUUEEOOUU.
UUOOEEUUOOEEUU""")
rows("snowpile", """
.....666......
..66666666.6..
.6666666666666
66666666666655
55666655556555""")


# ---- stone and wood
def rock(c, pts, k=4, moss=False, ramp=stone):
    """A block with a light top, a middle front and a dark right side; pts: outline from the left foot over the top."""
    c.poly(pts, ramp[k - 1])
    y0, y1 = min(p[1] for p in pts), 0
    for y in range(y0, y1 + 1):
        xs = [x for x in range(-c.ox, c.w - c.ox) if c.get(x, y)]
        if not xs:
            continue
        a, b = xs[0], xs[-1]
        for x in xs:
            up = not c.get(x, y - (3 if y1 - y0 > 12 else 2))
            if up:
                c.set(x, y, green[4] if moss and hashed(x // 3, 2) > .35 else ramp[k])
            elif x > a + (b - a) * 2 // 3:
                c.set(x, y, ramp[k - 2])
    return c


new("pebble", 12, 8)(lambda c: rock(c, [(-4, 0), (-3, -3), (1, -4), (4, -2), (4, 0)]))
new("rock1", 20, 14, foot=[-7, -4, 14, 5])(lambda c: rock(c, [(-7, 0), (-7, -5), (-3, -9), (3, -9), (7, -5), (7, 0)]))
new("rock2", 28, 22, foot=[-10, -6, 20, 7])(lambda c: rock(c, [(-11, 0), (-11, -8), (-7, -14), (-1, -16), (5, -13), (11, -7), (11, 0)]).rect(-6, -7, 1, 4, stone[2]).rect(-5, -3, 1, 2, stone[2]))
new("rock3", 28, 22, foot=[-10, -6, 20, 7])(lambda c: rock(c, [(-11, 0), (-11, -8), (-7, -14), (-1, -16), (5, -13), (11, -7), (11, 0)], 4, True).rect(-6, -7, 1, 4, stone[2]))
new("boulder", 46, 38, foot=[-18, -9, 36, 10])(lambda c: rock(c, [(-19, 0), (-20, -12), (-14, -24), (-4, -31), (8, -29), (17, -18), (20, -8), (19, 0)], 4, True).rect(-10, -16, 1, 7, stone[2]).rect(-9, -10, 1, 5, stone[2]).rect(3, -20, 1, 8, stone[2]).rect(4, -13, 1, 5, stone[1]))
new("spire", 24, 44, foot=[-9, -5, 18, 6])(lambda c: rock(c, [(-9, 0), (-9, -14), (-6, -26), (-2, -38), (3, -36), (6, -22), (9, -10), (9, 0)]).rect(-3, -24, 1, 9, stone[2]))
new("ore_copper", 20, 14, foot=[-7, -4, 14, 5])(lambda c: rock(c, [(-7, 0), (-7, -5), (-3, -9), (3, -9), (7, -5), (7, 0)]).rect(-4, -5, 3, 2, orange[2]).rect(1, -7, 2, 2, orange[3]).rect(2, -3, 3, 2, orange[2]))
new("ore_quartz", 20, 16, foot=[-7, -4, 14, 5])(lambda c: rock(c, [(-7, 0), (-7, -4), (-3, -7), (3, -7), (7, -4), (7, 0)]).rect(-4, -12, 3, 9, sea[6]).rect(-2, -11, 1, 8, sea[5]).rect(1, -9, 3, 6, sea[6]).rect(3, -8, 1, 5, sea[5]))


@new("crystal", 24, 30, foot=[-7, -4, 14, 5], light=[[0, -10, 26, 7, 150]])
def _(c):
    for x, w, h, k in ((-7, 4, 11, 4), (4, 4, 14, 3), (-3, 6, 23, 5)):
        c.rect(x, -h, w, h, purple[k]).rect(x + w - 2, -h + 1, 2, h - 1, purple[k - 1]).set(x, -h, 0).set(x + w - 1, -h, 0).rect(x, -h + 1, 1, h - 2, purple[6])


@new("stump", 22, 16, foot=[-7, -5, 14, 6])
def _(c):
    c.rect(-7, -10, 14, 10, wood[3]).rect(3, -10, 4, 10, wood[2]).rect(-9, -1, 18, 1, wood[2]).rect(-8, -3, 2, 2, wood[3])
    c.disc(0, -10, 7, wood[5], 2.6).ring(0, -10, 4, wood[4], 1, 1.4).rect(-7, -7, 2, 3, wood[4])


@new("log", 40, 16, foot=[-16, -5, 32, 6], seat=[0, -9])
def _(c):
    c.rect(-15, -9, 29, 9, wood[3]).rect(-15, -9, 29, 2, wood[4]).rect(-15, -2, 29, 2, wood[2]).disc(14, -5, 3, wood[5], 4).ring(14, -5, 1.6, wood[4], 1, 2.4)
    c.rect(-10, -6, 6, 1, wood[2]).rect(0, -4, 5, 1, wood[2]).rect(-13, -10, 7, 2, green[4]).rect(-2, -10, 4, 1, green[4])


@new("driftwood", 40, 16, foot=[-15, -4, 30, 5], seat=[-3, -7])
def _(c):
    c.rect(-16, -6, 30, 6, wood[5]).rect(-16, -2, 30, 2, wood[4]).rect(-17, -5, 1, 4, wood[4]).line(6, -6, 12, -13, wood[5], 2).rect(-10, -4, 8, 1, wood[4]).rect(2, -5, 6, 1, wood[6]).disc(14, -3, 2, wood[6], 2.4)


@new("haybale", 24, 18, foot=[-9, -6, 18, 7])
def _(c):
    c.rect(-10, -13, 20, 13, gold[3]).rect(-10, -13, 20, 4, gold[4]).rect(-10, -2, 20, 2, gold[2]).rect(-5, -13, 1, 13, wood[3]).rect(4, -13, 1, 13, wood[3])
    for x, y in ((-8, -7), (-2, -5), (1, -8), (6, -6), (-9, -4), (7, -10)):
        c.rect(x, y, 2, 1, gold[2])


rows("shell1", """
..jjj..
.jJjJj.
jJjJjJj
.jJjJj.
..jjj..""")
rows("shell2", """
...c..
..ccs.
.ccsc.
ccscs.
.sccs.
..sc..""")
rows("starfish", """
...E...
...E...
EEEyEEE
.EyEyE.
..EyE..
.EE.EE.
.E...E.""")
rows("seaweed", """
.F...F.
.M..FM.
..M.M..
.FM.MF.
..MFM..
...M...""", sway=1)
rows("coral", """
.R..R..R.
.R.RR..R.
.RRR.RRR.
...RRR...
...RR....
...RR....""")
rows("bottle", """
......bb
.....ff.
..iifT..
.icciT..
iccifT..
iiifT...
.TTT....""")
S_ROCKS = [new("searock", 30, 18, foot=[-12, -5, 24, 6])(lambda c: rock(c, [(-12, 0), (-12, -5), (-6, -11), (2, -12), (9, -7), (12, 0)], 3).rect(-12, 0, 24, 1, water[4]))]


@new("tidepool", 40, 18, below=9)
def _(c):
    c.disc(0, 0, 18, sand[1], 7.4).disc(0, 0, 16, water[2], 6).disc(-2, -1, 12, water[3], 4).rect(-9, -2, 5, 1, water[5]).rect(3, 1, 4, 1, water[5]).rect(7, -2, 3, 3, orange[3]).rect(-4, 2, 2, 2, pink[3])


# ---- drifting things in the air: frames
rows("petal", """
.JJ
JJ.""", """
J.
JJ""", """
JJJ""", t=1)
rows("leaf", """
.EE
EU.""", """
E.
UE""", """
UEE""")
rows("butterfly", """
b.b.b
.bbb.
bbkbb
b.k.b""", """
.b.b.
..b..
.bkb.
..k..""", tpf=7)
rows("bird", """
.....
bb.bb
..b..""", """
b...b
.b.b.
..b..""", """
.....
.bbb.
b...b""", tpf=6)
rows("firefly", """
=""", light=[[0, 0, 9, 2, 120]])
