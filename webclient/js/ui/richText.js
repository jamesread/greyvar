// Text with item amounts: the server (and scripts) write {item:<id>:<n>} or
// {item:<id>} into dialog and menu text; the UI shows "6x" and the item's
// icon, with the item's name for screen readers and as a tooltip.

const TOKEN = /\{item:([A-Za-z0-9_]+)(?::(\d+))?\}/g

/** The item's name and icon URL ({title, icon}); unknown items: their id. */
export function itemInfo (id) {
  const def = globalThis.window?.gameState?.itemDefinitions?.get?.(id)
  return {
    title: def?.title || id.replace(/_/g, ' '),
    icon: def?.icon ? `/res/${def.icon}` : ''
  }
}

/** Plain text for text with tokens: "6 planks" (for HUD lines, labels). */
export function plainText (text, info = itemInfo) {
  return String(text ?? '').replace(TOKEN, (_m, id, n) => {
    const { title } = info(id)
    return n != null ? `${n} ${title}` : title
  })
}

/** The text as DOM nodes, tokens as "Nx" + icon. */
export function richNodes (doc, text, info = itemInfo) {
  const frag = doc.createDocumentFragment()
  const s = String(text ?? '')
  let at = 0
  for (const m of s.matchAll(TOKEN)) {
    if (m.index > at) {
      frag.appendChild(doc.createTextNode(s.slice(at, m.index)))
    }
    frag.appendChild(amountNode(doc, m[1], m[2] != null ? Number(m[2]) : null, info))
    at = m.index + m[0].length
  }
  if (at < s.length) {
    frag.appendChild(doc.createTextNode(s.slice(at)))
  }
  return frag
}

/** One amount: "6x" + icon (or the name if there is no icon). */
export function amountNode (doc, id, n, info = itemInfo) {
  const { title, icon } = info(id)
  const span = doc.createElement('span')
  span.className = 'gv-amount'
  span.title = n != null ? `${n} ${title}` : title
  if (!icon) {
    span.textContent = n != null ? `${n}x ${title}` : title
    return span
  }
  if (n != null) {
    // Screen readers read the icon's alt, "6 planks", not "6x".
    const count = doc.createElement('span')
    count.textContent = `${n}x`
    count.setAttribute('aria-hidden', 'true')
    span.appendChild(count)
  }
  const img = doc.createElement('img')
  img.className = 'gv-icon'
  img.src = icon
  img.alt = n != null ? `${n} ${title}` : title
  img.draggable = false
  span.appendChild(img)
  return span
}
