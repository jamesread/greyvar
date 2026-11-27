// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { renderDialogBox, revealUnits, splitPages } from './dialogBox.js'
import { resetUiSettingsCache, setUiSettings } from './settings.js'

const specs = (picked) => [
  { id: 'option-0', label: 'Yes', onChoose: () => picked.push('yes') },
  { id: 'option-1', label: 'No', onChoose: () => picked.push('no') }
]

describe('dialog text', () => {
  it('reveals item tokens whole', () => {
    expect(revealUnits('ab{item:planks:6}c')).toEqual(['a', 'b', '{item:planks:6}', 'c'])
  })

  it('splits long text into pages at sentences, never inside a token', () => {
    const long = 'One. '.repeat(80)
    const pages = splitPages(long, 100)
    expect(pages.length).toBeGreaterThan(3)
    expect(pages.every(p => p.length <= 100 && p.endsWith('.'))).toBe(true)
    const tok = splitPages('x'.repeat(95) + ' {item:planks:6} more', 100)
    expect(tok[1].startsWith('{item:planks:6}')).toBe(true)
    expect(splitPages('Hi')).toEqual(['Hi'])
  })
})

describe('dialog box', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    window.localStorage.clear()
    resetUiSettingsCache()
    document.body.innerHTML = ''
  })
  afterEach(() => vi.useRealTimers())

  const open = (text, picked, back = () => {}) => {
    const view = renderDialogBox(document, { title: 'Herman', subtitle: text, dialog: { entityId: 0 } }, specs(picked), { back })
    document.body.appendChild(view.element)
    return view
  }

  it('shows a shop\'s coins in the top left, and nothing for a talk', () => {
    const shop = renderDialogBox(document, { title: 'Bill', subtitle: 'Tree seeds?', coins: 12, dialog: { entityId: 0 } }, specs([]))
    document.body.appendChild(shop.element)
    const badge = document.querySelector('.gv-coins')
    expect(badge?.getAttribute('aria-label')).toBe('12 rift coins')
    expect(badge.textContent).toContain('12')
    document.body.innerHTML = ''
    const talk = renderDialogBox(document, { title: 'Bill', subtitle: 'Morning!', coins: null, dialog: { entityId: 0 } }, specs([]))
    document.body.appendChild(talk.element)
    expect(document.querySelector('.gv-coins')).toBeNull()
  })

  it('refreshed after a purchase: the result at once, choices up, on the one just picked', () => {
    const picked = []
    const long = '(Made 3 Planks.) ' + 'Uses what you carry first, then the depot. '.repeat(8)
    const view = renderDialogBox(document, { title: 'Workbench', subtitle: long, dialog: { entityId: 0 } }, specs(picked),
      { refresh: true, focusItemId: 'option-1' })
    document.body.appendChild(view.element)
    expect(document.querySelector('.gv-dialog-text').textContent).toBe(long.trim())
    expect(document.querySelector('.gv-list').style.display).toBe('')
    expect(view.state().pages).toBe(1)
    view.handle('choose') // straight to buying again
    view.handle('choose')
    expect(picked).toEqual(['no', 'no'])
  })

  it('reveals the text, then shows the choices; choose skips the reveal', () => {
    const picked = []
    const view = open('Hello there, friend.', picked)
    const text = document.querySelector('.gv-dialog-text')
    expect(document.querySelector('.gv-nameplate').textContent).toBe('Herman')
    expect(text.textContent).toBe('')
    expect(document.querySelector('.gv-list').style.display).toBe('none')
    vi.advanceTimersByTime(22 * 5)
    expect(text.textContent).toBe('Hello')
    view.handle('down') // ignored while the text runs
    view.handle('choose') // skip
    expect(text.textContent).toBe('Hello there, friend.')
    expect(document.querySelector('.gv-list').style.display).toBe('')
    expect(picked).toEqual([])
    view.handle('down')
    view.handle('choose')
    expect(picked).toEqual(['no'])
  })

  it('pages long text with a continue mark; instant text and back', () => {
    setUiSettings({ textSpeed: 'instant' })
    const picked = []
    let left = 0
    const view = open('First. '.repeat(60), picked, () => left++)
    expect(view.state()).toMatchObject({ page: 0, revealing: false })
    expect(view.state().pages).toBeGreaterThan(1)
    expect(document.querySelector('.gv-continue').style.visibility).toBe('visible')
    while (view.state().page < view.state().pages - 1) {
      view.handle('choose')
    }
    expect(document.querySelector('.gv-continue').style.visibility).toBe('hidden')
    view.handle('choose')
    expect(picked).toEqual(['yes'])
    view.handle('back')
    expect(left).toBe(1)
  })
})
