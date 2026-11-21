// "Join QR code" in the pause menu: shows a QR code another device scans to
// open the game. The server makes the code and knows its own public address
// (server join.go: /api/join-qr, /api/join-url), so every player shows the
// same, reachable address rather than whatever this browser connected to.
import { MENU_THEME } from './MenuTheme.js'

export const JOIN_QR_URL = '/api/join-qr'
export const JOIN_URL_URL = '/api/join-url'
const TEXTURE_KEY = 'join-qr'

const GAP = 16
const PAD = 12
const URL_H = 22
const MAX_QR = 280
const MIN_QR = 96

/**
 * Where the QR card goes: below the menu panel, else beside it, at the
 * largest size (up to MAX_QR) that fits on screen. null if it can't fit.
 */
export function joinCardLayout ({ panelX, panelY, panelW, panelH, width, height }) {
  const extra = PAD * 2
  // Below the panel.
  const belowRoom = Math.min(width - 16 - extra, height - (panelY + panelH + GAP) - 8 - extra - URL_H)
  // Beside it (right, then left), top-aligned with the panel.
  const sideRoom = Math.min(Math.max(width - (panelX + panelW + GAP) - 8, panelX - GAP - 8) - extra, height - panelY - 8 - extra - URL_H)
  const below = Math.min(MAX_QR, Math.floor(belowRoom))
  const side = Math.min(MAX_QR, Math.floor(sideRoom))
  if (Math.max(below, side) < MIN_QR) {
    return null
  }
  if (below >= side || below >= MAX_QR) {
    const w = below + extra
    return { x: Math.round((width - w) / 2), y: panelY + panelH + GAP, qr: below }
  }
  const w = side + extra
  const right = panelX + panelW + GAP
  const x = right + w <= width - 8 ? right : panelX - GAP - w
  return { x: Math.round(x), y: panelY, qr: side }
}

/** The menu decoration: the code on a white card, with the address under it. */
export function createJoinCard ({ scene, root }) {
  const card = scene.add.rectangle(0, 0, 10, 10, 0xffffff, 1).setOrigin(0)
    .setStrokeStyle(2, MENU_THEME.panelBorder, 1)
  const status = scene.add.text(0, 0, 'Making the code...', {
    fontFamily: MENU_THEME.fontFamily, fontSize: '14px', color: '#333333'
  }).setOrigin(0.5)
  const url = scene.add.text(0, 0, '', {
    fontFamily: MENU_THEME.fontFamily, fontSize: '13px', color: MENU_THEME.subtitle
  }).setOrigin(0.5, 0)
  root.add([card, status, url])
  let image = null
  let last = null

  const place = () => {
    if (last == null) {
      return
    }
    const at = joinCardLayout(last)
    const visible = at != null
    for (const o of [card, url, image]) {
      o?.setVisible(visible)
    }
    status.setVisible(visible && image == null)
    if (!visible) {
      return
    }
    card.setPosition(at.x, at.y).setSize(at.qr + PAD * 2, at.qr + PAD * 2)
    status.setPosition(at.x + PAD + at.qr / 2, at.y + PAD + at.qr / 2)
    url.setPosition(at.x + PAD + at.qr / 2, at.y + at.qr + PAD * 2 + 4)
    url.setWordWrapWidth(Math.max(at.qr + PAD * 2, 200))
    image?.setPosition(at.x + PAD, at.y + PAD).setDisplaySize(at.qr, at.qr)
  }

  // A fresh code each time the menu opens (the server's address can change).
  if (scene.textures.exists(TEXTURE_KEY)) {
    scene.textures.remove(TEXTURE_KEY)
  }
  // Absolute: the scenes' loaders prefix relative URLs with /res/.
  scene.load.image(TEXTURE_KEY, `${globalThis.location?.origin ?? ''}${JOIN_QR_URL}?t=${Date.now()}`)
  scene.load.once(`filecomplete-image-${TEXTURE_KEY}`, () => {
    if (!card.active) {
      return // the menu closed meanwhile
    }
    image = scene.add.image(0, 0, TEXTURE_KEY).setOrigin(0)
    root.add(image)
    status.setVisible(false)
    place()
  })
  scene.load.once('loaderror', () => {
    if (card.active) {
      status.setText('Could not make the code')
    }
  })
  scene.load.start()

  globalThis.fetch?.(JOIN_URL_URL, { cache: 'no-store' })
    .then((r) => r.json())
    .then((body) => {
      if (url.active && body?.url) {
        url.setText(body.url)
        place()
      }
    })
    .catch(() => {})

  return {
    layout (rect) {
      last = rect
      place()
    }
  }
}

export function registerJoinMenu (menuSystem) {
  menuSystem.registerMenu({
    id: 'join',
    title: 'Join QR code',
    subtitle: 'Scan to join this game on another device',
    items: [],
    decorate: createJoinCard
  })
}
