// `cp`: copy the game console's output to the system clipboard, e.g. to
// paste a `sfx` status or an error into a bug report.

/**
 * The console text `cp` copies: every line (or the last n), without the
 * `cp` command's own echo, which is the last line when it runs.
 */
export function consoleTextToCopy (lines, n) {
  const out = lines.slice(0, -1)
  const count = Number.parseInt(n, 10)
  const picked = Number.isFinite(count) && count > 0 ? out.slice(-count) : out
  return picked.join('\n')
}

/** Put text on the clipboard; resolves true when it worked. */
export async function copyToClipboard (text) {
  if (globalThis.navigator?.clipboard?.writeText != null) {
    try {
      await globalThis.navigator.clipboard.writeText(text)
      return true
    } catch {
      // not allowed here (e.g. no focus): try the old way
    }
  }
  if (typeof document === 'undefined') {
    return false
  }
  const area = document.createElement('textarea')
  area.value = text
  area.setAttribute('readonly', '')
  Object.assign(area.style, { position: 'fixed', top: '-1000px', opacity: '0' })
  document.body.appendChild(area)
  area.select()
  let ok = false
  try {
    ok = document.execCommand('copy')
  } catch {
    ok = false
  }
  area.remove()
  return ok
}
