// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest'
import { applyUiSettings, resetUiSettingsCache, setUiSettings, uiSettings } from './settings.js'

describe('UI settings', () => {
  beforeEach(() => {
    window.localStorage.clear()
    resetUiSettingsCache()
    document.body.innerHTML = ''
  })

  it('saves, reloads and applies settings', () => {
    expect(uiSettings().textScale).toBe(1)
    setUiSettings({ textScale: 1.5, highContrast: true, reducedMotion: true, font: 'plain' })
    resetUiSettingsCache()
    const s = uiSettings()
    expect(s.textScale).toBe(1.5)
    applyUiSettings()
    const root = document.getElementById('gv-ui')
    expect(root.style.getPropertyValue('--gv-text-scale')).toBe('1.5')
    expect(root.style.getPropertyValue('--gv-panel')).toBe('#000000')
    expect(root.style.getPropertyValue('--gv-font')).toContain('system-ui')
    expect(root.dataset.motion).toBe('reduced')
  })

  it('survives broken storage', () => {
    window.localStorage.setItem('greyvar.ui', '{nope')
    expect(uiSettings().textSpeed).toBe('normal')
  })
})
