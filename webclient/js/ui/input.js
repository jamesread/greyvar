// One input model for the UI: keys, gamepad buttons, mouse and touch all
// become the same navigation actions (up, down, left, right, choose, back,
// next, prev), and the last-used input is remembered so hints match it.

/** The navigation action for a key event, or null. */
export function keyAction (event) {
  const code = event.code ?? ''
  const key = event.key ?? ''
  if (code === 'Tab' || key === 'Tab') {
    return event.shiftKey ? 'prev' : 'next'
  }
  const map = {
    ArrowUp: 'up',
    KeyW: 'up',
    ArrowDown: 'down',
    KeyS: 'down',
    ArrowLeft: 'left',
    KeyA: 'left',
    ArrowRight: 'right',
    KeyD: 'right',
    Enter: 'choose',
    NumpadEnter: 'choose',
    Space: 'choose',
    KeyE: 'choose',
    Escape: 'back',
    Backspace: 'back'
  }
  if (map[code] != null) {
    return map[code]
  }
  const byKey = {
    ArrowUp: 'up',
    ArrowDown: 'down',
    ArrowLeft: 'left',
    ArrowRight: 'right',
    Enter: 'choose',
    ' ': 'choose',
    Escape: 'back',
    Backspace: 'back',
    w: 'up',
    W: 'up',
    s: 'down',
    S: 'down',
    a: 'left',
    A: 'left',
    d: 'right',
    D: 'right',
    e: 'choose',
    E: 'choose'
  }
  return byKey[key] ?? null
}

// Standard gamepad mapping: d-pad 12-15, A (bottom) 0, B (right) 1.
const PAD_BUTTONS = { 12: 'up', 13: 'down', 14: 'left', 15: 'right', 0: 'choose', 1: 'back' }
const AXIS = 0.55
const FIRST_REPEAT_MS = 380
const REPEAT_MS = 130

/**
 * Turns gamepad state into actions: a press gives one action, holding a
 * direction repeats it. poll(now, pads) returns the actions since the last
 * poll.
 */
export class GamepadNav {
  constructor () {
    this.held = new Map() // action -> {since, last}
  }

  static padActions (pad) {
    const out = new Set()
    if (pad == null) {
      return out
    }
    for (const [i, action] of Object.entries(PAD_BUTTONS)) {
      if (pad.buttons?.[i]?.pressed) {
        out.add(action)
      }
    }
    const [x = 0, y = 0] = pad.axes ?? []
    if (y < -AXIS) out.add('up')
    if (y > AXIS) out.add('down')
    if (x < -AXIS) out.add('left')
    if (x > AXIS) out.add('right')
    return out
  }

  poll (now, pads) {
    const down = new Set()
    for (const pad of pads ?? []) {
      for (const a of GamepadNav.padActions(pad)) {
        down.add(a)
      }
    }
    const actions = []
    for (const a of [...this.held.keys()]) {
      if (!down.has(a)) {
        this.held.delete(a)
      }
    }
    for (const a of down) {
      const h = this.held.get(a)
      if (h == null) {
        this.held.set(a, { since: now, last: now })
        actions.push(a)
      } else if (a !== 'choose' && a !== 'back' && now - h.since >= FIRST_REPEAT_MS && now - h.last >= REPEAT_MS) {
        h.last = now
        actions.push(a)
      }
    }
    return actions
  }

  /** True if a button is held (so opening a menu with it doesn't also choose). */
  holding () {
    return this.held.size > 0
  }
}

/** The input mode a pointer event means. */
export function pointerMode (event) {
  return event.pointerType === 'touch' || event.pointerType === 'pen' ? 'touch' : 'mouse'
}
