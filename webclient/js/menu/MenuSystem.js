import { MENU_THEME } from './MenuTheme.js'
import {
  createMenuBorderPanel,
  drawMenuBorderFallback,
  layoutMenuBorderPanel,
  menuBorderReady,
  preloadMenuBorder
} from './menuBorder.js'
import { openCraftingMenu, openInventoryMenu, registerInventoryMenus } from './inventoryMenus.js'
import { registerJoinMenu } from './joinMenu.js'
import { registerQuestsMenu } from './questsMenu.js'
import { setHudShown } from './hudVisibility.js'
import { MENU_PAD, layoutMenu, menuPanelWidth, menuRowHeight, scrollToShow } from './menuLayout.js'

// A press that moves further than this is a swipe (scroll), not a tap.
const DRAG_PX = 8

const DEFAULT_MENU_ID = 'main'

export default class MenuSystem {
  constructor (game) {
    this.game = game
    this.menus = new Map()
    this.stack = []
    this.sceneKey = 'menu'
    this.boundScene = null
    this.ui = null
    this.focusIndex = 0
    this.focusItemId = null
  }

  static init (game) {
    if (window.menuSystem == null) {
      window.menuSystem = new MenuSystem(game)
    }
    return window.menuSystem
  }

  registerMenu (config) {
    if (config?.id == null) {
      throw new Error('MenuSystem.registerMenu requires an id')
    }

    this.menus.set(config.id, {
      id: config.id,
      title: config.title ?? config.id,
      subtitle: config.subtitle ?? '',
      items: config.items ?? [],
      // Optional extras drawn with the menu (e.g. a live preview):
      // decorate({scene, root}) -> {layout(rect), focus(itemId), destroy()}
      // (destroy, if given, runs when the menu's UI is torn down)
      decorate: config.decorate ?? null
    })

    return this
  }

  getMenu (menuId) {
    return this.menus.get(menuId)
  }

  currentMenuId () {
    return this.stack[this.stack.length - 1] ?? null
  }

  currentMenu () {
    const id = this.currentMenuId()
    return id == null ? null : this.getMenu(id)
  }

  isOpen () {
    return this.game.scene.isActive(this.sceneKey)
  }

  open (menuId = DEFAULT_MENU_ID) {
    if (!this.menus.has(menuId)) {
      console.warn('[MenuSystem] unknown menu:', menuId)
      return
    }

    this.stack = [menuId]
    this.focusIndex = 0
    this.focusItemId = null
    this.ensureSceneRunning()
    this.render()
    setHudShown(this.game, false)
  }

  close () {
    this.stack = []
    this.focusIndex = 0
    this.focusItemId = null
    this.clearUi()
    setHudShown(this.game, true)

    if (this.game.scene.isActive(this.sceneKey)) {
      this.game.scene.stop(this.sceneKey)
    }
  }

  toggle (menuId = DEFAULT_MENU_ID) {
    if (this.isOpen()) {
      this.close()
    } else {
      this.open(menuId)
    }
  }

  navigateTo (menuId) {
    if (!this.menus.has(menuId)) {
      console.warn('[MenuSystem] unknown menu:', menuId)
      return
    }

    this.stack.push(menuId)
    this.focusIndex = 0
    this.focusItemId = null
    this.render()
  }

  navigateBack () {
    if (this.stack.length <= 1) {
      this.close()
      return
    }

    this.stack.pop()
    this.focusIndex = 0
    this.focusItemId = null
    this.render()
  }

  ensureSceneRunning () {
    const mgr = this.game.scene
    const menuScene = mgr.getScene(this.sceneKey)
    if (menuScene == null) {
      return
    }

    if (!menuBorderReady(menuScene) && !menuScene.load.isLoading()) {
      menuScene.load.setBaseURL('/res/')
      preloadMenuBorder(menuScene.load)
      menuScene.load.once('complete', () => {
        if (this.isOpen()) {
          this.render()
        }
      })
      menuScene.load.start()
    }

    if (!mgr.isActive(this.sceneKey)) {
      mgr.run(this.sceneKey)
    }

    mgr.bringToTop(this.sceneKey)
    if (mgr.getScene('hud')) {
      mgr.bringToTop('hud')
    }
  }

