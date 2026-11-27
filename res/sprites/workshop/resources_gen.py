#!/usr/bin/env python3
"""Draw the resource deposits and raw resource icons in the game's art style.

    python3 res/sprites/workshop/resources_gen.py   # writes art/deposit_*.png, icons/<resource>.png
    python3 res/sprites/workshop/build.py           # packs them for the game

Hand-pixelled as character grids, to res/ART_RULES.md section 3b: 16x16,
one cell, seen straight down like the ground tiles (no front face: height
shows only in the shading), a closed black outline, flat fills with clearly
separated steps, light from the top left, and only the project's colours:
the push block's stone greys, the chest and cliff browns, the water tile's
blues and the sand tile's yellows.

Rock is rough and angular (flat facets with hard edges, chipped corners,
fracture lines) so it reads as stone you can quarry. Stone comes in three
sizes (large, medium, small: 3, 2 and 1 stone a gather, set in the
entdefs); the ores are the large rock with coloured seams. Wood is a tree
stump. Icons show one piece of the resource, in the same view; the tools
(pickaxe, axe, shovel) stand upright, handle down the middle.
The PixelLab originals of the first pass are in backup-pixellab/ (git-ignored).
"""
import os
from PIL import Image

HERE = os.path.dirname(os.path.abspath(__file__))
SIZE = 16

OUTLINE = '#000000'
# Push-block stone (res/img/textures/entities/pushBlock.png): H highlight,
# T lit top, B side, S shade, D the darkest underside and fracture lines.
STONE = {'H': '#c4ccdc', 'T': '#8a94a8', 'B': '#707a8e', 'S': '#545c6e', 'D': '#3e4454'}
# Coal sits in a darker stone, one step down the same ramp.
COAL_STONE = {'H': '#8a94a8', 'T': '#707a8e', 'B': '#545c6e', 'S': '#3e4454', 'D': '#2a2e38'}
# Seams: one ramp per ore (glint g, base n, shade k), plus verdigris v/x on copper.
SEAMS = {
    'iron': {'g': '#f0a088', 'n': '#c0432a', 'k': '#6a1c10'},
    'copper': {'g': '#ffc08a', 'n': '#e0702c', 'k': '#7a3410', 'x': '#a8f0d8', 'v': '#48d0a8'},
    'coal': {'g': '#c4ccdc', 'n': '#16161c', 'k': '#000000'},
}
CLAY = {'H': '#f49a7a', 'T': '#d85a3a', 'B': '#a83a24', 'S': '#72220f', 'D': '#401008'}
SAND = {'H': '#fff2a0', 'T': '#f0cc60', 'B': '#d8a840', 'S': '#a87820', 'y': '#fff200'}
# Bark and cut wood from the chest (res/img/textures/entities/general-entities.png)
# and the cliffs: h lit bark, b bark, k dark bark, w cut wood, r growth ring, c heart.
WOOD = {'h': '#a06622', 'b': '#683206', 'k': '#3c2804', 'w': '#e1b27b', 'r': '#a06622', 'c': '#683206'}
# The stump's own: its bark and rings one step darker than the chest brown,
# which is almost the mud ground's colour.
STUMP_PAL = dict(WOOD, h='#683206', b='#4a2404', r='#683206', c='#3c2804')
WATER = {'w': '#00a2e8', 'g': '#99d9ea', 'd': '#0070b8'}


def draw(rows, palette):
    """Character grid -> RGBA image. '.' is clear, 'O' the outline."""
    pal = dict(palette, O=OUTLINE)
    h, w = len(rows), len(rows[0])
    assert all(len(r) == w for r in rows), [len(r) for r in rows]
    im = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    for y, row in enumerate(rows):
        for x, ch in enumerate(row):
            if ch == '.':
                continue
            c = pal[ch]
            im.putpixel((x, y), tuple(int(c[i:i + 2], 16) for i in (1, 3, 5)) + (255,))
    return im


