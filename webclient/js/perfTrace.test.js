import { describe, it, expect, beforeEach } from 'vitest'
import {
  blameGap, blameFrame, noteMessage, noteRenderFrame, perfEvent, recentHitches, resetPerfTrace,
  summarize, snapshot, describeHitch
} from './perfTrace.js'

const st = (frame, sentAtMs, more = {}) => ({ frame, sentAtMs, ...more })

describe('blameGap', () => {
  it('blames the server when it sent late too, saying why', () => {
    const b = blameGap({ at: 0, st: st(10, 1000) }, { at: 300, st: st(11, 1290, { lockWaitUs: 220000, lockHolder: 'player join', lockHeldUs: 230000 }) }, [])
    expect(b.cause).toBe('server')
    expect(b.why).toContain('waited 220 ms for the lock (held by player join, 230 ms)')
  })

  it('counts frames the server skipped', () => {
    const b = blameGap({ at: 0, st: st(10, 1000) }, { at: 280, st: st(13, 1270, { buildUs: 150000 }) }, [])
    expect(b.why).toContain('2 frames skipped')
    expect(b.why).toContain('the frame took 150 ms')
  })

  it('blames the network when sent on time but arrived late', () => {
    const b = blameGap({ at: 0, st: st(10, 1000) }, { at: 250, st: st(11, 1067, { queued: 3 }) }, [])
    expect(b.cause).toBe('network')
    expect(b.why).toContain('3 more queued')
  })

  it('blames the page when it was busy while updates waited', () => {
    const b = blameGap({ at: 0, st: st(10, 1000) }, { at: 250, st: st(11, 1067) }, [{ at: 240, ms: 200 }])
    expect(b.cause).toBe('client')
    expect(b.why).toContain('200 ms frame')
  })
})

describe('blameFrame', () => {
  it('names a slow update handled in the frame', () => {
    const b = blameFrame(1000, 120, [{ at: 950, bytes: 280 * 1024, parseMs: 30, handleMs: 70 }], [])
    expect(b.why).toBe('handling a 280 KB update took 100 ms')
  })

  it('names the events in it otherwise', () => {
    const b = blameFrame(1000, 80, [], [{ at: 960, name: 'bake', detail: '1.3.tmj' }, { at: 990, name: 'cross', detail: '1.2.tmj' }])
    expect(b.why).toBe('during bake 1.3.tmj, cross 1.2.tmj')
  })
})

describe('recording', () => {
  beforeEach(() => resetPerfTrace())

  it('records hitches from frames and messages, with the slow frame\'s phases', () => {
    noteRenderFrame(0)
    noteRenderFrame(16)
    perfEvent('bake', { detail: '0.3.tmj', now: 70 })
    noteRenderFrame(90) // a 74 ms frame
    noteMessage({ bytes: 100, stats: st(1, 1000) }, 100)
    noteMessage({ bytes: 100, stats: st(2, 1300, { buildUs: 290000 }) }, 400) // 300 ms gap, server
    noteMessage({ bytes: 100, stats: st(3, 1367, { prevPhases: [{ name: 'update:grid', us: 280000 }] }) }, 467)
    const hs = recentHitches()
    expect(hs.map((h) => [h.kind, h.cause])).toEqual([['frame', 'client'], ['gap', 'server']])
    expect(hs[0].why).toBe('during bake 0.3.tmj')
    expect(hs[1].phases).toEqual([{ name: 'update:grid', us: 280000 }])
    expect(describeHitch(hs[1])).toContain('slow phases: update:grid 280 ms')
  })

  it('summarizes a stretch', () => {
    noteRenderFrame(0)
    for (let i = 1; i <= 10; i++) {
      noteRenderFrame(i * 16)
    }
    noteMessage({ bytes: 2048, stats: st(1, 1000, { prevTookUs: 5000 }) }, 20)
    noteMessage({ bytes: 512, stats: st(2, 1067, { prevTookUs: 9000, lateUs: 3000 }) }, 87)
    const sum = summarize(snapshot(0))
    expect(sum.frames).toBe(10)
    expect(Math.round(sum.fps)).toBe(63)
    expect(sum.updates).toBe(2)
    expect(sum.gapMs.max).toBe(67)
    expect(sum.maxBytes).toBe(2048)
    expect(sum.server.maxFrameMs).toBe(9)
    expect(sum.hitches).toBe(0)
  })
})