  attachScene (scene) {
    this.boundScene = scene
    this.bindKeyboard(scene)
    if (this.isOpen()) {
      this.render()
    }
  }

  detachScene () {
    this.unbindKeyboard()
    this.clearUi()
    this.boundScene = null
  }

  bindKeyboard (scene) {
    this.unbindKeyboard()
    const keyboard = scene.input.keyboard
    if (keyboard == null) {
      return
    }

    this._onMenuKeyDown = (event) => this.onMenuKeyDown(event)
    keyboard.on('keydown', this._onMenuKeyDown)
  }

  unbindKeyboard () {
    const keyboard = this.boundScene?.input?.keyboard
    if (keyboard != null && this._onMenuKeyDown != null) {
      keyboard.off('keydown', this._onMenuKeyDown)
    }
    this._onMenuKeyDown = null
  }

  onMenuKeyDown (event) {
    if (!this.isOpen() || this.ui?.itemRows == null) {
      return
    }

    if (window.gameConsole?.isOpen?.()) {
      return
    }

    const code = event.code ?? event.keyCode
    const key = event.key

    if (code === 'ArrowDown' || code === 'KeyS' || key === 'ArrowDown' || key === 's' || key === 'S') {
      event.preventDefault?.()
      this.moveFocus(1)
      return
    }

    if (code === 'ArrowUp' || code === 'KeyW' || key === 'ArrowUp' || key === 'w' || key === 'W') {
      event.preventDefault?.()
      this.moveFocus(-1)
      return
    }

    if (code === 'Enter' || code === 'NumpadEnter' || code === 'Space' || key === 'Enter' || key === ' ') {
      event.preventDefault?.()
      this.activateFocused()
      return
    }

    // Escape and Backspace go back: up a level, or close at the top (an NPC
    // conversation closes too). The event is marked so the HUD's own Escape
    // (open the main menu) does not reopen what was just closed.
    if (code === 'Escape' || code === 'Backspace' || key === 'Escape' || key === 'Backspace') {
      event.preventDefault?.()
      event.greyvarMenuHandled = true
      this.navigateBack()
      return
    }

    if (code === 'ArrowLeft' || code === 'KeyA' ||
        key === 'ArrowLeft' || key === 'a' || key === 'A') {
      if (this.stack.length > 1) {
        event.preventDefault?.()
        this.navigateBack()
      }
      return
    }

    if (code === 'ArrowRight' || code === 'KeyD' || key === 'ArrowRight' || key === 'd' || key === 'D') {
      event.preventDefault?.()
      this.activateFocused()
    }
  }

  selectableRows () {
    return (this.ui?.itemRows ?? []).filter((row) => row.enabled)
  }

  moveFocus (delta) {
    const rows = this.selectableRows()
    if (rows.length === 0) {
      return
    }

    const currentPos = rows.findIndex((row) => row.index === this.focusIndex)
    const from = currentPos >= 0 ? currentPos : 0
    const next = (from + delta + rows.length * 10) % rows.length
    this.setFocus(rows[next].index)
  }

  setFocus (index) {
    const rows = this.ui?.itemRows
    if (rows == null || rows.length === 0) {
      return
    }

    const clamped = Math.max(0, Math.min(index, rows.length - 1))
    this.focusIndex = clamped
    this.focusItemId = rows[clamped]?.id ?? null

    for (const row of rows) {
      this.applyFocusStyle(row, row.index === clamped)
    }
    this.ui?.showRow?.(clamped)
    this.ui?.decoration?.focus?.(this.focusItemId)
  }

  activateFocused () {
    const row = this.ui?.itemRows?.[this.focusIndex]
    if (row == null || !row.enabled) {
      return
    }
    row.activate()
  }

  clearUi () {
    this.ui?.decoration?.destroy?.()
    if (this.ui?.root != null) {
      this.boundScene?.scale?.off('resize', this.ui.layoutHandler)
      this.boundScene?.input?.off('pointermove', this.ui.onPointerMove)
      this.boundScene?.input?.off('pointerup', this.ui.onPointerUp)
      this.boundScene?.input?.off('wheel', this.ui.onWheel)
      this.ui.root.destroy(true)
    }
    this.ui = null
  }

