// The UI layer: one HTML element over the game canvas that menus and NPC
// dialogs draw into (ui.css, tokens.js). Hidden, it takes no input; shown,
// it covers the game and takes every pointer and key.
import { applyTokens } from './tokens.js'

let root = null

/** The layer's root element (made on first use). */
export function uiRoot (doc = globalThis.document) {
  if (root != null && root.ownerDocument === doc && doc.body.contains(root)) {
    return root
  }
  root = doc.createElement('div')
  root.className = 'gv-ui'
  root.id = 'gv-ui'
  root.dataset.input = 'mouse'
  // An announcer for screen readers (dialog text, results of actions).
  const live = doc.createElement('div')
  live.className = 'gv-sr-only'
  live.setAttribute('aria-live', 'polite')
  live.id = 'gv-live'
  root.appendChild(live)
  doc.body.appendChild(root)
  applyTokens(root)
  return root
}

/** Show the layer with content (replacing what it showed). */
export function showLayer (content) {
  const el = uiRoot(content.ownerDocument)
  for (const child of [...el.children]) {
    if (child.id !== 'gv-live') {
      child.remove()
    }
  }
  el.appendChild(content)
  el.classList.add('gv-open')
  return el
}

export function hideLayer () {
  if (root == null) {
    return
  }
  for (const child of [...root.children]) {
    if (child.id !== 'gv-live') {
      child.remove()
    }
  }
  root.classList.remove('gv-open')
}

export function layerOpen () {
  return root != null && root.classList.contains('gv-open')
}

/** Say something to screen-reader users (polite). */
export function announce (text) {
  const live = uiRoot().querySelector('#gv-live')
  if (live != null) {
    live.textContent = ''
    // A new node each time so the same text is announced again.
    globalThis.setTimeout?.(() => { live.textContent = text }, 30)
  }
}
