import { describe, it, expect } from 'vitest'
import { baseFillTile, fillRect } from './biomeFill.js'

const water = { atlasKey: 'grass_terrains', frameIndex: 153 }
const sand = { atlasKey: 'grass_terrains', frameIndex: 64 }

describe('baseFillTile', () => {
  it('is the tile the base layer is mostly made of', () => {
    const grid = {
      layers: [
        { name: '0_base', kind: 'terrain', tiles: [water, water, water, sand] },
        { name: '1_ground', kind: 'terrain', tiles: [sand, sand, sand, sand, sand] }
      ]
    }
    expect(baseFillTile(grid)).toEqual({ atlasKey: 'grass_terrains', frameIndex: 153, textureName: null })
  })

  it('skips empty layers and object layers, and turned tiles', () => {
    const grid = {
      layers: [
        { name: 'objects', kind: 'object', tiles: [sand] },
        { name: 'empty', kind: 'terrain', tiles: [] },
        { name: '0_base', kind: 'terrain', tiles: [{ ...sand, textureRotation: 90 }, { ...sand, textureRotation: 90 }, water] }
      ]
    }
    expect(baseFillTile(grid).frameIndex).toBe(153)
  })

  it('takes a plain image tile too, and is null with nothing to go on', () => {
    expect(baseFillTile({ layers: [{ kind: 'terrain', tiles: [{ textureName: 'water.png' }] }] }))
      .toEqual({ atlasKey: null, frameIndex: null, textureName: 'water.png' })
    expect(baseFillTile({ layers: [] })).toBeNull()
    expect(baseFillTile(null)).toBeNull()
  })
})

describe('fillRect', () => {
  it('covers the view on the 16px grid, a tile over each side', () => {
    expect(fillRect({ x: -37, y: 5, width: 320, height: 200 })).toEqual({ x: -64, y: -16, width: 368, height: 240 })
  })
})

describe('baseFillTile with neighbours (continuous-pan)', () => {
  it('counts the maps around too: a grass map in the sea fills with sea', () => {
    const grass = { atlasKey: 'grass_terrains', frameIndex: 1 }
    const map = (t, n) => ({ layers: [{ name: '0_base', kind: 'terrain', tiles: Array(n).fill(t) }] })
    const grid = { ...map(grass, 256), neighbours: [{ grid: map(water, 200) }, { grid: map(water, 256) }, { grid: null }] }
    expect(baseFillTile(grid).frameIndex).toBe(153)
  })
})
