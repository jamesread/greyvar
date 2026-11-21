// Hide the HUD (hotbar, touch controls, shortcut and menu buttons) while a
// menu is open: it would cover the menu and take its taps (MenuSystem).

/** Hide or show the HUD scene and its input. */
export function setHudShown (game, shown) {
  const hud = game?.scene?.getScene?.('hud')
  if (hud == null) {
    return
  }
  hud.sys.setVisible(shown)
  if (hud.input != null) {
    hud.input.enabled = shown
  }
}
