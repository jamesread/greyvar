#!/usr/bin/env python3
"""Draw the resource deposits and raw resource icons in the game's art style.

    python3 res/sprites/workshop/resources_gen.py   # writes art/deposit_*.png, icons/<resource>.png
    python3 res/sprites/workshop/build.py           # packs them for the game

Hand-pixelled as character grids (res/ART_RULES.md): a closed black outline,
flat fills with 2-3 clearly separated steps, light from the top left, and
only the project's colours: the push block's stone greys, the cliff and
chest browns, the water tile's blues and the sand tile's yellow speckle.
The four rock deposits share one boulder so they read as a set (stone
plain, iron / copper / coal with coloured seams), drawn to the adult's
scale (about 1.2 m tall) and bottom-centred in the 48 px workshop frame.
The PixelLab originals they replace are in backup-pixellab/ (git-ignored).
"""
import os
from PIL import Image

HERE = os.path.dirname(os.path.abspath(__file__))
FRAME = 48
CLEAR = None

OUTLINE = '#000000'
# Push-block stone (res/img/textures/entities/pushBlock.png).
STONE = {'H': '#c4ccdc', 'T': '#8a94a8', 'B': '#707a8e', 'S': '#545c6e', 'D': '#3e4454'}
# Seams: one ramp per ore (glint g, base n, shade k), plus verdigris v/w on copper.
SEAMS = {
    'iron': {'g': '#f0a088', 'n': '#c0432a', 'k': '#6a1c10'},
    'copper': {'g': '#ffc08a', 'n': '#e0702c', 'k': '#7a3410', 'x': '#a8f0d8', 'v': '#48d0a8', 'w': '#1f8068'},
    'coal': {'g': '#c4ccdc', 'n': '#16161c', 'k': '#000000'},
    'stone': {'g': '#8a94a8', 'n': '#545c6e', 'k': '#3e4454'},
}
CLAY = {'H': '#f49a7a', 'T': '#d85a3a', 'B': '#a83a24', 'S': '#72220f', 'D': '#401008'}
SAND = {'H': '#fff2a0', 'T': '#f0cc60', 'B': '#d8a840', 'S': '#a87820', 'y': '#fff200'}
# Bark from the island tree, cut wood from the chest and cliff faces.
WOOD = {'b': '#5e3e08', 'k': '#3c2804', 'w': '#f0b058', 'r': '#683206', 'c': '#4a2404', 'h': '#ffd890'}
WATER = {'w': '#00a2e8', 'g': '#99d9ea', 'd': '#0070b8'}
STEEL = {'m': '#c4ccdc', 'n': '#707a8e', 'h': '#ffffff'}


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


# --- deposits (48 px frames) -------------------------------------------------

BOULDER = [
    '.........OOOOOO..........',
    '......OOOHHHHTTO.........',
    '.....OHHHTTTTTTTOOOO.....',
    '....OHTTTTTTTTTTTTTTOO...',
    '...OHTTTTTTTTTTTTTTTTTO..',
    '..OHTTTTTTTTTTTTTTTTTTSO.',
    '..OHTTTTTTTTTTTTTTTTTSSO.',
    '.OHSSTTTTTTTTTTTTTSSSSBO.',
    '.OHBBSSSSSTTTTSSSSBBBBSO.',
    '.OHBBBBBBBSSSSBBBBBBBBSO.',
    'OHBBBBBBBBBBBBBBBBBBBBSSO',
    'OHBBBBBBBBBBBBBBBBBBBBBSO',
    'OHBBBBBBBBBBBBBBBBBBBBBSO',
    'OHBBBBBBBBBBBBBBBBBBBBSSO',
    'OBBBBBBBBBBBBBBBBBBBBBSSO',
    'OSBBBBBBBBBBBBBBBBBBBSSDO',
    'OSSBBBBBBBBBBBBBBBBSSSDDO',
    '.OSSSSSSSSSSSSSSSSSSSDDO.',
    '..OOOOOOOOOOOOOOOOOOOOO..',
]
# A crack down the front face, where the two lobes of the top meet.
BOULDER = stamp(BOULDER, ['S', 'S', ' S', ' S'], 12, 10)

