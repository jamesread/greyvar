// Keys that work anywhere (in the world, in menus and dialogs): M mutes or
// unmutes the music, F toggles fullscreen. Not while typing (the console,
// text fields), with Ctrl/Alt/Meta held, or on key repeat.
import { announce } from './ui/layer.js'

export function globalKeyAction (ev) {
  if (ev.repeat || ev.ctrlKey || ev.altKey || ev.metaKey) {
    return null
  }
  const t = ev.target
  if (t != null && (t.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(t.tagName))) {
    return null
  }
  if (globalThis.window?.gameConsole?.isOpen?.()) {
    return null
  }
  if (ev.code === 'KeyM') {
    return 'mute'
  }
  if (ev.code === 'KeyF') {
    return 'fullscreen'
  }
  return null
}

function say (text) {
  window.hudScene?.setHudMessage?.(text) ?? announce(text)
}

export function toggleMusic () {
  const music = window.backgroundMusic
  if (music == null) {
    return
  }
  const muted = music.toggleMute()
  say(muted ? 'Music off (M)' : 'Music on (M)')
  // The Settings menu shows the music switch: keep it in step.
  if (window.menuSystem?.isOpen?.()) {
    window.menuSystem.render()
  }
}

export function toggleFullscreen () {
  const scale = window.phaser?.scale
  if (scale == null) {
    return
  }
  if (scale.isFullscreen) {
    scale.stopFullscreen()
  } else {
    scale.startFullscreen() // needs a key press or tap: this is one
  }
}

export function initGlobalKeys (win = window) {
  win.addEventListener('keydown', (ev) => {
    const action = globalKeyAction(ev)
    if (action == null) {
      return
    }
    ev.preventDefault()
    if (action === 'mute') {
      toggleMusic()
    } else {
      toggleFullscreen()
    }
  })
}
