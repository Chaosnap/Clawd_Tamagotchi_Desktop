"""Under the ground (sheet "mine", names q...): five kinds of rock with their walls and edges, ores, and who lives there.
q0..q4: earth, stone, ice, embers, wafer. _rock and _wall are 64 x 64 and join on all sides; the game cuts cells of 16 x 16 out of them and
puts the edges (_top, _bot, _left) on where a cell is open."""
from px import *
from pix import grid

S = Sheet("mine")


def new(name, w, h, frames=1, tpf=10, below=0, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h, 0, (w // 2, h - below))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("q_" + name, fs, tpf=tpf, **meta)
        return f
    return do


def rows(name, *text, **kw):
    S.add("q_" + name, [grid(t.strip("\n").split("\n"), name) for t in text], **kw)


# ---- rock: large flat stones that lie against each other
def cobbles(n, seed, cols, line, wide=1.0, square=False, veins=None):
    """64 x 64, joins on all sides. cols: colours of the stones, line: colour of the gaps, veins: colour of some gaps."""
    rnd = random.Random(seed)
    pts = []
    while len(pts) < n:  # not too close to each other
        x, y = rnd.randrange(64), rnd.randrange(64)
        if all(min(abs(x - a), 64 - abs(x - a)) + min(abs(y - b), 64 - abs(y - b)) > 7 for a, b, _, _ in pts):
            pts.append((x, y, rnd.choice(cols), rnd.random()))
    c = Canvas(64, 64)
    own = {}
    for y in range(64):
        for x in range(64):
            best = []
            for i, (a, b, _, r) in enumerate(pts):
                u, v = min(abs(x - a), 64 - abs(x - a)), min(abs(y - b), 64 - abs(y - b))
                best.append(((max(u, v * 1.25) if square else math.hypot(u, v * 1.25)) - r * 2, i))
            best.sort()
            own[x, y] = best[0][1], best[1][0] - best[0][0], best[1][1]
    for (x, y), (i, gap, j) in own.items():
        col = pts[i][2]
        if gap < wide:
            col = line
            if veins and (i * 7 + j * 7) % 5 < 2:
                col = veins
        c.set(x, y, col)
    return c


def edge(top, second, seed, over, deep=3):
    """A crust 64 pixels long, 7 high; rows 0 and 1 stick out."""
    c = Canvas(64, 7)
    x = 0
    rnd = random.Random(seed)
    while x < 64:
        w = min(rnd.randint(3, 7), 64 - x)
        up, dn = rnd.random() < over, rnd.randint(deep - 1, deep + 1)
        c.rect(x, 2 - up, w, dn + up, second).rect(x, 2 - up, w, 1 + (rnd.random() < .4), top)
        x += w
    return c


def side(c):
    """The same crust upright, for the left side."""
    o = Canvas(7, 64)
    for y in range(64):
        for x in range(7):
            o.set(x, y, c.get(y, x))
    return o


def rock(k, front, back, top, bot, lat):
    S.add(f"q{k}_rock", front, at=(0, 0))
    S.add(f"q{k}_wall", back, at=(0, 0))
    S.add(f"q{k}_top", top, at=(0, 2))
    S.add(f"q{k}_bot", bot.upside(), at=(0, 5))
    S.add(f"q{k}_left", side(lat), at=(2, 0))


e0 = cobbles(26, 3, [earth[2], earth[2], earth[3]], earth[1], .9)
for q, (x, y) in enumerate(((9, 12), (41, 7), (55, 38), (20, 45), (34, 28), (5, 57))):
    e0.rect(x, y, 4, 3, stone[3]).rect(x, y + 2, 4, 1, stone[2])
rock(0, e0, cobbles(20, 8, [earth[0], earth[0], ink[1]], ink[1], .8), edge(earth[5], earth[4], 1, .5), edge(earth[1], earth[1], 2, .3, 2), edge(earth[4], earth[3], 3, .3, 2))
rock(1, cobbles(20, 5, [stone[2], stone[3], stone[2]], stone[1], 1.2), cobbles(18, 9, [stone[0], ink[1], stone[0]], ink[0], .9), edge(stone[5], stone[4], 4, .4), edge(stone[1], stone[1], 5, .3, 2), edge(stone[4], stone[3], 6, .3, 2))
rock(2, cobbles(18, 12, [blue[3], blue[4], blue[3]], blue[2], 1.1, True), cobbles(16, 14, [blue[1], blue[0], blue[1]], ink[0], .8, True), edge(blue[7], blue[6], 7, .6, 4), edge(blue[6], blue[4], 8, .5, 3), edge(blue[6], blue[5], 9, .3, 2))
rock(3, cobbles(18, 21, [ink[2], ink[3], brick[0]], ink[0], 1.3, veins=G_RED), cobbles(18, 23, [ink[0], ink[1], red[0]], ink[0], .8), edge(brick[3], brick[1], 10, .4), edge(brick[0], ink[1], 11, .3, 2), edge(brick[1], ink[2], 12, .3, 2))


def wafer(base, alt, line, lit, seed):
    """Silicon: blocks in rows, with wires between them; some of the wires shine."""
    rnd = random.Random(seed)
    c = Canvas(64, 64)
    c.rect(0, 0, 64, 64, base)
    for y in range(0, 64, 16):
        x = 0
        while x < 64:
            w = min(rnd.choice((8, 12, 16)), 64 - x)
            for j in range(0, 16, 8):
                if rnd.random() < .7:
                    c.rect(x + 1, y + j + 1, w - 2, 6, alt)
            x += w
    for _ in range(9):
        x, y = rnd.randrange(16) * 4 + 1, rnd.randrange(16) * 4 + 3
        k = lit if rnd.random() < .5 else line
        for _ in range(rnd.randint(2, 4)):
            n = rnd.choice((8, 12, 16))
            d = rnd.choice(((1, 0), (0, 1), (-1, 0)))
            for _ in range(n):
                c.set(x % 64, y % 64, k)
                x, y = x + d[0], y + d[1]
        c.rect(x % 64 - 1, y % 64 - 1, 3, 3, k)
    return c


rock(4, wafer(indigo[0], indigo[1], indigo[2], G_CYAN, 31), wafer(ink[0], ink[1], ink[2], indigo[1], 33), edge(mint[2], mint[1], 13, .2, 2), edge(indigo[0], indigo[0], 14, .2, 2), edge(mint[1], indigo[1], 15, .2, 2))

# hard rock lies over the others: a grey block with a crack
rows("hard", """
.44444444444444.
4555555555555543
4555555444444443
4555544444444443
4554444444344443
4544444443344443
4544444433444443
4444444434444443
4444444334444443
4444444344444433
4444444444444433
4444444444444333
4444444444443333
4444444444333332
4333333333333322
.22222222222222.""", """
.44444444444444.
4555555555554443
4555554444444443
4555444444444443
4544444444444443
4544444444444433
4444344444444433
4444334444444433
4444434444443433
4444433444433433
4444444444434433
4444444444444433
4444444444444333
4444444444333333
4333333333333322
.22222222222222.""", at=(0, 0), tpf=9999)
# what never breaks: plates with rivets
rows("plate", """
3333333333333333
3444444444444442
3464444444446442
3444444444444442
3444444444444442
3443333333334442
3443222222234442
3443222222234442
3443222222234442
3443222222234442
3443333333334442
3444444444444442
3464444444446442
3444444444444442
3222222222222222
2222222222222222""", at=(0, 0))

for i in range(3):  # cracks from the pick
    c = Canvas(16, 16)
    c.curve([(8, 8), (5, 5), (2, 4)], ink[0]).curve([(8, 8), (12, 6)], ink[0])
    if i > 0:
        c.curve([(8, 8), (7, 12), (9, 15)], ink[0]).curve([(12, 6), (14, 2)], ink[0]).curve([(5, 5), (6, 1)], ink[0])
    if i > 1:
        c.curve([(8, 8), (13, 11), (15, 10)], ink[0], 2).curve([(7, 12), (2, 13)], ink[0], 2).curve([(2, 4), (0, 8)], ink[0])
    S.add(f"q_crack{i}", c, at=(0, 0))


# ---- ores: lumps in the rock
def ore(name, dark_, mid, light, gem=False):
    for v in range(2):
        c = Canvas(16, 16)
        spots = [[(2, 3, 5, 4), (9, 2, 4, 3), (7, 8, 6, 5), (2, 11, 3, 3)], [(3, 2, 4, 3), (8, 5, 6, 5), (2, 8, 5, 4), (9, 12, 4, 3)]][v]
        for x, y, w, h in spots:
            if gem:  # pointed
                for j in range(h + 1):
                    e = abs(j - h // 2)
                    c.rect(x + e // 1, y + j, max(1, w - 2 * e), 1, mid if j <= h // 2 else dark_)
                c.rect(x + w // 2 - 1, y + 1, 1, max(1, h // 2), light)
            else:
                c.rrect(x, y, w, h, mid).rect(x + 1, y + h - 1, w - 2, 1, dark_).rect(x + 1, y, max(1, w // 2), 1, light)
        S.add(f"q_ore_{name}{v}", c, at=(0, 0))


ore("copper", brick[2], brick[4], orange[5])
ore("iron", grey[3], sand[1], sand[3])
ore("goldore", gold[2], gold[4], gold[6])
ore("siliconore", indigo[2], indigo[3], indigo[4])
ore("coal", ink[0], ink[1], ink[4])
ore("clay", brick[1], brick[3], sand[2])
ore("quartz", grey[4], grey[6], grey[7], True)
ore("amethyst", purple[3], purple[5], purple[7], True)
ore("topaz", orange[2], gold[4], gold[6], True)
ore("sapphire", blue[2], G_BLUE, blue[7], True)
ore("emerald", green[3], G_GREEN, green[7], True)
ore("ruby", red[2], G_RED, red[7], True)
ore("prism", G_VIOLET, G_BRIGHT, G_CYAN, True)
ore("icecrystal", blue[4], G_CYAN, blue[7], True)
ore("amber", orange[1], orange[3], orange[5])
ore("geode", stone[3], purple[5], grey[7])
ore("starstone", purple[2], G_PINK, G_BRIGHT, True)
ore("thunderglass", sea[3], G_YELLOW, G_WHITE, True)


# ---- things
@new("ladder", 14, 18, below=1)
def _(c):
    c.rect(-6, -16, 2, 16, wood[4]).rect(5, -16, 2, 16, wood[4])
    for y in (-14, -10, -6, -2):
        c.rect(-4, y, 9, 2, wood[5]).rect(-4, y + 1, 9, 1, wood[3])


@new("rope", 5, 16)
def _(c):
    for y in range(-16, 0):
        c.rect(-1 + (y // 2) % 2, y, 2, 1, sand[2 + (y // 2) % 2])


@new("beam", 48, 48)
def _(c):
    c.rect(-22, -44, 4, 44, wood[3]).rect(-22, -44, 1, 44, wood[4]).rect(18, -44, 4, 44, wood[3]).rect(18, -44, 1, 44, wood[4])
    c.rect(-24, -48, 48, 5, wood[4]).rect(-24, -44, 48, 1, wood[2])
    c.poly([(-18, -43), (-10, -43), (-18, -35)], wood[2]).poly([(17, -43), (9, -43), (17, -35)], wood[2])


@new("lantern", 9, 14, light=[[0, -4, 60, 2, 150]])
def _(c):
    c.rect(-1, -14, 2, 4, ink[3]).rect(-3, -10, 7, 2, ink[2]).rect(-3, -8, 7, 6, G_YELLOW).rect(-3, -8, 1, 6, ink[2]).rect(3, -8, 1, 6, ink[2]).rect(-3, -2, 7, 2, ink[2])


rows("bomb", """
.....w..+
....w.w..
...22....
.111111..
11111111.
11311111.
11311111.
11111111.
11111111.
.111111..""", """
.....w.@.
....w.w+@
...22....
.111111..
11111111.
11311111.
11311111.
11111111.
11111111.
.111111..""", tpf=6)
rows("boulder", """
....44444444....
..445555444444..
.44555554444444.
.45555544444443.
4455554444444433
4455544444444433
4455444444443433
4444444444433433
4444434444434333
4444433444444333
4444443344443333
.44444433333332.
.44444433333332.
..333333333322..
...3333333222...
.....222222.....""")
rows("chest", """
..bbbbbbbbbbbb..
.bwwwwwwwwwwwwb.
bwwwwwwwwwwwwwwb
GGGGGGGYYGGGGGGG
ubbbbbbYYbbbbbbu
ubwwwwwGGwwwwwbu
ubwwwwwwwwwwwwbu
GGGGGGGGGGGGGGGG
uuuuuuuuuuuuuuuu""", """
..bbbbbbbbbbbb..
.bwwwwwwwwwwwwb.
buuuuuuuuuuuuuub
.uYyYGYyYYGYyYu.
GGGGGGGYYGGGGGGG
ubbbbbbYYbbbbbbu
ubwwwwwGGwwwwwbu
GGGGGGGGGGGGGGGG
uuuuuuuuuuuuuuuu""", tpf=9999)
rows("shroom", """
..~~~~..
.~=~~~~.
~~~~=~~~
.6.66.6.
...66...
...66...""", """
...~~~~.
..~~=~~~
...6666.
....66..
....66..
...666..""", light=[[0, -4, 34, 5, 90]], tpf=9999)
rows("crystal", """
......v.......
.....vvg......
.....v6g..v...
.v...vvg.vvg..
.vg..vvg.v6g..
vvg..vvg.vvg..
v6gv.vvg.vvgv.
vvgvgvvggvvgvg
vvgvgvvggvvgvg""", light=[[0, -5, 40, 7, 110]])
rows("bones", """
..........66..
.66......6666.
6666.....6k6k6
.666666666666.
.6.6.6.6.66666
.6.6.6.6..6.6.""")
rows("stalactite", """
444444444444
.4444444444.
.444.444444.
..44..4444..
..4...444...
..4....44...
.......4....
.......4....""", at=(6, 0))
rows("vent", """
..5555..
.533335.
53111135
53111135""")
rows("cart", """
33333333333333333333
.444444444444444443.
.444444444444444443.
.344444444444444433.
..3444444444444443..
..3333333333333333..
...22........22.....
..2552......2552....
..2552......2552....
...22........22.....""")

# fossils: a shell, a fish, a claw that looks familiar
rows("fossil", """
.....pppppp.....
...ppsssssspp...
..psppppppppsp..
.psppssssssppsp.
.pspsppppppspsp.
pspspssssspspsp.
pspspspppspspsp.
pspspspsspspspp.
.pspsppppspspp..
.psppsssssppp...
..psppppppp.....
...ppssss.......""", """
......ppp..........
...pppsssppp....p..
..pspspspspspp.pp..
.pskspspspspspppsp.
.pssspspspspspppsp.
..pspspspspspp.pp..
...pppsssppp....p..
......ppp..........""", """
..pp......pp..
.psp......psp.
pssp......pssp
psspp....ppssp
.pssspppppssp.
..pssssssssp..
...pskssksp...
...pssssssp...
...p.p..p.p...""", tpf=9999)

# ---- the mole who sells things below, and his table
@new("moleshop", 44, 34, frames=2, tpf=40, light=[[-17, -22, 46, 2, 130]])
def _(c, i):
    d = i
    # the mole behind the table
    c.rrect(-8, -26 + d, 18, 18, ink[3], 4).rect(-6, -29 + d, 14, 4, gold[4]).rect(-7, -26 + d, 16, 2, gold[3]).rect(-1, -28 + d, 4, 3, G_WHITE)
    c.rect(-4, -21 + d, 2, 2, grey[7]).rect(5, -21 + d, 2, 2, grey[7]).set(-3, -20 + d, ink[0]).set(5, -20 + d, ink[0])
    c.rect(-1, -18 + d, 4, 3, pink[3]).rect(-1, -18 + d, 4, 1, pink[4]).rect(-1, -15 + d, 1, 2, grey[6]).rect(2, -15 + d, 1, 2, grey[6])
    c.rect(-21, -11, 43, 4, wood[5]).rect(-21, -8, 43, 1, wood[2]).rect(-20, -7, 41, 7, wood[3]).rect(-20, -1, 41, 1, wood[1])
    for x in (-10, 1, 12):
        c.rect(x, -7, 1, 7, wood[2])
    c.rect(-10, -13, 5, 3, wood[7]).rect(6, -13, 5, 3, wood[7])
    # goods and a lantern
    c.rect(-19, -16, 4, 5, red[4]).rect(-14, -14, 3, 3, ink[2]).rect(13, -15, 7, 4, sand[2]).rect(13, -13, 7, 1, sand[1])
    c.rect(-18, -26, 1, 4, ink[3]).rect(-20, -22, 5, 5, G_YELLOW).rect(-20, -23, 5, 1, ink[2]).rect(-20, -17, 5, 1, ink[2])


@new("lift", 38, 46, frames=2, tpf=9999, light=[[0, -30, 50, 2, 150]])
def _(c, i):
    # a cage on a rope; the second picture has its door open
    c.rect(-1, -46, 2, 8, grey[3]).rect(-14, -38, 29, 4, grey[4]).rect(-14, -35, 29, 1, grey[2])
    c.rect(-14, -34, 2, 32, grey[3]).rect(13, -34, 2, 32, grey[3]).rect(-15, -3, 31, 3, grey[4]).rect(-15, -1, 31, 1, grey[2])
    c.rect(-12, -34, 25, 31, ink[1]).rect(-3, -34, 7, 3, G_YELLOW)
    if i == 0:
        for x in range(-11, 13, 4):
            c.rect(x, -31, 1, 28, grey[3])
        c.rect(-12, -18, 25, 2, grey[3])
    else:
        for x in (-11, -9, 10, 12):
            c.rect(x, -31, 1, 28, grey[3])


@new("gate", 34, 18, frames=2, tpf=9999, below=0)
def _(c, i):
    # two leaves of iron in the floor
    if i == 0:
        c.rect(-16, -16, 32, 16, grey[3]).rect(-16, -16, 32, 2, grey[5]).rect(-16, -2, 32, 2, grey[1]).rect(-1, -16, 2, 16, grey[1])
        for x in (-13, -5, 3, 11):
            c.rect(x, -13, 2, 2, grey[5]).rect(x, -5, 2, 2, grey[5])
        c.rect(-4, -10, 8, 5, gold[3]).rect(-1, -9, 2, 3, ink[0])
    else:
        c.rect(-16, -16, 3, 16, grey[3]).rect(13, -16, 3, 16, grey[3]).rect(-16, -16, 3, 2, grey[5]).rect(13, -16, 3, 2, grey[5])


@new("board", 26, 26)
def _(c):
    c.rect(-10, -8, 2, 8, wood[2]).rect(9, -8, 2, 8, wood[2]).rect(-12, -25, 25, 18, wood[3]).rect(-11, -24, 23, 16, wood[6])
    c.rect(-9, -22, 8, 9, wood[8]).rect(-8, -20, 6, 1, ink[4]).rect(-8, -18, 5, 1, ink[4]).rect(2, -21, 8, 6, wood[8]).rect(3, -19, 6, 1, red[3]).rect(-6, -12, 12, 2, wood[7])


# ---- who lives there
@new("golem", 26, 26, frames=5, tpf=8)
def _(c, i):
    """0 asleep, like a boulder; 1 stands; 2, 3 walk; 4 lifts its arms."""
    r = stone
    if i == 0:
        c.rrect(-8, -13, 16, 13, r[3], 4).rect(-6, -13, 7, 2, r[4]).rect(-6, -3, 13, 3, r[2]).rect(-4, -7, 3, 1, r[1]).rect(2, -7, 3, 1, r[1])
        return
    up = (0, 0, -1, 0, -1)[i]
    c.rect(-7, -4 + (i == 2), 5, 4 - (i == 2), r[2]).rect(2, -4 + (i == 3), 5, 4 - (i == 3), r[2])
    c.rrect(-9, -20 + up, 18, 17, r[3], 3).rect(-7, -20 + up, 9, 2, r[4]).rect(-8, -6 + up, 16, 3, r[2])
    c.rect(-5, -15 + up, 3, 3, G_YELLOW).rect(3, -15 + up, 3, 3, G_YELLOW).rect(-4, -10 + up, 9, 2, r[1])
    if i == 4:
        c.rect(-13, -24, 5, 9, r[3]).rect(9, -24, 5, 9, r[3]).rect(-13, -24, 5, 2, r[4]).rect(9, -24, 5, 2, r[4])
    else:
        a = (0, 0, 2, -2)[i]
        c.rect(-13, -14 + up + a, 5, 9, r[3]).rect(9, -14 + up - a, 5, 9, r[3]).rect(-13, -14 + up + a, 5, 2, r[4]).rect(9, -14 + up - a, 5, 2, r[4])


@new("bigmole", 52, 44, frames=4, tpf=10)
def _(c, i):
    """0, 1 stands and snorts; 2 throws; 3 dizzy."""
    d = (0, 1, -1, 3)[i]
    b, e = ink[3], ink[4]
    c.rrect(-15, -4, 11, 4, wood[7], 1).rrect(5, -4, 11, 4, wood[7], 1)
    c.rrect(-19, -32 + d, 38, 30 - d, b, 8).rect(-13, -31 + d, 18, 3, e).rrect(-11, -16 + d, 22, 13 - d, ink[5], 4)
    c.rect(-14, -38 + d, 28, 7, gold[3]).rect(-12, -40 + d, 24, 3, gold[4]).rect(-18, -32 + d, 36, 3, gold[2]).rrect(-4, -39 + d, 8, 7, G_WHITE, 1)
    if i == 3:
        for x in (-9, 7):
            c.line(x - 2, -26 + d, x + 2, -22 + d, grey[7]).line(x + 2, -26 + d, x - 2, -22 + d, grey[7])
    else:
        for x in (-9, 7):
            c.rrect(x - 3, -27 + d, 7, 6, grey[5], 1).rect(x - 2, -26 + d, 5, 4, grey[7]).rect(x, -25 + d, 2, 3, ink[0])
        c.rect(-3, -25 + d, 6, 1, grey[5])
    c.rrect(-5, -20 + d, 10, 6, pink[3], 2).rect(-3, -20 + d, 4, 1, pink[4]).rect(-2, -14 + d, 2, 3, grey[7]).rect(1, -14 + d, 2, 3, grey[7])
    if i == 2:
        c.rrect(17, -42, 8, 14, b, 2).rect(17, -44, 2, 4, wood[8]).rect(20, -44, 2, 4, wood[8]).rect(23, -44, 2, 4, wood[8]).rrect(-25, -18, 8, 12, b, 2).rect(-25, -8, 8, 3, wood[8])
    else:
        c.rrect(17, -20 + d, 8, 12, b, 2).rect(17, -10 + d, 8, 3, wood[8]).rrect(-25, -20 + d, 8, 12, b, 2).rect(-25, -10 + d, 8, 3, wood[8])


@new("icegolem", 56, 48, frames=4, tpf=10)
def _(c, i):
    d = (0, 1, -2, 2)[i]
    a, b, l, k = blue[4], blue[5], blue[7], blue[3]
    c.rect(-14, -9, 10, 9, a).rect(4, -9, 10, 9, a).rect(-14, -9, 10, 2, l).rect(4, -9, 10, 2, l)
    c.rrect(-19, -30 + d, 38, 23, b, 2).rect(-17, -30 + d, 22, 3, l).rect(-17, -10 + d, 34, 3, a).rect(7, -25 + d, 2, 14, a).rect(-9, -20 + d, 12, 2, a)
    c.rrect(-11, -44 + d, 23, 15, b, 2).rect(-9, -44 + d, 14, 2, l).rect(-9, -31 + d, 19, 2, a)
    col = G_CYAN if i != 3 else k
    c.rect(-6, -39 + d, 4, 4, col).rect(4, -39 + d, 4, 4, col).rect(-4, -33 + d, 10, 1, k)
    for x, h in ((-9, 5), (-3, 7), (4, 4), (8, 6)):  # icicles for hair
        c.rect(x, -44 - h + d, 3, h, l)
    if i == 2:
        c.rrect(-28, -47, 9, 20, b, 1).rect(-28, -47, 9, 2, l).rrect(19, -47, 9, 20, b, 1).rect(19, -47, 9, 2, l)
    else:
        c.rrect(-28, -28 + d, 9, 21, b, 1).rect(-28, -28 + d, 9, 2, l).rrect(19, -28 + d, 9, 21, b, 1).rect(19, -28 + d, 9, 2, l)
    if i == 3:
        c.line(-8, -28, 0, -14, k, 2).line(0, -14, 9, -10, k, 2)


@new("worm", 34, 34, frames=3, tpf=10)
def _(c, i):
    """The head of the ember worm looks up: 0 shut, 1 open, 2 dizzy."""
    c.rrect(-13, -28, 26, 28, ink[2], 6).rect(-9, -28, 12, 2, ink[4]).rect(-13, -8, 26, 2, G_ORANGE).rect(-13, -16, 26, 2, G_RED)
    for x in (-8, 5):
        if i == 2:
            c.line(x, -23, x + 3, -20, grey[7]).line(x + 3, -23, x, -20, grey[7])
        else:
            c.rect(x, -23, 4, 4, G_YELLOW).rect(x + 1, -22, 2, 2, ink[0])
    if i == 1:
        c.rrect(-7, -15, 14, 10, G_ORANGE, 2).rect(-5, -13, 10, 6, G_YELLOW)
        for x in (-6, -1, 4):
            c.rect(x, -16, 2, 3, grey[7]).rect(x, -7, 2, 3, grey[7])


@new("wormring", 26, 16)
def _(c):
    c.rrect(-12, -15, 24, 15, ink[2], 4).rect(-8, -15, 11, 2, ink[4]).rect(-12, -5, 24, 2, G_RED)


@new("clock", 52, 56, frames=3, tpf=10, light=[[0, -30, 70, 5, 120]])
def _(c, i):
    """The beat of the chip: a square body with a face without hands (the game turns them): 0 calm, 1 loud, 2 out of step."""
    d = (0, -2, 1)[i]
    c.rect(-13, -7, 5, 7, grey[3]).rect(8, -7, 5, 7, grey[3]).rect(-15, -2, 9, 2, grey[4]).rect(6, -2, 9, 2, grey[4])
    c.rrect(-21, -47 + d, 42, 41, ink[2], 3).rect(-19, -47 + d, 38, 2, ink[4]).frame(-21, -47 + d, 42, 41, indigo[2], 2)
    for k in range(6):  # legs of a chip on both sides
        c.rect(-25, -43 + k * 6 + d, 4, 3, gold[4]).rect(21, -43 + k * 6 + d, 4, 3, gold[4])
    c.disc(0, -27 + d, 15, indigo[3]).disc(0, -27 + d, 13, (grey[7], G_WHITE, grey[5])[i])
    for a in range(12):
        u, v = math.sin(a * math.tau / 12), -math.cos(a * math.tau / 12)
        c.rect(round(u * 11) - (a % 3 == 0), round(v * 11) - 27 + d - (a % 3 == 0), 1 + (a % 3 == 0), 1 + (a % 3 == 0), ink[1])
    if i == 2:
        c.line(-14, -38 + d, -4, -28 + d, ink[1]).line(-4, -28 + d, -8, -18 + d, ink[1])
