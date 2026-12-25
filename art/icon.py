"""The icon of the program: python3 art/icon.py [folder]. Clawd climbs out of a window of the computer: few flat colours, large pixels.
The picture has 32 x 32 cells, the smallest sizes have one of 16 x 16 of their own. Large tiles have smooth round corners."""
import os, struct, sys, zlib

COL = {"v": "7d6fc4", "k": "17131f", "p": "f3c9d8", "c": "fbf1dc", "d": "f0dcc0", "o": "d97857", "y": "f2b84b", "g": "6fbf8b"}
RGB = {k: tuple(int(v[i:i + 2], 16) for i in (0, 2, 4)) for k, v in COL.items()}
BODY = ["..oooooooo..", "..oooooooo..", "oookooookooo", "oooooooooooo", "..oooooooo..", "..oooooooo..", "..o.o..o.o..", "..o.o..o.o.."]


def grid(n, boxes, x0, y0, k):
    """Boxes of colour, then Clawd with k cells for each of his own."""
    p = [["v"] * n for _ in range(n)]
    for x, y, w, h, c in boxes:
        for j in range(y, y + h):
            for i in range(x, x + w):
                p[j][i] = c
    for j, row in enumerate(BODY):
        for i, c in enumerate(row):
            for y in range(k):
                for x in range(k):
                    if c != ".":
                        p[y0 + j * k + y][x0 + i * k + x] = c
    return p


# the shadow of the window, its frame, the bar with three buttons, the page and the floor of the page; both claws hold the frame
BIG = grid(32, [(5, 7, 24, 21, "k"), (3, 5, 24, 21, "k"), (4, 6, 22, 4, "p"), (4, 11, 22, 14, "c"), (4, 20, 22, 5, "d"),
                (17, 7, 2, 2, "g"), (20, 7, 2, 2, "y"), (23, 7, 2, 2, "o")], 3, 13, 2)
TINY = grid(16, [(3, 3, 12, 11, "k"), (2, 2, 12, 11, "k"), (3, 3, 10, 2, "p"), (3, 6, 10, 6, "c"), (3, 10, 10, 2, "d"),
                 (8, 3, 1, 1, "g"), (10, 3, 1, 1, "y"), (12, 3, 1, 1, "o")], 2, 6, 1)


def tile(p, size, side, corner=0):
    """The grid as a square of so many pixels in the middle of the picture. corner: cells that are cut off in steps; 0: round corners."""
    n, a, out = len(p), (size - side) / 2, []
    q = 4  # points looked at in every direction
    for y in range(size):
        for x in range(size):
            u, v = (x + .5 - a) * n / side, (y + .5 - a) * n / side
            if not (0 <= u < n and 0 <= v < n):
                out.append((0, 0, 0, 0))
                continue
            if corner:
                i, j = min(int(u), n - 1 - int(u)), min(int(v), n - 1 - int(v))
                out.append((0, 0, 0, 0) if i + j < corner else RGB[p[int(v)][int(u)]] + (255,))
                continue
            s, c = 0, [0, 0, 0]
            for j in range(q):
                for i in range(q):
                    fx, fy = (x + (i + .5) / q - a) / side * 2 - 1, (y + (j + .5) / q - a) / side * 2 - 1
                    if abs(fx) < 1 and abs(fy) < 1 and abs(fx) ** 5 + abs(fy) ** 5 < 1:
                        s += 1
                        for k, w in enumerate(RGB[p[int((fy + 1) / 2 * n)][int((fx + 1) / 2 * n)]]):
                            c[k] += w
            out.append(tuple(round(w / s) for w in c) + (round(255 * s / q / q),) if s else (0, 0, 0, 0))
    return out


def inner(p, m):
    """The grid without its outermost cells."""
    return [row[m:-m] for row in p[m:-m]]


def png(size, data):
    raw = b"".join(b"\0" + bytes(v for q in data[y * size:(y + 1) * size] for v in q) for y in range(size))

    def chunk(t, d):
        return struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", size, size, 8, 6, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b"")


def ico(l):
    """An icon file of Windows: small sizes as plain bitmaps, large ones as PNG."""
    head, body = struct.pack("<HHH", 0, 1, len(l)), b""
    for s, data in l:
        if s > 64:
            d = png(s, data)
        else:
            d = struct.pack("<IiiHHIIiiII", 40, s, s * 2, 1, 32, 0, 0, 0, 0, 0, 0)
            for y in reversed(range(s)):
                for r, g, b, a in data[y * s:(y + 1) * s]:
                    d += bytes((b, g, r, a))
            for y in reversed(range(s)):
                row = bytearray((s + 31) // 32 * 4)
                for x in range(s):
                    if data[y * s + x][3] < 128:
                        row[x // 8] |= 128 >> x % 8
                d += bytes(row)
        head += struct.pack("<BBBBHHII", s & 255, s & 255, 0, 0, 1, 32, len(d), 6 + 16 * len(l) + len(body))
        body += d
    return head + body


def main(d):
    os.makedirs(d, exist_ok=True)
    done = {16: tile(TINY, 16, 16, 1), 32: tile(BIG, 32, 32, 3), 48: tile(TINY, 48, 48, 1)}
    for s in (64, 128, 256, 512):
        done[s] = tile(BIG, s, s)
    for s, data in done.items():
        open(os.path.join(d, f"icon{s}.png"), "wb").write(png(s, data))
    open(os.path.join(d, "icon.ico"), "wb").write(ico([(s, done[s]) for s in (16, 32, 48, 64, 128, 256)]))
    # a tile of the Mac has a margin; in the small ones a cell is a whole pixel, or two
    mac = {16: done[16], 32: tile(inner(BIG, 2), 32, 28, 3), 64: tile(inner(BIG, 2), 64, 56, 3), 128: tile(BIG, 128, 104), 256: tile(BIG, 256, 208), 512: tile(BIG, 512, 416), 1024: tile(BIG, 1024, 832)}
    for s, data in mac.items():
        open(os.path.join(d, f"mac{s}.png"), "wb").write(png(s, data))


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "assets", "icon"))
