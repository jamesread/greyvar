/**
 * Tall south faces, the rules without any Tiled API (so they can be tested
 * in node against the maps `make sprites` wrote). The reference is the Go
 * generator, sprite-generator/pkg/faces (faces.go and variants.go for hills,
 * walls.go for castle walls); keep the two in step
 * (webclient/js/facesExtension.test.js checks every map in
 * res/sprites/faces/faces.yml).
 *
 * Hills: the visible (topmost non-decor, non-generated) tile of a cell may be
 * a hill face tile. Its cap goes in that cell and its extension in the cell
 * below, both on the one layer "faces (generated)"; where a face stands right
 * under another, the cell gets their combined tile. cliff_faces.tsx names
 * each tile's parts in its "face" property ("cap grass_terrains#90 v2",
 * "extension ...", "cap A v0 + extension B v0"). Each face picks a texture
 * variant per cell (variantAt).
 *
 * Walls: a tile with face_below (and face_below_short) on a layer L puts
 * that lower tile, from its own tileset, in the cell below on
 * "L faces (generated)". The short one is used when the cell below starts the
 * same terrain again under every half the face covers.
 */

/** The hill faces: level 2 of the standard map layers (res/tools/map_layers.py). */
export const FACE_LAYER = '2_hill faces (generated)'
/** Earlier names of the hill layers, removed when a map is updated. */
export const OLD_FACE_LAYER = 'faces (generated)'
export const CAP_LAYER = 'face caps (generated)'
export const WALL_SUFFIX = ' faces (generated)'

export function isGenerated (name) {
  return name === CAP_LAYER || name === FACE_LAYER || name === OLD_FACE_LAYER || name.endsWith(WALL_SUFFIX)
}

/** Whether a generated layer holds wall faces (not the hill faces, named alike). */
export function isWallFaces (name) {
  return name.endsWith(WALL_SUFFIX) && name !== FACE_LAYER
}

/** The level a standard layer name starts with ("3_wall": 3), else 0. */
export function layerLevel (name) {
  const m = /^(\d)_/.exec(name)
  return m ? Number(m[1]) : 0
}

/**
 * The grid and rules a caller supplies:
 *
 *   grid.width, grid.height
 *   grid.layers: [{ name, tileLayer, tileAt(x, y) -> tile | null }]
 *   rules.decor(tile) -> bool
 *   rules.hillFace(tile) -> "grass_terrains#90" when tile is a hill face tile
 *   rules.faceBelow(tile) -> [full, short] local ids in tile's tileset, or undefined
 *   rules.corners(tile, ws?) -> { ws, c: [TL, TR, BR, BL] } from the first
 *     wangset holding tile (or from ws), or null
 *   rules.sameSet(a, b) -> bool
 *
 * and cliff, from cliffIndex(): which cliff_faces tile holds which parts.
 */

/** Indexes cliff_faces tiles by their "face" property: [[id, value], ...]. */
export function cliffIndex (entries) {
  const idx = { variants: 1, cap: new Map(), ext: new Map(), combo: new Map() }
  for (const [id, value] of entries) {
    const parts = String(value ?? '').split(' + ').map(p => /^(cap|extension) (\S+#\d+) v(\d+)$/.exec(p))
    if (parts.length === 0 || parts.some(p => p == null)) continue
    if (parts.length === 2) {
      const cap = parts.find(p => p[1] === 'cap')
      const ext = parts.find(p => p[1] === 'extension')
      if (cap && ext) idx.combo.set(`${ext[2]}|${cap[2]}`, id)
      continue
    }
    const [, part, key, v] = parts[0]
    const m = part === 'cap' ? idx.cap : idx.ext
    if (!m.has(key)) m.set(key, [])
    m.get(key)[Number(v)] = id
    idx.variants = Math.max(idx.variants, Number(v) + 1)
  }
  return idx
}

/** variantHash in variants.go. */
export function variantHash (x, y) {
  let h = (Math.imul(x, 0x9E3779B1) ^ Math.imul(y, 0x85EBCA77)) >>> 0
  h = (h ^ (h >>> 15)) >>> 0
  h = Math.imul(h, 0x2C1B3C6D) >>> 0
  h = (h ^ (h >>> 12)) >>> 0
  return h
}

/** VariantAt in variants.go: each face cell's texture variant. */
export function variantAt (w, h, variants, isFace) {
  const out = new Array(w * h).fill(0)
  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      if (variants <= 1 || !isFace(x, y)) continue
      if ((y > 0 && isFace(x, y - 1)) || (y + 1 < h && isFace(x, y + 1))) continue
      let v = variantHash(x, y) % variants
      if (x > 0 && isFace(x - 1, y) && out[y * w + x - 1] === v) v = (v + 1) % variants
      out[y * w + x] = v
    }
  }
  return (x, y) => out[y * w + x]
}

