import { describe, it, expect, vi, afterEach } from 'vitest'
import { consoleTextToCopy, copyToClipboard } from './clipboard.js'

describe('cp', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('copies the output without its own echo, or only the last N lines', () => {
    const lines = ['> sfx', 'sound effects: on', '  swing: loaded', '> cp']
    expect(consoleTextToCopy(lines)).toBe('> sfx\nsound effects: on\n  swing: loaded')
    expect(consoleTextToCopy(lines, '2')).toBe('sound effects: on\n  swing: loaded')
    expect(consoleTextToCopy(lines, 'x')).toBe('> sfx\nsound effects: on\n  swing: loaded')
    expect(consoleTextToCopy(['> cp'])).toBe('')
  })

  it('writes to the clipboard', async () => {
    const writeText = vi.fn(() => Promise.resolve())
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    expect(await copyToClipboard('hello')).toBe(true)
    expect(writeText).toHaveBeenCalledWith('hello')
  })
})
