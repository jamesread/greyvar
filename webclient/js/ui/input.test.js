import { describe, expect, it } from 'vitest'
import { GamepadNav, keyAction, pointerMode } from './input.js'

const pad = (buttons = [], axes = [0, 0]) => ({
  buttons: Array.from({ length: 16 }, (_, i) => ({ pressed: buttons.includes(i) })),
  axes
})

describe('UI input', () => {
  it('maps keys to actions', () => {
    expect(keyAction({ code: 'ArrowDown' })).toBe('down')
    expect(keyAction({ code: 'KeyW' })).toBe('up')
    expect(keyAction({ code: 'Enter' })).toBe('choose')
    expect(keyAction({ code: 'KeyE' })).toBe('choose')
    expect(keyAction({ code: 'Escape' })).toBe('back')
    expect(keyAction({ code: 'Tab', shiftKey: true })).toBe('prev')
    expect(keyAction({ key: 'd' })).toBe('right')
    expect(keyAction({ code: 'KeyQ' })).toBe(null)
  })

  it('turns gamepad presses into actions, repeating held directions', () => {
    const nav = new GamepadNav()
    expect(nav.poll(0, [pad([13])])).toEqual(['down'])
    expect(nav.poll(100, [pad([13])])).toEqual([]) // held, not yet repeating
    expect(nav.poll(400, [pad([13])])).toEqual(['down'])
    expect(nav.poll(450, [pad([13])])).toEqual([])
    expect(nav.poll(540, [pad([13])])).toEqual(['down'])
    expect(nav.poll(600, [pad([])])).toEqual([])
    expect(nav.poll(700, [pad([0])])).toEqual(['choose'])
    expect(nav.poll(1500, [pad([0])])).toEqual([]) // choose never repeats
    expect(nav.poll(1600, [pad([], [0, -0.9])])).toEqual(['up']) // stick
    expect(nav.poll(1700, [pad([1])])).toEqual(['back'])
  })

  it('knows touch from mouse', () => {
    expect(pointerMode({ pointerType: 'touch' })).toBe('touch')
    expect(pointerMode({ pointerType: 'mouse' })).toBe('mouse')
  })
})
