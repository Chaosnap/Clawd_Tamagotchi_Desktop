"""Clawd's eyes, mouths and the signs on his face.

Eyes (sheet "eyes", e_*): the picture of his left eye, the game mirrors it for the right one. An open eye is a block of 4 x 4 pixels; in the
drawings below it covers columns and rows 3..6 of 10 x 10. Names with _r are for the right eye alone and are not mirrored.
Mouths (m_*) have their origin in the middle of the face, 19 pixels above the ground; signs (x_*) use the coordinates of the body."""
from px import *

EYES, MOUTHS, SIGNS = Sheet("eyes"), Sheet("mouths"), Sheet("signs")
K = {"#": ink[1], "o": ink[3], "w": grey[7], "g": grey[5], "r": red[4], "p": pink[3], "P": pink[5], "y": gold[5], "Y": gold[3], "O": orange[3], "b": blue[4], "B": sea[6], "c": glow[5], "G": glow[4], "R": glow[0], "V": glow[7], "K": glow[8],
     "l": crab[2], "h": crab[5], "s": crab[1], "m": mint[2], "n": green[4], "e": wood[3], "f": wood[8], "W": glow[9], "a": sea[4], "u": purple[3]}


def eye(name, *frames, tpf=8, **meta):
    fs = []
    for f in frames:
        rows = f.strip("|").split("|")
        c = Canvas(16, 16, 0, (3, 6))
        c.art(-3, -(len(rows) - 4) // 2 if len(rows) != 10 else -3, rows, K)
        fs.append(c)
    EYES.add("e_" + name, fs, tpf=tpf, **meta)


# rows are given from the top; a picture of 4 rows covers the block exactly, others are centred on it (10 rows: from 3 above it)
eye("open", "...####|...####|...####|...####")
eye("blink", "|.......|.......|.......|...####|.......|".strip("|") + "|.......")
eye("half", ".......|.......|...####|...####")
eye("sleep", ".......|.......|.......|.......|..#....#|...####.")
eye("happy", "....##..|...####.|..##..##|..#....#")
eye("smile", ".......|..#....#|..##..##|...####.")
eye("wide", "..######|..#ww###|..#ww###|..######|..######|..######")
eye("tiny", "........|....##..|....##..|........")
eye("dot", "........|....#...|........|........")
eye("shine", "...####..|..######.|.##ww####|.##ww####|.########|.#####ww#|..####ww.|...####..")
eye("tearful", "...####..|..######.|.##ww####|.##ww####|.########|.#BBB#ww#|..BBBBBB.|...BBBB..")
eye("star", "....y.....|....y.....|...yyy....|yyyyyyyyy.|.yyyyyyy..|..yyyyy...|..yyyyy...|.yyy.yyy..|.yy...yy..|..........")
eye("heart", "..rr..rr.|.rprrrrrr|.rprrrrrr|.rrrrrrrr|..rrrrrr.|...rrrr..|....rr...")
eye("heart2", ".........|..pp.pp..|..ppppp..|..ppppp..|...ppp...|....p....|.........")
eye("dizzy", "..#####..|.#.....#.|.#.###.#.|.#.#.#.#.|.#.#...#.|.#.####..|.#.......|..#####..", ".#######.|.#.....#.|.#.###.#.|.#.#.#.#.|.#...#.#.|..####.#.|.......#.|..#####..", tpf=10)
eye("cross", ".#.....#|.##...##|..##.##.|...###..|...###..|..##.##.|.##...##|.#.....#")
eye("squeeze", ".##.....|..###...|....###.|......##|....###.|..###...|.##.....")
eye("angry", "..#.....|..###...|...####.|...#####|...####.|....##..")
eye("furious", ".##.....|..###...|...####.|...RR###|...RR##.|....##..")
eye("sad", "......#.|....###.|...####.|..#####.|...####.|...####.")
eye("weep", ".......|.......|.......|..######|...B..B.|...B..B.|...B..B.|...B..B.", ".......|.......|.......|..######|...BB.B.|...B..B.|...B.BB.|...B..B.", tpf=8)
eye("sly", "........|..######|..######|....####|....####")
eye("side", "........|.........|.....####|.....####|.....####|.....####")
eye("roll", "...####.|...####.|...oooo.|........|........")
eye("ring", "..#####..|.##www##.|.#wwwww#.|.#wwwww#.|.#wwwww#.|.##www##.|..#####..")
eye("shock", "..#####..|.#wwwww#.|.#wwwww#.|.#ww#ww#.|.#wwwww#.|.#wwwww#.|..#####..")
eye("blank", "..######|..#wwww#|..#wwww#|..#wwww#|..#wwww#|..######")
eye("hollow", "..oooooo|..o....o|..o....o|..o....o|..o....o|..oooooo")
eye("coin", "...yyyy..|..yYYYYy.|.yYyYYYYy|.yYyYYYYy|.yYyYYYYy|.yYYYYYYy|..yYYYYy.|...yyyy..")
eye("money", "....#....|..#####..|..#.#....|..#####..|....#.#..|..#####..|....#....", same=1)
eye("fire", "....R....|...RR.R..|..RRRRR..|..ROROR..|.RROOORR.|.RRyyyRR.|..RyWyR..|...RRR...", "..R...R..|...R.RR..|..RRRRR..|.RRORORR.|..ROOOR..|.RRyyyRR.|..RyWyR..|...RRR...", tpf=6)
eye("code", "..G...G..|.G.....G.|.G.....G.|G.......G|.G.....G.|.G.....G.|..G...G..")
eye("bits", ".G..GGG.|GG..G.G.|.G..G.G.|.G..G.G.|GGG.GGG.", ".GGG..G.|.G.G.GG.|.G.G..G.|.G.G..G.|.GGG.GGG", tpf=10)
eye("load", "...oo...|..o..#..|.o....#.|.o....#.|..o..#..|...oo...", "...oo...|..o..o..|.o....o.|.#....o.|..#..o..|...##...", "...##...|..#..o..|.#....o.|.o....o.|..o..o..|...oo...", tpf=8)
eye("query", "..####..|.##..##.|.....##.|....##..|....##..|........|....##..", same=1)
eye("bang", "....##..|....##..|....##..|....##..|....##..|........|....##..")
eye("dots", "........|........|........|.#..#..#|........", "........|........|.#......|....#..#|........", "........|........|....#...|.#.....#|........", "........|........|.......#|.#..#...|........", tpf=10)
eye("note", "....###.|....#.##|....#..#|....#...|..###...|..###...", same=1)
eye("zz", ".#####..|....##..|...##...|..##....|.#####..|........", same=1)
eye("cat", "..yyyyy..|.yyy#yyy.|.yyy#yyy.|.yyy#yyy.|.yyy#yyy.|..yyyyy..")
eye("laser", "...RRRR|..RRWWRR|..RWWWWR|..RRWWRR|...RRRR")
eye("robot", ".........|.........|.cccccccc|.cccccccc|.........|.........")
eye("scan", "cccccccc|cWWccccc|cWWccccc|cccccccc", "cccccccc|cccccWWc|cccccWWc|cccccccc", tpf=16)
eye("flower", "...pp...|...pp...|.ppyypp.|.ppyypp.|...pp...|...pp...")
eye("snow", "...B...|.B.B.B.|..BBB..|BBBwBBB|..BBB..|.B.B.B.|...B...")
eye("sparkle", "....W....|....W....|...WWW...|.WWWWWWW.|...WWW...|....W....|....W....", ".........|....W....|....W....|..WWWWW..|....W....|....W....|.........", tpf=12)
eye("moon", "...yyy...|..yy.....|.yyy.....|.yyy.....|..yy...y.|...yyyy..")
eye("skull", "..fffff..|.fffffff.|.f##f##f.|.f##f##f.|.fffffff.|..f.f.f..")
eye("rice", ".........|..wwwww..|.wwwwwww.|rrrrrrrrr|.rrrrrrr.|..rrrrr..|...rrr...")
eye("meat", "......ff.|..eeee.f.|.eeeeeef.|.eeeeee..|.eeeee...|f.eee....|ff.......")
eye("target", "...RRR...|..R...R..|.R..R..R.|.R.RRR.R.|.R..R..R.|..R...R..|...RRR...")
eye("glare", "..wwwwww|..wwwBBw|..wwBBww|..wBBwww|..BBwwww|..wwwwww")
eye("hypno", "..uuuuu..|.u.....u.|.u.uuu.u.|.u.u.u.u.|.u.uuu.u.|.u.....u.|..uuuuu..", ".........|..uuuuu..|..u...u..|..u.u.u..|..u...u..|..uuuuu..|.........", tpf=14)
eye("glitch", "..cc####|...####KK|.cc####.|...####K", "...####|cc.####.|...####KK|..c####.", "...####|...####|.KK###cc|...####", tpf=5)
eye("lash", ".#..#..#|..#.#.#.|..######|...####.|...####.|...####.")
eye("lashsmile", "........|........|..#....#|...####.|..#.#.#.|.#..#..#")
eye("clover", "..nn.nn..|.nnnnnnn.|.nnnnnnn.|..nnnnn..|.nnnnnnn.|.nnnnnnn.|..nn.nn..|....n....")
eye("gem", "..BBBBB..|.BwBBBaB.|.BBBBBaB.|..BBBaB..|...BaB...|....B....")
eye("bubble", "...BBB...|..Bw..B..|.Bw....B.|.B.....B.|..B...B..|...BBB...")
eye("fish", ".........|..OOOO.O.|.O#OOOOO.|.OOOOOOO.|..OOOO.O.|.........")
eye("coffee", "...g.g...|..g.g....|.fffffff.|.feeeefff|.feeeef.f|.ffffffff|..fffff..")
eye("bug", "..#...#..|...rrr...|..rr#rr..|.#r###r#.|..rr#rr..|.#rr#rr#.|...rrr...")
eye("sun", "....y....|.y.....y.|...yyy...|..yyyyy..|y.yyyyy.y|..yyyyy..|...yyy...|.y.....y.|....y....")
eye("rain", "....B....|...BB....|..BBBB...|.BBBBBB..|.BwBBBB..|.BBwBBB..|..BBBB...")
eye("equal", "........|..######|........|........|..######|........")
eye("caret", "...##...|..####..|.##..##.|........")
eye("up", "...####|...####|...####|...####|.......|.......|.......|.......")
eye("tired", "..######|........|...####.|...####.|...oooo.")
eye("soft", "...####.|..######|..##www#|..######|...####.")
eye("wince", "........|..##....|...####.|......##|...####.|..##....")
eye("pc", ".fffffff.|.f#####f.|.f#G#G#f.|.f#####f.|.f#GGG#f.|.fffffff.|...fff...|..fffff..")
eye("power", "....G....|..G.G.G..|.G..G..G.|.G.....G.|.G.....G.|..G...G..|...GGG...")
eye("lowbat", ".RRRRRR..|.R....R..|.RR...RR.|.RR...RR.|.R....R..|.RRRRRR..", ".RRRRRR..|.R....R..|.R....RR.|.R....RR.|.R....R..|.RRRRRR..", tpf=20)


def mouth(name, rows, ox, oy=0, *more, tpf=8):
    fs = []
    for f in (rows, *more):
        fs.append(Canvas(24, 20, 0, (12, 8)).art(ox, oy, f.split("|"), K))
    MOUTHS.add("m_" + name, fs, tpf=tpf)


mouth("smile", "#....#|.####.", -3)
mouth("grin", "########|#rrrrrr#|.#rPPr#.|..####..", -4)
mouth("laugh", "##########|#wwwwwwww#|#rrrrrrrr#|.#rrPPrr#.|..######..", -5)
mouth("o", ".##.|####|####|.##.", -2)
mouth("oh", ".####.|######|##rr##|#rrrr#|######|.####.", -3, -1)
mouth("flat", "######", -3, 1)
mouth("frown", ".####.|#....#", -3)
mouth("wavy", ".##...##.|#..#.#..#|....#....", -4)
mouth("cat", "#...##...#|.#.#..#.#.|..#....#..", -5)
mouth("tongue", "########|.#rrrr#.|..rPPr..|..rrrr..|...rr...", -4)
mouth("chew", "..####..|.######.", -4, 0, ".######.|..####..", "...##...|.######.", tpf=7)
mouth("teeth", "##########|#w#w#w#w##|#w#w#w#w##|##########", -5)
mouth("yawn", "..####..|.######.|##rrrr##|##rPPr##|#rrrrrr#|.######.", -4, -1)
mouth("drool", "#....#..|.####BB.|.....BB.|.....B..", -3)
mouth("kiss", "##.|..#|##.|..#|##.", -1, -1)
mouth("fang", "########|.w....w.|.w....w.", -4)
mouth("whistle", ".##|#rr#|.##", 2)
mouth("smirk", "......#|######.", -2)
mouth("pout", "..##..|.#..#.", -3)
mouth("bite", "########|.wwww...", -4)
mouth("sing", ".####.|#rrrr#|#rPPr#|.####.", -3, 0, "......|.####.|#rrrr#|.####.", tpf=12)
mouth("talk", "......|.####.|......", -3, 0, ".####.|######|.####.", "......|..##..|......", ".####.|#rrrr#|.####.", tpf=6)
mouth("melt", "#.#.#.#.|.#.#.#.#", -4)


def sign(name, frames=1, tpf=8):
    def deco(f):
        fs = []
        for i in range(frames):
            c = Canvas(96, 80, 0, (48, 64))
            f(c, i)
            fs.append(c)
        SIGNS.add("x_" + name, fs, tpf=tpf)
    return deco


@sign("blush")
def _(c, i):
    c.rect(-15, -23, 5, 2, pink[2]).rect(9, -23, 5, 2, pink[2])


@sign("flush")
def _(c, i):
    for x in (-15, 8):
        for k in range(3):
            c.line(x + k * 2 + 1, -24, x + k * 2, -21, pink[1])


@sign("sweat", 3, 14)
def _(c, i):
    y = -36 + i * 3
    c.rect(18, y, 2, 2, sea[6]).rect(17, y + 2, 4, 3, sea[6]).rect(17, y + 2, 1, 2, sea[7]).rect(18, y + 5, 2, 1, sea[4])


@sign("sweats", 2, 14)
def _(c, i):
    for x, y in ((-24, -34), (21, -36), (25, -28)):
        c.rect(x, y + i * 2, 2, 3, sea[6]).set(x, y + i * 2 - 1, sea[7])


@sign("anger", 2, 16)
def _(c, i):
    x, y, r = 14, -40, red[4] if i else red[5]
    c.rect(x + 2, y, 2, 4, r).rect(x, y + 2, 4, 2, r).rect(x + 6, y, 2, 4, r).rect(x + 6, y + 2, 4, 2, r).rect(x + 2, y + 6, 2, 4, r).rect(x, y + 6, 4, 2, r).rect(x + 6, y + 6, 2, 4, r).rect(x + 6, y + 6, 4, 2, r)


@sign("tears", 2, 8)
def _(c, i):
    for x in (-11, 9):
        c.rect(x, -24, 3, 14, sea[6]).rect(x + i, -23, 1, 12, sea[7]).rect(x - 1, -11, 5, 2, sea[6])


@sign("tear", 3, 12)
def _(c, i):
    c.rect(-12, -23 + i * 3, 2, 3, sea[6]).set(-12, -24 + i * 3, sea[7])


@sign("gloom", 2, 20)
def _(c, i):
    for k, x in enumerate(range(3, 16, 3)):
        c.rect(x, -31, 1, 5 + (k * 3 + i * 2) % 5, blue[3])


@sign("steam", 3, 8)
def _(c, i):
    for s in (-1, 1):
        for k in range(3):
            c.ball(s * (20 + k * 4 + i) - .5, -28 - k * 2, 2.6 + k * .6, 2.4 + k * .5, grey, 5, 7)


@sign("bump", 2, 20)
def _(c, i):
    c.ball(4, -35, 5, 5, pink, 2, 5).line(2, -36, 6, -34, wood[8], 2).line(2, -34, 6, -36, wood[8], 2)


@sign("plaster")
def _(c, i):
    c.line(6, -30, 13, -26, wood[6], 3).set(9, -28, wood[4]).set(10, -28, wood[4])


@sign("sparks", 2, 10)
def _(c, i):
    for k, (x, y) in enumerate(((-24, -34), (22, -30), (-20, -12), (18, -40), (25, -14))):
        if (k + i) % 2:
            c.rect(x, y - 2, 1, 5, glow[3]).rect(x - 2, y, 5, 1, glow[3])
        else:
            c.set(x, y, glow[2])


@sign("stars", 4, 6)
def _(c, i):
    for k in range(4):
        a = (k / 4 + i / 16) * math.tau
        x, y = round(math.cos(a) * 18), round(math.sin(a) * 5 - 39)
        c.rect(x - 1, y, 3, 1, gold[5]).rect(x, y - 1, 1, 3, gold[5])


@sign("vein")
def _(c, i):
    c.line(9, -31, 11, -28, crab[1]).line(11, -28, 14, -29, crab[1]).line(11, -28, 12, -26, crab[1])


@sign("mudface")
def _(c, i):
    c.rrect(-14, -22, 5, 3, earth[3], 1).rrect(6, -31, 6, 2, earth[3], 1).rect(10, -20, 4, 2, earth[2])


@sign("crumbs")
def _(c, i):
    c.rect(4, -17, 2, 1, wood[5]).rect(7, -19, 1, 1, wood[6]).rect(-6, -17, 1, 1, wood[5])


@sign("paintface")
def _(c, i):
    c.rect(10, -21, 4, 2, blue[4]).rect(-14, -23, 3, 2, gold[4]).set(12, -19, blue[4])


@sign("frost", 2, 6)
def _(c, i):
    c.rect(-16, -32, 32, 2, blue[7]).rect(-16, -30, 3, 3 + i, blue[7]).rect(-6, -30, 2, 2, blue[7]).rect(9, -30, 4, 4 - i, blue[7])
