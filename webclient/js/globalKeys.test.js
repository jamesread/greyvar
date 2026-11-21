import { describe, expect, it } from 'vitest'
import { globalKeyAction } from './globalKeys.js'

describe('global keys', () => {
  it('M mutes and F goes fullscreen', () => {
    expect(globalKeyAction({ code: 'KeyM' })).toBe('mute')
    expect(globalKeyAction({ code: 'KeyF' })).toBe('fullscreen')
    expect(globalKeyAction({ code: 'KeyE' })).toBe(null)
  })

  it('not while typing, with modifiers, or on repeat', () => {
    expect(globalKeyAction({ code: 'KeyM', target: { tagName: 'INPUT' } })).toBe(null)
    expect(globalKeyAction({ code: 'KeyF', ctrlKey: true })).toBe(null)
    expect(globalKeyAction({ code: 'KeyM', repeat: true })).toBe(null)
  })
})
