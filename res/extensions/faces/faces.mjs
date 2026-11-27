/// <reference types="@mapeditor/tiled-api" />
/* global tiled, TileLayer, File */

/**
 * Tall faces, live: keeps the "(generated)" face layers in step with the
 * terrain while you paint, so the terrain brush is all you need.
 *
 * - Hills: from cliff_faces.tsx, a cap over every hill face tile and its
 *   extension in the cell below (a combined tile where a face stands right
 *   under another), each face in one of several rock variants, all on the
 *   one layer "faces (generated)" above the map's own tile layers. The old
 *   second layer, "face caps (generated)", is removed.
 * - Castle walls: the lower half of every wall tile with face_below, in the
 *   cell below, on "<layer> faces (generated)" just under the wall's layer.
 *
 * Every edit to a map's own tile layers redoes the whole map (maps are
 * 16x16) as one undo step "Update Tall Faces". Map > Regenerate Tall Faces
 * does it by hand. `make sprites` writes the same layers from the Go
 * generator (sprite-generator/pkg/faces); the rules are in facesCore.mjs.
 */

import { CAP_LAYER, FACE_LAYER, OLD_FACE_LAYER, WALL_SUFFIX, isGenerated, isWallFaces, layerLevel, cliffIndex, computeFaces, tilesetKey } from './facesCore.mjs'

const CLIFF = 'cliff_faces'

let busy = false
const hooked = []
const indexCache = new Map() // cliff tileset file + size -> cliffIndex()
const readCache = new Map() // cliff_faces.tsx path -> read-only copy

function indexOf (cliff, key = cliff.fileName || cliff.name) {
  key += '#' + cliff.tileCount
  let idx = indexCache.get(key)
  if (idx) return idx
  const entries = []
  for (let id = 0; id < cliff.tileCount; id++) {
    const t = cliff.tile(id)
    if (t != null) entries.push([id, t.property('face')])
  }
  idx = cliffIndex(entries)
  indexCache.set(key, idx)
  return idx
}

function dirOf (fileName) {
  const i = fileName.replace(/\\/g, '/').lastIndexOf('/')
  return i < 0 ? '' : fileName.slice(0, i)
}

/**
 * The map's cliff_faces tileset ({ tileset }), or the path of the one beside
 * the map's other tilesets ({ path, tileset: a read-only copy for its
 * properties }); null if there is none.
 */
function findCliff (map) {
  for (const ts of map.tilesets) {
    if (tilesetKey(ts.fileName || ts.name) === CLIFF) return { tileset: ts }
  }
  for (const ts of map.tilesets) {
    if (!ts.fileName) continue
    const path = dirOf(ts.fileName) + '/' + CLIFF + '.tsx'
    if (!File.exists(path)) continue
    let copy = readCache.get(path)
    if (copy === undefined) {
      const fmt = tiled.tilesetFormatForFile(path) || tiled.tilesetFormat('tsx')
      copy = fmt ? fmt.read(path) : null
      readCache.set(path, copy)
    }
    if (copy) return { path, tileset: copy, key: path }
  }
  return null
}

/** Adds the external cliff_faces.tsx at path to map; returns it as the map holds it. */
function addCliff (map, path) {
  const opened = tiled.open(path)
  if (opened == null || !opened.isTileset) return null
  map.addTileset(opened)
  tiled.close(opened)
  return map.tilesets.find(ts => tilesetKey(ts.fileName || ts.name) === CLIFF) || null
}

function sameTileset (a, b) {
  return a === b || (!!a.fileName && a.fileName === b.fileName)
}

function rulesFor (idx) {
  return {
    decor: t => t.property('decor') === true,
    hillFace: t => {
      const key = `${tilesetKey(t.tileset.fileName || t.tileset.name)}#${t.id}`
      return idx.cap.has(key) ? key : undefined
    },
    faceBelow: t => {
      const full = t.property('face_below')
      if (typeof full !== 'number') return undefined
      const short = t.property('face_below_short')
      return [full, typeof short === 'number' ? short : full]
    },
    corners: (t, ws) => {
      for (const w of ws ? [ws] : t.tileset.wangSets) {
        const id = w.wangId(t)
        if (id && id.some(v => v !== 0)) return { ws: w, c: [id[7], id[1], id[3], id[5]] }
      }
      return null
    },
    sameSet: (a, b) => sameTileset(a.tileset, b.tileset)
  }
}

function sameTile (a, b) {
  if (a == null || b == null) return a == null && b == null
  return a.id === b.id && sameTileset(a.tileset, b.tileset)
}

/** Whether some cell of layer is not want(x, y) (a Tile or null). */
function differs (map, layer, want) {
  for (let y = 0; y < map.height; y++) {
    for (let x = 0; x < map.width; x++) {
      if (!sameTile(layer.tileAt(x, y), want(x, y))) return true
    }
  }
  return false
}

