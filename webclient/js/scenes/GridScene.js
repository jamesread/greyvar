import Phaser from 'phaser'
import { continuousPan } from '../cameraMode.js'
import { initMovementInput, pollMovementInput, isMovementKeyDown, setGamepadDirection } from '../MovementInput.js'
import { pollInteractInput } from '../InteractInput.js'
import LayeredSprite from '../sprites/LayeredSprite.js'
import OcclusionGhost from '../sprites/OcclusionGhost.js'
import { logGreyvar } from '../sceneDebug.js'
import { facingFromState } from '../sprites/facing.js'
import Tile from '../Tile.js'
import { updateDebugPos } from '../debugPos.js'
import { updateDebugFps } from '../debugFps.js'
import { followStep } from '../follower.js'

import { saveAppearance } from '../sprites/appearanceStore.js'
import { indexTileAnimations, phaserTileAnimConfig, tileAnimKey, tileAnimStartFrame, syncedStartFrame } from '../tileAnimations.js'
import { baseFillTile, fillRect } from '../biomeFill.js'
import { bakeRuns } from '../bakeRuns.js'
import { noteRenderFrame, perfEvent } from '../perfTrace.js'
import { noBake } from '../renderDiag.js'
import { preloadRigs, getRig, sizeOf } from '../sprites/PlayerRig.js'
import { loadZoom, saveZoom, clampZoom, minZoomForView } from '../camera/zoom.js'
import { spriteBounds } from '../sprites/spriteBounds.js'
import { propSortY, depthKey, propCovers } from '../props.js'
import { initClickToWalk } from '../ClickToWalk.js'
import { darknessCells, lightRadius, DARK_CELL } from '../darkness.js'
import { TILE_SIZE, ENTITY_SIZE, isCollisionDebugEnabled, refreshCollisionDebugOverlay, tileCollisionRectsWorld, entityCollisionRectsWorld, isLegacyTileBlocked } from '../collisionDebug.js'

// Tiles a map-view job draws between checks of its frame budget.
const VIEW_STEP_TILES = 48
// Baked map textures are game-wide (the texture manager outlives a scene):
// their keys are numbered across scenes, so a new scene (a warp, a rift and
// back) never asks for a key an old one still holds, which Phaser refuses,
// leaving the map without its still tiles.
let bakeSerial = 0

/** Run a map-view generator to the end and return its view. */
function runSteps (steps) {
  let r = steps.next()
  while (!r.done) {
    r = steps.next()
  }
  r.value.building = false
  return r.value
}

/** A layer's tiles by "row,col". */
function cellsByKey (layer) {
  const out = new Map()
  for (const t of layer?.tiles ?? []) {
    out.set(`${t.row},${t.col}`, t)
  }
  return out
}

/** What a tile looks like (two tiles with the same identity draw the same). */
function tileIdentity (t) {
  if (t == null) {
    return ''
  }
  return [t.textureName, t.atlasKey, t.frameIndex, t.textureHorizontalFlip, t.textureVerticalFlip,
    t.textureRotation, t.above, t.noDraw, t.still].join('|')
}

// Warp (teleport / world load) fade through black: quick out, slightly softer in.
export const WARP_FADE_OUT_MS = 120
export const WARP_FADE_IN_MS = 160
// Constant-speed screen scroll (1.5x the ALttP-ish ~1s per screen).
const SCROLL_TRANSITION_MS_PER_SCREEN = 667
const SCROLL_TRANSITION_MIN_MS = 267

export default class GridScene extends Phaser.Scene {
  grid = null
  preloaded = false

  entities = {}

  isScrollTransitioning = false
  pendingTransitionSpawns = []
  pendingTransitionDespawns = []
  activeTransition = null

  constructor (grid) {
    super({ key: 'grid' })
    this.grid = grid
  }


  preload() {
    this.load.setBaseURL('/res/')
    this.load.image('construct.png', 'img/textures/tiles/construct.png')

    for (const entdef of window.gameState.entdefs.entries()) {
      this.preloadEntdefSprite(entdef[1])
    }

    // Players render from the layered rig (res/sprites/player); the entdef's
    // composite sheet above is only a fallback if the rig fails to load.
    preloadRigs(this)


    // Under the maps: their base tile repeated, so beyond a map's edge (no
    // neighbour, or a view wider than the map) the sea runs on (biomeFill.js).
    this.layerFill = this.add.layer()
    this.layerGrid = this.add.layer()
    // Things you walk onto (doors, pads, buttons) draw beneath characters.
    this.layerFloorEntities = this.add.layer()
    this.layerEntities = this.add.layer()
    // Tiles marked above (a tree's canopy) draw over characters; behind
    // them, the local player shows as a shaded outline.
    this.layerAbove = this.add.layer()
    // World text under entities (Tiled "label" property), above everything.
    this.layerLabels = this.add.layer().setDepth(40)
    this.entityLabels = new Map()
    this.aboveCells = new Set()
    this.occlusionGhost = new OcclusionGhost(this, this.layerAbove)

    this.preloadTilesets()
    this.preloadAllGridTextures()
    this.preloaded = true
  }

  preloadEntdefSprite(entdef) {
    if (entdef?.texture == null || entdef.texture === '') {
      return
    }

    // Key by texture file so pot/key/chest sharing general-entities.png use one
    // spritesheet. Loading the same URL under many entity names breaks frames.
    const textureKey = entdef.texture
    if (this.textures.exists(textureKey)) {
      return
    }

    // Tile size comes from the entity's tileset; older servers send none,
    // when the player sheet is 16px and the rest 15px.
    const legacy = entdef.name === 'player' ? 16 : 15
    this.load.spritesheet(textureKey, 'img/textures/entities/' + entdef.texture, {
      frameWidth: entdef.tileWidth || legacy,
      frameHeight: entdef.tileHeight || legacy
    })
  }

  create() {
    // The baked map textures go with the scene (they are game-wide).
    this.events.once('shutdown', () => this.releaseBakedTextures())
    this.events.once('destroy', () => this.releaseBakedTextures())
    console.log('[Greyvar] GridScene.create()', {
      tileCount: this.grid?.allTiles?.()?.length,
      entdefCount: window.gameState.entdefs.size
    })

    this.pointer = this.input.activePointer

    this.renderGrid()
    this.renderEntities()
    this.configureCamera()
    this.entitiesReady = true

    initMovementInput(this)
    initClickToWalk(this)
    this.input.keyboard.enabled = true

    if (window.gameState?.fadeInNextGrid) {
      window.gameState.fadeInNextGrid = false
      this.cameras.main.fadeIn(WARP_FADE_IN_MS, 0, 0, 0)
    }

    if (isCollisionDebugEnabled()) {
      refreshCollisionDebugOverlay()
    }
  }

  /** Fade this map to black, freeze input, then call done (once). */
  fadeOutForWarp (done) {
    this.isWarping = true
    let finished = false
    const finish = () => {
      if (!finished) {
        finished = true
        done()
      }
    }
    const cam = this.cameras.main
    cam.once('camerafadeoutcomplete', finish)
    cam.fadeOut(WARP_FADE_OUT_MS, 0, 0, 0)
    // Never strand the player on a black screen if the camera event is lost.
    setTimeout(finish, WARP_FADE_OUT_MS + 200)
  }

  canRenderEntity () {
    return !this.load.isLoading()
  }

  spriteKeyForEntity (ent) {
    const entdef = window.gameState.entdefs.get(ent.definition)
    return entdef?.texture || ent.definition
  }

  initialStateForEntity (ent) {
    if (ent.initialState) {
      return ent.initialState
    }

    const entdef = window.gameState.entdefs.get(ent.definition)
    return entdef?.states?.[0]?.name ?? 'idle'
  }

  animKeyForEntity (definition, stateName) {
    return `${definition}:${stateName}`
  }

  stateFramesForEntity (ent, entdef) {
    if (entdef?.states == null) {
      return null
    }

    const stateName = this.initialStateForEntity(ent)
    return entdef.states.find((s) => s?.name === stateName)
      || entdef.states.find((s) => s?.name === ent.state)
      || entdef.states[0]
      || null
  }

  configureCamera () {
    const tileSize = 16
    const worldW = this.grid.colCount * tileSize
    const worldH = this.grid.rowCount * tileSize
    const cam = this.cameras.main

    // Even integer viewport avoids half-pixel camera origins under RESIZE.
    const viewW = Math.max(2, Math.floor(this.scale.width / 2) * 2)
    const viewH = Math.max(2, Math.floor(this.scale.height / 2) * 2)
    if (continuousPan()) {
      // The player stays in the middle; the neighbouring maps fill the view.
      cam.removeBounds()
    } else {
      cam.setBounds(0, 0, worldW, worldH)
    }
    cam.setSize(viewW, viewH)
    const zoom = this.zoomLevel ?? (this.zoomLevel = loadZoom())
    // continuous-pan: never so far out that the view runs past the maps
    // sent (the chosen zoom is kept, and comes back on a bigger zoom-in).
    cam.setZoom(continuousPan() ? Math.max(zoom, minZoomForView(viewW, viewH)) : zoom)
    cam.roundPixels = true
    this.patchCameraScrollSnap(cam)
    this.snapCameraScroll()
  }

