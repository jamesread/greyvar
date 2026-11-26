import { describe, it, expect } from 'vitest'
import { buildGridFromMessage } from './gridFromMessage.js'

const grass = { tex: 'grass.png', atlasKey: 'terrain', frameIndex: 3, collision: [] }
const rock = { tex: 'rock.png', atlasKey: 'terrain', frameIndex: 9, collision: [{ x: 0, y: 0, w: 16, h: 16 }] }

// A 2x3 map: grass everywhere but one rock, and a crop listed on its own.
const listed = {
  gridId: '0.0.tmj',
  rowCount: 2,
  colCount: 3,
  layers: [
    { name: 'base', kind: 'terrain', tiles: [0, 1, 2, 3, 4, 5].map((i) => ({ ...(i === 4 ? rock : grass), row: Math.floor(i / 3), col: i % 3 })) },
    { name: 'crops', kind: 'crops', tiles: [{ tex: 'hay.png', row: 1, col: 2 }] }
  ]
}
const paletted = {
  gridId: '0.0.tmj',
  rowCount: 2,
  colCount: 3,
  palette: [grass, rock],
  layers: [
    { name: 'base', kind: 'terrain', cells: [1, 1, 1, 1, 2, 1] },
    { name: 'crops', kind: 'crops', tiles: [{ tex: 'hay.png', row: 1, col: 2 }] }
  ]
}

const cellsOf = (grid) => grid.layers.map((l) => ({
  name: l.name,
  tiles: l.tiles.map((t) => `${t.row},${t.col}:${t.textureName}/${t.frameIndex}/${t.collision.length}`).sort()
}))

describe('buildGridFromMessage with a tile palette', () => {
  it('builds the same layers from cells as from listed tiles', () => {
    expect(cellsOf(buildGridFromMessage(paletted))).toEqual(cellsOf(buildGridFromMessage(listed)))
  })
  it('gives each cell its own tile (changing one leaves the rest)', () => {
    const g = buildGridFromMessage(paletted)
    const [a, b] = g.layers[0].tiles
    expect(a).not.toBe(b)
    expect(a.collision).not.toBe(b.collision)
    expect(g.collisionTileAt(1, 1).collision).toEqual(rock.collision)
  })
  it('skips empty cells', () => {
    const g = buildGridFromMessage({ ...paletted, layers: [{ name: 'decor', cells: [0, 0, 1, 0, 0, 0] }] })
    expect(g.layers[0].tiles.map((t) => [t.row, t.col])).toEqual([[0, 2]])
  })
})
