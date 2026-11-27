import { describe, it, expect } from 'vitest'
import { resolveNeighbours } from './gridFromMessage.js'

// A map as continuous-pan sends it: current, with the maps around it
// either in full (first time) or as ids (sent before).
const map = (id) => ({ gridId: id, worldId: 'w', layers: [] })
const current = (id, around, cache) => resolveNeighbours({
  ...map(id),
  neighbours: around.map((n) => (cache.has(`w/${n}`)
    ? { gridId: n, cached: true, grid: null, offsetX: 0, offsetY: 0 }
    : { gridId: n, cached: false, grid: map(n), offsetX: 0, offsetY: 0 }))
}, cache)

describe('resolveNeighbours', () => {
  it('keeps neighbours only on the current map, so no chain builds up', () => {
    const cache = new Map()
    // Walk back and forth across seams, as in a trace whose crossings got
    // slower every time (every map visited stayed linked to the ones
    // around it then).
    const walk = ['1.1', '1.2', '1.1', '1.2', '1.3', '1.2', '1.1', '1.2']
    let g
    for (const id of walk) {
      const n = Number(id.split('.')[1])
      g = current(id, [`1.${n - 1}`, `1.${n + 1}`, `0.${n}`, `2.${n}`], cache)
    }
    expect(g.neighbours.map((n) => n.grid.gridId)).toEqual(['1.1', '1.3', '0.2', '2.2'])
    // The maps around are the ones cached, and carry no neighbours of their own.
    for (const n of g.neighbours) {
      expect(n.grid).toBe(cache.get(`w/${n.gridId}`))
      expect(n.grid.neighbours ?? []).toEqual([])
    }
    // So everything reachable from the current map is one level deep.
    const seen = new Set()
    const visit = (x, depth) => {
      seen.add(x.gridId)
      expect(depth).toBeLessThanOrEqual(1)
      for (const n of x.neighbours ?? []) {
        visit(n.grid, depth + 1)
      }
    }
    visit(g, 0)
    expect(seen.size).toBe(5)
  })
})