  // Phaser's follow runs inside Camera.preRender, which builds the view matrix
  // from the unsnapped scroll; snapping afterwards only fed the next frame, so
  // every frame drew at a fractional screen pixel and layers drawn with and
  // without pixel rounding shifted against each other (looked like tearing).
  // Do the follow step here instead, snap it, then let preRender build the
  // matrix from the snapped scroll (with its own follow switched off).
  patchCameraScrollSnap (cam) {
    if (cam == null || cam._greyvarScrollSnapPatched) {
      return
    }

    const originalPreRender = cam.preRender.bind(cam)
    cam.preRender = () => {
      const follow = cam._follow
      if (follow != null && !cam.panEffect.isRunning) {
        const targetX = follow.x - cam.followOffset.x - cam.width * cam.originX
        const targetY = follow.y - cam.followOffset.y - cam.height * cam.originY
        cam.scrollX += (targetX - cam.scrollX) * cam.lerp.x
        cam.scrollY += (targetY - cam.scrollY) * cam.lerp.y
      }
      this.snapCameraScroll()
      cam._follow = null
      try {
        originalPreRender()
      } finally {
        cam._follow = follow
      }
    }
    cam._greyvarScrollSnapPatched = true
  }

  /**
   * Keep each labelled entity's text centred under it (it moves, scrolls in
   * with transitions, and goes when the entity does). The text is drawn at
   * the camera zoom so its pixels match the screen's.
   */
  syncEntityLabels () {
    const zoom = this.cameras.main?.zoom || 1
    for (const [id, text] of this.entityLabels) {
      const ent = this.entities[id]
      if (ent?.img == null || !ent.label) {
        text.destroy()
        this.entityLabels.delete(id)
      }
    }
    for (const [id, ent] of Object.entries(this.entities)) {
      if (!ent.label || ent.img == null) {
        continue
      }
      let text = this.entityLabels.get(id)
      if (text == null || text.text !== ent.label) {
        text?.destroy()
        text = this.add.text(0, 0, ent.label, {
          fontFamily: 'Courier New, Courier, monospace',
          fontSize: '5px',
          fontStyle: 'bold',
          color: '#ffffff',
          stroke: '#151215',
          strokeThickness: 1.5,
          resolution: zoom
        }).setOrigin(0.5, 0)
        this.layerLabels.add(text)
        this.entityLabels.set(id, text)
      } else if (text.style.resolution !== zoom) {
        text.setResolution(zoom)
      }
      // Under the sprite as drawn (characters are offset from their cell).
      const img = ent.img
      const b = spriteBounds(img)
      text.setPosition(Math.round((b.left + b.right) / 2), Math.round(b.bottom + 1))
      text.setVisible(img.visible !== false)
    }
  }

  /** Change the camera zoom (whole art pixels per screen pixel) and keep it. */
  setZoomLevel (z) {
    this.zoomLevel = clampZoom(z)
    saveZoom(this.zoomLevel)
    if (this.grid != null) {
      this.configureCamera()
    }
    return this.zoomLevel
  }

  snapCameraScroll () {
    const cam = this.cameras.main
    if (cam == null) {
      return
    }
    const z = cam.zoom || 1
    cam.scrollX = Math.round(cam.scrollX * z) / z
    cam.scrollY = Math.round(cam.scrollY * z) / z
  }

  /** Show the local player's outline while something marked above covers them. */
  updateOcclusionGhost () {
    const img = this.entities?.[window.gameState?.localPlayerEntityId]?.img
    let covered = false
    if (img != null && this.aboveCells?.size > 0) {
      // Adults rise above their cell (offset.y < 0): check the rows they reach.
      const r0 = Math.floor((img.y + Math.min(0, img.offset?.y ?? 0)) / 16)
      const r1 = Math.floor((img.y + 15) / 16)
      const c0 = Math.floor(img.x / 16)
      const c1 = Math.floor((img.x + 15) / 16)
      for (let r = r0; r <= r1 && !covered; r++) {
        for (let c = c0; c <= c1 && !covered; c++) {
          covered = this.aboveCells.has(`${r},${c}`)
        }
      }
    }
    // Behind a tall prop (a wardrobe drawn in front of you) counts too.
    if (img != null && !covered) {
      covered = propCovers(this.propImages ?? [], img)
    }
    this.occlusionGhost?.update(img?.playState != null ? img : null, covered)
  }

  mnuClicked() {
    console.log("mnu!")
  }

  update() {
    noteRenderFrame()
    this.updateSyncedTiles()
    this.updateBiomeFill()
    this.cullMapViews()
    updateDebugPos(this)
    updateDebugFps(this)
    this.updateOcclusionGhost()

    this.syncEntityLabels()

    this.updateFollowers()
    this.runViewJobs()

    // Moves are held on the server: poll every frame so a transition (no
    // moves taken) or a released key always tells it to stop.
    pollMovementInput({ blocked: this.isScrollTransitioning || this.isWarping })

    if (this.isScrollTransitioning || this.isWarping) {
      return
    }

    // Draw characters nearer the bottom of the screen in front: adults are
    // taller than a cell, so they overlap whoever stands in the row above.
    for (const img of this.layerEntities?.list ?? []) {
      const key = depthKey(img)
      if (img.depth !== key) img.setDepth(key)
    }

    this.updateDarkness()
    pollInteractInput()
    this.updateLocalPlayerIdleAnimation()
    this.updateGamepad()

    for (const id of Object.keys(this.entities)) {
      if (this.entities[id].img == null) {
        this.renderEntity(this.entities[id])
      }
    }

    if (isCollisionDebugEnabled() && this.collisionDebugPlayerOutline != null) {
      const localId = window.gameState?.localPlayerEntityId
      const ent = localId != null ? this.entities[localId] : null
      if (ent?.img != null) {
        this.updateCollisionDebugPlayerOutline(ent.img.x, ent.img.y)
      }
    }
  }

  updateInputPointer(){
    let p = this.input.activePointer

    if (p.isDown) {
      if (!this.scale.fullscreen.active) {
//        this.scale.startFullscreen()
      }

      window.serverConnection.sendMoveRequest({x: 0, y: 1});
    }
  }

  updateGamepad() {
    // While a menu or dialog is open the gamepad drives it (ui/controller.js).
    if (this.input.gamepad.total === 0 || window.menuSystem?.isOpen?.()) {
      setGamepadDirection(0, 0)
      return
    }

    const pad = this.input.gamepad.getPad(0)

    // The d-pad joins the held direction (MovementInput.js).
    if (pad?.axes?.length > 7) {
      setGamepadDirection(pad.axes[6].getValue(), pad.axes[7].getValue())
    }
  }

  renderEntities() {
    for (const ent of Object.keys(this.entities)) {
      this.renderEntity(this.entities[ent])
    }
  }

  renderEntity(ent) {
    if (ent.img != null) {
      return
    }

    if (!this.canRenderEntity()) {
      return
    }

    const entdef = window.gameState.entdefs.get(ent.definition)
    if (entdef == null) {
      return
    }

    // Players and NPCs (anything sent with an appearance) use the layered rig.
    if (ent.definition === 'player' || ent.appearance != null) {
      const rig = getRig(this, sizeOf(ent.appearance))
      if (rig != null) {
        this.renderLayeredEntity(ent, rig)
        return
      }
    }

    const spriteKey = this.spriteKeyForEntity(ent)
    if (!spriteKey || !this.textures.exists(spriteKey)) {
      this.preloadEntdefSprite(entdef)
      if (this.load.isLoading()) {
        this.load.once('complete', () => this.renderEntity(ent))
        this.load.start()
      }
      return
    }

    const state = this.stateFramesForEntity(ent, entdef)
    const frame = state?.frames?.[0]
    const pos = this.entityRenderPosition(ent)
    const img = frame != null
      ? this.add.sprite(pos.x, pos.y, spriteKey, frame)
      : this.add.sprite(pos.x, pos.y, spriteKey)

    this.createEntityAnimations(img, ent.definition)

    img.setOrigin(0)
    // Art larger than a cell (deposits, machines: 48px) stands on its cell:
    // the frame's bottom centre on the cell's bottom centre, so the position
    // (and the depth key, y + 16) stays the cell's.
    const fw = img.frame?.width ?? 16
    const fh = img.frame?.height ?? 16
    if (fw > 16 || fh > 16) {
      img.setDisplayOrigin(fw / 2 - 8, fh - 16)
    }
    const stateName = state?.name ?? this.initialStateForEntity(ent)
    const animKey = this.animKeyForEntity(ent.definition, stateName)
    if (state?.once && state.frames?.length > 0) {
      // Spawned already in a one-shot state (chest opened before we arrived):
      // show where the transition ends instead of replaying it.
      img.setFrame(state.frames[state.frames.length - 1])
    } else if (img.anims?.exists(animKey) || this.anims?.exists(animKey)) {
      img.play(animKey)
    } else if (frame != null) {
      img.setFrame(frame)
    }

    ent.img = img

    // One sorted layer for map objects and characters (props.js depthKey):
    // Tiled's layer order and draworder, floor things at the bottom of
    // their band.
    img.draw = { band: ent.drawBand ?? 0, seq: ent.drawSeq ?? 0, index: ent.drawIndex === true, floor: entdef.floor === true }
    this.layerEntities.add(ent.img)
    this.ensureCameraFollow(ent)
  }

