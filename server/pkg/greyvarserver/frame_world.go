package greyvarserver

import (
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"github.com/jamesread/greyvar/server/pkg/worlds"
	log "github.com/sirupsen/logrus"
)

func processWorldListRequest(s *serverInterface, rp *RemotePlayer) {
	summaries, err := worlds.ListWorlds()
	if err != nil {
		rp.PendingConsoleMessages = append(rp.PendingConsoleMessages, "world-list failed: "+err.Error())
		return
	}

	response := &pb.WorldListResponse{}
	for _, summary := range summaries {
		response.Worlds = append(response.Worlds, &pb.WorldSummary{
			WorldId:   summary.ID,
			Title:     summary.Title,
			GridCount: uint32(summary.GridCount),
			SpawnGrid: summary.SpawnGrid,
		})
	}

	rp.currentFrame.WorldListResponse = response
}

func processWorldReloadRequest(s *serverInterface, rp *RemotePlayer, req *pb.WorldReloadRequest) {
	worldId := req.GetWorldId()
	if worldId == "" {
		worldId = rp.CurrentWorldId
	}
	if worldId == "" {
		rp.PendingConsoleMessages = append(rp.PendingConsoleMessages, "world-reload failed: world id required")
		return
	}

	if err := s.reloadWorld(worldId); err != nil {
		rp.PendingConsoleMessages = append(rp.PendingConsoleMessages, "world-reload failed: "+err.Error())
		log.WithFields(log.Fields{
			"player": rp.Username,
			"world":  worldId,
			"error":  err.Error(),
		}).Warn("world-reload failed")
		return
	}

	for _, player := range s.remotePlayers {
		if player.CurrentWorldId != worldId {
			continue
		}
		if err := s.loadPlayerWorld(player, worldId); err != nil {
			player.PendingConsoleMessages = append(player.PendingConsoleMessages,
				"world-reload failed: "+err.Error())
			continue
		}
		player.PendingConsoleMessages = append(player.PendingConsoleMessages,
			"reloaded world "+worldId+" (grid "+player.CurrentGridId+")")
	}
}

func (s *serverInterface) reloadWorld(worldId string) error {
	if worldId == "" {
		return errSpawnGridMissing
	}

	if inst := s.riftFor(worldId); inst != nil {
		return s.regenerateRift(inst)
	}
	if s.endless[worldId] != nil {
		return errEndlessReload
	}

	s.purgeWorldEntities(worldId)
	delete(s.loadedWorlds, worldId)

	_, err := s.ensureWorldLoaded(worldId)
	if err != nil {
		return err
	}

	log.WithFields(log.Fields{
		"world": worldId,
	}).Info("Reloaded world from disk")

	return nil
}

func (s *serverInterface) purgeWorldEntities(worldId string) {
	toDespawn := make([]int64, 0)
	for id, ent := range s.entityInstances {
		if ent == nil || ent.WorldId != worldId || s.isPlayerEntity(ent) {
			continue
		}
		toDespawn = append(toDespawn, id)
	}

	for _, id := range toDespawn {
		delete(s.entityInstances, id)
		for _, rp := range s.remotePlayers {
			if _, known := rp.KnownEntities[id]; known {
				rp.PendingDespawns = append(rp.PendingDespawns, id)
				delete(rp.KnownEntities, id)
			}
			if rp.ActiveEntityIds != nil {
				delete(rp.ActiveEntityIds, id)
			}
		}
	}
}

func (s *serverInterface) mountWorld(world *worlds.World) {
	if world == nil {
		return
	}

	s.loadedWorlds[world.ID] = world
	for gridId, grid := range world.Grids {
		s.instantiateGridEntities(world.ID, gridId, grid)
	}
	s.applyDoneRepairs(world.ID)
}

func (s *serverInterface) isPlayerEntity(ent *Entity) bool {
	if ent == nil {
		return false
	}
	for _, rp := range s.remotePlayers {
		if rp.Entity != nil && rp.Entity.ServerId == ent.ServerId {
			return true
		}
	}
	return false
}

