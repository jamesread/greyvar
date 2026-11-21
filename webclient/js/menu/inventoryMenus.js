function itemTitle (itemId) {
  const def = window.gameState?.itemDefinitions?.get(itemId)
  return def?.title ?? itemId
}

/** How many of an item the player carries. */
function carried (item) {
  const slot = (window.gameState?.inventory ?? []).find((s) => s.definition === item)
  return slot?.count ?? 0
}

function recipeLabel (recipe) {
  const inputs = (recipe.inputs ?? [])
    .map((input) => {
      const need = input.count ?? 1
      return `{item:${input.item}:${need}:${carried(input.item) >= need ? 'ok' : 'short'}}`
    })
    .join(', ')
  const outputs = (recipe.outputs ?? [])
    .map((output) => `{item:${output.item}:${output.count ?? 1}}`)
    .join(', ')
  const title = recipe.title ?? recipe.id
  // As the stations show it: what it makes, then what it needs.
  return `${outputs} ${title}: ${inputs}`
}

function canCraftRecipe (recipe) {
  const inventory = window.gameState?.inventory ?? []
  const counts = new Map(inventory.map((slot) => [slot.definition, slot.count ?? 0]))

  for (const input of recipe.inputs ?? []) {
    const need = input.count ?? 1
    if ((counts.get(input.item) ?? 0) < need) {
      return false
    }
  }

  return true
}

export function buildInventoryMenuItems () {
  const items = window.gameState?.inventory ?? []
  if (items.length === 0) {
    return [{
      id: 'empty',
      type: 'text',
      text: 'Nothing here yet.'
    }]
  }

  // Choosing an item holds it (drawn in the player's hand); choosing the held
  // item puts it away. The server checks the item is really in the inventory.
  const held = localHeldItem()
  return items.map((slot, index) => {
    const isHeld = slot.definition === held
    return {
      id: `inv-${slot.definition}-${index}`,
      label: `{item:${slot.definition}:${slot.count ?? 1}} ${itemTitle(slot.definition)}${isHeld ? '  (held)' : ''}`,
      enabled: true,
      action: () => {
        window.serverConnection?.sendAppearanceRequest({ heldItem: isHeld ? '-' : slot.definition })
        window.menuSystem?.close()
      }
    }
  })
}

/** Item the local player is holding, from its sprite's current appearance. */
export function localHeldItem () {
  const gs = window.gameState
  const ent = gs?.gridScene?.entities?.[gs?.localPlayerEntityId]
  return ent?.img?.appearance?.heldItem || ent?.appearance?.heldItem || ''
}

export function buildCraftingMenuItems () {
  const recipes = window.gameState?.recipeDefinitions ?? []
  if (recipes.length === 0) {
    return [{
      id: 'no-recipes',
      type: 'text',
      text: 'No recipes yet.'
    }]
  }

  // A grid of what can be made: each its icon, green if you carry what it
  // needs, red if not; the focused one's needs show under the grid.
  return recipes.map((recipe) => ({
    id: `craft-${recipe.id}`,
    type: 'cell',
    item: recipe.outputs?.[0]?.item ?? recipe.id,
    count: recipe.outputs?.[0]?.count ?? 1,
    status: canCraftRecipe(recipe) ? 'ok' : 'short',
    label: recipeLabel(recipe),
    action: () => {
      window.serverConnection?.sendCraftRequest(recipe.id)
      window.menuSystem?.close()
    }
  }))
}

function menuBlocked () {
  return window.gameConsole?.isOpen?.()
}

// From an open menu (main -> Inventory) push it, so back returns there;
// from the Tab/C shortcuts (no menu open) it is the top level.
function openOrPush (ms, id) {
  if (ms.isOpen() && ms.currentMenuId() != null && ms.currentMenuId() !== id) {
    ms.navigateTo(id)
  } else {
    ms.open(id)
  }
}

export function openInventoryMenu () {
  if (menuBlocked()) {
    return
  }

  const ms = window.menuSystem
  if (ms == null) {
    return
  }

  ms.registerMenu({
    id: 'inventory',
    title: 'Inventory',
    subtitle: 'Collected items',
    items: buildInventoryMenuItems()
  })
  openOrPush(ms, 'inventory')
}

export function openCraftingMenu () {
  if (menuBlocked()) {
    return
  }

  const ms = window.menuSystem
  if (ms == null) {
    return
  }

  ms.registerMenu({
    id: 'crafting',
    title: 'Crafting',
    subtitle: 'Choose what to make',
    layout: 'grid',
    items: buildCraftingMenuItems()
  })
  openOrPush(ms, 'crafting')
}

export function registerInventoryMenus (menuSystem) {
  menuSystem.registerMenu({
    id: 'inventory',
    title: 'Inventory',
    subtitle: 'Collected items',
    items: []
  })

  menuSystem.registerMenu({
    id: 'crafting',
    title: 'Crafting',
    subtitle: 'Choose what to make',
    layout: 'grid',
    items: []
  })

  return {
    openInventory: () => openInventoryMenu(),
    openCrafting: () => openCraftingMenu()
  }
}
