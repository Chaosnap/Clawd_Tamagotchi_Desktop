"""Painting (sheet "easel", names pt_...): the pictures of the colouring book, the easel, the tin with colours, the tools.
Every picture of the book is 64 x 44 and uses only colours that lie in the tin, in shapes that are large enough to be filled one by one."""
from px import *

S = Sheet("easel")

# the tin: nine columns from dark to light, the same as `paints` in easel.go
PAN = {
    "grey": (ink[0], ink[3], grey[3], grey[5], grey[7]), "brown": (wood[0], wood[2], wood[4], wood[6], wood[8]),
    "red": (red[1], red[3], red[5], red[6], pink[5]), "orange": (crab[0], crab[2], crab[3], orange[3], crab[6]),
    "gold": (gold[1], gold[2], gold[3], gold[4], gold[5]), "green": (green[1], green[2], green[3], green[5], green[6]),
    "sea": (sea[1], sea[2], sea[4], mint[2], sea[6]), "blue": (blue[1], blue[3], blue[4], blue[6], blue[7]),
    "violet": (purple[0], purple[2], purple[4], pink[3], pink[4]),
}
K, N, R, O, G, L, W, B, V = (PAN[k] for k in ("grey", "brown", "red", "orange", "gold", "green", "sea", "blue", "violet"))


def new(name, w, h, frames=1, tpf=8, at=None, **meta):
    def do(f):
        fs = []
        for i in range(frames):
            c = Canvas(w, h)
            f(c, i) if frames > 1 else f(c)
            fs.append(c)
        S.add("pt_" + name, fs, at=at or (0, 0), tpf=tpf, **meta)
        return f
    return do


def book(name):
    return new("book_" + name, 64, 44)


def crabby(c, x, y, col=O[2], eye=K[0]):
    """Twelve by eight, as he is."""
    c.rect(x + 2, y, 8, 6, col).rect(x, y + 2, 12, 2, col)
    for i in (2, 4, 7, 9):
        c.rect(x + i, y + 6, 1, 2, col)
    c.rect(x + 3, y + 1, 1, 2, eye).rect(x + 8, y + 1, 1, 2, eye)


@book("hill")
def _(c):
    c.rect(0, 0, 64, 12, G[4]).rect(0, 12, 64, 10, O[4]).rect(0, 22, 64, 22, O[3])
    c.disc(45, 20, 9, R[2])
    c.poly([(0, 26), (10, 20), (22, 20), (34, 30), (44, 28), (64, 33), (64, 44), (0, 44)], L[3])
    c.poly([(0, 38), (18, 30), (38, 36), (64, 40), (64, 44), (0, 44)], L[2])
    crabby(c, 10, 12)
    c.rect(50, 4, 9, 2, K[4]).rect(48, 6, 14, 2, K[4]).rect(6, 7, 10, 2, K[4]).rect(9, 5, 5, 2, K[4])


@book("lighthouse")
def _(c):
    c.rect(0, 0, 64, 30, B[1]).rect(0, 30, 64, 14, B[0])
    c.poly([(27, 9), (64, 0), (64, 16), (27, 11)], G[3])
    c.disc(8, 8, 5, G[4]).disc(10, 7, 4, B[1])
    c.poly([(20, 14), (30, 14), (33, 38), (17, 38)], K[4])
    c.poly([(19, 19), (30, 19), (31, 24), (19, 24)], R[2]).poly([(18, 29), (31, 29), (32, 34), (18, 34)], R[2])
    c.rect(21, 8, 8, 6, G[4]).rect(20, 14, 10, 2, K[0]).poly([(20, 8), (25, 3), (30, 8)], R[1])
    c.poly([(8, 44), (13, 36), (24, 35), (38, 37), (44, 44)], K[1])
    c.rect(40, 34, 14, 2, B[2]).rect(48, 38, 16, 2, B[2]).rect(0, 33, 9, 2, B[2])


