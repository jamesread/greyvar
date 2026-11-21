import { describe, expect, it } from 'vitest'
import { joinCardLayout } from './joinMenu.js'
import { setHudShown } from './hudVisibility.js'

// The pause menu's panel for the join submenu: 360 wide, about 180 tall.
const panel = (width, height) => ({ panelX: (width - 360) / 2, panelY: 40, panelW: 360, panelH: 180, width, height })

describe('joinCardLayout', () => {
  it('puts a full-size code centred below the menu on a tall screen', () => {
    const at = joinCardLayout(panel(1000, 800))
    expect(at.qr).toBe(280)
    expect(at.y).toBe(40 + 180 + 16)
    expect(at.x + (at.qr + 24) / 2).toBeCloseTo(500, 0)
  })
  it('goes beside the menu when the screen is wide but short', () => {
    const at = joinCardLayout(panel(1200, 420))
    expect(at.y).toBe(40)
    expect(at.x >= 420 + 360 || at.x + at.qr + 24 <= 420).toBe(true)
    expect(at.qr).toBeGreaterThan(96)
  })
  it('shrinks to fit a phone', () => {
    const at = joinCardLayout({ panelX: 24, panelY: 24, panelW: 327, panelH: 180, width: 375, height: 667 })
    expect(at.qr).toBeLessThanOrEqual(375 - 16 - 24)
    expect(at.y + at.qr + 24 + 22).toBeLessThanOrEqual(667)
  })
  it('gives up when there is no room at all', () => {
    expect(joinCardLayout({ panelX: 0, panelY: 0, panelW: 300, panelH: 290, width: 300, height: 300 })).toBeNull()
  })
})

describe('setHudShown', () => {
  it('hides the HUD and its input, then brings them back', () => {
    const hud = { visible: true, sys: { setVisible (v) { hud.visible = v } }, input: { enabled: true } }
    const game = { scene: { getScene: (k) => (k === 'hud' ? hud : null) } }
    setHudShown(game, false)
    expect(hud.visible).toBe(false)
    expect(hud.input.enabled).toBe(false)
    setHudShown(game, true)
    expect(hud.visible).toBe(true)
    expect(hud.input.enabled).toBe(true)
  })
  it('does nothing before the HUD exists', () => {
    expect(() => setHudShown({ scene: { getScene: () => null } }, false)).not.toThrow()
  })
})
