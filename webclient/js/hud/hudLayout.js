// Where the HUD's pieces go on screen. Pure functions (no Phaser) so the
// layout can be tested. Bottom of the screen, from the edge up:
//
//   hotbar (centred, shrunk to fit narrow screens)
//   D-pad (left) and Craft/Items buttons (right), touch devices only
//
// The menu button sits in the top-left corner.
import { HOTBAR_SIZE } from './hotbarModel.js'

export const HUD_MARGIN = 16
export const HOTBAR_SLOT = 44
export const HOTBAR_GAP = 6
// Space between the hotbar's top and the touch controls above it.
export const ABOVE_HOTBAR_GAP = 12

/** The hotbar's slot size, scale and position for a screen. */
export function hotbarGeometry (width, height) {
  const full = HOTBAR_SIZE * HOTBAR_SLOT + (HOTBAR_SIZE - 1) * HOTBAR_GAP
  const scale = Math.min(1, (width - 2 * HUD_MARGIN) / full)
  const slot = HOTBAR_SLOT * scale
  const gap = HOTBAR_GAP * scale
  const total = HOTBAR_SIZE * slot + (HOTBAR_SIZE - 1) * gap
  const y = height - HUD_MARGIN - slot / 2
  return { scale, slot, gap, total, left: (width - total) / 2, y, top: y - slot / 2 }
}

/** How far up from the bottom edge the touch controls start (above the hotbar). */
export function aboveHotbar (width, height) {
  return height - hotbarGeometry(width, height).top + ABOVE_HOTBAR_GAP
}
