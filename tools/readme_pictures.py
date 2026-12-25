#!/usr/bin/env python3
"""Takes the pictures of the read-me out of a report of the CI (tools/ci.sh) and puts them into docs/img, every pixel twice as large.

    python3 tools/readme_pictures.py [folder with the report, default .ci]

The moving pictures come from the same report if the message of the commit had the word "film" in it. A quick look that was asked for only
some of them, "(look film:title film:title_en)", will do as well: python3 tools/readme_pictures.py .look
"""
import glob
import os
import shutil
import struct
import sys
import zlib

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PICTURES = {
    "rain": "06_plaza_night_rain", "home": "14_living_night", "farm": "210_garden",
    "kitchen": "953_heat_steam_baozi", "feast": "628_play_spring", "wardrobe": "914_page_wardrobe", "mine": "748_mine_level28b",
    "stall": "972_stall_full", "tank": "877_tank_volcano", "easel": "1010_easel_page_done", "wire": "846_wire_job25", "run": "792_run_beach_evening",
    "hunt": "819_hunt_twelve", "darts": "923_darts_180", "map": "942_map_square",
}
SHEETS = {  # four pictures in one, not enlarged
    "titles": ("81_title_room", "82_title_stall", "83_title_spring", "84_title_pier"),
    "fields": ("200_field_spring", "201_field_summer", "202_field_autumn", "203_field_winter"),
    "hours": ("1124_light_day_354", "1127_light_day_720", "1130_light_day_1094", "1133_light_day_1160"),
}
GAP = 6


def load(path):
    b, i, data = open(path, "rb").read(), 8, b""
    while i < len(b):
        n, = struct.unpack(">I", b[i:i + 4])
        kind, body = b[i + 4:i + 8], b[i + 8:i + 8 + n]
        i += 12 + n
        if kind == b"IHDR":
            w, h, depth, colour = struct.unpack(">IIBB", body[:10])
        elif kind == b"IDAT":
            data += body
    assert depth == 8 and colour in (2, 6), path
    n, data, rows = 3 if colour == 2 else 4, zlib.decompress(data), []
    line = w * n
    last = bytearray(line)
    for y in range(h):
        f, r = data[y * (line + 1)], bytearray(data[y * (line + 1) + 1:(y + 1) * (line + 1)])
        for x in range(line):
            a, u, c = r[x - n] if x >= n else 0, last[x], last[x - n] if x >= n else 0
            if f == 1:
                r[x] = r[x] + a & 255
            elif f == 2:
                r[x] = r[x] + u & 255
            elif f == 3:
                r[x] = r[x] + (a + u) // 2 & 255
            elif f == 4:
                p, q, s = abs(u - c), abs(a - c), abs(a + u - 2 * c)
                r[x] = r[x] + (a if p <= q and p <= s else u if q <= s else c) & 255
        rows.append(r)
        last = r
    return w, h, [[bytes(r[x * n:x * n + 3]) for x in range(w)] for r in rows]


def save(path, w, h, rows, n=2):
    """Every pixel n x n; the second line of a pair is "the same as above"."""
    def chunk(kind, body):
        return struct.pack(">I", len(body)) + kind + body + struct.pack(">I", zlib.crc32(kind + body))
    raw, same = [], b"\2" + bytes(w * 3 * n)
    for r in rows:
        line = b"".join(p * n for p in r)
        raw += [b"\1" + bytes((line[i] - (line[i - 3] if i > 2 else 0)) & 255 for i in range(len(line)))] + [same] * (n - 1)
    with open(path, "wb") as f:
        f.write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w * n, h * n, 8, 2, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(b"".join(raw), 9)) + chunk(b"IEND", b""))


def four(paths):
    """Two and two beside each other with a thin white cross between them."""
    a, b, c, d = (load(p) for p in paths)
    white = [b"\xff\xff\xff"]
    rows = [x + white * GAP + y for x, y in zip(a[2], b[2])] + [white * (a[0] * 2 + GAP)] * GAP + [x + white * GAP + y for x, y in zip(c[2], d[2])]
    return len(rows[0]), len(rows), rows


def main():
    report = sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, ".ci")
    to = os.path.join(HERE, "docs", "img")
    os.makedirs(to, exist_ok=True)
    pictures, sheets = (PICTURES, SHEETS) if os.path.isdir(os.path.join(report, "shots")) else ({}, {})
    for name, shot in pictures.items():
        path = os.path.join(report, "shots", shot + ".png")
        if not os.path.exists(path):
            print("not in the report:", shot)
            continue
        out = os.path.join(to, name + ".png")
        save(out, *load(path))
        print(f"{name:10} {os.path.getsize(out) // 1024:5} KB")
    for name, shots in sheets.items():
        paths = [os.path.join(report, "shots", s + ".png") for s in shots]
        if not all(map(os.path.exists, paths)):
            print("not in the report:", *shots)
            continue
        out = os.path.join(to, name + ".png")
        save(out, *four(paths), n=1)
        print(f"{name:10} {os.path.getsize(out) // 1024:5} KB")
    for path in glob.glob(os.path.join(report, "films", "*.gif")) + glob.glob(os.path.join(report, "*.gif")):
        shutil.copy(path, to)
        print(os.path.basename(path), os.path.getsize(path) // 1024, "KB")


if __name__ == "__main__":
    main()