@book("lake")
def _(c):
    c.rect(0, 0, 64, 26, V[2]).rect(0, 26, 64, 18, B[1])
    c.disc(48, 9, 6, G[4])
    c.poly([(0, 26), (10, 12), (20, 20), (32, 5), (46, 20), (54, 15), (64, 26)], B[2])
    c.poly([(32, 5), (39, 13), (35, 12), (32, 15), (28, 11), (26, 13)], K[4])
    c.poly([(10, 12), (14, 16), (11, 17), (8, 16), (7, 17)], K[4])
    c.poly([(0, 26), (0, 20), (8, 24), (18, 26)], L[1]).poly([(64, 26), (64, 19), (52, 25), (46, 26)], L[1])
    c.rect(43, 29, 10, 2, G[4]).rect(45, 33, 7, 2, G[4]).rect(47, 37, 4, 2, G[4])
    c.rect(8, 31, 14, 2, B[2]).rect(22, 38, 13, 2, B[2])


@book("sunflower")
def _(c):
    c.rect(0, 0, 64, 32, W[4]).rect(0, 32, 64, 12, N[2])
    c.rect(0, 32, 64, 2, N[1])
    c.rect(31, 16, 2, 14, L[2]).poly([(32, 24), (42, 18), (40, 25)], L[3]).poly([(32, 27), (22, 21), (24, 28)], L[3])
    for x, y in ((32, 3), (39, 5), (42, 11), (39, 17), (32, 19), (25, 17), (22, 11), (25, 5)):
        c.disc(x, y, 3, G[3])
    c.disc(32, 11, 7, G[3]).disc(32, 11, 4, N[1])
    c.poly([(24, 28), (40, 28), (37, 41), (27, 41)], O[1]).rect(23, 27, 18, 3, O[2])
    c.disc(52, 35, 4, R[2]).rect(52, 30, 1, 2, L[1])
    c.rect(6, 4, 10, 14, B[3]).rect(10, 4, 2, 14, K[4]).rect(6, 10, 10, 2, K[4])


@book("cat")
def _(c):
    c.rect(0, 0, 64, 30, V[1]).rect(0, 30, 64, 14, N[1])
    c.rect(38, 3, 20, 20, N[3]).rect(40, 5, 16, 16, B[0]).disc(50, 11, 4, G[4])
    c.rect(47, 5, 2, 16, N[3]).rect(40, 12, 16, 2, N[3])
    c.disc(28, 35, 22, R[1], 6).disc(28, 33, 20, R[2], 5)
    c.disc(30, 26, 13, K[2], 7).disc(17, 27, 7, K[2], 6)
    c.poly([(11, 24), (12, 18), (16, 22)], K[2]).poly([(19, 22), (23, 18), (24, 25)], K[2])
    c.rect(13, 27, 3, 1, K[0]).rect(19, 27, 3, 1, K[0]).rect(17, 29, 2, 1, R[3])
    c.rect(28, 20, 2, 5, K[1]).rect(33, 20, 2, 5, K[1]).rect(38, 22, 2, 5, K[1])
    c.curve([(42, 28), (50, 30), (44, 34), (30, 33)], K[1], 2)


@book("coffee")
def _(c):
    c.rect(0, 0, 64, 28, N[3]).rect(0, 28, 64, 16, R[1])
    for i in range(4):
        c.rect(i * 16 + 8, 28, 8, 8, R[4]).rect(i * 16, 36, 8, 8, R[4])
    c.disc(31, 36, 20, K[3], 4)
    c.rect(18, 16, 24, 14, B[2]).disc(30, 30, 12, B[2], 5)
    c.ring(43, 23, 5, B[2], 2)
    c.disc(30, 16, 12, B[3], 3).disc(30, 16, 10, N[1], 2)
    c.curve([(25, 11), (22, 8), (27, 5), (24, 1)], K[4], 2).curve([(35, 11), (32, 8), (37, 5), (34, 1)], K[4], 2)
    c.rect(4, 4, 9, 11, G[2]).rect(6, 6, 5, 7, L[3])


