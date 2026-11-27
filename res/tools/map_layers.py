#!/usr/bin/env python3
"""Standard map tile layers: check them, and fix maps to follow them.

Tile layers are named by elevation level, bottom to top (res/ART_RULES.md,
"Map layers"):

    0_base      the fill under everything: sea, or a full fill of ground
    1_ground    land at sea level: sand, grass, mud, ravine, paths
    2_hill      raised land and its steps
    3_wall      castle walls

More layers on the same level are numbered after it (1_1_ground: grass over
the sand of 1_ground); a name ending in _decor holds that level's decor
(decor=true tiles, e.g. flowers): 1_2_ground_decor. Generated layers sit at
their level: "2_hill faces (generated)" above the last layer of level 2 or
below, "<wall layer> faces (generated)" directly under its wall layer.
Object layers come after every tile layer.

A tile's level comes from its tileset: the `level` property of its wang
colours (the highest of its corners; grass_terrains.tsx) or of the whole
tileset (water.tsx, steps.tsx). Tiles without one (interiors) are not
checked. The base also takes full fills (all four corners one colour).

Checks (--check, used by `make datlint`): names, order, every tile on a layer
of its own level, decor only on _decor layers, overlay tiles (generated
faces) only on generated layers.

Fix (default): renames and reorders layers by what they hold, and moves
tiles on the wrong level to a layer of their own level (the lowest one when
moving up, the highest when moving down, creating one when the cell is
taken), so every cell draws as before. Wall-face layers are dropped: run
`make sprites` afterwards to re-place the generated faces under the new
names. Running it again changes nothing.

    python3 res/tools/map_layers.py            # fix every map
    python3 res/tools/map_layers.py --check    # report, change nothing
    python3 res/tools/map_layers.py path/to/map.tmj ...
"""
import argparse
import collections
import glob
import json
import os
import re
import sys
import xml.etree.ElementTree as ET

try:
    from PIL import Image
except ImportError:  # opacity unknown: covered tiles are left for a hand fix
    Image = None

ROOT = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..'))
WORLDS = os.path.join(ROOT, 'server', 'dat', 'worlds')
SKIP_FIX_DIRS = {'gen', 'generated_tiled'}  # world generator output: checked, not fixed
GID_MASK = 0x1FFFFFFF
ROLES = ['base', 'ground', 'hill', 'wall']
GENERATED = ' (generated)'
HILL_FACES = '2_hill faces (generated)'
OLD_HILL_FACES = {'faces (generated)', 'face caps (generated)'}
RESERVED = {'crops', 'sand_holes'}  # server-added layers; the client merges same-named layers
NAME = re.compile(r'^(\d)(?:_(\d+))?_([a-z]+)(_decor)?$')
SHOW = 4  # cells listed per problem


def layer_name(level, sub, decor=False):
    role = ROLES[level]
    return f'{level}_{role}' if sub == 0 and not decor else f'{level}_{sub}_{role}' + ('_decor' if decor else '')


def parse_name(name):
    """(level, sub, decor) of a standard name, or None."""
    m = NAME.match(name)
    if not m:
        return None
    level, sub, role, decor = int(m.group(1)), int(m.group(2) or 0), m.group(3), bool(m.group(4))
    if level >= len(ROLES) or ROLES[level] != role or (decor and sub == 0):
        return None
    return level, sub, decor


# ---- tilesets ----

class Tile:
    __slots__ = ('level', 'fill', 'decor', 'overlay', 'colours', 'opaque', 'joins')

    def __init__(self):
        self.level, self.fill, self.decor, self.overlay, self.colours = None, False, False, False, ()
        self.opaque = False  # every pixel drawn: nothing under it shows
        self.joins = None  # a bridge tile (wangset "bridges"): the sides it joins on, e.g. 'NS'


def _props(el):
    out = {}
    if el is None:
        return out
    for p in el.findall('./properties/property'):
        out[p.get('name')] = p.get('value')
    return out


_tsx_cache = {}
LEVEL0 = set()  # wang colours of level 0 (water), from the tilesets read


