// Draw a game object (an Image/Sprite, or a Container of them such as a
// LayeredSprite character) into a small HTML canvas, at a whole-number
// scale, for portraits and previews in the UI layer. It copies texture
// frames, so it needs no render pass and works for anything already
// loaded.

/** The frames to draw: [{frame, x, y, flipX}] relative to the object. */
export function spriteParts (obj) {
  const parts = []
  const walk = (o, ox, oy) => {
    if (o == null || o.visible === false) {
      return
    }
    if (Array.isArray(o.list)) {
      for (const child of o.list) {
        walk(child, ox + (o.x ?? 0), oy + (o.y ?? 0))
      }
      return
    }
    if (o.frame?.source?.image == null) {
      return
    }
    const w = o.frame.cutWidth
    const h = o.frame.cutHeight
    parts.push({
      frame: o.frame,
      x: ox + (o.x ?? 0) - (o.originX ?? 0.5) * w,
      y: oy + (o.y ?? 0) - (o.originY ?? 0.5) * h,
      w,
      h,
      flipX: o.flipX === true
    })
  }
  // The object's own position doesn't matter: draw it at the origin.
  walk(obj, -(obj?.x ?? 0), -(obj?.y ?? 0))
  return parts
}

/**
 * A canvas with obj drawn at scale (null if it has nothing to draw).
 * size: the box to fit in (pixels); the scale is the largest whole number
 * that fits.
 */
export function spriteCanvas (doc, obj, size = 96) {
  const parts = spriteParts(obj)
  if (parts.length === 0) {
    return null
  }
  const minX = Math.min(...parts.map(p => p.x))
  const minY = Math.min(...parts.map(p => p.y))
  const w = Math.max(...parts.map(p => p.x + p.w)) - minX
  const h = Math.max(...parts.map(p => p.y + p.h)) - minY
  const scale = Math.max(1, Math.floor(size / Math.max(w, h)))
  const canvas = doc.createElement('canvas')
  canvas.width = Math.ceil(w * scale)
  canvas.height = Math.ceil(h * scale)
  canvas.className = 'gv-sprite'
  const g = canvas.getContext?.('2d')
  if (g == null) {
    return canvas
  }
  g.imageSmoothingEnabled = false
  for (const p of parts) {
    const f = p.frame
    const dx = (p.x - minX) * scale
    const dy = (p.y - minY) * scale
    if (p.flipX) {
      g.save()
      g.translate(dx + p.w * scale, dy)
      g.scale(-1, 1)
      g.drawImage(f.source.image, f.cutX, f.cutY, f.cutWidth, f.cutHeight, 0, 0, p.w * scale, p.h * scale)
      g.restore()
    } else {
      g.drawImage(f.source.image, f.cutX, f.cutY, f.cutWidth, f.cutHeight, dx, dy, p.w * scale, p.h * scale)
    }
  }
  return canvas
}