@book("fish")
def _(c):
    c.rect(0, 0, 64, 44, W[1]).rect(0, 0, 64, 9, W[2])
    c.disc(32, 21, 15, O[3], 10).poly([(44, 21), (56, 11), (54, 21), (56, 31)], O[2])
    c.poly([(26, 12), (34, 5), (40, 13)], O[2]).poly([(28, 30), (34, 36), (38, 29)], O[2])
    c.rect(28, 12, 3, 19, K[4]).rect(36, 13, 3, 16, K[4])
    c.disc(22, 18, 3, K[4]).rect(21, 17, 2, 2, K[0]).rect(17, 24, 4, 1, O[0])
    c.poly([(0, 44), (0, 37), (14, 39), (30, 38), (48, 40), (64, 36), (64, 44)], G[2])
    c.curve([(6, 40), (4, 34), (8, 28), (5, 22)], L[2], 2).curve([(58, 39), (61, 33), (57, 27)], L[2], 2)
    c.disc(10, 14, 2, W[4]).disc(13, 8, 2, W[4]).disc(9, 3, 1, K[4])


@book("snowman")
def _(c):
    c.rect(0, 0, 64, 30, B[2]).poly([(0, 30), (20, 26), (44, 29), (64, 25), (64, 44), (0, 44)], K[4])
    for x, h in ((7, 22), (54, 25)):
        for i in range(3):
            c.poly([(x, 28 - h + i * 6), (x - 5 - i, 35 - h + i * 7), (x + 5 + i, 35 - h + i * 7)], L[1 + i % 2])
        c.rect(x - 1, 28 - h + 21, 3, 4, N[1])
    c.disc(31, 33, 10, B[4], 9).disc(31, 20, 7, B[4], 7)
    c.rect(24, 10, 14, 3, K[0]).rect(27, 3, 8, 8, K[0]).rect(27, 8, 8, 2, R[1])
    c.rect(28, 18, 2, 2, K[0]).rect(33, 18, 2, 2, K[0]).rect(31, 21, 6, 2, O[3])
    c.rect(24, 25, 14, 3, R[2]).rect(35, 27, 4, 7, R[2])
    c.rect(30, 31, 2, 2, K[0]).rect(30, 36, 2, 2, K[0])


@book("windmill")
def _(c):
    c.rect(0, 0, 64, 28, B[3])
    c.disc(12, 9, 6, K[4], 4).disc(18, 10, 6, K[4], 3).disc(54, 6, 7, K[4], 3)
    for i, col in enumerate((L[2], R[2], G[3], V[3], L[2])):
        c.rect(0, 28 + i * 4 - (i > 0) * 1, 64, 5, col)
    c.poly([(27, 14), (37, 14), (41, 36), (23, 36)], N[3]).poly([(26, 14), (32, 7), (38, 14)], N[1])
    c.rect(29, 28, 6, 8, N[0]).rect(30, 19, 4, 4, B[1])
    for a, b in (((32, 13), (47, 3)), ((32, 13), (43, 27)), ((32, 13), (17, 23)), ((32, 13), (21, 0))):
        c.line(a[0], a[1], b[0], b[1], N[4], 4)
    c.rect(31, 12, 3, 3, N[1])


