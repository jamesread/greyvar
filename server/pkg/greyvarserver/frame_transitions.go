package greyvarserver

import (
	"strconv"
	"strings"

	"github.com/jamesread/greyvar/datlib/gridfiles"
	"github.com/jamesread/greyvar/datlib/tiled"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"github.com/jamesread/greyvar/server/pkg/worlds"
	log "github.com/sirupsen/logrus"
)

// warpPlayerToGrid moves rp through a door, pad or warp tile: no scroll
// offset, so the client fades through black even when both grids sit side by
// side in the world file.
func (s *serverInterface) warpPlayerToGrid(rp *RemotePlayer, destGridId string, x int32, y int32) bool {
	return s.moveToGrid(rp, destGridId, x, y, false)
}

func (s *serverInterface) moveToGrid(rp *RemotePlayer, destGridId string, x int32, y int32, scroll bool) bool {
	world := s.worldForPlayer(rp)
	if world == nil {
		return false
	}

	destGrid, ok := world.Grids[destGridId]
	if !ok || destGrid == nil {
		return false
	}

	oldGridId := rp.CurrentGridId
	oldWorldId := rp.CurrentWorldId

	entryX, entryY := s.resolveEntryPosition(rp.CurrentWorldId, destGridId, x, y)

	rp.PendingGridTransition = nil
	if dx, dy, ok := worlds.ScrollDeltaBetween(world, oldGridId, destGridId); scroll && ok && (dx != 0 || dy != 0) {
		rp.PendingGridTransition = &GridTransitionInfo{
			FromGridId:   oldGridId,
			ScrollDeltaX: dx,
			ScrollDeltaY: dy,
		}
	}

	for _, other := range s.remotePlayers {
		if other == rp {
			continue
		}

		if other.CurrentWorldId != oldWorldId || other.CurrentGridId != oldGridId {
			continue
		}
		// In continuous-pan they may still see the new grid: keep them
		// (frameSpawnEntities drops them if not).
		if _, _, ok := s.seesGrid(other, oldWorldId, destGridId); ok {
			continue
		}

		if _, known := other.KnownEntities[rp.Entity.ServerId]; known {
			other.PendingDespawns = append(other.PendingDespawns, rp.Entity.ServerId)
			delete(other.KnownEntities, rp.Entity.ServerId)
		}
	}

	for id := range rp.KnownEntities {
		if id == rp.Entity.ServerId {
			continue
		}
		rp.PendingDespawns = append(rp.PendingDespawns, id)
	}

	rp.CurrentGridId = destGridId
	rp.Entity.GridId = destGridId
	rp.Entity.WorldId = rp.CurrentWorldId
	rp.Entity.X = entryX
	rp.Entity.Y = entryY
	rp.NeedsGridUpdate = true
	clearSignHud(rp)
	rp.ActiveEntityIds = make(map[int64]bool)

	log.WithFields(log.Fields{
		"player":   rp.Username,
		"entityId": rp.Entity.ServerId,
		"world":    rp.CurrentWorldId,
		"fromGrid": oldGridId,
		"toGrid":   destGridId,
		"x":        entryX,
		"y":        entryY,
	}).Info("Player transitioned grid")

	return true
}

func (s *serverInterface) resolveEntryPosition(worldId string, gridId string, x int32, y int32) (int32, int32) {
	grid := s.gridById(worldId, gridId)
	if grid == nil {
		return x, y
	}

	_, _, maxX, maxY := gridPixelBounds(grid)
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x > maxX {
		x = maxX
	}
	if y > maxY {
		y = maxY
	}

	if s.isTraversableOnGrid(worldId, gridId, x, y) {
		return x, y
	}

	// Nudge along the entry edge to find open ground (common when edge tiles have collision).
	for _, delta := range []int32{4, -4, 8, -8, 12, -12, 16, -16} {
		if s.isTraversableOnGrid(worldId, gridId, x+delta, y) {
			return x + delta, y
		}
		if s.isTraversableOnGrid(worldId, gridId, x, y+delta) {
			return x, y + delta
		}
	}

	return x, y
}

