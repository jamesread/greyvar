import { describe, it, expect } from 'vitest'
import { existsSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { join } from 'node:path'
import { SOUND_EFFECTS, effectsForState, effectForWorldChange } from './SoundEffects.js'

const resDir = fileURLToPath(new URL('../../res/', import.meta.url))

describe('sound effects', () => {
  it('every effect has its file under res/', () => {
    for (const [key, path] of Object.entries(SOUND_EFFECTS)) {
      expect(existsSync(join(resDir, path)), `${key}: ${path}`).toBe(true)
    }
  })

  it('plays the right effects for rock and tool states', () => {
    const keys = (s) => effectsForState(s).map((e) => e.key)
    expect(keys('swingLeft')).toEqual(['swing'])
    // every hit that lands strikes; the last also cracks apart and is picked up
    expect(keys('crack1')).toEqual(['rock_strike'])
    expect(keys('crack2')).toEqual(['rock_strike'])
    expect(keys('broken')).toEqual(['rock_strike', 'rock_crack', 'rock_pickup'])
    expect(keys('picked')).toEqual(['rock_pickup'])
    expect(keys('idle')).toEqual([])
    expect(keys('walkUp')).toEqual([])
    // the pickup follows the crack, not on top of it
    const broken = effectsForState('broken')
    expect(broken[1].delayMs).toBeGreaterThan(broken[0].delayMs)
    expect(broken[2].delayMs).toBeGreaterThan(broken[1].delayMs)
  })

  it('chops and digs as the swing lands', () => {
    expect(effectsForState('chopUp', 240)).toEqual([{ key: 'swing', delayMs: 0 }, { key: 'wood_chop', delayMs: 240 }])
    expect(effectsForState('digLeft', 400)).toEqual([{ key: 'spade_dig', delayMs: 400 }])
    expect(effectsForState('digger')).toEqual([])
    expect(effectsForState('chopDown')[1].delayMs).toBeGreaterThan(0)
  })

  it('plays the portal sounds going into and out of a rift', () => {
    expect(effectForWorldChange('isleOfStarting_dev_tiled', 'rift_3')).toBe('portal_enter')
    expect(effectForWorldChange('rift_3', 'isleOfStarting_dev_tiled')).toBe('portal_exit')
    expect(effectForWorldChange('isleOfStarting_dev_tiled', 'isleOfStarting_dev_tiled')).toBe(null)
    expect(effectForWorldChange(null, 'rift_3')).toBe(null)
    expect(effectForWorldChange('a', 'b')).toBe(null)
  })

  it('plays the totem sounds for the totem only', () => {
    expect(effectsForState('offered', 0, 'riftTotem')).toEqual([{ key: 'totem_place', delayMs: 0 }])
    expect(effectsForState('empty', 0, 'riftTotem')).toEqual([{ key: 'totem_remove', delayMs: 0 }])
    expect(effectsForState('empty', 0, 'supplyCart')).toEqual([])
    expect(effectsForState('empty')).toEqual([])
  })
})
