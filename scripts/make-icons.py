#!/usr/bin/env python3
"""Make a multi-size Windows .ico from assets/logo.png. Usage: make-icons.py ico OUT.ico"""
import os, sys
from PIL import Image
root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
im = Image.open(os.path.join(root, "assets", "logo.png")).convert("RGBA")
if sys.argv[1] == "ico":
    im.save(sys.argv[2], sizes=[(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)])
