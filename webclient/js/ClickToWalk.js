// Click/tap to walk: a tap or left click on the world asks the server to
// walk the player there (WalkToRequest; server walkto.go finds the path).
// Taps on HUD controls (D-pad, hotbar, buttons) and anything while a menu or
// the console is open are left alone. A move key cancels the walk on the
// server.

import { fromWorld } from './cameraMode.js'

const TAP_MAX_MOVE_PX = 10
const TAP_MAX_MS = 600

/** Whether a press from down to up was a tap (not a drag or a long hold). */
export function isTap (down, up) {
  if (down == null || up == null) {
    return false
  }
  const moved = Math.hypot(up.x - down.x, up.y - down.y)
  return moved <= TAP_MAX_MOVE_PX && up.time - down.time <= TAP_MAX_MS
}

function hudTakesPointer (pointer) {
  const hud = window.phaser?.scene?.getScene?.('hud')
  if (hud == null || !hud.sys.settings.visible || !hud.input?.enabled) {
    return false
  }
  return hud.input.hitTestPointer(pointer).length > 0
}

function blocked (scene) {
  return window.menuSystem?.isOpen?.() || window.gameConsole?.isOpen?.() ||
    !window.serverConnection?.isOk || scene.isScrollTransitioning
}

/** A brief ring where the player tapped. */
function showMarker (scene, x, y) {
  const ring = scene.add.circle(x, y, 5).setStrokeStyle(1.5, 0xffffff, 0.9).setDepth(1e6)
  scene.tweens.add({ targets: ring, scale: 1.8, alpha: 0, duration: 450, onComplete: () => ring.destroy() })
}

export function initClickToWalk (scene) {
  let down = null
  scene.input.on('pointerdown', (pointer) => {
    if (pointer.button !== 0 || blocked(scene) || hudTakesPointer(pointer)) {
      down = null
      return
    }
    down = { x: pointer.x, y: pointer.y, time: pointer.downTime ?? performance.now() }
  })
  scene.input.on('pointerup', (pointer) => {
    const up = { x: pointer.x, y: pointer.y, time: pointer.upTime ?? performance.now() }
    const start = down
    down = null
    if (!isTap(start, up) || blocked(scene) || hudTakesPointer(pointer)) {
      return
    }
    const p = scene.cameras.main.getWorldPoint(pointer.x, pointer.y)
    const x = Math.round(p.x)
    const y = Math.round(p.y)
    showMarker(scene, x, y)
    // The server takes the current map's coordinates (continuous-pan draws
    // in world coordinates: cameraMode.js).
    window.serverConnection.sendClientRequest({ walkToRequest: fromWorld(x, y, window.gameState?.grid) })
  })
}
