// Render diagnostics (Settings > Diagnostics, or `debug render` in the
// console): a panel listing what the renderer and the map views report, to
// screenshot when a device draws the map wrong. The panel also shows the
// movement state (Diagnostics > Show movement state). "Bake neighbouring
// maps" off draws the maps around tile by tile instead of baking them into
// textures (GridScene), to tell whether baking is what fails on a GPU;
// remembered per browser.

let contextLost = 0
let contextRestored = 0

const NO_BAKE_KEY = 'greyvar.noBake'

/** Whether neighbouring maps are drawn without baking (remembered). */
export function noBake (storage = globalThis.localStorage) {
  try {
    return storage?.getItem(NO_BAKE_KEY) === '1'
  } catch {
    return false
  }
}

export function setNoBake (on, storage = globalThis.localStorage) {
  try {
    storage?.setItem(NO_BAKE_KEY, on ? '1' : '0')
  } catch {
    // Blocked storage: it lasts until the page reloads.
  }
}

/** Count WebGL context losses on the game canvas (a mobile GPU giving up). */
export function watchContext (canvas) {
  canvas?.addEventListener?.('webglcontextlost', () => { contextLost++ })
  canvas?.addEventListener?.('webglcontextrestored', () => { contextRestored++ })
}

function glInfo (renderer) {
  const gl = renderer?.gl
  if (gl == null) {
    return { renderer: renderer?.type === 1 ? 'canvas' : 'none' }
  }
  const dbg = gl.getExtension('WEBGL_debug_renderer_info')
  const hp = gl.getShaderPrecisionFormat?.(gl.FRAGMENT_SHADER, gl.HIGH_FLOAT)
  return {
    webgl: (globalThis.WebGL2RenderingContext && gl instanceof globalThis.WebGL2RenderingContext) ? 2 : 1,
    gpu: dbg ? gl.getParameter(dbg.UNMASKED_RENDERER_WEBGL) : gl.getParameter(gl.RENDERER),
    vendor: dbg ? gl.getParameter(dbg.UNMASKED_VENDOR_WEBGL) : gl.getParameter(gl.VENDOR),
    maxTexture: gl.getParameter(gl.MAX_TEXTURE_SIZE),
    textureUnits: gl.getParameter(gl.MAX_TEXTURE_IMAGE_UNITS),
    maxRenderbuffer: gl.getParameter(gl.MAX_RENDERBUFFER_SIZE),
    highpFragment: hp != null ? hp.precision > 0 : null,
    glError: gl.getError(),
    contextLost,
    contextRestored
  }
}

/** What the scene and its map views report, as lines. */
export function renderReport (scene = globalThis.window?.gameState?.gridScene) {
  const game = globalThis.window?.phaser
  const lines = []
  const gi = glInfo(game?.renderer)
  lines.push(`gl: ${JSON.stringify(gi)}`)
  lines.push(`canvas ${game?.canvas?.width}x${game?.canvas?.height}, dpr ${globalThis.devicePixelRatio}, ua ${globalThis.navigator?.userAgent ?? ''}`)
  lines.push(`bake neighbouring maps: ${noBake() ? 'off' : 'on'}`)
  if (scene == null) {
    lines.push('no map scene yet')
    return lines
  }
  const cam = scene.cameras?.main
  lines.push(`map ${scene.grid?.gridId} zoom ${cam?.zoom} view ${Math.round(cam?.worldView?.x)},${Math.round(cam?.worldView?.y)} ${Math.round(cam?.worldView?.width)}x${Math.round(cam?.worldView?.height)}`)
  for (const ts of scene.grid?.tilesets ?? []) {
    const tex = scene.textures?.get?.(ts.key)
    const src = tex?.source?.[0]
    lines.push(`tileset ${ts.key}: ${scene.textures?.exists?.(ts.key) ? `${src?.width}x${src?.height}, ${tex?.frameTotal} frames, gl ${src?.glTexture != null ? 'yes' : 'NO'}` : 'NOT LOADED'}`)
  }
  lines.push(`layerFill visible ${scene.layerFill?.visible} (${scene.layerFill?.list?.length}); biomeFill ${scene.biomeFill != null ? `${scene.biomeFill.texture?.key}#${scene.biomeFill.frame?.name}` : 'none'}`)
  lines.push(`layerGrid visible ${scene.layerGrid?.visible} children ${scene.layerGrid?.list?.length}; jobs ${scene.viewJobs?.size ?? 0}`)
  for (const v of scene.mapViews?.values() ?? []) {
    const layers = [...v.layers.values()].map((e) => `${e.layer.list.length}${e.layer.visible ? '' : '(hid)'}`).join(',')
    const baked = (v.bakedKeys ?? []).map((k) => scene.textures.exists(k) ? 'ok' : 'gone').join(',')
    lines.push(`view ${v.id} ${v.live ? 'live' : 'baked'} vis=${v.visible} at ${v.x},${v.y} layers[${layers}] pieces ${(v.pieces ?? []).length} bakes[${baked}]`)
  }
  return lines
}

let panel = null

/** Show text in a panel over the game (tap it to close). */
export function showPanel (text) {
  if (typeof document === 'undefined') {
    return text
  }
  if (panel == null) {
    panel = document.createElement('pre')
    panel.id = 'greyvar-render-diag'
    Object.assign(panel.style, {
      position: 'fixed',
      left: '4px',
      top: '4px',
      right: '4px',
      maxHeight: '70vh',
      overflow: 'auto',
      margin: '0',
      padding: '6px',
      background: 'rgba(0,0,0,0.8)',
      color: '#fff',
      font: '10px monospace',
      whiteSpace: 'pre-wrap',
      zIndex: 2000
    })
    panel.addEventListener('click', () => { panel.remove(); panel = null })
    document.body.appendChild(panel)
  }
  panel.textContent = text + '\n(tap to close)'
  return text
}

/** Show the render report in the panel. */
export function showRenderReport () {
  return showPanel(renderReport().join('\n'))
}
