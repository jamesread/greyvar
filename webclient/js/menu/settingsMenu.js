// Settings: readability, motion, sound and controls, saved on this device
// (ui/settings.js) and applied as soon as they change.
import { setUiSettings, uiSettings } from '../ui/settings.js'
import { openDiagnostics } from '../diagnostics.js'

const pct = (v) => `${Math.round(v * 100)}%`

export function settingsItems () {
  const s = () => uiSettings()
  const set = (k) => (v) => setUiSettings({ [k]: v })
  return [
    { type: 'heading', text: 'Reading' },
    { id: 'textScale', type: 'slider', label: 'Text size', min: 1, max: 2, step: 0.1, value: () => s().textScale, format: pct, onChange: set('textScale') },
    {
      id: 'font',
      type: 'radio',
      label: 'Font',
      options: [{ value: 'pixel', label: 'Pixel' }, { value: 'plain', label: 'Plain' }],
      value: () => s().font,
      onChange: set('font')
    },
    {
      id: 'textSpeed',
      type: 'radio',
      label: 'Dialog text',
      options: [{ value: 'slow', label: 'Slow' }, { value: 'normal', label: 'Normal' }, { value: 'fast', label: 'Fast' }, { value: 'instant', label: 'Instant' }],
      value: () => s().textSpeed,
      onChange: set('textSpeed')
    },
    { id: 'highContrast', type: 'yesno', label: 'High contrast', value: () => s().highContrast, onChange: set('highContrast') },
    { id: 'reducedMotion', type: 'yesno', label: 'Reduce motion', value: () => s().reducedMotion, onChange: set('reducedMotion') },
    { type: 'heading', text: 'Layout' },
    {
      id: 'uiScale',
      type: 'radio',
      label: 'Menu size',
      options: [{ value: 0.85, label: 'Small' }, { value: 1, label: 'Normal' }, { value: 1.25, label: 'Large' }],
      value: () => s().uiScale,
      onChange: set('uiScale')
    },
    { id: 'hints', type: 'yesno', label: 'Control hints', value: () => s().hints, onChange: set('hints') },
    {
      id: 'touchControls',
      type: 'radio',
      label: 'Touch controls (after reload)',
      options: [{ value: 'auto', label: 'Auto' }, { value: 'on', label: 'On' }, { value: 'off', label: 'Off' }],
      value: () => s().touchControls,
      onChange: set('touchControls')
    },
    { type: 'heading', text: 'Sound' },
    {
      id: 'music',
      type: 'yesno',
      label: 'Music (M)',
      value: () => !(window.backgroundMusic?.isMuted?.() ?? false),
      onChange: (on) => window.backgroundMusic?.setMuted?.(!on)
    },
    {
      id: 'musicVolume',
      type: 'slider',
      label: 'Music volume',
      min: 0,
      max: 1,
      step: 0.05,
      value: () => window.backgroundMusic?.volume ?? 0.35,
      format: pct,
      onChange: (v) => window.backgroundMusic?.setVolume?.(v)
    },
    {
      id: 'soundEffects',
      type: 'yesno',
      label: 'Sound effects',
      value: () => !(window.soundEffects?.muted ?? false),
      onChange: (on) => window.soundEffects?.setMuted?.(!on)
    },
    {
      id: 'soundEffectsVolume',
      type: 'slider',
      label: 'Effects volume',
      min: 0,
      max: 1,
      step: 0.05,
      value: () => window.soundEffects?.volume ?? 0.6,
      format: pct,
      onChange: (v) => window.soundEffects?.setVolume?.(v)
    },
    { type: 'heading', text: 'Help' },
    {
      id: 'diagnostics',
      label: 'Diagnostics',
      chevron: true,
      action: ({ menuSystem: ms }) => openDiagnostics(ms)
    }
  ]
}

export function registerSettingsMenu (ms) {
  ms.registerMenu({
    id: 'settings',
    title: 'Settings',
    subtitle: 'Saved on this device',
    items: settingsItems()
  })
}