# Seam clusters: ore (g glint, n base, k shade) and copper's verdigris (x, v, w).
SEAM_BIG = ['gn ', 'nnn', ' nk']
SEAM_SMALL = ['gn', 'nk']
VERD_BIG = ['xv ', 'vvv', ' vw']
VERD_SMALL = ['xv', 'vw']
SEAM_SPOTS = [((SEAM_BIG, VERD_BIG), 6, 3), ((SEAM_BIG, VERD_BIG), 14, 4), ((SEAM_BIG, SEAM_BIG), 3, 10),
              ((SEAM_BIG, VERD_BIG), 16, 10), ((SEAM_BIG, SEAM_BIG), 8, 13), ((SEAM_SMALL, SEAM_SMALL), 11, 7),
              ((SEAM_SMALL, VERD_SMALL), 18, 14), ((SEAM_SMALL, SEAM_SMALL), 19, 6)]
# Coal sits in a darker stone, one step down the same ramp.
COAL_STONE = {'H': '#8a94a8', 'T': '#707a8e', 'B': '#545c6e', 'S': '#3e4454', 'D': '#2a2e38'}


def ore_boulder(ore):
    rows = BOULDER
    if ore == 'stone':
        # Plain stone: a few chips in the shade colour instead of seams.
        for p, x, y in [(['S'], 6, 4), (['SS'], 16, 3), (['S'], 4, 11), (['SS'], 17, 11), (['S'], 8, 14),
                        (['S'], 15, 15)]:
            rows = stamp(rows, p, x, y)
        return draw(rows, STONE)
    for (seam, verd), x, y in SEAM_SPOTS:
        rows = stamp(rows, verd if ore == 'copper' else seam, x, y)
    return draw(rows, dict(COAL_STONE if ore == 'coal' else STONE, **SEAMS[ore]))


# A clay bank (the sand pile's mound, in clay) with layers in its cut face, and a
# spade (steel m/h/n, handle b/k) pushed into the top.
CLAY_MOUND = [
    '..........OOOOO..........',
    '........OOHHHTTOO........',
    '......OOHHTTTTTTTOO......',
    '....OOHTTTTTTTTTTTTOO....',
    '...OHTTTTTTTTTTTTTTTTO...',
    '..OHTTTTTTTTTTTTTTTTTSO..',
    '.OHTTTTTTTTTTTTTTTTTTSSO.',
    '.OSSSSSSSSSSSSSSSSSSSSSO.',
    'OBBBBBBBBBBBBBBBBBBBBBSSO',
    'OSSSBBBBBSSSSSBBBBBSSSSSO',
    'OBBBBBBBBBBBBBBBBBBBBBSDO',
    '.OOOOOOOOOOOOOOOOOOOOOOO.',
]
SPADE = [
    '.OOO.',
    '.ObO.',
    '.ObO.',
    '.OkO.',
    '.ObO.',
    '.ObO.',
    'OOOOO',
    'OmhmO',
    'OmhnO',
    'OmnnO',
    'DDDDD',
]
CLAY_PAL = dict(CLAY, m=STEEL['m'], n=STEEL['n'], h=STEEL['h'], b=WOOD['b'], k=WOOD['k'])


def clay_bank():
    mound = draw(CLAY_MOUND, CLAY_PAL)
    spade = draw(SPADE, CLAY_PAL)
    top = spade.height - 4  # the blade's tip is pushed 4 px into the mound
    im = Image.new('RGBA', (mound.width, mound.height + top), (0, 0, 0, 0))
    im.alpha_composite(mound, (0, top))
    im.alpha_composite(spade, (14, 0))
    return im


