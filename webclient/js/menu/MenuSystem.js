// The menu system: a stack of menus drawn in the UI layer (js/ui) as HTML
// over the game, used by keys, gamepad, mouse and touch alike.
//
// registerMenu({id, title, subtitle, items, decorate, kind}) then
// open(id) / navigateTo(id) / navigateBack() / close().
//
// Items: {id, label, detail, enabled, reason, action(ctx), submenu} is a
// list item; {type: 'radio'|'yesno'|'slider'|'text'|'heading', ...} are the
// other controls (ui/controls.js). label, detail and enabled may be
// functions of ctx ({menuSystem, menu}). Text may hold {item:id:n} tokens
// (shown as "6x" and the item's icon).
//
// decorate({doc, aside, menuSystem}) can add a picture beside the list (a
// preview, a QR code) and returns {focus(itemId), destroy()} (both
// optional). kind: 'dialog' draws an NPC dialog box (ui/dialogBox.js).
import { openCraftingMenu, openInventoryMenu, registerInventoryMenus } from './inventoryMenus.js'
import { registerJoinMenu } from './joinMenu.js'
import { registerQuestsMenu } from './questsMenu.js'
import { registerSettingsMenu } from './settingsMenu.js'
import { setHudShown } from './hudVisibility.js'
import { fillList, showCellDetail } from '../ui/controls.js'
import { FocusList } from '../ui/focus.js'
import { uiController } from '../ui/controller.js'
import { hideLayer, showLayer, uiRoot } from '../ui/layer.js'
import { richNodes } from '../ui/richText.js'
import { renderDialogBox } from '../ui/dialogBox.js'
import { toggleFullscreen } from '../globalKeys.js'

const DEFAULT_MENU_ID = 'main'

const HINTS = {
  keys: 'Arrows move · Enter chooses · Esc goes back',
  gamepad: 'D-pad moves · A chooses · B goes back',
  mouse: 'Click to choose · Esc goes back',
  touch: ''
}

export default class MenuSystem {
  constructor (game, doc = globalThis.document) {
    this.game = game
    this.doc = doc
    this.menus = new Map()
    this.stack = []
    this.focusItemId = null
    this.view = null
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
      decorate: config.decorate ?? null,
      kind: config.kind ?? 'menu',
      // 'grid': {type: 'cell'} items show as a grid of item icons (crafting)
      layout: config.layout ?? null,
      dialog: config.dialog ?? null,
      // A dialog step shown again after a choice (dialog.js showDialog):
      // its text appears at once, the choices stay and keep their focus.
      refresh: config.refresh === true,
      // A shop's rift coins, shown in the top left (ui/dialogBox.js).
      coins: config.coins ?? null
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
    return this.stack.length > 0
  }

  open (menuId = DEFAULT_MENU_ID) {
    if (!this.menus.has(menuId)) {
      console.warn('[MenuSystem] unknown menu:', menuId)
      return
    }
    this.stack = [menuId]
    this.focusItemId = null
    this.render()
    setHudShown(this.game, false)
  }