/** The hill face key of (x, y)'s visible tile, or null. */
export function faceAt (grid, rules, x, y) {
  for (let i = grid.layers.length - 1; i >= 0; i--) {
    const l = grid.layers[i]
    if (!l.tileLayer || isGenerated(l.name)) continue
    const t = l.tileAt(x, y)
    if (t == null || rules.decor(t)) continue
    return rules.hillFace(t) ?? null
  }
  return null
}

/** The cliff_faces ids of the hill layer, per cell (-1 = empty). */
export function hillLayer (grid, rules, cliff) {
  const W = grid.width
  const H = grid.height
  const keys = new Array(W * H).fill(null)
  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) keys[y * W + x] = faceAt(grid, rules, x, y)
  }
  const variant = variantAt(W, H, cliff.variants, (x, y) => keys[y * W + x] != null)
  const out = new Array(W * H).fill(-1)
  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) {
      const below = keys[y * W + x]
      const above = y > 0 ? keys[(y - 1) * W + x] : null
      let id
      if (above != null && below != null) id = cliff.combo.get(`${above}|${below}`)
      else if (below != null) id = cliff.cap.get(below)?.[variant(x, y)]
      else if (above != null) id = cliff.ext.get(above)?.[variant(x, y - 1)]
      out[y * W + x] = id ?? -1
    }
  }
  return out
}

/** faceShort in walls.go; corners are TL, TR, BR, BL. */
export function faceShort (face, below, terrain) {
  const left = face[0] === terrain && face[3] !== terrain
  const right = face[1] === terrain && face[2] !== terrain
  if (!left && !right) return false
  return (!left || below[3] === terrain) && (!right || below[2] === terrain)
}

/**
 * The lower wall face in (x, y) for the wall on layer, as
 * { source: the wall tile above (its tileset holds id), id }, or null.
 */
export function wallAt (grid, rules, layer, x, y) {
  if (y < 1 || y >= grid.height) return null
  const t = layer.tileAt(x, y - 1)
  if (t == null) return null
  const fb = rules.faceBelow(t)
  if (fb === undefined) return null
  let id = fb[0]
  const fc = rules.corners(t)
  if (fc != null) {
    const terrain = fc.c[0] !== 0 ? fc.c[0] : fc.c[1]
    let bc = [0, 0, 0, 0]
    const b = layer.tileAt(x, y)
    if (b != null && rules.sameSet(b, t)) {
      const got = rules.corners(b, fc.ws)
      if (got != null) bc = got.c
    }
    if (faceShort(fc.c, bc, terrain)) id = fb[1]
  }
  return { source: t, id }
}

/**
 * Everything the generated layers should hold: faces (cliff ids per cell,
 * -1 = empty) and walls: [{ layer, cells }] for every source layer (cells as
 * wallAt per cell, or null when the layer has no wall face).
 */
export function computeFaces (grid, rules, cliff) {
  const W = grid.width
  const H = grid.height
  const walls = []
  for (const layer of grid.layers) {
    if (!layer.tileLayer || isGenerated(layer.name)) continue
    let cells = null
    if (layer.name + WALL_SUFFIX === FACE_LAYER) continue // hills have no wall faces
    for (let y = 0; y < H; y++) {
      for (let x = 0; x < W; x++) {
        const w = wallAt(grid, rules, layer, x, y)
        if (w == null) continue
        if (cells == null) cells = new Array(W * H).fill(null)
        cells[y * W + x] = w
      }
    }
    walls.push({ layer, cells })
  }
  return { faces: hillLayer(grid, rules, cliff), walls }
}

/** "grass_terrains" from any path to grass_terrains.tsx. */
export function tilesetKey (fileName) {
  return String(fileName).replace(/\\/g, '/').replace(/^.*\//, '').replace(/\.tsx$/, '')
}
