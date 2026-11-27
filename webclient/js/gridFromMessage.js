import { tilesetAnimationsFromMessage } from './tileAnimations.js'
import Grid from './Grid.js'
import Tile from './Tile.js'

function tileFromNet (netTile) {
  const tile = new Tile()
  tile.fromNet(netTile)
  return tile
}

/**
 * A layer's tiles: its cells (one number per cell, row by row; 0 empty, n
 * the map's palette[n - 1] there), then any tiles it lists (crops).
 */
export function layerTiles (layer, palette, colCount) {
  const out = []
  const cells = layer.cells ?? []
  for (let i = 0; i < cells.length; i++) {
    const n = cells[i]
    if (n > 0 && palette[n - 1] != null) {
      out.push(tileFromNet({ ...palette[n - 1], row: Math.floor(i / colCount), col: i % colCount }))
    }
  }
  for (const t of layer.tiles ?? []) {
    out.push(tileFromNet(t))
  }
  return out
}

function buildLayersFromMessage (netGrid, rowCount, colCount) {
  const netLayers = netGrid.layers ?? []
  if (netLayers.length === 0) {
    return [{
      name: 'terrain',
      kind: 'terrain',
      tiles: (netGrid.tiles ?? []).map(tileFromNet)
    }]
  }

  const palette = netGrid.palette ?? []
  return netLayers.map((layer) => ({
    name: layer.name ?? '',
    kind: layer.kind ?? 'terrain',
    tiles: layerTiles(layer, palette, colCount)
  }))
}

/** Furniture and decor (res/ART_RULES.md "Props"); JSON omits zeros. */
export function propsFromMessage (netGrid) {
  return (netGrid.props ?? []).map((p) => ({
    x: p.x ?? 0,
    y: p.y ?? 0,
    w: p.w ?? 0,
    h: p.h ?? 0,
    atlasKey: p.atlasKey ?? '',
    frameIndex: p.frameIndex ?? 0,
    kind: p.kind || 'stand',
    name: p.name ?? '',
    // the art's real bounds: a canvas at the image's bottom-left
    cw: p.cw || p.w || 0,
    ch: p.ch || p.h || 0,
    // where it draws, as Tiled draws it (props.js drawOrder)
    draw: { band: p.drawBand ?? 0, seq: p.drawSeq ?? 0, index: p.drawIndex === true }
  }))
}

export function buildGridFromMessage (netGrid) {
  if (netGrid == null) {
    return null
  }

  let rowCount = netGrid.rowCount ?? 0
  let colCount = netGrid.colCount ?? 0

  for (const netTile of netGrid.tiles ?? []) {
    rowCount = Math.max(rowCount, (netTile.row ?? 0) + 1)
    colCount = Math.max(colCount, (netTile.col ?? 0) + 1)
  }

  for (const layer of netGrid.layers ?? []) {
    for (const netTile of layer.tiles ?? []) {
      rowCount = Math.max(rowCount, (netTile.row ?? 0) + 1)
      colCount = Math.max(colCount, (netTile.col ?? 0) + 1)
    }
  }

  if (!rowCount || !colCount) {
    return null
  }

  const newGrid = new Grid(rowCount, colCount)
  newGrid.gridId = netGrid.gridId ?? netGrid.title ?? null
  newGrid.worldId = netGrid.worldId ?? null
  newGrid.tilesets = (netGrid.tilesets ?? []).map((tileset) => ({
    key: tileset.key,
    image: tileset.image,
    tileWidth: tileset.tileWidth ?? 16,
    tileHeight: tileset.tileHeight ?? 16,
    columns: tileset.columns ?? 0,
    animations: tilesetAnimationsFromMessage(tileset)
  }))
  newGrid.transition = netGrid.transition ?? null
  newGrid.layers = buildLayersFromMessage(netGrid, rowCount, colCount)
  newGrid.props = propsFromMessage(netGrid)
  // Dark rooms in rifts (darkness.js); JSON omits zeros.
  newGrid.darkAreas = (netGrid.darkAreas ?? []).map((d) => ({ x: d.x ?? 0, y: d.y ?? 0, w: d.w ?? 0, h: d.h ?? 0 }))
  newGrid.rebuildTopTileMap()
  // continuous-pan: the maps around this one, drawn at their offsets.
  // A cached neighbour (sent before) comes as its id only: resolveNeighbours.
  newGrid.originX = netGrid.originX ?? 0
  newGrid.originY = netGrid.originY ?? 0
  newGrid.neighbours = (netGrid.neighbours ?? [])
    .map((n) => ({
      gridId: n.grid?.gridId ?? null,
      cached: n.cached === true,
      grid: n.cached ? null : buildGridFromMessage(n.grid),
      offsetX: n.offsetX ?? 0,
      offsetY: n.offsetY ?? 0
    }))

  return newGrid
}

/**
 * Fill in cached neighbours from the maps this client was sent before
 * (cache: Map of "world/grid" -> Grid), and remember the new ones; the
 * maps cached before lose their own neighbour lists. The
 * cache is dropped when the world changes (the server's record of what it
 * sent is too).
 */
export function resolveNeighbours (grid, cache) {
  if (grid == null || cache == null) {
    return grid
  }
  if (cache.world !== grid.worldId) {
    cache.clear()
    cache.world = grid.worldId
  }
  const key = (id) => `${grid.worldId}/${id}`
  // Only the current map has neighbours: a map you were on keeps none, or
  // each would point at the maps around it then, and those at theirs, a
  // chain through every map visited (kept in memory, and walked).
  for (const other of cache.values()) {
    if (other !== grid && other.neighbours?.length > 0) {
      other.neighbours = []
    }
  }
  cache.set(key(grid.gridId), grid)
  for (const n of grid.neighbours ?? []) {
    if (n.cached) {
      n.grid = cache.get(key(n.gridId)) ?? null
    } else if (n.grid != null) {
      cache.set(key(n.gridId ?? n.grid.gridId), n.grid)
    }
  }
  grid.neighbours = (grid.neighbours ?? []).filter((n) => n.grid != null)
  return grid
}
