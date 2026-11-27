#!/usr/bin/env python3
"""The trees and their stumps (res/ART_RULES.md): an axe cuts a tree down
to its stump, a shovel digs the stump out (server deposits.go). Each tree's
base and its stump are drawn alike:

  tree (pine)  -> stump_pine: the pine's own trunk, cut short, on its shadow
  tree_oak     -> deposit_wood: the oak's trunk and roots are the wide
                  ringed stump's (res/sprites/workshop, deposits.png)

    python3 res/sprites/trees/tree_gen.py

Seeds grow into new trees (server crops.go, cropdefs oak.yml, pine.yml):
the acorn and pine cone icons (res/img/textures/items/icons/acorn.png,
pine_cone.png) and the saplings' three growing stages
(res/sprites/crops/parts/{oak,pine}_{sprout,sapling,young}.png, packed by
`make sprites` into the crops tileset) are drawn here too, in the same
trees' colours.

Also writes res/img/textures/entities/stump_pine.png (16x16) and
server/dat/entdefs/stump_pine.tsx, and tree_oak.png (three 48x48 frames:
whole, notched once, twice) and server/dat/entdefs/tree_oak.tsx.

The art is the tree drawn in the terrain tileset (grass_terrains tiles 198,
199, 218, 219: a 2x2 tree), so trees placed before and these look alike.
Writes res/img/textures/entities/tree.png (three 48x32 frames: whole, then
the trunk notched once and twice by the axe) and server/dat/entdefs/tree.tsx
(tree, tree_crack1, tree_crack2). Each frame has the 32px tree at its
bottom centre: placed on the 16px grid in Tiled, its trunk stands on one
cell, the entity's (large entities draw bottom-centred on their cell). The
notches use the tree's own colours: the cut wood is the stump's pale wood,
edged with the bark's dark brown.
"""
import os

from PIL import Image

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, '..', '..', '..'))
TERRAIN = os.path.join(ROOT, 'res/img/textures/tilesets/grass_terrains.png')
OUT_PNG = os.path.join(ROOT, 'res/img/textures/entities/tree.png')
OUT_TSX = os.path.join(ROOT, 'server/dat/entdefs/tree.tsx')

TILES = [(198, 0, 0), (199, 16, 0), (218, 0, 16), (219, 16, 16)]
FRAME_W, FRAME_H = 48, 32
PALE_WOOD = (207, 178, 77, 255)  # the cut face (the stump's rings)
BARK_DARK = (104, 87, 30, 255)   # the notch's shadowed edge

# Notches into the trunk (tree pixels; the trunk is x 13..18, y 25..30):
# a wedge from the left, then a second from the right, as felling goes.
NOTCH_LEFT = {(13, 27): PALE_WOOD, (14, 27): PALE_WOOD, (15, 28): PALE_WOOD,
              (13, 28): BARK_DARK, (14, 28): BARK_DARK, (13, 26): BARK_DARK}
NOTCH_RIGHT = {(18, 27): PALE_WOOD, (17, 27): PALE_WOOD, (16, 28): PALE_WOOD,
               (18, 28): BARK_DARK, (17, 28): BARK_DARK, (18, 26): BARK_DARK}