@book("whale")
def _(c):
    c.rect(0, 0, 64, 26, B[0]).rect(0, 26, 64, 18, B[1])
    c.disc(54, 8, 5, G[4])
    c.disc(26, 24, 18, B[2], 10).rect(6, 26, 40, 10, B[1])
    c.poly([(40, 22), (50, 20), (52, 12), (56, 16), (60, 13), (58, 21), (46, 27)], B[2])
    c.disc(22, 27, 13, B[4], 3).rect(8, 26, 6, 2, B[2])
    c.rect(13, 20, 2, 2, K[0])
    c.rect(24, 6, 2, 8, W[4]).disc(20, 6, 3, W[4], 2).disc(30, 6, 3, W[4], 2)
    for x, y in ((6, 6), (13, 12), (38, 4), (44, 12)):
        c.rect(x, y, 2, 2, G[4])
    c.rect(4, 32, 16, 2, B[2]).rect(28, 36, 20, 2, B[2]).rect(50, 30, 12, 2, B[2])


@book("balloon")
def _(c):
    c.rect(0, 0, 64, 44, W[4])
    c.poly([(0, 32), (16, 27), (34, 33), (50, 28), (64, 31), (64, 44), (0, 44)], L[3])
    c.poly([(0, 38), (22, 34), (44, 39), (64, 36), (64, 44), (0, 44)], G[3])
    c.disc(32, 13, 12, R[2]).poly([(22, 19), (42, 19), (35, 28), (29, 28)], R[2])
    c.disc(32, 13, 7, G[4], 12).poly([(26, 20), (38, 20), (34, 28), (30, 28)], G[4])
    c.disc(32, 13, 3, R[1], 12).poly([(29, 21), (35, 21), (33, 28), (31, 28)], R[1])
    c.rect(29, 31, 7, 5, N[2]).rect(29, 28, 1, 3, N[1]).rect(35, 28, 1, 3, N[1])
    c.disc(9, 8, 7, K[4], 3).disc(54, 16, 7, K[4], 3)
    c.poly([(48, 40), (52, 34), (56, 40)], L[1]).poly([(8, 41), (12, 34), (16, 41)], L[1])


@book("ufo")
def _(c):
    c.rect(0, 0, 64, 44, V[0])
    c.poly([(24, 14), (42, 14), (53, 38), (13, 38)], G[4])
    c.rect(0, 36, 64, 8, L[1]).disc(33, 38, 18, L[3], 4)
    c.disc(33, 8, 8, W[3], 6).disc(33, 12, 17, K[2], 4).disc(33, 11, 13, K[3], 2)
    for x in (20, 27, 38, 45):
        c.rect(x, 13, 2, 2, R[2])
    crabby(c, 27, 23)
    for x, y in ((6, 6), (12, 20), (55, 5), (58, 22), (4, 30)):
        c.rect(x, y, 2, 2, K[4])
    c.disc(5, 34, 5, L[0], 4).disc(60, 34, 6, L[0], 5)


@book("cactus")
def _(c):
    c.rect(0, 0, 64, 14, V[2]).rect(0, 14, 64, 10, R[2]).rect(0, 24, 64, 8, O[3])
    c.disc(44, 24, 10, G[4])
    c.poly([(0, 30), (8, 22), (20, 22), (24, 30), (64, 30), (64, 44), (0, 44)], N[2])
    c.rect(0, 34, 64, 10, G[2]).disc(14, 36, 16, G[3], 3)
    c.rect(27, 10, 6, 28, L[2]).rect(18, 16, 4, 10, L[2]).rect(20, 23, 8, 4, L[2]).rect(38, 13, 4, 12, L[2]).rect(32, 22, 8, 4, L[2])
    c.rect(29, 12, 1, 24, L[3])
    c.disc(30, 9, 3, V[3], 2)
    c.rect(48, 37, 8, 2, N[1]).rect(8, 40, 10, 2, N[1])


