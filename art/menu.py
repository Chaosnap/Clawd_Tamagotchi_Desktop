"""The letters of the title. They are built of blocks like Clawd himself; the A is alive: it has his colour, his eyes and two legs."""
from px import *

BLOCK = 3
LETTERS = {
    "c": ".XXXXXX. XXXXXXXX XXX..XXX XXX..... XXX..... XXX..... XXX..XXX XXXXXXXX .XXXXXX.",
    "l": "XXX..... XXX..... XXX..... XXX..... XXX..... XXX..... XXX..... XXXXXXXX XXXXXXXX",
    "a": ".XXXXXXX. XXXXXXXXX XXkXXXkXX XXkXXXkXX XXXXXXXXX XXXXXXXXX XXX...XXX XXX...XXX XXX...XXX",
    "w": "XXX..XX..XXX XXX..XX..XXX XXX..XX..XXX XXX..XX..XXX XXX..XX..XXX XXX..XX..XXX XXXXXXXXXXXX XXXXXXXXXXXX .XXXX..XXXX.",
    "d": "XXXXXXX. XXXXXXXX XXX..XXX XXX..XXX XXX..XXX XXX..XXX XXX..XXX XXXXXXXX XXXXXXX.",
}
sheet = Sheet("logo")


def letter(name, rows, face, low, eye=None):
    w = len(rows[0]) * BLOCK
    c = Canvas(w, len(rows) * BLOCK + 3)
    for depth, k in ((3, low), (0, face)):
        for y, r in enumerate(rows):
            for x, ch in enumerate(r):
                if ch != ".":
                    c.rect(x * BLOCK, y * BLOCK + depth, BLOCK, BLOCK, k)
    for y, r in enumerate(rows):
        for x, ch in enumerate(r):
            if ch == "k" and eye:
                eye(c, x * BLOCK, y * BLOCK, y)
    return c


for n, src in LETTERS.items():
    rows = src.split()
    if n == "a":
        def eye(c, x, y, j):
            c.rect(x, y, BLOCK, BLOCK, ink[1])

        def shut(c, x, y, j):
            if j == 3:
                c.rect(x - 1, y - 1, BLOCK + 2, 2, ink[1])
        fs = [letter(n, rows, crab[3], crab[1], eye), letter(n, rows, crab[3], crab[1], shut)]
    else:
        fs = [letter(n, rows, wood[8], wood[5])]
    sheet.add("j_logo_" + n, fs, at=(fs[0].w // 2, fs[0].h), tpf=8)
