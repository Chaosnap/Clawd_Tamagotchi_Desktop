"""Trees, bushes, flowers, stones and things of the shore (sheet "nature", names n_...). Anchor: middle of the lower edge.
foot: the ground that nobody can walk on, x, y, w, h from the anchor. Leaves use the ramps leaf, pine, bloom and grass, which change
with the seasons; a tree that loses its leaves has a sister picture ..._bare."""
from px import *

S = Sheet("nature")


def add(name, w, h, draw, frames=1, tpf=8, **meta):
    fs = []
    for i in range(frames):
        c = Canvas(w, h, 0, (w // 2, h - 4))
        draw(c, i) if frames > 1 else draw(c)
        fs.append(c)
    S.add("n_" + name, fs, tpf=tpf, **meta)


def new(name, w, h, **kw):
    return lambda f: add(name, w, h, f, **kw)


def trunk(c, h, w=9, ramp=wood, k=2, lean=0, roots=True):
    """A trunk from the ground up to h, lit from the left."""
    for y in range(h):
        t = y / h
        ww = w * (1.25 - .45 * t) + (4 * (1 - t * 6) if roots and t < .17 else 0)
        x = lean * t * t
        a, b = round(x - ww / 2), round(x + ww / 2)
        for i in range(a, b):
            u = (i - a) / max(1, b - a - 1)
            s = k + (1 if u < .3 else 0 if u < .62 else -1 if u < .85 else -2)
            if hashed(i * 3, y // 5, 9) > .8:
                s -= 1
            c.set(i, -y, ramp[s])
    if roots:
        c.rect(-w // 2 - 3, 0, 4, 1, ramp[k - 1]).rect(w // 2, 0, 3, 1, ramp[k - 2])
    return c


def bough(c, pts, ramp=wood, k=2, t=3):
    c.curve(pts, ramp[k - 1], t).curve([(x - 1, y) for x, y in pts], ramp[k + 1])
    return c


FOOT = dict(foot=[-7, -5, 14, 7], sway=1)


@new("oak1", 100, 112, **FOOT)
def _(c):
    trunk(c, 44, 11)
    bough(c, [(0, -34), (-12, -44), (-20, -52)])
    bough(c, [(1, -36), (12, -46), (18, -54)])
    c.foliage([(-24, -52, 19), (22, -50, 20), (-12, -72, 22), (13, -74, 21), (0, -56, 24), (-30, -64, 13), (32, -64, 13), (1, -88, 15)], leaf, 1)


@new("oak2", 124, 132, foot=[-9, -6, 18, 8], sway=1)
def _(c):
    trunk(c, 52, 15)
    bough(c, [(0, -36), (-18, -50), (-30, -58)], t=4)
    bough(c, [(2, -40), (18, -52), (28, -62)], t=4)
    c.foliage([(-34, -58, 20, 18), (32, -58, 22, 19), (-18, -82, 26), (18, -84, 25), (0, -62, 28, 24), (-42, -74, 14), (43, -72, 14), (0, -102, 20), (-26, -98, 13), (26, -100, 13)], leaf, 2)


@new("birch", 72, 112, **FOOT)
def _(c):
    trunk(c, 80, 7, grey, 6, 3)
    for y, x, w in ((-8, -3, 4), (-17, 0, 3), (-25, -2, 3), (-34, 0, 4), (-43, -2, 3), (-52, 1, 3)):
        c.rect(x, y, w, 2, ink[2]).set(x - 1, y, ink[3])
    c.foliage([(-13, -56, 14, 12), (15, -62, 15, 13), (-8, -76, 17, 14), (10, -82, 15, 14), (1, -94, 12), (2, -64, 14, 12)], leaf, 3, 2, 6)


@new("maple", 104, 112, **FOOT)
def _(c):
    trunk(c, 42, 10)
    bough(c, [(0, -30), (-16, -46), (-26, -50)])
    bough(c, [(1, -32), (14, -44), (24, -52)])
    c.foliage([(-30, -50, 17, 14), (30, -52, 17, 14), (-16, -66, 20, 17), (17, -68, 20, 17), (0, -58, 20, 18), (-2, -84, 19, 16), (-34, -64, 11, 9), (35, -66, 11, 9)], leaf, 4, 1, 6, .5, 4)


@new("cherry", 112, 104, **FOOT)
def _(c):
    trunk(c, 38, 10, wood, 1, -3)
    bough(c, [(-2, -26), (-18, -40), (-32, -46)], wood, 1)
    bough(c, [(-1, -28), (16, -42), (30, -44)], wood, 1)
    c.foliage([(-34, -48, 16, 13), (33, -46, 17, 14), (-18, -62, 20, 16), (17, -64, 21, 17), (0, -54, 19, 16), (0, -78, 18, 14), (-40, -58, 10, 9), (42, -58, 10, 9)], bloom, 5, 0, 4, .55)


@new("willow", 112, 116, foot=[-8, -5, 16, 7], sway=2)
def _(c):
    trunk(c, 56, 13, wood, 2, 4)
    c.foliage([(-18, -76, 24, 18), (18, -78, 25, 19), (0, -90, 24, 17), (-34, -66, 14, 12), (36, -68, 14, 12)], leaf, 6, 1, 6)
    for i, x in enumerate(range(-46, 48, 5)):
        h = 26 + int(hashed(i, 6) * 22) - abs(x) // 6
        y0 = -64 - int((1 - (x / 48) ** 2) * 14)
        for y in range(h):
            s = 5 - y * 3 // h + (hashed(i, y // 3) > .6) - (hashed(i, y // 3, 4) > .7)
            c.rect(x + round(math.sin(y / 9 + i) * 1.5), y0 + y, 2, 1, leaf[s])


def fruit_tree(name, ramp, k, seed):
    def bare(c):
        trunk(c, 34, 9)
        bough(c, [(0, -26), (-12, -38), (-20, -42)])
        bough(c, [(1, -28), (12, -40), (18, -44)])
        c.foliage([(-20, -44, 17, 15), (20, -44, 17, 15), (-9, -60, 18, 16), (11, -61, 18, 16), (0, -48, 20, 17)], leaf, seed)

    def full(c):
        bare(c)
        for x, y in ((-26, -42), (-14, -36), (-3, -44), (9, -37), (22, -41), (-18, -56), (2, -60), (16, -56), (-6, -70), (28, -50)):
            c.ball(x, y, 3.4, 3.4, ramp, k - 2, k + 1).set(x, y - 4, wood[2])
    add(name, 88, 88, full, **FOOT)
    add(name + "_plain", 88, 88, bare, **FOOT)


fruit_tree("apple", red, 4, 11)
fruit_tree("orange", orange, 3, 12)
fruit_tree("peach", pink, 3, 13)


@new("pine1", 76, 124, **FOOT)
def _(c):
    trunk(c, 20, 9, wood, 2)
    for i, (y, w) in enumerate(((-14, 33), (-32, 29), (-50, 24), (-67, 18), (-83, 12))):
        h = 30 - i * 2
        for x in range(-w, w + 1):
            edge = abs(x) / w
            top = y - h + int(edge * h)
            drop = 4 + int(hashed(x // 4, i, 1) * 5) - int(edge * 3)
            for yy in range(top, y + drop):
                t = (yy - top) / max(1, y + drop - top)
                s = 3.4 - t * 2.1 - (x / w) * .9 + (hashed(x // 2, yy // 3, i) - .5) * 1.3
                c.set(x, yy, pine[int(clamp(s, 0, 4))])
    c.rect(0, -112, 1, 6, pine[3])


@new("pine2", 56, 88, **FOOT)
def _(c):
    trunk(c, 14, 7, wood, 2)
    for i, (y, w) in enumerate(((-10, 23), (-24, 20), (-38, 15), (-51, 10))):
        h = 24 - i * 2
        for x in range(-w, w + 1):
            edge = abs(x) / w
            top = y - h + int(edge * h)
            drop = 3 + int(hashed(x // 4, i, 2) * 4) - int(edge * 2)
            for yy in range(top, y + drop):
                t = (yy - top) / max(1, y + drop - top)
                s = 3.5 - t * 2 - (x / w) * .9 + (hashed(x // 2, yy // 3, i + 9) - .5) * 1.3
                c.set(x, yy, pine[int(clamp(s, 0, 4))])


def bare(name, w, h, seed, tall, thick):
    def draw(c):
        rnd = random.Random(seed)
        trunk(c, tall, thick, wood, 2)

        def grow(x, y, a, n, t):
            x1, y1 = x + math.cos(a) * n, y + math.sin(a) * n
            c.line(x, y, x1, y1, wood[1], t)
            c.line(x - 1, y, x1 - 1, y1, wood[3])
            if n > 7:
                for d in (-1, 1):
                    grow(x1, y1, a + d * (.32 + rnd.random() * .4), n * (.62 + rnd.random() * .16), max(1, t - 1))
        grow(0, -tall + 4, -math.pi / 2 - .5, tall * .5, 4)
        grow(0, -tall + 2, -math.pi / 2 + .45, tall * .52, 4)
        grow(0, -tall, -math.pi / 2, tall * .42, 3)
    add(name, w, h, draw, **FOOT)


bare("bare1", 100, 112, 3, 42, 11)
bare("bare2", 124, 132, 8, 50, 15)
bare("bare3", 72, 112, 5, 48, 7)


@new("dead", 72, 72, **FOOT)
def _(c):
    trunk(c, 36, 11, stone, 3)
    bough(c, [(0, -28), (-12, -40), (-24, -42)], stone, 3)
    bough(c, [(1, -32), (8, -48), (20, -56)], stone, 3)
    c.line(-14, -40, -18, -52, stone[2], 2).disc(1, -14, 3, ink[1])


@new("palm1", 96, 120, foot=[-5, -4, 10, 6], sway=2)
def _(c):
    for y in range(78):
        x = round(14 * (y / 78) ** 1.8)
        w = 8 - y // 26
        c.rect(x - w // 2, -y, w, 1, wood[3 if y % 6 < 4 else 1]).set(x - w // 2, -y, wood[5]).set(x + w // 2 - 1, -y, wood[1])
    cx, cy = 14, -78
    for i, (dx, dy, k) in enumerate(((-34, 10, 2), (34, 12, 2), (-38, -8, 3), (36, -8, 3), (-24, -24, 4), (22, -24, 4), (-14, 22, 2), (18, 24, 2), (0, -30, 4))):
        for n in range(26):
            t = n / 25
            x, y = cx + dx * t, cy + dy * t + 20 * t * t - 12 * t * (1 - t)
            ll = 7 * math.sin(math.pi * min(1, t * .92 + .06)) + 1
            c.line(x, y, x - dx * .08, y + ll, green[k]).line(x, y, x + dx * .05, y - ll * .5, green[k + 1]).set(x, y, green[k + 2])
    for x, y in ((9, -75), (15, -72), (20, -76)):
        c.ball(x, y, 4, 4, wood, 1, 4)


@new("palm2", 84, 84, foot=[-5, -4, 10, 6], sway=2)
def _(c):
    for y in range(44):
        x = -round(10 * (y / 44) ** 1.6)
        w = 8 - y // 20
        c.rect(x - w // 2, -y, w, 1, wood[3 if y % 6 < 4 else 1]).set(x - w // 2, -y, wood[5]).set(x + w // 2 - 1, -y, wood[1])
    cx, cy = -10, -44
    for i, (dx, dy, k) in enumerate(((-28, 8, 2), (30, 10, 2), (-30, -8, 3), (32, -8, 3), (-18, -22, 4), (20, -22, 4), (4, 20, 2))):
        for n in range(22):
            t = n / 21
            x, y = cx + dx * t, cy + dy * t + 18 * t * t - 10 * t * (1 - t)
            ll = 6 * math.sin(math.pi * min(1, t * .92 + .06)) + 1
            c.line(x, y, x - dx * .08, y + ll, green[k]).line(x, y, x + dx * .05, y - ll * .5, green[k + 1]).set(x, y, green[k + 2])


@new("young1", 24, 24, sway=1)
def _(c):
    c.line(0, 0, 0, -9, green[3]).poly([(0, -8), (6, -13), (9, -10), (3, -6)], leaf[4]).poly([(0, -7), (-7, -12), (-9, -9), (-3, -5)], leaf[5])


@new("young2", 44, 52, foot=[-3, -3, 6, 4], sway=1)
def _(c):
    trunk(c, 22, 4, wood, 3, 0, False)
    c.foliage([(-6, -26, 9, 8), (7, -27, 9, 8), (0, -35, 9, 8)], leaf, 21)
    c.line(6, 0, 6, -20, wood[5]).rect(0, -13, 7, 2, wood[7])


# ---- low green
@new("bush1", 52, 40, foot=[-18, -8, 36, 10], sway=1)
def _(c):
    c.foliage([(-13, -10, 11, 10), (13, -10, 11, 10), (0, -15, 14, 13)], leaf, 31)


@new("bush2", 40, 32, foot=[-13, -7, 26, 9], sway=1)
def _(c):
    c.foliage([(-7, -9, 10, 9), (8, -9, 9, 9), (0, -13, 9, 8)], leaf, 32, 1)


def berries(ramp, k, full=True):
    def f(c):
        c.foliage([(-12, -10, 11, 10), (12, -10, 11, 10), (0, -15, 13, 12)], leaf, 33)
        if full:
            for x, y in ((-17, -9), (-10, -14), (-5, -6), (1, -18), (4, -9), (10, -15), (15, -8), (-2, -13), (9, -4), (-13, -4)):
                c.disc(x, y, 1.6, ramp[k]).set(x - 1, y - 1, ramp[k + 2]).set(x + 1, y + 1, ramp[k - 1])
    return f


add("bush_red", 52, 40, berries(red, 4), foot=[-18, -8, 36, 10], sway=1)
add("bush_blue", 52, 40, berries(blue, 3), foot=[-18, -8, 36, 10], sway=1)
add("bush_empty", 52, 40, berries(red, 4, False), foot=[-18, -8, 36, 10], sway=1)


def blossoms(ramp, seed):
    def f(c):
        c.foliage([(-12, -10, 11, 10), (12, -10, 11, 10), (0, -15, 13, 12)], leaf, seed, 0, 4)
        for i in range(13):
            x, y = -19 + int(hashed(i, seed) * 38), -23 + int(hashed(i, seed, 2) * 20)
            if c.get(x, y):
                c.disc(x, y, 2.4, ramp[2]).disc(x - .5, y - .5, 1.5, ramp[3]).set(x, y, gold[5])
    return f


add("bush_rose", 52, 40, blossoms(red[2:], 41), foot=[-18, -8, 36, 10], sway=1)
add("bush_azalea", 52, 40, blossoms(pink[1:], 42), foot=[-18, -8, 36, 10], sway=1)
add("bush_hydrangea", 52, 40, blossoms(blue[3:], 43), foot=[-18, -8, 36, 10], sway=1)


@new("hedge", 24, 36, foot=[-12, -10, 24, 12])
def _(c):
    c.foliage([(-6, -9, 9, 10), (7, -9, 9, 10), (0, -14, 12, 9)], leaf, 35, 0, 4)


@new("fern", 40, 28, sway=1)
def _(c):
    for dx, dy, k in ((-17, -6, 2), (17, -7, 2), (-13, -16, 3), (13, -17, 3), (-5, -21, 4), (5, -20, 4)):
        for n in range(16):
            t = n / 15
            x, y = dx * t, dy * t * 1.5 - dy * .5 * t * t
            c.line(x, y, x - dx * .1, y + 3.5 * (1 - t) + 1, leaf[k]).set(x, y, leaf[k + 1])


def blades(n, h, seed, ramp=grass, w=9, lo=1, tip=None):
    def f(c):
        rnd = random.Random(seed)
        for i in range(n):
            x = rnd.uniform(-w, w)
            hh = h * rnd.uniform(.6, 1)
            d = rnd.uniform(-4, 4)
            k = lo + (i * 3 // n) + 1
            c.curve([(x, 0), (x + d * .3, -hh * .6), (x + d, -hh)], ramp[k])
            if tip:
                c.rect(int(x + d), int(-hh) - 2, 2, 3, tip)
    return f


add("grass1", 28, 24, blades(13, 13, 1), sway=1)
add("grass2", 28, 28, blades(17, 18, 2, grass, 10), sway=1)
add("grass3", 24, 20, blades(9, 9, 3, grass, 7, 2), sway=1)
add("reeds", 36, 44, blades(15, 34, 4, green, 12, 2), sway=1)
add("wheatgrass", 32, 32, blades(16, 21, 6, sand, 11, 0, sand[4]), sway=1)


@new("cattail", 32, 48, sway=1)
def _(c):
    blades(9, 30, 5, green, 9, 2)(c)
    for x, h in ((-6, 35), (2, 40), (8, 31)):
        c.line(x, 0, x, -h, green[4]).rrect(x - 1, -h - 1, 3, 9, wood[2], 1).set(x - 1, -h + 1, wood[4]).set(x, -h - 3, green[5])


# ---- flowers: small groups
def flowers(kind, seed, n=5, w=9):
    def f(c):
        rnd = random.Random(seed)
        spots = sorted((rnd.uniform(-w, w), rnd.uniform(-3, 0), rnd.uniform(9, 15)) for _ in range(n))
        for x, y, h in sorted(spots, key=lambda s: s[1]):
            x, y, h = int(x), int(y), int(h)
            c.line(x, y, x, y - h, green[3]).line(x, y - 2, x - 3, y - 5, green[4]).line(x, y - 3, x + 3, y - 6, green[4])
            kind(c, x, y - h)
    return f


def daisy(ramp, mid):
    def f(c, x, y):
        for dx, dy in ((-2, 0), (2, 0), (0, -2), (0, 2)):
            c.rect(x + dx - (dx > 0), y + dy - (dy > 0), 2, 2, ramp[len(ramp) - 1 if dy < 1 else len(ramp) - 2])
        c.rect(x, y, 1, 1, mid).set(x - 1, y - 1, ramp[len(ramp) - 1])
    return f


def tulip(ramp):
    def f(c, x, y):
        c.rect(x - 2, y - 3, 5, 5, ramp[4]).rect(x - 2, y - 3, 1, 4, ramp[5]).set(x - 1, y - 4, ramp[5]).set(x + 1, y - 4, ramp[4]).set(x, y - 3, ramp[3]).rect(x - 1, y + 2, 3, 1, ramp[3])
    return f


def spike(ramp, k):
    def f(c, x, y):
        for j in range(8):
            c.rect(x - 1 + j % 2, y - 4 + j, 2, 1, ramp[k + (j < 3) - (j > 5)])
        c.set(x, y - 5, ramp[k + 1])
    return f


for _name, _kind, _seed in (("daisy", daisy(grey, gold[4]), 1), ("poppy", daisy(red[2:6], ink[2]), 2), ("cosmos", daisy(pink, gold[5]), 3), ("bluebell", spike(blue, 5), 4), ("lavender", spike(purple, 4), 5), ("tulip_red", tulip(red), 6),
                            ("tulip_yellow", tulip(gold), 7), ("tulip_pink", tulip(pink), 8), ("marigold", daisy(orange, gold[2]), 9), ("cornflower", daisy(blue[2:6], blue[7]), 10)):
    add("f_" + _name, 32, 28, flowers(_kind, _seed), sway=1)


@new("f_sunflower", 32, 52, sway=1)
def _(c):
    for x, h in ((-7, 30), (6, 36)):
        c.line(x, 0, x, -h, green[3], 2).poly([(x, -10), (x - 9, -15), (x - 3, -17)], green[4]).poly([(x + 1, -14), (x + 9, -20), (x + 4, -21)], green[5])
        for a in range(12):
            c.line(x, -h, x + math.cos(a * .5236) * 7, -h + math.sin(a * .5236) * 7, gold[4 if a % 2 else 5], 2)
        c.disc(x, -h, 3.4, wood[2]).disc(x - .5, -h - .5, 2, wood[3])


@new("f_lily", 32, 28, sway=1)
def _(c):
    for x, h in ((-7, 14), (1, 18), (8, 12)):
        c.line(x, 0, x, -h, green[3])
        for d in (-4, -2, 2, 4):
            c.curve([(x, -h), (x + d, -h - 5), (x + d * 1.6, -h - 2)], red[4 if abs(d) == 4 else 5])
        c.set(x, -h - 6, red[6])


# ---- stones and wood
def rock(c, x, y, rx, ry, ramp=stone, moss=False, seed=1):
    pts = []
    for i in range(9):
        a = math.pi + i / 8 * math.pi
        q = .86 + hashed(i, seed) * .24
        pts.append((x + math.cos(a) * rx * q, y + math.sin(a) * ry * q))
    c.poly([*pts, (x + rx, y), (x - rx, y)], ramp[2])
    c.poly([pts[1], pts[2], pts[3], pts[4], (x + rx * .1, y - ry * .45), (x - rx * .6, y - ry * .3)], ramp[3]).poly([pts[2], pts[3], pts[4], (x - rx * .1, y - ry * .7)], ramp[4])
    c.poly([pts[6], pts[7], pts[8], (x + rx * .9, y), (x + rx * .4, y), (x + rx * .5, y - ry * .5)], ramp[1])
    c.rect(x - rx + 1, y, 2 * rx - 2, 1, ramp[0]).line(x - rx * .2, y - ry * .3, x + rx * .1, y - 2, ramp[1])
    if moss:
        for i in range(int(rx * 2)):
            u = x - rx + i
            for yy in range(int(y - ry * 1.2), int(y)):
                if c.get(u, yy):
                    for k in range(1 + int(hashed(i // 2, seed) * 4)):
                        c.set(u, yy + k, grass[4 if k == 0 else 3])
                    break
    return c


for _i, (_n, _w, _rx, _ry, _m) in enumerate((("rock1", 28, 10, 11, 0), ("rock2", 40, 15, 17, 0), ("rock3", 20, 6, 6, 0), ("rock_moss", 40, 16, 15, 1), ("boulder1", 72, 29, 32, 0), ("boulder2", 88, 36, 40, 1))):
    add(_n, _w, _ry + 16, lambda c, a=(0, 0, _rx, _ry), m=_m, i=_i: rock(c, *a, moss=m, seed=i + 1), foot=[-_rx, -max(4, _ry // 3), _rx * 2, max(5, _ry // 3 + 1)])


@new("rocks_sea", 56, 32, foot=[-22, -6, 44, 8])
def _(c):
    rock(c, -9, 0, 13, 17, seed=3)
    rock(c, 13, 1, 9, 10, seed=5)
    for x in range(-24, 25, 2):
        c.set(x + int(hashed(x, 1) * 2), 1 + int(hashed(x, 2) * 2), sea[7])


def crystal(ramp, glowing=0):
    def f(c):
        for x, h, w, d in ((-8, 13, 5, -5), (9, 16, 6, 5), (0, 26, 8, 0)):
            c.poly([(x - w / 2, 0), (x - w / 2 + d * .6, -h + 4), (x + d, -h), (x + w / 2 + d * .6, -h + 5), (x + w / 2, 0)], ramp[3]).poly([(x - w / 2, 0), (x - w / 2 + d * .6, -h + 4), (x + d, -h), (x, 0)], ramp[5]).line(x + d, -h, x, 0, ramp[6]).line(x + w / 2, 0, x + w / 2 + d * .6, -h + 5, ramp[2])
        c.rect(-12, 0, 25, 1, stone[1])
    return f


add("crystal_blue", 36, 36, crystal(blue), foot=[-10, -5, 20, 7], light=[[0, -10, 44, glow[5], 120]])
add("crystal_pink", 36, 36, crystal(purple), foot=[-10, -5, 20, 7], light=[[0, -10, 44, glow[7], 120]])
add("crystal_green", 36, 36, crystal(green), foot=[-10, -5, 20, 7], light=[[0, -10, 44, glow[4], 120]])


@new("stump", 36, 28, foot=[-11, -6, 22, 8])
def _(c):
    c.tube(-11, -12, 22, 12, wood, 1, 4).ball(-.5, -12, 11, 5, wood, 5, 6).ring(-.5, -12, 11, wood[3], 1, 5).ring(-.5, -12, 6, wood[4], 1, 2.6).set(-1, -12, wood[3]).poly([(-11, -2), (-16, 1), (-9, 1)], wood[2]).poly([(10, -2), (15, 1), (8, 1)], wood[1])


@new("log", 60, 28, foot=[-24, -8, 48, 10])
def _(c):
    c.tube(-24, -13, 44, 13, wood, 1, 4, True).ball(20, -7, 5, 6.5, wood, 5, 6).ring(20, -7, 5, wood[3], 1, 6.5).ring(20, -7, 2.4, wood[4], 1, 3).foliage([(-14, -13, 7, 3), (0, -14, 6, 3)], grass, 7, 2, 5).rect(8, -17, 5, 5, wood[3]).rect(8, -17, 5, 1, wood[5])


def toadstools(ramp, k, lit=False):
    def f(c):
        for x, h, r in ((-6, 7, 5), (7, 6, 4), (1, 12, 7)):
            c.rect(x - 1, -h, 3, h, glow[3] if lit else wood[7]).rect(x + 1, -h, 1, h, wood[5])
            c.ball(x, -h, r, r * .8, ramp, k - 2, k + 1, .3, lambda a, b, y=-h: b < y + 1)
            if not lit:
                c.set(x - r // 2, -h - 2, wood[8]).set(x + r // 2, -h - 3, wood[8]).set(x, -h - r // 2, wood[8])
    return f


add("mush_red", 28, 28, toadstools(red, 4))
add("mush_brown", 28, 28, toadstools(wood, 4))
add("mush_glow", 28, 28, toadstools(mint, 3, True), light=[[0, -10, 40, glow[5], 110]])


# ---- on the water
@new("lily1", 32, 20)
def _(c):
    c.ball(-3, -4, 11, 5.4, green, 4, 5).poly([(-3, -4), (8, -9), (9, -5)], 0).line(-3, -4, -12, -5, green[6]).line(-3, -4, -7, 0, green[6]).ring(-3, -4, 11, green[3], 1, 5.4)
    c.poly([(-3, -4), (8, -9), (9, -5)], 0)


@new("lily2", 24, 16)
def _(c):
    c.ball(0, -3, 7, 3.6, green, 4, 5).poly([(0, -3), (-8, -6), (-8, -3)], 0).ring(0, -3, 7, green[3], 1, 3.6).poly([(0, -3), (-8, -6), (-8, -3)], 0)


@new("lotus", 32, 32, sway=1)
def _(c):
    c.ball(-1, -3, 12, 5, green, 4, 5).ring(-1, -3, 12, green[3], 1, 5)
    for a, k in ((-9, 2), (9, 2), (-5, 3), (5, 3), (0, 4)):
        c.poly([(a * .3 - 2, -5), (a - 1, -14 - (4 - abs(a) / 2.4)), (a * .3 + 3, -5)], pink[k]).line(int(a * .3), -6, a - 1, int(-14 - (4 - abs(a) / 2.4)), pink[5])
    c.rect(-1, -8, 3, 2, gold[5])


# ---- the shore
@new("shell1", 16, 12)
def _(c):
    c.ball(0, -1, 6, 7, pink, 3, 5, 0, lambda x, y: y < 0)
    for x in (-4, -2, 0, 2, 4):
        c.line(0, -1, x, -6 + abs(x) // 2, pink[2])


@new("shell2", 16, 12)
def _(c):
    c.poly([(-6, -1), (5, -6), (6, -3), (4, 0)], sand[4]).line(-6, -1, 5, -6, sand[5]).line(-2, -2, 1, 0, sand[1]).line(1, -4, 3, 0, sand[1]).rect(3, -3, 2, 2, sand[2])


@new("shell3", 16, 12)
def _(c):
    c.ball(0, -3, 5, 4, purple, 4, 7).curve([(-3, -3), (0, -6), (3, -4), (0, -2)], purple[2])


@new("starfish", 20, 16)
def _(c):
    for i in range(5):
        a = -math.pi / 2 + i * math.tau / 5
        c.line(0, -5, math.cos(a) * 7, -5 + math.sin(a) * 6, orange[2], 3).line(0, -6, math.cos(a) * 6, -6 + math.sin(a) * 5, orange[4])


@new("driftwood", 60, 24, foot=[-22, -5, 44, 6])
def _(c):
    c.curve([(-24, -2), (-10, -5), (6, -3), (24, -8)], stone[2], 5).curve([(-24, -4), (-10, -7), (6, -5), (24, -10)], stone[4]).curve([(4, -5), (9, -12), (16, -15)], stone[2], 3).curve([(-8, -6), (-13, -12)], stone[3], 2)


@new("coral", 32, 28, foot=[-9, -4, 18, 6])
def _(c):
    for x0, x1, h in ((-3, -10, 15), (0, -2, 21), (3, 9, 17)):
        c.curve([(x0, 0), ((x0 + x1) / 2, -h * .5), (x1, -h)], pink[1], 4).curve([(x0 - 1, 0), ((x0 + x1) / 2 - 1, -h * .5), (x1 - 1, -h)], pink[3])
    c.line(5, -9, 13, -10, pink[2], 3).line(-6, -9, -13, -7, pink[2], 3)


@new("seaweed", 24, 28, sway=2)
def _(c):
    for x in (-5, 0, 5):
        c.curve([(x, 0), (x - 3, -7), (x + 2, -14), (x - 1, -21 + abs(x))], green[3], 2).curve([(x - 1, 0), (x - 4, -7), (x + 1, -14)], green[5])


@new("sandcastle", 52, 44, foot=[-20, -8, 40, 10])
def _(c):
    for x, w, h in ((-19, 10, 20), (9, 10, 20), (-7, 14, 29)):
        c.tube(x, -h, w, h, sand, 0, 4)
        for i in range(0, w, 4):
            c.rect(x + i, -h - 3, 2, 3, sand[3])
    c.box(-20, -10, 40, 10, sand, 2).rrect(-3, -10, 7, 10, sand[0], 3).rect(-1, -21, 3, 4, sand[0]).line(0, -32, 0, -40, wood[3]).poly([(1, -40), (8, -38), (1, -35)], red[4])


@new("bottle", 20, 16)
def _(c):
    c.poly([(-7, -1), (-8, -5), (2, -9), (6, -11), (7, -9), (4, -6), (3, -3)], sea[5]).line(-7, -5, 3, -9, sea[7]).rect(-4, -5, 5, 2, wood[8]).rect(6, -12, 2, 2, wood[4])


@new("bones", 56, 36, foot=[-20, -7, 40, 9])
def _(c):
    for x, h in ((-16, 13), (-8, 19), (0, 22), (8, 19)):
        c.curve([(x, 0), (x - 4, -h * .6), (x + 2, -h)], wood[6], 3).curve([(x - 1, 0), (x - 5, -h * .6), (x + 1, -h)], wood[8])
    c.ball(18, -7, 9, 7, wood, 6, 8).rect(20, -9, 4, 4, ink[2])


@new("anchor_old", 44, 44, foot=[-12, -5, 24, 7])
def _(c):
    c.line(0, -36, 0, -4, stone[1], 4).line(-1, -36, -1, -4, stone[3]).ring(0, -37, 4, stone[1], 2).rect(-8, -29, 17, 3, wood[2]).curve([(-15, -13), (-10, -3), (0, 0), (10, -3), (15, -13)], stone[1], 4).curve([(-15, -14), (-10, -4), (0, -1)], stone[3])


@new("buoy", 28, 40)
def _(c):
    c.poly([(-9, -2), (9, -2), (4, -20), (-4, -20)], red[4]).rect(-7, -11, 14, 4, grey[7]).line(-9, -2, -4, -20, red[6]).rect(-1, -28, 2, 8, ink[3]).rect(-3, -31, 6, 5, glow[2]).ball(0, -1, 11, 3, red, 1, 3)
