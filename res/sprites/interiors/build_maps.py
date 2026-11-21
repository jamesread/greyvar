"""Write the isleOfStarting house interiors with house_interior.tsx.

Each house keeps its room box (so door teleports and NPC spots stay valid):
R0 = top wall row (now the lower half of a 2-tile back wall; R0-1 its upper
half), R1 = bottom wall row with the doorway at DOOR, C0/C1 side walls.
Furniture and decor are props (props.yml, build_props.py) on the props object
layer; see HOUSES.
"""
import json, os, random, sys, copy

import yaml

WD = sys.argv[1]           # worlds/isleOfStarting_dev_tiled
IDX = json.load(open(sys.argv[2]))
TSX_REL = '../../../../res/img/textures/tilesets/house_interior.tsx'

F = {(int(k) if k.isdigit() else k): v for k, v in IDX['furn'].items()}

HOUSES = {
    # Furniture is props (res/ART_RULES.md "Props"): (name, col, row) puts a
    # prop's canvas with its left edge at col*16 and its bottom on row (it
    # stands on that row); halves (e.g. 4.5) place it on the 8 px grid. Wall
    # props (windows, paintings) hang with their bottom on the back wall's
    # lower row (R0). Keep the way from the door to the NPC, and the NPC's
    # stroll (1.5 cells either side), clear.
    '1.2.redHouse.tmj': dict(  # Bill the farmer
        box=(4, 10, 3, 12), door=7, paper='cream', seed=1,
        props=[('window', 8, 4), ('fireplace', 4, 5), ('stove', 7, 5), ('kitchen_counter', 8.5, 5),
               ('plant', 11, 5), ('barrel', 10, 6), ('chair', 4, 7), ('rug_red', 6, 8),
               ('dining_table', 4, 9), ('bed_single', 10, 9)]),
    '0.0.tailorShop.tmj': dict(  # Geraldine; the mannequins are entities
        box=(2, 11, 1, 11), door=6, paper='rose', seed=2,
        props=[('window', 3, 2), ('fabric_shelf', 2, 3), ('drawers', 4, 3), ('rug_red', 5, 8),
               ('sewing_table', 2, 7), ('stool', 2.5, 8), ('coat_stand', 2, 10), ('sofa', 3, 10),
               ('plant', 8, 10), ('mirror', 9, 10)]),
    '0.0.professorHouse.tmj': dict(  # Ivan
        box=(2, 11, 1, 11), door=6, paper='sage', seed=3,
        props=[('chalkboard', 9, 2), ('bookshelf', 2, 3), ('bookshelf', 4, 3), ('grandfather_clock', 7.5, 3),
               ('plant', 10, 3), ('globe', 10, 6), ('desk', 2, 8), ('chair', 3, 9), ('rug_blue', 5, 9),
               ('armchair', 2, 10), ('floor_lamp', 3, 10)]),
    '1.2.salon.tmj': dict(  # Claire
        box=(2, 11, 1, 11), door=6, paper='sky', seed=4,
        props=[('window', 5, 2), ('painting', 9, 2), ('vanity', 2, 3), ('vanity', 8, 3),
               ('barber_chair', 2, 5), ('barber_chair', 8.5, 5), ('basin', 2, 8), ('basin', 3, 8),
               ('side_table', 9, 8), ('plant', 2, 10), ('bench', 7.5, 10), ('plant', 10, 10)]),
    '0.1.hermanHouse.tmj': dict(  # Herman's Rift Bank
        box=(2, 11, 1, 11), door=6, paper='bank', seed=5,
        props=[('painting', 2, 2), ('wall_clock', 5, 2), ('ledger_desk', 2, 3), ('vault', 8, 3),
               ('teller_counter', 4.5, 6), ('coin_table', 2, 7), ('coin_table', 9, 7),
               ('bench', 2, 10), ('armchair', 8, 10), ('grandfather_clock', 10, 10)]),
}

PROPS_REL = '../../../../res/img/textures/tilesets/props.tsx'
PROPS_YML = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'props.yml')
PROP_NAMES = sorted(yaml.safe_load(open(PROPS_YML))['props'])
PROP_TILE = 48  # props.tsx tile size


def house_tilecount():
    tsx = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..', 'img', 'textures', 'tilesets', 'house_interior.tsx')
    import re
    return int(re.search(r'tilecount="(\d+)"', open(tsx).read()).group(1))


