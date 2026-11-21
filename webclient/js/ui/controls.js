// The UI's controls: list items (buttons), radio groups (one of several,
// e.g. yes/no), sliders, text and headings. Each is a DOM element with a
// `gv` handle the view uses for focus and navigation:
//   gv.focusable   can it take focus
//   gv.action(a)   handle a navigation action ('left', 'choose', ...); true if used
// Keyboard, gamepad, mouse and touch all arrive as these actions or clicks.
import { itemInfo, plainText, richNodes } from './richText.js'

function el (doc, tag, cls, attrs = {}) {
  const e = doc.createElement(tag)
  if (cls) {
    e.className = cls
  }
  for (const [k, v] of Object.entries(attrs)) {
    e.setAttribute(k, v)
  }
  return e
}

let nextId = 1
const uid = (p) => `gv-${p}-${nextId++}`

/**
 * A list item: label (rich text), optional detail line, disabled with an
 * optional reason. choose() runs onChoose.
 */
export function listItem (doc, { label, detail, enabled = true, reason, onChoose, chevron = false, role = 'menuitem' }) {
  const e = el(doc, 'li', 'gv-item', { role, tabindex: '-1' })
  const body = el(doc, 'span', 'gv-item-body')
  body.appendChild(richNodes(doc, label))
  const extra = detail ?? (!enabled ? reason : null)
  if (extra) {
    const d = el(doc, 'span', 'gv-item-detail')
    d.appendChild(richNodes(doc, extra))
    body.appendChild(d)
  }
  e.appendChild(body)
  if (chevron) {
    e.appendChild(el(doc, 'span', 'gv-chevron', { 'aria-hidden': 'true' })).textContent = '▸'
  }
  if (!enabled) {
    e.setAttribute('aria-disabled', 'true')
  }
  const choose = () => {
    if (enabled) {
      onChoose?.()
    }
  }
  e.addEventListener('click', choose)
  e.gv = {
    focusable: true,
    enabled,
    action (a) {
      if (a === 'choose' || a === 'right') {
        if (!enabled) {
          return a === 'choose'
        }
        choose()
        return true
      }
      return false
    }
  }
  return e
}

/**
 * A radio group: a label and segmented options, one chosen. Left/right
 * change it, choose moves to the next. Used for yes/no in place of a
 * checkbox (yesNo below).
 */
export function radioGroup (doc, { label, options, value, onChange }) {
  const e = el(doc, 'li', 'gv-item gv-radio', { role: 'radiogroup', tabindex: '-1' })
  const labelId = uid('radio')
  const lab = el(doc, 'span', 'gv-radio-label', { id: labelId })
  lab.appendChild(richNodes(doc, label))
  e.setAttribute('aria-labelledby', labelId)
  const segs = el(doc, 'span', 'gv-segments')
  e.append(lab, segs)
  let current = value
  const buttons = options.map((o) => {
    const b = el(doc, 'span', 'gv-segment', { role: 'radio', 'aria-checked': String(o.value === current) })
    b.textContent = o.label
    b.addEventListener('click', (ev) => {
      ev.stopPropagation()
      set(o.value)
    })
    segs.appendChild(b)
    return b
  })
  const set = (v) => {
    if (v === current) {
      return
    }
    current = v
    options.forEach((o, i) => buttons[i].setAttribute('aria-checked', String(o.value === v)))
    onChange?.(v)
  }
  const step = (d) => {
    const i = options.findIndex(o => o.value === current)
    const n = Math.max(0, Math.min(options.length - 1, (i < 0 ? 0 : i) + d))
    set(options[n].value)
  }
  e.gv = {
    focusable: true,
    enabled: true,
    get value () { return current },
    set,
    action (a) {
      if (a === 'left') { step(-1); return true }
      if (a === 'right') { step(1); return true }
      if (a === 'choose') {
        const i = options.findIndex(o => o.value === current)
        set(options[(i + 1) % options.length].value)
        return true
      }
      return false
    }
  }
  return e
}

/** A yes/no choice (a two-option radio group). */
export function yesNo (doc, { label, value, onChange, yes = 'On', no = 'Off' }) {
  return radioGroup(doc, {
    label,
    options: [{ value: false, label: no }, { value: true, label: yes }],
    value: Boolean(value),
    onChange
  })
}

/**
 * A slider: a label, a track you drag or tap, and the value as text.
 * Left/right step it.
 */
