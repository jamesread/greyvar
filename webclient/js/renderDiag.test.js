import { describe, it, expect } from 'vitest'
import { noBake, setNoBake } from './renderDiag.js'

const mem = () => {
  const m = new Map()
  return { getItem: (k) => m.get(k) ?? null, setItem: (k, v) => m.set(k, v) }
}

describe('noBake', () => {
  it('is off by default and remembered when set', () => {
    const s = mem()
    expect(noBake(s)).toBe(false)
    setNoBake(true, s)
    expect(noBake(s)).toBe(true)
    setNoBake(false, s)
    expect(noBake(s)).toBe(false)
  })

  it('is off when storage is blocked', () => {
    expect(noBake({ getItem: () => { throw new Error('blocked') } })).toBe(false)
  })
})
