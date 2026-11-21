// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest'
import { controlFor, fillList, listItem, radioGroup, showCellDetail, slider, yesNo } from './controls.js'
import { FocusList } from './focus.js'
import { plainText, richNodes } from './richText.js'

const info = (id) => ({ title: id === 'planks' ? 'Planks' : id, icon: id === 'planks' ? '/res/planks.png' : '' })

function listOf (...specs) {
  const ul = document.createElement('ul')
  for (const s of specs) {
    ul.appendChild(controlFor(document, s))
  }
  document.body.appendChild(ul)
  return ul
}

describe('controls', () => {
  it('list items choose on click and on choose/right; disabled ones do not', () => {
    const go = vi.fn()
    const off = vi.fn()
    const a = listItem(document, { label: 'Go', onChoose: go })
    const b = listItem(document, { label: 'Locked', enabled: false, reason: 'Needs a key', onChoose: off })
    a.click()
    a.gv.action('choose')
    a.gv.action('right')
    b.click()
    b.gv.action('choose')
    expect(go).toHaveBeenCalledTimes(3)
    expect(off).not.toHaveBeenCalled()
    expect(b.getAttribute('aria-disabled')).toBe('true')
    expect(b.textContent).toContain('Needs a key')
  })

  it('radio groups change with left/right/choose and clicks', () => {
    const seen = []
    const r = radioGroup(document, {
      label: 'Text speed',
      options: [{ value: 'slow', label: 'Slow' }, { value: 'fast', label: 'Fast' }, { value: 'instant', label: 'Instant' }],
      value: 'fast',
      onChange: (v) => seen.push(v)
    })
    r.gv.action('right')
    r.gv.action('right') // stays at the end
    r.gv.action('left')
    r.gv.action('choose') // next, wrapping
    r.querySelectorAll('[role=radio]')[0].click()
    expect(seen).toEqual(['instant', 'fast', 'instant', 'slow'])
    expect(r.getAttribute('role')).toBe('radiogroup')
    expect([...r.querySelectorAll('[role=radio]')].map(b => b.getAttribute('aria-checked'))).toEqual(['true', 'false', 'false'])
  })

  it('yes/no is a two-way radio group', () => {
    const seen = []
    const y = yesNo(document, { label: 'Reduce motion', value: false, onChange: (v) => seen.push(v) })
    y.gv.action('choose')
    y.gv.action('choose')
    expect(seen).toEqual([true, false])
  })

  it('sliders step, clamp and say their value', () => {
    const seen = []
    const s = slider(document, { label: 'Music', min: 0, max: 1, step: 0.1, value: 0.5, format: (v) => `${Math.round(v * 100)}%`, onChange: (v) => seen.push(v) })
    s.gv.action('right')
    for (let i = 0; i < 10; i++) s.gv.action('right')
    s.gv.action('left')
    expect(seen[0]).toBe(0.6)
    expect(s.gv.value).toBe(0.9)
    const track = s.querySelector('[role=slider]')
    expect(track.getAttribute('aria-valuetext')).toBe('90%')
    expect(track.getAttribute('aria-labelledby')).toBeTruthy()
  })

  it('focus skips text and headings, wraps, and sends other actions to the control', () => {
    const chosen = []
    const ul = listOf(
      { type: 'heading', text: 'Things' },
      { label: 'One', onChoose: () => chosen.push(1) },
      { type: 'text', text: 'Some words' },
      { label: 'Two', onChoose: () => chosen.push(2) }
    )
    const f = new FocusList(ul)
    expect(f.focusFirst().textContent).toBe('One')
    f.handle('down')
    expect(f.current().textContent).toBe('Two')
    expect(f.current().classList.contains('gv-focused')).toBe(true)
    expect(f.current().getAttribute('tabindex')).toBe('0')
    f.handle('down')
    expect(f.current().textContent).toBe('One')
    f.handle('choose')
    expect(chosen).toEqual([1])
    expect(f.handle('back')).toBe(false) // the view's job
  })

  it('shows item amounts as count and icon, with a spoken name', () => {
    const frag = richNodes(document, 'Needs {item:planks:6} and {item:rope:2}.', info)
    const p = document.createElement('p')
    p.appendChild(frag)
    const img = p.querySelector('img')
    expect(img.getAttribute('src')).toBe('/res/planks.png')
    expect(img.alt).toBe('6 Planks')
    expect(p.textContent).toBe('Needs 6x and 2x rope.')
    expect(plainText('Take {item:planks:6}', info)).toBe('Take 6 Planks')
  })

  it('marks requirements met (green, tick) and not met (red, cross)', () => {
    const p = document.createElement('p')
    p.appendChild(richNodes(document, '{item:planks:6:ok} {item:rope:2:short}', info))
    const [ok, short] = p.querySelectorAll('.gv-amount')
    expect(ok.classList.contains('gv-ok')).toBe(true)
    expect(ok.textContent).toContain('\u2713')
    expect(ok.querySelector('img').alt).toBe('6 Planks, enough')
    expect(short.classList.contains('gv-short')).toBe(true)
    expect(short.textContent).toContain('\u2717')
    expect(short.getAttribute('aria-label')).toBe('2 rope, missing')
    expect(plainText('{item:planks:6:ok}', info)).toBe('6 Planks')
  })

  it('lays item cells out in a grid: 2D moves, a detail line, green and red', () => {
    const made = []
    const ul = document.createElement('ul')
    const specs = Array.from({ length: 7 }, (_, i) => ({
      id: `c${i}`, type: 'cell', item: 'planks', count: i + 1, status: i % 2 ? 'short' : 'ok', label: `{item:planks:${i + 1}} needs {item:wood:2:ok}`, onChoose: () => made.push(i)
    }))
    fillList(document, ul, [...specs, { id: 'leave', label: 'Leave', onChoose: () => made.push('leave') }], 'grid')
    document.body.appendChild(ul)
    const detail = document.createElement('p')
    const f = new FocusList(ul, { onFocus: (c) => showCellDetail(document, detail, c) })
    const at = () => f.current().dataset.itemId
    f.focusFirst()
    expect(ul.querySelectorAll('.gv-grid .gv-cell').length).toBe(7)
    expect(ul.querySelector('.gv-cell').classList.contains('gv-cell-ok')).toBe(true)
    expect(ul.querySelectorAll('.gv-cell')[1].classList.contains('gv-cell-short')).toBe(true)
    expect(ul.querySelectorAll('.gv-cell')[1].getAttribute('aria-label')).toContain('missing materials')
    f.handle('right'); expect(at()).toBe('c1')
    f.handle('down'); expect(at()).toBe('c6') // the short second row
    f.handle('left'); expect(at()).toBe('c5')
    f.handle('left'); expect(at()).toBe('c5') // the grid's edge
    f.handle('up'); expect(at()).toBe('c0')
    f.handle('down'); f.handle('down'); expect(at()).toBe('leave') // below the grid
    f.handle('up')
    f.focus(2)
    expect(detail.textContent).toContain('Ready')
    f.handle('choose')
    expect(made).toEqual([2])
  })

  it('on touch, the first tap on a cell selects it and the second makes it', () => {
    const made = []
    const ul = document.createElement('ul')
    fillList(document, ul, [{ id: 'a', type: 'cell', item: 'rope', status: 'ok', onChoose: () => made.push('a') }], 'grid')
    document.body.appendChild(ul)
    const cell = ul.querySelector('.gv-cell')
    const tap = () => {
      cell.dispatchEvent(Object.assign(new window.Event('pointerdown', { bubbles: true }), { pointerType: 'touch' }))
      cell.click()
    }
    tap()
    expect(made).toEqual([])
    cell.classList.add('gv-focused')
    tap()
    expect(made).toEqual(['a'])
  })
})
