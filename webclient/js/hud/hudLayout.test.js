import { describe, expect, it } from 'vitest'
import { hotbarGeometry, aboveHotbar, HUD_MARGIN, ABOVE_HOTBAR_GAP } from './hudLayout.js'

describe('hudLayout', () => {
  it('puts the hotbar along the bottom edge, full size on a wide screen', () => {
    const g = hotbarGeometry(1000, 700)
    expect(g.scale).toBe(1)
    expect(g.y + g.slot / 2).toBe(700 - HUD_MARGIN)
    expect(g.left + g.total / 2).toBeCloseTo(500)
  })
  it('shrinks the hotbar to fit a phone', () => {
    const g = hotbarGeometry(360, 740)
    expect(g.scale).toBeLessThan(1)
    expect(g.left).toBeGreaterThanOrEqual(HUD_MARGIN - 0.001)
    expect(g.left + g.total).toBeLessThanOrEqual(360 - HUD_MARGIN + 0.001)
  })
  it('starts the touch controls just above the hotbar', () => {
    for (const [w, h] of [[360, 740], [740, 360], [1000, 700]]) {
      const g = hotbarGeometry(w, h)
      expect(h - aboveHotbar(w, h)).toBe(g.top - ABOVE_HOTBAR_GAP)
    }
  })
  it('follows the screen size (e.g. after entering fullscreen)', () => {
    expect(hotbarGeometry(412, 915).y).toBeGreaterThan(hotbarGeometry(412, 800).y)
  })
})
