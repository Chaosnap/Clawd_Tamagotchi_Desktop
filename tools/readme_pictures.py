#!/usr/bin/env python3
"""Takes the pictures of the read-me out of a report of the CI (tools/ci.sh) and puts them into docs/img, every pixel twice as large.

    python3 tools/readme_pictures.py [folder with the report, default .ci]

The moving pictures come from the same report if the message of the commit had the word "film" in it.
"""
import glob
import os
import shutil
import struct
import sys
import zlib

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PICTURES = {
    "title": "82_title_autumn_evening", "rain": "06_plaza_night_rain", "home": "14_living_night", "farm": "200_field_spring",
    "kitchen": "953_heat_steam_baozi", "sea": "403_sea_deep", "feast": "627_fair_spring", "wardrobe": "914_page_wardrobe", "mine": "748_mine_level28b",
    "stall": "972_stall_full", "tank": "877_tank_volcano", "easel": "1010_easel_page_done", "wire": "846_wire_job25", "run": "791_run_stars_night",
    "hunt": "819_hunt_twelve", "darts": "923_darts_180", "claw": "946_claw_idle", "aurora": "51_aurora", "library": "23_library",
}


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


def save(path, w, h, rows):
    """Every pixel 2 x 2; the second line of a pair is "the same as above"."""
    def chunk(kind, body):
        return struct.pack(">I", len(body)) + kind + body + struct.pack(">I", zlib.crc32(kind + body))
    raw, same = [], b"\2" + bytes(w * 6)
    for r in rows:
        line = b"".join(p * 2 for p in r)
        raw += [b"\1" + bytes((line[i] - (line[i - 3] if i > 2 else 0)) & 255 for i in range(len(line))), same]
    with open(path, "wb") as f:
        f.write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w * 2, h * 2, 8, 2, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(b"".join(raw), 9)) + chunk(b"IEND", b""))


def main():
    report = sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, ".ci")
    to = os.path.join(HERE, "docs", "img")
    os.makedirs(to, exist_ok=True)
    for name, shot in PICTURES.items():
        path = os.path.join(report, "shots", shot + ".png")
        if not os.path.exists(path):
            print("not in the report:", shot)
            continue
        out = os.path.join(to, name + ".png")
        save(out, *load(path))
        print(f"{name:10} {os.path.getsize(out) // 1024:5} KB")
    for path in glob.glob(os.path.join(report, "films", "*.gif")):
        shutil.copy(path, to)
        print(os.path.basename(path), os.path.getsize(path) // 1024, "KB")


if __name__ == "__main__":
    main()
