#!/usr/bin/env python3
"""Lay out map object layers so Tiled draws them as the game does.

The game draws map objects like Tiled (datlib gridfiles/drawOrder.go):
object layers in layer order, and within a layer by its draworder (topdown:
by the object's bottom edge; index: as listed). Players and NPCs sort by
their feet in the "character layer", the object layer with the spawn
point (else the last with objects). Things you walk onto (floor props,
pressure entities such as doors and pads) draw at the bottom of their
layer.

So a map reads the same in the game and in Tiled when:
  - everything that stands (stand props, entities that aren't floor) is in
    the character layer, drawn topdown, where it sorts with the characters;
  - the floor things are in a "floor objects" layer (index order) just
    below it.

This moves objects into that layout, keeping how the game drew the map
before (all standing things sorted together by their base; floor things
under them, props then entities, each in layer then list order). Plain
tile objects (baked into the ground) and spawn points stay where they are.
Layers emptied by the move are removed. Running it again changes nothing.

    python3 res/tools/fix_draw_order.py            # fix every map
    python3 res/tools/fix_draw_order.py --check    # report, change nothing
    python3 res/tools/fix_draw_order.py path/to/map.tmj ...
"""
import argparse
import glob
import json
import os
import sys
import xml.etree.ElementTree as ET

ROOT = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..'))
WORLDS = os.path.join(ROOT, 'server', 'dat', 'worlds')
ENTDEFS = os.path.join(ROOT, 'server', 'dat', 'entdefs')
FLOOR_LAYER = 'floor objects'
SKIP_DIRS = {'gen', 'generated_tiled'}  # world generator output
GID_MASK = 0x1FFFFFFF


def floor_entity_types():
    """Entity types with a state you walk onto (collision_type pressure)."""
    pressure, types = set(), set()
    for path in glob.glob(os.path.join(ENTDEFS, '*.tsx')):
        try:
            root = ET.parse(path).getroot()
        except ET.ParseError:
            continue
        for tile in root.iter('tile'):
            t = tile.get('type') or ''
            if not t:
                continue
            types.add(t)
            for prop in tile.iter('property'):
                if prop.get('name') == 'collision_type' and prop.get('value') == 'pressure':
                    pressure.add(t)
    # houseDoor_open is a state of houseDoor: the entity is floor if any is.
    floor = set()
    for t in types:
        base = t.split('_')[0]
        if t in pressure or any(p == base or p.startswith(base + '_') for p in pressure):
            floor.add(t)
            floor.add(base)
    return floor


class Tilesets:
    """Resolves a gid to its tile's type and properties (for props)."""

    def __init__(self, doc, map_dir):
        self.refs = []
        for ts in doc.get('tilesets', []):
            tiles = {}
            if 'source' in ts:
                path = os.path.normpath(os.path.join(map_dir, ts['source']))
                try:
                    root = ET.parse(path).getroot()
                except (OSError, ET.ParseError):
                    root = None
                if root is not None:
                    for tile in root.iter('tile'):
                        props = {p.get('name'): p.get('value') for p in tile.iter('property')}
                        tiles[int(tile.get('id'))] = (tile.get('type') or '', props)
            else:
                for tile in ts.get('tiles', []):
                    props = {p['name']: p.get('value') for p in tile.get('properties', [])}
                    tiles[tile['id']] = (tile.get('type') or tile.get('class') or '', props)
            self.refs.append((ts['firstgid'], tiles))
        self.refs.sort(key=lambda r: r[0])

    def tile(self, gid):
        gid &= GID_MASK
        found = None
        for first, tiles in self.refs:
            if first <= gid:
                found = (first, tiles)
        if found is None:
            return '', {}
        return found[1].get(gid - found[0], ('', {}))


def classify(obj, tilesets, floor_types):
    """'spawn', 'tile' (baked plain tile object), 'floor' or 'stand'."""
    typ = (obj.get('type') or obj.get('class') or '').strip()
    name = (obj.get('name') or '').strip()
    gid = obj.get('gid', 0)
    if gid and not typ:
        ttype, props = tilesets.tile(gid)
        if ttype == 'prop':
            return 'floor' if props.get('kind', 'stand') != 'stand' else 'stand'
    entity = typ or name
    if entity.lower() == 'spawn' or typ.lower() == 'spawn':
        return 'spawn'
    if obj.get('template') and not entity:
        return 'stand'
    if entity:
        return 'floor' if entity in floor_types else 'stand'
    return 'tile'


def bottom(obj):
    """Tiled's topdown key: a tile object's y is its bottom edge."""
    return obj['y'] if obj.get('gid') else obj['y'] + obj.get('height', 0)


def box(obj, tilesets):
    """The object's drawn box (x0, y0, x1, y1): a tile object is anchored at
    its bottom-left; a prop's art is its canvas, at the bottom-left."""
    w, h = obj.get('width', 0), obj.get('height', 0)
    if obj.get('gid'):
        props = tilesets.tile(obj['gid'])[1]
        try:
            cw, ch = (int(v) for v in props.get('canvas', '').split('x'))
            w, h = cw, ch
        except ValueError:
            pass
        return obj['x'], obj['y'] - h, obj['x'] + w, obj['y']
    return obj['x'], obj['y'], obj['x'] + w, obj['y'] + h


