import { MENU_THEME } from './menu/MenuTheme.js'
import { openCraftingMenu, openInventoryMenu } from './menu/inventoryMenus.js'
import { isTouchDevice } from './TouchControls.js'
import { aboveHotbar } from './hud/hudLayout.js'

const BUTTON_W = 52
const BUTTON_H = 44
const BUTTON_GAP = 8
const MARGIN = 20
const DEPTH = 100

let container = null
let sceneRef = null

/**
 * A HUD button in the menu system's style (MENU_THEME panel, border and
 * font): Craft, Items, and the Menu button.
 */
export function makeHudButton (scene, label, onPress) {
  const btn = scene.add.container(0, 0)

  const bg = scene.add.rectangle(0, 0, BUTTON_W, BUTTON_H, MENU_THEME.panel, 0.85)
  bg.setStrokeStyle(2, MENU_THEME.panelBorder, 0.9)
  bg.setInteractive({ useHandCursor: true })

  const text = scene.add.text(0, 0, label, {
    fontFamily: MENU_THEME.fontFamily,
    fontSize: '13px',
    color: MENU_THEME.item
  }).setOrigin(0.5)

  bg.on('pointerdown', () => {
    bg.setAlpha(1)
    onPress()
  })
  bg.on('pointerup', () => bg.setAlpha(0.85))
  bg.on('pointerout', () => bg.setAlpha(0.85))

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
  sceneRef = null
}