func processWorldLoadRequest(s *serverInterface, rp *RemotePlayer, req *pb.WorldLoadRequest) {
	worldId := req.GetWorldId()
	if worldId == "" {
		rp.PendingConsoleMessages = append(rp.PendingConsoleMessages, "world-load failed: world id required")
		return
	}

	if err := s.loadPlayerWorld(rp, worldId); err != nil {
		rp.PendingConsoleMessages = append(rp.PendingConsoleMessages, "world-load failed: "+err.Error())
		log.WithFields(log.Fields{
			"player": rp.Username,
			"world":  worldId,
			"error":  err.Error(),
		}).Warn("world-load failed")
		return
	}

	rp.PendingConsoleMessages = append(rp.PendingConsoleMessages,
		"loaded world "+worldId+" (grid "+rp.CurrentGridId+")")
}

func (s *serverInterface) loadPlayerWorld(rp *RemotePlayer, worldId string) error {
	world, err := s.ensureWorldLoaded(worldId)
	if err != nil {
		return err
	}
	oldWorldId := rp.CurrentWorldId

	s.leaveCurrentLocation(rp)

	spawnGridId, spawnX, spawnY, ok := worlds.PlayerSpawnLocation(world)
	if !ok {
		return errSpawnGridMissing
	}

	if world.Grids[spawnGridId] == nil {
		return errSpawnGridMissing
	}
	rp.CurrentWorldId = worldId
	rp.CurrentGridId = spawnGridId
	rp.Entity.WorldId = worldId
	rp.Entity.GridId = spawnGridId
	rp.Entity.X = spawnX
	rp.Entity.Y = spawnY
	rp.NeedsGridUpdate = true
	// (Re)loaded: the client is sent every map afresh (continuous-pan).
	rp.sentGrids = nil

	log.WithFields(log.Fields{
		"player": rp.Username,
		"world":  worldId,
		"grid":   spawnGridId,
	}).Info("Player loaded world")

	if oldWorldId != worldId {
		s.playerLeftWorld(oldWorldId)
	}
	return nil
}

func (s *serverInterface) leaveCurrentLocation(rp *RemotePlayer) {
	oldGridId := rp.CurrentGridId
	oldWorldId := rp.CurrentWorldId

	for _, other := range s.remotePlayers {
		if other == rp {
			continue
		}

		if other.CurrentWorldId != oldWorldId || other.CurrentGridId != oldGridId {
			continue
		}

		if _, known := other.KnownEntities[rp.Entity.ServerId]; known {
			other.PendingDespawns = append(other.PendingDespawns, rp.Entity.ServerId)
			delete(other.KnownEntities, rp.Entity.ServerId)
		}
	}

	for id := range rp.KnownEntities {
		if rp.Entity != nil && id == rp.Entity.ServerId {
			continue
		}
		rp.PendingDespawns = append(rp.PendingDespawns, id)
	}

	clearSignHud(rp)
	rp.ActiveEntityIds = make(map[int64]bool)
	s.resetPush(rp)
	if rp.Entity != nil {
		s.refreshPlates(oldWorldId, oldGridId, rp.Entity.ServerId)
	}
}

func frameConsoleMessages(s *serverInterface, p *RemotePlayer) {
	if len(p.PendingConsoleMessages) == 0 {
		return
	}

	p.currentFrame.ConsoleMessage = &pb.ConsoleMessage{
		Text: p.PendingConsoleMessages[0],
	}
	p.PendingConsoleMessages = p.PendingConsoleMessages[1:]
}

func frameHudMessages(s *serverInterface, p *RemotePlayer) {
	if p.PendingHudMessage == nil {
		return
	}
	p.currentFrame.HudMessage = &pb.HudMessage{
		Text:     *p.PendingHudMessage,
		EntityId: p.PendingHudEntityId,
		Sticky:   p.PendingHudMessage == p.pendingHudSticky,
	}
	p.PendingHudMessage = nil
	p.PendingHudEntityId = 0
	p.pendingHudSticky = nil
}

func frameInventoryUpdates(s *serverInterface, p *RemotePlayer) {
	if !p.PendingInventoryUpdate {
		return
	}
	putAwayHeldItemIfGone(s, p)
	items := make([]*pb.InventoryItem, 0, len(p.Inventory))
	for _, it := range p.Inventory {
		items = append(items, &pb.InventoryItem{
			Definition: it.Definition,
			Count:      it.Count,
		})
	}
	p.currentFrame.InventoryUpdate = &pb.InventoryUpdate{Items: items}
	p.PendingInventoryUpdate = false
	s.saveProfile(p)
}

func copyStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