  renderLayeredEntity (ent, rig) {
    const pos = this.entityRenderPosition(ent)
    const state = ent.state || this.initialStateForEntity(ent)
    const img = new LayeredSprite(this, pos.x, pos.y, rig, ent.appearance, state,
      (itemId) => window.gameState?.itemDefinitions?.get(itemId))
    // Already on a ladder when we first see them (ladder.go).
    img.setClimbing(state === 'climb')
    ent.img = img
    this.layerEntities.add(img)
    this.ensureCameraFollow(ent)
  }

  ensureCameraFollow (ent) {
    if (ent.definition !== 'player' || ent.img == null) {
      return
    }

    const localId = window.gameState.localPlayerEntityId
    if (localId == null || ent.entityId !== localId) {
      return
    }

    const cam = this.cameras.main
    if (cam._follow === ent.img) {
      return
    }

    cam.centerOn(ent.img.x, ent.img.y)
    this.snapCameraScroll()
    const lerp = continuousPan() ? 1 : 0.15
    cam.startFollow(ent.img, true, lerp, lerp)
    this.playerFollowTarget = ent.img
  }

  createEntityAnimations(img, definition) {
    const entdef = window.gameState.entdefs.get(definition)
    if (entdef == null) {
      return
    }

    const textureKey = entdef.texture || definition

    for (const state of entdef.states) {
      if (state?.name == null || !Array.isArray(state.frames) || state.frames.length === 0) {
        continue
      }

      const animKey = this.animKeyForEntity(definition, state.name)
      if (img.anims.exists(animKey)) {
        continue
      }

      const isWalk = String(state.name).startsWith('walk')
      const defaultFrameRate = isWalk ? 10 : 2
      const defaultHoldMs = Math.round(1000 / defaultFrameRate)
      const holds = Array.isArray(state.holds) ? state.holds : []
      // Tiled walk clips often ship duration=0; treat that as "use frameRate".
      const hasHolds = holds.some((hold) => hold > 0)

      const frames = state.frames.map((frame, index) => {
        const entry = { key: textureKey, frame }
        const hold = holds[index]
        if (hold > 0) {
          entry.duration = hold
        } else if (hasHolds) {
          entry.duration = defaultHoldMs
        }
        return entry
      })

      const anim = {
        key: animKey,
        frames,
        // Loop by default (walk cycles, idles). Transition states from tiles
        // with loop=false (a chest opening) play once and hold the last frame.
        repeat: state.once ? 0 : -1
      }
      if (!hasHolds) {
        anim.frameRate = defaultFrameRate
      }

      img.anims.create(anim)
    }
  }

  /**
   * Draw the maps as "map views": the current map, and in continuous-pan
   * (server CAMERA_MODE) the maps around it, each at its place in the world.
   * Views are kept while they stay in the 3x3 around the player and
   * removed when they leave it; views off screen are hidden (cullMapViews).
   *
   * The current map is drawn live (tile changes patch it); neighbours are
   * baked into one image each, unless they were live already (the map you
   * just left stays as it is). Crossing a seam (sliced) must not cost a
   * frame: nothing already drawn is rebuilt, a map you come back to is
   * patched where its data changed, and new work (a live view for the map
   * you walked onto, new neighbours to bake) is spread over frames
   * (runViewJobs). Otherwise (a new scene, a scroll transition's end)
   * everything is drawn at once.
   */
  renderGrid ({ sliced = false } = {}) {
    const startedAt = performance.now()
    try {
      this.renderGridNow({ sliced })
    } finally {
      const ms = performance.now() - startedAt
      if (ms >= 2) {
        perfEvent(sliced ? 'renderGrid (sliced)' : 'renderGrid', { ms, detail: this.grid?.gridId })
      }
    }
  }

  renderGridNow ({ sliced }) {
    this.mapViews = this.mapViews ?? new Map()
    this.viewJobs = this.viewJobs ?? new Map()
    const want = this.wantedMapViews()
    const ids = new Set(want.map((w) => w.id))
    for (const [id, view] of this.mapViews) {
      if (!ids.has(id)) {
        this.destroyMapView(view)
        this.mapViews.delete(id)
      }
    }
    for (const id of [...this.viewJobs.keys()]) {
      if (!ids.has(id)) {
        this.cancelViewJob(id)
      }
    }
    for (const w of want) {
      let view = this.mapViews.get(w.id)
      const samePlace = view != null && view.x === w.x && view.y === w.y
      if (samePlace && !w.current) {
        if (view.grid === w.grid) {
          continue // a neighbour, live or baked: kept as it is
        }
        if (view.live && this.patchMapView(view, w.grid)) {
          continue // the map you left, sent again as it changed: patched
        }
        // A baked neighbour sent again (it changed): baked afresh, the old
        // one standing in meanwhile.
      }
      if (samePlace && view.live && this.patchMapView(view, w.grid)) {
        continue // the current map, live already: patched to its fresh data
      }
      if (view != null && !samePlace) {
        this.destroyMapView(view)
        this.mapViews.delete(w.id)
        view = null
      }
      this.cancelViewJob(w.id)
      // Baking off (Diagnostics, renderDiag.js): neighbours drawn tile by tile too.
      const steps = w.current || noBake() ? this.liveMapViewSteps(w) : this.bakedMapViewSteps(w)
      if (sliced) {
        // The baked view (if any) stands in until the live one is ready.
        this.viewJobs.set(w.id, { steps, current: w.current, w, view: null, startedAt: performance.now() })
      } else {
        if (view != null) {
          this.destroyMapView(view)
        }
        const built = runSteps(steps)
        this.setMapViewVisible(built, true)
        this.mapViews.set(w.id, built)
      }
    }
    this.syncMapViewState()
  }

  /** currentMapView, gridLayers, prop and above lists from the views now shown. */
  syncMapViewState () {
    const want = this.wantedMapViews()
    const current = this.mapViews.get(want[0].id)
    this.currentMapView = current
    // Tile changes wait (onTileChange queues them) while the current map is
    // still being drawn live.
    this.gridLayers = current?.live ? current.layers : null
    this.propImages = [...this.mapViews.values()].flatMap((v) => v.props)
    this.aboveCells = new Set([...this.mapViews.values()].flatMap((v) => [...v.aboveKeys]))
    this.cullMapViews(true)
  }

  /**
   * Each frame: advance the pending map-view jobs (renderGrid sliced) for a
   * few milliseconds, the current map's first, then the nearest neighbour.
   */
  runViewJobs (budgetMs = 4) {
    if (this.viewJobs == null || this.viewJobs.size === 0) {
      return
    }
    const until = performance.now() + budgetMs
    while (this.viewJobs.size > 0 && performance.now() < until) {
      const [id, job] = this.nextViewJob()
      const r = job.steps.next()
      job.view = r.value ?? job.view
      if (!r.done) {
        continue
      }
      this.viewJobs.delete(id)
      // From queued to shown, over however many frames it took.
      perfEvent(job.current ? 'draw map' : 'bake map', { detail: id, ms: performance.now() - job.startedAt })
      const old = this.mapViews.get(id)
      if (old != null && old !== job.view) {
        this.destroyMapView(old)
      }
      job.view.building = false
      this.setMapViewVisible(job.view, true) // the cull below hides it if off screen
      this.mapViews.set(id, job.view)
      this.syncMapViewState()
      if (job.current) {
        this.flushPendingTileChanges()
      }
    }
  }

  nextViewJob () {
    let best = null
    let bestD = Infinity
    const cam = this.cameras.main
    const cx = cam.midPoint?.x ?? 0
    const cy = cam.midPoint?.y ?? 0
    for (const entry of this.viewJobs) {
      const job = entry[1]
      if (job.current) {
        return entry
      }
      const d = Math.hypot(job.w.x + 128 - cx, job.w.y + 128 - cy)
      if (d < bestD) {
        best = entry
        bestD = d
      }
    }
    return best
  }

  cancelViewJob (id) {
    const job = this.viewJobs?.get(id)
    if (job == null) {
      return
    }
    this.viewJobs.delete(id)
    job.steps.return()
    if (job.view != null) {
      this.destroyMapView(job.view)
    }
  }

  /**
   * Bring a live view up to date with fresh map data by redrawing only the
   * cells that differ. False when it can't (layers or props changed, or a
   * tile drawn over characters is involved): the view is then rebuilt.
   */
  patchMapView (view, grid) {
    const before = view.grid
    if (before == null || !(before.layers?.length > 0) || !(grid.layers?.length > 0)) {
      return false
    }
    if (before.layers.map((l) => l.name).join('\n') !== grid.layers.map((l) => l.name).join('\n') ||
      JSON.stringify(before.props ?? []) !== JSON.stringify(grid.props ?? [])) {
      return false
    }
    const changes = []
    for (let i = 0; i < grid.layers.length; i++) {
      const was = cellsByKey(before.layers[i])
      const now = cellsByKey(grid.layers[i])
      for (const key of new Set([...was.keys(), ...now.keys()])) {
        const a = was.get(key)
        const b = now.get(key)
        if (tileIdentity(a) === tileIdentity(b)) {
          continue
        }
        if (a?.above || b?.above) {
          return false
        }
        changes.push({ name: grid.layers[i].name, key, tile: b })
      }
    }
    for (const c of changes) {
      const entry = this.viewLayer(view, c.name)
      entry.cells.get(c.key)?.destroy()
      entry.cells.delete(c.key)
      if (c.tile != null) {
        this.renderTileInto(entry, c.tile, view)
      }
    }
    view.grid = grid
    return true
  }

