"""The particle tank (sheet "tank", names g_...): the materials on the shelf, the tools, the posters behind the glass, the room around it.
Materials are 11 pixels wide and high and are drawn twice as large. Flat and coarse."""
from px import *
from pix import grid

S = Sheet("tank")


def new(name, w, h, frames=1, tpf=8, at=None, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h)
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("g_" + name, fs, at=at or (w // 2, h // 2), tpf=tpf, **meta)
        return f
    return do


def rows(name, *text, **kw):
    l = [grid(t.strip("\n").split("\n"), "g_" + name) for t in text]
    kw.setdefault("at", (l[0].w // 2, l[0].h // 2))
    S.add("g_" + name, l, **kw)


# ---- the shelf: loose things stand in jars
def jar(name, main, second, top=None, level=5, dots=((3, 7), (6, 6), (5, 9), (8, 8), (2, 9)), back=None):
    c = Canvas(11, 12)
    c.rect(3, 0, 5, 2, wood[4]).rect(3, 1, 5, 1, wood[3])
    c.rrect(0, 2, 11, 10, sea[6], 1).rect(1, 3, 9, 8, back or sea[2])
    c.rect(1, level, 9, 11 - level, main)
    if top:
        c.rect(1, level, 9, 1, top)
    for x, y in dots:
        if y > level:
            c.rect(x, y, 1, 1, second)
    c.rect(1, 3, 1, 3, sea[7])
    S.add("g_" + name, [c], at=(5, 6))


def pile(name, main, second, **kw):
    """grains lie a little higher in the middle"""
    c = Canvas(11, 12)
    c.rect(3, 0, 5, 2, wood[4]).rect(3, 1, 5, 1, wood[3])
    c.rrect(0, 2, 11, 10, sea[6], 1).rect(1, 3, 9, 8, sea[2])
    c.rect(1, 7, 9, 4, main).rect(2, 6, 7, 1, main).rect(4, 5, 4, 1, main)
    for x, y in ((3, 7), (6, 6), (5, 9), (8, 8), (2, 9), (7, 10)):
        c.rect(x, y, 1, 1, second)
    c.rect(1, 3, 1, 3, sea[7])
    S.add("g_" + name, [c], at=(5, 6))


pile("sand", sand[4], sand[2])
pile("earth", earth[3], earth[1])
pile("salt", grey[7], grey[5])
pile("snow", blue[7], blue[6])
pile("crumbs", gold[3], wood[4])
pile("powder", grey[3], ink[2])
jar("water", water[3], water[4], water[5])
jar("oil", gold[3], gold[4], gold[5])
jar("acid", green[5], green[7], green[7])
jar("lava", orange[3], gold[4], gold[5])
jar("coffee", wood[2], wood[3], wood[5])
jar("gas", mint[1], mint[2], None, 3, ((3, 5), (6, 4), (5, 8), (8, 7), (2, 9)))


def block(name, main, light, low, mark):
    c = Canvas(11, 11)
    c.rect(0, 0, 11, 11, main).rect(0, 0, 11, 1, light).rect(0, 10, 11, 1, low)
    mark(c)
    S.add("g_" + name, [c], at=(5, 5))


def bricks(c):
    for y in (3, 7):
        c.rect(0, y, 11, 1, brick[0])
    c.rect(5, 0, 1, 3, brick[0]).rect(2, 4, 1, 3, brick[0]).rect(8, 4, 1, 3, brick[0]).rect(5, 8, 1, 3, brick[0])


def planks(c):
    c.rect(0, 3, 11, 1, wood[2]).rect(0, 7, 11, 1, wood[2]).rect(7, 1, 2, 1, wood[3]).rect(2, 5, 3, 1, wood[3]).rect(6, 9, 2, 1, wood[3])


def plate(c):
    for x, y in ((1, 1), (9, 1), (1, 9), (9, 9)):
        c.rect(x, y, 1, 1, stone[2])
    c.rect(4, 3, 3, 5, stone[3])


def pane(c):
    c.rect(1, 1, 9, 9, sea[5]).line(2, 6, 6, 2, sea[7]).line(3, 8, 8, 3, sea[7])


def cold(c):
    c.line(2, 5, 5, 2, blue[7]).rect(6, 6, 3, 3, blue[7]).rect(2, 8, 2, 1, blue[5]).rect(8, 2, 1, 2, blue[5])


block("wall", brick[2], brick[3], brick[1], bricks)
block("wood", wood[4], wood[5], wood[3], planks)
block("metal", stone[4], stone[5], stone[2], plate)
block("glass", sea[6], sea[7], sea[4], pane)
block("ice", blue[6], blue[7], blue[5], cold)

rows("fire", """
....@......
....@@.....
...@@@..@..
.@.@+@@.@@.
.@@@+++@@@.
.@@+++++@@.
@@++^^++@@.
@@+^^^^+@@.
.@+^^^^+@..
..@+^^+@...
...@@@@....""", """
......@....
.....@@....
..@..@@@...
.@@.@@+@.@.
.@@@+++@@@.
.@@+++++@@.
.@@++^^++@@
.@@+^^^^+@@
..@+^^^^+@.
...@+^^+@..
....@@@@...""", tpf=12)

rows("spark", """
......+^...
.....+^....
....+^.....
...+^......
..+^^^^....
.+^^^^+....
....^+.....
...^+......
..^+.......
.^+........
.+.........""")

rows("seed", """
...........
...Y.......
..YYY......
..YyY..Y...
..YyY.YYY..
...Y..YyY..
......YyY..
.YY....Y...
YyyY..YY...
YyyY.YyyY..
.YY..YYY...""")

rows("firework", """
........y..
.......y.^.
......w..y.
....RRR....
....RRR....
...pppp....
...RRRR....
...RRRR....
...pppp....
...RRRR....
...RRRR....""")

rows("ant", """
...........
.WW........
...W.......
..WWW......
.WRRW.WW...
.WRRWWRRWW.
..WWWWRRRW.
...W.W.WWW.
..W..W..W..
.W...W...W.
...........""")

rows("fish", """
...........
...EEE.....
..EEEEE...E
.EkEEEEE.EE
.EEEEEEEEEE
UEEEEEyEEE.
.EEEEEEE.EE
..EEyEE...E
...UUU.....
...........""")

rows("glitch", """
&&&..~~~~..
&&&&&~~....
...&&&.*...
.~~..&&&&&.
.~~~~&&...*
**...%%%%..
.***&%%....
...&&&&.~~~
&&&....~~~.
.&&..**....
....***....""", """
..&&&.~~~~.
&&&&~~.....
..&&&&.*...
~~...&&&&..
.~~~&&....*
.**..%%%%..
***.&%%....
..&&&&..~~~
&&&...~~~..
.&&.**.....
...***.....""", tpf=14)

rows("battery", """
....444....
..YYYYYYY..
..YYYYYYY..
..YYYkYYY..
..YYkkkYY..
..YYYkYYY..
..YYYYYYY..
..kkkkkkk..
..kkpppkk..
..kkkkkkk..
..kkkkkkk..""")

rows("lamp", """
...yyyyy...
..yyyyyyy..
.yyypyyyyy.
.yypyyyyyy.
.yyyyyyyyy.
..yyyoyyy..
...yyoyy...
....yoy....
....444....
....333....
....444....""", light=[[0, 0, 12, 2, 60]])

rows("spring", """
.....8.....
....898....
..8..8..8..
.89..8..98.
..8.898.8..
.....8.....
.444444444.
4333333333.
.3k88888k3.
..3388833..
...33333...""")

rows("drain", """
...lllll...
..lgggggl..
.lgklllkgl.
lgklkkklkgl
lglkkKkklgl
lglkKKKklgl
lglkkKkklgl
lgklkkklkgl
.lgklllkgl.
..lgggggl..
...lllll...""")


# ---- the tools
def arrow(c, k, x, y, col, low):
    """one that points down, turned by k quarters"""
    for j, w in enumerate((3, 3, 3, 3, 9, 7, 5, 3, 1)):
        for i in range(w):
            px_, py = i - w // 2, j - 4
            for _ in range(k):
                px_, py = -py, px_
            c.rect(x + px_, y + py, 1, 1, col)


@new("pull", 12, 12, 5, tpf=1 << 20)
def _(c, i):
    if i < 4:
        arrow(c, i, 6, 6, grey[7], grey[4])
    else:  # nowhere
        c.ring(6, 6, 5, grey[7]).rect(5, 5, 3, 3, grey[7])


@new("wind", 12, 12, 4, tpf=1 << 20)
def _(c, i):
    lines = ((3, (0, 8), (8, 1)), (6, (0, 10), (10, 4)), (9, (0, 6), (6, 11)))
    for k, (y, (a, b), (hx, hy)) in enumerate(lines):
        col = grey[7] if k < i else grey[3]
        c.rect(a, y, b - a + 1, 1, col)
        d = -1 if hy < y else 1
        c.rect(b + 1, y + d, 1, 1, col).rect(b, y + 2 * d, 1, 1, col).rect(b - 1, y + 2 * d, 1, 1, col)


@new("speed", 12, 12, 3, tpf=1 << 20)
def _(c, i):
    if i == 0:
        c.rect(2, 2, 3, 8, gold[4]).rect(7, 2, 3, 8, gold[4])
    elif i == 1:
        for j in range(9):
            c.rect(3, 1 + j, 1 + 2 * min(j, 8 - j) * 3 // 4, 1, grey[7])
    else:
        for x in (1, 6):
            for j in range(9):
                c.rect(x, 1 + j, 1 + min(j, 8 - j), 1, grey[7])


@new("brush", 12, 12, 4, tpf=1 << 20)
def _(c, i):
    r = (0, 1, 3, 5)[i]
    if r == 0:
        c.rect(5, 5, 2, 2, grey[7])
    elif r == 1:
        c.rect(4, 4, 4, 4, grey[7])
    else:
        c.disc(6, 6, r, grey[7])


@new("empty", 12, 12)
def _(c):  # a tank with nothing in it
    c.rect(0, 1, 1, 10, grey[7]).rect(11, 1, 1, 10, grey[7]).rect(0, 10, 12, 1, grey[7]).rect(3, 4, 1, 3, sea[6]).rect(4, 3, 1, 1, sea[6])
    c.rect(7, 5, 3, 1, gold[4]).rect(8, 4, 1, 3, gold[4])


@new("frame", 12, 12)
def _(c):  # a picture in a frame
    c.rect(0, 1, 12, 10, gold[3]).rect(1, 2, 10, 8, blue[6]).disc(8, 4, 1, gold[5]).rect(1, 7, 10, 3, green[4]).rect(2, 6, 4, 1, green[4]).rect(3, 5, 2, 1, green[4])


@new("dive", 12, 12)
def _(c):  # he himself, up to his chest in it
    c.rect(2, 1, 8, 7, crab[3]).rect(0, 4, 12, 2, crab[3]).rect(3, 3, 1, 2, ink[1]).rect(8, 3, 1, 2, ink[1])
    c.rect(0, 8, 12, 4, water[3]).rect(0, 8, 3, 1, water[5]).rect(5, 8, 3, 1, water[5]).rect(10, 8, 2, 1, water[5])


rows("undo", """
............
...6........
..66........
.66666666...
666666666 6.
.66.....666.
..6......66.
.........66.
........666.
...6666666..
...666666...
............""".replace(" ", "6"))


@new("again", 12, 12)
def _(c):  # from the beginning
    c.ring(6, 6, 5, grey[7]).rect(7, 0, 5, 5, 0).rect(6, 0, 2, 1, grey[7])
    c.rect(8, 0, 1, 5, grey[7]).rect(9, 1, 1, 3, grey[7]).rect(10, 2, 1, 1, grey[7])


@new("flask", 12, 12)
def _(c):  # an experiment
    c.rect(4, 0, 4, 1, grey[7]).rect(5, 1, 2, 4, sea[6])
    for j in range(6):
        c.rect(4 - (j + 1) // 2 - 1, 5 + j, 6 + 2 * ((j + 1) // 2), 1, sea[6] if j < 2 else mint[2])
    c.rect(1, 11, 10, 1, mint[1]).rect(4, 8, 1, 1, mint[4]).rect(7, 9, 1, 1, mint[4])


@new("door", 12, 12)
def _(c):
    c.rect(1, 0, 8, 12, grey[7]).rect(2, 1, 6, 11, wood[2]).rect(2, 1, 4, 11, wood[4]).rect(4, 6, 1, 2, gold[5])
    c.rect(8, 5, 4, 2, grey[7]).rect(10, 4, 1, 4, grey[7])


# ---- what lives in there, and what has been built in
rows("fishy", """
.EE..
EkEEE
.EE..""", """
.EE.E
EkEE.
.EE.E""", tpf=9)

rows("anty", """
W.W.
WRRr
W.W.""", """
.W.W
WRRr
.W.W""", tpf=7)

rows("bat7", """
YYYYYYY
YYYkYYY
YYkkkYY
YYYkYYY
YYYYYYY
kkkpkkk
kkkkkkk""", """
yyyyyyy
yyykyyy
yykkkyy
yyykyyy
yyyyyyy
kkkpkkk
kkkkkkk""", tpf=1 << 20)

rows("lamp7", """
.sssss.
ssssscs
ssssscs
sstttss
.ststs.
.33333.
..444..""", """
.^^^^^.
^^^^^!^
^^^^^!^
^^+++^^
.^+^+^.
.33333.
..444..""".replace("!", "="), tpf=1 << 20)


# ---- the posters behind the glass: calm, dark, three or four neighbouring shades
W, H = 240, 144


@new("back0", W, H, at=(0, 0))
def _(c):  # hills in the moonlight
    c.rect(0, 0, W, H, blue[1])
    c.disc(182, 34, 15, blue[3]).disc(176, 31, 12, blue[1])
    for x, y in ((22, 18), (60, 34), (96, 14), (130, 42), (214, 62), (38, 58), (150, 20), (226, 16)):
        c.rect(x, y, 2, 2, blue[3])
    c.disc(40, 176, 96, sea[1], ry=86).disc(186, 190, 110, sea[1], ry=92)
    c.disc(120, 214, 130, blue[0], ry=98)


@new("back1", W, H, at=(0, 0))
def _(c):  # mountains: a cold one and a hot one
    c.rect(0, 0, W, H, purple[0])
    c.poly([(-10, 144), (62, 36), (134, 144)], indigo[0]).poly([(44, 63), (62, 36), (80, 63), (70, 58), (62, 66), (54, 58)], blue[3])
    c.poly([(104, 144), (168, 62), (186, 62), (250, 144)], ink[2]).poly([(166, 65), (168, 62), (186, 62), (188, 65), (180, 72), (176, 66), (172, 76)], red[1])
    for k, (x, y, r) in enumerate(((178, 46, 7), (186, 34, 9), (198, 20, 11), (214, 8, 13))):
        c.disc(x, y, r, purple[1])


@new("back2", W, H, at=(0, 0))
def _(c):  # a town at night, seen from the roofs
    c.rect(0, 0, W, H, indigo[0])
    for x, y, w in ((0, 62, 26), (30, 40, 22), (56, 70, 30), (90, 50, 20), (114, 30, 24), (142, 64, 28), (174, 44, 20), (198, 74, 24), (226, 54, 20)):
        c.rect(x, y, w, H - y, blue[0])
        for j in range(y + 6, H, 12):
            for i in range(x + 4, x + w - 4, 8):
                if (i * 7 + j * 13) % 11 < 3:
                    c.rect(i, j, 3, 4, indigo[1])
    c.rect(124, 14, 2, 16, blue[0]).rect(184, 32, 2, 12, blue[0])
    c.rect(0, 118, W, 26, ink[1])


@new("back3", W, H, at=(0, 0))
def _(c):  # leaves of a wood
    c.rect(0, 0, W, H, green[1])
    for x, y, r in ((20, 10, 34), (76, -6, 30), (140, 2, 36), (204, -4, 34), (236, 22, 26)):
        c.disc(x, y, r, pine[0], ry=r * 3 // 4)
    for x, w in ((44, 9), (112, 7), (176, 11), (222, 6)):
        c.rect(x, 0, w, H, pine[0])
    for x, y, r in ((0, 150, 34), (54, 156, 38), (118, 152, 34), (172, 158, 40), (232, 150, 34)):
        c.disc(x, y, r, green[0], ry=r * 2 // 3)


@new("back4", W, H, at=(0, 0))
def _(c):  # where nothing is quite as usual
    c.rect(0, 0, W, H, ink[1])
    for x, y in ((12, 20), (34, 76), (58, 12), (84, 110), (104, 30), (128, 128), (150, 14), (206, 28), (222, 96), (190, 122), (18, 122), (70, 56)):
        c.rect(x, y, 2, 2, purple[2])
    for x, y in ((46, 40), (118, 70), (230, 60), (92, 84), (8, 52), (160, 112)):
        c.rect(x, y, 1, 1, purple[4])
    c.disc(168, 60, 25, purple[1]).disc(162, 54, 19, purple[2]).disc(158, 50, 13, purple[2])
    for x in range(-42, 43):
        y = -x * 10 // 42
        if abs(x) > 24 or y > 0 or True:
            c.rect(168 + x, 60 + y + (3 if abs(x) < 34 else 1), 1, 2, purple[3])


# ---- the room: the tank stands on a chest of drawers, at the right a shelf. The inside of the tank is left out.
def room(c, shelf):
    c.rect(0, 0, 320, 180, purple[1])
    for x in range(0, 256, 16):
        c.rect(x, 0, 8, 28, purple[0])
    c.rect(0, 24, 252, 4, purple[0])
    # the tank
    c.rect(2, 27, 248, 151, stone[1]).rect(2, 27, 248, 2, stone[4]).rect(2, 29, 248, 1, stone[2])
    c.rect(3, 30, 2, 144, stone[2]).rect(247, 30, 2, 144, stone[2])
    for x in (2, 246):
        c.rect(x, 27, 4, 5, stone[3]).rect(x, 172, 4, 6, stone[3])
    c.rect(0, 178, 252, 2, wood[2])
    # the shelf
    c.rect(252, 0, 68, 180, wood[2]).rect(252, 0, 2, 180, wood[1]).rect(318, 0, 2, 180, wood[1]).rect(252, 0, 68, 3, wood[3])
    if shelf:
        for r in range(10):
            y = 5 + r * 13 if r < 7 else 128 + (r - 7) * 15
            for k in range(4):
                h = 12 if r < 7 else 13
                c.rect(255 + k * 16, y, 14, h, wood[1]).rect(255 + k * 16, y + h - 1, 14, 1, wood[3])
        c.rect(255, 98, 62, 28, wood[1]).rect(255, 97, 62, 28, wood[8]).rect(255, 123, 62, 2, wood[7])
    else:  # a board for notes, and one row for the tools
        c.rect(254, 4, 64, 148, gold[1])
        for x, y in ((262, 80), (300, 92), (276, 118), (308, 134), (258, 140), (290, 146)):
            c.rect(x, y, 4, 2, gold[0])
        c.rect(256, 8, 61, 78, wood[1]).rect(255, 7, 61, 78, wood[8]).rect(255, 83, 61, 2, wood[7]).disc(285, 8, 2, red[4])
        for k in range(4):
            c.rect(255 + k * 16, 159, 14, 14, wood[1]).rect(255 + k * 16, 172, 14, 1, wood[3])
    c.rect(6, 30, 240, 144, 0)


@new("room", 320, 180, 2, tpf=1 << 20, at=(0, 0))
def _(c, i):
    room(c, i == 0)
