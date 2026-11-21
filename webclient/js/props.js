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

// Draw order, aligned with Tiled (datlib gridfiles/drawOrder.go): object
// layers in layer order ("bands": 0 is the character layer, where players
// and NPCs sort; below negative, above positive), and within a band by the
// layer's draworder: topdown by the bottom edge (a prop's base, an
// entity's feet), index by list position. Things you walk onto (floor
// props, pressure entities) draw at the bottom of their band.
export const BAND = 1e6

/**
 * img.draw: {band, seq, index, floor} for map objects (none: a character in
 * band 0); img.sortY: a prop's base.
 */
export function depthKey (img) {
  const d = img.draw ?? {}
  let within
  if (d.index) {
    within = d.seq ?? 0
  } else if (img.sortY != null) {
    within = img.sortY
  } else {
    within = img.y + 16 + (img.state === 'sit' ? SIT_DEPTH_BIAS : 0)
  }
  return (d.band ?? 0) * BAND + (d.floor ? -BAND / 2 : 0) + within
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
