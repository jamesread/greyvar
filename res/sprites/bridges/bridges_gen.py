#!/usr/bin/env python3
"""Bridges: wooden strips one tile wide across water, from sand to sand.

Replaces the old 16px bridge.png / sandBridge.png (black gaps, no outline)
and the 48px causeway entity. Painted with the terrain brush: the tileset's
edge wangset "bridges" has two colours, `bridge` and `broken`, and a tile's
edges say which way it joins (spans N-S or E-W; an end joins one way and
lands on the shore). Placement rules (res/ART_RULES.md "Bridges", checked
by res/tools/map_layers.py): a strip is one tile wide, spans stand over open
water, ends on the shore.

Broken tiles (colour `broken`) block (a full collision box, spans) and name
their whole counterpart in the property `repaired`; the server swaps them
when the map's repair project is done (dat/unlocks.yml `repairs`). Each
broken tile only takes pixels away from its whole one (missing planks show
the water), so a repair can draw the whole tile straight over it.

Style (res/ART_RULES.md): flat top-down, 1px black outline, light from the
top left, the cliff faces' wood browns. A N-S span is seen from above (no
front face); an E-W span shows a 2px front face on its south side, like the
push block. A 1px margin either side stays transparent, so the water (or
the shore, under an end) shows beside the strip; no more, so the water
collision (4px blocks, half water to block) leaves the whole deck walkable
for the player's 8x16 hitbox, either way across.

Writes res/img/textures/tilesets/bridges.png and bridges.tsx.
Run: python3 res/sprites/bridges/bridges_gen.py
"""
import os
from PIL import Image

ROOT = os.path.normpath(os.path.join(os.path.dirname(__file__), '..', '..', '..'))
OUT = os.path.join(ROOT, 'res', 'img', 'textures', 'tilesets')

PAL = {
    'K': (0x00, 0x00, 0x00),  # outline
    'L': (0xe1, 0xb2, 0x7b),  # plank, lit (the old bridge's plank)
    'B': (0xa0, 0x66, 0x22),  # plank body (cliff face brown)
    'S': (0x7a, 0x4a, 0x19),  # shade, stringers
    'D': (0x3d, 0x24, 0x0c),  # gaps between planks, deep shade
    'P': (0xd7, 0x9d, 0x59),  # post top
}

# A north-south span. Planks run across (3 rows lit/body/shade, then a dark
# gap), stringers either side, outline outside them; 4 planks a tile, so
# spans repeat seamlessly.
PLANK = ['L', 'B', 'S', 'D']


def v_span():
    rows = []
    for y in range(16):
        rows.append('.KS' + PLANK[y % 4] * 10 + 'DK.')
    return rows


# The end of a N-S strip that lands on the north shore (it joins south): a
# cross beam and two posts on the sand, the deck running on down.
def v_end_north():
    rows = v_span()
    top = [
        '................',
        'KKK..........KKK',
        'KPK..........KPK',
        'KSKKKKKKKKKKKKSK',
        'KSKBBBBBBBBBBKSK',
        'KKKSSSSSSSSSSKKK',
    ]
    return top + rows[6:]


def flip_v(rows):
    return list(reversed(rows))


def rotate(rows):
    """90 degrees clockwise: a N-S tile becomes an E-W one."""
    return [''.join(rows[15 - x][y] for x in range(16)) for y in range(16)]


def h_from_v(rows):
    """An E-W tile from a N-S one: rotated, then shifted up 1px and given its
    front face, so the deck's south side shows its height."""
    r = rotate(rows)
    r = r[1:] + ['................']
    out = [list(x) for x in r]
    # Under each deck column (the last opaque row of the deck), the face.
    for x in range(16):
        ys = [y for y in range(16) if out[y][x] != '.']
        if not ys:
            continue
        y = ys[-1]
        if y + 2 < 16 and out[y][x] == 'K':
            out[y][x] = 'S'
            out[y + 1][x] = 'D'
            out[y + 2][x] = 'K'
    return [''.join(x) for x in out]


def remove(rows, cells):
    """Take pixels away (broken tiles): cells is a set of (x, y)."""
    return [''.join('.' if (x, y) in cells else c for x, c in enumerate(r)) for y, r in enumerate(rows)]


def crack(rows, cells, colour='D'):
    """Darken opaque pixels (never adds any)."""
    return [''.join(colour if (x, y) in cells and c != '.' else c for x, c in enumerate(r)) for y, r in enumerate(rows)]


def rect(x0, y0, x1, y1):
    return {(x, y) for x in range(x0, x1 + 1) for y in range(y0, y1 + 1)}


# What breaks, as (cells taken away, cells darkened) on a N-S tile.
SPAN_BREAK = (rect(3, 4, 12, 7) | rect(4, 8, 12, 11) | rect(13, 5, 14, 9) | {(3, 8), (3, 9)},
              {(6, 1), (7, 1), (9, 13), (10, 13), (3, 12), (4, 12)})
END_BREAK = (rect(13, 1, 15, 5) | rect(9, 4, 12, 4) | rect(6, 9, 12, 10),
             {(5, 4), (6, 4), (4, 13), (5, 13)})


