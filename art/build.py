"""Draws every picture of the game: python3 art/build.py [folder for the contact sheets]. Runs on GitHub Actions."""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import pix, px  # noqa: E402
import nature, houses, yard, furniture, crops, menu, kitchen, deep, feasts, mine, runner, hunt, wires, tank, booths, stall, easel, stage  # noqa: E402,F401

pix.load("hats", "h_", 2)
pix.load("suits", "s_", 12)
pix.load("necks", "n_", 9)
pix.load("faces", "f_", 6)
pix.load("backs", "b_", 12)
pix.load("signs", "x_", 0)
pix.load("tools", "t_")
pix.load("eyes", "e_", middle=True)
pix.load("mouths", "m_", middle=True)
pix.load("items", "i_", middle=True)
pix.load("food", "i_", middle=True)
pix.load("animals", "i_", middle=True)
pix.load("folk", "k_")
pix.load("misc", "z_", middle=True)
pix.load("arcade", "a_", middle=True)
pix.load("menu", "j_", middle=True)
pix.load("map", "mp_")
pix.check()
px.finish(os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "assets", "gfx"), sys.argv[1] if len(sys.argv) > 1 else None)
