# UI rules

Menus, NPC dialogs and the HUD share one visual design and one input
model. Code: `webclient/js/ui` (the layer, tokens, controls, focus, input,
dialog box, settings) and `webclient/js/menu` (the menus). The HUD is drawn
by Phaser, but its colours and font come from the same tokens
(`menu/MenuTheme.js`). GDD section 4 has the summary.

## Look

- **Pixel frame:** a dark outer line, the teal frame and an inner line on a
  night-blue panel (`.gv-frame`). There are no rounded corners and no soft
  shadows other than the drop line.
- **Font:** Pixelify Sans (OFL, bundled with `@fontsource`). A **Plain**
  font setting uses the system sans-serif.
- **Colours** live only in `ui/tokens.js`. That file holds two themes,
  standard and high contrast, and CSS reads them as `--gv-*` variables.
  Don't write colours anywhere else.
- **Requirements** (crafting ingredients, project materials, rift supplies,
  prices) are green with a tick when the player has enough and red with a
  cross when not: `{item:planks:6:ok}` / `{item:planks:6:short}` (`itemNeed`
  in Go). The colours are tokens (`ok`, `short`) with tested contrast, and
  the mark and spoken text ("6 planks, missing") carry it too.
- **Item amounts:** "6x" and the item's icon, never "Planks x6". The server
  writes `{item:planks:6}` (`itemAmount` in Go); Lua scripts can too. The
  client renders it (`ui/richText.js`).
- **NPC dialogs** use the dialog box (`ui/dialogBox.js`), not a menu:
  nameplate, portrait, text that types out, pages, then choices.

## Accessibility (required)

| Rule | How |
|---|---|
| Text contrast is at least 4.5:1, and controls and focus at least 3:1 (WCAG 2.2 AA) | every pair is listed in `CONTRAST_PAIRS` and tested (`tokens.test.js`); add new colours there |
| Text is 16px or larger (18px body, 22px titles); the HUD is never below 14px | `SIZES`; text scales up to 200% in Settings, so layouts must wrap rather than clip |
| Touch targets are at least 44x44px | `.gv-item` min-height, segments, slider track, HUD buttons |
| States are never shown by colour alone | selected: a check mark; disabled: a cross, italics and a reason line; focus: a ring |
| Focus is always visible and follows reading order | `FocusList`: roving tabindex and DOM focus, scrolled into view |
| Everything works by keys, gamepad, mouse and touch | `ui/input.js` and `controller.js` turn each into the same actions |
| Screen readers get roles, names and values | menus are `dialog`/`menu`/`menuitem`, with `radiogroup`/`radio` and `slider` (`aria-valuetext`); `a11y.test.js` checks every menu |
| Dialog text and HUD messages are announced | `announce()` (an `aria-live` region) |
| Motion is optional | `prefers-reduced-motion` or the setting: text shows at once, no bobbing |
| Readable text is never greyed out | use `{type: 'text'}` items for information, not disabled items |

## Controls

Menu items are specs (see `menu/MenuSystem.js`):

```js
{ id, label, detail, enabled, reason, action(ctx), submenu }   // list item
{ type: 'yesno', label, value, onChange }                      // on/off
{ type: 'radio', label, options: [{value, label}], value, onChange }
{ type: 'slider', label, min, max, step, value, format, onChange }
{ type: 'text', text } / { type: 'heading', text }
{ type: 'cell', item, count, status: 'ok'|'short', label, action }  // grid cell
```

**Item grids** (crafting: the Crafting menu and the station dialogs): a menu
or dialog with `layout: 'grid'` shows its `cell` items as a 5-wide grid of
item icons, green with a tick when it can be made and red with a cross when
not, and the focused cell's `label` (what it needs, each requirement green
or red) on a line under the grid. Arrows / d-pad move in 2D; choose makes
it. On touch the first tap selects a cell (showing its needs) and the
second makes it. The server marks a dialog node `Layout: "grid"` and each
option's `Item` and `Status`.

`label`, `detail`, `enabled` and `value` may be functions, which are read
each time the menu draws.

## Input

| | Keys | Gamepad | Mouse | Touch |
|---|---|---|---|---|
| Move | arrows, WASD, Tab / Shift-Tab | d-pad, left stick | hover | |
| Choose | Enter, Space, E | A | click | tap |
| Back | Esc, Backspace (Left in submenus) | B | click outside | tap outside |
| Change a radio or slider | Left / Right | d-pad left / right | click a segment, drag | tap, drag |
| Dialog: skip text, next page | Enter / E | A | click | tap |
| Music on/off, fullscreen (anywhere) | M, F | | Settings, Menu | Settings, Menu |