  /** The maps to show: [{id, grid, x, y, current}], current first. */
  wantedMapViews () {
    const pan = continuousPan()
    const ox = pan ? (this.grid.originX ?? 0) : 0
    const oy = pan ? (this.grid.originY ?? 0) : 0
    const out = [{ id: this.grid.gridId ?? '(current)', grid: this.grid, x: ox, y: oy, current: true }]
    if (pan) {
      for (const n of this.grid.neighbours ?? []) {
        if (n.grid != null) {
          out.push({ id: n.grid.gridId, grid: n.grid, x: ox + n.offsetX, y: oy + n.offsetY, current: false })
        }
      }
    }
    return out
  }

  newMapView ({ id, grid, x, y }, live) {
    return {
      id,
      x,
      y,
      w: (grid.colCount ?? 16) * 16,
      h: (grid.rowCount ?? 16) * 16,
      layers: new Map(),
      base: null,
      above: [],
      aboveKeys: new Set(),
      props: [],
      visible: true,
      live,
      grid,
      // While a job draws it (renderGrid sliced), nothing it makes shows.
      building: true
    }
  }

  /** The current map drawn tile by tile, as steps (yields the view as it goes). */
  * liveMapViewSteps (w) {
    const { grid, x, y } = w
    const view = this.newMapView(w, true)
    yield view
    let n = 0
    if (grid.layers?.length > 0) {
      for (const layerDef of grid.layers) {
        const entry = this.viewLayer(view, layerDef.name)
        for (const tile of layerDef.tiles ?? []) {
          this.renderTileInto(entry, tile, view)
          this.hideWhileBuilding(view)
          if (++n % VIEW_STEP_TILES === 0) {
            yield view
          }
        }
      }
    } else {
      view.base = this.add.layer()
      view.base.setVisible(false)
      this.layerGrid.add(view.base)
      this.renderTiles(grid.allTiles(), this.viewTileOpts(view, view.base))
      this.hideWhileBuilding(view)
    }
    for (const prop of grid.props ?? []) {
      this.addPropImage(prop, x, y, view.props)
    }
    this.hideWhileBuilding(view)
    return view
  }

  // Objects a building view has made so far stay hidden until it is shown.
  hideWhileBuilding (view) {
    for (const o of view.above) {
      o.setVisible(false)
    }
    for (const o of view.props) {
      o.setVisible(false)
    }
  }

  viewTileOpts (view, layer) {
    return { offsetX: view.x, offsetY: view.y, layer, collect: view.above, aboveKeys: view.aboveKeys }
  }

  viewLayer (view, name) {
    let entry = view.layers.get(name)
    if (entry == null) {
      const layer = this.add.layer()
      if (view.building) {
        layer.setVisible(false)
      }
      this.layerGrid.add(layer)
      entry = { layer, cells: new Map() }
      view.layers.set(name, entry)
    }
    return entry
  }

  /**
   * A neighbouring map, baked: its still tiles are drawn once into a
   * texture and shown as one image (hundreds of tile objects become one).
   * Animated tiles (water), tiles drawn over characters and props stay
   * live. The map's layer order holds (bakeRuns.js): still tiles under
   * animated ones bake into one image, those over them into another.
   * view.pieces are the images and animated layers, bottom first. As steps
   * (yields the view as it goes), like liveMapViewSteps.
   */
  * bakedMapViewSteps (w) {
    const { id, grid, x, y } = w
    const view = this.newMapView(w, false)
    view.pieces = []
    view.bakedKeys = []
    yield view
    const layers = grid.layers?.length > 0 ? grid.layers.map((l) => l.tiles ?? []) : [grid.allTiles()]
    const runs = bakeRuns(layers, (t) => !t.above && this.animatesTile(t))
    let still = null
    try {
      for (const run of runs) {
        let into
        if (run.animated) {
          into = this.add.layer()
          into.setVisible(false)
          this.layerGrid.add(into)
          view.pieces.push(into)
        } else {
          still = this.make.container({ x: 0, y: 0 }, false)
          into = still
        }
        const opts = { ...this.viewTileOpts(view, into), animLayer: into }
        for (let i = 0; i < run.tiles.length; i += VIEW_STEP_TILES) {
          this.renderTiles(run.tiles.slice(i, i + VIEW_STEP_TILES), opts)
          this.hideWhileBuilding(view)
          yield view
        }
        if (still != null) {
          const key = `mapbake:${id}:${++bakeSerial}`
          const dt = this.textures.addDynamicTexture(key, view.w, view.h)
          if (dt != null) {
            dt.draw(still, -x, -y)
            // (No setFilter here: on a dynamic texture it clears what was drawn;
            // the game's pixelArt setting already filters NEAREST.)
            dt.render()
            const img = this.add.image(x, y, key).setOrigin(0)
            img.setVertexRoundMode('off')
            img.setVisible(false)
            this.layerGrid.add(img)
            view.pieces.push(img)
            view.bakedKeys.push(key)
          }
          still.destroy(true)
          still = null
        }
      }
    } finally {
      still?.destroy(true)
    }
    // Bottom first, under the live layers of the current map (maps don't
    // overlap, so where among the other views doesn't matter).
    view.pieces.forEach((piece, i) => {
      this.layerGrid.remove(piece)
      this.layerGrid.addAt(piece, i)
    })
    for (const prop of grid.props ?? []) {
      this.addPropImage(prop, x, y, view.props)
    }
    this.hideWhileBuilding(view)
    return view
  }

  /** Whether a tile is drawn as a live animated sprite (renderAnimatedTile). */
  animatesTile (tile) {
    if (tile == null || tile.noDraw || !tile.atlasKey || tile.frameIndex == null || tile.still) {
      return false
    }
    return this.tileAnimations?.get(tileAnimKey(tile.atlasKey, tile.frameIndex)) != null &&
      this.textures.exists(tile.atlasKey)
  }

  destroyMapView (view) {
    for (const piece of view.pieces ?? []) {
      piece.destroy(true)
    }
    for (const key of view.bakedKeys ?? []) {
      if (this.textures.exists(key)) {
        this.textures.remove(key)
      }
    }
    for (const { layer } of view.layers.values()) {
      layer.destroy(true)
    }
    view.base?.destroy(true)
    for (const o of [...view.above, ...view.props]) {
      o.destroy()
    }
  }

  /** Free the textures of baked map views (the scene is going). */
  releaseBakedTextures () {
    const views = [...(this.mapViews?.values() ?? []), ...[...(this.viewJobs?.values() ?? [])].map((j) => j.view)]
    for (const view of views) {
      for (const key of view?.bakedKeys ?? []) {
        if (this.textures.exists(key)) {
          this.textures.remove(key)
        }
      }
      if (view != null) {
        view.bakedKeys = []
      }
    }
  }

  /** Drop every map view (a scroll transition or a new scene redraws). */
  clearMapViews () {
    for (const id of [...(this.viewJobs?.keys() ?? [])]) {
      this.cancelViewJob(id)
    }
    for (const view of this.mapViews?.values() ?? []) {
      this.destroyMapView(view)
    }
    this.mapViews = new Map()
    this.propImages = []
    this.aboveCells?.clear()
  }

  /**
   * Hide map views the camera can't see (a margin keeps edges drawn while
   * walking): only what is on screen is rendered.
   */
  cullMapViews (force = false) {
    if (this.mapViews == null || this.mapViews.size < 2) {
      return
    }
    const cam = this.cameras.main
    const v = cam?.worldView
    if (v == null || v.width === 0) {
      return
    }
    const m = 48
    for (const view of this.mapViews.values()) {
      const visible = view === this.currentMapView || (
        view.x < v.right + m && view.x + view.w > v.x - m &&
        view.y < v.bottom + m && view.y + view.h > v.y - m)
      if (visible === view.visible && !force) {
        continue
      }
      this.setMapViewVisible(view, visible)
    }
  }

  setMapViewVisible (view, visible) {
    view.visible = visible
    for (const { layer } of view.layers.values()) {
      layer.setVisible(visible)
    }
    view.base?.setVisible(visible)
    for (const piece of view.pieces ?? []) {
      piece.setVisible(visible)
    }
    for (const o of view.above) {
      o.setVisible(visible)
    }
    for (const o of view.props) {
      o.setVisible(visible)
    }
  }

