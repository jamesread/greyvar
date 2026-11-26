import { describe, it, expect } from 'vitest'
import { followStep, SNAP_PX } from './follower.js'

const frame = 1000 / 60

describe('followStep', () => {
  it('walks one 6px step in one server frame (four 60fps frames)', () => {
    let p = { x: 0, y: 0 }
    for (let i = 0; i < 3; i++) {
      p = followStep(p, { x: 6, y: 0 }, frame)
      expect(p.done).toBe(false)
    }
    expect(p.x).toBeCloseTo(4.5)
    p = followStep(p, { x: 6, y: 0 }, frame)
    expect(p).toEqual({ x: 6, y: 0, done: true })
  })
  it('catches up faster when more than a step behind', () => {
    const behind = followStep({ x: 0, y: 0 }, { x: 12, y: 0 }, frame)
    const normal = followStep({ x: 0, y: 0 }, { x: 6, y: 0 }, frame)
    expect(behind.x).toBeCloseTo(normal.x * 2)
  })
  it('snaps when the target is far (a teleport) or already reached', () => {
    expect(followStep({ x: 0, y: 0 }, { x: SNAP_PX + 1, y: 0 }, frame)).toEqual({ x: SNAP_PX + 1, y: 0, done: true })
    expect(followStep({ x: 3, y: 3 }, { x: 3, y: 3 }, frame).done).toBe(true)
  })
})
