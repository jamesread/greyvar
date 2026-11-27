package greyvarserver

import (
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	log "github.com/sirupsen/logrus"
)

const interactRangePx = 24

func processInteractRequest(s *serverInterface, rp *RemotePlayer, req *pb.InteractRequest) {
	if rp == nil || req == nil || rp.Entity == nil {
		return
	}
	s.broadcastUse(rp, req.GetFacing())
	// A game mode can take a use over (events.go).
	if ent := s.entityInstances[req.EntityId]; ent != nil && ent.WorldId == rp.CurrentWorldId && ent.GridId == rp.CurrentGridId &&
		s.inInteractRange(rp.Entity, ent) && s.publish(&Event{Name: "interact", Player: rp, Entity: ent, World: ent.WorldId, Grid: ent.GridId}) {
		return
	}
	if rp.seat != nil {
		s.standUp(rp)
		return
	}
	if processEntityInteract(s, rp, req.EntityId) {
		return
	}
	// Then a seat in reach (benches, chairs: sit.go).
	if s.trySit(rp) {
		return
	}
	// Then a prop that says something when used (a fireplace: use_msg.go).
	if s.tryUseMsgProp(rp) {
		return
	}
	// Nothing to do with the entity (or none sent): act on the faced cell.
	if cell := req.GetCell(); cell != nil {
		// Repair a broken bridge; dig sand (or build a sifter on it), else
		// plant or harvest.
		if s.tryBrokenBridge(rp, cell.GetRow(), cell.GetCol()) {
			return
		}
		if s.trySandCell(rp, cell.GetRow(), cell.GetCol()) {
			return
		}
		s.processCellInteract(rp, cell.GetRow(), cell.GetCol())
	}
}

// processEntityInteract harvests a lootable entity in range. Returns whether
// it did anything.
func processEntityInteract(s *serverInterface, rp *RemotePlayer, entityId int64) bool {
	ent := s.entityInstances[entityId]
	if ent == nil {
		return false
	}

	if ent.WorldId != rp.CurrentWorldId || ent.GridId != rp.CurrentGridId {
		return false
	}

	if ent.ServerId == rp.Entity.ServerId {
		return false
	}

	if !s.inInteractRange(rp.Entity, ent) {
		return false
	}

	entdef := s.entityDefinitions[ent.Definition]
	if entdef == nil {
		return false
	}
	// A mannequin (any figure with a `wear` property): try the outfit on.
	if wear := entityWear(ent); len(wear) > 0 && ent.Appearance != nil {
		return s.tryOn(rp, ent, wear)
	}
	if isRiftTotem(ent) {
		return s.useRiftTotem(rp, ent)
	}
	if entdef.Dialog != "" {
		return s.startDialog(rp, ent, entdef.Dialog)
	}
	// The use button pulls a push block towards you (mechanics.go).
	if entdef.Pushable {
		return s.pullBlock(rp, ent)
	}
	// Resource deposits: build a machine (holding its kit) or gather one
	// by hand (deposits.go, machines.go); machines: collect, load, upgrade.
	if entdef.Deposit != nil {
		if _, kind := s.kindForKit(rp.heldItem()); kind != nil {
			return s.buildMachine(rp, ent, rp.heldItem())
		}
		return s.gatherDeposit(rp, ent)
	}
	if m := s.machineFor(ent); m != nil {
		return s.useMachine(rp, ent, m)
	}
	// Entities with interact rules (levers, chests) never fall through to
	// loot harvesting: an opened chest must not hand out its loot again.
	if entdef.Interact != nil {
		return s.interactBehaviour(rp, ent, entdef)
	}
	if len(lootFor(ent, entdef)) == 0 {
		// Nothing else to do with it: what it says when used (use_msg.go).
		if msg := s.entityUseMsg(ent); msg != "" {
			showUseMsg(rp, msg, ent.ServerId)
			return true
		}
		return false
	}

	log.WithFields(log.Fields{
		"player":   rp.Username,
		"entityId": ent.ServerId,
		"type":     ent.Definition,
	}).Info("Interact harvest")

	s.harvestEntity(rp, ent)
	return true
}

func entityInInteractRange(player, target *Entity) bool {
	return entityInRange(player, target, interactRangePx)
}

func entityInRange(player, target *Entity, rangePx int32) bool {
	if player == nil || target == nil {
		return false
	}
	dx := absInt32(player.X - target.X)
	dy := absInt32(player.Y - target.Y)
	return dx <= rangePx && dy <= rangePx
}

// inInteractRange uses the target's entdef interactRange when it has one
// (an NPC behind a counter), else the default.
func (s *serverInterface) inInteractRange(player, target *Entity) bool {
	r := int32(interactRangePx)
	if target != nil {
		if def := s.entityDefinitions[target.Definition]; def != nil && def.InteractRange > 0 {
			r = int32(def.InteractRange)
		}
	}
	return entityInRange(player, target, r)
}

func (s *serverInterface) harvestEntity(rp *RemotePlayer, ent *Entity) {
	entdef := s.entityDefinitions[ent.Definition]
	loot := lootFor(ent, entdef)
	if len(loot) == 0 {
		return
	}

	text := "Collected " + s.grantLoot(rp, loot)
	rp.PendingHudMessage = &text
	rp.PendingHudEntityId = ent.ServerId

	s.despawnEntity(ent.ServerId)
}

func (s *serverInterface) despawnEntity(entityID int64) {
	delete(s.entityInstances, entityID)
	for _, other := range s.remotePlayers {
		if _, known := other.KnownEntities[entityID]; known {
			other.PendingDespawns = append(other.PendingDespawns, entityID)
			delete(other.KnownEntities, entityID)
		}
		if other.ActiveEntityIds != nil {
			delete(other.ActiveEntityIds, entityID)
		}
	}
}