def break_tile(rows, brk, mapping=lambda c: c):
    gone, dark = brk
    return crack(remove(rows, {mapping(c) for c in gone}), {mapping(c) for c in dark})


def flip_cell(c):
    return (c[0], 15 - c[1])


def to_h(c):
    """A N-S cell's place on the E-W tile (rotated clockwise, up 1px)."""
    return (15 - c[1], c[0] - 1)


def rot_set(broken=False):
    """N-S span, end north, end south, E-W span, end west, end east."""
    span, north = v_span(), v_end_north()
    tiles = [span, north, flip_v(north), h_from_v(span), h_from_v(flip_v(north)), h_from_v(north)]
    if not broken:
        return tiles
    # The same pixels go on every orientation, so each broken tile stays
    # inside its whole one (the E-W front face is left as it is).
    breaks = [
        (SPAN_BREAK, lambda c: c), (END_BREAK, lambda c: c), (END_BREAK, flip_cell),
        (SPAN_BREAK, to_h), (END_BREAK, lambda c: to_h(flip_cell(c))), (END_BREAK, to_h),
    ]
    return [break_tile(t, b, m) for t, (b, m) in zip(tiles, breaks)]


WHOLE = rot_set()
BROKEN = rot_set(broken=True)

# Edges (N, E, S, W) each tile joins on, for the wangset.
JOINS = [('N', 'S'), ('S',), ('N',), ('E', 'W'), ('E',), ('W',)]
NAMES = ['span N-S', 'end, north shore', 'end, south shore', 'span E-W', 'end, west shore', 'end, east shore']


def image(rows):
    assert len(rows) == 16 and all(len(r) == 16 for r in rows), rows
    im = Image.new('RGBA', (16, 16))
    for y, r in enumerate(rows):
        for x, c in enumerate(r):
            if c != '.':
                im.putpixel((x, y), PAL[c] + (255,))
    return im


def wangid(joins, colour):
    v = [0] * 8
    for d in joins:
        v[{'N': 0, 'E': 2, 'S': 4, 'W': 6}[d]] = colour
    return ','.join(map(str, v))


def main():
    tiles = WHOLE + BROKEN
    for w, b in zip(WHOLE, BROKEN):
        for y in range(16):
            for x in range(16):
                assert b[y][x] == '.' or w[y][x] != '.', 'a broken tile must not draw outside its whole one'
    cols = len(WHOLE)
    sheet = Image.new('RGBA', (16 * cols, 32))
    for i, rows in enumerate(tiles):
        sheet.paste(image(rows), (16 * (i % cols), 16 * (i // cols)))
    sheet.save(os.path.join(OUT, 'bridges.png'))

    def tile(i):
        kind = NAMES[i % cols]
        broken = i >= cols
        props = [f'   <property name="part" value="{kind}"/>']
        if broken:
            props.append(f'   <property name="repaired" type="int" value="{i - cols}"/>')
        out = f' <tile id="{i}" type="bridge">\n  <properties>\n' + '\n'.join(props) + '\n  </properties>\n'
        if broken and len(JOINS[i % cols]) == 2:  # a broken span: no way across
            out += '  <objectgroup draworder="index" id="2">\n   <object id="1" x="0" y="0" width="16" height="16"/>\n  </objectgroup>\n'
        return out + ' </tile>\n'

    wang = ''.join(
        f'   <wangtile tileid="{i}" wangid="{wangid(JOINS[i % cols], 1 + i // cols)}"/>\n' for i in range(len(tiles)))
    tsx = (
        '<?xml version="1.0" encoding="UTF-8"?>\n'
        '<!-- GENERATED by res/sprites/bridges/bridges_gen.py. Do not edit; re-run it.\n'
        '     Paint with the terrain brush (Terrain Sets: bridges). Row 1 whole, row 2 broken\n'
        '     (blocks; `repaired` names the whole tile the repair project puts back). -->\n'
        f'<tileset version="1.10" tiledversion="1.12.2" name="bridges" tilewidth="16" tileheight="16" '
        f'tilecount="{len(tiles)}" columns="{cols}">\n'
        ' <properties>\n  <property name="level" type="int" value="1"/>\n </properties>\n'
        f' <image source="bridges.png" width="{16 * cols}" height="32"/>\n'
        + ''.join(tile(i) for i in range(len(tiles))) +
        ' <wangsets>\n'
        '  <wangset name="bridges" type="edge" tile="0">\n'
        '   <wangcolor name="bridge" color="#c48a4a" tile="0" probability="1"/>\n'
        f'   <wangcolor name="broken" color="#7a4a19" tile="{cols}" probability="1"/>\n'
        + wang +
        '  </wangset>\n'
        ' </wangsets>\n'
        '</tileset>\n')
    with open(os.path.join(OUT, 'bridges.tsx'), 'w') as f:
        f.write(tsx)
    print(f'bridges: {len(tiles)} tiles -> {OUT}/bridges.png, bridges.tsx')


if __name__ == '__main__':
    main()