// edgeTransition (map-pan) walks rp off an edge onto the next map (the
// client scrolls across; a map closed by a project refuses), entering
// at the facing edge. The entry must be open ground, found by sliding along
// the edge only (alongX: the edge runs across x): never further in, which
// would step over water or a wall at the seam (a channel between two
// islands is not crossed by walking off the map).
func (s *serverInterface) edgeTransition(rp *RemotePlayer, destId string, x, y int32, alongX bool) bool {
	if msg := s.gridLocked(rp.CurrentWorldId, destId); msg != "" {
		rp.PendingHudMessage = &msg
		rp.PendingHudEntityId = 0
		return false
	}
	ex, ey, ok := s.edgeEntry(rp.CurrentWorldId, destId, x, y, alongX)
	if !ok {
		return false
	}
	return s.moveToGrid(rp, destId, ex, ey, true)
}

func (s *serverInterface) edgeEntry(worldId, gridId string, x, y int32, alongX bool) (int32, int32, bool) {
	grid := s.gridById(worldId, gridId)
	if grid == nil {
		return x, y, false
	}
	_, _, maxX, maxY := gridPixelBounds(grid)
	x, y = min(max(x, 0), maxX), min(max(y, 0), maxY)
	for _, d := range []int32{0, 4, -4, 8, -8, 12, -12, 16, -16} {
		nx, ny := x, y
		if alongX {
			nx += d
		} else {
			ny += d
		}
		if nx < 0 || ny < 0 || nx > maxX || ny > maxY {
			continue
		}
		if s.isTraversableOnGrid(worldId, gridId, nx, ny) {
			return nx, ny, true
		}
	}
	return x, y, false
}

func (s *serverInterface) tryEdgeTransition(rp *RemotePlayer, mr *pb.MoveRequest, newX int32, newY int32) bool {
	grid := s.gridForPlayer(rp)
	world := s.worldForPlayer(rp)
	if grid == nil || world == nil || mr == nil {
		return false
	}

	ent := rp.Entity
	_, _, maxX, maxY := gridPixelBounds(grid)

	// Movement deltas: mr.X = col axis, mr.Y = row axis (matches WASD / arrow keys).
	if mr.Y < 0 && (ent.Y <= 0 || newY < 0) {
		destId, ok := worlds.AdjacentGridId(world, rp.CurrentGridId, -1, 0)
		if !ok {
			return false
		}

		dest := world.Grids[destId]
		_, _, _, entryY := gridPixelBounds(dest)
		return s.edgeTransition(rp, destId, ent.X, entryY, true)
	}

	if mr.Y > 0 && (ent.Y >= maxY || newY > maxY) {
		destId, ok := worlds.AdjacentGridId(world, rp.CurrentGridId, 1, 0)
		if !ok {
			return false
		}

		return s.edgeTransition(rp, destId, ent.X, 0, true)
	}

	if mr.X < 0 && (ent.X <= 0 || newX < 0) {
		destId, ok := worlds.AdjacentGridId(world, rp.CurrentGridId, 0, -1)
		if !ok {
			return false
		}

		dest := world.Grids[destId]
		_, _, entryX, _ := gridPixelBounds(dest)
		return s.edgeTransition(rp, destId, entryX, ent.Y, false)
	}

	if mr.X > 0 && (ent.X >= maxX || newX > maxX) {
		destId, ok := worlds.AdjacentGridId(world, rp.CurrentGridId, 0, 1)
		if !ok {
			return false
		}

		return s.edgeTransition(rp, destId, 0, ent.Y, false)
	}

	return false
}

func (s *serverInterface) tryTeleportTile(rp *RemotePlayer) bool {
	grid := s.gridForPlayer(rp)
	if grid == nil {
		return false
	}

	row, col := tileCoordsFromPixels(rp.Entity.X, rp.Entity.Y)
	if row >= grid.RowCount || col >= grid.ColCount {
		return false
	}

	rowTiles, ok := grid.Tiles[row]
	if !ok {
		return false
	}

	tile := rowTiles[col]
	if tile == nil || tile.TeleportDst == "" {
		return false
	}

	x := int32(tile.TeleportX * tileSizePx)
	y := int32(tile.TeleportY * tileSizePx)

	return s.warpPlayerToGrid(rp, tile.TeleportDst, x, y)
}