  resolveValue (value, ctx) {
    if (typeof value === 'function') {
      return value(ctx)
    }
    return value ?? true
  }

  applyFocusStyle (row, focused) {
    if (!row.enabled) {
      row.focusBg.setVisible(false)
      row.caret.setVisible(false)
      row.label.setColor(MENU_THEME.itemDisabled)
      return
    }

    row.focusBg.setVisible(focused)
    row.caret.setVisible(focused)
    row.label.setColor(focused ? MENU_THEME.itemFocus : MENU_THEME.item)
  }

  resolveInitialFocus (itemRows) {
    if (this.focusItemId != null) {
      const byId = itemRows.findIndex((row) => row.id === this.focusItemId && row.enabled)
      if (byId >= 0) {
        return byId
      }
    }

    if (itemRows[this.focusIndex]?.enabled) {
      return this.focusIndex
    }

    const firstEnabled = itemRows.findIndex((row) => row.enabled)
    return firstEnabled >= 0 ? firstEnabled : 0
  }

  render () {
    const scene = this.boundScene
    const menu = this.currentMenu()

    if (scene == null || menu == null) {
      return
    }

    this.clearUi()

    const root = scene.add.container(0, 0)
    root.setScrollFactor(0)
    root.setDepth(1000)

    const overlay = scene.add.rectangle(0, 0, 10, 10, MENU_THEME.bgOverlay, MENU_THEME.bgOverlayAlpha)
    overlay.setOrigin(0)
    overlay.setInteractive()
    overlay.on('pointerdown', () => this.close())

    const panelBorder = menuBorderReady(scene)
      ? createMenuBorderPanel(scene, 0, 0, 10, 10)
      : null
    const panelGfx = panelBorder == null ? scene.add.graphics() : null
    const title = scene.add.text(0, 0, menu.title, {
      fontFamily: MENU_THEME.fontFamily,
      fontSize: '28px',
      color: MENU_THEME.title,
      fontStyle: 'bold'
    }).setOrigin(0.5, 0)

    const subtitle = menu.subtitle
      ? scene.add.text(0, 0, menu.subtitle, {
        fontFamily: MENU_THEME.fontFamily,
        fontSize: '13px',
        color: MENU_THEME.subtitle,
        align: 'center'
      }).setOrigin(0.5, 0)
      : null

    const itemRows = []
    const ctx = {
      menuSystem: this,
      scene,
      game: this.game
    }

    if (this.stack.length > 1) {
      itemRows.push(this.makeItem(scene, {
        id: '__back',
        label: 'Back',
        action: () => this.navigateBack()
      }, ctx, itemRows.length))
    }

    for (const item of menu.items) {
      if (!this.resolveValue(item.visible ?? true, ctx)) {
        continue
      }

      itemRows.push(this.makeItem(scene, item, ctx, itemRows.length))
    }

    const panelLayer = panelBorder ?? panelGfx
    // The panel itself takes taps (so tapping its blank parts doesn't close
    // the menu) and starts swipes that scroll a long list.
    const panelHit = scene.add.rectangle(0, 0, 10, 10, 0x000000, 0.001).setOrigin(0)
    panelHit.setInteractive()
    panelHit.on('pointerdown', (pointer) => {
      pointer.event?.stopPropagation?.()
      this.drag = { y: pointer.y, scroll: this.ui?.scroll ?? 0, row: null, moved: false }
    })
    const hintStyle = { fontFamily: MENU_THEME.fontFamily, fontSize: '12px', color: MENU_THEME.subtitle }
    const moreUp = scene.add.text(0, 0, '\u25B2', hintStyle).setOrigin(0.5, 1)
    const moreDown = scene.add.text(0, 0, '\u25BC', hintStyle).setOrigin(0.5, 0)
    root.add([overlay, panelLayer, panelHit, title, moreUp, moreDown])
    if (subtitle != null) {
      root.add(subtitle)
    }
    for (const row of itemRows) {
      root.add(row.container)
    }

    let heights = []
    let lastLayout = null
    const layout = () => {
      const { width, height } = scene.scale
      const panelW = menuPanelWidth(width)
      const innerW = panelW - MENU_PAD * 2
      // Long subtitles (e.g. an NPC's line) wrap; the header grows to fit.
      subtitle?.setWordWrapWidth(innerW)
      const headerH = subtitle != null ? Math.max(88, 36 + subtitle.height + 24) : 64
      // Rows are as tall as their wrapped labels (two-line options).
      heights = itemRows.map((row) => {
        row.label.setWordWrapWidth(innerW - 28)
        return menuRowHeight(row.label.height)
      })
      const L = layoutMenu({ width, height, headerH, rowHeights: heights, scroll: this.ui?.scroll ?? 0 })
      lastLayout = L
      if (this.ui != null) {
        this.ui.scroll = L.scroll
      }
      const { panelX, panelY, panelH } = L

      overlay.setPosition(0, 0)
      overlay.setSize(width, height)
      panelHit.setPosition(panelX, panelY).setSize(panelW, panelH)

      if (panelBorder != null) {
        layoutMenuBorderPanel(panelBorder, panelX, panelY, panelW, panelH)
      } else if (panelGfx != null) {
        drawMenuBorderFallback(panelGfx, panelX, panelY, panelW, panelH, MENU_THEME)
      }

      title.setPosition(width / 2, panelY + MENU_PAD + 4)
      if (subtitle != null) {
        subtitle.setPosition(width / 2, panelY + MENU_PAD + 36)
      }

      itemRows.forEach((row, i) => {
        const r = L.rows[i]
        row.container.setPosition(panelX + MENU_PAD, r.y).setVisible(r.visible)
        row.hitArea.setSize(innerW, r.h - 4)
        row.focusBg.setSize(innerW, r.h - 4)
        row.caret.setY((r.h - 4) / 2)
        row.label.setY((r.h - 4) / 2)
      })
      moreUp.setPosition(width / 2, L.viewTop - 1).setVisible(L.canUp)
      moreDown.setPosition(width / 2, L.viewTop + L.viewH + 1).setVisible(L.canDown)
      decoration?.layout?.({ panelX, panelY, panelW, panelH, width, height })
    }

    // Swipe to scroll; a press that didn't move is a tap on its row.
    const onPointerMove = (pointer) => {
      const d = this.drag
      if (d == null || !pointer.isDown) {
        return
      }
      const dy = pointer.y - d.y
      if (Math.abs(dy) > DRAG_PX) {
        d.moved = true
      }
      if (d.moved && this.ui != null) {
        this.ui.scroll = d.scroll - dy
        layout()
      }
    }
    const onPointerUp = (pointer) => {
      const d = this.drag
      this.drag = null
      if (d == null || d.moved || d.row == null) {
        return
      }
      const row = itemRows[d.row]
      if (row?.container.visible && row.hitArea.getBounds().contains(pointer.x, pointer.y)) {
        row.activate()
      }
    }
    const onWheel = (_pointer, _over, _dx, dy) => {
      if (this.ui != null && dy !== 0) {
        this.ui.scroll += dy * 0.5
        layout()
      }
    }

    const decoration = menu.decorate?.({ scene, root }) ?? null
    this.ui = {
      root,
      layout,
      layoutHandler: layout,
      itemRows,
      decoration,
      scroll: 0,
      onPointerMove,
      onPointerUp,
      onWheel,
      // Keep row i (e.g. the keyboard focus) in view.
      showRow: (i) => {
        if (lastLayout == null || this.ui == null) {
          return
        }
        const next = scrollToShow(this.ui.scroll, heights, i, lastLayout.viewH)
        if (next !== this.ui.scroll) {
          this.ui.scroll = next
          layout()
        }
      }
    }
    this.drag = null
    layout()
    scene.scale.on('resize', layout)
    scene.input.on('pointermove', onPointerMove)
    scene.input.on('pointerup', onPointerUp)
    scene.input.on('wheel', onWheel)

    this.setFocus(this.resolveInitialFocus(itemRows))
  }

