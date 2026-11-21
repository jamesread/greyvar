// A random id this browser keeps (localStorage) and sends when connecting
// (?pid=), so the server can give back the same player: inventory, banked
// coins, rift progress and notice-board requests (server players.go).
// Without storage (private windows) it is fresh every time: a guest.

const KEY = 'greyvar.playerId'

function randomId () {
  if (globalThis.crypto?.randomUUID) {
    return globalThis.crypto.randomUUID()
  }
  return Array.from({ length: 4 }, () => Math.random().toString(36).slice(2, 10)).join('-')
}

/** This browser's player id, made on first use. */
export function playerId (storage = globalThis.localStorage) {
  try {
    let id = storage?.getItem(KEY)
    if (!id || !/^[A-Za-z0-9-]{8,64}$/.test(id)) {
      id = randomId()
      storage?.setItem(KEY, id)
    }
    return id
  } catch {
    return randomId()
  }
}
