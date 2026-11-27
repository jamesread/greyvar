import { describe, expect, it } from 'vitest'
import { collectDiagnostics, diagnosticsItems, diagnosticsText } from './diagnostics.js'

class FakeGL2 {}
const fakeGL = (renderer, Cls = FakeGL2) => Object.assign(new Cls(), {
  VENDOR: 1,
  RENDERER: 2,
  MAX_TEXTURE_SIZE: 3,
  getExtension: (name) => name === 'WEBGL_debug_renderer_info' ? { UNMASKED_VENDOR_WEBGL: 10, UNMASKED_RENDERER_WEBGL: 11 } : null,
  getParameter: (p) => ({ 10: 'Acme', 11: renderer, 3: 16384 })[p]
})
const doc = (hw) => ({ createElement: () => ({ getContext: () => hw ? { getExtension: () => null } : null }) })
const win = { WebGL2RenderingContext: FakeGL2, navigator: {}, innerWidth: 390, innerHeight: 844, devicePixelRatio: 3, gameState: { cameraMode: 'continuous-pan' } }
const row = (rows, label) => rows.find((r) => r.label === label)

describe('diagnostics', () => {
  it('reports WebGL 2 on a real GPU as accelerated', () => {
    const rows = collectDiagnostics({ game: { renderer: { gl: fakeGL('Adreno 740') }, sound: { context: null }, loop: { actualFps: 60 } }, win, doc: doc(true) })
    expect(row(rows, 'Renderer').value).toBe('WebGL 2')
    expect(row(rows, 'GPU').value).toBe('Adreno 740')
    expect(row(rows, 'Graphics acceleration')).toMatchObject({ good: true })
    expect(row(rows, 'Audio').value).toContain('HTML5 audio')
    expect(row(rows, 'WebGPU').value).toBe('Not available')
    expect(row(rows, 'Screen').value).toBe('390x844 css px at 3x')
    expect(row(rows, 'Camera mode').value).toBe('continuous-pan')
  })

  it('spots software rendering', () => {
    const rows = collectDiagnostics({ game: { renderer: { gl: fakeGL('Google SwiftShader', class {}) } }, win, doc: doc(true) })
    expect(row(rows, 'Renderer').value).toBe('WebGL 1')
    expect(row(rows, 'Graphics acceleration')).toMatchObject({ good: false })
    expect(row(rows, 'Graphics acceleration').value).toContain('software')
    const caveat = collectDiagnostics({ game: { renderer: { gl: fakeGL('Some GPU') } }, win, doc: doc(false) })
    expect(row(caveat, 'Graphics acceleration').good).toBe(false)
  })

  it('reports Canvas 2D as not accelerated, and lists as text items', () => {
    const rows = collectDiagnostics({ game: { renderer: {} }, win, doc: doc(true) })
    expect(row(rows, 'Renderer').value).toBe('Canvas 2D')
    expect(row(rows, 'Graphics acceleration').good).toBe(false)
    const items = diagnosticsItems(rows)
    expect(items[0]).toMatchObject({ type: 'text', text: 'Renderer: Canvas 2D' })
    expect(items.some((i) => i.text?.startsWith('✗ Graphics acceleration'))).toBe(true)
    expect(diagnosticsText(rows)).toContain('Renderer: Canvas 2D\n')
  })

  it('offers the render report, the movement state and the bake switch', () => {
    const items = diagnosticsItems([])
    expect(items.map((i) => i.id)).toEqual(expect.arrayContaining(['render-report', 'movement-state', 'bake']))
    expect(items.find((i) => i.id === 'bake').label).toMatch(/^Bake neighbouring maps: (on|off)$/)
  })
})