export function slider (doc, { label, min = 0, max = 100, step = 1, value = min, format = (v) => String(v), onChange }) {
  const e = el(doc, 'li', 'gv-item gv-slider', { tabindex: '-1' })
  const labelId = uid('slider')
  const lab = el(doc, 'span', 'gv-slider-label', { id: labelId })
  lab.textContent = label
  const track = el(doc, 'span', 'gv-slider-track', {
    role: 'slider', 'aria-labelledby': labelId, 'aria-valuemin': String(min), 'aria-valuemax': String(max)
  })
  const fill = el(doc, 'span', 'gv-slider-fill')
  const thumb = el(doc, 'span', 'gv-slider-thumb', { 'aria-hidden': 'true' })
  track.append(fill, thumb)
  const out = el(doc, 'span', 'gv-slider-value', { 'aria-hidden': 'true' })
  e.append(lab, track, out)
  let current = value
  const draw = () => {
    const f = max > min ? (current - min) / (max - min) : 0
    fill.style.width = `${f * 100}%`
    thumb.style.left = `${f * 100}%`
    out.textContent = format(current)
    track.setAttribute('aria-valuenow', String(current))
    track.setAttribute('aria-valuetext', format(current))
  }
  const set = (v) => {
    const snapped = Math.round((Math.max(min, Math.min(max, v)) - min) / step) * step + min
    const next = Number(snapped.toFixed(6))
    if (next !== current) {
      current = next
      draw()
      onChange?.(current)
    }
  }
  const fromPointer = (ev) => {
    const r = track.getBoundingClientRect()
    if (r.width > 0) {
      set(min + (ev.clientX - r.left) / r.width * (max - min))
    }
  }
  track.addEventListener('pointerdown', (ev) => {
    ev.stopPropagation()
    track.setPointerCapture?.(ev.pointerId)
    fromPointer(ev)
    const move = (m) => fromPointer(m)
    const up = () => {
      track.removeEventListener('pointermove', move)
      track.removeEventListener('pointerup', up)
      track.removeEventListener('pointercancel', up)
    }
    track.addEventListener('pointermove', move)
    track.addEventListener('pointerup', up)
    track.addEventListener('pointercancel', up)
  })
  track.addEventListener('click', (ev) => ev.stopPropagation())
  draw()
  e.gv = {
    focusable: true,
    enabled: true,
    get value () { return current },
    set,
    action (a) {
      if (a === 'left') { set(current - step); return true }
      if (a === 'right') { set(current + step); return true }
      return a === 'choose'
    }
  }
  return e
}

/** Readable static text (never greyed out). */
export function textBlock (doc, { text }) {
  const e = el(doc, 'li', 'gv-text', { role: 'none' })
  e.appendChild(richNodes(doc, text))
  e.gv = { focusable: false, action: () => false }
  return e
}

export function heading (doc, { text }) {
  const e = el(doc, 'li', 'gv-heading', { role: 'heading', 'aria-level': '3' })
  e.textContent = text
  e.gv = { focusable: false, action: () => false }
  return e
}

// Item grids (crafting): GRID_COLUMNS cells a row.
export const GRID_COLUMNS = 5

/**
 * A grid cell: an item's icon (what choosing it makes), its count, and its
 * status: green with a tick when it can be made, red with a cross when
 * not. label (rich text) is its detail: what it needs. Choose (Enter, A,
 * click) picks it; on touch the first tap only selects it (showing what it
 * needs) and a second tap picks it.
 */
