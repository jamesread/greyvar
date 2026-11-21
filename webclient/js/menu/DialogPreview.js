// A large live preview of the local player beside a customization dialog
// (tailor, skin tone, hairdresser): it shows the player as they would look
// with the focused option applied, drawn into the UI layer.
import LayeredSprite from '../sprites/LayeredSprite.js'
import { getRig, sizeOf } from '../sprites/PlayerRig.js'
import { applyWear } from '../sprites/appearance.js'
import { spriteCanvas } from '../ui/spriteCanvas.js'

// The preview's size on screen (about 136 px whatever the character size).
export const PREVIEW_PX = 136

/** The local player's current look, from their sprite. */
export function localAppearance () {
  const gs = window.gameState
  const ent = gs?.gridScene?.entities?.[gs?.localPlayerEntityId]
  return ent?.img?.appearance ?? ent?.appearance ?? null
}

/**
 * @param {{doc: Document, aside: HTMLElement}} ctx where to draw it
 * @param {(itemId: string) => object|null} wearFor the wear of a menu item (null: none)
 */
export function createDialogPreview ({ doc, aside }, wearFor) {
  const scene = window.gameState?.gridScene
  const base = localAppearance()
  const rig = scene != null && base != null ? getRig(scene, sizeOf(base)) : null
  if (rig == null) {
    return null
  }
  // Built off the display list: only its texture frames are copied.
  const sprite = new LayeredSprite(scene, 0, 0, rig, base, rig.initialState,
    (itemId) => window.gameState?.itemDefinitions?.get(itemId))
  const card = doc.createElement('figure')
  card.className = 'gv-card gv-frame'
  card.style.margin = '0'
  const caption = doc.createElement('figcaption')
  caption.className = 'gv-card-caption'
  caption.textContent = 'Preview'
  const slot = doc.createElement('div')
  card.append(caption, slot)
  aside.appendChild(card)
  const draw = () => {
    const c = spriteCanvas(doc, sprite, PREVIEW_PX)
    slot.replaceChildren(...(c ? [c] : []))
    if (c) {
      c.setAttribute('role', 'img')
      c.setAttribute('aria-label', 'How you would look')
    }
  }
  draw()
  return {
    focus (itemId) {
      sprite.setAppearance(applyWear(rig, base, wearFor(itemId)))
      draw()
    },
    destroy () {
      sprite.destroy?.()
    }
  }
}
