// The Quests menu: the player's quest log, set by the server's game mode
// (ServerUpdate.questLog; server lua_quests.go and the quests Lua library).
// Active quests first, then finished ones; choosing a quest shows its steps.

export function questMenuItems (quests) {
  const list = quests ?? []
  if (list.length === 0) {
    return [{ id: 'none', type: 'text', text: 'No quests yet.' }]
  }
  const active = list.filter(q => !q.done)
  const done = list.filter(q => q.done)
  return [...active, ...done].map(q => {
    const current = (q.steps ?? []).find(s => !s.done)
    const label = q.done
      ? `${q.title}  (done)`
      : current ? `${q.title}: ${current.text}` : q.title
    return {
      id: `quest-${q.id}`,
      label,
      enabled: true,
      action: ({ menuSystem: ms }) => openQuestDetail(ms, q)
    }
  })
}

export function questDetailItems (quest) {
  const items = []
  if (quest.text) {
    items.push({ id: 'text', type: 'text', text: quest.text })
  }
  for (const [i, step] of (quest.steps ?? []).entries()) {
    items.push({ id: `step-${i}`, type: 'text', text: `${step.done ? '\u2713 Done:' : '\u25b8 Next:'} ${step.text}` })
  }
  return items
}

function openQuestDetail (ms, quest) {
  ms.registerMenu({
    id: 'quest',
    title: quest.title,
    subtitle: quest.done ? 'Finished' : 'In progress',
    items: questDetailItems(quest)
  })
  ms.navigateTo('quest')
}

export function registerQuestsMenu (ms) {
  ms.registerMenu({
    id: 'quests',
    title: 'Quests',
    subtitle: 'What you are working on',
    items: questMenuItems(window.gameState?.quests)
  })
}

/** A new quest log from the server: keep it, and redraw the menu if open. */
export function onQuestLog (log) {
  if (window.gameState == null) {
    return
  }
  window.gameState.quests = (log.quests ?? []).map(q => ({
    id: q.id ?? '',
    title: q.title ?? '',
    text: q.text ?? '',
    done: q.done === true,
    steps: (q.steps ?? []).map(s => ({ text: s.text ?? '', done: s.done === true }))
  }))
  const ms = window.menuSystem
  if (ms == null) {
    return
  }
  registerQuestsMenu(ms)
  if (ms.isOpen?.() && ms.currentMenuId?.() === 'quests') {
    ms.render()
  }
}
