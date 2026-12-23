"""Draws every picture of the game: python3 art/build.py [folder for the contact sheets]. Runs on GitHub Actions."""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import px  # noqa: E402
import face, hats, houses, nature, suits, tools  # noqa: E402,F401

px.finish(os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "assets", "gfx"), sys.argv[1] if len(sys.argv) > 1 else None)
