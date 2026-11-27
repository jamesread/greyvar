import { noBake, setNoBake, showPanel, showRenderReport } from './renderDiag.js'

// Diagnostics (Settings > Diagnostics): how this device is drawing the game
// and what hardware acceleration it gets, for "it's slow on my phone"
// reports. Everything is read from the browser at the moment it opens.

// GPU names that mean the "GPU" is really the CPU (software rasterisers).
const SOFTWARE_GPU = /swiftshader|llvmpipe|softpipe|software|basic render|mesa offscreen|swrast/i

/** The WebGL context's GPU vendor and renderer (unmasked when allowed). */
export function gpuInfo (gl) {
  if (gl == null) {
    return { vendor: '', renderer: '' }
  }
  const ext = gl.getExtension?.('WEBGL_debug_renderer_info')
  const vendor = ext ? gl.getParameter(ext.UNMASKED_VENDOR_WEBGL) : gl.getParameter(gl.VENDOR)
  const renderer = ext ? gl.getParameter(ext.UNMASKED_RENDERER_WEBGL) : gl.getParameter(gl.RENDERER)
  return { vendor: String(vendor ?? ''), renderer: String(renderer ?? '') }
}

/**
 * Whether the browser will give WebGL without a "major performance
 * caveat" (i.e. on real hardware): false means it would fall back to
 * software. null if it can't tell.
 */
export function hardwareWebGL (doc) {
  try {
    const c = doc.createElement('canvas')
    const gl = c.getContext('webgl2', { failIfMajorPerformanceCaveat: true }) ??
      c.getContext('webgl', { failIfMajorPerformanceCaveat: true })
    const ok = gl != null
    gl?.getExtension?.('WEBGL_lose_context')?.loseContext()
    return ok
  } catch {
    return null
  }
}

/**
 * The rows to show: [{label, value, good}] (good: true = accelerated,
 * false = not, null = just information).
 */
export function collectDiagnostics ({ game, win = globalThis.window, doc = globalThis.document } = {}) {
  const rows = []
  const renderer = game?.renderer
  const gl = renderer?.gl ?? null
  const webgl2 = gl != null && typeof win?.WebGL2RenderingContext !== 'undefined' && gl instanceof win.WebGL2RenderingContext
  const type = renderer == null ? 'none' : (gl != null ? (webgl2 ? 'WebGL 2' : 'WebGL 1') : 'Canvas 2D')
  rows.push({ label: 'Renderer', value: type, good: null })

  const { vendor, renderer: gpu } = gpuInfo(gl)
  const software = gpu !== '' && SOFTWARE_GPU.test(gpu)
  const hw = gl != null ? hardwareWebGL(doc) : null
  if (gl != null) {
    rows.push({ label: 'GPU', value: gpu || 'hidden by the browser', good: null })
    if (vendor) {
      rows.push({ label: 'GPU vendor', value: vendor, good: null })
    }
    let accel
    if (software) {
      accel = { value: 'No: software rendering on the CPU (' + gpu + ')', good: false }
    } else if (hw === false) {
      accel = { value: 'No: the browser reports a major performance caveat (likely software)', good: false }
    } else {
      accel = { value: 'Yes: drawn on the GPU', good: true }
    }
    rows.push({ label: 'Graphics acceleration', ...accel })
    rows.push({ label: 'Max texture size', value: `${gl.getParameter(gl.MAX_TEXTURE_SIZE)} px`, good: null })
  } else {
    rows.push({ label: 'Graphics acceleration', value: 'No: Canvas 2D (no WebGL)', good: false })
  }

  rows.push({
    label: 'WebGPU',
    value: win?.navigator?.gpu != null ? 'Available (not used: the game draws with WebGL)' : 'Not available',
    good: null
  })
  const sound = game?.sound
  const webAudio = sound?.context != null
  rows.push({
    label: 'Audio',
    value: sound == null ? 'none' : (webAudio ? 'Web Audio' : 'HTML5 audio (Web Audio is off in the game config)'),
    good: null
  })
  const fps = game?.loop?.actualFps
  if (fps != null) {
    rows.push({ label: 'Frame rate', value: `${Math.round(fps)} fps`, good: fps >= 50 ? true : (fps < 30 ? false : null) })
  }
  rows.push({
    label: 'Screen',
    value: `${win?.innerWidth ?? '?'}x${win?.innerHeight ?? '?'} css px at ${win?.devicePixelRatio ?? 1}x`,
    good: null
  })
  rows.push({ label: 'Camera mode', value: win?.gameState?.cameraMode ?? 'map-pan', good: null })
  return rows
}

/** The rows as plain text (for copying into a bug report). */
export function diagnosticsText (rows) {
  return rows.map((r) => `${r.label}: ${r.value}`).join('\n')
}

/** Menu items for the Diagnostics page. */
export function diagnosticsItems (rows) {
  const mark = (good) => (good === true ? '✓ ' : good === false ? '✗ ' : '')
  return [
    ...rows.map((r, i) => ({ id: `diag-${i}`, type: 'text', text: `${mark(r.good)}${r.label}: ${r.value}` })),
    {
      id: 'copy',
      label: 'Copy to clipboard',
      action: ({ menuSystem: ms }) => {
        window.navigator?.clipboard?.writeText(diagnosticsText(rows)).then(
          () => window.hudScene?.setHudMessage?.('Diagnostics copied'),
          () => {})
        ms.render()
      }
    },
    {
      id: 'refresh',
      label: 'Refresh',
      action: ({ menuSystem: ms }) => openDiagnostics(ms, true)
    },
    {
      // What the renderer and the map views report, over the game
      // (renderDiag.js): the menu closes so the map shows behind it.
      id: 'render-report',
      label: 'Show render report',
      action: ({ menuSystem: ms }) => {
        ms.close()
        showRenderReport()
      }
    },
    {
      id: 'movement-state',
      label: 'Show movement state',
      action: ({ menuSystem: ms }) => {
        ms.close()
        // (movementDebug.js, loaded by the game, publishes it)
        showPanel(JSON.stringify(window.dumpMovementDebug?.() ?? 'not available', null, 2))
      }
    },
    {
      // Draw the maps around without baking them (a GPU that bakes wrong).
      id: 'bake',
      label: `Bake neighbouring maps: ${noBake() ? 'off' : 'on'}`,
      action: ({ menuSystem: ms }) => {
        setNoBake(!noBake())
        const scene = window.gameState?.gridScene
        if (scene?.clearMapViews != null) {
          scene.clearMapViews()
          scene.renderGrid()
        }
        openDiagnostics(ms, true)
      }
    }
  ]
}

/** Open (or redraw) the Diagnostics page with fresh readings. */
export function openDiagnostics (ms, redraw = false) {
  ms.registerMenu({
    id: 'diagnostics',
    title: 'Diagnostics',
    subtitle: 'How this device draws the game',
    items: diagnosticsItems(collectDiagnostics({ game: window.phaser }))
  })
  if (redraw) {
    ms.render()
  } else {
    ms.navigateTo('diagnostics')
  }
}
