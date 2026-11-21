#!/usr/bin/env python3
"""Draw plaza/town_square_paving.png: the square plaza in the stone of the
plaza planters (plaza/planter.png): the planter's warm taupe palette, a
raised kerb with a lit rim and a carved key band like the planter's front,
square corner blocks, and 16 px slabs with lit edges and dark mortar.

    python3 plaza_paving_gen.py && python3 build_props.py plaza.yml
"""
import random
from PIL import Image

W, H = 144, 112
KERB = 8  # kerb width (px); the slab field inside is 128 x 96 = 8 x 6 slabs

# The planter's stone (plaza/planter.png), darkest to lightest.
OUT = (39, 24, 28, 255)    # outline
DEEP = (87, 74, 69, 255)   # carving, mortar
SHAD = (120, 108, 102, 255)
MIDD = (135, 125, 117, 255)
MID = (148, 141, 133, 255)
LITE = (168, 160, 153, 255)
HIGH = (189, 184, 179, 255)

# A carved key (meander) band, 8 px a repeat, 4 rows: D = carved line.
KEY = [
    "DDDDD.D.",
    "....D.D.",
    ".DD.D.D.",
    ".D..DDD.",
]

rng = random.Random(7)
img = Image.new("RGBA", (W, H), MID)
px = img.load()


def put(x, y, c):
    if 0 <= x < W and 0 <= y < H:
        px[x, y] = c


# --- slabs ----------------------------------------------------------------
tones = [MID, MID, MIDD, LITE, MID, MIDD]
for sy in range(6):
    for sx in range(8):
        x0, y0 = KERB + sx * 16, KERB + sy * 16
        base = rng.choice(tones)
        for y in range(16):
            for x in range(16):
                c = base
                # a little grain, from the planter's neighbouring tones
                r = rng.random()
                if r < 0.03:
                    c = MIDD if base != MIDD else SHAD
                elif r < 0.045:
                    c = LITE if base != LITE else HIGH
                put(x0 + x, y0 + y, c)
        # lit top and left edges, mortar on the right and bottom
        for i in range(15):
            put(x0 + i, y0, HIGH if base == LITE else LITE)
            put(x0, y0 + i, HIGH if base == LITE else LITE)
        for i in range(16):
            put(x0 + 15, y0 + i, DEEP)
            put(x0 + i, y0 + 15, DEEP)
        put(x0 + 14, y0 + 14, SHAD)

# a few cracks, as on the old paving
for _ in range(7):
    x, y = rng.randrange(KERB + 2, W - KERB - 3), rng.randrange(KERB + 2, H - KERB - 3)
    for _ in range(rng.randrange(3, 6)):
        put(x, y, DEEP)
        x += rng.choice((-1, 0, 1))
        y += rng.choice((0, 1))

# --- kerb -----------------------------------------------------------------
def kerb_band(horizontal, fixed, start, end, inner_side):
    """A kerb run: lit outer rim, carved key band, shadow at the inner edge."""
    for t in range(start, end):
        for d in range(KERB):  # d: 0 = outer edge, KERB-1 = against the slabs
            if d == 0:
                c = OUT
            elif d == 1:
                c = HIGH
            elif d == KERB - 1:
                c = DEEP  # drop onto the slabs
            elif d == KERB - 2:
                c = SHAD
            else:
                c = MID
                k = KEY[d - 2][t % 8]
                if k == "D":
                    c = DEEP
                elif d == 2:
                    c = LITE
            if horizontal:
                y = fixed + d if inner_side > 0 else fixed - d
                put(t, y, c)
            else:
                x = fixed + d if inner_side > 0 else fixed - d
                put(x, t, c)


kerb_band(True, 0, KERB, W - KERB, +1)        # top
kerb_band(True, H - 1, KERB, W - KERB, -1)    # bottom
kerb_band(False, 0, KERB, H - KERB, +1)       # left
kerb_band(False, W - 1, KERB, H - KERB, -1)   # right

# block joints every 32 px along the kerb
for t in range(KERB + 32, W - KERB, 32):
    for d in range(1, KERB - 1):
        put(t, d, DEEP)
        put(t, H - 1 - d, DEEP)
for t in range(KERB + 32, H - KERB, 32):
    for d in range(1, KERB - 1):
        put(d, t, DEEP)
        put(W - 1 - d, t, DEEP)

# corner blocks: plain raised stone, lit top-left, shadowed bottom-right
for cx, cy in ((0, 0), (W - KERB, 0), (0, H - KERB), (W - KERB, H - KERB)):
    for y in range(KERB):
        for x in range(KERB):
            c = MID
            if x == 0 or y == 0 or x == KERB - 1 or y == KERB - 1:
                c = OUT
            elif x == 1 or y == 1:
                c = HIGH
            elif x == KERB - 2 or y == KERB - 2:
                c = SHAD
            elif (x, y) == (3, 3):
                c = LITE
            put(cx + x, cy + y, c)

img.save("plaza/town_square_paving.png")
print("wrote plaza/town_square_paving.png", img.size)