  makeItem (scene, item, ctx, index) {
    const container = scene.add.container(0, 0)
    const enabled = this.resolveValue(item.enabled ?? true, ctx)
    const labelText = this.resolveValue(item.label, ctx)
    const itemId = item.id ?? `item-${index}`

    const focusBg = scene.add.rectangle(0, 0, 10, 10, MENU_THEME.focusFill, MENU_THEME.focusFillAlpha)
    focusBg.setOrigin(0, 0)
    focusBg.setStrokeStyle(1, MENU_THEME.focusBorder, 1)
    focusBg.setVisible(false)

    const hitArea = scene.add.rectangle(0, 0, 10, 10, 0xffffff, 0.001)
    hitArea.setOrigin(0, 0)

    const caret = scene.add.text(6, 18, '▸', {
      fontFamily: MENU_THEME.fontFamily,
      fontSize: '16px',
      color: MENU_THEME.caret
    }).setOrigin(0, 0.5)
    caret.setVisible(false)

    const label = scene.add.text(22, 18, labelText, {
      fontFamily: MENU_THEME.fontFamily,
      fontSize: '18px',
      color: enabled ? MENU_THEME.item : MENU_THEME.itemDisabled
    }).setOrigin(0, 0.5)

    container.add([focusBg, hitArea, caret, label])

    const activate = () => {
      if (!enabled) {
        return
      }

      if (item.submenu != null) {
        this.navigateTo(item.submenu)
        return
      }

      if (typeof item.action === 'function') {
        item.action(ctx)
      }
    }

    if (enabled) {
      hitArea.setInteractive({ useHandCursor: true })
      hitArea.on('pointerover', (pointer) => {
        if (!pointer.isDown) {
          this.setFocus(index)
        }
      })
      // Chosen when the press ends on it without a swipe (render's
      // onPointerUp), so a swipe starting on an option scrolls instead.
      hitArea.on('pointerdown', (pointer) => {
        pointer.event?.stopPropagation?.()
        this.drag = { y: pointer.y, scroll: this.ui?.scroll ?? 0, row: index, moved: false }
        this.setFocus(index)
      })
    }

    return {
      id: itemId,
      container,
      hitArea,
      focusBg,
      caret,
      label,
      index,
      enabled,
      activate
    }
  }
}

