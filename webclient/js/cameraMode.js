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
