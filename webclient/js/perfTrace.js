// Tracing movement jitter: whose is a hitch?
//
// Always on and cheap: the last 30 seconds of rendered frames, server
// messages (each with the server's FrameStats: frame number, send time,
// how late and slow that frame was, who held the server lock; server
// frame_stats.go) and notable client events (a seam crossing, a map baked,
// a new scene) are kept in memory. A hitch, a long rendered frame or a
// long gap between server messages, is put down to:
//
//   server   the server sent late too (a slow or late frame, the lock held)
//   network  the server sent on time, but the updates arrived bunched
//   client   this page was busy (a long frame: what ran in it)
//
// `debug trace [seconds]` records a stretch and saves it as JSON with a
// summary; `debug hitches` prints each hitch to the browser console.

const KEEP_MS = 30000
const FRAME_INTERVAL_MS = 1000 / 15
// A rendered frame this long is a visible stall (three 60Hz frames).
export const HITCH_FRAME_MS = 50
// Updates come every 66ms; a gap this long shows as a stutter.
export const HITCH_GAP_MS = 150

const frames = [] // {at, ms}
const messages = [] // {at, bytes, parseMs, handleMs, st}
const events = [] // {at, name, ms?, detail?}
const hitches = [] // {at, kind, ms, cause, why, ...}
let keepFrom = null // while tracing: keep everything since
let lastFrameAt = null
let skipNextFrame = false
let logHitches = false

function nowMs () {
  return performance.now()
}

function trim (list, now) {
  const from = keepFrom != null ? Math.min(keepFrom, now - KEEP_MS) : now - KEEP_MS
  let n = 0
  while (n < list.length && list[n].at < from) {
    n++
  }
  if (n > 0) {
    list.splice(0, n)
  }
}

function hidden () {
  return typeof document !== 'undefined' && document.visibilityState === 'hidden'
}

if (typeof document !== 'undefined') {
  // A hidden tab stops drawing: its long "frame" is not a hitch.
  document.addEventListener('visibilitychange', () => {
    perfEvent('visibility', { detail: document.visibilityState })
    skipNextFrame = true
  })
}

/** A notable client event (a seam crossing, a bake), with its time taken. */
export function perfEvent (name, { ms = null, detail = null, now = nowMs() } = {}) {
  events.push({ at: now, name, ms, detail })
  trim(events, now)
}

/**
 * Called once per rendered frame (GridScene.update): times the frame since
 * the last, and records a long one as a hitch.
 */
export function noteRenderFrame (now = nowMs()) {
  if (lastFrameAt == null || skipNextFrame || hidden()) {
    lastFrameAt = now
    skipNextFrame = false
    return
  }
  const ms = now - lastFrameAt
  lastFrameAt = now
  frames.push({ at: now, ms })
  trim(frames, now)
  if (ms >= HITCH_FRAME_MS) {
    addHitch({ at: now, kind: 'frame', ms, ...blameFrame(now, ms, messages, events) })
  }
}

/**
 * A server message: its size, how long parsing and handling it took, and
 * its FrameStats. A long gap since the one before is a hitch.
 */
export function noteMessage ({ bytes = 0, parseMs = 0, handleMs = 0, stats = null }, now = nowMs()) {
  const prev = messages[messages.length - 1]
  const msg = { at: now, bytes, parseMs, handleMs, st: stats }
  messages.push(msg)
  trim(messages, now)
  // The slow frame's phases come with the update after it.
  const pending = hitches.findLast?.((h) => h.awaitPhases === stats?.frame - 1)
  if (pending != null) {
    pending.phases = stats?.prevPhases ?? []
    delete pending.awaitPhases
  }
  if (prev != null && !hidden() && now - prev.at >= HITCH_GAP_MS) {
    const h = { at: now, kind: 'gap', ms: now - prev.at, ...blameGap(prev, msg, frames) }
    if (h.cause === 'server' && stats?.frame != null) {
      h.awaitPhases = stats.frame
    }
    addHitch(h)
  }
}

function addHitch (h) {
  hitches.push(h)
  trim(hitches, h.at)
  if (logHitches) {
    console.warn(`[hitch] ${describeHitch(h)}`)
  }
}

/**
 * Whose is a gap between two server messages? prev and cur: {at, st}
 * (st: FrameStats). renderFrames: [{at, ms}].
 */
