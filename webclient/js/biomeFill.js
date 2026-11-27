// Beyond the map's edge (no neighbouring map, or a view wider than the map)
// the base layer's tile is repeated, so the sea runs on instead of a black
// void. The base layer (0_base, res/ART_RULES.md "Map layers") is mostly one
// fill tile, usually water: that tile is the one used (the commonest over
// the current map and, in continuous-pan, the maps around it).

const TILE = 16

/** A tile's identity: what it draws. */
function tileKey (t) {
  return t.atlasKey != null ? `${t.atlasKey}#${t.frameIndex ?? 0}` : `img:${t.textureName}`
}

/**
 * The tile the map's base layer (its first terrain layer with tiles) is
 * mostly made of: { atlasKey, frameIndex, textureName }, or null. With
 * neighbours (continuous-pan: grid.neighbours), the base layers of them
 * all count, so past the world's edge the sea around an island runs on,
 * even from a map whose base is grass.
 */
export function baseFillTile (grid) {
  const counts = new Map()
  const grids = [grid, ...(grid?.neighbours ?? []).map((n) => n.grid)]
  for (const g of grids) {
    countBaseTiles(g, counts)
  }
  let best = null
  for (const c of counts.values()) {
    if (best == null || c.n > best.n) {
      best = c
    }
  }
  if (best == null) {
    return null
  }
  const t = best.tile
  return { atlasKey: t.atlasKey ?? null, frameIndex: t.frameIndex ?? null, textureName: t.textureName ?? null }
}

function countBaseTiles (grid, counts) {
  const base = (grid?.layers ?? []).find((l) => (l.kind ?? 'terrain') === 'terrain' && (l.tiles?.length ?? 0) > 0)
  for (const t of base?.tiles ?? []) {
    if (t == null || t.noDraw || t.decor || t.overlay || t.textureRotation || t.textureHorizontalFlip || t.textureVerticalFlip) {
      continue
    }
    const k = tileKey(t)
    const c = counts.get(k)
    if (c == null) {
      counts.set(k, { n: 1, tile: t })
    } else {
      c.n++
    }
  }
}

/**
 * The world rectangle the fill covers to fill a camera view, on the 16px
 * grid (so its tiles meet the map's), one tile wider each side.
 */
export function fillRect (view) {
  const x = Math.floor(view.x / TILE) * TILE - TILE
  const y = Math.floor(view.y / TILE) * TILE - TILE
  const right = Math.ceil((view.x + view.width) / TILE) * TILE + TILE
  const bottom = Math.ceil((view.y + view.height) / TILE) * TILE + TILE
  return { x, y, width: right - x, height: bottom - y }
}
