"""Turns the BDF files of Fusion Pixel Font (https://github.com/TakWolf/fusion-pixel-font, SIL Open Font License 1.1) into the small
files in assets/font/ that the game reads. Runs on GitHub Actions; if the files are there already nothing is loaded from the net.

Format: "PXF1", u8 size, u8 ascent, u8 line height, u8 0, u32 number of glyphs; per glyph u32 code point, u8 advance, u8 width,
u8 height, i8 left, i8 top above the baseline, u8 0, u32 offset of its rows; then the rows, whole bytes, highest bit left."""
import hashlib, io, os, struct, sys, urllib.request, zipfile

VERSION = "2026.11.10"
BASE = "https://github.com/TakWolf/fusion-pixel-font"
SIZES = {12: "a578bd89ef70f7b17dd8208046de12e70925a4fbda7142242c03de6d8334a275", 10: "3ec138be29a4f4ad5869d19360a28cf50f91484a75c282fc8883c0998b8b8c8d"}
OUT = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "assets", "font")
EXTRA = "囧哔噗嘭咻嗖喔哒嗷嘤呜咕噜咚锵嗝嘎吱嘟嗯唔哇欸诶呱喵汪咩哞嗡啾叽喳咔嚓滋啪嘀嗒叮铛嘘呼噜嘻咦哟哼哈嘿喂嗨呃嗦啰唠炝焗煸熘糍粿馔馄饨饺籽蔸畦罐铲镐锄镰桶篱笆苔藓蕨菌菇葵薰衣草蔷薇绣球雏菊铃兰鸢尾栀栌榉桦楠柚橙柠檬莓椰瓜藕菱芋薯姜蒜葱韭椒茄萝卜芦笋"


def charset():
    s = {c for a, b in ((0x20, 0x7E), (0xA0, 0xFF), (0x2010, 0x2027), (0x2030, 0x203B), (0x2190, 0x2199), (0x2580, 0x259F), (0x25A0, 0x25FF),
                        (0x2600, 0x2606), (0x2660, 0x266F), (0x2713, 0x2718), (0x2726, 0x273F), (0x3000, 0x301F), (0x3041, 0x3096), (0x30A1, 0x30FC), (0xFF01, 0xFF5E))
         for c in range(a, b + 1)} | {ord(c) for c in EXTRA}
    for hi in range(0xB0, 0xF8):
        for lo in range(0xA1, 0xFF):
            try:
                s.add(ord(bytes((hi, lo)).decode("gb2312")))
            except UnicodeDecodeError:
                pass
    return s


def glyphs(text, want):
    cp = adv = box = rows = None
    ascent = 0
    for line in text.splitlines():
        k, _, v = line.partition(" ")
        if rows is not None and k != "ENDCHAR":
            rows.append(bytes.fromhex(line.strip()))
        elif k == "FONT_ASCENT":
            ascent = int(v)
        elif k == "ENCODING":
            cp = int(v.split()[0])
        elif k == "DWIDTH":
            adv = int(v.split()[0])
        elif k == "BBX":
            box = [int(x) for x in v.split()]
        elif k == "BITMAP":
            rows = []
        elif k == "ENDCHAR":
            if cp in want:
                yield cp, adv, box, rows
            rows = None
    yield None, ascent, None, None


def convert(size, sha):
    url = f"{BASE}/releases/download/{VERSION}/fusion-pixel-font-{size}px-proportional-bdf-v{VERSION}.zip"
    data = urllib.request.urlopen(url, timeout=120).read()
    assert hashlib.sha256(data).hexdigest() == sha, "the font archive is not the expected one"
    z = zipfile.ZipFile(io.BytesIO(data))
    names = [n for n in z.namelist() if n.endswith(".bdf")]
    name = next(n for n in names if "zh_hans" in n.lower().replace("-", "_"))
    want, table, bits, ascent = charset(), [], b"", 0
    for cp, adv, box, rows in glyphs(z.read(name).decode("utf-8"), want):
        if cp is None:
            ascent = adv
            continue
        w, h, xo, yo = box
        n = (w + 7) // 8
        table.append((cp, adv, w, h, xo, yo + h, len(bits)))
        bits += b"".join(r[:n].ljust(n, b"\0") for r in rows)
    table.sort()
    out = b"PXF1" + struct.pack("<BBBBI", size, ascent, size + 4, 0, len(table))
    out += b"".join(struct.pack("<IBBBbbBI", cp, adv, w, h, xo, top, 0, o) for cp, adv, w, h, xo, top, o in table) + bits
    open(os.path.join(OUT, f"text{size}.bin"), "wb").write(out)
    missing = want - {t[0] for t in table}
    print(f"{name}: {len(table)} glyphs, ascent {ascent}, {len(out)} bytes, {len(missing)} not in the font: {''.join(chr(c) for c in sorted(missing))[:200]}")


os.makedirs(OUT, exist_ok=True)
for size, sha in SIZES.items():
    if not os.path.exists(os.path.join(OUT, f"text{size}.bin")) or "--force" in sys.argv:
        convert(size, sha)
if not os.path.exists(os.path.join(OUT, "OFL.txt")):
    open(os.path.join(OUT, "OFL.txt"), "wb").write(urllib.request.urlopen(f"https://raw.githubusercontent.com/TakWolf/fusion-pixel-font/{VERSION}/LICENSE-OFL", timeout=60).read())
print("fonts ready")