  addPropImage (prop, offsetX, offsetY, into) {
    if (!prop.atlasKey || !this.textures.exists(prop.atlasKey)) {
      return
    }
    const placed = offsetX === 0 && offsetY === 0 ? prop : { ...prop, x: prop.x + offsetX, y: prop.y + offsetY }
    // A prop whose tile has a Tiled animation (a building's chimney smoke,
    // a kiln's fire, lit windows: res/sprites/interiors/build_props.py) plays it.
    const anim = this.tileAnimations?.get(tileAnimKey(prop.atlasKey, prop.frameIndex))
    let img
    if (anim != null) {
      const key = tileAnimKey(prop.atlasKey, prop.frameIndex)
      if (!this.anims.exists(key)) {
        this.anims.create(phaserTileAnimConfig(anim))
      }
      img = this.add.sprite(placed.x, placed.y, prop.atlasKey, prop.frameIndex).setOrigin(0)
      if (anim.synced) {
        img.setFrame(anim.frames[syncedStartFrame(anim, Date.now())])
        this.syncedTiles = this.syncedTiles ?? []
        this.syncedTiles.push({ sprite: img, anim })
      } else {
        // Each building on its own beat, so a row of chimneys doesn't puff in step.
        img.play({ key, startFrame: tileAnimStartFrame(Math.floor(placed.y / 16), Math.floor(placed.x / 16), anim.frames.length) })
      }
    } else {
      img = this.add.image(placed.x, placed.y, prop.atlasKey, prop.frameIndex).setOrigin(0)
    }
    img.setVertexRoundMode('off')
    img.prop = placed
    img.sortY = propSortY(placed)
    img.draw = { ...(prop.draw ?? {}), floor: prop.kind !== 'stand' }
    img.setDepth(depthKey(img))
    this.layerEntities.add(img)
    into.push(img)
  }

  /**
   * Dark rooms (darkness.js): redrawn when the player moves or their light
   * changes (a lantern picked up or used).
   */
  updateDarkness () {
    const areas = this.grid?.darkAreas
    if (areas == null || areas.length === 0) {
      if (this.darkGfx != null) {
        this.darkGfx.destroy()
        this.darkGfx = null
      }
      return
    }
    if (this.darkGfx == null || !this.darkGfx.active) {
      this.darkGfx = this.add.graphics().setDepth(35)
      this.darkKey = null
    }
    const local = this.entities?.[window.gameState?.localPlayerEntityId]?.img
    const lx = Math.round((local?.x ?? -999) + 8)
    const ly = Math.round((local?.y ?? -999) + 6)
    const radius = lightRadius(window.gameState?.inventory)
    const key = `${lx},${ly},${radius},${areas.length}`
    if (key === this.darkKey) {
      return
    }
    this.darkKey = key
    const g = this.darkGfx
    g.clear()
    // Dark rooms come in the map's coordinates; continuous-pan draws in
    // world coordinates (the map's origin).
    const ox = continuousPan() ? (this.grid.originX ?? 0) : 0
    const oy = continuousPan() ? (this.grid.originY ?? 0) : 0
    for (const c of darknessCells(areas, lx - ox, ly - oy, radius)) {
      g.fillStyle(0x05040a, c.a)
      g.fillRect(c.x + ox, c.y + oy, DARK_CELL, DARK_CELL)
    }
  }

  /** A named layer of the current map (TileChanges patch it). */
  ensureGridLayer (name) {
    return this.viewLayer(this.currentMapView, name)
  }

  renderTileInto (entry, tile, view = this.currentMapView) {
    const before = entry.layer.list.length
    this.renderTile(tile, this.viewTileOpts(view, entry.layer))
    if (entry.layer.list.length > before) {
      entry.cells.set(`${tile.row},${tile.col}`, entry.layer.list[entry.layer.list.length - 1])
    }
  }

  /** Server TileChange: replace (or clear) one cell of a named layer. */
  onTileChange (change) {
    if (this.isScrollTransitioning || this.awaitingMapTextures || this.gridLayers == null) {
      this.pendingTileChanges = [...(this.pendingTileChanges ?? []), change]
      return
    }
    const entry = this.ensureGridLayer(change.layer)
    const key = `${change.row ?? 0},${change.col ?? 0}`
    entry.cells.get(key)?.destroy()
    entry.cells.delete(key)
    if (change.tile != null) {
      const tile = new Tile()
      tile.fromNet({ ...change.tile, row: change.row ?? 0, col: change.col ?? 0 })
      this.renderTileInto(entry, tile)
    }
  }

  flushPendingTileChanges () {
    const pending = this.pendingTileChanges ?? []
    this.pendingTileChanges = []
    for (const change of pending) {
      this.onTileChange(change)
    }
  }

  renderGridIntoLayer (grid, offsetX, offsetY, layer) {
    this.renderTiles(grid.allTiles(), { offsetX, offsetY, layer })
  }

  renderTiles (tiles, opts = {}) {
    for (const tile of tiles) {
      this.renderTile(tile, opts)
    }
  }

  renderTile(tile, opts = {}) {
    if (tile.noDraw) {
      return // collision only (a prop's footprint)
    }
    const tileSize = 16
    const offsetX = opts.offsetX ?? 0
    const offsetY = opts.offsetY ?? 0
    let layer = opts.layer ?? this.layerGrid
    if (tile.above && this.layerAbove != null && layer !== this.incomingLayer) {
      layer = this.layerAbove
      // World cells (maps sit on the 16px grid), for the occlusion ghost.
      opts.aboveKeys?.add(`${Math.floor((offsetY + tile.row * tileSize) / tileSize)},${Math.floor((offsetX + tile.col * tileSize) / tileSize)}`)
    }

    // Integer top-left cell origin. Keep vertex rounding off under camera zoom:
    // 'safe' rounding snaps each tile independently and opens 1px seams.
    const cellX = Math.round(offsetX + tile.col * tileSize)
    const cellY = Math.round(offsetY + tile.row * tileSize)
    const rotated = ((tile.textureRotation ?? 0) % 360) !== 0
    const flipped = !!(tile.textureHorizontalFlip || tile.textureVerticalFlip)
    const useCenter = rotated || flipped

    // Baked maps keep their animated tiles live (opts.animLayer).
    const animLayer = layer === this.layerAbove ? layer : (opts.animLayer ?? layer)
    if (this.renderAnimatedTile(tile, cellX, cellY, useCenter, animLayer)) {
      if (layer === this.layerAbove) {
        opts.collect?.push(layer.list[layer.list.length - 1])
      }
      return
    }

    let img
    if (tile.atlasKey && tile.frameIndex != null && tile.frameIndex >= 0) {
      if (useCenter) {
        img = this.add.image(cellX + tileSize / 2, cellY + tileSize / 2, tile.atlasKey, tile.frameIndex)
      } else {
        img = this.add.image(cellX, cellY, tile.atlasKey, tile.frameIndex).setOrigin(0)
      }
    } else if (useCenter) {
      img = this.add.image(cellX + tileSize / 2, cellY + tileSize / 2, tile.textureName)
    } else {
      img = this.add.image(cellX, cellY, tile.textureName).setOrigin(0)
    }

    // Tiles are drawn at exactly 16px on whole pixels: the camera snaps its
    // scroll to whole screen pixels (patchCameraScrollSnap), so tile edges
    // meet without gaps and need no oversizing (which stretched a texel).
    img.setVertexRoundMode('off')
    img.angle = tile.textureRotation
    img.flipX = tile.textureHorizontalFlip
    img.flipY = tile.textureVerticalFlip
    layer.add(img)
    if (layer === this.layerAbove) {
      opts.collect?.push(img)
    }
  }

  // Tiles with a Tiled <animation> become looping sprites. Returns false for
  // static tiles so renderTile draws a plain image.
  renderAnimatedTile (tile, cellX, cellY, useCenter, layer) {
    if (!this.animatesTile(tile)) {
      return false
    }
    const anim = this.tileAnimations.get(tileAnimKey(tile.atlasKey, tile.frameIndex))
    const key = tileAnimKey(tile.atlasKey, tile.frameIndex)
    if (!this.anims.exists(key)) {
      this.anims.create(phaserTileAnimConfig(anim))
    }

    const tileSize = 16
    const sprite = useCenter
      ? this.add.sprite(cellX + tileSize / 2, cellY + tileSize / 2, tile.atlasKey, tile.frameIndex)
      : this.add.sprite(cellX, cellY, tile.atlasKey, tile.frameIndex).setOrigin(0)
    sprite.setVertexRoundMode('off')
    sprite.angle = tile.textureRotation
    sprite.flipX = tile.textureHorizontalFlip
    sprite.flipY = tile.textureVerticalFlip
    if (anim.synced) {
      // Driven by one scene clock (updateSyncedTiles), not per-sprite timers,
      // so every cell (and every map) shows the same frame: water flows.
      sprite.setFrame(anim.frames[syncedStartFrame(anim, Date.now())])
      this.syncedTiles = this.syncedTiles ?? []
      this.syncedTiles.push({ sprite, anim })
    } else {
      sprite.play({ key, startFrame: tileAnimStartFrame(tile.row, tile.col, anim.frames.length) })
    }
    layer.add(sprite)
    return true
  }

  /**
   * The void beyond the map: the current map's base tile (mostly water)
   * repeated over the camera's view, under every map view, so only the area
   * no map covers shows it. Follows the base tile's synced animation, so it
   * flows with the water on the map.
   */
  updateBiomeFill () {
    if (this.grid == null || this.layerFill == null) {
      return
    }
    if (this.biomeFillGrid !== this.grid) {
      this.biomeFillGrid = this.grid
      this.biomeFillTile = baseFillTile(this.grid)
      this.biomeFill?.destroy()
      this.biomeFill = null
    }
    const t = this.biomeFillTile
    const key = t?.atlasKey ?? t?.textureName
    if (key == null || !this.textures.exists(key)) {
      return // nothing to fill with, or its texture is still loading
    }
    if (this.biomeFill == null) {
      this.biomeFill = this.add.tileSprite(0, 0, 16, 16, key, t.atlasKey != null ? t.frameIndex : undefined).setOrigin(0)
      this.layerFill.add(this.biomeFill)
    }
    const f = this.biomeFill
    const r = fillRect(this.cameras.main.worldView)
    if (f.x !== r.x || f.y !== r.y) {
      f.setPosition(r.x, r.y)
    }
    if (f.width !== r.width || f.height !== r.height) {
      f.setSize(r.width, r.height)
    }
    if (t.atlasKey != null) {
      const anim = this.tileAnimations?.get(tileAnimKey(t.atlasKey, t.frameIndex))
      const frame = anim != null ? anim.frames[syncedStartFrame(anim, Date.now())] : t.frameIndex
      if (f.frame?.name !== frame) {
        f.setFrame(frame)
      }
    }
  }

