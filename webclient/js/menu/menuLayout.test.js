import { describe, expect, it } from 'vitest'
import { layoutMenu, menuPanelWidth, menuRowHeight, scrollToShow, MENU_MARGIN } from './menuLayout.js'

const rows = (n, h = 40) => Array.from({ length: n }, () => h)

describe('menuLayout', () => {
  it('fits a short menu without scrolling', () => {
    const L = layoutMenu({ width: 1000, height: 700, headerH: 64, rowHeights: rows(4) })
    expect(L.maxScroll).toBe(0)
    expect(L.rows.every((r) => r.visible)).toBe(true)
    expect(L.canUp || L.canDown).toBe(false)
  })
  it('scrolls a long menu on a landscape phone, keeping the panel on screen', () => {
    const L = layoutMenu({ width: 800, height: 412, headerH: 120, rowHeights: rows(7, 56) })
    expect(L.panelY).toBeGreaterThanOrEqual(MENU_MARGIN)
    expect(L.panelY + L.panelH).toBeLessThanOrEqual(412 - MENU_MARGIN)
    expect(L.maxScroll).toBeGreaterThan(0)
    expect(L.canDown).toBe(true)
    // only rows wholly inside the visible area are shown
    for (const r of L.rows.filter((r) => r.visible)) {
      expect(r.y).toBeGreaterThanOrEqual(L.viewTop - 0.5)
      expect(r.y + r.h).toBeLessThanOrEqual(L.viewTop + L.viewH + 0.5)
    }
    const end = layoutMenu({ width: 800, height: 412, headerH: 120, rowHeights: rows(7, 56), scroll: 1e9 })
    expect(end.scroll).toBe(end.maxScroll)
    expect(end.rows[6].visible).toBe(true)
    expect(end.canUp).toBe(true)
    expect(end.canDown).toBe(false)
  })
  it('grows rows for wrapped labels and widens the panel on wide screens', () => {
    expect(menuRowHeight(20)).toBe(40)
    expect(menuRowHeight(44)).toBe(56)
    expect(menuPanelWidth(412)).toBe(364)
    expect(menuPanelWidth(1200)).toBe(520)
  })
  it('scrolls just enough to show a focused row', () => {
    const h = rows(10)
    expect(scrollToShow(0, h, 0, 120)).toBe(0)
    expect(scrollToShow(0, h, 5, 120)).toBe(6 * 40 - 120)
    expect(scrollToShow(200, h, 1, 120)).toBe(40)
  })
})
