import Phaser from 'phaser'
import { plainText } from '../ui/richText.js'
import { announce } from '../ui/layer.js'
import { initMovementInput } from '../MovementInput.js'
import { initInteractInput } from '../InteractInput.js'
import { initHudShortcutButtons, layoutHudShortcutButtons, makeHudButton } from '../HudShortcutButtons.js'
import { initMenuShortcuts } from '../MenuShortcuts.js'
import { initTouchControls, layoutTouchControls } from '../TouchControls.js'
import { createFloatingMessageBox } from '../ui/FloatingMessageBox.js'
import { preloadMenuBorder } from '../menu/menuBorder.js'
import Hotbar from '../hud/Hotbar.js'
import { HUD_MARGIN } from '../hud/hudLayout.js'

// Phones report the new size a little after entering or leaving fullscreen
// (or rotating): lay the HUD out again over the next moments.
const RELAYOUT_DELAYS_MS = [0, 100, 300, 600]

export default class HudScene extends Phaser.Scene {
  constructor () {
    super({ key: 'hud' })
  }

  preload () {
    this.load.setBaseURL('/res/')
    preloadMenuBorder(this.load)
  }

  create () {
    initMovementInput(this)
    initInteractInput(this)
    initTouchControls(this)
    initHudShortcutButtons(this)
    initMenuShortcuts(this)

    // The pause menu button, in the menu system's style (top left).
    this.btnMenu = makeHudButton(this, 'Menu', () => this.mnuClicked())

    this.floatingMessage = createFloatingMessageBox(this)
    this.hotbar = new Hotbar(this)

    this.relayout = () => {
      this.btnMenu.setPosition(HUD_MARGIN + this.btnMenu.getBounds().width / 2, HUD_MARGIN + this.btnMenu.getBounds().height / 2)
      this.hotbar?.layout()
      layoutTouchControls()
      layoutHudShortcutButtons()
    }
    this.relayoutSoon = () => {
      this.scale.refresh()
      for (const ms of RELAYOUT_DELAYS_MS) {
        this.time.delayedCall(ms, () => {
          this.scale.refresh()
          this.relayout()
        })
      }
    }
    this.scale.on('resize', this.relayout)
    this.scale.on('enterfullscreen', this.relayoutSoon)
    this.scale.on('leavefullscreen', this.relayoutSoon)
    this.scale.on('orientationchange', this.relayoutSoon)
    document.addEventListener('fullscreenchange', this.relayoutSoon)
    document.addEventListener('webkitfullscreenchange', this.relayoutSoon)
    this.relayout()

    this.input.keyboard?.on('keydown-ESC', this.onEscape, this)
    this.events.once('shutdown', this.onShutdown, this)

    window.hudScene = this
  }

  update () {
    this.floatingMessage?.update()
    this.hotbar?.refresh()
  }

  /**
   * Show or clear a floating world message (signs, pickups, etc.).
   * @param {{ text?: string, entityId?: number|string|null, worldX?: number, worldY?: number } | string} msg
   */
  setHudMessage (msg) {
    // Item tokens ({item:planks:6}) read as words on the HUD ("6 Planks").
    if (typeof msg === 'string') {
      announce(plainText(msg)) // screen readers hear HUD messages too
      this.floatingMessage?.show({ text: plainText(msg) })
      return
    }
    if (msg == null) {
      this.floatingMessage?.hide()
      return
    }
    const text = msg.text ?? ''
    if (String(text).trim() === '') {
      this.floatingMessage?.hide()
      return
    }
    announce(plainText(String(text)))
    this.floatingMessage?.show({
      text: plainText(String(text)),
      sticky: msg.sticky === true,
      entityId: msg.entityId != null ? Number(msg.entityId) : null,
      worldX: msg.worldX,
      worldY: msg.worldY
    })
  }

  mnuClicked () {
    window.menuSystem?.toggle('main')
  }

  // Escape with no menu open opens the main menu. With a menu open, the menu
  // handles it as "back" (MenuSystem.onMenuKeyDown); it marks the event in
  // case it closed the menu before this listener ran.
  onEscape (event) {
    if (window.gameConsole?.isOpen?.() || event?.greyvarMenuHandled || window.menuSystem?.isOpen?.()) {
      return
    }
    window.menuSystem?.open('main')
  }

  onShutdown () {
    this.input.keyboard?.off('keydown-ESC', this.onEscape, this)
    this.scale.off('resize', this.relayout)
    this.scale.off('enterfullscreen', this.relayoutSoon)
    this.scale.off('leavefullscreen', this.relayoutSoon)
    this.scale.off('orientationchange', this.relayoutSoon)
    document.removeEventListener('fullscreenchange', this.relayoutSoon)
    document.removeEventListener('webkitfullscreenchange', this.relayoutSoon)
    this.floatingMessage?.destroy()
    this.floatingMessage = null
    this.hotbar?.destroy()
    this.hotbar = null
    if (window.hudScene === this) {
      window.hudScene = null
    }
  }
}
