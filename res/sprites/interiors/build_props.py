#!/usr/bin/env python3
"""Build a props tileset from a spec and its images.

    python3 res/sprites/interiors/build_props.py              # props.yml -> props.{png,tsx}
    python3 res/sprites/interiors/build_props.py buildings.yml  # -> buildings.{png,tsx}

A spec (props.yml, buildings.yml) names its images (<spec name>/<name>.png),
optionally its tile size (`tile: 48` or `tile: [112, 96]`, default 48), and
per prop: kind, optionally seats (how many can sit on it side by side,
written as the tile property seats), optionally use_msg (what using any
of them says, the tile property use_msg; a placed object's own use_msg
overrides it), and either footprint [w, h] (centred at the base) or, for
buildings, door (the door cell's left x) and walls [left, right]: the
footprint is then everything between the walls below the roof's top 16 px,
except the 16 px door cell at the bottom, and
the art is left-aligned in its canvas so the door stays on the 8 px grid.

Writes res/img/textures/tilesets/props.{png,tsx}: 48x48 tiles (the largest
prop canvas), 8 per row. Each prop's canvas (its art rounded up to the 8 px
grid, art bottom-centred) sits at the tile's bottom-left, so a tile object
placed on the 8 px grid in Tiled puts the prop's left edge on the grid. Each
tile has type "prop" and properties name, kind and canvas ("WxH"); stand
props get their footprint as the tile's collision rect.

Tile ids are stable: props already in the .tsx keep their ids, new ones are
added after them (maps place props by id).

Animated parts: a prop may have `anim: {ms: 180, frames: 4, parts: [...]}`,
small parts of the art that move, drawn into extra frames (after all the
props, so prop ids never move) and played as the tile's Tiled animation
(the game plays it too; Tiled shows it). Parts, in the tile's pixels (the
canvas the art sits in, so smoke can rise above a roof):
  {glow: [x, y, w, h]}   warm pixels (lit windows, lamps) flicker brighter
  {light: [x, y, w, h]}  a window's glass (bluish pixels) lit warm from
                         inside, flickering like a fire
  {fire: [x, y, w, h]}   dark pixels (a kiln or forge mouth) burn in embers
  {smoke: [x, y]}        puffs rise from a chimney top at x, y (into the
                         transparent sky above it)
"""
from xml.sax.saxutils import escape
import os
import re
import yaml
from PIL import Image

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, '..', '..', 'img', 'textures', 'tilesets')
COLS = 8


