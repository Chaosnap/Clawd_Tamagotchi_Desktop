"""Drawing library of the game's art (Python standard library only). A Canvas holds colour numbers of palette.py, 0 is transparent.

Drawing outside is clipped. Most methods return the canvas, so calls can be chained. Light comes from the upper left."""
import json, math, os, random, struct, zlib
from palette import *  # noqa: F401,F403
from palette import DOWN, GLOW, RGB, START, UP

BAYER = (0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5)
LIGHT = (-0.48, -0.66, 0.58)
TINY = {}
for _g in """A.#.#.#####.##.#|B##.#.###.#.###.|C.###..#..#...##|D##.#.##.##.###.|E####..##.#..###|F####..##.#..#..|G.###..#.##.#.##|H#.##.#####.##.#|I###.#..#..#.###|J..#..#..##.#.#.
K#.##.###.#.##.#|L#..#..#..#..###|M#.########.##.#|N##.#.##.##.##.#|O.#.#.##.##.#.#.|P##.#.###.#..#..|Q.#.#.##.#.#...#|R##.#.###.#.##.#|S.###...#...###.|T###.#..#..#..#.
U#.##.##.##.####|V#.##.##.##.#.#.|W#.##.########.#|X#.##.#.#.#.##.#|Y#.##.#.#..#..#.|Z###..#.#.#..###|0####.##.##.####|1.#.##..#..#.###|2##...#.#.#..###|3##...#.#...###.
4#.##.####..#..#|5####..##...###.|6.###..####.####|7###..#.#..#..#.|8####.#####.####|9####.####..###.|.............#.|:....#.....#....|!.#..#..#.....#.|?##...#.#.....#.|-......###......
+....#.###.#....|/..#..#.#.#..#..|_............###|=...###...###...|#...""".replace("\n", "|").split("|"):
    if len(_g) == 16:
        TINY[_g[0]] = [_g[1 + 3 * i:4 + 3 * i] for i in range(5)]


def clamp(v, a, b):
    return a if v < a else b if v > b else v


def hashed(*v):
    """0..1, the same for the same numbers."""
    h = 2166136261
    for x in v:
        h = ((h ^ (int(x) & 0xFFFFFFFF)) * 16777619) & 0xFFFFFFFF
        h ^= h >> 13
    h = (h * 0x5BD1E995) & 0xFFFFFFFF
    return ((h ^ h >> 15) & 0xFFFFFF) / 0x1000000


