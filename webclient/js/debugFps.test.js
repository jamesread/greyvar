import { describe, it, expect } from 'vitest'
import { formatDebugFps, windowStats, formatDebugStats } from './debugFps.js'

describe('formatDebugFps', () => {
  it('shows whole frames per second and the frame time', () => {
    expect(formatDebugFps(59.7)).toBe('60 fps  (16.8 ms)')
    expect(formatDebugFps(30)).toBe('30 fps  (33.3 ms)')
  })
  it('copes with no reading yet', () => {
    expect(formatDebugFps(undefined)).toBe('fps: --')
    expect(formatDebugFps(0)).toBe('fps: --')
  })
})

describe('windowStats', () => {
  it('finds the worst frame and the network figures over the last second', () => {
    const frames = [{ at: 0, ms: 90 }, { at: 1100, ms: 16 }, { at: 1500, ms: 41 }]
    const msgs = [
      { at: 0, bytes: 99999, parseMs: 9 }, // too old
      { at: 1100, bytes: 300, parseMs: 0.2 },
      { at: 1167, bytes: 52000, parseMs: 3.4 },
      { at: 1300, bytes: 300, parseMs: 0.1 }
    ]
    const st = windowStats(frames, msgs, 1600)
    expect(st).toEqual({ maxFrameMs: 41, msgsPerSec: 3, maxGapMs: 300, maxBytes: 52000, maxParseMs: 3.4 })
    expect(formatDebugStats(st)).toBe('worst frame 41 ms  |  net 3/s, gap 300 ms, max 50.8 KB, parse 3.4 ms')
  })
  it('copes with nothing yet', () => {
    expect(formatDebugStats(windowStats([], [], 10))).toBe('worst frame 0 ms  |  net 0/s, gap 0 ms, max 0 B, parse 0.0 ms')
  })
})
