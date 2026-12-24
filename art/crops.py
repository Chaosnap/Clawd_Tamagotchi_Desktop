"""Plants of the fields (sheet "crops", names p_...): five frames, seeds, sprout, young, grown, ripe. One bed is 16 x 16 pixels;
anchor: middle of the lower edge of the bed. Tall plants reach over the bed behind."""
from px import *

S = Sheet("crops")
KINDS = {}


def kind(f):
    KINDS[f.__name__] = f
    return f


def crop(name, how, a, b, g=green, k=4, **kw):
    fs = []
    for stage in range(5):
        c = Canvas(24, 34, 0, (12, 32))
        if stage == 0:
            for x, y in ((-4, -7), (2, -9), (-1, -4), (4, -5)):
                c.rect(x, y, 2, 1, wood[6])
        elif stage == 1:
            for x in (-4, 3):
                c.rect(x, -8, 1, 4, g[k - 1]).rect(x - 2, -9, 2, 1, g[k]).rect(x + 1, -10, 2, 2, g[k + 1])
        else:
            KINDS[how](c, stage, a, b, g, k, **kw)
        fs.append(c)
    S.add("p_" + name, fs, tpf=1, sway=1)


@kind
def root(c, s, a, b, g, k, long=False):
    for x in (-4, 3) if s < 4 else (-4, 4):
        h = (0, 0, 5, 8, 9)[s]
        for d in (-3, -1, 1, 3):
            c.line(x, -5, x + d, -5 - h + abs(d), g[k if d < 0 else k - 1])
            c.rect(x + d - 1, -6 - h + abs(d), 2, 2, g[k + 1 if d < 0 else k])
        if s == 4:
            c.rect(x - 2, -6, 5, 4, a).rect(x + 1, -5, 2, 3, b).rect(x - 1, -7, 3, 1, a)


@kind
def head(c, s, a, b, g, k):
    r = (0, 0, 4, 6, 7)[s]
    c.disc(0, -6, r, g[k - 1], r * .75).disc(-1, -7, r - 1, g[k], r * .6)
    for x in range(-r + 1, r, 3):
        c.rect(x, -4 + (x % 2), 2, 1, g[k - 1])
    if s > 2:
        c.disc(0, -8, r - 3, a, r * .4).rect(-1, -8, 3, 1, b)
    if s == 4:
        c.rect(-r, -5, 2, 3, g[k + 1]).rect(r - 1, -6, 2, 3, g[k])


