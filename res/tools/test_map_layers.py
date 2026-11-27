"""Tests for map_layers.py (run: python3 -m unittest discover -s res/tools)."""
import json
import os
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import map_layers as ml  # noqa: E402

TILESETS = os.path.join(ml.ROOT, 'res', 'img', 'textures', 'tilesets')
GRASS = os.path.join(TILESETS, 'grass_terrains.tsx')
FLORA = os.path.join(TILESETS, 'flora.tsx')
FLORA_FIRST = 2000
BRIDGES = os.path.join(TILESETS, 'bridges.tsx')
BRIDGE_FIRST = 3000


def find(tiles, pred):
    return next(i for i, t in sorted(tiles.items()) if pred(t))


class Fixture:
    """A 4x4 map next to a temp dir, using the real tilesets."""

    def __init__(self):
        grass = ml.read_tsx(GRASS)
        flora = ml.read_tsx(FLORA)
        self.water = 1 + find(grass, lambda t: t.fill and t.colours == ('water',))
        self.grass = 1 + find(grass, lambda t: t.fill and t.colours == ('grass',))
        self.high = 1 + find(grass, lambda t: t.level == 2 and 'high' in t.colours and not t.fill and not t.overlay)
        self.flower = FLORA_FIRST + find(flora, lambda t: t.decor)
        self.sand = 1 + find(grass, lambda t: t.fill and t.colours == ('sand',))
        bridges = ml.read_tsx(BRIDGES)
        self.bridge = {t.joins: BRIDGE_FIRST + i for i, t in sorted(bridges.items()) if t.joins and i < 6}
        self.dir = tempfile.mkdtemp()

    def doc(self, layers):
        n = 16
        out = []
        for i, (name, cells) in enumerate(layers):
            data = [0] * n
            for c, g in cells.items():
                data[c] = g
            out.append({'data': data, 'height': 4, 'id': i + 1, 'name': name, 'opacity': 1,
                        'type': 'tilelayer', 'visible': True, 'width': 4, 'x': 0, 'y': 0})
        out.append({'draworder': 'topdown', 'id': len(out) + 1, 'name': 'Object Layer 1',
                    'objects': [], 'opacity': 1, 'type': 'objectgroup', 'visible': True, 'x': 0, 'y': 0})
        return {'width': 4, 'height': 4, 'nextlayerid': len(out) + 1, 'layers': out, 'tilesets': [
            {'firstgid': 1, 'source': os.path.relpath(GRASS, self.dir)},
            {'firstgid': FLORA_FIRST, 'source': os.path.relpath(FLORA, self.dir)},
            {'firstgid': BRIDGE_FIRST, 'source': os.path.relpath(BRIDGES, self.dir)}]}

    def tilesets(self, doc):
        return ml.Tilesets(doc, self.dir)


def names(doc):
    return [l['name'] for l in doc['layers']]


class CheckTest(unittest.TestCase):
    def setUp(self):
        self.f = Fixture()

    def test_a_standard_map_passes(self):
        f = self.f
        doc = f.doc([('0_base', {c: f.water for c in range(16)}), ('1_ground', {5: f.grass}),
                     ('1_1_ground_decor', {5: f.flower}), ('2_hill', {10: f.high})])
        self.assertEqual(ml.check(doc, f.tilesets(doc)), [])

    def test_reports_names_order_and_wrong_levels(self):
        f = self.f
        doc = f.doc([('biome', {0: f.water}), ('2_hill', {1: f.high}), ('1_ground', {2: f.grass, 3: f.flower}),
                     ('0_base', {4: f.high})])
        issues = '\n'.join(ml.check(doc, f.tilesets(doc)))
        self.assertIn('"biome": not a standard name', issues)
        self.assertIn('"1_ground": out of order', issues)
        self.assertIn('"1_ground": 1 x a decor tile', issues)
        self.assertIn('"0_base": 1 x level-2 tiles', issues)

    def test_reserved_and_duplicate_names(self):
        f = self.f
        doc = f.doc([('0_base', {0: f.water}), ('crops', {}), ('crops', {})])
        issues = '\n'.join(ml.check(doc, f.tilesets(doc)))
        self.assertIn('2 layers are called "crops"', issues)
        self.assertIn('reserved', issues)


