"""Things that stand outside: fences, lamps, benches, signs, boats, festive things (sheet "yard", names y_...).
Anchor: middle of the lower edge. foot, light, seat: see nature.py and houses.py."""
from px import *
from pix import grid
from houses import tiles
from nature import crown

S = Sheet("yard")


def new(name, w, h, frames=1, tpf=8, below=3, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h, 0, (w // 2, h - below))
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("y_" + name, fs, tpf=tpf, **meta)
        return f
    return do


def rows(name, *text, **kw):
    S.add("y_" + name, [grid(t.strip("\n").split("\n"), name) for t in text], **kw)


# ---- fences: 16 wide, they join
def fence(name, light, mid, dark):
    new(name, 18, 18, foot=[-8, -3, 16, 4])(lambda c: c.rect(-8, -9, 16, 2, mid).rect(-8, -5, 16, 2, mid).rect(-8, -8, 16, 1, dark).rect(-8, -4, 16, 1, dark).rect(-2, -12, 4, 12, light).rect(1, -12, 1, 12, dark))
    # it runs away from us: posts one behind the other, the rails between them seen from above
    new(name + "_v", 18, 28, foot=[-2, -16, 4, 17])(lambda c: c.rect(-2, -26, 4, 24, mid).rect(-2, -26, 1, 24, light).rect(1, -26, 1, 24, dark).rect(-3, -12, 6, 12, light).rect(2, -12, 1, 12, dark).rect(-3, -13, 6, 1, mid).rect(-3, -1, 6, 1, mid))
    new(name + "_gate", 18, 18, foot=[-8, -3, 16, 4])(lambda c: c.rect(-8, -11, 16, 9, mid).rect(-8, -11, 16, 1, light).rect(-8, -2, 16, 1, dark).line(-7, -4, 6, -9, dark).rect(-8, -12, 2, 12, light).rect(6, -12, 2, 12, light))


fence("fence", wood[4], wood[3], wood[2])
fence("fence_white", grey[7], grey[6], grey[5])
fence("fence_stone", stone[4], stone[3], stone[2])

for n, col in (("lamp", G_YELLOW), ("lamp_red", G_RED)):
    @new(n, 14, 38, foot=[-2, -2, 4, 3], light=[[0, -28, 40, 2 if n == "lamp" else 0, 210, 1]])
    def _(c, col=col):
        c.rect(-1, -26, 2, 26, ink[2]).rect(-3, -2, 6, 2, ink[2]).rect(-3, -24, 6, 1, ink[1])
        if col == G_RED:
            c.disc(0, -29, 5, col, 4).rect(-2, -34, 5, 1, gold[3]).rect(-2, -25, 5, 1, gold[3]).rect(0, -24, 1, 3, gold[4]).rect(-2, -32, 1, 7, orange[3]).rect(2, -32, 1, 7, orange[3])
        else:
            c.rect(-3, -32, 6, 7, col).rect(-4, -33, 8, 1, ink[1]).rect(-2, -35, 4, 2, ink[1]).rect(-3, -32, 1, 7, ink[2]).rect(2, -32, 1, 7, ink[2])


@new("bench", 34, 20, foot=[-14, -5, 28, 6], seat=[0, -6])
def _(c):
    c.rect(-14, -14, 28, 3, wood[4]).rect(-14, -10, 28, 2, wood[4]).rect(-15, -6, 30, 3, wood[5]).rect(-15, -3, 30, 1, wood[3]).rect(-13, -15, 2, 15, stone[2]).rect(11, -15, 2, 15, stone[2])


@new("swing", 52, 54, foot=[-23, -3, 46, 4], seat=[0, -9])  # ropes and seat move, so the game draws them
def _(c):
    c.line(-22, 0, -16, -44, wood[3], 3).line(22, 0, 16, -44, wood[2], 3).line(-14, -1, -16, -44, wood[2], 2).line(14, -1, 16, -44, wood[1], 2)
    c.rect(-20, -47, 41, 4, wood[4]).rect(-20, -47, 41, 1, wood[5]).rect(-20, -44, 41, 1, wood[2])


rows("mailbox", """
......GG..
.RRRRRRG..
RRRRRRRRG.
RRnnnnRRR.
RRRRRRRRR.
XXXXXXXXX.
....bb....
....wb....
....wb....
....wb....
....wb....
...FwbF...""", foot=[-3, -2, 6, 3])
rows("board", """
.wwwwwwwwwwwwwwwwwwwwwwwwwwwwww.
wwwwwwwwwwwwwwwwwwwwwwwwwwwwwwww
.bbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.
.bttttttttttttttttttttttttttttb.
.btpppppttjjjjttyyyyyyttppppttb.
.btp333ptt4jj4ttyRRRRyttp44pttb.
.btpppppttjjjjttyyyyyyttppppttb.
.btp33pptt4j44ttyRRyyyttp4pp2tb.
.btpppppttttttttyyyyyyttpppptt.b
.bttttttaaaaaattttttttttttttttb.
.bttttttaa33aatttppppppptttrrtb.
.bttttttaaaaaatttp3333pptttrrtb.
.bttttttttttttttttttttttttttttb.
.bbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.
...wb......................wb...
...wb......................wb...
...wb......................wb...
...wb......................wb...""".replace("2tb.", "ttb.").replace("tt.b", "tttb").replace("tttttttttb\n", "tttttttttb.\n"), foot=[-13, -3, 26, 4])
rows("signpost", """
oooooooooooo...
ottttttttttto..
otbbbbbbbbttto.
otttttttttttttb
otbbbbbbbttttb.
ottttttttttbb..
bbbbbbbbbbb....
......wb.......
......wb.......
......wb.......
......wb.......
......wb.......""", foot=[-2, -2, 4, 3])
rows("scarecrow", """
.....yyyyy.....
...yyRRRRRyy...
.yyyyyyyyyyyyy.
....sssssss....
....sksssks....
....ssWWWss....
.....sssss.....
..BBBBBBBBBBB..
wwBBABBABBABBww
yyBBBBBBBBBBByy
.y..BABBABB..y.
....BBBBBBB....
....bbbbbbb....
......ww.......
......ww.......
......wb.......""", foot=[-2, -2, 4, 3], sway=1)
rows("hive", """
...GGGGG...
..GYYYYYG..
.GYYYYYYYG.
.OOOOOOOOO.
GYYYYYYYYYG
GYYYnnnYYYG
OOOOnnnOOOO
GYYYYYYYYYG
wwwwwwwwwww
.b.......b.""", foot=[-5, -3, 10, 4])
rows("bin", """
.oooooooooooooooooo.
otttttttttttttttttto
otttttttttttttttttto
bbbbbbbbbbbbbbbbbbbb
wooowooowooowooowoob
wooowooowGGowooowoob
wooowooowGGowooowoob
wooowooowooowooowoob
wwwwwwwwwwwwwwwwwwwb
bbbbbbbbbbbbbbbbbbbb""", foot=[-10, -7, 20, 8])
rows("trough", """
.wwwwwwwwwwwwwwwwww.
w777777777788877777w
w778888777777777777w
wwwwwwwwwwwwwwwwwwww
bwwwwwwwwwwwwwwwwwwb
bb................bb""", foot=[-10, -4, 20, 5])
rows("barrel", """
..nnnnnnn..
.n7788877n.
.nn77777nn.
wonnnnnnnow
wooowooowoo
44444444444
wooowooowoo
wooowooowoo
44444444444
bwwwbwwwbww
.bbbbbbbbb.""", foot=[-5, -4, 10, 5])
rows("crate", """
oooooooooooo
ottttttttttb
bbbbbbbbbbbb
owwowwowwowb
owwowwowwowb
oooooooooooo
owwowwowwowb
owwowwowwowb
bbbbbbbbbbbb""", foot=[-6, -5, 12, 6])
rows("sprinkler", """
...a....
..a4a...
....4...
...44...
..3333..
.222222.""")
rows("compost", """
wwwwwwwwwwwwww
wMMbMMMbbMMMbw
wbbMMbbbMMbbbw
wwwwwwwwwwwwww
bbbbbbbbbbbbbb
wwwwwwwwwwwwww
bbbbbbbbbbbbbb
wwwwwwwwwwwwww""", foot=[-7, -5, 14, 6])
rows("seedmaker", """
..444444444..
..433333334..
...3444443...
....34443....
..222222222..
.GGGGGGGGGGG.
.GOOOOOOOOOG.
.GO*OYYYO!OG.
.GOOOOOOOOOG.
.GGGGGGGGGGG.
.2.........2.""", foot=[-6, -4, 12, 5])
rows("easel", """
......wb......
wwwwwwwwwwwwww
wppppppppppppw
wpaaaaaaaaaapw
wpaaYaaaaaaapw
wpaaaaaASSaapw
wpSSSaSSSSSSpw
wpSSSSSSSSSSpw
wppppppppppppw
bbbbbbbbbbbbbb
..w...wb...w..
..w...wb...w..
.w....wb....w.
.w....wb....w.
w.....wb.....w""", foot=[-6, -3, 12, 4])
rows("cart", """
.oooooooooooooooooo.
wwwwwwwwwwwwwwwwwwwwwwwo
wbbbbbbbbbbbbbbbbbbw...o
wwwwwwwwwwwwwwwwwwww....
.33....wwww....33.......
3443...........3443.....
3443...........3443.....
.33.............33......""".replace(".oooooooooooooooooo.\n", ".oooooooooooooooooo.....\n"), foot=[-11, -5, 22, 6])
rows("minecart", """
4444444444444444
3222222222222223
3333333333333333
2333333333333332
2333333333333332
.23333333333332.
..222222222222..
...44......44...
...44......44...""", foot=[-8, -4, 16, 5])
rows("grave", """
...ddddd...
..d44444d..
.d4444444d.
.d4333334d.
.d4444444d.
.d4433444d.
.d4444444d.
.d4444444d.
FdddddddddF""", foot=[-5, -3, 10, 4])
rows("pumpkin_lamp", """
.....PP.....
.....PM.....
..EEEEEEEE..
.EEEUEEUEEE.
EE+EEUUEE+EE
E+++EEEE+++E
EEEEEUUEEEEE
E+EE+EE+EE+E
.E++++++++E.
..EEUEEUEE..""", light=[[0, -4, 26, 1, 170]], foot=[-5, -3, 10, 4])
rows("snowman", """
....kkkkkkk....
....kkkkkkk....
....RRRRRRR....
..kkkkkkkkkkk..
....6666666....
...66k666k66...
...6666EE666...
b..666666665..b
.b..RRRRRRR..b.
..b66RR66665b..
..66RRR666665..
.66666k6666665.
.66666666666655
.66666k66666655
..666666666655.
...5555555555..""", foot=[-6, -4, 12, 5])


@new("fountain", 78, 58, 4, 9, below=4, foot=[-32, -18, 64, 20])
def _(c, i):
    c.disc(0, -8, 34, stone[3], 11).disc(0, -11, 34, stone[4], 11).disc(0, -11, 29, water[2], 8).disc(0, -12, 22, water[3], 5)
    for x, y in ((-20, -10), (12, -7), (-6, -6), (20, -13), (-12, -15)):
        c.rect(x + i * 2 % 5, y, 5, 1, water[5])
    c.rect(-4, -34, 8, 24, stone[4]).rect(1, -34, 3, 24, stone[3]).disc(0, -26, 14, stone[4], 4).disc(0, -27, 12, water[4], 2.6).rect(-5, -11, 10, 2, stone[2])
    c.disc(0, -38, 5, stone[4], 3).disc(0, -39, 4, water[5], 2)
    for s in (-1, 1):                                                                                                # falling water
        for j in range(14):
            c.rect(s * (12 + j // 6) - (s < 0), -25 + j, 1, 1, water[5] if (j + i * 2) % 5 < 3 else water[4])
        for j in range(9):
            c.set(s * (5 + j // 4), -38 + j, water[5] if (j + i * 2) % 4 < 2 else water[4])
    c.rect(-1, -47 + i % 2, 2, 8, water[5]).set(-3, -45 + i % 3, water[5]).set(3, -46 + (i + 1) % 3, water[5])


@new("wishtree", 74, 78, foot=[-7, -5, 14, 6], sway=1)
def _(c):
    from nature import trunk
    trunk(c, 32, 11, wood, 3)
    crown(c, [(-19, -34, 11), (19, -35, 11), (0, -32, 12), (-10, -47, 13), (12, -48, 13), (0, -61, 11), (-25, -46, 9), (26, -47, 9)], green, 4, 4)
    for i, (x, y) in enumerate(((-26, -30), (-17, -25), (-8, -22), (3, -21), (13, -24), (23, -28), (-20, -46), (18, -44), (-4, -40), (8, -56))):
        c.rect(x, y, 2, 7 + i % 3, (red[3], gold[4], pink[3], grey[7])[i % 4])


@new("campfire", 30, 30, 4, 7, foot=[-8, -5, 16, 6], light=[[0, -8, 56, 1, 230]])
def _(c, i):
    for x in (-9, -5, 0, 5, 8):
        c.rect(x - 1, -3 + abs(x) // 5, 4, 3, stone[3 if x % 2 else 2])
    c.line(-6, -2, 5, -5, wood[2], 2).line(6, -2, -5, -5, wood[3], 2)
    h = (12, 15, 13, 16)[i]
    for y in range(h):
        w = int((1 - y / h) * 6 + 1)
        d = round(math.sin(y / 2.5 + i * 1.6) * y / 9)
        c.rect(-w + d, -5 - y, w * 2, 1, G_RED if y > h * .75 else G_ORANGE)
        if y < h * .6:
            c.rect(-w // 2 + d, -5 - y, w, 1, G_YELLOW)


@new("tent", 50, 36, foot=[-21, -10, 42, 11])
def _(c):
    c.poly([(-22, 0), (-4, -29), (4, -29), (22, 0)], orange[3]).poly([(5, 0), (4, -29), (22, 0)], orange[2]).poly([(-9, 0), (0, -23), (8, 0)], ink[2]).line(-9, 0, 0, -23, orange[4]).rect(-24, -1, 3, 2, wood[4]).rect(22, -1, 3, 2, wood[4])


@new("boat", 52, 24, foot=[-22, -7, 44, 8], seat=[-4, -5])
def _(c):
    c.poly([(-24, -11), (24, -11), (18, 0), (-18, 0)], red[3]).rect(-24, -12, 48, 2, wood[4]).rect(-20, -9, 40, 2, wood[7]).rect(-17, -1, 35, 1, red[2]).rect(-14, -13, 6, 2, wood[5]).rect(6, -13, 6, 2, wood[5])


@new("dragonboat", 104, 40, foot=[-46, -7, 92, 8])
def _(c):
    c.poly([(-42, -10), (42, -10), (36, 0), (-36, 0)], green[4]).rect(-42, -11, 84, 2, gold[3])
    for x in range(-34, 36, 8):
        c.rect(x, -8, 6, 3, gold[4]).rect(x + 1, -5, 4, 2, red[3])
    c.line(40, -8, 46, -22, green[4], 5).rect(42, -30, 10, 9, green[4]).rect(48, -26, 5, 4, green[5]).rect(45, -29, 3, 3, grey[7]).rect(46, -28, 1, 1, ink[1]).rect(41, -33, 2, 4, gold[4]).rect(45, -33, 2, 4, gold[4]).rect(49, -22, 3, 2, red[3]).line(-41, -9, -48, -20, green[4], 4).rect(-51, -26, 5, 7, gold[4])
    c.disc(0, -15, 6, red[3], 4).rect(-6, -19, 13, 2, wood[7])


@new("umbrella", 44, 44, foot=[-2, -2, 4, 3])
def _(c):
    c.rect(-1, -30, 2, 30, wood[4])
    for y in range(12):
        a = int(math.sqrt(1 - ((11 - y) / 12) ** 2) * 20)
        for x in range(-a, a + 1):
            c.set(x, -38 + y, (red[3], grey[7])[(x * 20 // max(1, a) + 24) // 8 % 2])
    c.rect(-1, -40, 2, 2, gold[4])


rows("towel", """
AAA6666AAA6666AAAA
AAA6666AAA6666AAAA
AAA6666AAA6666AAAA
AAA6666AAA6666AAAA
BBB5555BBB5555BBBB""")
rows("sandcastle", """
...R.........R...
...bRR.......bRR.
...b....R....b...
..sss...bRR.sss..
..sts..sssss.sts.
..sssssststsssss.
.sssssssssssssst.
.sstssnnsssstsst.
sssssnnnnssssssst
sssssnnnnssssssst""")
rows("palmboat", """
bb..............bb
.bbwwwwwwwwwwwwbb.
..bwoooooooooowb..
...bbbbbbbbbbbb...""")


@new("xmastree", 80, 112, 2, 40, foot=[-9, -6, 18, 7], light=[[0, -50, 60, 2, 170]])
def _(c, i):
    from nature import pine_tree
    pine_tree(c, ((-8, 33, 34), (-32, 27, 32), (-54, 20, 28), (-74, 13, 22)), 2)
    c.rect(-10, -7, 20, 7, red[3]).rect(-10, -7, 20, 2, gold[4])
    for n, (y, w) in enumerate(((-14, 27), (-24, 18), (-38, 22), (-48, 13), (-60, 15), (-70, 8), (-80, 8))):
        for q, x in enumerate(range(-w, w + 1, 9)):
            c.rect(x, y + abs(x) // 9, 3, 3, glow[(n + q + i) % 9])
    c.rect(-1, -103, 3, 9, G_YELLOW).rect(-4, -100, 9, 3, G_YELLOW)


@new("flowerbed", 34, 16, foot=[-15, -6, 30, 7])
def _(c):
    c.rect(-15, -6, 30, 6, stone[3]).rect(-15, -6, 30, 1, stone[4]).rect(-14, -9, 28, 3, green[4])
    for i, x in enumerate(range(-13, 13, 4)):
        c.rect(x, -11 - i % 2 * 2, 3, 3, (red[3], gold[4], pink[3], purple[5])[i % 4]).set(x + 1, -10 - i % 2 * 2, gold[5])


@new("flowerbed_bare", 34, 16, foot=[-15, -6, 30, 7])  # in winter
def _(c):
    c.rect(-15, -6, 30, 6, stone[3]).rect(-15, -6, 30, 1, stone[4]).rect(-14, -8, 28, 2, earth[3])
    for x, h in ((-12, 3), (-6, 2), (-1, 4), (5, 2), (10, 3)):
        c.rect(x, -8 - h, 2, h, pine[3]).set(x, -8 - h, pine[4])


@new("pot", 18, 22, foot=[-5, -4, 10, 5], sway=1)
def _(c):
    c.rect(-5, -8, 10, 8, brick[3]).rect(-6, -9, 12, 2, brick[4]).rect(2, -7, 3, 7, brick[2])
    crown(c, [(-3, -12, 4), (3, -13, 4), (0, -16, 4)], green, 4)


@new("statue", 34, 44, foot=[-13, -9, 26, 10])
def _(c):
    c.rect(-13, -12, 26, 12, stone[4]).rect(-13, -12, 26, 2, stone[5]).rect(6, -10, 7, 10, stone[3]).rect(-14, -2, 28, 2, stone[3])
    c.rect(-8, -28, 16, 12, stone[4]).rect(5, -28, 3, 12, stone[3]).rect(-12, -24, 4, 4, stone[4]).rect(8, -32, 4, 8, stone[4])
    for x in (-8, -4, 2, 6):
        c.rect(x, -16, 2, 4, stone[4])
    c.rect(-6, -26, 2, 2, stone[1]).rect(4, -26, 2, 2, stone[1])


@new("telescope", 30, 34, foot=[-6, -4, 12, 5])
def _(c):
    c.line(0, -14, -7, 0, ink[2], 2).line(0, -14, 7, 0, ink[2], 2).rect(-1, -14, 2, 14, ink[2]).line(-8, -13, 9, -25, gold[3], 4).line(-8, -14, 8, -25, gold[4]).rect(8, -29, 4, 5, gold[2]).rect(-10, -14, 3, 3, ink[1])


@new("stage", 112, 22, foot=[-54, -14, 108, 15])
def _(c):
    c.rect(-54, -14, 108, 9, wood[5]).rect(-54, -5, 108, 5, wood[3]).rect(-54, -14, 108, 1, wood[6])
    for x in range(-46, 54, 12):
        c.rect(x, -13, 1, 8, wood[4]).rect(x, -4, 1, 4, wood[2])


rows("speaker", """
2222222222
2333333332
23322223 32
2323443232
2324224232
2324224232
2323443232
2333223332
2332442332
2332442332
2333223332
2222222222""".replace("3 32", "332"), foot=[-5, -4, 10, 5])
rows("rails", """
.w.....w.....w..
4444444444444444
.w.....w.....w..
.b.....b.....b..
4444444444444444
.b.....b.....b..""")
for i, (n, a, b) in enumerate((("red", red[3], gold[4]), ("blue", blue[4], grey[7]), ("green", green[4], pink[3]))):
    c = Canvas(33, 16)
    for x in range(33):
        c.set(x, round(4 * (1 - ((x - 16) / 16) ** 2)), wood[2])
    for q, x in enumerate(range(2, 31, 5)):
        y = round(4 * (1 - ((x - 14) / 16) ** 2)) + 1
        k = (a, b)[q % 2]
        c.rect(x, y, 4, 2, k).rect(x, y + 2, 3, 1, k).rect(x + 1, y + 3, 2, 1, k).set(x + 1, y + 4, k)
    S.add("y_bunting_" + n, c, at=(16, 0))
c = Canvas(33, 14)
for x in range(33):
    c.set(x, round(4 * (1 - ((x - 16) / 16) ** 2)), ink[2])
for q, x in enumerate(range(1, 32, 5)):
    c.rect(x, round(4 * (1 - ((x - 16) / 16) ** 2)) + 1, 2, 3, glow[(0, 2, 4, 5, 8, 1, 7)[q]])
S.add("y_lights", c, at=(16, 0), light=[[-10, 6, 22, 2, 90], [10, 6, 22, 2, 90]])
rows("lantern_paper", """
..bbb..
.EEEEE.
@@+++@@
@+++++@
@+++++@
@@+++@@
.EEEEE.
..bbb..
...R...""", light=[[0, -4, 26, 1, 170]], at=(3, 0))
rows("lantern_float", """
..j.j..
.j+++j.
.j+^+j.
jj+++jj
MSSSSSM""", light=[[0, -3, 18, 1, 150]])
rows("present", """
..G...G..
...GGG...
RRRRGRRRR
RRRRGRRRR
GGGGGGGGG
RRRRGRRRR
RRRRGRRRR
XXXXOXXXX""")
rows("egg_red", """
.RRR.
RRYRR
YRYRY
RYRYR
.RRR.""")
rows("egg_blue", """
.AAA.
A6A6A
6A6A6
A6A6A
.BBB.""")
rows("egg_gold", """
.YYY.
YyYyY
GYGYG
YYYYY
.GGG.""")


# ---- things of the night, and of feasts
@new("vending", 34, 48, foot=(24, 9), light=[[0, -22, 44, 6, 190], [0, 2, 34, 3, 120]])
def _(c):
    c.rect(-12, -41, 24, 41, blue[2]).rect(-12, -41, 24, 2, blue[4]).rect(10, -39, 2, 37, blue[1]).rect(-12, -2, 24, 2, ink[1])
    c.rect(-10, -38, 19, 5, G_WHITE).rect(-7, -37, 13, 1, crab[3]).rect(-5, -36, 9, 2, crab[3])
    c.rect(-10, -31, 19, 15, grey[7]).rect(-10, -31, 19, 1, G_WHITE)
    for j in range(2):
        for i, q in enumerate((G_RED, G_CYAN, G_YELLOW, G_GREEN, G_PINK)):
            c.rect(-9 + i * 4, -29 + j * 7, 2, 4, q).set(-9 + i * 4, -30 + j * 7, grey[5]).set(-9 + i * 4, -25 + j * 7, blue[5] if j else G_ORANGE)
    c.rect(-10, -13, 8, 3, ink[2]).rect(2, -14, 6, 5, blue[3]).set(4, -12, gold[4]).set(6, -12, G_GREEN)
    c.rect(-9, -8, 16, 5, ink[1]).rect(-9, -8, 16, 1, blue[1])


@new("saucer", 56, 32, frames=2, tpf=12)
def _(c, i):
    c.disc(0, -15, 11, blue[4], ry=11).disc(0, -14, 10, blue[6], ry=10).disc(0, -13, 5, green[4], ry=5).rect(-3, -15, 2, 3, ink[1]).rect(2, -15, 2, 3, ink[1]).rect(-8, -8, 17, 2, blue[3])
    c.disc(0, -7, 25, grey[3], ry=5).disc(0, -9, 24, grey[5], ry=4).disc(0, -11, 15, grey[4], ry=2).disc(0, -3, 12, grey[2], ry=3)
    for k in range(7):
        c.rect(-20 + k * 6, -8 + abs(k - 3) // 2 * -1, 3, 2, (G_YELLOW, G_CYAN, G_PINK)[(k + i) % 3] if (k + i) % 2 else grey[2])


new("pole", 7, 52)(lambda c: c.rect(-1, -46, 2, 46, wood[3]).rect(0, -46, 1, 46, wood[2]).rect(-2, -48, 4, 2, gold[4]).rect(-2, -2, 4, 2, wood[1]))
new("crackers", 11, 36)(lambda c: c.rect(0, -32, 1, 30, wood[3]) and [c.rect(-3 + (k & 1) * 4, -31 + k * 3, 3, 3, red[3] if k % 3 else red[4]).set(-3 + (k & 1) * 4, -31 + k * 3, gold[4]) for k in range(9)])
new("table", 60, 24, foot=(50, 9), top=[-25, -15, 50, 8])(lambda c: c.rect(-25, -15, 50, 9, red[3]).rect(-25, -15, 50, 2, red[4]).rect(-25, -7, 50, 3, red[2]).rect(-25, -8, 50, 1, gold[4]).rect(-22, -4, 3, 4, wood[2]).rect(19, -4, 3, 4, wood[2]))
new("table_white", 60, 24, foot=(50, 9), top=[-25, -15, 50, 8])(lambda c: c.rect(-25, -15, 50, 9, grey[7]).rect(-25, -7, 50, 3, grey[5]).rect(-25, -8, 50, 1, pink[3]).rect(-22, -4, 3, 4, wood[2]).rect(19, -4, 3, 4, wood[2]))
new("scale", 26, 24, foot=(18, 8))(lambda c: c.rect(-9, -5, 18, 5, stone[2]).rect(-9, -5, 18, 1, stone[4]).rect(-1, -14, 2, 9, stone[3]).rect(-11, -16, 22, 3, gold[4]).rect(-11, -14, 22, 1, gold[2]).disc(0, -9, 3, grey[7]).set(0, -10, red[3]))