func (s *serverInterface) tryTeleportPad(rp *RemotePlayer, ent *Entity, vis tiled.TypedTileVisual) {
	if rp == nil || ent == nil {
		return
	}

	// A rift's exit and entry teleporters (rifts.go).
	switch strings.TrimSpace(entityProp(ent, vis, "rift_exit")) {
	case "complete":
		s.completeRift(rp)
		return
	case "leave":
		if err := s.leaveRift(rp); err != nil {
			s.teleportPadError(rp, ent, "The teleporter hums but does nothing: "+err.Error())
		}
		return
	}

	worldId := strings.TrimSpace(entityProp(ent, vis, "teleport_world"))
	destination := strings.TrimSpace(entityProp(ent, vis, "teleport_destination"))

	// Doors lead somewhere in the same world unless told otherwise.
	if worldId == "" && ent.Definition != "teleportPad" {
		worldId = rp.CurrentWorldId
	}
	if worldId == "" {
		s.teleportPadError(rp, ent, "Teleport failed: teleport_world is missing")
		return
	}
	if destination == "" {
		s.teleportPadError(rp, ent, "Teleport failed: teleport_destination is missing")
		return
	}

	world, err := s.ensureWorldLoaded(worldId)
	if err != nil || world == nil {
		msg := "Teleport failed: world not found (" + worldId + ")"
		if err != nil {
			msg = "Teleport failed: world not found (" + worldId + "): " + err.Error()
		}
		s.teleportPadError(rp, ent, msg)
		return
	}

	destGridId, destGrid := resolveWorldGrid(world, destination)
	if destGrid == nil {
		s.teleportPadError(rp, ent, "Teleport failed: destination not found ("+destination+")")
		return
	}

	spawnX, spawnY := spawnPositionOnGrid(destGrid)
	// teleport_x / teleport_y (tiles) pick the arrival cell, e.g. just inside
	// a house's door; otherwise the destination's spawn point.
	if tx, ty, ok := teleportCell(ent, vis); ok {
		spawnX, spawnY = tx*tileSizePx, ty*tileSizePx
	}

	log.WithFields(log.Fields{
		"player":      rp.Username,
		"padEntityId": ent.ServerId,
		"world":       worldId,
		"destination": destGridId,
		"x":           spawnX,
		"y":           spawnY,
	}).Info("Teleport pad activated")

	if worldId == rp.CurrentWorldId {
		s.warpPlayerToGrid(rp, destGridId, spawnX, spawnY)
		return
	}

	oldWorldId := rp.CurrentWorldId
	s.leaveCurrentLocation(rp)
	rp.PendingGridTransition = nil
	rp.CurrentWorldId = worldId
	rp.CurrentGridId = destGridId
	rp.Entity.WorldId = worldId
	rp.Entity.GridId = destGridId
	rp.Entity.X = spawnX
	rp.Entity.Y = spawnY
	rp.NeedsGridUpdate = true
	s.playerLeftWorld(oldWorldId)
}

func (s *serverInterface) teleportPadError(rp *RemotePlayer, ent *Entity, text string) {
	if rp == nil || text == "" {
		return
	}
	msg := text
	rp.PendingHudMessage = &msg
	if ent != nil {
		rp.PendingHudEntityId = ent.ServerId
	}
	log.WithFields(log.Fields{
		"player": rp.Username,
		"error":  text,
	}).Warn("Teleport pad error")
}

func resolveWorldGrid(world *worlds.World, destination string) (string, *gridfiles.Grid) {
	if world == nil || destination == "" {
		return "", nil
	}
	if g := world.Grids[destination]; g != nil {
		return destination, g
	}
	// Allow authors to omit the .tmj suffix.
	if !strings.HasSuffix(destination, ".tmj") {
		withExt := destination + ".tmj"
		if g := world.Grids[withExt]; g != nil {
			return withExt, g
		}
	}
	return "", nil
}

func spawnPositionOnGrid(grid *gridfiles.Grid) (int32, int32) {
	if grid == nil {
		return 0, 0
	}
	if len(grid.SpawnPoints) > 0 {
		return grid.SpawnPoints[0].X, grid.SpawnPoints[0].Y
	}
	row := grid.RowCount / 2
	col := grid.ColCount / 2
	return int32(col * tileSizePx), int32(row * tileSizePx)
}

// teleportCell reads teleport_x / teleport_y (tile coordinates); ok is false
// unless both are set and valid.
func teleportCell(ent *Entity, vis tiled.TypedTileVisual) (int32, int32, bool) {
	xs := strings.TrimSpace(entityProp(ent, vis, "teleport_x"))
	ys := strings.TrimSpace(entityProp(ent, vis, "teleport_y"))
	if xs == "" || ys == "" {
		return 0, 0, false
	}
	x, errX := strconv.Atoi(xs)
	y, errY := strconv.Atoi(ys)
	if errX != nil || errY != nil || x < 0 || y < 0 {
		return 0, 0, false
	}
	return int32(x), int32(y), true
}