  updateSyncedTiles () {
    if (!this.syncedTiles?.length) {
      return
    }
    // Runs every frame: avoid allocating unless a tile was destroyed.
    const now = Date.now()
    let lastAnim = null
    let lastFrame = null
    let destroyed = false
    for (const { sprite, anim } of this.syncedTiles) {
      if (!sprite.active) {
        destroyed = true // destroyed with its layer
        continue
      }
      if (anim !== lastAnim) {
        lastAnim = anim
        lastFrame = anim.frames[syncedStartFrame(anim, now)]
      }
      if (sprite.frame?.name !== lastFrame) {
        sprite.setFrame(lastFrame)
      }
    }
    if (destroyed) {
      this.syncedTiles = this.syncedTiles.filter(({ sprite }) => sprite.active)
    }
  }

  preloadTilesets() {
    this.queueGridTextureLoads(this.grid)
  }

  preloadAllGridTextures() {
    this.queueGridTextureLoads(this.grid)
  }

  /**
   * Queue the tilesets and images of a map and the maps drawn around it
   * (continuous-pan: grid.neighbours, one level only: a neighbour's own
   * neighbours are not drawn, and following them walked every map ever
   * visited, slower on every seam crossing).
   */
  queueGridTextureLoads (grid) {
    for (const n of grid.neighbours ?? []) {
      if (n.grid != null && n.grid !== grid) {
        this.queueOneGridTextureLoads(n.grid)
      }
    }
    this.queueOneGridTextureLoads(grid)
  }

  queueOneGridTextureLoads (grid) {
    // Animated tiles from every grid seen (incoming scroll grids included);
    // keys are per atlas, so grids sharing a tileset share animations.
    this.tileAnimations = indexTileAnimations(grid.tilesets, this.tileAnimations)

    for (const tileset of grid.tilesets ?? []) {
      if (!tileset.key || !tileset.image || this.textures.exists(tileset.key)) {
        continue
      }

      this.load.spritesheet(tileset.key, tileset.image, {
        frameWidth: tileset.tileWidth ?? 16,
        frameHeight: tileset.tileHeight ?? 16
      })
    }

    for (const tile of grid.allLayerTiles?.() ?? grid.allTiles()) {
      // Atlas tiles come with their tileset; collision-only tiles (a prop's
      // footprint) and blank ones have no image to load.
      if (tile.atlasKey || tile.noDraw || !tile.textureName) {
        continue
      }

      if (tile.textureName?.includes('#')) {
        continue
      }

      if (this.textures.exists(tile.textureName)) {
        continue
      }

      this.load.image(tile.textureName, 'img/textures/tiles/' + tile.textureName)
    }
  }

  /**
   * continuous-pan: the player crossed a seam onto the next map. Positions
   * are world positions (the map's origin is added), so the player and
   * everything else stay where they are: only the map views are synced (a
   * map that left the 3x3 goes, a new one is drawn).
   */
  crossInto (newGrid) {
    if (this.isScrollTransitioning || this.isWarping) {
      return false
    }
    perfEvent('cross', { detail: newGrid?.gridId })
    this.grid = newGrid
    window.gameState.grid = newGrid
    this.darkKey = null
    this.queueGridTextureLoads(newGrid)
    if (this.load.list.size > 0 || this.load.isLoading()) {
      this.awaitingMapTextures = true
      this.load.once('complete', () => {
        this.awaitingMapTextures = false
        this.renderGrid({ sliced: true })
        this.flushPendingTileChanges()
      })
      this.load.start()
      return true
    }
    this.renderGrid({ sliced: true })
    this.flushPendingTileChanges()
    if (isCollisionDebugEnabled()) {
      refreshCollisionDebugOverlay()
    }
    return true
  }

  // ALttP-style screen scroll: the camera pans at a constant speed from where it
  // is to exactly where it will rest on the new grid (about one screen), while
  // the local player keeps walking a short way onto the new grid. Linear motion
  // with no overshoot or end snap keeps it readable and comfortable.
  beginScrollTransition (newGrid, transition) {
    perfEvent('scroll', { detail: newGrid?.gridId })
    const deltaX = transition?.scrollDeltaX ?? 0
    const deltaY = transition?.scrollDeltaY ?? 0

    if (!transition || (deltaX === 0 && deltaY === 0)) {
      return false
    }

    if (this.isScrollTransitioning) {
      return false
    }

    this.isScrollTransitioning = true
    this.pendingTransitionSpawns = []
    this.pendingTransitionDespawns = []

    const localEnt = this.localPlayerEntity()
    this.stopFollowing(localEnt)

    this.activeTransition = {
      newGrid,
      deltaX,
      deltaY,
      // Old-grid coordinates. Predicted from the server's edge-entry rules and
      // replaced by the authoritative position when it arrives.
      playerTarget: this.predictTransitionEntry(localEnt, newGrid, deltaX, deltaY),
      playerStart: null
    }

    this.cameras.main.stopFollow()

    this.queueGridTextureLoads(newGrid)

    // isLoading() is only true once start() runs, so also check the queue:
    // a tileset first seen on the incoming grid would otherwise never load
    // and render as Phaser's missing texture.
    if (this.load.list.size > 0 || this.load.isLoading()) {
      this.load.once('complete', () => this.runScrollTransition())
      this.load.start()
      return true
    }

    this.runScrollTransition()
    return true
  }

  localPlayerEntity () {
    const localId = window.gameState?.localPlayerEntityId
    return localId != null ? this.entities[localId] ?? null : null
  }

  // Mirrors server tryEdgeTransition: the player enters at the facing edge of the
  // new grid, keeping their position on the other axis.
  predictTransitionEntry (localEnt, newGrid, deltaX, deltaY) {
    if (localEnt == null) {
      return null
    }

    const newW = newGrid.colCount * TILE_SIZE
    const newH = newGrid.rowCount * TILE_SIZE
    let localX = localEnt.x ?? localEnt.img?.x ?? 0
    let localY = localEnt.y ?? localEnt.img?.y ?? 0

    if (deltaX > 0) {
      localX = 0
    } else if (deltaX < 0) {
      localX = newW - ENTITY_SIZE
    }

    if (deltaY > 0) {
      localY = 0
    } else if (deltaY < 0) {
      localY = newH - ENTITY_SIZE
    }

    return { x: localX + deltaX, y: localY + deltaY }
  }

  runScrollTransition () {
    const t = this.activeTransition
    const { newGrid, deltaX, deltaY } = t
    const currentW = this.grid.colCount * TILE_SIZE
    const currentH = this.grid.rowCount * TILE_SIZE
    const newW = newGrid.colCount * TILE_SIZE
    const newH = newGrid.rowCount * TILE_SIZE
    const cam = this.cameras.main
    const zoom = cam.zoom || 1

    cam.stopFollow()

    this.incomingLayer = this.add.layer()
    if (newGrid.layers?.length > 0) {
      for (const layerDef of newGrid.layers) {
        this.renderTiles(layerDef.tiles, {
          offsetX: deltaX,
          offsetY: deltaY,
          layer: this.incomingLayer
        })
      }
    } else {
      this.renderGridIntoLayer(newGrid, deltaX, deltaY, this.incomingLayer)
    }
    for (const prop of newGrid.props ?? []) {
      if (prop.atlasKey && this.textures.exists(prop.atlasKey)) {
        this.incomingLayer.add(this.add.image(prop.x + deltaX, prop.y + deltaY, prop.atlasKey, prop.frameIndex).setOrigin(0))
      }
    }
    // Draw the incoming grid beneath entities so the player walks over it.
    this.children.moveBelow(this.incomingLayer, this.layerFloorEntities ?? this.layerEntities)

    this.snapCameraScroll()
    const startScrollX = cam.scrollX
    const startScrollY = cam.scrollY

    // Where the camera will rest once the new grid is live: the same
    // centre-on-player + clamp-to-bounds that finishScrollTransition applies,
    // expressed in old-grid coordinates. Ending exactly here avoids a snap.
    const localImg = this.localPlayerEntity()?.img ?? null
    const target = t.playerTarget ?? (localImg != null ? { x: localImg.x, y: localImg.y } : null)
    cam.setBounds(deltaX, deltaY, newW, newH)
    if (target != null) {
      cam.centerOn(target.x, target.y)
    } else {
      cam.centerToBounds()
    }
    const endScrollX = Math.round(cam.scrollX * zoom) / zoom
    const endScrollY = Math.round(cam.scrollY * zoom) / zoom

    const minX = Math.min(0, deltaX)
    const minY = Math.min(0, deltaY)
    const maxX = Math.max(currentW, deltaX + newW)
    const maxY = Math.max(currentH, deltaY + newH)
    cam.setBounds(minX, minY, maxX - minX, maxY - minY)
    cam.scrollX = startScrollX
    cam.scrollY = startScrollY

    if (localImg != null) {
      t.playerStart = { x: localImg.x, y: localImg.y }
      this.playWalkAnimation(localImg, 0, 0, Math.sign(deltaX), Math.sign(deltaY))
      // Keep walking for the whole scroll (the walk otherwise times out to idle).
      t.walkState = localImg.state
    }

    // Constant speed, scaled by how far the view actually travels relative to
    // its own size, so every screen edge takes the same time to cross.
    const viewW = cam.width / zoom
    const viewH = cam.height / zoom
    const screens = Math.max(
      Math.abs(endScrollX - startScrollX) / viewW,
      Math.abs(endScrollY - startScrollY) / viewH
    )
    const duration = Math.max(SCROLL_TRANSITION_MIN_MS, screens * SCROLL_TRANSITION_MS_PER_SCREEN)
    const progress = { p: 0 }

    this.tweens.add({
      targets: progress,
      p: 1,
      duration,
      ease: 'Linear',
      onUpdate: () => {
        const p = progress.p
        const x = startScrollX + (endScrollX - startScrollX) * p
        const y = startScrollY + (endScrollY - startScrollY) * p
        cam.scrollX = Math.round(x * zoom) / zoom
        cam.scrollY = Math.round(y * zoom) / zoom
        this.stepTransitionPlayer(p)
      },
      onComplete: () => {
        cam.scrollX = endScrollX
        cam.scrollY = endScrollY
        this.stepTransitionPlayer(1)
        this.finishScrollTransition()
      }
    })
  }

