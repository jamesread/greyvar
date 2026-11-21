// The server's camera mode (CAMERA_MODE, server camera.go), from the
// connection response: 'map-pan' shows one map at a time and scrolls
// between them; 'continuous-pan' keeps the player centred and draws the
// neighbouring maps around them.

export function setCameraMode (mode) {
  if (window.gameState != null) {
    window.gameState.cameraMode = mode === 'continuous-pan' ? 'continuous-pan' : 'map-pan'
  }
}

export function continuousPan () {
  return window.gameState?.cameraMode === 'continuous-pan'
}

/**
 * continuous-pan positions are world positions: the server sends them in
 * the current map's coordinates, and the map's world origin is added (so
 * a seam crossing moves nothing). map-pan: unchanged.
 */
export function toWorld (pos, grid) {
  if (!continuousPan() || pos == null || grid == null) {
    return pos
  }
  const ox = grid.originX ?? 0
  const oy = grid.originY ?? 0
  if (ox === 0 && oy === 0) {
    return pos
  }
  return { ...pos, x: (pos.x ?? 0) + ox, y: (pos.y ?? 0) + oy }
}

/** A world position as the current map's coordinates (to send). */
export function fromWorld (x, y, grid) {
  if (!continuousPan() || grid == null) {
    return { x, y }
  }
  return { x: x - (grid.originX ?? 0), y: y - (grid.originY ?? 0) }
}
