// Routes input to the open UI view: keys (captured before the game sees
// them), gamepad buttons (polled while a view is open) and pointers (which
// set the input mode). The view gets actions: view.handle(action).
import { GamepadNav, keyAction, pointerMode } from './input.js'
import { uiRoot } from './layer.js'

export class UiController {
  constructor (win = globalThis.window) {
    this.win = win
    this.view = null
    this.pad = new GamepadNav()
    this.raf = null
    this.onKey = (ev) => this.key(ev)
    this.onPointer = (ev) => this.setMode(pointerMode(ev))
    win.addEventListener('keydown', this.onKey, true)
    win.addEventListener('pointerdown', this.onPointer, true)
  }

  setMode (mode) {
    const root = uiRoot(this.win.document)
    if (root.dataset.input !== mode) {
      root.dataset.input = mode
      this.view?.onInputMode?.(mode)
    }
  }

  mode () {
    return uiRoot(this.win.document).dataset.input
  }

  /** Make view the one taking input (null: none, the game has it). */
  setView (view) {
    this.view = view
    if (view != null) {
      // A button still held from opening the menu must not also act on it.
      this.pad.poll(this.win.performance?.now?.() ?? Date.now(), this.pads())
      this.startPolling()
    }
  }

  key (ev) {
    if (this.view == null || this.win.gameConsole?.isOpen?.()) {
      return
    }
    const action = keyAction(ev)
    if (action == null) {
      return
    }
    this.setMode('keys')
    ev.preventDefault?.()
    ev.stopImmediatePropagation?.()
    // Marked so the HUD's own Escape (open the main menu) doesn't reopen it.
    ev.greyvarMenuHandled = true
    this.view.handle(action, ev)
  }

  pads () {
    return [...(this.win.navigator?.getGamepads?.() ?? [])].filter(Boolean)
  }

  startPolling () {
    if (this.raf != null || this.win.requestAnimationFrame == null) {
      return
    }
    const tick = (now) => {
      this.raf = null
      if (this.view == null) {
        return
      }
      const actions = this.pad.poll(now, this.pads())
      if (actions.length > 0) {
        this.setMode('gamepad')
      }
      for (const a of actions) {
        this.view?.handle(a)
      }
      if (this.view != null) {
        this.raf = this.win.requestAnimationFrame(tick)
      }
    }
    this.raf = this.win.requestAnimationFrame(tick)
  }
}

let controller = null

export function uiController (win = globalThis.window) {
  if (controller == null || controller.win !== win) {
    controller = new UiController(win)
  }
  return controller
}
