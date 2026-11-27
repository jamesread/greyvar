import { showDialog } from './dialog.js'
import { greyvarproto } from './greyvarproto.js'
import { buildGridFromMessage, resolveNeighbours } from './gridFromMessage.js'
import { normalizeEntityStateChange } from './entityUtils.js'
import { logGreyvar } from './sceneDebug.js'
import { reconnectDelayMs, setDisconnectedBanner } from './reconnect.js'
import { playerId } from './playerId.js'
import { setUseHint } from './HudShortcutButtons.js'
import { onQuestLog } from './menu/questsMenu.js'
import { plainText } from './ui/richText.js'
import { setCameraMode } from './cameraMode.js'
import { noteServerMessage } from './debugFps.js'
import { noteMessage } from './perfTrace.js'
import { effectForWorldChange } from './SoundEffects.js'

export default class ServerConnection {
  isOk = false
  // Reconnect state: attempts since the last good connection, and whether we
  // have ever connected (a reconnect must reset session state on the client).
  reconnectAttempt = 0
  hasConnected = false
  closedByUser = false
  reconnectTimer = null

  constructor () {
    this.connect()
  }

  connect () {
    try {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const address = `${protocol}//${window.location.host}/api?pid=${encodeURIComponent(playerId())}`

      console.log('address', address)

      this.sock = new WebSocket(address)
      this.sock.onclose = () => this.onClose()
      this.sock.onerror = (e) => console.error('ServerConnection error', e)
    } catch (e) {
      console.error(e)
    }

    this.sock.onopen = () => {
      this.isOk = true
      if (this.hasConnected) {
        // New server session: fresh entity ids, player and grid follow.
        window.gameState?.onReconnected?.()
      }
      this.hasConnected = true
      this.reconnectAttempt = 0
      setDisconnectedBanner(false)

      this.sendClientRequest({
        registrationRequest: {
          username: 'james'
        }
      })
    }

    this.sock.onmessage = (m) => this.onMessage(m)
  }

  sendClientRequest (request) {
    if (this.sock?.readyState !== WebSocket.OPEN) {
      return
    }

    // Send request JSON directly so new proto fields work before greyvarproto.js is regenerated.
    this.sock.send(JSON.stringify(request))
  }

  onMessage (m) {
    let receivedMessage

    const parseStart = performance.now()
    try {
      receivedMessage = JSON.parse(m.data)
    } catch (e) {
      console.error('ServerConnection failed to parse message', e, m.data)
      return
    }
    const parsed = performance.now()
    noteServerMessage(m.data?.length ?? 0, parsed - parseStart)
    try {
      this.handleMessage(receivedMessage)
    } finally {
      // Timed whole, with the server's frame stats (perfTrace.js).
      noteMessage({
        bytes: m.data?.length ?? 0,
        parseMs: parsed - parseStart,
        handleMs: performance.now() - parsed,
        stats: receivedMessage.frameStats ?? null
      }, parseStart)
    }
  }

  handleMessage (receivedMessage) {
    if (receivedMessage.connectionResponse != null) {
      setCameraMode(receivedMessage.connectionResponse.cameraMode)
      window.gameState.addMessage(receivedMessage.connectionResponse)
    }

    for (const entdef of receivedMessage.entityDefinitions ?? []) {
      window.gameState.onEntdef(entdef)
    }

    window.gameState.gridCache = window.gameState.gridCache ?? new Map()
    const newGrid = resolveNeighbours(buildGridFromMessage(receivedMessage.grid), window.gameState.gridCache)

    if (newGrid != null) {
      // Positions after this are in this map's coordinates (cameraMode.js),
      // even while a warp still fades out the old one.
      window.gameState.receivedGrid = newGrid
      const previousGridId = window.gameState.grid?.gridId ?? null
      const previousWorldId = window.gameState.grid?.worldId ?? null
      const nextGridId = newGrid.gridId ?? receivedMessage.grid?.gridId ?? receivedMessage.grid?.title ?? null
      const nextWorldId = newGrid.worldId ?? receivedMessage.grid?.worldId ?? null
      const isTransition = previousGridId != null && (
        (nextGridId != null && previousGridId !== nextGridId) ||
        (nextWorldId != null && previousWorldId !== nextWorldId)
      )
      // Stepping through a rift portal, or back out: its sound.
      const portalSound = effectForWorldChange(previousWorldId, nextWorldId)
      if (portalSound != null) {
        window.soundEffects?.play?.(portalSound)
      }
      const scrollX = newGrid.transition?.scrollDeltaX ?? 0
      const scrollY = newGrid.transition?.scrollDeltaY ?? 0
      const hasScrollTransition = isTransition && newGrid.transition != null && (scrollX !== 0 || scrollY !== 0)

      logGreyvar('ServerConnection: grid message received', {
        tileCount: newGrid.tiles?.length,
        entityCount: newGrid.entities?.length,
        gridId: nextGridId,
        isTransition,
        hasScrollTransition,
        transition: newGrid.transition,
        hasGridField: receivedMessage.grid != null
      })

      // Adjacent-map walks use a scroll tween. Teleports / world loads are a hard cut
      // (onNewGrid) so input and the local player are fully reset.
      if (hasScrollTransition) {
        window.gameState.onGridTransition(newGrid)
      } else {
        window.gameState.onNewGrid(newGrid)
      }
    }

    for (const rawId of receivedMessage.entityDespawns ?? []) {
      window.gameState.onEntityDespawn(rawId)
    }

    if (receivedMessage.worldListResponse?.worlds != null) {
      this.onWorldListResponse(receivedMessage.worldListResponse)
    }

    if (receivedMessage.consoleMessage?.text != null) {
      window.gameConsole?.log(plainText(receivedMessage.consoleMessage.text))
    }

    if (receivedMessage.dialog != null) {
      showDialog(receivedMessage.dialog)
    }

    if (receivedMessage.hudMessage != null) {
      window.hudScene?.setHudMessage?.(receivedMessage.hudMessage)
    }

    // What the use key would do now (server use_hint.go): the touch Use button.
    if (receivedMessage.useHint != null) {
      const hint = { label: receivedMessage.useHint.label ?? '', entityId: Number(receivedMessage.useHint.entityId ?? 0) }
      window.gameState.useHint = hint
      setUseHint(hint)
    }

    // The game mode's quest log (server lua_quests.go): the Quests menu.
    if (receivedMessage.questLog != null) {
      onQuestLog(receivedMessage.questLog)
    }

    if (receivedMessage.inventoryUpdate?.items != null) {
      window.gameState.onInventoryUpdate?.(receivedMessage.inventoryUpdate)
    }

    for (const itemdef of receivedMessage.itemDefinitions ?? []) {
      window.gameState.onItemDefinition?.(itemdef)
    }

    for (const recipe of receivedMessage.recipeDefinitions ?? []) {
      window.gameState.onRecipeDefinition?.(recipe)
    }

    if (receivedMessage.playerJoined != null) {
      window.gameState.onPlayerJoined(receivedMessage.playerJoined)
    }

    for (const ent of receivedMessage.entitySpawns ?? []) {
      window.gameState.onEntitySpawn(ent)
    }

    if (window.gameState.gridScene == null) {
      return
    }

    for (const entpos of receivedMessage.entityPositions ?? []) {
      window.gameState.onEntityPosition(entpos)
    }

    for (const entchange of receivedMessage.entityStateChanges ?? []) {
      window.gameState.gridScene.onEntityChange(normalizeEntityStateChange(entchange))
    }

    for (const change of receivedMessage.tileChanges ?? []) {
      window.gameState.gridScene.onTileChange(change)
    }

    for (const change of receivedMessage.entityAppearanceChanges ?? []) {
      window.gameState.gridScene.onEntityAppearance(normalizeEntityStateChange(change))
    }
  }

