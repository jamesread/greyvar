import { describe, expect, it } from 'vitest'
import { playerId } from './playerId.js'

function memoryStorage () {
  const m = new Map()
  return { getItem: (k) => m.get(k) ?? null, setItem: (k, v) => m.set(k, v) }
}

describe('playerId', () => {
  it('is made once and then kept', () => {
    const st = memoryStorage()
    const id = playerId(st)
    expect(id).toMatch(/^[A-Za-z0-9-]{8,64}$/)
    expect(playerId(st)).toBe(id)
  })
  it('replaces a malformed id', () => {
    const st = memoryStorage()
    st.setItem('greyvar.playerId', 'bad id!')
    expect(playerId(st)).not.toBe('bad id!')
  })
  it('still works without storage', () => {
    expect(playerId({ getItem: () => { throw new Error('denied') } })).toMatch(/^[A-Za-z0-9-]{8,64}$/)
  })
})
