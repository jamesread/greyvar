// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'

vi.mock('phaser', () => ({ default: { GameObjects: { Container: class {} } } }))
vi.mock('./inventoryMenus.js', () => ({ registerInventoryMenus: () => {}, openInventoryMenu: () => {}, openCraftingMenu: () => {} }))
const { default: MenuSystem } = await import('./MenuSystem.js')

const key = (code, extra = {}) => {
  const ev = new window.KeyboardEvent('keydown', { code, key: code, bubbles: true, cancelable: true, ...extra })
  window.dispatchEvent(ev)
  return ev
}

function menus () {
  const ms = new MenuSystem({ scene: { getScene: () => null } }, document)
  const chosen = []
  ms.registerMenu({
    id: 'main',
    title: 'Menu',
    items: [
      { id: 'a', label: 'Alpha', action: () => chosen.push('a') },
      { id: 'off', label: 'Off', enabled: false },
      { id: 'sub', label: 'More', submenu: 'more' },
      { id: 'yn', type: 'yesno', label: 'Music', value: true, onChange: (v) => chosen.push(`music ${v}`) }
    ]
  })
  ms.registerMenu({ id: 'more', title: 'More', subtitle: 'Needs {item:planks:6}', items: [{ id: 'b', label: 'Beta', action: () => chosen.push('b') }] })
  return { ms, chosen }
}

const focused = () => document.querySelector('.gv-focused')?.textContent

describe('menu system', () => {
  beforeEach(() => { document.body.innerHTML = '' })

  it('draws a menu in the UI layer with the first item focused', () => {
    const { ms } = menus()
    ms.open('main')
    expect(ms.isOpen()).toBe(true)
    expect(document.querySelector('.gv-ui.gv-open .gv-menu-title').textContent).toBe('Menu')
    expect(focused()).toBe('Alpha')
    expect(document.querySelector('[role=dialog]').getAttribute('aria-modal')).toBe('true')
  })

  it('moves with keys, skipping nothing focusable and choosing with Enter', () => {
    const { ms, chosen } = menus()
    ms.open('main')
    key('ArrowDown')
    expect(focused()).toContain('Off') // disabled items take focus (to read why) but don't act
    key('Enter')
    expect(chosen).toEqual([])
    key('ArrowUp')
    key('Enter')
    expect(chosen).toEqual(['a'])
  })

  it('opens submenus, goes back with Escape or Left, closes at the top', () => {
    const { ms } = menus()
    ms.open('main')
    key('ArrowDown'); key('ArrowDown')
    const ev = key('Enter')
    expect(ev.defaultPrevented).toBe(true)
    expect(ms.currentMenuId()).toBe('more')
    expect(document.querySelector('.gv-menu-subtitle img, .gv-menu-subtitle .gv-amount')).not.toBeNull()
    key('ArrowLeft')
    expect(ms.currentMenuId()).toBe('main')
    const esc = key('Escape')
    expect(esc.greyvarMenuHandled).toBe(true)
    expect(ms.isOpen()).toBe(false)
    expect(document.querySelector('.gv-ui.gv-open')).toBeNull()
  })

  it('changes a yes/no with left and right, and keeps focus when redrawn', () => {
    const { ms, chosen } = menus()
    ms.open('main')
    key('ArrowUp') // wraps to the last item
    key('ArrowLeft')
    expect(chosen).toEqual(['music false'])
    ms.render()
    expect(focused()).toContain('Music')
  })

  it('takes clicks and taps, and a click outside closes', () => {
    const { ms, chosen } = menus()
    ms.open('main')
    document.querySelectorAll('.gv-item')[0].click()
    expect(chosen).toEqual(['a'])
    document.querySelector('.gv-overlay').click()
    expect(ms.isOpen()).toBe(false)
  })
})
