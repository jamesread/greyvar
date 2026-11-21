// Props (furniture, decor; res/ART_RULES.md "Props"): draw order and
// occlusion. Pure functions so they can be tested without Phaser.
import { spriteBounds } from './sprites/spriteBounds.js'

/** A stand prop sorts by its base (where its footprint ends). */
export function propSortY (prop) {
  return prop.y + prop.h
}

// A seated character's feet are just above its seat's base (server sit.go):
// sort it this much further forward so it draws in front of the seat.
export const SIT_DEPTH_BIAS = 4

/**
 * Draw order among entities and stand props: by where each stands. A
 * character or entity stands on its cell (feet at y + 16); a prop on its
 * base (sortY); a seated character just in front of its seat.
 */
export function depthKey (img) {
  if (img.sortY != null) {
    return img.sortY
  }
  return img.y + 16 + (img.state === 'sit' ? SIT_DEPTH_BIAS : 0)
}

/** Whether a stand prop drawn in front of the character overlaps it. */
export function propCovers (propImages, charImg) {
  const b = spriteBounds(charImg)
  const key = depthKey(charImg)
  return propImages.some((p) => {
    if (p.prop?.kind !== 'stand' || depthKey(p) <= key) {
      return false
    }
    // the art's canvas sits at the image's bottom-left
    const w = p.prop.cw || p.prop.w
    const h = p.prop.ch || p.prop.h
    const top = p.y + p.prop.h - h
    return p.x < b.right && p.x + w > b.left && top < b.bottom && p.y + p.prop.h > b.top
  })
}
