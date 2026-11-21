// The HUD's colours and font (hotbar, HUD buttons, d-pad, floating
// messages), drawn by Phaser. They come from the UI tokens (ui/tokens.js)
// so the HUD matches the menus and dialogs, including the high-contrast
// theme (chosen in Settings; the HUD picks it up on load).
import { FONTS, THEMES } from '../ui/tokens.js'
import { uiSettings } from '../ui/settings.js'

const hex = (s) => parseInt(s.replace('#', ''), 16)

/** The HUD theme for a token theme. */
export function hudTheme (t = THEMES.standard) {
  return {
    bgOverlay: 0x0f1224,
    bgOverlayAlpha: 0.72,
    panel: hex(t.panel),
    panelAlpha: 0.94,
    panelBorder: hex(t.frame),
    panelBorderDark: hex(t.frameInner),
    title: t.text,
    subtitle: t.textSecondary,
    item: t.text,
    itemHover: t.text,
    itemDisabled: t.textDisabled,
    itemFocus: t.text,
    focusFill: hex(t.focusFill),
    focusFillAlpha: 0.95,
    focusBorder: hex(t.focusRing),
    accent: t.accent,
    caret: t.accent,
    outline: t.frameOuter,
    fontFamily: FONTS.pixel,
    // HUD text sizes (px) at text scale 1: never below 14 on the HUD, 16
    // for anything you read.
    small: 14,
    text: 16
  }
}

function initialTheme () {
  try {
    return hudTheme(uiSettings().highContrast ? THEMES.high : THEMES.standard)
  } catch {
    return hudTheme()
  }
}

export const MENU_THEME = initialTheme()

/** A HUD font size scaled by the text-size setting, e.g. '16px'. */
export function hudFontSize (px) {
  let scale = 1
  try {
    scale = Math.min(1.5, uiSettings().textScale ?? 1)
  } catch {}
  return `${Math.round(px * scale)}px`
}