SAND_PILE = [
    '..........OOOOO..........',
    '........OOHHHTTOO........',
    '......OOHHTTTyTTTOO......',
    '....OOHTTTTTTTTTTTTOO....',
    '...OHTTTyTTTTTTTTyTTTO...',
    '..OHTTTTTTTTTTTTTTTTTSO..',
    '.OHTTTTTTTTTyTTTTTTTTSSO.',
    '.OTTTyTTTTTTTTTTTTTyTSSO.',
    'OBBBBBBBBBBBBBBBBBBBBBSSO',
    'OSBBBBByBBBBBBBByBBBBSSSO',
    '.OOOOOOOOOOOOOOOOOOOOOOO.',
]

# A cut log end: bark ring (b lit, k shaded), wood w with growth rings r, heart c.
LOG_END = [
    '...OOOOO...',
    '.OObbbbbOO.',
    '.ObhwwwwkO.',
    'ObwwrrrwwkO',
    'ObwrwwwrwkO',
    'ObwrwcwrwkO',
    'ObwrwwwrwkO',
    'ObwwrrrwwkO',
    '.ObwwwwwkO.',
    '.OOkkkkkOO.',
    '...OOOOO...',
]


def log_pile():
    """Two logs below and one on top, cut ends facing the viewer."""
    im = Image.new('RGBA', (21, 20), (0, 0, 0, 0))
    log = draw(LOG_END, WOOD)
    for x, y in [(0, 9), (10, 9), (5, 0)]:
        im.alpha_composite(log, (x, y))
    return im


# A spring: an oval pool in a stone kerb (the kerb's front face shows its blocks).
SPRING = [
    '....OOOOOOOOOOOOOOOOO....',
    '..OOHHHHTTTTTTTTTTTTTOO..',
    '.OHTTTOOOOOOOOOOOOOTTTSO.',
    'OHTTOOdddddddddddddOOTTSO',
    'OHTOwwwggwwwwwwwwwwwwOTSO',
    'OHTOwwwwwwwwwwwwggwwwOTSO',
    'OHTOwwgwwwwwwwwwwwwwwOTSO',
    'OHTTOwwwwwwwggwwwwwwOTTSO',
    'OHTTTOOOOOOOOOOOOOOOTTTSO',
    'OHTTTTTTTTTTTTTTTTTTTTSSO',
    'OSSSSSSSSSSSSSSSSSSSSSSSO',
    'OBBBBSBBBBBSBBBBBSBBBBSSO',
    'OSBBBSBBBBBSBBBBBSBBBBSDO',
    '.OOOOOOOOOOOOOOOOOOOOOOO.',
]


# --- icons (16 px) ----------------------------------------------------------

ROCK_ICON = [
    '....OOOOOO...',
    '..OOHHTTTTOO.',
    '.OHTTTTTTTTSO',
    'OHTTTTTTTTTSO',
    'OSSSTTTTTSSBO',
    'OHBBSSSSSBBSO',
    'OBBBBBBBBBBSO',
    'OSBBBBBBBBSDO',
    '.OSSSSSSSSDO.',
    '..OOOOOOOOO..',
]
ICON_SEAMS = [(['gn', 'nk'], 4, 2), (['gn'], 8, 3), (['gn', 'nk'], 7, 6), (['n'], 3, 6)]

COAL_ICON = [
    '.....OOOO....',
    '...OOxgnnO...',
    '..OxgnnggnO..',
    '.OgnnnggnnkO.',
    'OOgnnnnnnnkOO',
    'OgnngnnnnnkkO',
    'OnngxnnnnkkkO',
    '.OknnnnnkkkO.',
    '..OOkkkkkOO..',
    '....OOOOO....',
]
# The coal ramp for the lump: facets and glints from the stone greys so it reads on black.
COAL_ICON_PAL = {'x': '#c4ccdc', 'g': '#707a8e', 'n': '#2a2a34', 'k': '#16161c'}

