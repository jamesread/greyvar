// Focus for a view (a menu or a dialog): one focused control at a time,
// moved by up/down (or Tab), shown with a ring, and kept in view. The
// focused control also has DOM focus so screen readers follow it.

export class FocusList {
  constructor (container, { onFocus } = {}) {
    this.container = container
    this.onFocus = onFocus
    this.index = -1
  }

  controls () {
    return [...this.container.querySelectorAll('[tabindex]')].filter(e => e.gv?.focusable)
  }

  current () {
    return this.controls()[this.index] ?? null
  }

  /** Focus the i-th control; domFocus moves the browser's focus too. */
  focus (i, { domFocus = true, scroll = true } = {}) {
    const list = this.controls()
    if (list.length === 0) {
      this.index = -1
      return null
    }
    this.index = Math.max(0, Math.min(i, list.length - 1))
    list.forEach((c, j) => {
      c.classList.toggle('gv-focused', j === this.index)
      c.setAttribute('tabindex', j === this.index ? '0' : '-1')
    })
    const c = list[this.index]
    if (scroll) {
      c.scrollIntoView?.({ block: 'nearest' })
    }
    if (domFocus) {
      c.focus?.({ preventScroll: true })
    }
    this.onFocus?.(c)
    return c
  }

  focusControl (c, opts) {
    const i = this.controls().indexOf(c)
    if (i >= 0 && i !== this.index) {
      this.focus(i, opts)
    }
  }

  /** The first enabled control (or the first). */
  focusFirst () {
    const list = this.controls()
    const i = list.findIndex(c => c.gv.enabled !== false)
    return this.focus(i < 0 ? 0 : i)
  }

  move (delta) {
    const list = this.controls()
    if (list.length === 0) {
      // Nothing to focus (a page of text): scroll instead.
      this.container.scrollBy?.({ top: delta * 48 })
      return
    }
    const from = this.index < 0 ? (delta > 0 ? -1 : 0) : this.index
    this.focus((from + delta + list.length) % list.length)
  }

  /** Handle a navigation action; true if used. */
  handle (action) {
    // A control can move focus itself (a grid cell: left, right, up, down).
    const target = this.current()?.gv.nav?.(action)
    if (target === this.current()) {
      return true
    }
    if (target != null) {
      this.focusControl(target)
      return true
    }
    if (action === 'up' || action === 'prev') {
      this.move(-1)
      return true
    }
    if (action === 'down' || action === 'next') {
      this.move(1)
      return true
    }
    return this.current()?.gv.action(action) ?? false
  }

  /** Mouse hover focuses; a click focuses too (touch shows no ring). */
  bindPointer () {
    this.container.addEventListener('pointermove', (ev) => {
      if (ev.pointerType !== 'mouse') {
        return
      }
      const c = ev.target.closest?.('[tabindex]')
      // Hover never scrolls: a scroll moves the list under a still mouse,
      // which hovers something else, which would scroll again.
      if (c?.gv?.focusable) {
        this.focusControl(c, { domFocus: false, scroll: false })
      }
    })
    this.container.addEventListener('click', (ev) => {
      const c = ev.target.closest?.('[tabindex]')
      if (c?.gv?.focusable) {
        this.focusControl(c, { domFocus: false })
      }
    }, true)
  }
}
