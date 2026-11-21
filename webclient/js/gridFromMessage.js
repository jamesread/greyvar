import { tilesetAnimationsFromMessage } from './tileAnimations.js'
import Grid from './Grid.js'
import Tile from './Tile.js'

function tileFromNet (netTile) {
  const tile = new Tile()
  tile.fromNet(netTile)
  return tile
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

  return netLayers.map((layer) => ({
    name: layer.name ?? '',
    kind: layer.kind ?? 'terrain',
    tiles: (layer.tiles ?? []).map(tileFromNet)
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
    ch: p.ch || p.h || 0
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
  newGrid.neighbours = (netGrid.neighbours ?? [])
    .map((n) => ({ grid: buildGridFromMessage(n.grid), offsetX: n.offsetX ?? 0, offsetY: n.offsetY ?? 0 }))
    .filter((n) => n.grid != null)

  return newGrid
}