def tree():
    sheet = Image.open(TERRAIN).convert('RGBA')
    cols = sheet.width // 16
    t = Image.new('RGBA', (32, 32))
    for tid, x, y in TILES:
        sx, sy = (tid % cols) * 16, (tid // cols) * 16
        t.paste(sheet.crop((sx, sy, sx + 16, sy + 16)), (x, y))
    return t


def notched(t, *notches):
    out = t.copy()
    px = out.load()
    for notch in notches:
        for (x, y), c in notch.items():
            if px[x, y][3] > 0:  # only on the trunk itself
                px[x, y] = c
    return out


# The pine's palette (its tiles in grass_terrains).
PINE = {'v': (0, 0, 0, 255), 'w': (104, 87, 30, 255), 'x': (155, 128, 34, 255), 'y': (207, 178, 77, 255),
        't': (82, 143, 110, 255), 'u': (41, 106, 70, 255)}

# The pine's stump: the trunk (cell rows 9..15 of the tree, copied) topped
# by its cut face; the canopy above is gone.
STUMP_TOP = [
    '................',
    '................',
    '................',
    '................',
    '................',
    '................',
    '......vvvvv.....',
    '.....vyyyyyv....',
    '.....vyxyxyv....',
]


def pine_stump(t):
    out = Image.new('RGBA', (16, 16))
    # the tree's trunk cell (its x 8..24 of the 32px tree), bottom rows
    for y in range(9, 16):
        for x in range(16):
            out.putpixel((x, y), t.getpixel((x + 8, 16 + y)))
    for y, row in enumerate(STUMP_TOP):
        for x, ch in enumerate(row):
            if ch != '.':
                out.putpixel((x, y), PINE[ch])
    return out


# The wide stump's palette (deposits.png, deposit_wood).
STUMP = {'a': (0, 0, 0, 255), 'b': (60, 40, 4, 255), 'c': (74, 36, 4, 255), 'd': (104, 50, 6, 255),
         'e': (225, 178, 123, 255)}
STUMP_PNG = os.path.join(ROOT, 'res/img/textures/entities/deposits.png')
# The oak's leaves, in the pine's greens: rim, shade, mid, light, highlight.
LEAF = [(41, 106, 70, 255), (0, 130, 0, 255), (82, 172, 82, 255), (91, 205, 91, 255), (125, 234, 125, 255)]
# Lumps of leaves (x, y, r) in the 48x48 frame, back to front.
LUMPS = [(17, 9, 7), (31, 9, 7), (24, 7, 8), (11, 17, 8), (37, 17, 8), (24, 15, 10), (16, 23, 8), (32, 23, 8), (24, 25, 7)]
# The trunk between the roots and the leaves (its 16px cell's columns).
BARK = '.acdddcdddcdccba'


def oak(notches=0):
    img = Image.new('RGBA', (48, 48))
    px = img.load()
    stump = Image.open(STUMP_PNG).convert('RGBA').crop((0, 0, 16, 16))
    # roots: the stump's bottom rows (no cut face), at the cell's bottom
    for sy in range(13, 16):
        for x in range(16):
            p = stump.getpixel((x, sy))
            if p[3]:
                px[16 + x, 32 + sy] = p
    # the trunk up into the leaves, a bark seam wandering a little
    for y in range(20, 45):
        row = BARK if (y // 4) % 2 == 0 else BARK[:6] + 'd' + BARK[7:9] + 'c' + BARK[10:]
        for x, ch in enumerate(row):
            if ch != '.':
                px[16 + x, y] = STUMP[ch]
    # axe notches, in the stump's colours: cut wood, edged dark
    cuts = [[(19, 39, 'e'), (20, 39, 'e'), (21, 40, 'e'), (19, 40, 'b'), (20, 40, 'b'), (19, 38, 'b')],
            [(28, 39, 'e'), (27, 39, 'e'), (26, 40, 'e'), (28, 40, 'b'), (27, 40, 'b'), (28, 38, 'b')]]
    for cut in cuts[:notches]:
        for x, y, ch in cut:
            px[x, y] = STUMP[ch]
    # leaves: each lump lit from the top left, darker towards its lower right
    inside = set()
    for cx, cy, r in LUMPS:
        for y in range(48):
            for x in range(48):
                dx, dy = x - cx + 0.5, y - cy + 0.5
                d = (dx * dx + dy * dy) ** 0.5
                if d > r:
                    continue
                inside.add((x, y))
                # lit round a highlight up and left of the lump's middle
                hx, hy = dx + r * 0.35, dy + r * 0.35
                lit = 1 - (hx * hx + hy * hy) ** 0.5 / (r * 1.3)
                if d > r - 1.2 and dx + dy > 0:
                    tone = 1  # the lump's shaded lower edge
                elif lit > 0.72:
                    tone = 4
                elif lit > 0.45:
                    tone = 3
                elif lit > 0.12:
                    tone = 2
                else:
                    tone = 1
                # leaves: a scatter of the next tone down (fixed, not random)
                if tone >= 2 and (x * 7 + y * 13) % 11 == 0:
                    tone -= 1
                px[x, y] = LEAF[tone]
    # a rim round the whole crown, against the grass
    for x, y in list(inside):
        if any((x + ax, y + ay) not in inside for ax, ay in ((1, 0), (-1, 0), (0, 1), (0, -1))):
            px[x, y] = LEAF[0]
    return img


# Seeds and saplings, as character grids ('.' clear).
SEED_PAL = {
    'a': (0, 0, 0, 255),          # outline
    'b': (60, 40, 4, 255), 'c': (74, 36, 4, 255), 'd': (104, 50, 6, 255),  # the stump's browns
    'e': (225, 178, 123, 255), 'f': (184, 128, 72, 255),                   # the nut, lit and shaded
    'v': (0, 0, 0, 255), 'w': (104, 87, 30, 255), 'x': (155, 128, 34, 255), 'y': (207, 178, 77, 255),  # the pine's bark
    'g': (0, 130, 0, 255), 'p': (82, 172, 82, 255), 'h': (91, 205, 91, 255), 'i': (125, 234, 125, 255),  # leaves
    'u': (41, 106, 70, 255), 't': (82, 143, 110, 255),  # dark leaf rim, the pine's shadow
}
ACORN = [
    '................',
    '................',
    '.......ab.......',
    '......abba......',
    '....aacdcdaa....',
    '...acdcdcdcda...',
    '...adcdcdcdca...',
    '...aaaaaaaaaa...',
    '....aeeeeefa....',
    '....aeeeeefa....',
    '....aeeeeffa....',
    '.....aeeefa.....',
    '......aefa......',
    '.......aa.......',
    '................',
    '................',
]
PINE_CONE = [
    '................',
    '.......vv.......',
    '......vxxv......',
    '.....vxwywv.....',
    '.....vywxwv.....',
    '....vxwyxwyv....',
    '....vwyxwyxv....',
    '....vyxwyxwv....',
    '....vxwyxwyv....',
    '.....vwyxwv.....',
    '.....vyxwyv.....',
    '......vxwv......',
    '.......vv.......',
    '................',
    '................',
    '................',
]
SAPLINGS = {
    'oak_sprout': [
        '................', '................', '................', '................',
        '................', '................', '................', '................',
        '................', '.....uu..uu.....', '....uihuuihu....', '.....uhuuhu.....',
        '......uddu......', '.......dd.......', '......aeefa.....', '.......aa.......',
    ],
    'oak_sapling': [
        '................', '................', '................', '................',
        '.......uu.......', '......uihu......', '....uuuhpuuu....', '...uihuddupihu..',
        '....uupdpuuu....', '......uddu......', '...uuu.dd.......', '..uihuudd.......',
        '...uuu.dd.......', '.......dd.......', '......cddc......', '.....c....c.....',
    ],
    'oak_young': [
        '.....uuuuuu.....', '...uuihhhhpuu...', '..uihhiihhppgu..', '.uhhiihhhppggu..',
        '.uhhhhhpppggggu.', '.uphhhpppgggggu.', '..ugppppgggggu..', '...uuggggguuu...',
        '.....uucduu.....', '......acda......', '......acda......', '......acda......',
        '......acda......', '.....acddba.....', '....abcdcdba....', '.....aaaaaa.....',
    ],
    'pine_sprout': [
        '................', '................', '................', '................',
        '................', '................', '................', '................',
        '................', '.......gg.......', '......ghhg......', '.....gphhpg.....',
        '......gwwg......', '.......ww.......', '......tttt......', '................',
    ],
    'pine_sapling': [
        '................', '................', '................', '.......gg.......',
        '......ghig......', '.....ghhhpg.....', '......ghpg......', '.....ghhhpg.....',
        '....ghhhhppg....', '.....gghhpgg....', '....ghhhhpppg...', '...gggppppgggg..',
        '.......vwv......', '.......vxv......', '.....tttttt.....', '................',
    ],
    'pine_young': [
        '.......gg.......', '......ghhg......', '.....ghihpg.....', '......ghpg......',
        '.....ghhhpgg....', '....ghhihppgg...', '.....gghppgg....', '....ghhhhpppg...',
        '...ghhihhpppgg..', '....gghhppggg...', '...ghhhhppppgg..', '..gghhhpppppggg.',
        '..ggggggggggggg.', '......vwxv......', '....ttvwxvtt....', '.....tttttt.....',
    ],
}


def grid(rows):
    im = Image.new('RGBA', (16, 16))
    for y, row in enumerate(rows):
        assert len(row) == 16, (row, len(row))
        for x, ch in enumerate(row):
            if ch != '.':
                im.putpixel((x, y), SEED_PAL[ch])
    return im


def write_tsx(path, name, w, h, types, comment):
    with open(path, 'w') as fh:
        tiles = '\n'.join(f' <tile id="{i}" type="{t}"/>' for i, t in enumerate(types))
        fh.write(f'''<?xml version="1.0" encoding="UTF-8"?>
<!-- Generated by res/sprites/trees/tree_gen.py: {comment} -->
<tileset version="1.10" tiledversion="1.12.2" name="{name}" tilewidth="{w}" tileheight="{h}" tilecount="{len(types)}" columns="{len(types)}">
 <image source="../../../res/img/textures/entities/{name}.png" width="{w * len(types)}" height="{h}"/>
{tiles}
</tileset>
''')


def main():
    t = tree()
    pine_stump(t).save(os.path.join(ROOT, 'res/img/textures/entities/stump_pine.png'))
    write_tsx(os.path.join(ROOT, 'server/dat/entdefs/stump_pine.tsx'), 'stump_pine', 16, 16, ['stump_pine'],
              'what an axe leaves of a pine (16px, one cell).')
    icons = os.path.join(ROOT, 'res/img/textures/items/icons')
    grid(ACORN).save(os.path.join(icons, 'acorn.png'))
    grid(PINE_CONE).save(os.path.join(icons, 'pine_cone.png'))
    for name, rows in SAPLINGS.items():
        grid(rows).save(os.path.join(ROOT, 'res/sprites/crops/parts', name + '.png'))
    oaks = [oak(n) for n in range(3)]
    sheet = Image.new('RGBA', (48 * 3, 48))
    for i, o in enumerate(oaks):
        sheet.paste(o, (i * 48, 0))
    sheet.save(os.path.join(ROOT, 'res/img/textures/entities/tree_oak.png'))
    write_tsx(os.path.join(ROOT, 'server/dat/entdefs/tree_oak.tsx'), 'tree_oak', 48, 48,
              ['tree_oak', 'tree_oak_crack1', 'tree_oak_crack2'],
              'the oak, felled to the wide ringed stump (48x48, drawn bottom-centred on its trunk\'s cell).')
    frames = [t, notched(t, NOTCH_LEFT), notched(t, NOTCH_LEFT, NOTCH_RIGHT)]
    png = Image.new('RGBA', (FRAME_W * len(frames), FRAME_H))
    for i, f in enumerate(frames):
        png.paste(f, (i * FRAME_W + (FRAME_W - 32) // 2, FRAME_H - 32))
    png.save(OUT_PNG)
    with open(OUT_TSX, 'w') as fh:
        fh.write(f'''<?xml version="1.0" encoding="UTF-8"?>
<!-- Generated by res/sprites/trees/tree_gen.py: the tree an axe cuts down to a stump
     (48x32, drawn bottom-centred on its 16px cell: the trunk's). -->
<tileset version="1.10" tiledversion="1.12.2" name="tree" tilewidth="{FRAME_W}" tileheight="{FRAME_H}" tilecount="3" columns="3">
 <image source="../../../res/img/textures/entities/tree.png" width="{FRAME_W * 3}" height="{FRAME_H}"/>
 <tile id="0" type="tree"/>
 <tile id="1" type="tree_crack1"/>
 <tile id="2" type="tree_crack2"/>
</tileset>
''')
    print('wrote', os.path.relpath(OUT_PNG, ROOT), os.path.relpath(OUT_TSX, ROOT))


if __name__ == '__main__':
    main()