def build(name, h, base_doc):
    R0, R1, C0, C1 = h['box']
    W = H = 16
    rng = random.Random(h['seed'])
    room = [IDX['void'] + 1] * (W * H)

    def put(layer, r, c, tid):
        if 0 <= r < H and 0 <= c < W:
            layer[r * W + c] = tid + 1

    wp = IDX['walls'][h['paper']]
    for c in range(C0, C1 + 1):
        if c == C0:
            put(room, R0 - 1, c, IDX['corner_L']); put(room, R0, c, IDX['side_L'])
        elif c == C1:
            put(room, R0 - 1, c, IDX['corner_R']); put(room, R0, c, IDX['side_R'])
        else:
            put(room, R0 - 1, c, wp['upper']); put(room, R0, c, wp['lower'])
    for r in range(R0 + 1, R1):
        put(room, r, C0, IDX['side_L']); put(room, r, C1, IDX['side_R'])
        for c in range(C0 + 1, C1):
            put(room, r, c, rng.choice(IDX['floor']))
    for c in range(C0, C1 + 1):
        t = IDX['bottom']
        if c == C0: t = IDX['bottom_L']
        elif c == C1: t = IDX['bottom_R']
        elif c == h['door'] - 1: t = IDX['door_L']
        elif c == h['door'] + 1: t = IDX['door_R']
        elif c == h['door']: t = rng.choice(IDX['floor'])
        put(room, R1, c, t)

    doc = copy.deepcopy(base_doc)
    objects = None
    for l in doc.get('layers', []):
        if l['type'] == 'objectgroup' and l.get('name') != 'props':
            objects = l
    if objects is None:
        objects = {'draworder': 'topdown', 'id': 5, 'name': 'Object Layer 1', 'objects': [],
                   'opacity': 1, 'type': 'objectgroup', 'visible': True, 'x': 0, 'y': 0}
    for o in objects['objects']:
        if o.get('type') == 'stoneDoorway':
            o['type'] = 'houseExit'

    def layer(i, nm, data):
        return {'data': data, 'height': H, 'id': i, 'name': nm, 'opacity': 1,
                'type': 'tilelayer', 'visible': True, 'width': W, 'x': 0, 'y': 0}
    objects['id'] = 5
    props_first = 1 + house_tilecount()
    props = {'draworder': 'topdown', 'id': 6, 'name': 'props', 'type': 'objectgroup', 'opacity': 1,
             'visible': True, 'x': 0, 'y': 0, 'objects': []}
    next_id = max([o.get('id', 0) for o in objects['objects']] + [doc.get('nextobjectid', 1) - 1]) + 1
    for name, col, row in h['props']:
        props['objects'].append({'id': next_id, 'gid': props_first + PROP_NAMES.index(name), 'name': name,
                                 'rotation': 0, 'type': '', 'visible': True, 'width': PROP_TILE, 'height': PROP_TILE,
                                 'x': int(col * 16), 'y': int((row + 1) * 16)})
        next_id += 1
    doc['layers'] = [layer(1, 'room', room), props, objects]
    doc['tilesets'] = [{'firstgid': 1, 'source': TSX_REL}, {'firstgid': props_first, 'source': PROPS_REL}]
    doc['nextlayerid'] = 7
    doc['nextobjectid'] = next_id
    doc['width'], doc['height'] = W, H
    return doc


if __name__ == '__main__':
    for name, h in HOUSES.items():
        path = os.path.join(WD, name)
        if os.path.exists(path):
            base = json.load(open(path))
        else:
            base = json.load(open(os.path.join(WD, '0.0.tailorShop.tmj')))
            for l in base['layers']:
                if l['type'] == 'objectgroup':
                    l['objects'] = []
        doc = build(name, h, base)
        if name == '0.1.hermanHouse.tmj':
            objs = [l for l in doc['layers'] if l['type'] == 'objectgroup' and l['name'] != 'props'][0]
            objs['objects'] = [
                {'height': 16, 'id': 1, 'name': 'Herman', 'rotation': 0, 'type': 'herman',
                 'visible': True, 'width': 16, 'x': 96, 'y': 64},
                {'height': 16, 'id': 2, 'name': 'way out', 'rotation': 0, 'type': 'houseExit',
                 'visible': True, 'width': 16, 'x': 96, 'y': 176,
                 'properties': [{'name': 'teleport_destination', 'type': 'string', 'value': '0.1.tmj'},
                                {'name': 'teleport_x', 'type': 'int', 'value': 7},
                                {'name': 'teleport_y', 'type': 'int', 'value': 10}]},
            ]
            doc['nextobjectid'] = 3
        json.dump(doc, open(path, 'w'), indent=1)
        print('wrote', name)
