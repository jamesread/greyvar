// "Join QR code" in the pause menu: shows a QR code another device scans to
// open the game. The server makes the code and knows its own public address
// (server join.go: /api/join-qr, /api/join-url), so every player shows the
// same, reachable address rather than whatever this browser connected to.

export const JOIN_QR_URL = '/api/join-qr'
export const JOIN_URL_URL = '/api/join-url'

/** The menu decoration: the code on a white card, with the address under it. */
export function createJoinCard ({ doc, aside }) {
  const card = doc.createElement('figure')
  card.className = 'gv-card gv-frame'
  card.style.margin = '0'
  const img = doc.createElement('img')
  img.className = 'gv-qr'
  img.alt = 'QR code to join this game'
  // A fresh code each time the menu opens (the server's address can change).
  img.src = `${JOIN_QR_URL}?t=${Date.now()}`
  const caption = doc.createElement('figcaption')
  caption.className = 'gv-card-caption'
  caption.textContent = 'Making the code...'
  img.addEventListener('load', () => { if (caption.textContent === 'Making the code...') caption.textContent = '' })
  img.addEventListener('error', () => { caption.textContent = 'Could not make the code' })
  card.append(img, caption)
  aside.appendChild(card)

  globalThis.fetch?.(JOIN_URL_URL, { cache: 'no-store' })
    .then((r) => r.json())
    .then((body) => {
      if (body?.url) {
        caption.textContent = body.url
        img.alt = `QR code to join this game at ${body.url}`
      }
    })
    .catch(() => {})
  return {}
}

export function registerJoinMenu (menuSystem) {
  menuSystem.registerMenu({
    id: 'join',
    title: 'Join QR code',
    subtitle: 'Scan to join this game on another device',
    items: [{ id: 'back', label: 'Back', action: ({ menuSystem: ms }) => ms.navigateBack() }],
    decorate: createJoinCard
  })
}