def stamp(rows, pattern, x, y):
    """Paint a small pattern (' ' leaves the pixel) over grid rows."""
    rows = [list(r) for r in rows]
    for dy, prow in enumerate(pattern):
        for dx, ch in enumerate(prow):
            if ch != ' ':
                assert rows[y + dy][x + dx] not in '.O', (x + dx, y + dy)
                rows[y + dy][x + dx] = ch
    return [''.join(r) for r in rows]


def place(im, size, bottom=0):
    """Bottom-centred on a size x size canvas (bottom px of margin)."""
    out = Image.new('RGBA', (size, size), (0, 0, 0, 0))
    out.paste(im, ((size - im.width) // 2, size - bottom - im.height), im)
    return out


# --- deposits (16x16, straight down) ----------------------------------------

# Large rock: fills the cell; fracture lines (D) split it into blocks.
ROCK_L = [
    '......OOOOO.....',
    '...OOOHHHTTO....',
    '..OHHHHHHTTTOOO.',
    '.OHHHTHHTDTTTTO.',
    '.OHHHHHTTDTTTTBO',
    'OHHTHHTTTDDTTBBO',
    'OHHHHTTTTTDTTBBO',
    'ODDDTTTTTTDBBBBO',
    'OTTTDDDDTTDBBBSO',
    '.OTTTTSTDDBBSBSO',
    '.OBTTTTTBDBBSSSO',
    'OBBBSSSSBBDSSSDO',
    'OSSSSSSDSSDSSDO.',
    'OSSSSSSSDSSDDO..',
    '.ODDDOOSSDDOO...',
    '..OOO..OOOO.....',
]
ROCK_M = [
    '................',
    '................',
    '................',
    '................',
    '.....OOOO.......',
    '...OOHHHTOOO....',
    '..OHHHHHTTTTO...',
    '.OHHTHHTTTTTBOO.',
    '.OHHHTTTTTTBBBO.',
    'OTTTTTTTSTBBBSO.',
    'OTTTTTTTTBBBSSO.',
    'OBBSSSSSBBBSSDO.',
    '.OSSSSDSSSSSDO..',
    '.ODDOOSSSDDDO...',
    '..OO..OOOOOO....',
    '................',
]
ROCK_S = [
    '................',
    '................',
    '................',
    '..........OOO...',
    '........OOHTTO..',
    '.......OHHTTBBO.',
    '..OOO..OTTTBSSO.',
    '.OHHTOO.OBSSDO..',
    'OHHTTTBO.OOOO...',
    'OHTTTBBO........',
    'OTTTBBSO..OOOO..',
    'OBSSSSDO.OHHTBO.',
    '.ODDDDO.OHTTBSO.',
    '..OOOO..OBSSSDO.',
    '.........OOOOO..',
    '................',
]

# Ore seams on the large rock's facets: glint g, ore n, shade k (copper's
# verdigris x/v in some of them).
SEAM_A = ['gn', 'nk']
SEAM_B = ['gnn', ' nk']
SEAM_C = ['n', 'k']
ORE_SPOTS = [(SEAM_A, 3, 3), (SEAM_B, 11, 4), (SEAM_C, 7, 6), (SEAM_A, 2, 9), (SEAM_B, 11, 9), (SEAM_C, 6, 12)]
VERDIGRIS = {0: ['xv', 'vk'], 3: ['xv', 'vk']}


def ore_rock(ore):
    rows = ROCK_L
    for i, (pat, x, y) in enumerate(ORE_SPOTS):
        rows = stamp(rows, VERDIGRIS.get(i, pat) if ore == 'copper' else pat, x, y)
    return draw(rows, dict(COAL_STONE if ore == 'coal' else STONE, **SEAMS[ore]))


# Tree stump: bark rim, pale cut top with growth rings, a split from the
# heart to the edge, roots out at the bottom corners.
STUMP = [
    '................',
    '.......OO.......',
    '....OOOkbOOOO...',
    '...ObbbkbbbbkO..',
    '..ObhhhhhhbbbkO.',
    '.OObhwwwwwwwbkOO',
    'Okbhwwrrrrwwwbkk',
    'OObhwrwwwwrwwbkO',
    '.Obhwrwcckkkkbk.',
    '.Obhwrwccwrwwbk.',
    '.Obhwwrrrrwwwbk.',
    '.Obbwwwwwwwwbbk.',
    '.OObbwwwwwwbbkOO',
    'OkbObbbkbbbbkOkO',
    '.OO.OkkkkkkkO.O.',
    '.....OOOOOOO....',
]

# Spring: a pool in a ring of rough stones, seen from above. The water's far
# (top) edge is in the rim's shadow (d).
SPRING = [
    '....OOOOOOOO....',
    '..OOHHTTOTTTOO..',
    '.OHHTTBOOOTTBSO.',
    '.OHTOOdddddOOSO.',
    'OHTOddddddddOSSO',
    'OHOwwwwwwwwwwOSO',
    'OTOwggwwwwwwwOSO',
    'OTOwwwwwwwgwwOBO',
    'OTOwwwwwwwwwwOSO',
    'OBOwwwwgwwwwwOSO',
    'OBSOwwwwwwwwOSDO',
    '.OBOOwwwwwwOOSO.',
    '.OBBSOOOOOOSSDO.',
    '..OSSBSSOSSDDO..',
    '...OOODDODDOO...',
    '......OOOO......',
]

# A heap of sand: lit top left, shaded bottom right, a few bright grains.
SAND_HEAP = [
    '................',
    '................',
    '......OOOO......',
    '....OOHHTTOO....',
    '...OHHHTTyTTO...',
    '..OHHTTTTTTTBO..',
    '.OHHTTyTTTTTTBO.',
    '.OHTTTTTTTTyTBO.',
    'OHTTTTTTTTTTTBBO',
    'OTTyTTTTTTTTBBSO',
    'OTTTTTTTTTyBBBSO',
    'OBTTTTTTTTBBBSSO',
    '.OBBTTyBBBBBSSO.',
    '..OSSBBBBBSSSO..',
    '...OOSSSSSSOO...',
    '.....OOOOOO.....',
]

# A clay bank: wet red clay in lumps, with spade cuts (S) across the top and
# a sheen (H) where it is wet.
CLAY_BANK = [
    '................',
    '....OOOO.OOOO...',
    '..OOHHTTOHHTTO..',
    '.OHHTTTTOTTTBBO.',
    '.OHTTSSSSSSTBBO.',
    'OHHTTTTTTTTTBBSO',
    'OHTTTTHTTTTTBBSO',
    'OTTTTTTTTTTBBSSO',
    'OTTSSSSSSSSSBSSO',
    'OTTTTTTTTHTBBSSO',
    'OBTTTTTTTTTBBSDO',
    'OBTTTTTTTTBBSSDO',
    '.OBBSSSSSSSSSDO.',
    '.OBBBBBBBBSSDDO.',
    '..OODDDDDDDDOO..',
    '....OOOOOOOO....',
]


# --- icons (one piece, straight down) ----------------------------------------

STONE_ICON = [
    '....OOOO....',
    '..OOHHHTOO..',
    '.OHHHTTDTTO.',
    'OHHTTTTDTBBO',
    'OHTTTTDDBBSO',
    'ODDDTTTDBBSO',
    'OTTTDDTBBSSO',
    'OBTTTTBBSSDO',
    '.OSSSSSSSDO.',
    '..OODDDDOO..',
    '....OOOO....',
]
ICON_SEAMS = [(['gn', 'nk'], 2, 3), (['gn'], 8, 3), (['gn', 'nk'], 4, 6)]

COAL_ICON = [
    '....OOOO....',
    '..OOxxggOO..',
    '.OxxggggxnO.',
    'OxgggggggnkO',
    'OxgggggnnnkO',
    'OgggnnnxggkO',
    'OggnnnggggkO',
    'OgnnngggnkkO',
    '.OnnnnnnkkO.',
    '..OOkkkkOO..',
    '....OOOO....',
]
# The lump's facets and glints, from the stone greys so it reads on dark panels.
COAL_ICON_PAL = {'x': '#c4ccdc', 'g': '#707a8e', 'n': '#3e4454', 'k': '#2a2e38'}

CLAY_ICON = [
    '....OOOO....',
    '..OOHHTTOO..',
    '.OHHTTTTTBO.',
    'OHHTTHTTTBBO',
    'OHTTTTTTTBSO',
    'OTTTTTTTBBSO',
    'OTTTTTTBBSSO',
    'OBTTTBBBSSDO',
    '.OBBSSSSSDO.',
    '..OODDDDOO..',
    '....OOOO....',
]

SAND_ICON = [
    '....OOOO....',
    '..OOHHTTOO..',
    '.OHHTTyTTBO.',
    'OHHTTTTTTBBO',
    'OHTyTTTTTBSO',
    'OTTTTTTyBBSO',
    'OTTTTTTBBBSO',
    'OBTTyTBBBSSO',
    '.OBBBBBBSSO.',
    '..OOSSSSOO..',
    '....OOOO....',
]

# A log lying across, from above: bark along it, the cut end (rings) at the right.
LOG_ICON = [
    '.OOOOOOOOOOO..',
    'OhhhhhhhhhhOwO',
    'ObbbkbbbbbbOrO',
    'ObbbbbbbkbbOcO',
    'ObkbbbbbbbbOrO',
    'OkkkkkkkkkkOwO',
    '.OOOOOOOOOOO..',
]
# A bucket of water from above: wooden rim (lit h, b, dark k), water inside,
# the handle (n) across it.
BUCKET_ICON = [
    '...OOOOOO...',
    '.OOhhhhhbOO.',
    '.OhOOOOOObO.',
    'OhOddnnddObO',
    'OhOwgnwwwObO',
    'OhOwwnwgwObO',
    'OhOwwnwwwObO',
    'ObOwwnwwwOkO',
    '.ObOOnOOOkO.',
    '.OObbbkkkOO.',
    '...OOOOOO...',
]
BUCKET_PAL = dict(WATER, h=WOOD['h'], b=WOOD['b'], k=WOOD['k'], n=STONE['S'])


# --- tools (16x16, upright: handle down the middle, head at the top) --------

# Steel (push-block highlight and greys) and the chest's handle wood.
TOOL = {'h': '#ffffff', 'm': '#c4ccdc', 'n': '#707a8e', 'b': '#a06622', 'k': '#683206'}
_HANDLE = '......ObkO......'
PICKAXE = [
    '................',
    '...OOOOOOOOOO...',
    '.OOhmmmmmmmmnOO.',
    'OhmOOOObkOOOOnnO',
    'OmO...ObkO...OnO',
    'OO....ObkO....OO',
] + [_HANDLE] * 8 + [
    '......OkkO......',
    '......OOOO......',
]
AXE = [
    '................',
    '.......OOOO.....',
    '..OOOOOObkOOO...',
    '.OhmmmmObkOnO...',
    'OhmmmmmObkOnO...',
    'OmmmmmmObkOOO...',
    'OmmmmnnObkO.....',
    '.OnnnnnObkO.....',
    '..OOOOOObkO.....',
] + ['.......ObkO.....'] * 5 + [
    '.......OkkO.....',
    '.......OOOO.....',
]
SHOVEL = [
    '................',
    '.....OOOOOO.....',
    '.....Ob..kO.....',
    '.....OObkOO.....',
] + [_HANDLE] * 4 + [
    '....OOOnnOOO....',
    '...OhmmmmmmnO...',
    '...OhmmmmmmnO...',
    '...OmmmmmmmnO...',
    '...OmmmmmmnnO...',
    '....OmmmmnnO....',
    '.....OOnnOO.....',
    '.......OO.......',
]


def rock_icon(ore):
    rows = STONE_ICON
    for p, x, y in ICON_SEAMS:
        rows = stamp(rows, p, x, y)
    if ore == 'copper':
        rows = stamp(rows, ['xv'], 4, 6)
    return draw(rows, dict(STONE, **SEAMS[ore]))


# Cracks: a rock hit with the pickaxe but not yet broken (server deposits.go:
# deposit.hits). Paths of (x, y) drawn in the outline colour, only over the
# rock itself; stage 2 is stage 1 run further, with a branch.
CRACKS = {
    'L': [[(8, 2), (8, 3), (9, 4), (9, 5), (8, 6), (8, 7)],
          [(8, 2), (8, 3), (9, 4), (9, 5), (8, 6), (8, 7), (7, 8), (7, 9), (6, 10), (6, 11),
           (10, 6), (11, 7), (11, 8), (12, 9)]],
    'M': [[(7, 5), (7, 6), (8, 7), (8, 8)],
          [(7, 5), (7, 6), (8, 7), (8, 8), (7, 9), (7, 10), (6, 11), (9, 9), (10, 10), (11, 11)]],
}


def cracked(rows, path):
    """Rows with a crack along path (outline colour, only on the rock)."""
    rows = [list(r) for r in rows]
    for x, y in path:
        if rows[y][x] not in '.O':
            rows[y][x] = 'O'
    return [''.join(r) for r in rows]


def rock_grid(ore):
    """The large rock's rows with an ore's seams (or plain stone)."""
    rows = ROCK_L
    for i, (pat, x, y) in enumerate(ORE_SPOTS):
        rows = stamp(rows, VERDIGRIS.get(i, pat) if ore == 'copper' else pat, x, y)
    return rows


def ore_palette(ore):
    return dict(COAL_STONE if ore == 'coal' else STONE, **SEAMS[ore])


DEPOSITS = {
    'stone': lambda: draw(ROCK_L, STONE),
    'stone_medium': lambda: draw(ROCK_M, STONE),
    'stone_small': lambda: draw(ROCK_S, STONE),
    'iron': lambda: ore_rock('iron'),
    'copper': lambda: ore_rock('copper'),
    'coal': lambda: ore_rock('coal'),
    'wood': lambda: draw(STUMP, STUMP_PAL),
    'water': lambda: draw(SPRING, dict(STONE, **WATER)),
    'sand': lambda: draw(SAND_HEAP, SAND),
    'clay': lambda: draw(CLAY_BANK, CLAY),
}
# The crack stages of the rocks that take several hits (build.py packs them
# after the deposits as <deposit>_crack1 / _crack2, the entdefs' states).
for _stage in (1, 2):
    DEPOSITS[f'stone_crack{_stage}'] = (lambda st: lambda: draw(cracked(ROCK_L, CRACKS['L'][st - 1]), STONE))(_stage)
    DEPOSITS[f'stone_medium_crack{_stage}'] = (lambda st: lambda: draw(cracked(ROCK_M, CRACKS['M'][st - 1]), STONE))(_stage)
    for _ore in ('iron', 'copper', 'coal'):
        DEPOSITS[f'{_ore}_crack{_stage}'] = (lambda o, st: lambda: draw(cracked(rock_grid(o), CRACKS['L'][st - 1]), ore_palette(o)))(_ore, _stage)
ICONS = {
    'stone': lambda: draw(STONE_ICON, STONE),
    'iron_ore': lambda: rock_icon('iron'),
    'copper_ore': lambda: rock_icon('copper'),
    'coal': lambda: draw(COAL_ICON, COAL_ICON_PAL),
    'clay': lambda: draw(CLAY_ICON, CLAY),
    'sand': lambda: draw(SAND_ICON, SAND),
    'wood': lambda: draw(LOG_ICON, WOOD),
    'water': lambda: draw(BUCKET_ICON, BUCKET_PAL),
    'pickaxe': lambda: draw(PICKAXE, TOOL),
    'axe': lambda: draw(AXE, TOOL),
    'shovel': lambda: draw(SHOVEL, TOOL),
}


def main():
    art = os.path.join(HERE, 'art')
    icons = os.path.join(HERE, 'icons')
    for name, make in DEPOSITS.items():
        im = make()
        assert im.size == (SIZE, SIZE), (name, im.size)
        im.save(os.path.join(art, f'deposit_{name}.png'))
    for name, make in ICONS.items():
        im = make()
        place(im, SIZE, bottom=(SIZE - im.height) // 2).save(os.path.join(icons, f'{name}.png'))
    print(f'resources: {len(DEPOSITS)} deposits, {len(ICONS)} icons')


if __name__ == '__main__':
    main()