@book("rocket")
def _(c):
    c.rect(0, 0, 64, 44, B[0])
    c.disc(51, 11, 8, O[3]).rect(39, 10, 24, 2, G[4])
    c.disc(8, 46, 20, V[1]).disc(4, 34, 3, V[0]).disc(16, 38, 3, V[0], 2)
    c.poly([(30, 2), (36, 9), (36, 25), (24, 25), (24, 9)], K[4])
    c.poly([(30, 2), (36, 9), (24, 9)], R[1])
    c.disc(30, 15, 3, B[2]).rect(24, 21, 12, 2, K[2])
    c.poly([(24, 18), (24, 27), (18, 30), (19, 24)], R[1]).poly([(36, 18), (36, 27), (42, 30), (41, 24)], R[1])
    c.poly([(25, 26), (35, 26), (32, 37), (30, 42), (28, 37)], G[3]).poly([(28, 26), (33, 26), (30, 34)], G[4])
    for x, y in ((6, 5), (16, 12), (44, 28), (56, 34), (48, 40), (10, 20)):
        c.rect(x, y, 2, 2, K[4])


@book("house")
def _(c):
    c.rect(0, 0, 64, 30, B[4])
    c.disc(54, 7, 5, G[3])
    c.poly([(0, 30), (18, 22), (40, 29), (64, 23), (64, 44), (0, 44)], L[3])
    c.poly([(30, 34), (38, 34), (46, 44), (26, 44)], N[3])
    c.rect(20, 18, 26, 17, N[4]).poly([(16, 19), (24, 8), (43, 8), (50, 19)], R[1])
    c.rect(38, 4, 5, 8, N[1])
    c.rect(30, 24, 7, 11, N[2]).rect(23, 22, 5, 6, W[3]).rect(39, 22, 5, 6, W[3])
    c.disc(8, 20, 7, L[2], 8).rect(7, 27, 3, 8, N[1])
    c.disc(45, 2, 4, K[3], 2).disc(51, 0, 4, K[3], 2)
    c.rect(52, 36, 3, 3, R[2]).rect(58, 39, 3, 3, G[3]).rect(12, 38, 3, 3, V[3]).rect(4, 40, 3, 3, R[2])


@book("wave")
def _(c):
    c.rect(0, 0, 64, 44, G[4])
    c.disc(47, 13, 8, R[2])
    c.rect(0, 30, 64, 14, W[1])
    c.poly([(0, 34), (0, 14), (10, 6), (24, 4), (34, 10), (36, 18), (30, 14), (24, 16), (22, 24), (28, 32), (40, 34)], W[2])
    c.poly([(8, 10), (22, 4), (34, 9), (37, 19), (31, 12), (22, 10), (14, 14)], K[4])
    c.poly([(4, 34), (6, 20), (12, 16), (12, 26), (20, 34)], W[3])
    c.poly([(40, 30), (58, 30), (54, 35), (44, 35)], N[1]).rect(48, 18, 2, 12, N[0]).poly([(50, 18), (58, 28), (50, 28)], N[4])
    c.rect(26, 38, 16, 2, W[2]).rect(46, 40, 14, 2, W[2]).rect(4, 39, 12, 2, W[2])


@book("mushroom")
def _(c):
    c.rect(0, 0, 64, 44, L[0])
    for x in (4, 18, 44, 56):
        c.rect(x, 0, 5, 38, L[1])
    c.rect(0, 34, 64, 10, L[2])
    c.poly([(24, 20), (38, 20), (40, 40), (22, 40)], N[4]).disc(31, 17, 18, R[2], 12).rect(13, 18, 36, 12, N[4])
    c.rect(13, 18, 11, 12, L[0]).rect(38, 18, 11, 12, L[0]).rect(18, 18, 5, 12, L[1]).rect(44, 18, 5, 12, L[1])
    c.disc(31, 18, 18, R[1], 3)
    c.disc(22, 11, 3, K[4]).disc(33, 8, 3, K[4]).disc(41, 13, 3, K[4])
    c.rect(28, 27, 6, 11, O[1]).rect(26, 24, 2, 2, G[4])
    c.rect(50, 28, 4, 10, N[4]).disc(52, 27, 6, G[3], 4)
    c.disc(8, 26, 2, G[4]).disc(58, 16, 2, G[4])
    crabby(c, 38, 34)


