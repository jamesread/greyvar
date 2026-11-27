import { describe, it, expect } from 'vitest'
import { bakeRuns } from './bakeRuns.js'

const anim = (id) => ({ id, anim: true })
const still = (id) => ({ id })
const isAnim = (t) => t.anim === true
const shape = (runs) => runs.map((r) => `${r.animated ? 'A' : 'S'}:${r.tiles.map((t) => t.id).join(',')}`)

describe('bakeRuns', () => {
  it('keeps the base layer water under the sand laid on it', () => {
    // 0_base: water (animated) and a coast; 1_ground: sand; 2_hill: a hill.
    const runs = bakeRuns([[anim('w1'), still('coast'), anim('w2')], [still('sand')], [still('hill')]], isAnim)
    expect(shape(runs)).toEqual(['S:coast', 'A:w1,w2', 'S:sand,hill'])
  })

  it('makes one still run when nothing moves', () => {
    expect(shape(bakeRuns([[still('a')], [still('b')], []], isAnim))).toEqual(['S:a,b'])
  })

  it('merges animated layers that follow each other', () => {
    expect(shape(bakeRuns([[anim('w')], [anim('tide')], [still('s')], [anim('fire')]], isAnim)))
      .toEqual(['A:w,tide', 'S:s', 'A:fire'])
  })

  it('takes missing and empty layers', () => {
    expect(bakeRuns([null, []], isAnim)).toEqual([])
  })
})