export function registerDefaultMenus (menuSystem) {
  registerInventoryMenus(menuSystem)
  registerJoinMenu(menuSystem)
  registerQuestsMenu(menuSystem)

  menuSystem.registerMenu({
    id: 'main',
    title: 'Menu',
    subtitle: 'Greyvar',
    items: [
      {
        id: 'continue',
        label: 'Continue',
        action: ({ menuSystem: ms }) => ms.close()
      },
      {
        id: 'inventory',
        label: 'Inventory',
        action: () => openInventoryMenu()
      },
      {
        id: 'crafting',
        label: 'Crafting',
        action: () => openCraftingMenu()
      },
      {
        id: 'quests',
        label: 'Quests',
        action: ({ menuSystem: ms }) => {
          registerQuestsMenu(ms)
          ms.navigateTo('quests')
        }
      },
      {
        id: 'join',
        label: 'Join QR code',
        action: ({ menuSystem: ms }) => ms.navigateTo('join')
      },
      {
        id: 'fullscreen',
        label: 'Toggle fullscreen',
        action: () => {
          if (!window.phaser.scale.fullscreen.active) {
            window.phaser.scale.startFullscreen()
          } else {
            window.phaser.scale.stopFullscreen()
          }
        }
      },
      {
        id: 'music',
        label: () => window.backgroundMusic?.isMuted()
          ? 'Unmute music'
          : 'Mute music',
        action: ({ menuSystem: ms }) => {
          window.backgroundMusic?.toggleMute()
          ms.render()
        }
      },
      {
        id: 'reload',
        label: 'Reload game',
        action: () => window.location.reload()
      },
      {
        id: 'debug',
        label: 'Debug: dump movement state',
        action: () => window.dumpMovementDebug?.()
      }
    ]
  })
}
