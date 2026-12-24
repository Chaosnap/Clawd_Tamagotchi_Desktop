"""The icon of the program: python3 art/icon.py [folder]. Small sizes are drawn on their own, large ones are whole multiples of 64 cells."""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from palette import RGB, blue, crab, gold, green, indigo, ink, orange, pink, water, wood  # noqa: E402
import px  # noqa: E402

BODY = ["..CCCCCCCC..", "..CCkCCkCC..", "..CCkCCkCC..", "CCCCCCCCCCCC", "CCCCCCCCCCCC", "..CCCCCCCC..", "..C.C..C.C..", "..C.C..C.C.."]


def draw(n, margin, k, cut):
    """n cells, a tile with a margin, Clawd k times as large, corners cut in steps."""
    a, b = margin, n - margin
    p = [[0] * n for _ in range(n)]
    t = b - a
    bands = [(0, blue[2]), (.2, blue[3]), (.38, pink[3]), (.52, orange[4]), (.63, gold[4])]
    ground = a + round(t * .72)
    for y in range(a, b):
        f = (y - a) / t
        col = [c for q, c in bands if f >= q][-1]
        for x in range(a, b):
            p[y][x] = col
    r = t * .27
    sx, sy = a + t * .5, a + t * .5  # the sun stands behind him
    for y in range(a, ground):
        for x in range(a, b):
            d = ((x + .5 - sx) ** 2 + (y + .5 - sy) ** 2) ** .5
            if d < r:
                p[y][x] = gold[5]
            elif d < r * 1.28 and n > 16:
                p[y][x] = gold[4]
    for y in range(ground, b):
        for x in range(a, b):
            p[y][x] = green[3] if y < ground + max(1, t // 26) else green[2]
    if n >= 32:  # hills and a few blades
        import math
        for x in range(a, b):
            h = round(t * .07 * (1.7 + math.sin((x - a) / t * 9.4 + 2.2)))
            for y in range(ground - h, ground):
                p[y][x] = green[1]
        for x in range(a + 2, b - 2, max(5, t // 7)):
            p[min(b - 2, ground + t // 7 + (x * 7) % 3)][x] = green[4]
    x0, y0 = (n - 12 * k) // 2, ground + max(1, t // 12) - 8 * k + (1 if n > 16 else 0)
    if n > 16:
        for x in range(x0 + k, x0 + 11 * k):
            for y in range(y0 + 8 * k - 1, y0 + 8 * k + max(1, k // 2)):
                p[y][x] = green[0]
    for j, row in enumerate(BODY):
        for i, ch in enumerate(row):
            if ch == ".":
                continue
            for y in range(y0 + j * k, y0 + j * k + k):
                for x in range(x0 + i * k, x0 + i * k + k):
                    p[y][x] = ink[0] if ch == "k" else crab[3]
    for j, c in enumerate(cut):
        for i in range(c):
            for y, x in ((a + j, a + i), (a + j, b - 1 - i), (b - 1 - j, a + i), (b - 1 - j, b - 1 - i)):
                p[y][x] = 0
    return p


def save(path, p, k):
    n = len(p)
    data = []
    for y in range(n * k):
        for x in range(n * k):
            c = p[y // k][x // k]
            data.append(tuple(RGB[c]) + (255,) if c else (0, 0, 0, 0))
    raw = b"".join(b"\0" + bytes(v for q in data[y * n * k:(y + 1) * n * k] for v in q) for y in range(n * k))
    import struct, zlib
    def chunk(t, d):
        return struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
    with open(path, "wb") as f:
        f.write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", n * k, n * k, 8, 6, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b""))


def ico(path, l):
    """An icon file of Windows: small sizes as plain bitmaps, large ones as PNG."""
    import struct
    head, body = struct.pack("<HHH", 0, 1, len(l)), b""
    for s, p in l:
        n, k = len(p), s // len(p)
        if s > 64:
            save(path + ".tmp", p, k)
            d = open(path + ".tmp", "rb").read()
            os.remove(path + ".tmp")
        else:
            d = struct.pack("<IiiHHIIiiII", 40, s, s * 2, 1, 32, 0, 0, 0, 0, 0, 0)
            for y in reversed(range(s)):
                for x in range(s):
                    c = p[y // k][x // k]
                    r, g, b = RGB[c] if c else (0, 0, 0)
                    d += bytes((b, g, r, 255 if c else 0))
            for y in reversed(range(s)):
                row = bytearray((s + 31) // 32 * 4)
                for x in range(s):
                    if not p[y // k][x // k]:
                        row[x // 8] |= 128 >> x % 8
                d += bytes(row)
        head += struct.pack("<BBBBHHII", s & 255, s & 255, 0, 0, 1, 32, len(d), 6 + 16 * len(l) + len(body))
        body += d
    with open(path, "wb") as f:
        f.write(head + body)


def main(d):
    os.makedirs(d, exist_ok=True)
    big, mac = draw(64, 1, 4, [6, 4, 3, 2, 1, 1]), draw(64, 6, 3, [7, 5, 4, 3, 2, 1, 1])
    small, macsmall, tiny = draw(32, 0, 2, [3, 2, 1]), draw(32, 2, 2, [3, 2, 1]), draw(16, 0, 1, [1])
    for s, p in ((16, tiny), (32, small), (48, tiny), (64, big), (128, big), (256, big), (512, big)):
        save(os.path.join(d, f"icon{s}.png"), p, s // len(p))
    ico(os.path.join(d, "icon.ico"), [(16, tiny), (32, small), (48, tiny), (64, big), (128, big), (256, big)])
    for s, p in ((16, tiny), (32, macsmall), (64, mac), (128, mac), (256, mac), (512, mac), (1024, mac)):
        save(os.path.join(d, f"mac{s}.png"), p, s // len(p))


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "assets", "icon"))
