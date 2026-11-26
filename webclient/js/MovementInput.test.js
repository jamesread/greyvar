import { describe, it, expect, vi } from 'vitest'

vi.mock('phaser', () => ({ default: { Input: { Keyboard: { KeyCodes: {} } } } }))
vi.mock('./TouchControls.js', () => ({ getTouchMovementDirection: () => ({ x: 0, y: 0 }), isTouchMovementActive: () => false }))

const { holdChange } = await import('./MovementInput.js')

describe('holdChange (moves are held on the server)', () => {
  it('sends only when the direction changes', () => {
    expect(holdChange('0,0', { x: 1, y: 0 })).toEqual({ x: 1, y: 0, key: '1,0' })
    expect(holdChange('1,0', { x: 1, y: 0 })).toBeNull()
    expect(holdChange('1,0', { x: 1, y: -1 })).toEqual({ x: 1, y: -1, key: '1,-1' })
  })
  it('sends a stop on release (or when blocked)', () => {
    expect(holdChange('1,-1', { x: 0, y: 0 })).toEqual({ x: 0, y: 0, key: '0,0' })
    expect(holdChange('0,0', { x: 0, y: 0 })).toBeNull()
  })
})