@book("train")
def _(c):
    c.rect(0, 0, 64, 16, G[4]).rect(0, 16, 64, 12, O[4])
    c.poly([(0, 28), (12, 16), (26, 26), (40, 14), (56, 25), (64, 20), (64, 34), (0, 34)], V[2])
    c.rect(0, 30, 64, 14, B[2])
    c.rect(0, 25, 64, 4, N[1])
    for x in (4, 22, 40, 58):
        c.rect(x, 29, 5, 15, N[1])
    c.rect(33, 14, 16, 8, L[1]).rect(43, 9, 9, 13, L[1]).rect(45, 11, 5, 4, G[4]).rect(42, 7, 11, 2, K[0]).rect(35, 9, 3, 5, K[0])
    for x in (15, 0):
        c.rect(x, 12, 14, 10, R[1]).rect(x + 2, 14, 4, 4, G[4]).rect(x + 8, 14, 4, 4, G[4])
    for x in (2, 9, 17, 24, 35, 41, 47):
        c.rect(x, 22, 4, 3, K[0])
    c.disc(32, 5, 4, K[4], 2).disc(24, 2, 5, K[4], 2)


@book("pagoda")
def _(c):
    c.rect(0, 0, 64, 44, B[1])
    c.disc(44, 12, 9, G[4])
    c.poly([(0, 34), (16, 24), (34, 34), (50, 26), (64, 32), (64, 44), (0, 44)], B[2])
    for i, w in enumerate((6, 8, 10)):
        y = 6 + i * 10
        c.rect(24 - w, y + 4, w * 2, 6, N[4]).poly([(24 - w - 5, y + 5), (24 - w, y), (24 + w, y), (24 + w + 5, y + 5)], R[1])
        c.rect(22, y + 6, 4, 4, G[3])
    c.rect(23, 1, 2, 5, G[2])
    c.disc(10, 37, 14, K[4], 4).disc(28, 39, 16, K[4], 5).disc(54, 38, 14, K[4], 4).rect(0, 40, 64, 4, K[4])
    c.disc(56, 22, 6, K[3], 2).disc(6, 14, 6, K[3], 2)
    c.rect(50, 30, 2, 9, N[1]).disc(51, 28, 5, V[4], 4)


@book("snail")
def _(c):
    c.rect(0, 0, 64, 32, L[4]).rect(0, 32, 64, 12, L[2])
    c.poly([(12, 30), (12, 34), (52, 34), (48, 30)], N[3]).poly([(12, 34), (10, 22), (16, 20), (22, 30), (22, 34)], N[3])
    c.rect(9, 13, 2, 9, N[3]).rect(15, 12, 2, 9, N[3]).rect(8, 11, 4, 3, K[0]).rect(14, 10, 4, 3, K[0])
    c.disc(34, 20, 13, O[1]).disc(35, 20, 9, G[3]).disc(35, 21, 5, O[1]).disc(36, 21, 2, G[4])
    c.rect(56, 14, 2, 20, L[1]).disc(57, 11, 6, V[3]).disc(57, 11, 2, G[4]).poly([(57, 28), (63, 22), (62, 28)], L[1])
    c.rect(4, 37, 8, 2, L[1]).rect(30, 39, 10, 2, L[1])


# ---- where he paints
@new("studio", 320, 180)
def _(c):
    c.rect(0, 0, 320, 180, wood[7])
    for x in range(6, 320, 24):
        c.rect(x, 0, 2, 118, wood[6])
    c.rect(0, 118, 320, 4, wood[3]).rect(0, 122, 320, 26, wood[4])
    for x in range(6, 320, 30):
        c.rect(x, 126, 22, 18, wood[5])
    c.rect(0, 148, 320, 3, wood[2])
    for i in range(3):
        c.rect(0, 151 + i * 10, 320, 10, wood[3 + i % 2])
    for i in range(12):
        c.rect(i * 29 + (i % 3) * 7, 151 + i % 3 * 10, 1, 10, wood[2])
    c.rect(0, 160, 320, 1, wood[2]).rect(0, 170, 320, 1, wood[2])
    # small pictures, seen from the side of the big one
    c.rect(2, 20, 8, 12, wood[2]).rect(3, 21, 6, 10, sea[5])