export function blameGap (prev, cur, renderFrames) {
  const gap = cur.at - prev.at
  const st = cur.st
  const ps = prev.st
  if (st?.sentAtMs != null && ps?.sentAtMs != null) {
    const serverGap = st.sentAtMs - ps.sentAtMs
    const skipped = Math.max(0, (st.frame ?? 0) - (ps.frame ?? 0) - 1)
    if (serverGap >= gap * 0.6 || serverGap >= HITCH_GAP_MS) {
      return { cause: 'server', why: serverWhy(st, serverGap, skipped), frame: st.frame }
    }
  }
  // Sent on time but arrived late: this page was busy, or the network.
  const busy = renderFrames.filter((f) => f.at > prev.at && f.at - f.ms < cur.at && f.ms >= gap * 0.5)
  if (busy.length > 0) {
    const worst = busy.reduce((a, f) => (f.ms > a.ms ? f : a))
    return { cause: 'client', why: `the page was busy (a ${Math.round(worst.ms)} ms frame) while updates waited` }
  }
  const queued = st?.queued ?? 0
  return {
    cause: 'network',
    why: queued > 0
      ? `sent on time, arrived late (the server had ${queued} more queued for this client)`
      : 'sent on time, arrived late'
  }
}

function serverWhy (st, serverGap, skipped) {
  const parts = [`the server sent ${Math.round(serverGap)} ms apart`]
  if (skipped > 0) {
    parts.push(`${skipped} frame${skipped === 1 ? '' : 's'} skipped`)
  }
  const ms = (us) => `${Math.round((us ?? 0) / 1000)} ms`
  if ((st.lockWaitUs ?? 0) >= 5000) {
    parts.push(`waited ${ms(st.lockWaitUs)} for the lock` + (st.lockHolder ? ` (held by ${st.lockHolder}, ${ms(st.lockHeldUs)})` : ''))
  } else if ((st.lateUs ?? 0) >= 20000) {
    parts.push(`the frame started ${ms(st.lateUs)} late`)
  }
  if ((st.buildUs ?? 0) >= 20000) {
    parts.push(`the frame took ${ms(st.buildUs)}`)
  }
  if ((st.prevTookUs ?? 0) >= 66000) {
    parts.push(`the frame before took ${ms(st.prevTookUs)}`)
  }
  return parts.join(', ')
}

/** What ran in a long rendered frame ending at `at`: a message handled, an event. */
export function blameFrame (at, ms, msgs, evs) {
  const from = at - ms
  const handled = msgs.filter((m) => m.at >= from && m.at <= at && (m.handleMs + m.parseMs) >= ms * 0.3)
  if (handled.length > 0) {
    const m = handled.reduce((a, b) => (b.handleMs + b.parseMs > a.handleMs + a.parseMs ? b : a))
    return { cause: 'client', why: `handling a ${Math.round(m.bytes / 1024)} KB update took ${Math.round(m.parseMs + m.handleMs)} ms` }
  }
  const during = evs.filter((e) => e.at >= from && e.at <= at)
  if (during.length > 0) {
    const names = [...new Set(during.map((e) => e.name + (e.detail != null ? ` ${e.detail}` : '')))]
    return { cause: 'client', why: `during ${names.join(', ')}` }
  }
  return { cause: 'client', why: 'rendering or the browser (nothing traced ran)' }
}

export function describeHitch (h) {
  const what = h.kind === 'frame' ? `${Math.round(h.ms)} ms frame` : `${Math.round(h.ms)} ms without updates`
  const phases = (h.phases ?? []).length > 0
    ? `; slow phases: ${h.phases.map((p) => `${p.name} ${Math.round(p.us / 1000)} ms`).join(', ')}`
    : ''
  return `${what}: ${h.cause}: ${h.why}${phases}`
}

function percentile (sorted, p) {
  if (sorted.length === 0) {
    return 0
  }
  return sorted[Math.min(sorted.length - 1, Math.floor(p * sorted.length))]
}