class Canvas:
    """at: where the point (0, 0) of the drawing lies; it is also the anchor of the finished sprite."""
    __slots__ = ("w", "h", "p", "ox", "oy")

    def __init__(self, w, h, fill=0, at=(0, 0)):
        self.w, self.h, self.p = w, h, bytearray([fill]) * (w * h)
        self.ox, self.oy = at

    # ---- pixels and copies
    def set(self, x, y, c):
        x, y = int(x) + self.ox, int(y) + self.oy
        if 0 <= x < self.w and 0 <= y < self.h:
            self.p[y * self.w + x] = c
        return self

    def get(self, x, y):
        x, y = x + self.ox, y + self.oy
        return self.p[y * self.w + x] if 0 <= x < self.w and 0 <= y < self.h else 0

    def copy(self):
        c = Canvas(self.w, self.h, 0, (self.ox, self.oy))
        c.p[:] = self.p
        return c

    def paste(self, o, x, y, flip=False, under=False, only=None):
        """Puts the upper left corner of o at (x, y). only: colours of this canvas that may be painted over."""
        x, y = x + self.ox, y + self.oy
        for j in range(max(0, -y), min(o.h, self.h - y)):
            row = o.p[j * o.w:(j + 1) * o.w]
            if flip:
                row = row[::-1]
            q = (y + j) * self.w + x
            for i in range(max(0, -x), min(o.w, self.w - x)):
                if row[i] and not (under and self.p[q + i]) and (only is None or self.p[q + i] in only):
                    self.p[q + i] = row[i]
        return self

    def put(self, o, x, y, flip=False, under=False):
        """Puts the origin of o at (x, y)."""
        return self.paste(o, x - (o.w - 1 - o.ox if flip else o.ox), y - o.oy, flip, under)

    def flip(self):
        c = Canvas(self.w, self.h, 0, (self.w - 1 - self.ox, self.oy))
        for j in range(self.h):
            c.p[j * self.w:(j + 1) * self.w] = self.p[j * self.w:(j + 1) * self.w][::-1]
        return c

    def twin(self, under=False):
        """Adds the mirror image: x becomes -1 - x. Draw the left half, then call this."""
        return self.paste(self.flip(), self.ox - self.w, -self.oy, under=under)

    def upside(self):
        c = Canvas(self.w, self.h, 0, (self.ox, self.h - 1 - self.oy))
        for j in range(self.h):
            c.p[j * self.w:(j + 1) * self.w] = self.p[(self.h - 1 - j) * self.w:(self.h - j) * self.w]
        return c

    def crop(self, x, y, w, h):
        """Part of the picture, x and y counted from the upper left corner."""
        return Canvas(w, h).paste(self, -x, -y)

    def big(self, n=2):
        c = Canvas(self.w * n, self.h * n)
        for j in range(self.h):
            row = b"".join(bytes([v]) * n for v in self.p[j * self.w:(j + 1) * self.w])
            for k in range(n):
                c.p[(j * n + k) * c.w:(j * n + k + 1) * c.w] = row
        return c

    def bounds(self):
        ys = [j for j in range(self.h) if any(self.p[j * self.w:(j + 1) * self.w])]
        if not ys:
            return 0, 0, 1, 1
        x0, x1 = self.w, 0
        for j in ys:
            row = self.p[j * self.w:(j + 1) * self.w]
            s = row.lstrip(b"\0")
            x0 = min(x0, self.w - len(s))
            x1 = max(x1, len(row.rstrip(b"\0")))
        return x0, ys[0], x1 - x0, ys[-1] - ys[0] + 1

    # ---- flat shapes
    def rect(self, x, y, w, h, c):
        x, y, w, h = int(x) + self.ox, int(y) + self.oy, int(w), int(h)
        a, b = max(0, x), min(self.w, x + w)
        if b > a:
            row = bytes([c]) * (b - a)
            for j in range(max(0, y), min(self.h, y + h)):
                self.p[j * self.w + a:j * self.w + b] = row
        return self

    def frame(self, x, y, w, h, c, t=1):
        return self.rect(x, y, w, t, c).rect(x, y + h - t, w, t, c).rect(x, y, t, h, c).rect(x + w - t, y, t, h, c)

    def rrect(self, x, y, w, h, c, r=1):
        """Rectangle with cut corners."""
        for j in range(h):
            e = min(j, h - 1 - j)
            k = 0 if e >= r else math.ceil(r - math.sqrt(r * r - (r - e) ** 2) - 1e-6)
            self.rect(x + k, y + j, w - 2 * k, 1, c)
        return self

    def line(self, x0, y0, x1, y1, c, t=1):
        x0, y0, x1, y1 = int(x0), int(y0), int(x1), int(y1)
        dx, dy, sx, sy = abs(x1 - x0), -abs(y1 - y0), 1 if x0 < x1 else -1, 1 if y0 < y1 else -1
        e = dx + dy
        while True:
            self.rect(x0 - (t - 1) // 2, y0 - (t - 1) // 2, t, t, c)
            if x0 == x1 and y0 == y1:
                return self
            f = 2 * e
            if f >= dy:
                e += dy
                x0 += sx
            if f <= dx:
                e += dx
                y0 += sy

    def curve(self, pts, c, t=1):
        """A smooth line through the points (Catmull-Rom)."""
        p, last = [pts[0], *pts, pts[-1]], None
        for i in range(1, len(p) - 2):
            (ax, ay), (bx, by), (cx, cy), (dx, dy) = p[i - 1:i + 3]
            n = max(2, int(abs(cx - bx) + abs(cy - by)))
            for k in range(n + 1):
                u = k / n
                q = [.5 * (2 * b + (e - a) * u + (2 * a - 5 * b + 4 * e - d) * u * u + (3 * b - a - 3 * e + d) * u ** 3) for a, b, e, d in ((ax, bx, cx, dx), (ay, by, cy, dy))]
                now = (round(q[0]), round(q[1]))
                if last and now != last:
                    self.line(*last, *now, c, t)
                last = now
        return self

    def poly(self, pts, c):
        n = len(pts)
        for y in range(max(-self.oy, math.floor(min(p[1] for p in pts))), min(self.h - self.oy, math.ceil(max(p[1] for p in pts)) + 1)):
            xs = []
            for k in range(n):
                (x0, y0), (x1, y1) = pts[k], pts[(k + 1) % n]
                if (y0 <= y < y1) or (y1 <= y < y0):
                    xs.append(x0 + (y - y0) * (x1 - x0) / (y1 - y0))
            xs.sort()
            for a, b in zip(xs[::2], xs[1::2]):
                self.rect(round(a), y, round(b) - round(a) + 1, 1, c)
        for k in range(n):
            self.line(*pts[k], *pts[(k + 1) % n], c)
        return self

    def disc(self, cx, cy, r, c, ry=None):
        ry = ry or r
        for y in range(math.floor(cy - ry), math.ceil(cy + ry) + 1):
            for x in range(math.floor(cx - r), math.ceil(cx + r) + 1):
                if ((x - cx) / (r + .2)) ** 2 + ((y - cy) / (ry + .2)) ** 2 <= 1:
                    self.set(x, y, c)
        return self

    def ring(self, cx, cy, r, c, t=1, ry=None):
        ry = ry or r
        for y in range(math.floor(cy - ry) - 1, math.ceil(cy + ry) + 2):
            for x in range(math.floor(cx - r) - 1, math.ceil(cx + r) + 2):
                if ((x - cx) / (r + .2)) ** 2 + ((y - cy) / (ry + .2)) ** 2 <= 1 and ((x - cx) / max(.1, r - t + .2)) ** 2 + ((y - cy) / max(.1, ry - t + .2)) ** 2 > 1:
                    self.set(x, y, c)
        return self

    # ---- shaded shapes
    def ball(self, cx, cy, rx, ry, ramp, lo=0, hi=None, d=0.0, cut=None):
        """Ellipsoid in shades lo..hi of a ramp; d: how much the borders between shades are dithered; cut(x, y) -> False leaves a pixel out."""
        hi = len(ramp) - 1 if hi is None else hi
        for y in range(math.floor(cy - ry), math.ceil(cy + ry) + 1):
            for x in range(math.floor(cx - rx), math.ceil(cx + rx) + 1):
                u, v = (x - cx) / (rx + .3), (y - cy) / (ry + .3)
                r = u * u + v * v
                if r <= 1 and (cut is None or cut(x, y)):
                    i = u * LIGHT[0] + v * LIGHT[1] + math.sqrt(1 - r) * LIGHT[2]
                    self.set(x, y, ramp[math.floor(lo + clamp((i + .42) / 1.36, 0, .999) * (hi - lo + 1) + (BAYER[(y & 3) * 4 + (x & 3)] / 16 - .47) * d)])
        return self

    def tube(self, x, y, w, h, ramp, lo=0, hi=None, flat=False):
        """Upright cylinder; flat: lying."""
        hi = len(ramp) - 1 if hi is None else hi
        n = h if flat else w
        for k in range(n):
            u = (k + .5) / n * 2 - 1
            i = u * -.55 + math.sqrt(1 - u * u) * .75
            c = ramp[math.floor(lo + clamp((i + .5) / 1.45, 0, .999) * (hi - lo + 1))]
            self.rect(x, y + k, w, 1, c) if flat else self.rect(x + k, y, 1, h, c)
        return self

    def box(self, x, y, w, h, ramp, k, e=1, hi=1, lo=1):
        """Flat plate with a lit upper and left edge and a dark lower and right one."""
        self.rect(x, y, w, h, ramp[k])
        self.rect(x, y + h - e, w, e, ramp[k - lo]).rect(x + w - e, y, e, h, ramp[k - lo])
        return self.rect(x, y, w, e, ramp[k + hi]).rect(x, y, e, h - e, ramp[k + hi])

    def slab(self, x, y, w, d, h, ramp, k, edge=True):
        """A block seen from above: top face d deep, front face h high. (x, y) is the back left corner of the top."""
        self.rect(x, y, w, d, ramp[k + 1]).rect(x, y + d, w, h, ramp[k])
        if edge:
            self.rect(x, y, w, 1, ramp[k + 2]).rect(x, y + d - 1, w, 1, ramp[k + 2]).rect(x, y + d, w, 1, ramp[k - 1])
            self.rect(x, y + d + h - 1, w, 1, ramp[k - 2]).rect(x + w - 1, y + d, 1, h, ramp[k - 1]).rect(x, y + d + 1, 1, h - 2, ramp[k + 1])
        return self

    def grad(self, x, y, w, h, ramp, k0, k1, side=False, d=1.0):
        """Shade k0 at the top (left) to k1 at the bottom (right), dithered."""
        n = (w if side else h) - 1 or 1
        x, y = x + self.ox, y + self.oy
        for j in range(max(0, y), min(self.h, y + h)):
            for i in range(max(0, x), min(self.w, x + w)):
                t = (i - x if side else j - y) / n
                self.p[j * self.w + i] = ramp[math.floor(k0 + (k1 - k0) * t + .5 + (BAYER[(j & 3) * 4 + (i & 3)] / 16 - .47) * d)]
        return self

    def clump(self, cx, cy, r, ramp, lo, hi, seed=1, ry=None, leaf=3):
        """A tuft of foliage: many small leaves, dark below, light above."""
        ry = ry or r
        rnd = random.Random(seed)
        self.disc(cx, cy, r * .82, ramp[lo], ry * .82)
        n = int(r * ry * 1.15 / leaf * 2)
        spots = []
        for _ in range(n):
            a, q = rnd.random() * math.tau, math.sqrt(rnd.random())
            u, v = math.cos(a) * q, math.sin(a) * q
            spots.append((-(u * LIGHT[0] + v * LIGHT[1]) * -1 + rnd.random() * .5, u, v))
        spots.sort()
        for s, u, v in spots:
            k = lo + clamp((s + .75) / 1.9, 0, .999) * (hi - lo + 1)
            x, y = round(cx + u * r), round(cy + v * ry)
            c = ramp[math.floor(k)]
            self.rect(x - 1, y, leaf, 1, c).rect(x, y - 1, leaf - 1, 1, c)
        return self

    def foliage(self, balls, ramp, seed=1, lo=0, hi=None, rough=.42, leaf=3, sun=.62):
        """A crown of leaves: balls (x, y, r) or (x, y, rx, ry) in one light, ragged at the border, dark where two balls meet."""
        hi = len(ramp) - 1 if hi is None else hi
        balls = [b if len(b) == 4 else (*b, b[2]) for b in balls]
        x0, x1 = min(b[0] - b[2] for b in balls), max(b[0] + b[2] for b in balls)
        y0, y1 = min(b[1] - b[3] for b in balls), max(b[1] + b[3] for b in balls)
        for y in range(math.floor(y0) - 2, math.ceil(y1) + 3):
            for x in range(math.floor(x0) - 2, math.ceil(x1) + 3):
                cx, cy = (x + (y // 2 % 2) * (leaf // 2)) // leaf, y // 2
                j, k = hashed(cx, cy, seed) - .5, hashed(cx, cy, seed + 77) - .5
                u, v, best, second, light = x + j * 5, y + k * 4, -99, -99, 0
                for bx, by, rx, ry in balls:
                    a, b = (u - bx) / rx, (v - by) / ry
                    d = a * a + b * b
                    if d < 1:
                        n = math.sqrt(1 - d)
                        z = n * min(rx, ry) + by * .35
                        if z > best:
                            best, second, light = z, best, a * LIGHT[0] + b * LIGHT[1] + n * LIGHT[2]
                        elif z > second:
                            second = z
                if best > -99:
                    i = light * sun + (y1 - y) / (y1 - y0) * .34 + (x1 - x) / (x1 - x0) * .14 + j * rough - (.2 if best - second < 1.6 else 0)
                    self.set(x, y, ramp[math.floor(lo + clamp((i + .08) / 1.02, 0, .999) * (hi - lo + 1))])
        return self

    def shingles(self, x, y, w, h, ramp, k, tw=8, th=6, seed=1, lean0=0, lean1=0):
        """Roof tiles in rows; lean0 and lean1: how far the left and right border move out from top to bottom."""
        for r in range(0, h, th):
            for j in range(r, min(h, r + th)):
                a, b = x - lean0 * j // max(1, h - 1), x + w + lean1 * j // max(1, h - 1)
                for i in range(a, b):
                    q = (i - x + (r // th % 2) * (tw // 2)) // tw
                    e = (i - x + (r // th % 2) * (tw // 2)) % tw
                    s = k + (hashed(seed, q, r) > .72) - (hashed(seed, q, r, 3) > .8)
                    if j - r == th - 1:
                        s = k - 2 if e in (0, tw - 1) else k - 1
                    elif e == 0:
                        s -= 1
                    elif j == r:
                        s = k - 2 if r else s + 1
                    elif j - r == 1:
                        s += 1
                    self.set(i, y + j, ramp[s])
        return self

    # ---- texture
    def dither(self, x, y, w, h, c, amount, only=None):
        """amount/16 of the pixels get colour c."""
        x, y = x + self.ox, y + self.oy
        for j in range(max(0, y), min(self.h, y + h)):
            for i in range(max(0, x), min(self.w, x + w)):
                q = j * self.w + i
                if BAYER[(j & 3) * 4 + (i & 3)] < amount and self.p[q] and (only is None or self.p[q] in only):
                    self.p[q] = c
        return self

    def shade(self, x, y, w, h, by=-1, amount=16):
        """Moves painted pixels along their ramp: by < 0 darker."""
        t = DOWN if by < 0 else UP
        x, y = x + self.ox, y + self.oy
        for j in range(max(0, y), min(self.h, y + h)):
            for i in range(max(0, x), min(self.w, x + w)):
                if BAYER[(j & 3) * 4 + (i & 3)] < amount:
                    q = j * self.w + i
                    for _ in range(abs(by)):
                        self.p[q] = t[self.p[q]]
        return self

    def speckle(self, x, y, w, h, c, density, seed=1, only=None, size=1):
        rnd = random.Random(seed)
        for _ in range(int(w * h * density)):
            i, j = x + rnd.randrange(w), y + rnd.randrange(h)
            if self.get(i, j) and (only is None or self.get(i, j) in only):
                self.rect(i, j, size, 1, c)
        return self

    def grain(self, x, y, w, h, ramp, k, seed=1, upright=False, density=.05):
        """Wood: short strokes one shade darker, a few lighter."""
        rnd = random.Random(seed)
        for _ in range(int(w * h * density / 5) + 1):
            n = rnd.randint(3, 10)
            c = ramp[k - 1] if rnd.random() < .75 else ramp[k + 1]
            if upright:
                i, j = x + rnd.randrange(w), y + rnd.randrange(max(1, h - 2))
                self.rect(i, j, 1, min(n, y + h - j), c)
            else:
                i, j = x + rnd.randrange(max(1, w - 2)), y + rnd.randrange(h)
                self.rect(i, j, min(n, x + w - i), 1, c)
        return self

    def planks(self, x, y, w, h, ramp, k, n, seed=1, upright=True):
        """Boards n pixels wide with dark gaps."""
        for q, i in enumerate(range(0, w if upright else h, n)):
            s = k + (hashed(seed, q) > .7) - (hashed(seed, q, 5) > .8)
            a, b = (x + i, y) if upright else (x, y + i)
            ww, hh = (min(n, w - i), h) if upright else (w, min(n, h - i))
            self.rect(a, b, ww, hh, ramp[s]).grain(a, b, ww, hh, ramp, s, seed * 31 + q, upright)
            self.rect(a, b, 1 if upright else ww, hh if upright else 1, ramp[s + 1])
            self.rect(a + (ww - 1 if upright else 0), b + (0 if upright else hh - 1), 1 if upright else ww, hh if upright else 1, ramp[k - 2])
        return self

    def bricks(self, x, y, w, h, ramp, k, bw=10, bh=5, seed=1):
        self.rect(x, y, w, h, ramp[k - 1])
        for r in range(0, h, bh):
            for q, i in enumerate(range(-(bw // 2) * (r // bh % 2), w, bw)):
                a, b = max(0, i), min(w, i + bw - 1)
                if b > a:
                    s = k + (hashed(seed, r, q) > .75) - (hashed(seed, r, q, 9) > .8)
                    hh = min(bh - 1, h - r)
                    self.rect(x + a, y + r, b - a, hh, ramp[s]).rect(x + a, y + r, b - a, 1, ramp[s + 1])
        return self

    # ---- whole pictures
    def recolor(self, m):
        """m: {ramp or colour: ramp or colour}."""
        t = bytearray(range(256))
        for a, b in m.items():
            if isinstance(a, tuple):
                for i in range(len(a)):
                    t[a[i]] = b[round(i * (len(b) - 1) / max(1, len(a) - 1))] if isinstance(b, tuple) else b
            else:
                t[a] = b
        c = Canvas(self.w, self.h, 0, (self.ox, self.oy))
        c.p = bytearray(self.p.translate(bytes(t)))
        return c

    def outline(self, c=None, corners=False):
        """Paints c, or the darkest shade of the neighbour, around everything."""
        o, w = self.copy(), self.w
        near = ((1, 0), (-1, 0), (0, 1), (0, -1)) + (((1, 1), (-1, 1), (1, -1), (-1, -1)) if corners else ())
        for y in range(self.h):
            for x in range(w):
                if not self.p[y * w + x]:
                    for dx, dy in near:
                        v = self.get(x + dx - self.ox, y + dy - self.oy)
                        if v:
                            o.p[y * w + x] = c if c is not None else dark(v)
                            break
        return o

    def art(self, x, y, rows, key, n=1):
        """ASCII picture, n pixels per character; '.' and ' ' are transparent."""
        for j, r in enumerate(rows):
            for i, ch in enumerate(r):
                if ch not in ". ":
                    self.rect(x + i * n, y + j * n, n, n, key[ch])
        return self

    def text(self, x, y, s, c):
        """Tiny capitals of 3 x 5 pixels."""
        for ch in s.upper():
            for j, r in enumerate(TINY.get(ch, ())):
                for i in range(3):
                    if r[i] == "#":
                        self.set(x + i, y + j, c)
            x += 4
        return self


def dark(c):
    for _ in range(3):
        c = DOWN[c]
    return c


def art(rows, key, n=1):
    return Canvas(max(len(r) for r in rows) * n, len(rows) * n).art(0, 0, rows, key, n)


# ---- files --------------------------------------------------------------------------------------------------------------------
def png(path, w, h, data, plte=None, clear=True):
    def chunk(t, d):
        return struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
    n = 1 if plte else 3
    raw = b"".join(b"\0" + bytes(data[j * w * n:(j + 1) * w * n]) for j in range(h))
    out = b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 3 if plte else 2, 0, 0, 0))
    if plte:
        out += chunk(b"PLTE", b"".join(bytes(c) for c in plte)) + (chunk(b"tRNS", b"\0") if clear else b"")
    with open(path, "wb") as f:
        f.write(out + chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b""))


class Sheet:
    """Pictures of one kind. add() trims them and keeps the anchor (ax, ay), the point that the game puts at a place."""
    all = []

    def __init__(self, name):
        self.name, self.items = name, []
        Sheet.all.append(self)

    def add(self, name, frames, at=None, tpf=8, **meta):
        """at: anchor in the picture; default: the origin of the canvas, or its bottom centre if that is the corner. tpf: ticks (1/60 s) per frame. meta: anything else that the game wants to know."""
        frames = [frames] if isinstance(frames, Canvas) else list(frames)
        ax, ay = at or ((frames[0].ox, frames[0].oy) if frames[0].ox or frames[0].oy else (frames[0].w // 2, frames[0].h))
        self.items.append((name, [(f.crop(*f.bounds()), ax - f.bounds()[0], ay - f.bounds()[1]) for f in frames], tpf, meta))
        return frames[0]

    def pack(self, folder, sprites):
        width = max(512, max(f.w for _, fs, _, _ in self.items for f, _, _ in fs) + 2)
        cells = sorted(((f, n, i, ax, ay) for n, fs, _, _ in self.items for i, (f, ax, ay) in enumerate(fs)), key=lambda t: (-t[0].h, t[1], t[2]))
        x = y = row = 0
        places = {}
        for f, n, i, ax, ay in cells:
            if x + f.w > width:
                x, y, row = 0, y + row + 1, 0
            places[n, i] = (f, x, y, ax, ay)
            x, row = x + f.w + 1, max(row, f.h)
        c = Canvas(width, y + row)
        for f, a, b, _, _ in places.values():
            c.paste(f, a, b)
        png(os.path.join(folder, self.name + ".png"), c.w, c.h, c.p, RGB)
        for n, fs, tpf, meta in self.items:
            assert n not in sprites, f"two pictures are called {n}"
            sprites[n] = {"s": self.name, "f": [[places[n, i][1], places[n, i][2], f.w, f.h, ax, ay] for i, (f, ax, ay) in enumerate(fs)], **({"t": tpf} if len(fs) > 1 else {}), **meta}
        return c

    def preview(self, folder, scale=2, width=760, bg=(176, 190, 184), under=None):
        """Contact sheets with names, at most 760 x 760 pixels before scaling. under(name): canvas and anchor to show below."""
        x = y = 8
        row, page, cells = 0, [], []
        pages = [cells]
        for n, fs, _, meta in self.items:
            u = under(n) if under else None
            l, t = max(ax for _, ax, _ in fs), max(ay for _, _, ay in fs)
            r, b = max(f.w - ax for f, ax, _ in fs), max(f.h - ay for f, _, ay in fs)
            if u:
                l, t, r, b = max(l, u[1]), max(t, u[2]), max(r, u[0].w - u[1]), max(b, u[0].h - u[2])
            w = max((l + r + 3) * len(fs), len(n) * 4 + 6)
            if x + w > width:
                x, y, row = 8, y + row + 14, 0
            if y + t + b + 10 > width:
                x, y, row, cells = 8, 8, 0, []
                pages.append(cells)
            cells.append((n, fs, u, x, y, l, t, r))
            x, row = x + w + 5, max(row, t + b)
        for k, cells in enumerate(pages):
            c = Canvas(width, width)
            for n, fs, u, x, y, l, t, r in cells:
                c.text(x, y, n, INK)
                for i, (f, ax, ay) in enumerate(fs):
                    ox, oy = x + l + i * (l + r + 3), y + 8 + t
                    if u:
                        c.paste(u[0], ox - u[1], oy - u[2])
                    c.paste(f, ox - ax, oy - ay)
            c = c.crop(0, 0, width, min(width, c.bounds()[1] + c.bounds()[3] + 8)).big(scale)
            pal = [bg] + RGB[1:]
            png(os.path.join(folder, f"{self.name}{k + 1 if len(pages) > 1 else ''}.png"), c.w, c.h, c.p, pal, False)


def finish(folder, sheets):
    """Writes every sheet, the atlas and the contact sheets."""
    os.makedirs(folder, exist_ok=True)
    sprites = {}
    for s in Sheet.all:
        c = s.pack(folder, sprites)
        print(f"{s.name}: {len(s.items)} pictures, {sum(len(i[1]) for i in s.items)} frames, {c.w} x {c.h}")
        if sheets:
            s.preview(sheets)
    with open(os.path.join(folder, "atlas.json"), "w", encoding="utf-8") as f:
        f.write('{"ramps":' + json.dumps(START) + ',\n"rgb":' + json.dumps(["%02x%02x%02x" % c for c in RGB]) + ',\n"glow":' + json.dumps(sorted(GLOW)) + ',\n"sprites":{\n')
        f.write(",\n".join(json.dumps(k) + ":" + json.dumps(v, ensure_ascii=False, separators=(",", ":")) for k, v in sorted(sprites.items())) + "\n}}\n")
    print(f"{len(sprites)} sprites, {len(RGB) - 1} colours")