@new("lawn", 320, 60)
def _(c):
    c.rect(0, 0, 320, 60, grass[4])
    for i in range(46):
        x, y = i * 53 % 320, 4 + i * 29 % 52
        c.rect(x, y, 3, 1, grass[5]).rect(x + 1, y - 1, 1, 1, grass[5])
    for i in range(22):
        x, y = i * 97 % 316, 8 + i * 41 % 46
        col = (gold[4], pink[4], grey[7], blue[6])[i % 4]
        c.rect(x, y, 2, 2, col).rect(x, y + 2, 1, 2, grass[2])
    c.rect(0, 0, 320, 2, grass[3])


@new("easel", 220, 180)
def _(c):
    # legs, then the clamp, the board and the ledge
    c.poly([(40, 140), (48, 140), (34, 180), (26, 180)], wood[2]).poly([(172, 140), (180, 140), (194, 180), (186, 180)], wood[2])
    c.rect(106, 0, 10, 180, wood[2]).rect(106, 0, 3, 180, wood[3])
    c.rect(11, 7, 202, 142, wood[2]).rect(10, 6, 202, 142, wood[7]).rect(10, 6, 202, 2, wood[8]).rect(10, 146, 202, 2, wood[5])
    c.rect(100, 2, 22, 6, wood[3]).rect(100, 7, 22, 1, wood[1])
    c.rect(2, 150, 216, 6, wood[3]).rect(2, 150, 216, 2, wood[4]).rect(2, 156, 216, 2, wood[1])


@new("jar", 18, 24, at=(9, 24))
def _(c):
    c.line(5, 14, 2, 2, wood[4], 1).rect(1, 0, 3, 4, wood[6]).rect(1, 0, 3, 2, blue[4])
    c.line(9, 14, 9, 1, wood[3], 1).rect(8, 0, 3, 5, grey[5]).rect(8, 0, 3, 2, red[4])
    c.line(12, 14, 16, 4, wood[4], 1).rect(14, 2, 3, 4, gold[4])
    c.rect(3, 12, 12, 12, sea[5]).rect(3, 12, 12, 2, sea[6]).rect(4, 17, 10, 6, blue[5]).rect(3, 23, 12, 1, sea[3])


@new("tubes", 40, 8, at=(20, 8))
def _(c):
    for i, col in enumerate((red[4], gold[4], blue[4], green[4])):
        x = i * 10
        c.rect(x, 3, 6, 4, grey[6]).rect(x + 1, 3, 3, 4, col).rect(x + 6, 4, 2, 2, ink[2]).rect(x, 7, 7, 1, wood[1])


@new("cloth", 18, 9, at=(9, 9))
def _(c):
    c.poly([(0, 9), (2, 3), (8, 1), (15, 3), (18, 9)], grey[6]).rect(4, 4, 3, 2, blue[5]).rect(10, 5, 4, 2, red[5]).rect(7, 7, 2, 1, gold[4])


# ---- the tin and the tray
@new("tin", 98, 56)
def _(c):
    c.rrect(0, 0, 98, 56, ink[1], 2).rrect(1, 1, 96, 54, grey[6], 2).rect(3, 3, 92, 50, ink[2])


@new("tray", 98, 36)
def _(c):
    c.rrect(0, 0, 98, 36, wood[1], 2).rrect(1, 1, 96, 34, wood[4], 2)
    for j in range(2):
        for i in range(6):
            c.rect(2 + i * 16, 2 + j * 16, 15, 15, wood[2])


# ---- the tools, twelve pixels, in the middle of a compartment
def tool(name):
    return new("t_" + name, 12, 12, at=(6, 6))


