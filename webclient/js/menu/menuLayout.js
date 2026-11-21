// Menu panel layout (pure, so it can be tested): the panel's size and
// place, each row's height and position, and scrolling when the rows don't
// fit on screen (phones, especially in landscape). The header (title and
// subtitle) stays put; the rows scroll under it. Rows only partly inside the
// visible area are hidden, so nothing spills out of the panel.

export const MENU_PAD = 28
export const MENU_ROW_MIN = 40
export const MENU_MARGIN = 8

/** The panel's width: wider on wide screens, so less text wraps. */
export function menuPanelWidth (width) {
  return Math.max(200, Math.min(520, width - 48))
}

/** A row's height for its (wrapped) label. */
export function menuRowHeight (labelHeight) {
  return Math.max(MENU_ROW_MIN, Math.ceil(labelHeight) + 12)
}

export function clampScroll (scroll, maxScroll) {
  return Math.max(0, Math.min(scroll, maxScroll))
}

/**
 * @param {{width:number, height:number, headerH:number, rowHeights:number[], scroll?:number}} o
 */
export function layoutMenu ({ width, height, headerH, rowHeights, scroll = 0 }) {
  const panelW = menuPanelWidth(width)
  const contentH = rowHeights.reduce((a, h) => a + h, 0)
  const fullH = MENU_PAD * 2 + headerH + contentH
  const minH = MENU_PAD * 2 + headerH + Math.min(contentH, MENU_ROW_MIN)
  const maxH = Math.max(minH, height - 2 * MENU_MARGIN)
  const panelH = Math.min(fullH, maxH)
  const viewH = panelH - MENU_PAD * 2 - headerH
  const maxScroll = Math.max(0, contentH - viewH)
  const s = clampScroll(scroll, maxScroll)
  const panelX = (width - panelW) / 2
  const panelY = Math.max(MENU_MARGIN, (height - panelH) / 2)
  const viewTop = panelY + MENU_PAD + headerH

  let offset = 0
  const rows = rowHeights.map((h) => {
    const top = offset - s
    offset += h
    return { y: viewTop + top, h, offset: offset - h, visible: top >= -0.5 && top + h <= viewH + 0.5 }
  })
  return { panelX, panelY, panelW, panelH, viewTop, viewH, scroll: s, maxScroll, rows, canUp: s > 0.5, canDown: s < maxScroll - 0.5 }
}

/** The scroll that brings row i fully into view (or keeps the current one). */
export function scrollToShow (scroll, rowHeights, i, viewH) {
  let top = 0
  for (let k = 0; k < i; k++) {
    top += rowHeights[k]
  }
  const h = rowHeights[i] ?? 0
  if (top < scroll) {
    return top
  }
  if (top + h > scroll + viewH) {
    return top + h - viewH
  }
  return scroll
}