  // The player walks from where they stood to their entry point on the new grid
  // over the course of the scroll (typically about one tile).
  stepTransitionPlayer (p) {
    const t = this.activeTransition
    const img = this.localPlayerEntity()?.img
    if (t == null || img == null || t.playerStart == null || t.playerTarget == null) {
      return
    }

    img.x = Math.round(t.playerStart.x + (t.playerTarget.x - t.playerStart.x) * p)
    img.y = Math.round(t.playerStart.y + (t.playerTarget.y - t.playerStart.y) * p)
    if (t.walkState != null) {
      img.playState?.(t.walkState)
    }
  }

  finishScrollTransition () {
    const { newGrid } = this.activeTransition

    if (this.incomingLayer != null) {
      this.incomingLayer.destroy(true)
      this.incomingLayer = null
    }

    this.clearMapViews()
    this.layerGrid.removeAll(true)
    this.layerAbove?.removeAll(true)
    this.aboveCells?.clear()

    // Old-grid entities stay visible while they scroll off screen; drop them
    // now, before any new-grid spawns that might reuse an id.
    for (const id of this.pendingTransitionDespawns) {
      this.onEntityDespawn(id)
    }
    this.pendingTransitionDespawns = []

    for (const ent of Object.values(this.entities)) {
      delete ent.transitionIncoming
      if (ent.img != null) {
        ent.img.x = ent.x
        ent.img.y = ent.y
      }
    }

    this.grid = newGrid
    window.gameState.grid = newGrid
    this.renderGrid()
    this.configureCamera()
    this.isScrollTransitioning = false
    this.flushPendingTileChanges()

    this.activeTransition = null

    for (const ent of this.pendingTransitionSpawns) {
      this.onEntitySpawn(ent)
    }
    this.pendingTransitionSpawns = []

    const localEnt = this.localPlayerEntity()
    if (localEnt?.img != null) {
      const cam = this.cameras.main
      cam.centerOn(localEnt.img.x, localEnt.img.y)
      this.snapCameraScroll()
      this.ensureCameraFollow(localEnt)
    }

    if (isCollisionDebugEnabled()) {
      refreshCollisionDebugOverlay()
    }
  }

  // Where an entity's sprite sits right now. New-grid entities spawned during a
  // scroll are drawn offset into the old grid's frame so they slide in with
  // their map.
  entityRenderPosition (ent) {
    const t = this.activeTransition
    if (t != null && ent.transitionIncoming) {
      return { x: (ent.x ?? 0) + t.deltaX, y: (ent.y ?? 0) + t.deltaY }
    }
    return { x: ent.x ?? 0, y: ent.y ?? 0 }
  }

  queueTransitionSpawn (ent) {
    // Ids already on screen (the local player, or an old-grid entity still
    // scrolling out) are reconciled once the transition completes.
    if (this.entities[ent.entityId] != null) {
      this.pendingTransitionSpawns.push(ent)
      return
    }

    if (ent.state == null) {
      ent.state = this.initialStateForEntity(ent)
    }
    ent.transitionIncoming = true
    this.entities[ent.entityId] = ent

    if (this.canRenderEntity()) {
      this.renderEntity(ent)
    } else {
      this.load.once('complete', () => this.renderEntity(ent))
    }
  }

  queueTransitionDespawn (entityId) {
    if (this.entities[entityId]?.transitionIncoming) {
      this.onEntityDespawn(entityId)
      return
    }
    this.pendingTransitionDespawns.push(entityId)
  }

  handleTransitionEntityPosition (entpos) {
    if (!this.isScrollTransitioning || this.activeTransition == null) {
      return false
    }

    const localId = window.gameState.localPlayerEntityId
    if (localId == null) {
      return false
    }

    if (entpos.entityId !== localId) {
      const other = this.entities[entpos.entityId]
      if (!other?.transitionIncoming) {
        return false
      }

      other.x = entpos.x
      other.y = entpos.y
      if (other.img != null) {
        const pos = this.entityRenderPosition(other)
        other.img.setPosition(pos.x, pos.y)
      }
      return true
    }

    const ent = this.entities[localId]
    if (ent?.img == null) {
      return false
    }

    // Server position is in new-grid coordinates; the walk-in target is in the
    // old grid's frame until the transition completes.
    ent.x = entpos.x
    ent.y = entpos.y
    this.activeTransition.playerTarget = {
      x: entpos.x + this.activeTransition.deltaX,
      y: entpos.y + this.activeTransition.deltaY
    }

    this.stopFollowing(ent)

    return true
  }

  onEntityAppearance ({ entityId, appearance }) {
    if (entityId === window.gameState?.localPlayerEntityId) {
      saveAppearance(appearance)
    }
    const ent = this.entities[entityId]
    if (ent == null) {
      return
    }
    this.applyEntityAppearance(ent, appearance)
  }

  /**
   * Show a new look; a change of size (adult/child) needs the other rig, so
   * the sprite is made again.
   */
  applyEntityAppearance (ent, appearance) {
    ent.appearance = appearance
    if (ent.img?.rig != null && ent.img.rig.size !== sizeOf(appearance)) {
      const wasFollowed = this.playerFollowTarget === ent.img
      ent.img.destroy()
      ent.img = null
      if (wasFollowed) {
        this.cameras.main.stopFollow()
        this.playerFollowTarget = null
      }
      this.renderEntity(ent)
      return
    }
    ent.img?.setAppearance?.(appearance)
  }

  renderConnectionResponse(r) {
    this.text = 'Server: ' + r.serverVersion
  }

  onEntitySpawn (ent) {
    if (ent.state == null) {
      ent.state = this.initialStateForEntity(ent)
    }

    const existing = this.entities[ent.entityId]
    if (existing != null) {
      existing.definition = ent.definition ?? existing.definition
      existing.state = ent.state ?? existing.state
      if (ent.appearance != null) {
        this.applyEntityAppearance(existing, ent.appearance)
      }
      existing.x = ent.x ?? existing.x
      existing.y = ent.y ?? existing.y
      existing.label = ent.label ?? existing.label
      if (existing.img != null) {
        // A short way (re-sent after crossing into the next map): slide.
        if (Math.abs(existing.img.x - existing.x) + Math.abs(existing.img.y - existing.y) <= 32) {
          this.moveEntityTo(existing, existing.x, existing.y)
          return
        }
        existing.img.x = existing.x
        existing.img.y = existing.y
        return
      }
      this.renderEntity(existing)
      return
    }

    this.entities[ent.entityId] = ent
    this.renderEntity(ent)
    if (isCollisionDebugEnabled()) {
      refreshCollisionDebugOverlay()
    }
  }

  onEntityDespawn (entityId) {
    const ent = this.entities[entityId]
    if (ent?.img != null) {
      ent.img.destroy()
    }

    delete this.entities[entityId]
  }

  playWalkAnimation (img, fromX, fromY, toX, toY) {
    const dx = toX - fromX
    const dy = toY - fromY

    let state = null
    if (dx < 0 && dy < 0) {
      state = 'walkUpLeft'
    } else if (dx > 0 && dy < 0) {
      state = 'walkUpRight'
    } else if (dx < 0 && dy > 0) {
      state = 'walkDownLeft'
    } else if (dx > 0 && dy > 0) {
      state = 'walkDownRight'
    } else if (dx > 0) {
      state = 'walkRight'
    } else if (dx < 0) {
      state = 'walkLeft'
    } else if (dy > 0) {
      state = 'walkDown'
    } else if (dy < 0) {
      state = 'walkUp'
    }

    if (state != null && img.playState != null) {
      img.playState(state)
      return
    }

    if (state != null) {
      const animKey = this.animKeyForEntity('player', state)
      // Don't restart mid-stride on every MoveRequest (~67ms) or the clip
      // never advances past the first frame.
      img.play(animKey, true)
    }
  }

