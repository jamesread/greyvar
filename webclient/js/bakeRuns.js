// A neighbouring map (continuous-pan) is drawn baked: its still tiles go
// into an image, but animated tiles (water, the tide on a coast) stay live
// sprites. Both must keep the map's layer order, or the base layer's water
// draws over the sand and hills laid on it. So a map bakes as runs, bottom
// first: still tiles gather into one run until animated ones come, which
// go in a run above it, and still tiles of later layers start a new run
// above those.

/**
 * layers: arrays of tiles, bottom first. animated(tile): whether it is
 * drawn as a live sprite. Returns [{ animated, tiles }], bottom first.
 * Tiles in the same layer never overlap, so a layer's still and animated
 * tiles may go in different runs.
 */
export function bakeRuns (layers, animated) {
  const runs = []
  const runFor = (anim) => {
    const last = runs[runs.length - 1]
    if (last != null && last.animated === anim) {
      return last
    }
    const run = { animated: anim, tiles: [] }
    runs.push(run)
    return run
  }
  for (const tiles of layers) {
    const still = []
    const moving = []
    for (const t of tiles ?? []) {
      (animated(t) ? moving : still).push(t)
    }
    if (still.length > 0) {
      runFor(false).tiles.push(...still)
    }
    if (moving.length > 0) {
      runFor(true).tiles.push(...moving)
    }
  }
  return runs
}
