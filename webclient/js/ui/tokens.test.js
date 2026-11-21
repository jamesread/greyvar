import { describe, expect, it } from 'vitest'
import { CONTRAST_PAIRS, HIGH_CONTRAST_PAIRS, SIZES, THEMES, contrast, cssVariables } from './tokens.js'

describe('UI tokens', () => {
  it('computes WCAG contrast', () => {
    expect(contrast('#ffffff', '#000000')).toBeCloseTo(21, 1)
    expect(contrast('#777777', '#ffffff')).toBeCloseTo(4.48, 1)
  })

  for (const [name, theme] of Object.entries(THEMES)) {
    for (const [fg, bg, min] of CONTRAST_PAIRS) {
      it(`${name}: ${fg} on ${bg} is at least ${min}:1`, () => {
        expect(theme[fg], fg).toBeDefined()
        expect(theme[bg], bg).toBeDefined()
        expect(contrast(theme[fg], theme[bg])).toBeGreaterThanOrEqual(min)
      })
    }
  }

  for (const [fg, bg, min] of HIGH_CONTRAST_PAIRS) {
    it(`high: ${fg} on ${bg} is at least ${min}:1`, () => {
      expect(contrast(THEMES.high[fg], THEMES.high[bg])).toBeGreaterThanOrEqual(min)
    })
  }

  it('keeps text readable and targets touchable', () => {
    expect(SIZES.small).toBeGreaterThanOrEqual(16)
    expect(SIZES.target).toBeGreaterThanOrEqual(44)
  })

  it('makes CSS variables', () => {
    const v = cssVariables(THEMES.standard, { textScale: 1.5, font: 'plain' })
    expect(v['--gv-text-secondary']).toBe('#c9d1e8')
    expect(v['--gv-text-scale']).toBe('1.5')
    expect(v['--gv-font']).toContain('system-ui')
  })
})
