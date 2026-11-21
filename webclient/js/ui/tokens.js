// The UI's design tokens: one source for colours, sizes and the frame,
// applied as CSS variables on the UI root (ui.css reads them). Every
// text/background and control/background pair is checked against WCAG 2.2
// AA in tokens.test.js: 4.5:1 for text, 3:1 for controls and focus.

export const THEMES = {
  // The default: night blue panels with a teal pixel frame (the game's
  // MenuTheme colours, darkened where text sat too close).
  standard: {
    overlay: 'rgba(8, 10, 22, 0.62)',
    panel: '#1b2038',
    row: '#232a4a',
    rowBorder: '#232a4a', // rows are told apart by their fill here
    frameOuter: '#06070f',
    frame: '#4ecca3',
    frameInner: '#2a8f6f',
    text: '#f5f7ff',
    textSecondary: '#c9d1e8',
    textDisabled: '#b3bbd2',
    focusFill: '#36427c',
    focusRing: '#ffd166',
    accent: '#4ecca3',
    accentText: '#06070f',
    track: '#6b76a3',
    nameplate: '#4ecca3',
    nameplateText: '#06070f',
    ok: '#7be495', // a requirement you meet
    short: '#ff9e9e', // a requirement you don't
    okBg: '#1d5a33', // a grid cell you can make
    shortBg: '#6a2329' // ... and one you can't yet
  },
  // High contrast: black, white and yellow.
  high: {
    overlay: 'rgba(0, 0, 0, 0.8)',
    panel: '#000000',
    row: '#000000',
    rowBorder: '#9a9a9a', // no fill difference: a visible edge instead
    frameOuter: '#000000',
    frame: '#ffffff',
    frameInner: '#ffffff',
    text: '#ffffff',
    textSecondary: '#ffffff',
    textDisabled: '#d6d6d6',
    focusFill: '#1f1f1f',
    focusRing: '#ffff00',
    accent: '#ffff00',
    accentText: '#000000',
    track: '#ffffff',
    nameplate: '#ffffff',
    nameplateText: '#000000',
    ok: '#66ff66',
    short: '#ff7070',
    okBg: '#003d00',
    shortBg: '#4d0000'
  }
}

// Sizes in CSS px at text scale 1. Body text never goes below 16px.
export const SIZES = {
  text: 18,
  small: 16,
  title: 22,
  lineHeight: 1.4,
  target: 44, // the smallest touch target (WCAG 2.5.5)
  frame: 2, // the pixel frame's line width
  focusRing: 3,
  gap: 8,
  pad: 14,
  panelMax: 560
}

export const FONTS = {
  pixel: "'Pixelify Sans', 'DejaVu Sans', system-ui, sans-serif",
  plain: "system-ui, 'DejaVu Sans', 'Segoe UI', Roboto, sans-serif"
}

/** The pairs that must meet a contrast ratio: [foreground, background, min]. */
export const CONTRAST_PAIRS = [
  ['text', 'panel', 4.5],
  ['text', 'row', 4.5],
  ['text', 'focusFill', 4.5],
  ['textSecondary', 'panel', 4.5],
  ['textSecondary', 'row', 4.5],
  ['textSecondary', 'focusFill', 4.5],
  ['textDisabled', 'panel', 4.5],
  ['textDisabled', 'row', 4.5],
  ['textDisabled', 'focusFill', 4.5],
  ['accentText', 'accent', 4.5],
  ['nameplateText', 'nameplate', 4.5],
  ['focusRing', 'panel', 3],
  ['focusRing', 'row', 3],
  ['focusRing', 'focusFill', 3],
  ['accent', 'panel', 3],
  ['accent', 'row', 3],
  ['track', 'panel', 3],
  ['track', 'row', 3],
  ['frame', 'panel', 3],
  ['frame', 'frameOuter', 3],
  ['ok', 'panel', 4.5],
  ['ok', 'row', 4.5],
  ['ok', 'focusFill', 4.5],
  ['short', 'panel', 4.5],
  ['short', 'row', 4.5],
  ['short', 'focusFill', 4.5],
  ['text', 'okBg', 4.5],
  ['text', 'shortBg', 4.5],
  ['ok', 'panel', 3],
  ['short', 'panel', 3]
]

// In high contrast, rows have the same fill as the panel, so their edge
// must show (3:1).
export const HIGH_CONTRAST_PAIRS = [['rowBorder', 'panel', 3]]

function channel (v) {
  const c = v / 255
  return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
}

/** Relative luminance of a #rrggbb colour. */
export function luminance (hex) {
  const h = hex.replace('#', '')
  const [r, g, b] = [0, 2, 4].map(i => parseInt(h.slice(i, i + 2), 16))
  return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b)
}

/** WCAG contrast ratio of two #rrggbb colours (1..21). */
export function contrast (a, b) {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (hi + 0.05) / (lo + 0.05)
}

const kebab = (s) => s.replace(/[A-Z]/g, c => '-' + c.toLowerCase())

/** CSS variables for a theme and the settings (text scale, UI scale, font). */
export function cssVariables (theme, { textScale = 1, uiScale = 1, font = 'pixel' } = {}) {
  const vars = {}
  for (const [k, v] of Object.entries(theme)) {
    vars[`--gv-${kebab(k)}`] = v
  }
  for (const [k, v] of Object.entries(SIZES)) {
    if (k !== 'lineHeight') {
      vars[`--gv-size-${kebab(k)}`] = `${v}px`
    }
  }
  vars['--gv-line-height'] = String(SIZES.lineHeight)
  vars['--gv-text-scale'] = String(textScale)
  vars['--gv-ui-scale'] = String(uiScale)
  vars['--gv-font'] = FONTS[font] ?? FONTS.pixel
  return vars
}

/** Apply a theme and settings to an element's style. */
export function applyTokens (el, themeName = 'standard', settings = {}) {
  const vars = cssVariables(THEMES[themeName] ?? THEMES.standard, settings)
  for (const [k, v] of Object.entries(vars)) {
    el.style.setProperty(k, v)
  }
}
