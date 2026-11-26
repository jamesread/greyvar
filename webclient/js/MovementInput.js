import Phaser from 'phaser'
import { getTouchMovementDirection, isTouchMovementActive } from './TouchControls.js'

let keyboard = null
let cursors = null
let wasd = null
// The direction the server was last told to walk ("x,y"; "0,0" = standing).
// Moves are held (MoveRequest.hold): the server walks one step every frame
// until told otherwise, so this only sends when the direction changes.
let lastSent = '0,0'
let gamepad = { x: 0, y: 0 }
let focused = true

if (typeof window !== 'undefined') {
  window.addEventListener?.('blur', () => { focused = false })
  window.addEventListener?.('focus', () => { focused = true })
}

function bindKeys (scene) {
  if (scene?.input?.keyboard == null) {
    return false
  }

  keyboard = scene.input.keyboard
  keyboard.enabled = true
  keyboard.addCapture([
    'W', 'A', 'S', 'D',
    'UP', 'DOWN', 'LEFT', 'RIGHT'
  ])
  cursors = keyboard.createCursorKeys()
  wasd = keyboard.addKeys({
    W: Phaser.Input.Keyboard.KeyCodes.W,
    A: Phaser.Input.Keyboard.KeyCodes.A,
    S: Phaser.Input.Keyboard.KeyCodes.S,
    D: Phaser.Input.Keyboard.KeyCodes.D
  })
  return true
}

export function initMovementInput (scene) {
  bindKeys(scene)
}

/** The gamepad's d-pad this frame (GridScene.updateGamepad). */
export function setGamepadDirection (x, y) {
  gamepad = { x: Math.sign(Math.trunc(x)), y: Math.sign(Math.trunc(y)) }
}

/**
 * The hold request to send for wanted direction want ({x, y}) when last
 * was sent ("x,y"), or null when nothing changed.
 */
export function holdChange (last, want) {
  const key = `${want.x},${want.y}`
  return key === last ? null : { x: want.x, y: want.y, key }
}

function keyDirection () {
  let x = 0
  let y = 0
  if (cursors.left.isDown || wasd.A.isDown) {
    x -= 1
  }
  if (cursors.right.isDown || wasd.D.isDown) {
    x += 1
  }
  if (cursors.up.isDown || wasd.W.isDown) {
    y -= 1
  }
  if (cursors.down.isDown || wasd.S.isDown) {
    y += 1
  }
  if (x === 0 && y === 0) {
    ({ x, y } = getTouchMovementDirection())
  }
  if (x === 0 && y === 0) {
    ({ x, y } = gamepad)
  }
  return { x, y }
}

/**
 * Called every frame by GridScene. blocked: the scene isn't taking moves
 * (a scroll transition or warp is running), so the player stands.
 */
export function pollMovementInput ({ blocked = false } = {}) {
  const conn = window.serverConnection
  if (!conn?.isOk) {
    lastSent = '0,0' // a new connection starts standing
    return
  }
  if (keyboard == null || cursors == null || wasd == null) {
    bindKeys(window.phaser?.scene?.getScene?.('grid'))
  }

  // Grid scene owns gameplay input after teleports / scene restarts.
  if (keyboard != null && keyboard.enabled === false) {
    keyboard.enabled = true
  }

  const active = !blocked && focused &&
    keyboard != null && cursors != null && wasd != null &&
    window.phaser?.scene?.isActive('grid') &&
    !window.menuSystem?.isOpen() &&
    !window.gameConsole?.isOpen()
  const want = active ? keyDirection() : { x: 0, y: 0 }

  const change = holdChange(lastSent, want)
  if (change == null) {
    return
  }
  lastSent = change.key
  conn.sendMoveRequest({ x: change.x, y: change.y, hold: true })
}

export function isMovementKeyDown () {
  if (keyboard == null || cursors == null || wasd == null) {
    return false
  }

  return (
    cursors.left.isDown ||
    cursors.right.isDown ||
    cursors.up.isDown ||
    cursors.down.isDown ||
    wasd.A.isDown ||
    wasd.D.isDown ||
    wasd.W.isDown ||
    wasd.S.isDown ||
    isTouchMovementActive()
  )
}