def read_tsx(path):
    """{local id: Tile} for every tile that has something to say."""
    if path in _tsx_cache:
        return _tsx_cache[path]
    root = ET.parse(path).getroot()
    whole = _props(root).get('level')
    tiles = collections.defaultdict(Tile)
    count = int(root.get('tilecount', '0'))
    if whole is not None:
        for i in range(count):
            tiles[i].level = int(whole)
    for t in root.findall('tile'):
        props = _props(t)
        tile = tiles[int(t.get('id'))]
        tile.decor = props.get('decor') == 'true'
        tile.overlay = props.get('overlay') == 'true'
    for ws in root.findall('./wangsets/wangset'):
        colours = []
        for c in ws.findall('wangcolor'):
            lv = _props(c).get('level')
            colours.append((c.get('name'), int(lv) if lv is not None else None))
            if lv is not None and int(lv) == 0:
                LEVEL0.add(c.get('name'))
        idx = (1, 3, 5, 7) if ws.get('type') == 'corner' else (0, 2, 4, 6)
        for wt in ws.findall('wangtile'):
            ids = [int(v) for v in wt.get('wangid').split(',')]
            if ws.get('name') == 'bridges':
                tiles[int(wt.get('tileid'))].joins = ''.join(d for d, i in zip('NESW', (0, 2, 4, 6)) if ids[i])
            used = [ids[i] for i in idx if ids[i]]
            if not used:
                continue
            tile = tiles[int(wt.get('tileid'))]
            levels = [colours[c - 1][1] for c in used if colours[c - 1][1] is not None]
            if levels:
                tile.level = max(levels + ([tile.level] if tile.level is not None else []))
            tile.colours = tuple(sorted(set(tile.colours) | {colours[c - 1][0] for c in used}))
            if ws.get('type') == 'corner' and len(used) == 4 and len(set(used)) == 1:
                tile.fill = True
    img = root.find('image')
    if img is not None and Image is not None:
        tw, th = int(root.get('tilewidth')), int(root.get('tileheight'))
        cols = int(root.get('columns', '0')) or 1
        try:
            alpha = Image.open(os.path.join(os.path.dirname(path), img.get('source'))).convert('RGBA').getchannel('A')
            for i in range(count):
                x, y = (i % cols) * tw, (i // cols) * th
                lo, _ = alpha.crop((x, y, x + tw, y + th)).getextrema()
                if lo > 0:
                    tiles[i].opaque = True
        except OSError:
            pass
    _tsx_cache[path] = dict(tiles)
    return _tsx_cache[path]


class Tilesets:
    def __init__(self, doc, map_dir):
        self.sets = []
        for ts in doc.get('tilesets', []):
            src = ts.get('source')
            tiles = {}
            if src and src.endswith('.tsx'):
                p = os.path.normpath(os.path.join(map_dir, src))
                if os.path.exists(p):
                    tiles = read_tsx(p)
            self.sets.append((ts['firstgid'], tiles))
        self.sets.sort(key=lambda s: s[0])
        self._empty = Tile()

    def tile(self, gid):
        g = gid & GID_MASK
        if g == 0:
            return None
        for first, tiles in reversed(self.sets):
            if g >= first:
                return tiles.get(g - first, self._empty)
        return self._empty


# ---- checks ----

def majority(counter, default):
    """Most common key (ties: the lowest), or default."""
    return min(counter.items(), key=lambda kv: (-kv[1], kv[0]))[0] if counter else default


def is_generated(name):
    return name.endswith(GENERATED)


def wall_source(name):
    """The wall layer a '<layer> faces (generated)' layer belongs to, or None."""
    if name in OLD_HILL_FACES or name == HILL_FACES or not name.endswith(' faces' + GENERATED):
        return None
    return name[:-len(' faces' + GENERATED)]


def cells(layer, width, limit=SHOW):
    return ', '.join(f'({i % width},{i // width})' for i in layer[:limit]) + (' ...' if len(layer) > limit else '')


def check(doc, ts):
    """Problems with a map's layers, as strings."""
    issues = []
    width = doc.get('width', 1)
    layers = doc.get('layers', [])
    names = collections.Counter(l.get('name', '') for l in layers)
    for n, k in names.items():
        if k > 1:
            issues.append(f'{k} layers are called "{n}"; names must be unique')
        if n in RESERVED:
            issues.append(f'layer "{n}": the name is reserved for the server\'s own layer')
    seen_object = False
    last = (-1, -1)
    tile_layers = [l for l in layers if l.get('type') == 'tilelayer']
    for i, l in enumerate(layers):
        name = l.get('name', '')
        if l.get('type') != 'tilelayer':
            if l.get('type') == 'objectgroup':
                seen_object = True
            continue
        if seen_object:
            issues.append(f'layer "{name}": tile layers must come before the object layers')
        if is_generated(name):
            src = wall_source(name)
            if name in OLD_HILL_FACES:
                issues.append(f'layer "{name}": old name, now "{HILL_FACES}" (run the fix, then make sprites)')
            elif src is not None:
                nxt = layers[i + 1].get('name') if i + 1 < len(layers) else None
                if nxt != src:
                    issues.append(f'layer "{name}" must sit directly under "{src}"')
            elif name == HILL_FACES:
                above = [parse_name(x.get('name', '')) for x in tile_layers[tile_layers.index(l) + 1:]]
                below = [parse_name(x.get('name', '')) for x in tile_layers[:tile_layers.index(l)]]
                if any(a and a[0] <= 2 for a in above) or any(b and b[0] > 2 for b in below):
                    issues.append(f'layer "{name}" must sit above every layer of level 2 or below, and under level 3')
            for c, g in enumerate(l.get('data') or []):
                t = ts.tile(g)
                if t is not None and not t.overlay:
                    issues.append(f'layer "{name}": a generated layer holds a hand-placed tile at ({c % width},{c // width})')
                    break
            continue
        parsed = parse_name(name)
        if parsed is None:
            issues.append(f'layer "{name}": not a standard name (0_base, 1_ground, 1_1_ground, 1_2_ground_decor, 2_hill, 3_wall ...)')
            continue
        level, sub, decor = parsed
        fill = base_fill(l, ts) if level == 0 else None
        if (level, sub) <= last:
            issues.append(f'layer "{name}": out of order (layers go by level, then number, bottom to top)')
        last = max(last, (level, sub))
        wrong = collections.defaultdict(list)
        for c, g in enumerate(l.get('data') or []):
            t = ts.tile(g)
            if t is None:
                continue
            if t.overlay:
                wrong['an overlay tile (generated faces belong on a "(generated)" layer)'].append(c)
            elif decor and not t.decor:
                wrong['a non-decor tile on a decor layer'].append(c)
            elif not decor and t.decor:
                wrong['a decor tile (put decor on a _decor layer)'].append(c)
            elif not decor and misplaced(t, level, fill):
                where = '+'.join(t.colours) or 'level %d' % t.level
                wrong[f'level-{t.level} tiles ({where}) belong on a {ROLES[t.level]} layer'].append(c)
        for what, at in wrong.items():
            issues.append(f'layer "{name}": {len(at)} x {what}: {cells(at, width)}')
    return issues + bridge_issues(doc, ts)


STEP = {'N': (0, -1), 'E': (1, 0), 'S': (0, 1), 'W': (-1, 0)}
OPPOSITE = {'N': 'S', 'S': 'N', 'E': 'W', 'W': 'E'}


def bridge_issues(doc, ts):
    """Bridges (res/ART_RULES.md "Bridges"): strips one tile wide whose
    tiles join up; spans stand over open water, ends land on the shore."""
    issues = []
    width, height = doc.get('width', 1), doc.get('height', 1)
    tile_layers = [l for l in doc.get('layers', []) if l.get('type') == 'tilelayer' and not is_generated(l.get('name', ''))]
    at = lambda l, x, y: ts.tile((l.get('data') or [0] * (width * height))[y * width + x])  # noqa: E731
    for k, l in enumerate(tile_layers):
        for y in range(height):
            for x in range(width):
                t = at(l, x, y)
                if t is None or t.joins is None:
                    continue
                where = f'layer "{l.get("name")}": bridge at ({x},{y})'
                for d, (dx, dy) in STEP.items():
                    nx, ny = x + dx, y + dy
                    if not (0 <= nx < width and 0 <= ny < height):
                        continue  # strips may run off the map
                    n = at(l, nx, ny)
                    joins_back = n is not None and n.joins is not None and OPPOSITE[d] in n.joins
                    if d in t.joins and not joins_back:
                        issues.append(f'{where} joins {d} but ({nx},{ny}) is not a bridge joining back')
                    elif d not in t.joins and n is not None and n.joins is not None:
                        issues.append(f'{where} has a bridge beside it at ({nx},{ny}): a bridge is a strip one tile wide')
                ground = [b for b in (at(m, x, y) for m in tile_layers[:k])
                          if b is not None and b.level is not None and b.level >= 1 and not b.decor and b.joins is None]
                if len(t.joins) == 2 and ground:
                    issues.append(f'{where}: a span stands over open water, not on ground')
                if len(t.joins) == 1 and not ground:
                    issues.append(f'{where}: an end lands on the shore (ground under it)')
    return issues


# ---- fix ----

def misplaced(t, level, fill=None):
    """Whether tile t does not belong on a terrain layer of this level. The
    base (level 0) also takes full fills, and any tile made only of the base's
    own fill terrain (fill) and level-0 terrain: a grass base with gaps."""
    if t is None or t.level is None or t.overlay or t.decor or t.level == level:
        return False
    if level == 0 and (t.fill or (fill is not None and set(t.colours) <= {fill} | LEVEL0)):
        return False
    return True


def base_fill(layer, ts):
    """The terrain a base layer is filled with (its most common full fill)."""
    fills = collections.Counter()
    for g in layer.get('data') or []:
        t = ts.tile(g)
        if t is not None and t.fill and len(t.colours) == 1:
            fills[t.colours[0]] += 1
    return majority(fills, None) if fills else None


def fix(doc, ts):
    """Rewrites doc's layers to the standard. Returns (changed, tiles removed
    as hidden)."""
    before = json.dumps(doc['layers'], sort_keys=True)
    layers = doc['layers']
    width, height = doc['width'], doc['height']
    n = width * height
    own = [l for l in layers if l.get('type') == 'tilelayer' and not is_generated(l.get('name', ''))]
    tile_layers = [l for l in layers if l.get('type') == 'tilelayer']
    for l in own:
        l['data'] = list(l.get('data') or [0] * n)
    at = lambda l, c: ts.tile(l['data'][c] if c < len(l.get('data') or []) else 0)  # noqa: E731
    hidden = 0

    # 1. Decor under a later layer's non-decor tile is never seen (the game
    # drops it, gridfiles dropCovered): remove it before anything moves.
    for i, l in enumerate(tile_layers):
        if l not in own:
            continue
        for c in range(n):
            t = at(l, c)
            if t is not None and t.decor and any((b := at(m, c)) is not None and not b.decor for m in tile_layers[i + 1:]):
                l['data'][c] = 0
                hidden += 1

    # 2. What each layer is: decor (only decor tiles), else terrain of its
    # most common level (the lowest layer is the base). Decor on a terrain
    # layer is moved out to a decor layer below.
    terrain, decor_layers = [], []
    for pos, l in enumerate(own):
        present = [t for t in (at(l, c) for c in range(n)) if t is not None]
        parsed = parse_name(l.get('name', ''))
        if present and all(t.decor for t in present):
            decor_layers.append(l)
            continue
        if not present and pos > 0 and (parsed is None or parsed[2]):
            continue  # an empty non-standard layer: dropped
        if not terrain:
            level = 0
        elif not present:
            level = parsed[0]
        else:
            level = majority(collections.Counter(t.level for t in present if t.level is not None and not t.overlay),
                             terrain[-1]['level'])
        terrain.append({'level': level, 'layer': l, 'pos': float(pos), 'orig': pos})

    def entry_of(l):
        return next((e for e in terrain if e['layer'] is l), None)

    # 3. Each decor tile belongs to the level of the ground under it.
    decor_tiles = []  # (level, original order, cell, gid)
    for i, l in enumerate(own):
        for c in range(n):
            t = at(l, c)
            if t is None or not t.decor:
                continue
            level = 0
            for m in reversed(own[:i]):
                b = at(m, c)
                if b is None or b.decor:
                    continue
                me = entry_of(m)
                base_level = me['level'] if me else 0
                fill = base_fill(m, ts) if base_level == 0 else None
                level = b.level if misplaced(b, base_level, fill) else base_level
                break
            decor_tiles.append((level, i, c, l['data'][c]))
            l['data'][c] = 0

    def new_layer(level, pos):
        entry = {'level': level, 'pos': pos, 'orig': None, 'layer': {
            'data': [0] * n, 'height': height, 'id': None, 'name': '', 'opacity': 1,
            'type': 'tilelayer', 'visible': True, 'width': width, 'x': 0, 'y': 0}}
        terrain.append(entry)
        return entry

    # 4. Terrain on the wrong level moves to a layer of its own level: up into
    # the lowest layer of that level, down into the highest, or a new layer
    # beyond it. Under an opaque tile it is never seen and is removed; where
    # the move would change which tiles draw over it (it may show through an
    # edge), it stays for a hand fix (reported).
    for e in list(terrain):
        l = e['layer']
        k = own.index(l) if l in own else len(own)
        fill = base_fill(l, ts) if e['level'] == 0 else None
        for c in range(n):
            t = at(l, c)
            if not misplaced(t, e['level'], fill):
                continue
            same = sorted((x for x in terrain if x['level'] == t.level), key=lambda x: x['pos'])
            up = t.level > e['level']
            nearest = (same[0] if up else same[-1]) if same else None
            dest = nearest if nearest is not None and nearest['layer']['data'][c] == 0 else None
            if dest is None:
                if same:
                    dpos = (same[0]['pos'] - 0.001) if up else (same[-1]['pos'] + 0.001)
                else:
                    dpos = e['pos'] + (0.5 if up else -0.5)
            else:
                dpos = dest['pos']
            # A layer that draws over the tile now but not after the move, or
            # the other way round, would change how the cell looks.
            dkey = (t.level, dpos)
            flipped = []
            for x in terrain:
                if x is e or x['layer'] not in own or x['layer']['data'][c] == 0:
                    continue
                over_now = own.index(x['layer']) > k
                over_after = (x['level'], x['pos']) > dkey
                if over_now != over_after:
                    flipped.append(at(x['layer'], c))
            over_now = [b for b in (at(m, c) for m in own[k + 1:]) if b is not None and not b.decor]
            if any(b.opaque for b in over_now):
                l['data'][c] = 0  # under an opaque tile: never seen
                hidden += 1
                continue
            if any(b is not None and not b.decor for b in flipped):
                continue  # moving it would change the cell: left for a hand fix (reported)
            if dest is None:
                dest = new_layer(t.level, dpos)
            dest['layer']['data'][c] = l['data'][c]
            l['data'][c] = 0
            e['moved'] = dest['moved'] = True

    # Terrain layers left empty (by moves, or decor taken out) go; not the base.
    terrain = [e for e in terrain if any(e['layer']['data']) or e['orig'] == 0]

    # 5. One decor layer per level, re-using the old decor layers (and their
    # ids) in order; the upper of two decor tiles in a cell wins.
    by_level = collections.defaultdict(lambda: [0] * n)
    for level, _, c, g in sorted(decor_tiles, key=lambda d: d[1]):
        by_level[level][c] = g
    spare = list(decor_layers)
    decor_entries = []
    for level in sorted(by_level):
        l = spare.pop(0) if spare else new_layer(level, 0)['layer']
        if terrain and terrain[-1]['layer'] is l:
            terrain.pop()
        l['data'] = by_level[level]
        decor_entries.append({'level': level, 'layer': l})

    # 6. Order and names: per level its terrain layers, then its decor.
    terrain.sort(key=lambda e: (e['level'], e['pos']))
    ordered = []
    for level in sorted({e['level'] for e in terrain} | {d['level'] for d in decor_entries}):
        ordered += [(e, False) for e in terrain if e['level'] == level]
        ordered += [(d, True) for d in decor_entries if d['level'] == level]
    sub = collections.Counter()
    for e, decor in ordered:
        e['layer']['name'] = layer_name(e['level'], sub[e['level']], decor)
        sub[e['level']] += 1

    # 7. Generated layers: hill faces above every layer of level 2 or below;
    # wall faces under their wall layer when it keeps its name and its tiles,
    # else dropped (`make sprites` or the Tall Faces extension puts them back
    # under whichever layer now holds the walls).
    hill_faces, wall_faces = None, {}
    for l in tile_layers:
        name = l.get('name', '')
        if not is_generated(name) or name == 'face caps (generated)':
            continue
        if name in OLD_HILL_FACES or name == HILL_FACES:
            l['name'] = HILL_FACES
            hill_faces = l
        else:
            wall_faces[wall_source(name)] = l
    out = []
    for k, (e, decor) in enumerate(ordered):
        wf = wall_faces.get(e['layer']['name'])
        if wf is not None and not decor and e['layer'].get('_orig') == e['layer']['name'] and not e.get('moved'):
            out.append(wf)
        out.append(e['layer'])
        if hill_faces is not None and e['level'] <= 2 and not any(x['level'] <= 2 for x, _ in ordered[k + 1:]):
            out.append(hill_faces)
            hill_faces = None
    if hill_faces is not None:
        out.append(hill_faces)
    doc['layers'] = out + [l for l in layers if l.get('type') != 'tilelayer']

    # Ids for new layers.
    next_id = max([doc.get('nextlayerid', 1)] + [l.get('id') or 0 for l in doc['layers']])
    for l in doc['layers']:
        if l.get('id') is None:
            l['id'] = next_id
            next_id += 1
    doc['nextlayerid'] = max(doc.get('nextlayerid', 1), next_id)
    return json.dumps(doc['layers'], sort_keys=True) != before, hidden


# ---- writing, in Tiled's own layout ----

def dump(doc):
    """JSON like Tiled writes it (1-space indent, tile data in map rows)."""
    width = doc.get('width', 1)
    holders = {}

    def walk(o):
        if isinstance(o, dict):
            for k, v in o.items():
                if k == 'data' and isinstance(v, list) and all(isinstance(x, int) for x in v):
                    key = f'@@DATA{len(holders)}@@'
                    holders[key] = v
                    o[k] = key
                else:
                    walk(v)
        elif isinstance(o, list):
            for v in o:
                walk(v)
    copy = json.loads(json.dumps(doc))
    walk(copy)
    text = json.dumps(copy, indent=1, ensure_ascii=False)
    for key, v in holders.items():
        rows = [', '.join(str(x) for x in v[r:r + width]) for r in range(0, len(v), width)]
        text = text.replace(f'"{key}"', '[' + ',\n            '.join(rows) + ']')
    return text + '\n'


def maps_under(dirs_ok):
    out = []
    for p in sorted(glob.glob(os.path.join(WORLDS, '**', '*.tmj'), recursive=True)):
        if dirs_ok(os.path.basename(os.path.dirname(p))):
            out.append(p)
    return out


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('maps', nargs='*')
    ap.add_argument('--check', action='store_true', help='report problems; change nothing')
    args = ap.parse_args()
    if args.maps:
        maps = [os.path.abspath(m) for m in args.maps]
    elif args.check:
        maps = maps_under(lambda d: True)
    else:
        maps = maps_under(lambda d: d not in SKIP_FIX_DIRS)
    bad = 0
    for path in maps:
        rel = os.path.relpath(path, ROOT)
        with open(path) as f:
            doc = json.load(f)
        ts = Tilesets(doc, os.path.dirname(path))
        if not args.check:
            for l in doc['layers']:
                if l.get('type') == 'tilelayer':
                    l['_orig'] = l.get('name', '')
            changed, hidden = fix(doc, ts)
            for l in doc['layers']:
                l.pop('_orig', None)
            if changed:
                with open(path, 'w') as f:
                    f.write(dump(doc))
                note = f' ({hidden} hidden tiles removed)' if hidden else ''
                print(f'fixed {rel}{note}: ' + ' | '.join(l['name'] for l in doc['layers']))
        issues = check(doc, ts)
        if issues:
            bad += 1
            print(f'{rel}:')
            for i in issues:
                print(f'  {i}')
    if bad:
        print(f'{bad} map(s) break the layer rules (res/ART_RULES.md "Map layers"; fix: python3 res/tools/map_layers.py)')
        if args.check:
            sys.exit(1)
    else:
        print('all map layers follow the rules')


if __name__ == '__main__':
    main()
