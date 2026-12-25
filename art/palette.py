"""The colours of the game. Every material has a ramp from dark to light; shadows lean to violet, highlights to yellow.
A colour is a number from 1 on (0 is transparent); `wood[3]` is the fourth shade of wood. The game reads the same numbers from
assets/gfx/atlas.json and may exchange whole ramps: seasons (grass, leaf, pine, bloom), skins (crab), pocket-game colours (all)."""

RAMPS = {
    "ink": "121016 1a1820 2a2438 40364e 5c4f6b 7d7089",
    "wood": "2b1a20 4a2e2c 6b4233 8f5b3c b57d4d d3a468 e8c98f f5e6c2 fff7e4",
    "crab": "5a2630 8c3f32 bd654b d97857 e68d6a f2a784 f9cba8",
    "red": "4f1d2d 6a2738 932f3a b8403e d4594f e0736a f4a89a fcd8cc",
    "orange": "6e2f1e a84a24 d56a2c f08d3c fbb35a ffd990",
    "gold": "4f3220 7c5224 a8742a dba53a f6d566 fcefa6 fffbdc",
    "green": "14221f 22352f 34503f 4f6c4b 74905c 9fb472 cbd89c eaf0c8",
    "sea": "10222f 1d3748 2b586c 40828c 5a9f9f 7ab6b0 c0e2da eaf7f0",
    "blue": "171b33 272e52 35447a 415488 5470a8 6b8abf a6c1e0 d8e6f4",
    "purple": "2a1836 4f2e57 6a3f6c 7a4c7a 97659a b487ae d4b0cf f1dcec",
    "indigo": "28244f 3d3679 5a53a3 8a84cc c4c0ea",
    "pink": "6b2148 a83a68 d95c86 f08aa6 fab8c4 fee4e6",
    "mint": "1f5a5c 3a9088 68c2a8 a4e2c6 dcf7e6",
    "grey": "1d1c26 2e2d38 4d4c5b 777786 a7a7b1 d6d4d1 ececea ffffff",
    "stone": "26232e 403c48 5e5a64 837f84 aaa6a4 d2cec4",
    "brick": "4a2228 7c3634 a34c3e c4684e dd8d68",
    "earth": "2a1a1e 432a28 5f3c31 7d5340 a0714f c2956a",
    "sand": "8a6a4a b08a5c d3ae74 e8c98f f4e0ae fdf2d0",
    # these change with the seasons
    "grass": "2c4a3c 3f6345 587f4e 74985a 93b168 b4c97e d6e0a0",
    "leaf": "1d3530 2c4c3c 426747 5c8450 7da05c a2bb70 c9d694",
    "pine": "14282c 1e3b38 2d5145 42694f 60845c",
    "bloom": "8a3a5c c2607f e88fa6 f7bcc6 fde6e4",
    # window panes: at night the engine puts warm light there
    "glass": "35586e 5f93a4 a9d3d8",
    # water, moved by the engine
    "water": "1f4a62 2a5f78 36748a 4a8e9e 6fb0b4 a6d6d0",
    # these shine in the dark: red orange yellow white green cyan blue violet pink bright
    "glow": "ff5a48 ff9a3c ffd45c fff3c4 6be08a 62d8f0 5a8cff c77dff ff7ab8 ffffff",
    # panes with light behind them; the engine puts them in the place of "glass"
    "pane": "c8682f f0a24e ffd07c",
}


class Ramp(tuple):
    """Shades from dark to light; an index out of range gives the nearest shade."""
    def __getitem__(self, k):
        return tuple.__getitem__(self, max(0, min(len(self) - 1, int(k)))) if not isinstance(k, slice) else Ramp(tuple.__getitem__(self, k))


RGB, START, UP, DOWN = [(0, 0, 0)], {}, {0: 0}, {0: 0}
for _name, _hex in RAMPS.items():
    _cols = _hex.split()
    START[_name] = (len(RGB), len(_cols))
    _r = Ramp(range(len(RGB), len(RGB) + len(_cols)))
    for _i, _h in enumerate(_cols):
        RGB.append(tuple(int(_h[j:j + 2], 16) for j in (0, 2, 4)))
        UP[_r[_i]], DOWN[_r[_i]] = _r[_i + 1], _r[_i - 1]
    globals()[_name] = _r
assert len(RGB) <= 256

GLOW = set(glow)  # noqa: F821
for _c in GLOW:
    UP[_c] = DOWN[_c] = _c
G_RED, G_ORANGE, G_YELLOW, G_WHITE, G_GREEN, G_CYAN, G_BLUE, G_VIOLET, G_PINK, G_BRIGHT = glow  # noqa: F821
INK, WHITE, PAPER, CREAM, CRAB = ink[1], grey[7], wood[8], wood[7], crab[3]  # noqa: F821