  close () {
    const wasOpen = this.isOpen()
    this.stack = []
    this.focusItemId = null
    this.teardown()
    hideLayer()
    uiController().setView(null)
    setHudShown(this.game, true)
    if (wasOpen) {
      // Back to the game: keys go to the canvas again.
      this.game?.canvas?.focus?.({ preventScroll: true })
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
    this.focusItemId = null
    this.render()
  }

  navigateBack () {
    if (this.stack.length <= 1) {
      this.close()
      return
    }
    this.stack.pop()
    this.focusItemId = null
    this.render()
  }

  teardown () {
    this.view?.decoration?.destroy?.()
    this.view?.destroy?.()
    this.view = null
  }

  resolve (value, ctx, fallback) {
    if (typeof value === 'function') {
      return value(ctx)
    }
    return value ?? fallback
  }

  /** The control specs for a menu's items (functions resolved). */
  itemSpecs (menu, ctx) {
    return menu.items.map((item, index) => {
      const id = item.id ?? `item-${index}`
      const spec = {
        ...item,
        id,
        label: this.resolve(item.label, ctx, ''),
        detail: this.resolve(item.detail, ctx, undefined),
        enabled: this.resolve(item.enabled, ctx, true) !== false,
        value: this.resolve(item.value, ctx, undefined),
        chevron: item.submenu != null || item.chevron === true
      }
      if (spec.type == null || spec.type === 'cell') {
        spec.onChoose = () => {
          if (item.submenu != null) {
            this.navigateTo(item.submenu)
          } else if (typeof item.action === 'function') {
            this.focusItemId = id
            item.action(ctx)
          }
        }
      }
      return spec
    })
  }

  /** Draw the current menu (again, keeping focus on the same item). */
  render () {
    const menu = this.currentMenu()
    if (menu == null) {
      return
    }
    const keep = this.view?.focus?.current()?.dataset.itemId ?? this.focusItemId
    this.teardown()
    const doc = this.doc
    const ctx = { menuSystem: this, menu }
    if (menu.kind === 'dialog') {
      this.view = renderDialogBox(doc, menu, this.itemSpecs(menu, ctx), {
        back: () => this.navigateBack(),
        decorate: menu.decorate,
        refresh: menu.refresh,
        focusItemId: menu.refresh ? keep : null
      })
      showLayer(this.view.element)
      uiController().setView(this.view)
      return
    }

    const wrap = doc.createElement('div')
    const overlay = doc.createElement('div')
    overlay.className = 'gv-overlay'
    overlay.addEventListener('click', () => this.close())
    const panel = doc.createElement('section')
    panel.className = 'gv-frame gv-menu'
    panel.setAttribute('role', 'dialog')
    panel.setAttribute('aria-modal', 'true')
    const title = doc.createElement('h2')
    title.className = 'gv-menu-title'
    title.id = `gv-menu-title-${menu.id}`
    title.appendChild(richNodes(doc, menu.title))
    panel.setAttribute('aria-labelledby', title.id)
    panel.appendChild(title)
    if (menu.subtitle) {
      const sub = doc.createElement('p')
      sub.className = 'gv-menu-subtitle'
      sub.appendChild(richNodes(doc, menu.subtitle))
      panel.appendChild(sub)
    }
    const body = doc.createElement('div')
    body.className = 'gv-menu-body'
    const list = doc.createElement('ul')
    list.className = 'gv-list'
    list.setAttribute('role', 'menu')
    list.setAttribute('aria-labelledby', title.id)
    const detail = fillList(doc, list, this.itemSpecs(menu, ctx), menu.layout)
    body.appendChild(list)
    const aside = doc.createElement('div')
    aside.className = 'gv-aside'
    body.appendChild(aside)
    panel.appendChild(body)
    const hints = doc.createElement('p')
    hints.className = 'gv-hints'
    hints.setAttribute('aria-hidden', 'true')
    panel.appendChild(hints)
    wrap.append(overlay, panel)

    const decoration = menu.decorate?.({ doc, aside, menuSystem: this }) ?? null
    if (aside.childElementCount === 0) {
      aside.remove()
    }
    const focus = new FocusList(list, {
      onFocus: (c) => {
        decoration?.focus?.(c.dataset.itemId)
        showCellDetail(doc, detail, c)
      }
    })
    focus.bindPointer()
    const view = {
      element: wrap,
      focus,
      decoration,
      handle: (action) => {
        if (action === 'back') {
          this.navigateBack()
          return true
        }
        if (focus.handle(action)) {
          return true
        }
        if (action === 'left' && this.stack.length > 1) {
          this.navigateBack()
          return true
        }
        return false
      },
      onInputMode: (mode) => { hints.textContent = HINTS[mode] ?? '' }
    }
    this.view = view
    showLayer(wrap)
    view.onInputMode(uiRoot(doc).dataset.input)
    uiController().setView(view)
    const controls = focus.controls()
    const i = controls.findIndex(c => c.dataset.itemId === keep && c.gv.enabled !== false)
    if (i >= 0) {
      focus.focus(i)
    } else {
      focus.focusFirst()
    }
  }
}

export function registerDefaultMenus (menuSystem) {
  registerInventoryMenus(menuSystem)
  registerJoinMenu(menuSystem)
  registerQuestsMenu(menuSystem)
  registerSettingsMenu(menuSystem)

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
        chevron: true,
        action: ({ menuSystem: ms }) => {
          registerQuestsMenu(ms)
          ms.navigateTo('quests')
        }
      },
      {
        id: 'settings',
        label: 'Settings',
        submenu: 'settings'
      },
      {
        id: 'join',
        label: 'Join QR code',
        submenu: 'join'
      },
      {
        id: 'fullscreen',
        label: 'Toggle fullscreen (F)',
        action: () => toggleFullscreen()
      },
      {
        id: 'reload',
        label: 'Reload game',
        action: () => window.location.reload()
      }
    ]
  })
}