  updateLocalPlayerIdleAnimation () {
    if (isMovementKeyDown()) {
      return
    }

    const localId = window.gameState?.localPlayerEntityId
    if (localId == null) {
      return
    }

    const ent = this.entities[localId]
    const img = ent?.img
    if (img == null || ent.definition !== 'player') {
      return
    }
    // Moved by the server (click-to-walk, a portal's pull or push): keep
    // walking until the moves stop.
    if (ent.following || this.time.now - (ent.lastMovedAt ?? -Infinity) < 150) {
      return
    }
    // Seated (server sit.go): stay in the sit pose until the server says.
    if (ent.state === 'sit') {
      img.playState?.('sit')
      return
    }

    if (img.playState != null) {
      img.playState('idle')
      return
    }

    const idleKey = this.animKeyForEntity('player', 'idle')
    const animKey = img.anims?.currentAnim?.key
    if (animKey != null && animKey !== idleKey) {
      img.play(idleKey)
    }
  }

  moveEntityTo (ent, x, y) {
    const img = ent.img
    if (img == null) {
      return
    }

    if (img.x === x && img.y === y) {
      return
    }
    // Positions are re-sent every frame: one we are already walking to is not
    // a new step (it would restart the walk over e.g. an NPC turning to talk).
    if (ent.following && ent.moveTarget?.x === x && ent.moveTarget?.y === y) {
      return
    }
    ent.moveTarget = { x, y }
    ent.lastMovedAt = this.time.now

    if (ent.definition === 'player' || img.playState != null) {
      this.playWalkAnimation(img, img.x, img.y, x, y)
    }

    // The sprite walks there at the server's pace (updateFollowers).
    ent.following = true
    this.followers = this.followers ?? new Set()
    this.followers.add(ent)
  }

  /** Each frame: move every following sprite towards its server position (follower.js). */
  updateFollowers () {
    if (this.followers == null || this.followers.size === 0) {
      return
    }
    const dt = this.game?.loop?.delta ?? 16.7
    for (const ent of this.followers) {
      const img = ent.img
      if (img == null || !img.active || ent.moveTarget == null) {
        this.stopFollowing(ent)
        continue
      }
      const next = followStep(img, ent.moveTarget, dt)
      img.setPosition(next.x, next.y)
      if (next.done) {
        this.stopFollowing(ent)
      }
    }
  }

  /** Stop an entity's sprite where it is (transitions take it over). */
  stopFollowing (ent) {
    if (ent == null) {
      return
    }
    ent.following = false
    this.followers?.delete(ent)
  }

  onEntityPosition (entpos) {
    const ent = this.entities[entpos.entityId]

    if (ent == null) {
      return
    }

    ent.x = entpos.x
    ent.y = entpos.y

    if (ent.img == null) {
      this.renderEntity(ent)
    }

    if (ent.img == null) {
      return
    }

    this.ensureCameraFollow(ent)
    this.moveEntityTo(ent, entpos.x, entpos.y)

    const localId = window.gameState?.localPlayerEntityId
    if (isCollisionDebugEnabled() && localId != null && entpos.entityId === localId) {
      this.updateCollisionDebugPlayerOutline(entpos.x, entpos.y)
    }
  }

  onEntityChange(ec) {
    // Sounds for what happened (a swing, a rock cracking or breaking,
    // stones picked up, an offering on the totem): SoundEffects.effectsForState. Before the entity
    // lookup: a rock that broke this frame is already despawned.
    const ent = this.entities[ec.entityId]
    const swung = /^(swing|chop|dig)(?:Up|Down|Left|Right)$/.exec(String(ec.newState))
    const landMs = swung != null ? ent?.img?.swingLandsAtMs?.(facingFromState(ec.newState), swung[1]) : undefined
    window.soundEffects?.playForState?.(ec.newState, landMs, ent?.definition)

    if (ent == null) {
      logGreyvar('entity change for unknown entity', ec)
      return
    }

    // An NPC turns to face someone talking to it, and stays idle.
    if (String(ec.newState).startsWith('face') && ent.img?.playState != null) {
      ent.img.faceTo(facingFromState(ec.newState) ?? 'Down')
      return
    }

    // A tool swung (server frame_use.go broadcastSwing): a pickaxe at a
    // rock (swing), an axe at a stump (chop), a spade in sand or clay
    // (dig). Once.
    if (swung != null && ent.img?.playSwing != null) {
      ent.img.playSwing(facingFromState(ec.newState) ?? 'Down', swung[1])
      return
    }

    // On or off a ladder (server ladder.go): climbing from behind.
    if ((ec.newState === 'climb' || ec.newState === 'idle') && ent.img?.setClimbing != null) {
      ent.img.setClimbing(ec.newState === 'climb')
    }

    // Another player pressed the action key: a one-off use animation.
    if (String(ec.newState).startsWith('use') && ent.img?.playUse != null) {
      ent.img.playUse(facingFromState(ec.newState) ?? 'Down')
      return
    }

    if (ec.newState) {
      // Bumps are momentary events; keep the entity's real state for re-renders.
      if (!String(ec.newState).startsWith('bump')) {
        ent.state = ec.newState
      }
      const animKey = this.animKeyForEntity(ent.definition, ec.newState)
      if (ent.img?.playState != null) {
        ent.img.playState(ec.newState)
      } else if (ent.img?.anims?.exists(animKey)) {
        ent.img.play(animKey)
      } else {
        const entdef = window.gameState.entdefs.get(ent.definition)
        const state = entdef?.states?.find((s) => s?.name === ec.newState)
        const frame = state?.frames?.[0]
        if (ent.img != null && frame != null) {
          ent.img.setFrame(frame)
        }
      }
    }

    if (isCollisionDebugEnabled()) {
      refreshCollisionDebugOverlay()
    }
  }

  showCollisionDebugOverlay () {
    this.hideCollisionDebugOverlay()
    this.layerCollisionDebug = this.add.layer()
    this.layerCollisionDebug.setDepth(20)

    for (let row = 0; row < this.grid.rowCount; row++) {
      for (let col = 0; col < this.grid.colCount; col++) {
        // What the server collides with, not just the top tile drawn
        // (generated cliff faces and flowers sit above the real terrain).
        const tile = this.grid.collisionTileAt(row, col)
        if (tile == null) {
          continue
        }

        if (tile.collision?.length > 0) {
          for (const rect of tileCollisionRectsWorld(tile)) {
            const box = this.add.rectangle(
              rect.x,
              rect.y,
              rect.w,
              rect.h,
              0xff3333,
              0.55
            ).setOrigin(0)
            this.layerCollisionDebug.add(box)
          }
          continue
        }

        if (tile.collisionFromTsx) {
          continue
        }

        const blocked = isLegacyTileBlocked(tile)
        const cell = this.add.rectangle(
          col * TILE_SIZE,
          row * TILE_SIZE,
          TILE_SIZE,
          TILE_SIZE,
          blocked ? 0xff3333 : 0x33ff66,
          blocked ? 0.35 : 0.18
        ).setOrigin(0)
        this.layerCollisionDebug.add(cell)
      }
    }

    for (const ent of Object.values(this.entities)) {
      const entdef = window.gameState?.entdefs?.get(ent.definition)
      for (const rect of entityCollisionRectsWorld(ent, entdef)) {
        const box = this.add.rectangle(
          rect.x,
          rect.y,
          rect.w,
          rect.h,
          0xff9933,
          0.45
        ).setOrigin(0)
        this.layerCollisionDebug.add(box)
      }
    }

    const localId = window.gameState?.localPlayerEntityId
    const localEnt = localId != null ? this.entities[localId] : null
    if (localEnt?.img != null) {
      const [hx, hy, hw, hh] = this.playerHitbox()
      this.collisionDebugPlayerOutline = this.add.rectangle(
        localEnt.img.x + hx,
        localEnt.img.y + hy,
        hw,
        hh
      ).setOrigin(0).setStrokeStyle(1, 0x3399ff, 1).setFillStyle(0x3399ff, 0.12)
      this.layerCollisionDebug.add(this.collisionDebugPlayerOutline)
    }

    if (this.layerEntities) {
      this.layerEntities.setDepth(30)
    }
    this.layerAbove?.setDepth(31)
    this.occlusionGhost?.root.setDepth(32)
  }

  hideCollisionDebugOverlay () {
    if (this.layerCollisionDebug != null) {
      this.layerCollisionDebug.destroy(true)
      this.layerCollisionDebug = null
    }
    this.collisionDebugPlayerOutline = null
  }

  updateCollisionDebugPlayerOutline (x, y) {
    if (this.collisionDebugPlayerOutline != null) {
      const [hx, hy] = this.playerHitbox()
      this.collisionDebugPlayerOutline.setPosition(x + hx, y + hy)
    }
  }

  /** Player collision box [x, y, w, h] within its cell (rig.yml `hitbox`). */
  playerHitbox () {
    const hb = getRig(this)?.hitbox
    return Array.isArray(hb) && hb.length === 4 ? hb : [0, 0, ENTITY_SIZE, ENTITY_SIZE]
  }
}
