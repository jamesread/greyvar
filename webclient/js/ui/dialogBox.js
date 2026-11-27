// The NPC dialog box: a box at the bottom of the screen (at the top when the
// speaker stands in the lower part, so they stay visible) with the speaker's
// nameplate and portrait, the text revealed letter by letter, a continue
// mark between pages, and the choices once the text is shown.
//
// Choose (Enter, A, a tap) finishes the text, then turns the page; on the
// last page it picks the focused choice. Back (Esc, B) leaves. The whole
// text is announced to screen readers at once.
import { fillList, showCellDetail } from './controls.js'
import { FocusList } from './focus.js'
import { announce } from './layer.js'
import { plainText, richNodes } from './richText.js'
import { spriteCanvas } from './spriteCanvas.js'
import { uiSettings } from './settings.js'

// ms per character for each text speed (0: all at once).
export const TEXT_SPEEDS = { slow: 45, normal: 22, fast: 9, instant: 0 }
const PAGE_CHARS = 240
const TOKEN = /\{item:[A-Za-z0-9_]+(?::\d+)?(?::(?:ok|short))?\}/y

/** Text as reveal units: one character each, an item token as one. */
export function revealUnits (text) {
  const s = String(text ?? '')
  const units = []
  for (let i = 0; i < s.length;) {
    TOKEN.lastIndex = i
    const m = TOKEN.exec(s)
    if (m != null) {
      units.push(m[0])
      i += m[0].length
    } else {
      units.push(s[i])
      i++
    }
  }
  return units
}

/** Pages of at most about max characters, broken at sentences or words. */
export function splitPages (text, max = PAGE_CHARS) {
  const pages = []
  let rest = String(text ?? '').trim()
  while (plainText(rest).length > max) {
    const window = rest.slice(0, max)
    let cut = Math.max(window.lastIndexOf('. '), window.lastIndexOf('! '), window.lastIndexOf('? '), window.lastIndexOf('\n'))
    cut = cut > max / 3 ? cut + 1 : window.lastIndexOf(' ')
    if (cut <= 0) {
      cut = max
    }
    // never cut inside an item token
    const open = rest.lastIndexOf('{', cut)
    if (open > rest.lastIndexOf('}', cut)) {
      cut = open
    }
    pages.push(rest.slice(0, cut).trim())
    rest = rest.slice(cut).trim()
  }
  if (rest !== '' || pages.length === 0) {
    pages.push(rest)
  }
  return pages
}

/** Whether the speaker stands low on screen (so the box goes on top). */
export function speakerLow (entityId) {
  const scene = globalThis.window?.gameState?.gridScene
  const img = scene?.entities?.[entityId]?.img
  const cam = scene?.cameras?.main
  if (img == null || cam?.worldView == null || !(cam.height > 0)) {
    return false
  }
  const y = (img.y - cam.worldView.y) * cam.zoom
  return y / cam.height > 0.55
}

function portraitFor (doc, entityId) {
  const img = globalThis.window?.gameState?.gridScene?.entities?.[entityId]?.img
  if (img == null) {
    return null
  }
  try {
    return spriteCanvas(doc, img, 96)
  } catch {
    return null
  }
}

/**
 * Draw a dialog: menu {title (speaker), subtitle (text), dialog: {entityId}}
 * and its choices (control specs). Returns the view.
 */