/** Figures for a recorded stretch (the trace's summary). */
export function summarize ({ frames: fs, messages: ms, hitches: hs }) {
  const ft = fs.map((f) => f.ms).sort((a, b) => a - b)
  const gaps = []
  for (let i = 1; i < ms.length; i++) {
    gaps.push(ms[i].at - ms[i - 1].at)
  }
  gaps.sort((a, b) => a - b)
  const maxOf = (key) => ms.reduce((a, m) => Math.max(a, m.st?.[key] ?? 0), 0) / 1000
  const byCause = {}
  for (const h of hs) {
    byCause[h.cause] = (byCause[h.cause] ?? 0) + 1
  }
  return {
    frames: ft.length,
    fps: ft.length > 0 ? 1000 / (ft.reduce((a, b) => a + b, 0) / ft.length) : 0,
    frameMs: { p50: percentile(ft, 0.5), p95: percentile(ft, 0.95), p99: percentile(ft, 0.99), max: ft[ft.length - 1] ?? 0 },
    updates: ms.length,
    gapMs: { p50: percentile(gaps, 0.5), p95: percentile(gaps, 0.95), max: gaps[gaps.length - 1] ?? 0 },
    maxBytes: ms.reduce((a, m) => Math.max(a, m.bytes), 0),
    maxHandleMs: ms.reduce((a, m) => Math.max(a, m.parseMs + m.handleMs), 0),
    server: {
      maxFrameMs: maxOf('prevTookUs'),
      maxLateMs: maxOf('lateUs'),
      maxLockWaitMs: maxOf('lockWaitUs'),
      maxIntervalMs: maxOf('intervalUs')
    },
    hitches: hs.length,
    hitchesByCause: byCause
  }
}

/** Summary lines for the console. */
export function formatSummary (sum, worst) {
  const r = (v) => Math.round(v)
  const lines = [
    `frames ${sum.frames}, ${r(sum.fps)} fps; frame ms p50 ${r(sum.frameMs.p50)} p95 ${r(sum.frameMs.p95)} p99 ${r(sum.frameMs.p99)} max ${r(sum.frameMs.max)}`,
    `updates ${sum.updates} (every ${r(FRAME_INTERVAL_MS)} ms); gap ms p50 ${r(sum.gapMs.p50)} p95 ${r(sum.gapMs.p95)} max ${r(sum.gapMs.max)}; ` +
      `largest ${(sum.maxBytes / 1024).toFixed(1)} KB, slowest handled in ${r(sum.maxHandleMs)} ms`,
    `server: slowest frame ${r(sum.server.maxFrameMs)} ms, latest start ${r(sum.server.maxLateMs)} ms, ` +
      `longest lock wait ${r(sum.server.maxLockWaitMs)} ms, longest interval ${r(sum.server.maxIntervalMs)} ms`,
    `hitches ${sum.hitches}` + (sum.hitches > 0
      ? ` (${Object.entries(sum.hitchesByCause).map(([c, n]) => `${c} ${n}`).join(', ')})`
      : '')
  ]
  for (const h of worst) {
    lines.push(`  ${describeHitch(h)}`)
  }
  return lines
}

/** Everything recorded since `from` (performance.now() ms). */
export function snapshot (from) {
  const since = (list) => list.filter((e) => e.at >= from).map(({ awaitPhases, ...e }) => e)
  return { frames: since(frames), messages: since(messages), events: since(events), hitches: since(hitches) }
}

/**
 * Record `seconds` (up to a minute), then resolve with the trace (data
 * and summary). Meanwhile nothing recorded since its start is dropped.
 */
export function recordTrace (seconds, onDone) {
  const from = nowMs()
  keepFrom = from
  return new Promise((resolve) => {
    setTimeout(() => {
      keepFrom = null
      const data = snapshot(from)
      const summary = summarize(data)
      const trace = {
        recordedAt: new Date().toISOString(),
        seconds,
        userAgent: globalThis.navigator?.userAgent ?? null,
        cameraMode: globalThis.window?.gameState?.cameraMode ?? null,
        grid: globalThis.window?.gameState?.grid?.gridId ?? null,
        summary,
        ...data
      }
      onDone?.(trace)
      resolve(trace)
    }, seconds * 1000)
  })
}

/** The worst few hitches of a trace, longest first. */
export function worstHitches (hs, n = 5) {
  return [...hs].sort((a, b) => b.ms - a.ms).slice(0, n)
}

export function toggleHitchLog () {
  logHitches = !logHitches
  return `debug hitches ${logHitches ? 'on: each hitch goes to the browser console' : 'off'}`
}

/** For tests: forget everything. */
export function resetPerfTrace () {
  frames.length = 0
  messages.length = 0
  events.length = 0
  hitches.length = 0
  keepFrom = null
  lastFrameAt = null
  skipNextFrame = false
}

export function recentHitches () {
  return hitches.map(({ awaitPhases, ...h }) => h)
}
