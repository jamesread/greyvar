// UI settings, per device (localStorage 'greyvar.ui'): text size, UI scale,
// font, text speed, reduced motion, high contrast, touch controls, hints.
// Applied live to the UI layer (tokens.js variables, data attributes).
import { applyTokens } from './tokens.js'
import { uiRoot } from './layer.js'

const KEY = 'greyvar.ui'

export const DEFAULT_SETTINGS = {
  textScale: 1,
  uiScale: 1,
  font: 'pixel',
  textSpeed: 'normal',
  reducedMotion: null, // null: follow the system setting
  highContrast: false,
  touchControls: 'auto',
  hints: true
}

let cache = null

function systemReducedMotion () {
  try {
    return globalThis.window?.matchMedia?.('(prefers-reduced-motion: reduce)').matches === true
  } catch {
    return false
  }
}

/** The current settings (reducedMotion resolved against the system). */
export function uiSettings () {
  if (cache == null) {
    let saved = {}
    try {
      saved = JSON.parse(globalThis.localStorage?.getItem(KEY) ?? '{}') ?? {}
    } catch {
      saved = {}
    }
    cache = { ...DEFAULT_SETTINGS, ...saved }
  }
  return { ...cache, reducedMotion: cache.reducedMotion ?? systemReducedMotion() }
}

/** Change settings, save them, and apply them. */
export function setUiSettings (changes) {
  uiSettings()
  cache = { ...cache, ...changes }
  try {
    globalThis.localStorage?.setItem(KEY, JSON.stringify(cache))
  } catch {
    // private mode: the change still applies this session
  }
  applyUiSettings()
  return uiSettings()
}

/** Apply the settings to the UI layer. */
export function applyUiSettings (doc = globalThis.document) {
  const s = uiSettings()
  const root = uiRoot(doc)
  applyTokens(root, s.highContrast ? 'high' : 'standard', { textScale: s.textScale, uiScale: s.uiScale, font: s.font })
  root.dataset.motion = s.reducedMotion ? 'reduced' : 'full'
  root.dataset.hints = s.hints ? 'on' : 'off'
  return s
}

/** For tests: forget the cached settings. */
export function resetUiSettingsCache () {
  cache = null
}
