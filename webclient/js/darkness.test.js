import { describe, expect, it } from 'vitest'
import { darknessCells, lightAlpha, lightRadius, LANTERN_RADIUS, LIGHT_RADIUS } from './darkness.js'

describe('darkness', () => {
  it('is clear near the light, dim at its edge, dark beyond', () => {
    expect(lightAlpha(10, 22)).toBe(0)
    expect(lightAlpha(28, 22)).toBeGreaterThan(0)
    expect(lightAlpha(28, 22)).toBeLessThan(lightAlpha(80, 22))
  })
  it('lets a lantern light much further', () => {
    expect(lightRadius([])).toBe(LIGHT_RADIUS)
    expect(lightRadius([{ definition: 'lantern', count: 1 }])).toBe(LANTERN_RADIUS)
    const area = [{ x: 0, y: 0, w: 96, h: 96 }]
    const dark = darknessCells(area, 48, 48, LIGHT_RADIUS).length
    const lit = darknessCells(area, 48, 48, LANTERN_RADIUS).length
    expect(lit).toBeLessThan(dark)
  })
  it('only darkens inside the areas', () => {
    for (const c of darknessCells([{ x: 32, y: 16, w: 16, h: 8 }], 0, 0, 1)) {
      expect(c.x >= 32 && c.x < 48 && c.y >= 16 && c.y < 24).toBe(true)
    }
  })
})