class BridgeTest(unittest.TestCase):
    """A 4x4 sea with a sand shore on the top and bottom rows."""

    def setUp(self):
        self.f = Fixture()

    def doc(self, bridge):
        f = self.f
        shore = {c: f.sand for c in list(range(0, 4)) + list(range(12, 16))}
        return f.doc([('0_base', {c: f.water for c in range(16)}), ('1_ground', shore), ('1_1_ground', bridge)])

    def issues(self, bridge):
        doc = self.doc(bridge)
        return '\n'.join(ml.check(doc, self.f.tilesets(doc)))

    def test_a_strip_from_shore_to_shore_passes(self):
        b = self.f.bridge
        self.assertEqual(self.issues({1: b['S'], 5: b['NS'], 9: b['NS'], 13: b['N']}), '')

    def test_reports_bad_bridges(self):
        b = self.f.bridge
        self.assertIn('joins S but (1,2) is not a bridge', self.issues({1: b['S'], 5: b['NS']}))
        self.assertIn('a span stands over open water', self.issues({1: b['NS'], 5: b['NS'], 9: b['NS'], 13: b['N']}))
        self.assertIn('an end lands on the shore', self.issues({5: b['S'], 9: b['N']}))
        self.assertIn('one tile wide', self.issues({1: b['S'], 5: b['NS'], 6: b['NS'], 9: b['NS'], 13: b['N']}))


class FixTest(unittest.TestCase):
    def setUp(self):
        self.f = Fixture()

    def test_renames_moves_and_is_stable(self):
        f = self.f
        # Water base with a stray hill tile; grass and a flower painted on one
        # terrain layer; an old-named decor layer on top.
        doc = f.doc([('biome', {**{c: f.water for c in range(16)}, 1: f.high}),
                     ('terrain', {5: f.grass, 6: f.grass, 9: f.flower}),
                     ('decor', {6: f.flower})])
        ts = f.tilesets(doc)
        changed, _ = ml.fix(doc, ts)
        self.assertTrue(changed)
        self.assertEqual(names(doc), ['0_base', '0_1_base_decor', '1_ground', '1_1_ground_decor', '2_hill', 'Object Layer 1'])
        by = {l['name']: l['data'] for l in doc['layers'] if l['type'] == 'tilelayer'}
        self.assertEqual(by['2_hill'][1], f.high)        # the hill tile moved up
        self.assertEqual(by['0_base'][1], 0)
        # Decor out of the terrain layer, onto the level of the ground under
        # it: the water base at 9, the grass at 6.
        self.assertEqual(by['0_1_base_decor'][9], f.flower)
        self.assertEqual(by['1_1_ground_decor'][6], f.flower)
        self.assertEqual(ml.check(doc, ts), [])
        self.assertEqual(ml.fix(doc, ts), (False, 0))

    def test_removes_decor_the_game_hides(self):
        f = self.f
        doc = f.doc([('biome', {c: f.water for c in range(16)}), ('decor', {5: f.flower}), ('terrain', {5: f.grass})])
        ts = f.tilesets(doc)
        _, hidden = ml.fix(doc, ts)
        self.assertEqual(hidden, 1)
        self.assertEqual(names(doc), ['0_base', '1_ground', 'Object Layer 1'])

    def test_old_hill_faces_layer_is_renamed_and_placed(self):
        f = self.f
        doc = f.doc([('biome', {0: f.water}), ('terrain', {1: f.high}), ('faces (generated)', {})])
        ml.fix(doc, f.tilesets(doc))
        self.assertEqual(names(doc), ['0_base', '2_hill', '2_hill faces (generated)', 'Object Layer 1'])

    def test_dump_writes_tiled_rows(self):
        f = self.f
        doc = f.doc([('0_base', {0: f.water})])
        text = ml.dump(doc)
        self.assertEqual(json.loads(text), doc)
        self.assertIn(f'[{f.water}, 0, 0, 0,\n', text)


if __name__ == '__main__':
    unittest.main()
