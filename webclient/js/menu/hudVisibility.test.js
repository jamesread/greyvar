import { describe, expect, it } from 'vitest'
import { setHudShown } from './hudVisibility.js'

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
