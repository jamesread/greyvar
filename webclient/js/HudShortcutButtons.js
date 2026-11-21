import { MENU_THEME, hudFontSize } from './menu/MenuTheme.js'
import { openCraftingMenu, openInventoryMenu } from './menu/inventoryMenus.js'
import { performInteract } from './InteractInput.js'
import { isTouchDevice } from './TouchControls.js'
import { aboveHotbar } from './hud/hudLayout.js'

const BUTTON_W = 64
const BUTTON_H = 44
const BUTTON_GAP = 8
const MARGIN = 20
const DEPTH = 100

const USE_W = 76

let container = null
let sceneRef = null
let useButton = null
let useHint = { label: '', entityId: 0 }

/**
 * A HUD button in the menu system's style (MENU_THEME panel, border and
 * font): Craft, Items, and the Menu button.
 */
export function makeHudButton (scene, label, onPress, width = BUTTON_W) {
  const btn = scene.add.container(0, 0)

  const bg = scene.add.rectangle(0, 0, width, BUTTON_H, MENU_THEME.panel, MENU_THEME.panelAlpha)
  bg.setStrokeStyle(2, MENU_THEME.panelBorder, 1)
  bg.setInteractive({ useHandCursor: true })

  const text = scene.add.text(0, 0, label, {
    fontFamily: MENU_THEME.fontFamily,
    fontSize: hudFontSize(MENU_THEME.text),
    color: MENU_THEME.item
  }).setOrigin(0.5)

  bg.on('pointerdown', () => {
    bg.setAlpha(1)
    onPress()
  })
  bg.on('pointerup', () => bg.setAlpha(MENU_THEME.panelAlpha))
  bg.on('pointerout', () => bg.setAlpha(MENU_THEME.panelAlpha))

  btn.add([bg, text])
  btn.setScrollFactor(0)
  btn.setDepth(DEPTH)
  return btn
}

/** Place Craft and Items: bottom right, just above the hotbar. */
export function layoutHudShortcutButtons () {
  if (container == null || sceneRef == null) {
    return
  }

  const { width, height } = sceneRef.scale
  const x = width - MARGIN - BUTTON_W / 2
  const invY = height - aboveHotbar(width, height) - BUTTON_H / 2
  const craftY = invY - BUTTON_H - BUTTON_GAP

  const children = container.list
  if (children.length >= 2) {
    children[0].setPosition(x, craftY)
    children[1].setPosition(x, invY)
  }
  useButton?.setPosition(width - MARGIN - USE_W / 2, craftY - BUTTON_H - BUTTON_GAP * 2)
}

/**
 * Show the Use button labelled with what using would do (the server's use
 * hint), or hide it when using would do nothing.
 */
export function setUseHint (hint) {
  useHint = hint ?? { label: '', entityId: 0 }
  if (useButton == null) {
    return
  }
  useButton.setVisible(useHint.label !== '')
  useButton.list[1]?.setText(useHint.label)
}

export function initHudShortcutButtons (scene) {
  if (!isTouchDevice() || container != null) {
    return
  }

  sceneRef = scene
  container = scene.add.container(0, 0)
  container.setScrollFactor(0)
  container.setDepth(DEPTH)

  const craftBtn = makeHudButton(scene, 'Craft', openCraftingMenu)
  const invBtn = makeHudButton(scene, 'Items', openInventoryMenu)
  container.add([craftBtn, invBtn])
  useButton = makeHudButton(scene, '', () => performInteract(useHint.entityId || null), USE_W)
  useButton.list[0].setFillStyle(MENU_THEME.focusFill, 0.9)
  setUseHint(useHint)

  scene.scale.on('resize', layoutHudShortcutButtons)
  scene.events.once('shutdown', destroyHudShortcutButtons)

  layoutHudShortcutButtons()
}

export function destroyHudShortcutButtons () {
  if (sceneRef != null) {
    sceneRef.scale?.off('resize', layoutHudShortcutButtons)
  }

  container?.destroy(true)
  container = null
  useButton?.destroy(true)
  useButton = null
  sceneRef = null
}
