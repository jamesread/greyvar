// The UI's controls: list items (buttons), radio groups (one of several,
// e.g. yes/no), sliders, text and headings. Each is a DOM element with a
// `gv` handle the view uses for focus and navigation:
//   gv.focusable   can it take focus
//   gv.action(a)   handle a navigation action ('left', 'choose', ...); true if used
// Keyboard, gamepad, mouse and touch all arrive as these actions or clicks.
import { richNodes } from './richText.js'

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

/** A control for a menu item spec ({type, ...}; no type: a list item). */
export function controlFor (doc, spec) {
  switch (spec.type) {
    case 'radio': return radioGroup(doc, spec)
    case 'yesno': return yesNo(doc, spec)
    case 'slider': return slider(doc, spec)
    case 'text': return textBlock(doc, spec)
    case 'heading': return heading(doc, spec)
    default: return listItem(doc, spec)
  }
}