def overlaps(a, b):
    return a[0] < b[2] and b[0] < a[2] and a[1] < b[3] and b[1] < a[3]


def plan(doc, tilesets, floor_types):
    """The new layers list, or None when the map already reads the same."""
    layers = doc.get('layers', [])
    objs = [i for i, l in enumerate(layers) if l.get('type') == 'objectgroup']
    if not objs:
        return None
    kinds = {i: [classify(o, tilesets, floor_types) for o in layers[i].get('objects', [])] for i in objs}

    char = next((i for i in objs if 'spawn' in kinds[i]), None)
    if char is None:
        with_things = [i for i in objs if any(k in ('stand', 'floor') for k in kinds[i])]
        char = with_things[-1] if with_things else objs[-1]

    # Standing things anywhere but the character layer move into it (they
    # sort with the characters in the game).
    stand_moves = [(i, o) for i in objs if i != char
                   for o, k in zip(layers[i].get('objects', []), kinds[i]) if k == 'stand']
    standing = [o for o, k in zip(layers[char].get('objects', []), kinds[char]) if k == 'stand'] + \
        [o for _, o in stand_moves]
    standing_boxes = [(bottom(o), box(o, tilesets)) for o in standing]

    # Floor things that would draw differently: in a layer above the
    # character layer (the game draws them under it), or in it over a
    # standing thing they overlap (Tiled sorts them by y; the game keeps
    # them underneath).
    def misdrawn(i, o):
        if i > char:
            return True
        if i < char:
            return False
        b, bx = bottom(o), box(o, tilesets)
        return any(overlaps(bx, sbx) and b >= sb for sb, sbx in standing_boxes)

    floor_moves = [(i, o) for i in objs
                   for o, k in zip(layers[i].get('objects', []), kinds[i])
                   if k == 'floor' and misdrawn(i, o)]
    draw_ok = layers[char].get('draworder', 'topdown') == 'topdown'
    if not stand_moves and not floor_moves and draw_ok:
        return None

    moved = {id(o) for _, o in stand_moves + floor_moves}
    floor_idx = next((i for i in objs if layers[i].get('name') == FLOOR_LAYER and i < char), None)
    # Floor things in the order the game drew them: props, then entities.
    floor_props = [o for _, o in floor_moves if classify(o, tilesets, set()) == 'floor']
    floor_ents = [o for _, o in floor_moves if classify(o, tilesets, set()) != 'floor']

    new_layers = []
    next_layer_id = doc.get('nextlayerid', 1)
    for i, layer in enumerate(layers):
        if layer.get('type') != 'objectgroup':
            new_layers.append(layer)
            continue
        keep = [o for o in layer.get('objects', []) if id(o) not in moved]
        if i == floor_idx:
            continue  # rebuilt just below the character layer
        if i == char:
            if floor_moves or floor_idx is not None:
                if floor_idx is not None:
                    fl = dict(layers[floor_idx])
                    existing = [o for o in fl.get('objects', []) if id(o) not in moved]
                else:
                    fl = {'draworder': 'index', 'id': next_layer_id, 'name': FLOOR_LAYER,
                          'opacity': 1, 'type': 'objectgroup', 'visible': True, 'x': 0, 'y': 0}
                    next_layer_id += 1
                    existing = []
                fl['draworder'] = 'index'
                fl['objects'] = existing + floor_props + floor_ents
                new_layers.append(fl)
            layer = dict(layer)
            layer['draworder'] = 'topdown'
            layer['objects'] = keep + [o for _, o in stand_moves]
            new_layers.append(layer)
            continue
        if not keep and layer.get('objects'):
            continue  # emptied by the move
        layer = dict(layer)
        layer['objects'] = keep
        new_layers.append(layer)
    return new_layers, next_layer_id, layers[char].get('name')


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('maps', nargs='*')
    ap.add_argument('--check', action='store_true', help='report maps that need fixing; change nothing')
    args = ap.parse_args()
    maps = args.maps or sorted(
        p for p in glob.glob(os.path.join(WORLDS, '*', '*.tmj'))
        if os.path.basename(os.path.dirname(p)) not in SKIP_DIRS)
    floor_types = floor_entity_types()
    needs = 0
    for path in maps:
        with open(path) as f:
            doc = json.load(f)
        result = plan(doc, Tilesets(doc, os.path.dirname(path)), floor_types)
        if result is None:
            continue
        needs += 1
        rel = os.path.relpath(path, ROOT)
        layers, next_layer_id, char = result
        if args.check:
            print(f'needs fixing: {rel} (character layer "{char}")')
            continue
        doc['layers'] = layers
        doc['nextlayerid'] = next_layer_id
        with open(path, 'w') as f:
            json.dump(doc, f, indent=1)
            f.write('\n')
        print(f'fixed {rel}: standing things in "{char}", floor things in "{FLOOR_LAYER}" below it')
    if args.check and needs:
        sys.exit(1)
    if not needs:
        print('all maps draw the same in Tiled and the game')


if __name__ == '__main__':
    main()
