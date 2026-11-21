import { afterEach, describe, expect, it } from 'vitest'
import { fromWorld, setCameraMode, toWorld } from './cameraMode.js'

describe('camera mode coordinates', () => {
  afterEach(() => { delete globalThis.window })

  it('continuous-pan: world positions in, map positions out', () => {
    globalThis.window = { gameState: {} }
    setCameraMode('continuous-pan')
    const grid = { originX: 256, originY: 256 }
    expect(toWorld({ x: 96, y: 144 }, grid)).toMatchObject({ x: 352, y: 400 })
    // e.g. the faced cell for planting, and click-to-walk targets
    expect(fromWorld(352, 400, grid)).toEqual({ x: 96, y: 144 })
  })

  it('map-pan: unchanged', () => {
    globalThis.window = { gameState: {} }
    setCameraMode('map-pan')
    const grid = { originX: 256, originY: 256 }
    expect(toWorld({ x: 96, y: 144 }, grid)).toEqual({ x: 96, y: 144 })
    expect(fromWorld(96, 144, grid)).toEqual({ x: 96, y: 144 })
  })
})
