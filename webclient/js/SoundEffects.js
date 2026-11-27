// One-shot sound effects (res/snd/...), loaded with the splash screen and
// played on game events: a tool swung, a pickaxe striking and cracking a rock,
// stones picked up, an axe biting a stump, a spade digging, stepping into
// and out of a rift, an offering placed on or taken off the rift totem.
// On/off and volume are their own settings (Settings > Sound), remembered
// like the music's.

const MUTED_KEY = 'greyvar.sfxMuted'
const VOLUME_KEY = 'greyvar.sfxVolume'
const DEFAULT_VOLUME = 0.6
// HTML5 audio (the game disables Web Audio) plays each sound on its own
// <audio> element: load a few per effect so quick repeats and overlaps
// (a strike while the last one still rings) are not dropped.
const INSTANCES = 4

/** Sound effect key -> file under res/ (made with ElevenLabs). */
export const SOUND_EFFECTS = {
  swing: 'snd/tools/swing.mp3',
  rock_strike: 'snd/tools/rock_hit.mp3',
  rock_crack: 'snd/tools/rock_crack.mp3',
  rock_pickup: 'snd/tools/rock_pickup.mp3',
  wood_chop: 'snd/tools/wood_chop.mp3',
  spade_dig: 'snd/tools/spade_dig_sand.mp3',
  portal_enter: 'snd/portal/enter.mp3',
  portal_exit: 'snd/portal/exit.mp3',
  totem_place: 'snd/totem/place.mp3',
  totem_remove: 'snd/totem/remove.mp3'
}

// Effects for one kind of entity's states (other entities share state
// names such as "empty"), by entity definition then state.
const ENTITY_STATE_EFFECTS = {
  // server rift_totem.go: an offering placed on it, or taken back
  riftTotem: { offered: 'totem_place', empty: 'totem_remove' }
}

// When a tool swing lands (its clip's last frame) if the rig can't say.
const DEFAULT_LAND_MS = 320

/** Rift worlds (server rifts.go riftPrefix). */
export function isRiftWorld (worldId) {
  return String(worldId ?? '').startsWith('rift_')
}

/**
 * The effect for moving from one world to another: into a rift through a
 * portal, or back out of one. Null when neither is a rift (or nothing
 * changed).
 */
export function effectForWorldChange (fromWorld, toWorld) {
  if (fromWorld == null || toWorld == null || fromWorld === toWorld) {
    return null
  }
  if (isRiftWorld(toWorld)) {
    return 'portal_enter'
  }
  if (isRiftWorld(fromWorld)) {
    return 'portal_exit'
  }
  return null
}

/**
 * The effects an entity state change plays (server deposits.go): every
 * pickaxe hit that lands strikes the rock; a rock that breaks also cracks
 * apart and its stone is picked up; loose stones are picked up by hand; a
 * tool swing whooshes (frame_use.go); an axe chop bites the stump, and a
 * spade digs in, as the swing lands (landMs: its clip's last frame); some
 * entities have their own (ENTITY_STATE_EFFECTS, by definition).
 * Returns [{key, delayMs}] (empty for other states).
 */
export function effectsForState (state, landMs = DEFAULT_LAND_MS, definition = null) {
  const s = String(state ?? '')
  const own = ENTITY_STATE_EFFECTS[definition]?.[s]
  if (own != null) {
    return [{ key: own, delayMs: 0 }]
  }
  if (/^swing(?:Up|Down|Left|Right)$/.test(s)) {
    return [{ key: 'swing', delayMs: 0 }]
  }
  if (/^chop(?:Up|Down|Left|Right)$/.test(s)) {
    return [{ key: 'swing', delayMs: 0 }, { key: 'wood_chop', delayMs: landMs }]
  }
  if (/^dig(?:Up|Down|Left|Right)$/.test(s)) {
    return [{ key: 'spade_dig', delayMs: landMs }]
  }
  if (/^crack\d$/.test(s)) {
    return [{ key: 'rock_strike', delayMs: 0 }]
  }
  if (s === 'broken') {
    return [{ key: 'rock_strike', delayMs: 0 }, { key: 'rock_crack', delayMs: 60 }, { key: 'rock_pickup', delayMs: 260 }]
  }
  if (s === 'picked') {
    return [{ key: 'rock_pickup', delayMs: 0 }]
  }
  return []
}