export function renderDialogBox (doc, menu, specs, { back, decorate, refresh = false, focusItemId = null } = {}) {
  const settings = uiSettings()
  const speaker = menu.title ?? ''
  // refresh: the same step again after a choice (a purchase): all its text
  // at once, the choices up, on the same one, so it can be picked again.
  const pages = refresh ? [String(menu.subtitle ?? '').trim()] : splitPages(menu.subtitle ?? '')
  const entityId = menu.dialog?.entityId

  const wrap = doc.createElement('div')
  const overlay = doc.createElement('div')
  overlay.className = 'gv-overlay'
  overlay.style.background = 'transparent'
  const box = doc.createElement('section')
  box.className = `gv-frame gv-dialog ${speakerLow(entityId) ? 'gv-at-top' : 'gv-at-bottom'}`
  box.setAttribute('role', 'dialog')
  box.setAttribute('aria-modal', 'true')
  if (speaker) {
    const plate = doc.createElement('h2')
    plate.className = 'gv-nameplate'
    plate.id = 'gv-dialog-speaker'
    plate.style.margin = '0'
    plate.style.fontSize = 'inherit'
    plate.appendChild(richNodes(doc, speaker))
    box.appendChild(plate)
    box.setAttribute('aria-labelledby', plate.id)
  } else {
    box.setAttribute('aria-label', 'Message')
  }
  const portrait = entityId ? portraitFor(doc, entityId) : null
  if (portrait != null) {
    portrait.classList.add('gv-portrait')
    portrait.setAttribute('aria-hidden', 'true')
    box.appendChild(portrait)
  }
  const main = doc.createElement('div')
  main.className = 'gv-dialog-main'
  const text = doc.createElement('p')
  text.className = 'gv-dialog-text'
  text.id = 'gv-dialog-text'
  box.setAttribute('aria-describedby', text.id)
  const list = doc.createElement('ul')
  list.className = 'gv-list'
  list.setAttribute('role', 'menu')
  if (speaker) {
    list.setAttribute('aria-labelledby', 'gv-dialog-speaker')
  }
  // Grids (crafting at a station): the detail line shows what the focused
  // cell needs.
  const detail = fillList(doc, list, specs, menu.layout)
  const more = doc.createElement('span')
  more.className = 'gv-continue'
  more.setAttribute('aria-hidden', 'true')
  more.textContent = '▼'
  main.append(text, list, more)
  box.appendChild(main)
  const aside = doc.createElement('div')
  aside.className = 'gv-aside'
  box.appendChild(aside)
  wrap.append(overlay, box)
  // A shop: the rift coins the player can spend, top left, as an item token.
  if (menu.coins != null) {
    const coins = doc.createElement('div')
    coins.className = 'gv-frame gv-coins'
    coins.setAttribute('role', 'status')
    coins.setAttribute('aria-label', `${menu.coins} rift coins`)
    coins.appendChild(richNodes(doc, `{item:rift_coin:${menu.coins}}`))
    wrap.appendChild(coins)
  }

  const decoration = decorate?.({ doc, aside, menuSystem: null }) ?? null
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

  let page = 0
  let shown = 0
  let units = []
  let timer = null
  const speed = TEXT_SPEEDS[settings.textSpeed] ?? TEXT_SPEEDS.normal
  const instant = speed === 0 || settings.reducedMotion || refresh

  const lastPage = () => page >= pages.length - 1
  const revealing = () => shown < units.length

  const drawText = () => {
    text.replaceChildren(richNodes(doc, units.slice(0, shown).join('')))
    const done = !revealing()
    const choices = done && lastPage()
    list.style.display = choices ? '' : 'none'
    more.style.visibility = done && !lastPage() ? 'visible' : 'hidden'
    if (choices && focus.index < 0) {
      const again = focusItemId != null ? focus.controls().findIndex((c) => c.dataset.itemId === focusItemId) : -1
      if (again >= 0) {
        focus.focus(again)
      } else {
        focus.focusFirst()
      }
    }
  }
  const stop = () => {
    if (timer != null) {
      globalThis.clearInterval(timer)
      timer = null
    }
  }
  const finish = () => {
    stop()
    shown = units.length
    drawText()
  }
  const showPage = (n) => {
    page = n
    units = revealUnits(pages[n])
    shown = instant ? units.length : 0
    announce((n === 0 && speaker && !refresh ? `${plainText(speaker)}: ` : '') + plainText(pages[n]))
    drawText()
    stop()
    if (!instant && units.length > 0) {
      timer = globalThis.setInterval(() => {
        shown++
        drawText()
        if (!revealing()) {
          stop()
        }
      }, speed)
    }
  }
  const advance = () => {
    if (revealing()) {
      finish()
      return true
    }
    if (!lastPage()) {
      showPage(page + 1)
      return true
    }
    return false
  }
  // A tap anywhere (not on a choice) moves the text on.
  overlay.addEventListener('click', () => advance())
  text.addEventListener('click', () => advance())
  more.addEventListener('click', () => advance())

  const view = {
    element: wrap,
    focus,
    decoration,
    handle (action) {
      if (action === 'back') {
        back?.()
        return true
      }
      if (action === 'choose' && advance()) {
        return true
      }
      if (revealing() || !lastPage()) {
        return true // choices aren't shown yet
      }
      return focus.handle(action)
    },
    destroy: stop,
    // for tests
    state: () => ({ page, pages: pages.length, revealing: revealing() })
  }
  showPage(0)
  return view
}
