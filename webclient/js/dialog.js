// NPC conversations: the server sends a Dialog (speaker, text, options); it
// shows as a dialog box (ui/dialogBox.js), and picking an option answers
// with a DialogChoiceRequest.
// The server sends the next step, or the option ends the conversation.

import { createDialogPreview } from './menu/DialogPreview.js'

export const DIALOG_MENU_ID = 'dialog'

/** Whether a Dialog step offers look changes (tailor, skin tone, hair). */
export function offersWear (dialog) {
  return (dialog?.options ?? []).some((o) => Object.keys(o.wear ?? {}).length > 0)
}

/**
 * Menu config for a server Dialog message. With createPreview, steps that
 * offer look changes show a live preview of the focused option.
 */
export function dialogMenu (dialog, send, close, createPreview = null) {
  const wearFor = (itemId) => {
    const index = Number(String(itemId ?? '').replace('option-', ''))
    return dialog.options?.[index]?.wear ?? null
  }
  return {
    id: DIALOG_MENU_ID,
    kind: 'dialog',
    layout: dialog.layout || null,
    // A shop: the rift coins the player can spend, shown in the top left.
    coins: dialog.showCoins ? Number(dialog.coins ?? 0) : null,
    dialog: { entityId: Number(dialog.entityId ?? 0), node: dialog.node ?? '', speaker: dialog.speaker ?? '' },
    title: dialog.speaker ?? '',
    subtitle: dialog.text ?? '',
    decorate: createPreview != null && offersWear(dialog)
      ? (ctx) => createPreview(ctx, wearFor)
      : null,
    items: (dialog.options ?? []).map((option, index) => ({
      id: `option-${index}`,
      // Grid layouts (crafting): options with an item are icon cells.
      ...(dialog.layout === 'grid' && option.item
        ? { type: 'cell', item: option.item, status: option.status || null, count: leadingCount(option.label) }
        : {}),
      label: option.label ?? '',
      action: () => {
        send(dialog.entityId, dialog.node, index)
        if (option.ends) {
          close()
        }
      }
    }))
  }
}

/** The count of the label's first item token ("{item:planks:3} ..." -> 3). */
export function leadingCount (label) {
  const m = /^\{item:[A-Za-z0-9_]+:(\d+)/.exec(label ?? '')
  return m ? Number(m[1]) : 1
}

/**
 * Whether a Dialog is the open one coming back after a choice (the same
 * speaker and step: a shop, a station's crafting, a project after buying,
 * making or giving): it refreshes in place instead of starting over.
 */
export function isDialogRefresh (open, dialog) {
  return open != null && dialog != null &&
    open.entityId === Number(dialog.entityId ?? 0) &&
    open.node === (dialog.node ?? '') &&
    open.speaker === (dialog.speaker ?? '')
}

export function showDialog (dialog) {
  const ms = window.menuSystem
  if (ms == null || dialog == null) {
    return
  }
  const open = ms.currentMenuId() === DIALOG_MENU_ID ? ms.getMenu(DIALOG_MENU_ID)?.dialog : null
  const refresh = isDialogRefresh(open, dialog)
  ms.registerMenu({
    ...dialogMenu(
      dialog,
      (entityId, node, option) => window.serverConnection?.sendDialogChoice(entityId, node, option),
      () => ms.close(),
      createDialogPreview
    ),
    // Buying the same thing again and again: the result shows at once
    // over the same choices, still on the one just picked.
    refresh
  })
  if (refresh) {
    ms.render()
  } else {
    ms.open(DIALOG_MENU_ID)
  }
}