@kind
def bush(c, s, a, b, g, k, n=6):
    """A low round bush: flat shades, leaves at its edge, fruit all over it."""
    rows = {2: (4, 8, 10, 8), 3: (4, 8, 12, 12, 14, 14, 12, 10), 4: (6, 10, 14, 14, 16, 18, 18, 16, 16, 12)}[s]
    h = len(rows)
    for i, w in enumerate(rows):
        y = i - h
        c.rect(-w // 2, y, w, 1, g[k - 1] if i > h * .7 else g[k])
        if i < h * .55:
            c.rect(-w // 2, y, max(2, w * 5 // 9 - i), 1, g[k + 1])
    for i, (x, y) in enumerate(((-5, -4), (2, -6), (-2, -2), (5, -4), (-1, -8), (3, -3), (-7, -5), (6, -7))):  # single leaves
        if y > -h + 1 and abs(x) < rows[y] // 2 - 1:
            c.rect(x, y, 2, 1, g[k + (1 if i % 2 else -1)])
    if s == 3:
        for x, y in ((-4, -6), (1, -8), (4, -4)):
            c.rect(x, y, 2, 1, grey[7])
    if s == 4:
        for x, y in ((-6, -5), (-2, -9), (1, -5), (5, -7), (-3, -3), (4, -3))[:n]:
            c.rect(x, y, 2, 2, a).set(x + 1, y + 1, b)


@kind
def vine(c, s, a, b, g, k, stripe=None):
    for x, y in ((-6, -5), (5, -7), (-2, -9), (4, -3))[:s + 1]:
        c.rect(x - 2, y - 1, 5, 3, g[k]).rect(x - 1, y - 2, 3, 1, g[k + 1]).rect(x - 1, y + 2, 3, 1, g[k - 1])
    c.line(-6, -4, 5, -6, g[k - 1])
    if s == 3:
        c.rect(-2, -6, 4, 4, g[k + 1]).rect(1, -5, 1, 3, g[k - 1])
    if s == 4:
        c.disc(0, -6, 7, b, 5).disc(-1, -7, 6, a, 4)
        for x in (-4, 0, 4):
            c.line(x, -11 + abs(x) // 2, x + (x > 0) - (x < 0), -2, stripe or b)
        c.rect(0, -13, 1, 2, g[k - 1]).rect(5, -10, 4, 3, g[k])


@kind
def stake(c, s, a, b, g, k, fruit=(2, 3)):
    c.rect(-5, -22, 1, 21, wood[4]).rect(5, -22, 1, 21, wood[3]).rect(-5, -18, 11, 1, wood[4])
    h = (0, 0, 8, 17, 20)[s]
    for i, y in enumerate(range(-3, -h, -3)):
        for x in (-5, 0, 5):
            q = (i + x) % 3 - 1
            c.rect(x + q - 1, y - 2, 4, 3, g[k - (i + x) % 2]).rect(x + q - 1, y - 2, 2, 1, g[k + 1])
    if s == 3:
        for x, y in ((-4, -12), (2, -9), (4, -15)):
            c.rect(x, y, 2, 1, gold[5])
    if s == 4:
        for x, y in ((-6, -14), (-2, -9), (2, -16), (5, -11), (-4, -5), (3, -5)):
            c.rect(x, y, *fruit, a).set(x + fruit[0] - 1, y + fruit[1] - 1, b)


@kind
def stalk(c, s, a, b, g, k, n=3, ear=(3, 5)):
    h = (0, 0, 9, 18, 20)[s]
    for i in range(n):
        x = round((i - (n - 1) / 2) * (12 / n))
        c.rect(x, -h, 1, h - 2, g[k - 1] if s < 4 or a not in gold else a)
        for y in range(-h + 3, -4, 5):
            c.line(x, y + 2, x + (3 if (y + i) % 2 else -3), y - 1, g[k])
        if s >= 3:
            c.rect(x - ear[0] // 2, -h - ear[1] + 2, *ear, a if s == 4 else g[k + 1]).rect(x + ear[0] // 2, -h - ear[1] + 3, 1, ear[1] - 1, b if s == 4 else g[k])


@kind
def corn(c, s, a, b, g, k):
    h = (0, 0, 10, 22, 26)[s]
    for x in (-4, 4):
        c.rect(x, -h, 2, h - 2, g[k - 1])
        for y in range(-h + 3, -5, 6):
            c.line(x, y + 3, x - 4, y - 1, g[k], 2).line(x + 1, y + 1, x + 5, y - 3, g[k + 1], 2)
        if s >= 3:
            c.rect(x - 1, -h - 3, 1, 4, wood[5]).rect(x + 1, -h - 4, 1, 5, wood[5]).rect(x + 3, -h - 2, 1, 3, wood[5])
        if s == 4:
            c.rect(x + 1, -15, 3, 6, a).rect(x + 3, -14, 1, 5, b).rect(x, -11, 2, 4, g[k])


@kind
def flower(c, s, a, b, g, k, big=False):
    if big:
        h = (0, 0, 9, 19, 22)[s]
        c.rect(0, -h, 1, h - 2, g[k - 1])
        for y in (-h // 3, -h * 2 // 3):
            c.rect(-4, y, 4, 2, g[k]).rect(1, y - 2, 4, 2, g[k])
        if s == 3:
            c.disc(0, -h, 3, g[k + 1])
        if s == 4:
            c.disc(0, -h, 6, a).disc(0, -h, 3, b)
        return
    h = (0, 0, 5, 8, 9)[s]
    for x, d in ((-5, 0), (0, 2), (5, 1)):
        c.rect(x, -h - d, 1, h + d - 2, g[k - 1]).rect(x - 2, -6, 2, 2, g[k]).rect(x + 1, -7, 2, 2, g[k])
        if s >= 3:
            c.rect(x - 1, -h - d - 3, 3, 4, a if s == 4 else g[k + 1])
        if s == 4:
            c.rect(x - 2, -h - d - 3, 1, 3, a).rect(x + 2, -h - d - 3, 1, 3, b).set(x, -h - d - 3, b)


@kind
def chipbud(c, s, a, b, g, k):
    h = (0, 0, 6, 11, 12)[s]
    c.rect(0, -h, 1, h - 2, stone[4]).rect(-3, -h + 3, 3, 1, stone[4]).rect(1, -h + 5, 3, 1, stone[4]).rect(-4, -h + 2, 2, 2, gold[3]).rect(4, -h + 4, 2, 2, gold[3])
    if s >= 3:
        c.rect(-4, -h - 7, 9, 7, ink[2]).rect(-3, -h - 6, 7, 5, ink[3])
        for x in (-3, 0, 3):
            c.rect(x, -h - 8, 1, 1, gold[4]).rect(x, -h, 1, 1, gold[4])
        c.rect(-1, -h - 5, 3, 3, a if s == 4 else stone[3])


for n, how, a, b, kw in (
        ("radish", "root", red[4], red[3], {}), ("potato", "bush", wood[5], wood[4], dict(n=0)), ("strawberry", "bush", red[3], red[2], {}), ("cabbage", "head", green[6], green[7], {}), ("pea", "stake", green[6], green[5], dict(fruit=(2, 4))),
        ("garlic", "root", wood[8], wood[6], {}), ("tulip", "flower", red[4], red[3], {}), ("tea", "bush", green[6], green[5], {}),
        ("tomato", "stake", red[4], red[3], dict(fruit=(3, 3))), ("corn", "corn", gold[4], gold[3], {}), ("watermelon", "vine", green[4], green[2], dict(stripe=green[2])), ("chili", "bush", red[4], red[3], {}), ("blueberry", "bush", blue[4], blue[2], {}),
        ("sunflower", "flower", gold[4], wood[2], dict(big=True)), ("eggplant", "stake", purple[3], purple[1], dict(fruit=(3, 5))), ("cucumber", "stake", green[5], green[3], dict(fruit=(2, 5))), ("rice", "stalk", gold[4], gold[3], dict(n=4, ear=(2, 4))),
        ("pumpkin", "vine", orange[3], orange[2], {}), ("carrot", "root", orange[3], orange[2], {}), ("sweetpotato", "root", red[3], red[1], {}), ("grape", "stake", purple[4], purple[2], dict(fruit=(3, 5))), ("wheat", "stalk", gold[4], gold[3], dict(n=5, ear=(3, 6))),
        ("soybean", "stake", green[6], green[4], dict(fruit=(2, 3))), ("napa", "head", green[7], grey[7], {}), ("daikon", "root", grey[7], grey[5], {}), ("leek", "stalk", green[5], green[4], dict(n=4, ear=(3, 7))), ("frostberry", "bush", sea[6], sea[5], {}),
        ("coffeebean", "bush", red[3], red[2], {}), ("siliconbud", "chipbud", G_CYAN, G_CYAN, {}), ("starfruit", "stake", gold[5], gold[4], dict(fruit=(4, 4)))):
    crop(n, how, a, b, **kw)
c = Canvas(24, 24, 0, (12, 22))
c.line(-3, -3, -4, -9, wood[4]).line(2, -3, 3, -8, wood[4]).rect(-6, -10, 3, 1, wood[5]).rect(3, -9, 3, 1, wood[5]).rect(-1, -4, 3, 1, wood[4])
S.add("p_dead", c)
c = Canvas(24, 14, 0, (12, 12))
c.rect(-4, -8, 3, 2, green[4]).rect(2, -6, 2, 3, green[5]).rect(-1, -5, 2, 2, green[3]).rect(5, -9, 1, 3, green[4])
S.add("p_weed", c)