CLAY_ICON = [
    '....OOOOO....',
    '..OOHHHTTOO..',
    '.OHHTTTTTTSO.',
    'OHTTTTTTTTTSO',
    'OHTTTTTTTTSSO',
    'OSSSSSSSSSSSO',
    'OBBBBBBBBBSSO',
    'OSBBBBBBBSSDO',
    '.OOOOOOOOOOO.',
]

SAND_ICON = [
    '......OOO......',
    '....OOHHTOO....',
    '...OHTTTyTTO...',
    '..OHTTTTTTTSO..',
    '.OHTyTTTTTyTSO.',
    'OBBBBBBBBBBBSSO',
    'OSBBBByBBBBSSSO',
    '.OOOOOOOOOOOOO.',
]

LOG_END_SMALL = [
    '...OOO...',
    '.OObbbOO.',
    '.ObhwwkO.',
    'ObwwrwwkO',
    'ObwrcrwkO',
    'ObwwrwwkO',
    '.ObwwwkO.',
    '.OOkkkOO.',
    '...OOO...',
]


def wood_icon():
    """The deposit's pile in small: two logs below, one on top."""
    im = Image.new('RGBA', (16, 15), (0, 0, 0, 0))
    log = draw(LOG_END_SMALL, WOOD)
    for x, y in [(0, 6), (7, 6), (4, 0)]:
        im.alpha_composite(log, (x, y))
    return im


BUCKET_ICON = [
    '...OOOOOOO...',
    '..O.......O..',
    '.OOOOOOOOOOO.',
    'OHgwwwwwwgwSO',
    'OHddddddddSSO',
    'OnnnnnnnnnnnO',
    '.OHbbbbbbkkO.',
    '.OHbbbbbbkkO.',
    '.OnnnnnnnnnO.',
    '..OHbbbbbkO..',
    '..OOOOOOOOO..',
]
BUCKET_PAL = dict(WATER, H=WOOD['w'], b=WOOD['r'], k=WOOD['c'], S=WOOD['c'], n=STONE['S'])


def main():
    art = os.path.join(HERE, 'art')
    icons = os.path.join(HERE, 'icons')
    deposits = {
        'iron': ore_boulder('iron'), 'coal': ore_boulder('coal'), 'copper': ore_boulder('copper'),
        'stone': ore_boulder('stone'), 'clay': clay_bank(), 'sand': draw(SAND_PILE, SAND),
        'wood': log_pile(), 'water': draw(SPRING, dict(STONE, **WATER)),
    }
    for name, im in deposits.items():
        place(im, FRAME).save(os.path.join(art, f'deposit_{name}.png'))

    def rock_icon(ore):
        rows = ROCK_ICON
        for p, x, y in ICON_SEAMS:
            rows = stamp(rows, p, x, y)
        if ore == 'copper':
            rows = stamp(rows, ['v'], 9, 3)
            rows = stamp(rows, ['vw'], 3, 6)
        return draw(rows, dict(STONE, **SEAMS[ore]))

    stone_icon = stamp(stamp(ROCK_ICON, ['S'], 5, 2), ['SS'], 6, 6)
    items = {
        'iron_ore': rock_icon('iron'), 'copper_ore': rock_icon('copper'), 'stone': draw(stone_icon, STONE),
        'coal': draw(COAL_ICON, COAL_ICON_PAL), 'clay': draw(CLAY_ICON, CLAY), 'sand': draw(SAND_ICON, SAND),
        'wood': wood_icon(), 'water': draw(BUCKET_ICON, BUCKET_PAL),
    }
    for name, im in items.items():
        place(im, 16, bottom=(16 - im.height) // 2).save(os.path.join(icons, f'{name}.png'))
    print(f'resources: {len(deposits)} deposits, {len(items)} icons')


if __name__ == '__main__':
    main()