export function itemCell (doc, { item, count = 1, status, label = '', enabled = true, onChoose }) {
  const cls = status === 'ok' ? ' gv-cell-ok' : status === 'short' ? ' gv-cell-short' : ''
  const e = el(doc, 'li', 'gv-cell' + cls, { role: 'menuitem', tabindex: '-1' })
  const info = itemInfo(item)
  if (info.icon) {
    const img = el(doc, 'img', 'gv-cell-icon', { alt: '', 'aria-hidden': 'true', draggable: 'false' })
    img.src = info.icon
    e.appendChild(img)
  } else {
    e.appendChild(el(doc, 'span', 'gv-cell-name')).textContent = info.title
  }
  if (count > 1) {
    e.appendChild(el(doc, 'span', 'gv-cell-count', { 'aria-hidden': 'true' })).textContent = `${count}x`
  }
  if (status === 'ok' || status === 'short') {
    e.appendChild(el(doc, 'span', 'gv-cell-mark', { 'aria-hidden': 'true' })).textContent = status === 'ok' ? '\u2713' : '\u2717'
  }
  const say = { ok: ', ready to make', short: ', missing materials' }[status] ?? ''
  e.setAttribute('aria-label', plainText(label || info.title) + say)
  e.title = plainText(label || info.title)
  let wasFocused = false
  e.addEventListener('pointerdown', (ev) => {
    wasFocused = ev.pointerType !== 'touch' || e.classList.contains('gv-focused')
  })
  e.addEventListener('click', () => {
    // Touch: the first tap shows what it needs; the next one makes it.
    if (!wasFocused) {
      wasFocused = true
      return
    }
    if (enabled) {
      onChoose?.()
    }
  })
  const cells = () => [...e.parentElement.children].filter((c) => c.gv?.cell)
  e.gv = {
    focusable: true,
    enabled,
    cell: true,
    detail: label,
    status,
    action (a) {
      if (a === 'choose') {
        if (enabled) {
          onChoose?.()
        }
        return true
      }
      return false
    },
    nav (a) {
      const list = cells()
      const i = list.indexOf(e)
      const col = i % GRID_COLUMNS
      if (a === 'left') {
        return col > 0 ? list[i - 1] : e
      }
      if (a === 'right') {
        return col < GRID_COLUMNS - 1 && i + 1 < list.length ? list[i + 1] : e
      }
      if (a === 'up') {
        return i - GRID_COLUMNS >= 0 ? list[i - GRID_COLUMNS] : null
      }
      if (a === 'down') {
        if (i + GRID_COLUMNS < list.length) {
          return list[i + GRID_COLUMNS]
        }
        const lastRow = Math.floor((list.length - 1) / GRID_COLUMNS)
        if (Math.floor(i / GRID_COLUMNS) < lastRow) {
          return list[list.length - 1] // a short last row
        }
        // Below the grid (and its detail line): the first control after it.
        let next = e.closest('.gv-grid-wrap')?.nextElementSibling
        while (next != null && !next.gv?.focusable) {
          next = next.nextElementSibling
        }
        return next ?? null
      }
      return null
    }
  }
  return e
}

/**
 * Put controls for specs into a list; with layout 'grid', the item cells
 * ({type: 'cell'}) go in a grid, with a detail line under it (what the
 * focused cell needs; returned), and the rest (Leave, Back) after them.
 */
export function fillList (doc, list, specs, layout = null) {
  let grid = null
  let detail = null
  for (const spec of specs) {
    const c = controlFor(doc, spec)
    c.dataset.itemId = spec.id
    if (layout === 'grid' && spec.type === 'cell') {
      if (grid == null) {
        const wrap = el(doc, 'li', 'gv-grid-wrap', { role: 'none' })
        grid = el(doc, 'ul', 'gv-grid', { role: 'group' })
        wrap.appendChild(grid)
        list.appendChild(wrap)
        detail = el(doc, 'li', 'gv-grid-detail', { role: 'none' })
        showCellDetail(doc, detail, null)
        list.appendChild(detail)
      }
      grid.appendChild(c)
    } else {
      list.appendChild(c)
    }
  }
  return detail
}

/** Show a focused cell's detail (what it needs, and whether it can be made). */
export function showCellDetail (doc, detail, control) {
  if (detail == null) {
    return
  }
  if (!control?.gv?.cell) {
    // Keep the line (and the menu's size): say what it is for.
    const hint = el(doc, 'span', 'gv-detail-line gv-detail-status')
    hint.textContent = 'Select something to see what it needs.'
    detail.replaceChildren(hint)
    return
  }
  const what = el(doc, 'span', 'gv-detail-line')
  what.appendChild(richNodes(doc, control.gv.detail))
  const how = el(doc, 'span', 'gv-detail-line gv-detail-status')
  how.textContent = control.gv.status === 'ok'
    ? '\u2713 Ready: choose it to make it'
    : control.gv.status === 'short' ? '\u2717 Missing materials (in red)' : ''
  detail.replaceChildren(what, how)
}

/** A control for a menu item spec ({type, ...}; no type: a list item). */
export function controlFor (doc, spec) {
  switch (spec.type) {
    case 'cell': return itemCell(doc, spec)
    case 'radio': return radioGroup(doc, spec)
    case 'yesno': return yesNo(doc, spec)
    case 'slider': return slider(doc, spec)
    case 'text': return textBlock(doc, spec)
    case 'heading': return heading(doc, spec)
    default: return listItem(doc, spec)
  }
}
