import { describe, it, expect } from 'vitest'

import { propSortY, depthKey, propCovers, SIT_DEPTH_BIAS } from './props.js'
import { propsFromMessage } from './gridFromMessage.js'

describe('props', () => {
  it('reads props from the grid message (JSON omits zeros)', () => {
    expect(propsFromMessage({ props: [{ x: 24, y: 8, w: 32, h: 40, atlasKey: 'props', kind: 'stand', name: 'wardrobe' }, { y: 4, w: 8, h: 8 }] }))
      .toEqual([
        { x: 24, y: 8, w: 32, h: 40, atlasKey: 'props', frameIndex: 0, kind: 'stand', name: 'wardrobe', cw: 32, ch: 40, draw: { band: 0, seq: 0, index: false } },
        { x: 0, y: 4, w: 8, h: 8, atlasKey: '', frameIndex: 0, kind: 'stand', name: '', cw: 8, ch: 8, draw: { band: 0, seq: 0, index: false } }
      ])
  })

  it('sorts characters and stand props by where they stand', () => {
    const wardrobe = { sortY: propSortY({ y: 8, h: 40 }) } // base at 48
    const behind = { x: 32, y: 16 } // feet at 32: drawn first
    const front = { x: 32, y: 48 } // feet at 64: drawn last
    expect(depthKey(behind)).toBeLessThan(depthKey(wardrobe))
    expect(depthKey(front)).toBeGreaterThan(depthKey(wardrobe))
  })

  it('counts a tall prop in front of the player as covering them', () => {
    const wardrobe = { x: 24, y: 8, prop: { kind: 'stand', w: 32, h: 40 }, sortY: 48 }
    const rug = { x: 24, y: 8, prop: { kind: 'floor', w: 32, h: 40 }, sortY: 48 }
    const behind = { x: 32, y: 16, displayWidth: 33, displayHeight: 33, offset: { x: -8, y: -16 } }
    const front = { x: 32, y: 48, displayWidth: 33, displayHeight: 33, offset: { x: -8, y: -16 } }
    expect(propCovers([wardrobe], behind)).toBe(true)
    expect(propCovers([wardrobe], front)).toBe(false)
    expect(propCovers([rug], behind)).toBe(false)
    // a small stool in the corner of its 48 px tile does not cover someone
    // standing in the tile's empty part
    const stool = { x: 0, y: 0, prop: { kind: 'stand', w: 48, h: 48, cw: 16, ch: 16 }, sortY: 48 }
    const beside = { x: 32, y: 16, displayWidth: 33, displayHeight: 33, offset: { x: -8, y: -16 } }
    expect(propCovers([stool], beside)).toBe(false)
  })

  it('draws a seated character in front of its seat', () => {
    // a bench whose base is at y 100; the sitter's feet 2 px above it
    const bench = { sortY: propSortY({ y: 68, h: 32 }) }
    const sitter = { y: 100 - 2 - 16, state: 'sit' }
    const stander = { y: 100 - 2 - 16, state: 'idle' }
    expect(depthKey(stander)).toBeLessThan(depthKey(bench))
    expect(depthKey(sitter)).toBeGreaterThan(depthKey(bench))
    expect(SIT_DEPTH_BIAS).toBeGreaterThan(2)
  })

  it('draws like Tiled: layers in order, then the layer\'s draworder', () => {
    // a lamp on a layer above the character layer covers a character in
    // front of it; one on a layer below never does
    const above = { sortY: 50, draw: { band: 1 } }
    const below = { sortY: 500, draw: { band: -1 } }
    const char = { y: 100 }
    expect(depthKey(above)).toBeGreaterThan(depthKey(char))
    expect(depthKey(below)).toBeLessThan(depthKey(char))
    // index draworder: list position, not y
    const first = { sortY: 900, draw: { band: 1, index: true, seq: 0 } }
    const second = { sortY: 10, draw: { band: 1, index: true, seq: 1 } }
    expect(depthKey(first)).toBeLessThan(depthKey(second))
    // things you walk onto stay under everything else in their band
    const dais = { sortY: 400, draw: { band: 0, floor: true } }
    expect(depthKey(dais)).toBeLessThan(depthKey(char))
    expect(depthKey(dais)).toBeGreaterThan(depthKey(below))
  })
})