  sendInteractRequest (entityId, cell = null, facing = null) {
    const req = { entityId: Number(entityId ?? 0) }
    if (cell != null) {
      req.cell = { row: cell.row, col: cell.col }
    }
    if (facing) {
      req.facing = String(facing)
    }
    if (!req.entityId && req.cell == null) {
      return
    }
    this.sendClientRequest({ interactRequest: req })
  }

  sendDialogChoice (entityId, node, option) {
    this.sendClientRequest({ dialogChoiceRequest: { entityId: Number(entityId ?? 0), node: String(node ?? ''), option: Number(option) } })
  }

  sendCraftRequest (recipeId) {
    if (recipeId == null || recipeId === '') {
      return
    }

    this.sendClientRequest({
      craftRequest: { recipeId: String(recipeId) }
    })
  }

  /**
   * One step (x, y), or with hold: walk that way every server frame until
   * the next hold request; hold with x = y = 0 stops (MovementInput.js).
   */
  sendMoveRequest (vec) {
    const x = Math.trunc(vec.x ?? 0)
    const y = Math.trunc(vec.y ?? 0)
    const hold = vec.hold === true

    if (x === 0 && y === 0 && !hold) {
      return
    }

    // Plain JSON (see sendClientRequest): hold is newer than greyvarproto.js.
    this.sendClientRequest({ moveRequest: hold ? { x, y, hold } : { x, y } })
  }

  sendWorldListRequest () {
    this.sendClientRequest({
      worldListRequest: {}
    })
  }

  sendWorldLoadRequest (worldId) {
    this.sendClientRequest({
      worldLoadRequest: { worldId }
    })
  }

  /** @param {{level: number, seed: number, mechanics: string[], leave: boolean}} req */
  sendRiftRequest (req) {
    this.sendClientRequest({ riftRequest: req })
  }

  sendWorldReloadRequest (worldId) {
    const request = { worldReloadRequest: {} }
    if (worldId != null && worldId !== '') {
      request.worldReloadRequest.worldId = String(worldId)
    }
    this.sendClientRequest(request)
  }

  /** Developer cheat (console `impulse <n>`). */
  sendCheatRequest (impulse) {
    this.sendClientRequest({ cheatRequest: { impulse } })
  }

  /** @param {{parts?: object, palettes?: object, heldItem?: string}} req */
  sendAppearanceRequest (req) {
    this.sendClientRequest({ appearanceRequest: req })
  }

  disconnect () {
    this.closedByUser = true
    clearTimeout(this.reconnectTimer)
    this.isOk = false
    this.sock?.close()
  }

  onClose () {
    this.isOk = false
    if (this.closedByUser) {
      return
    }
    // Server restarts (air rebuilds) close the socket; keep trying.
    const delay = reconnectDelayMs(this.reconnectAttempt++)
    console.warn(`ServerConnection closed; reconnecting in ${delay}ms`)
    if (this.hasConnected) {
      setDisconnectedBanner(true)
    }
    clearTimeout(this.reconnectTimer)
    this.reconnectTimer = setTimeout(() => this.connect(), delay)
  }

  onWorldListResponse (response) {
    const worlds = response.worlds ?? []
    if (worlds.length === 0) {
      window.gameConsole?.log('no worlds found')
      return
    }

    window.gameConsole?.log(`worlds (${worlds.length}):`)
    for (const world of worlds) {
      window.gameConsole?.log(
        `  ${world.worldId} — ${world.title || world.worldId} ` +
        `(${world.gridCount ?? '?'} grids, spawn ${world.spawnGrid || '?'})`
      )
    }
  }
}
