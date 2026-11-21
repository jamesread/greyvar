import { describe, expect, it } from 'vitest'
import { questDetailItems, questMenuItems } from './questsMenu.js'

describe('quests menu', () => {
  it('says when there are none', () => {
    expect(questMenuItems([])[0]).toMatchObject({ type: 'text', text: 'No quests yet.' })
  })

  it('lists active quests with their next step, then finished ones', () => {
    const items = questMenuItems([
      { id: 'a', title: 'Old', done: true, steps: [{ text: 'x', done: true }] },
      { id: 'b', title: 'Letter', done: false, steps: [{ text: 'Beach', done: true }, { text: 'Wood (1/2)', done: false }] }
    ])
    expect(items.map(i => i.label)).toEqual(['Letter: Wood (1/2)', 'Old  (done)'])
    expect(items.every(i => i.enabled)).toBe(true)
  })

  it('shows a quest text and its steps', () => {
    const items = questDetailItems({ title: 'Letter', text: 'Herman lost it.', steps: [{ text: 'Beach', done: true }, { text: 'Wood', done: false }] })
    expect(items.map(i => i.text)).toEqual(['Herman lost it.', '\u2713 Done: Beach', '\u25b8 Next: Wood'])
  })
})