def up(n):
    return max(8, (n + 7) // 8 * 8)


GLOW = [1.0, 1.14, 0.9, 1.08, 0.96, 1.18]
EMBERS = [(0x6b, 0x1a, 0x0a), (0xb8, 0x3a, 0x10), (0xf0, 0x7a, 0x1e), (0xff, 0xc4, 0x4a)]
SMOKE = [(0xc8, 0xc8, 0xcc), (0xa8, 0xa8, 0xb0), (0x8c, 0x8c, 0x96)]


def warm(c):
    r, g, b = c[:3]
    return r > 150 and r >= g >= b and r - b > 60


def animate(tile, anim, k):
    """Frame k of a prop's animated parts, drawn on a copy of its tile."""
    im = tile.copy()
    px = im.load()
    for part in anim.get('parts', []):
        if 'glow' in part:
            x0, y0, w, h = part['glow']
            f = GLOW[k % len(GLOW)]
            for y in range(y0, y0 + h):
                for x in range(x0, x0 + w):
                    c = px[x, y]
                    if c[3] and warm(c):
                        px[x, y] = tuple(min(255, int(v * f)) for v in c[:3]) + (c[3],)
        if 'light' in part:
            x0, y0, w, h = part['light']
            f = GLOW[k % len(GLOW)]
            for y in range(y0, y0 + h):
                for x in range(x0, x0 + w):
                    c = px[x, y]
                    r, g, b = c[:3]
                    if c[3] and b >= r and 40 < r + g + b < 600:  # glass, not the frame or outline
                        lum = (r + g + b) / 600
                        warmc = (255, int(150 + 80 * lum), int(40 + 60 * lum))
                        px[x, y] = tuple(min(255, int(v * (0.75 + 0.25 * lum) * f)) for v in warmc) + (255,)
        if 'fire' in part:
            x0, y0, w, h = part['fire']
            for y in range(y0, y0 + h):
                for x in range(x0, x0 + w):
                    c = px[x, y]
                    if c[3] and sum(c[:3]) < 200:  # the dark mouth
                        heat = (x * 7 + y * 13 + k * 5) % 9
                        px[x, y] = EMBERS[min(3, heat // 2)] + (255,) if heat < 8 else c
        if 'smoke' in part:
            sx, sy = part['smoke']
            n = anim.get('frames', 4)
            for i in range(3):  # three puffs, each rising and drifting
                t = (k + i * n / 3) % n / n
                cx, cy = int(sx + 3 * t + (i % 2)), int(sy - 2 - 14 * t)
                r = 1 if t < 0.5 else 2
                col = SMOKE[min(2, int(t * 3))]
                for dy in range(-r, r + 1):
                    for dx in range(-r, r + 1):
                        x, y = cx + dx, cy + dy
                        if dx * dx + dy * dy <= r * r and 0 <= x < im.width and 0 <= y < im.height and px[x, y][3] == 0:
                            px[x, y] = col + (255,)
    return im


def stable_order(spec, tsx_path):
    """Props already in the .tsx keep their ids; new ones follow."""
    old = []
    if os.path.exists(tsx_path):
        old = re.findall(r'<property name="name" value="([^"]+)"', open(tsx_path).read())
    names = [n for n in dict.fromkeys(old) if n in spec]
    return names + sorted(n for n in spec if n not in names)


def main():
    import sys
    spec_path = sys.argv[1] if len(sys.argv) > 1 else 'props.yml'
    if not os.path.isabs(spec_path):
        spec_path = os.path.join(HERE, spec_path)
    stem = os.path.splitext(os.path.basename(spec_path))[0]
    doc = yaml.safe_load(open(spec_path))
    spec = doc['props']
    tile = doc.get('tile', 48)
    TW, TH = (tile, tile) if isinstance(tile, int) else tile
    names = stable_order(spec, os.path.join(OUT, stem + '.tsx'))
    # Animation frames go after every prop, so prop ids never move.
    frames = {}  # name -> [tile ids of its extra frames]
    total = len(names)
    for name in names:
        anim = spec[name].get('anim')
        if anim:
            n = anim.get('frames', 4)
            frames[name] = list(range(total, total + n - 1))
            total += n - 1
    rows = (total + COLS - 1) // COLS
    sheet = Image.new('RGBA', (COLS * TW, rows * TH))
    xml = ['<?xml version="1.0" encoding="UTF-8"?>',
           f'<!-- GENERATED by res/sprites/interiors/build_props.py from {stem}.yml; do not edit. -->',
           f'<tileset version="1.10" tiledversion="1.12.2" name="{stem}" tilewidth="{TW}" tileheight="{TH}" tilecount="{total}" columns="{COLS}">',
           f' <image source="{stem}.png" width="{COLS * TW}" height="{rows * TH}"/>']
    for i, name in enumerate(names):
        p = spec[name]
        art = Image.open(os.path.join(HERE, stem, name + '.png')).convert('RGBA')
        cw, ch = up(art.width), up(art.height)
        if cw > TW or ch > TH:
            raise SystemExit(f'{name}: {cw}x{ch} is larger than {TW}x{TH}')
        tx, ty = (i % COLS) * TW, (i // COLS) * TH
        building = 'door' in p
        # canvas at the tile's bottom-left; art bottom-centred in the canvas
        # (buildings: left-aligned, so the door keeps its x)
        ax = 0 if building else (cw - art.width) // 2
        sheet.alpha_composite(art, (tx + ax, ty + TH - art.height))
        if name in frames:
            base = sheet.crop((tx, ty, tx + TW, ty + TH))
            sheet.paste(animate(base, p['anim'], 0), (tx, ty))  # frame 0 is the tile itself
            for k, fid in enumerate(frames[name], start=1):
                fx, fy = (fid % COLS) * TW, (fid // COLS) * TH
                sheet.paste(animate(base, p['anim'], k), (fx, fy))
        kind = p.get('kind', 'stand')
        xml.append(f' <tile id="{i}" type="prop">')
        xml.append('  <properties>')
        xml.append(f'   <property name="canvas" value="{cw}x{ch}"/>')
        if building:
            xml.append(f'   <property name="door" value="{p["door"]}"/>')
        xml.append(f'   <property name="kind" value="{kind}"/>')
        xml.append(f'   <property name="name" value="{name}"/>')
        if p.get('seats'):
            xml.append(f'   <property name="seats" value="{int(p["seats"])}"/>')
        if p.get('use_msg'):
            xml.append(f'   <property name="use_msg" value="{escape(str(p["use_msg"]), {chr(34): "&quot;"})}"/>')
        xml.append('  </properties>')
        if kind == 'stand':
            if building:
                # Seen from above the roof is the house: everything between the
                # walls is solid except the roof's top 16 px (walk behind it)
                # and the door cell at the bottom (step on it to go in).
                lo, hi = p['walls']
                d = p['door']
                top = TH - ch + 16
                rects = [(lo, top, hi - lo, TH - 16 - top),
                         (lo, TH - 16, d - lo, 16), (d + 16, TH - 16, hi - d - 16, 16)]
            else:
                fw, fh = p['footprint']
                rects = [((cw - fw) // 2, TH - fh, fw, fh)]
            xml.append('  <objectgroup draworder="index" id="2">')
            for j, (x, y, w, h) in enumerate(r for r in rects if r[2] > 0):
                xml.append(f'   <object id="{j + 1}" x="{x}" y="{y}" width="{w}" height="{h}"/>')
            xml.append('  </objectgroup>')
        if name in frames:
            ms = int(p['anim'].get('ms', 180))
            xml.append('  <animation>')
            for fid in [i] + frames[name]:
                xml.append(f'   <frame tileid="{fid}" duration="{ms}"/>')
            xml.append('  </animation>')
        xml.append(' </tile>')
    xml.append('</tileset>')
    sheet.save(os.path.join(OUT, stem + '.png'))
    open(os.path.join(OUT, stem + '.tsx'), 'w').write('\n'.join(xml) + '\n')
    print(f'{stem}: {len(names)} props, {total - len(names)} animation frames ({TW}x{TH})')


if __name__ == '__main__':
    main()