/** Sets every cell of layer to want(x, y) (a Tile or null); true if it changed. */
function writeLayer (map, layer, want) {
  const ed = layer.edit()
  let changed = false
  for (let y = 0; y < map.height; y++) {
    for (let x = 0; x < map.width; x++) {
      const w = want(x, y)
      if (sameTile(layer.tileAt(x, y), w)) continue
      ed.setTile(x, y, w)
      changed = true
    }
  }
  if (changed) ed.apply()
  return changed
}

function layerNamed (map, name) {
  return map.layers.find(l => l.name === name) || null
}

function newLayer (map, name, index) {
  const l = new TileLayer(name)
  map.insertLayerAt(index, l)
  l.locked = true
  return l
}

/** Index of the last tile layer of level 2 or below (the hill faces go above it). */
function hillTopIndex (map) {
  let last = -1
  map.layers.forEach((l, i) => { if (l.isTileLayer && layerLevel(l.name) <= 2) last = i })
  return last
}

/** Recomputes every generated face layer of map. */
export function updateFaces (map) {
  if (busy || map == null || !map.isTileMap || map.infinite) return
  busy = true
  try {
    const cliff = findCliff(map)
    const idx = cliff ? indexOf(cliff.tileset, cliff.key) : cliffIndex([])
    const rules = rulesFor(idx)
    const grid = {
      width: map.width,
      height: map.height,
      layers: map.layers.map(l => ({ name: l.name, tileLayer: l.isTileLayer, tileAt: (x, y) => l.tileAt(x, y) }))
    }
    const band = computeFaces(grid, rules, idx)
    const W = map.width
    const hasHills = band.faces.some(c => c >= 0)
    // Earlier hill layers, and wall faces whose wall layer is gone.
    const sources = new Set(band.walls.map(w => w.layer.name))
    const drop = map.layers.filter(l => l.isTileLayer && (l.name === CAP_LAYER || l.name === OLD_FACE_LAYER ||
      (isWallFaces(l.name) && !sources.has(l.name.slice(0, -WALL_SUFFIX.length)))))

    // Plan first, so an edit that changes no face leaves no undo step.
    const jobs = [] // { name, place(): the layer to write, want(x, y) }
    for (const { layer, cells } of band.walls) {
      const name = layer.name + WALL_SUFFIX
      if (name === FACE_LAYER) continue
      if (cells == null) {
        const stale = layerNamed(map, name)
        if (stale != null) drop.push(stale) // no walls left on that layer
        continue
      }
      jobs.push({
        name,
        place: () => newLayer(map, name, map.layers.indexOf(map.layers.find(l => l.name === layer.name && l.isTileLayer))),
        want: (x, y) => {
          const w = cells == null ? null : cells[y * W + x]
          return w == null ? null : w.source.tileset.tile(w.id)
        }
      })
    }
    let cliffTs = cliff && cliff.path == null ? cliff.tileset : null
    const addCliffNow = hasHills && cliffTs == null && cliff != null
    if (hasHills || layerNamed(map, FACE_LAYER) != null) {
      const tile = id => (id < 0 || cliffTs == null ? null : cliffTs.tile(id))
      jobs.push({ name: FACE_LAYER, place: () => newLayer(map, FACE_LAYER, hillTopIndex(map) + 1), want: (x, y) => tile(band.faces[y * W + x]) })
    }
    const changes = j => { const l = layerNamed(map, j.name); return l == null || differs(map, l, j.want) }
    if (!addCliffNow && drop.length === 0 && !jobs.some(changes)) return
    map.macro('Update Tall Faces', () => {
      for (const l of drop) map.removeLayer(l)
      if (addCliffNow) cliffTs = addCliff(map, cliff.path)
      // In order: walls first (their layers go under the walls), then the
      // hill faces (above the top tile layer).
      for (const j of jobs) writeLayer(map, layerNamed(map, j.name) || j.place(), j.want)
    })
  } finally {
    busy = false
  }
}

function hook (asset) {
  if (asset == null || !asset.isTileMap || hooked.includes(asset)) return
  hooked.push(asset)
  asset.regionEdited.connect((region, layer) => {
    if (layer != null && isGenerated(layer.name)) return
    updateFaces(asset)
  })
}

tiled.assetOpened.connect(hook)
tiled.assetAboutToBeClosed.connect(asset => {
  const i = hooked.indexOf(asset)
  if (i >= 0) hooked.splice(i, 1)
})
for (const a of tiled.openAssets) hook(a)

const regenerate = tiled.registerAction('RegenerateTallFaces', () => {
  const map = tiled.activeAsset
  if (map == null || !map.isTileMap) {
    tiled.alert('Open a map first.')
    return
  }
  updateFaces(map)
})
regenerate.text = 'Regenerate Tall Faces'
tiled.extendMenu('Map', [{ separator: true }, { action: 'RegenerateTallFaces' }])
