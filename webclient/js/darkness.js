// Dark rooms (rifts; server sends Grid.darkAreas from puzzlegen
// Spec.DarkRooms): drawn dark but for a light around the player, much wider
// when they carry a lantern. A lantern helps; it is never required (GDD
// 2.2.3). Drawn in chunky DARK_CELL cells to suit the pixel art.

export const DARK_CELL = 4
export const LIGHT_RADIUS = 22
export const LANTERN_RADIUS = 72
const EDGE = 12

/** How dark a cell is at dist px from the light (0 clear .. ~1 black). */
export function lightAlpha (dist, radius) {
  if (dist <= radius) {
    return 0
  }
  if (dist <= radius + EDGE) {
    return 0.55
  }
  return 0.94
}

/** The light radius for an inventory. */
export function lightRadius (inventory) {
  return (inventory ?? []).some((i) => i?.definition === 'lantern' && (i.count ?? 0) > 0) ? LANTERN_RADIUS : LIGHT_RADIUS
}

/** Darkness cells for areas around a light at (lx, ly): {x, y, a} with a > 0. */
export function darknessCells (areas, lx, ly, radius) {
  const out = []
  for (const area of areas ?? []) {
    for (let y = area.y; y < area.y + area.h; y += DARK_CELL) {
      for (let x = area.x; x < area.x + area.w; x += DARK_CELL) {
        const a = lightAlpha(Math.hypot(x + DARK_CELL / 2 - lx, y + DARK_CELL / 2 - ly), radius)
        if (a > 0) {
          out.push({ x, y, a })
        }
      }
    }
  }
  return out
}