export default class SoundEffects {
  constructor (game) {
    this.game = game
    this.muted = readPref(MUTED_KEY) === '1'
    const v = Number(readPref(VOLUME_KEY))
    this.volume = readPref(VOLUME_KEY) != null && v >= 0 && v <= 1 ? v : DEFAULT_VOLUME
  }

  static init (game) {
    if (window.soundEffects == null) {
      window.soundEffects = new SoundEffects(game)
    }
    return window.soundEffects
  }

  /** Queue every effect on a scene loader (call from preload). */
  queueLoad (scene) {
    for (const [key, path] of Object.entries(SOUND_EFFECTS)) {
      if (!scene.cache.audio.exists(`sfx_${key}`)) {
        scene.load.audio(`sfx_${key}`, path, { instances: INSTANCES })
      }
    }
  }

  /**
   * Play one effect now. Muted or at zero volume: nothing. Not loaded yet
   * (added since the page loaded, or its preload failed): it is loaded on
   * the game scene and played once ready. A play the browser refuses is
   * logged (see the `sfx` console command).
   */
  play (key) {
    if (this.muted || this.volume <= 0 || SOUND_EFFECTS[key] == null) {
      return false
    }
    const cacheKey = `sfx_${key}`
    if (!this.game.cache.audio.exists(cacheKey)) {
      this.loadThenPlay(key)
      return false
    }
    let ok = false
    try {
      ok = this.game.sound.play(cacheKey, { volume: this.volume }) !== false
    } catch (err) {
      console.warn(`sfx ${key}: ${err?.message ?? err}`)
      return false
    }
    if (!ok) {
      console.warn(`sfx ${key}: not played (audio locked, or every <audio> element busy)`)
    }
    return ok
  }

  /** Load one effect on the running game scene, then play it. */
  loadThenPlay (key) {
    const cacheKey = `sfx_${key}`
    const scene = window.gameState?.gridScene
    if (scene?.load == null || this.loading?.has(key)) {
      return
    }
    this.loading = this.loading ?? new Set()
    this.loading.add(key)
    scene.load.once(`filecomplete-audio-${cacheKey}`, () => {
      this.loading.delete(key)
      this.play(key)
    })
    scene.load.once('loaderror', (file) => {
      if (file?.key === cacheKey) {
        this.loading.delete(key)
        console.warn(`sfx ${key}: cannot load ${SOUND_EFFECTS[key]}`)
      }
    })
    scene.load.audio(cacheKey, SOUND_EFFECTS[key], { instances: INSTANCES })
    scene.load.start()
  }

  /** One line per effect: loaded, and how many of its <audio> elements are busy. */
  statusLines () {
    const lines = [`sound effects: ${this.muted ? 'off' : 'on'}, volume ${Math.round(this.volume * 100)}%, audio ${this.game.sound.locked ? 'locked (click or press a key first)' : 'unlocked'}`]
    for (const key of Object.keys(SOUND_EFFECTS)) {
      const tags = this.game.cache.audio.get(`sfx_${key}`)
      const state = tags == null
        ? 'not loaded'
        : Array.isArray(tags)
          ? `loaded, ${tags.filter((t) => t.dataset?.used === 'true').length}/${tags.length} busy`
          : 'loaded'
      lines.push(`  ${key}: ${state}`)
    }
    return lines.join('\n')
  }

  /**
   * Play the effects for an entity state change (effectsForState); landMs:
   * when a tool swing lands (LayeredSprite.swingLandsAtMs); definition: the
   * entity's, when known.
   */
  playForState (state, landMs, definition) {
    for (const { key, delayMs } of effectsForState(state, landMs ?? DEFAULT_LAND_MS, definition)) {
      if (delayMs > 0) {
        setTimeout(() => this.play(key), delayMs)
      } else {
        this.play(key)
      }
    }
  }

  setMuted (muted) {
    this.muted = Boolean(muted)
    writePref(MUTED_KEY, this.muted ? '1' : '0')
    return this.muted
  }

  setVolume (v) {
    this.volume = Math.max(0, Math.min(1, Number(v) || 0))
    writePref(VOLUME_KEY, String(this.volume))
  }
}

function readPref (key) {
  try {
    return window.localStorage.getItem(key)
  } catch {
    return null
  }
}

function writePref (key, value) {
  try {
    window.localStorage.setItem(key, value)
  } catch {
    // ignore quota / private mode
  }
}
