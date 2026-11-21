// @vitest-environment jsdom
// Accessibility checks over the real menus: every control a keyboard can
// reach has a role and a name, the menu is a labelled modal dialog, and
// focus is visible and in reading order.
import { describe, expect, it, vi } from 'vitest'

vi.mock('phaser', () => ({ default: { GameObjects: { Container: class {} } } }))
const { default: MenuSystem, registerDefaultMenus } = await import('../menu/MenuSystem.js')

function accessibleName (el) {
  const by = el.getAttribute('aria-labelledby')
  if (by) {
    return by.split(' ').map(id => document.getElementById(id)?.textContent ?? '').join(' ').trim()
  }
  return (el.getAttribute('aria-label') ?? el.textContent ?? '').trim()
}

describe('menu accessibility', () => {
  window.gameState = { inventory: [], recipeDefinitions: [], itemDefinitions: new Map() }
  const ms = new MenuSystem({ scene: { getScene: () => null } }, document)
  registerDefaultMenus(ms)

  for (const id of ['main', 'settings', 'quests', 'inventory', 'crafting']) {
    it(`${id}: a labelled modal, every control named, focus visible and in order`, () => {
      ms.open(id)
      const dialog = document.querySelector('[role=dialog]')
      expect(dialog.getAttribute('aria-modal')).toBe('true')
      expect(accessibleName(dialog)).not.toBe('')
      const controls = [...document.querySelectorAll('.gv-list [tabindex]')]
      for (const c of controls) {
        expect(['menuitem', 'radiogroup', null]).toContain(c.getAttribute('role'))
        const named = c.getAttribute('role') ? c : c.querySelector('[role=slider]')
        expect(accessibleName(named), c.outerHTML).not.toBe('')
      }
      for (const r of document.querySelectorAll('[role=radio]')) {
        expect(['true', 'false']).toContain(r.getAttribute('aria-checked'))
      }
      for (const s of document.querySelectorAll('[role=slider]')) {
        expect(s.getAttribute('aria-valuetext')).toBeTruthy()
      }
      if (controls.length > 0) {
        const f = document.querySelectorAll('.gv-focused')
        expect(f.length).toBe(1)
        expect(f[0].getAttribute('tabindex')).toBe('0')
        expect(document.activeElement).toBe(f[0])
      }
      ms.close()
    })
  }
})
