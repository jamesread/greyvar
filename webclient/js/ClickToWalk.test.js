import { describe, expect, it } from 'vitest'
import { isTap } from './ClickToWalk.js'

describe('isTap', () => {
  it('accepts a quick press that barely moves', () => {
    expect(isTap({ x: 10, y: 10, time: 0 }, { x: 14, y: 13, time: 120 })).toBe(true)
  })
  it('rejects a drag or a long hold', () => {
    expect(isTap({ x: 10, y: 10, time: 0 }, { x: 40, y: 10, time: 120 })).toBe(false)
    expect(isTap({ x: 10, y: 10, time: 0 }, { x: 10, y: 10, time: 2000 })).toBe(false)
    expect(isTap(null, { x: 0, y: 0, time: 0 })).toBe(false)
  })
})
