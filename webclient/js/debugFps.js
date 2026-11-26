// `debug fps`: the frame rate, bottom-left of the screen (above `debug pos`
// when both are on). Remembered across reloads like `debug pos`.
//
// Besides the average it shows what averages hide, over the last second:
// the longest frame (a hitch), and the server's messages: how many, the
// longest gap between two, the largest, and the longest JSON parse.

import { THEMES } from './ui/tokens.js'
import { isDebugPosEnabled } from './debugPos.js'

const KEY = 'greyvar.debugFps'
// Redraw the text a few times a second: readable, and no DOM churn per frame.
const REFRESH_MS = 250
let enabled = readStored()
let el = null
let lastText = ''
let lastAt = 0

const WINDOW_MS = 1000
const frames = [] // {at, ms}
const messages = [] // {at, bytes, parseMs}

function trim (list, now) {
  while (list.length > 0 && now - list[0].at > WINDOW_MS) {
    list.shift()
  }
}

/** Record one rendered frame's duration (ms). */
export function noteFrame (ms, now = performance.now()) {
  if (!enabled) {
    return
  }
  frames.push({ at: now, ms })
  trim(frames, now)
}

/** Record one server message: its size and how long it took to parse. */
export function noteServerMessage (bytes, parseMs, now = performance.now()) {
  if (!enabled) {
    return
  }
  messages.push({ at: now, bytes, parseMs })
  trim(messages, now)
}

/**
 * The last second's figures from frame and message samples ({at, ms} and
 * {at, bytes, parseMs}, oldest first).
 */
export function windowStats (frameSamples, messageSamples, now) {
  const recentFrames = frameSamples.filter((f) => now - f.at <= WINDOW_MS)
  const recent = messageSamples.filter((m) => now - m.at <= WINDOW_MS)
  let maxGap = 0
  for (let i = 1; i < recent.length; i++) {
    maxGap = Math.max(maxGap, recent[i].at - recent[i - 1].at)
  }
  if (recent.length > 0) {
    maxGap = Math.max(maxGap, now - recent[recent.length - 1].at)
  }
  return {
    maxFrameMs: recentFrames.reduce((a, f) => Math.max(a, f.ms), 0),
    msgsPerSec: recent.length,
    maxGapMs: maxGap,
    maxBytes: recent.reduce((a, m) => Math.max(a, m.bytes), 0),
    maxParseMs: recent.reduce((a, m) => Math.max(a, m.parseMs), 0)
  }
}

function kb (bytes) {
  return bytes < 1024 ? `${bytes} B` : `${(bytes / 1024).toFixed(1)} KB`
}

/** The second line: hitches and the network, from windowStats. */
export function formatDebugStats (st) {
  return `worst frame ${Math.round(st.maxFrameMs)} ms  |  net ${st.msgsPerSec}/s, gap ${Math.round(st.maxGapMs)} ms, ` +
    `max ${kb(st.maxBytes)}, parse ${st.maxParseMs.toFixed(1)} ms`
}

function readStored () {
  try {
    return globalThis.localStorage?.getItem(KEY) === '1'
  } catch {
    return false
  }
}

function writeStored (on) {
  try {
    globalThis.localStorage?.setItem(KEY, on ? '1' : '0')
  } catch {
    // Blocked storage: the toggle just won't be remembered.
  }
}

/** One line: frames per second and the frame time they mean. */
export function formatDebugFps (fps) {
  if (fps == null || !Number.isFinite(fps) || fps <= 0) {
    return 'fps: --'
  }
  return `${Math.round(fps)} fps  (${(1000 / fps).toFixed(1)} ms)`
}

export function isDebugFpsEnabled () {
  return enabled
}

export function toggleDebugFps () {
  enabled = !enabled
  writeStored(enabled)
  if (!enabled) {
    el?.remove()
    el = null
    lastText = ''
  }
  frames.length = 0
  messages.length = 0
  return `debug fps ${enabled ? 'on' : 'off'}`
}

/** Called every frame by GridScene. */
export function updateDebugFps (scene, now = performance.now()) {
  if (!enabled || typeof document === 'undefined') {
    return
  }
  if (el == null) {
    const theme = THEMES.standard
    el = document.createElement('div')
    el.id = 'greyvar-debug-fps'
    Object.assign(el.style, {
      position: 'fixed',
      left: '8px',
      padding: '4px 8px',
      background: theme.panel,
      color: theme.text,
      font: '12px monospace',
      whiteSpace: 'pre',
      borderRadius: '4px',
      zIndex: 1000,
      pointerEvents: 'none'
    })
    document.body.appendChild(el)
    lastAt = 0
  }
  noteFrame(scene.game?.loop?.delta ?? 0, now)
  el.style.bottom = isDebugPosEnabled() ? '36px' : '8px'
  if (now - lastAt < REFRESH_MS) {
    return
  }
  lastAt = now
  const text = formatDebugFps(scene.game?.loop?.actualFps) + '\n' +
    formatDebugStats(windowStats(frames, messages, now))
  if (text !== lastText) {
    el.textContent = text
    lastText = text
  }
}