@tool("pencil")
def _(c):
    c.line(3, 8, 9, 2, gold[3], 3).rect(9, 1, 2, 2, red[4]).rect(1, 9, 2, 2, ink[1]).rect(2, 8, 2, 2, wood[7])


@tool("brush")
def _(c):
    c.line(6, 5, 10, 1, wood[5], 2).rect(4, 5, 3, 3, grey[5]).rect(2, 7, 3, 3, crab[4]).rect(1, 9, 2, 2, crab[3])


@tool("broad")
def _(c):
    c.rect(5, 0, 3, 4, wood[5]).rect(2, 4, 9, 2, grey[5]).rect(2, 6, 9, 4, sea[5]).rect(2, 10, 2, 1, sea[5]).rect(5, 10, 3, 1, sea[4]).rect(9, 10, 2, 1, sea[5])


@tool("spray")
def _(c):
    c.rect(5, 3, 6, 9, blue[5]).rect(5, 6, 6, 3, grey[7]).rect(6, 1, 4, 2, grey[4])
    for x, y in ((3, 1), (1, 0), (1, 3), (3, 4), (0, 6)):
        c.rect(x, y, 1, 1, pink[3])


@tool("bucket")
def _(c):
    c.poly([(2, 5), (7, 1), (11, 6), (6, 10)], grey[5]).line(2, 5, 7, 1, grey[3], 1).rect(1, 6, 2, 5, red[4]).rect(2, 5, 3, 2, red[4]).curve([(4, 3), (6, 0), (9, 3)], ink[4], 1)


@tool("line")
def _(c):
    c.line(2, 9, 9, 2, wood[7], 2).rect(1, 9, 3, 3, gold[4]).rect(9, 1, 3, 3, gold[4])


@tool("ring")
def _(c):
    c.ring(6, 6, 5, mint[2], 2)


@tool("stamp")
def _(c):
    c.rect(4, 0, 4, 3, wood[5]).rect(5, 3, 2, 3, wood[4]).rect(2, 6, 8, 3, red[4]).rect(1, 9, 10, 2, red[3])


@tool("pick")
def _(c):
    c.line(2, 9, 7, 4, sea[6], 2).rect(6, 2, 4, 4, ink[4]).rect(8, 1, 3, 3, red[4]).rect(1, 10, 2, 2, pink[3])


@tool("mirror")
def _(c):
    c.rect(5, 0, 2, 12, grey[5]).poly([(0, 9), (4, 3), (4, 9)], orange[3]).poly([(12, 9), (8, 3), (8, 9)], orange[4])


@tool("mirror4")
def _(c):
    c.rect(5, 0, 2, 12, grey[5]).rect(0, 5, 12, 2, grey[5])
    for x, y in ((1, 1), (8, 1), (1, 8), (8, 8)):
        c.rect(x, y, 3, 3, orange[3 + (x > 4)])


@tool("undo")
def _(c):
    c.poly([(0, 5), (5, 1), (5, 9)], wood[7]).rect(5, 4, 5, 2, wood[7]).rect(9, 5, 2, 5, wood[7]).rect(5, 9, 5, 2, wood[7])


@tool("redo")
def _(c):
    c.poly([(12, 5), (7, 1), (7, 9)], wood[7]).rect(2, 4, 5, 2, wood[7]).rect(1, 5, 2, 5, wood[7]).rect(2, 9, 5, 2, wood[7])


# a frame for the finished picture: 64 x 44 in the middle of it
@new("frame", 78, 58, at=(7, 7))
def _(c):
    c.rect(0, 0, 78, 58, wood[2]).rect(1, 1, 76, 56, gold[2]).rect(1, 1, 76, 2, gold[3]).rect(3, 3, 72, 52, wood[2]).rect(4, 4, 70, 50, grey[6])
    c.rect(7, 7, 64, 44, 0)
