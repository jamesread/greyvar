// The Tiled faces extension (res/extensions/faces) must place exactly what
// `make sprites` (sprite-generator/pkg/faces) wrote into each listed map.
import { describe, it, expect } from 'vitest'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import {
  CAP_LAYER, FACE_LAYER, WALL_SUFFIX, cliffIndex, computeFaces, tilesetKey
} from '../../res/extensions/faces/facesCore.mjs'

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..')
const SPEC = path.join(ROOT, 'res/sprites/faces/faces.yml')
const GID_MASK = 0x1fffffff

function mapsFromSpec () {
  const text = fs.readFileSync(SPEC, 'utf8')
  const block = text.split(/^maps:\s*$/m)[1] ?? ''
  return [...block.matchAll(/^\s*-\s*(\S+\.tmj)\s*$/gm)].map(m => path.resolve(path.dirname(SPEC), m[1]))
}

const tsxCache = new Map()
function readTsx (file) {
  if (tsxCache.has(file)) return tsxCache.get(file)
  const text = fs.readFileSync(file, 'utf8')
  const info = { file, key: tilesetKey(file), decor: new Set(), faceBelow: new Map(), faceProp: new Map(), wangsets: [] }
  for (const m of text.matchAll(/<tile id="(\d+)"(?:[^>/]|\/[^>])*>([\s\S]*?)<\/tile>/g)) {
    const id = Number(m[1])
    const body = m[2]
    if (/<property name="decor"[^>]*value="true"/.test(body)) info.decor.add(id)
    const fb = /<property name="face_below"[^>]*value="(\d+)"/.exec(body)
    if (fb) {
      const s = /<property name="face_below_short"[^>]*value="(\d+)"/.exec(body)
      info.faceBelow.set(id, [Number(fb[1]), Number(s ? s[1] : fb[1])])
    }
    const fp = /<property name="face" value="([^"]+)"/.exec(body)
    if (fp) info.faceProp.set(id, fp[1])
  }
  for (const ws of text.matchAll(/<wangset name="([^"]+)"[^>]*>([\s\S]*?)<\/wangset>/g)) {
    const corners = new Map()
    for (const wt of ws[2].matchAll(/<wangtile tileid="(\d+)" wangid="([\d,]+)"\/>/g)) {
      const v = wt[2].split(',').map(Number)
      if (v.length === 8) corners.set(Number(wt[1]), [v[7], v[1], v[3], v[5]])
    }
    info.wangsets.push({ name: ws[1], corners })
  }
  tsxCache.set(file, info)
  return info
}

function loadMap (file) {
  const map = JSON.parse(fs.readFileSync(file, 'utf8'))
  const sets = map.tilesets
    .map(t => ({ first: t.firstgid, info: t.source ? readTsx(path.resolve(path.dirname(file), t.source)) : null }))
    .sort((a, b) => a.first - b.first)
  const resolve = gid => {
    const g = gid & GID_MASK
    if (g === 0) return null
    for (let i = sets.length - 1; i >= 0; i--) {
      if (g >= sets[i].first) return sets[i].info == null ? null : { set: sets[i].info, id: g - sets[i].first }
    }
    return null
  }
  const layers = map.layers.map(l => ({
    name: l.name,
    tileLayer: l.type === 'tilelayer',
    data: l.data,
    tileAt: (x, y) => (l.type === 'tilelayer' && l.data ? resolve(l.data[y * map.width + x] ?? 0) : null)
  }))
  return { map, layers, resolve, grid: { width: map.width, height: map.height, layers } }
}

function rulesFor (cliff) {
  return {
    decor: t => t.set.decor.has(t.id),
    hillFace: t => {
      const key = `${t.set.key}#${t.id}`
      return cliff.cap.has(key) ? key : undefined
    },
    faceBelow: t => t.set.faceBelow.get(t.id),
    corners: (t, ws) => {
      for (const w of ws ? [ws] : t.set.wangsets) {
        const c = w.corners.get(t.id)
        if (c) return { ws: w, c }
      }
      return null
    },
    sameSet: (a, b) => a.set === b.set
  }
}

describe('faces Tiled extension matches make sprites', () => {
  const cliff = cliffIndex(readTsx(path.join(ROOT, 'res/img/textures/tilesets/cliff_faces.tsx')).faceProp)
  const rules = rulesFor(cliff)

  it('reads every variant and combined tile of cliff_faces.tsx', () => {
    expect(cliff.variants).toBeGreaterThan(1)
    expect(cliff.cap.size).toBe(cliff.ext.size)
    expect(cliff.combo.size).toBe(cliff.cap.size * cliff.cap.size)
  })

  it.each(mapsFromSpec().map(f => [path.relative(ROOT, f), f]))('%s', (_, file) => {
    const { map, layers, resolve, grid } = loadMap(file)
    const band = computeFaces(grid, rules, cliff)
    const W = map.width
    const cliffLocal = gid => {
      const r = resolve(gid)
      return r == null ? -1 : (expect(r.set.key).toBe('cliff_faces'), r.id)
    }
    const byName = name => layers.find(l => l.name === name)
    expect(byName(CAP_LAYER), 'the old cap layer').toBeUndefined()
    const l = byName(FACE_LAYER)
    const have = l ? l.data.map(cliffLocal) : new Array(W * map.height).fill(-1)
    expect(have, FACE_LAYER).toEqual(band.faces)
    for (const { layer, cells } of band.walls) {
      const gen = byName(layer.name + WALL_SUFFIX)
      const want = (cells ?? []).map(w => (w == null ? null : `${w.source.set.key}#${w.id}`))
      const have = gen ? gen.data.map(g => { const r = resolve(g); return r == null ? null : `${r.set.key}#${r.id}` }) : []
      if (cells == null) {
        expect(have.filter(Boolean), layer.name + WALL_SUFFIX).toEqual([])
      } else {
        expect(have, layer.name + WALL_SUFFIX).toEqual(want)
      }
    }
  })
})
