// Entity motion between server positions. The server moves things in 6px
// steps, one per 15Hz frame; positions arrive unevenly (network jitter). An
// entity's sprite follows its latest server position at walking speed, so
// a late packet leaves it walking rather than stopping, and an early one
// doesn't make it lurch. Behind by more than a step, it speeds up in
// proportion (any lag is made up within about one server frame); far
// behind (a teleport), it snaps.

/** Server walking pace: one 6px step per 1000/15 ms frame. */
export const WALK_PX_PER_MS = 6 / (1000 / 15)
export const STEP_PX = 6
/** Further than this from its target, a sprite jumps there. */
export const SNAP_PX = 4 * STEP_PX

/**
 * Where a sprite at cur ({x, y}) should be after dtMs following target.
 * Returns {x, y, done}; done when it has arrived.
 */
export function followStep (cur, target, dtMs) {
  const dx = target.x - cur.x
  const dy = target.y - cur.y
  const dist = Math.hypot(dx, dy)
  if (dist === 0 || dist > SNAP_PX) {
    return { x: target.x, y: target.y, done: true }
  }
  const speed = WALK_PX_PER_MS * Math.max(1, dist / STEP_PX)
  const move = speed * Math.min(dtMs, 100)
  if (move >= dist) {
    return { x: target.x, y: target.y, done: true }
  }
  return { x: cur.x + (dx / dist) * move, y: cur.y + (dy / dist) * move, done: false }
}
