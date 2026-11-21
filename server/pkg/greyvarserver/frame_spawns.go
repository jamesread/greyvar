package greyvarserver

import(
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	log "github.com/sirupsen/logrus"
)

func frameSpawnEntities(s *serverInterface, rp* RemotePlayer) {
	// Entities that went out of sight (moved to a grid this player isn't
	// shown) go; in map-pan this is anything that left their grid.
	for id, e := range rp.KnownEntities {
		if e == nil || id == rp.Entity.ServerId || s.entityInstances[id] == nil {
			continue
		}
		if !s.seesEntity(rp, e) {
			rp.PendingDespawns = append(rp.PendingDespawns, id)
			delete(rp.KnownEntities, id)
		}
	}
	for _, ve := range s.visibleEntities(rp) {
		entinst := ve.e
		if _, known := rp.KnownEntities[entinst.ServerId]; !known {
			log.WithFields(log.Fields {
				"ent": entinst.Definition,
				"rp": rp.Username,
				"gridId": rp.CurrentGridId,
			}).Info("Spawning entity for player")

			spawn := pb.EntitySpawn{}
			spawn.Definition = entinst.Definition
			spawn.InitialState = entinst.State
			spawn.EntityId = entinst.ServerId
			// Shifted into the player's grid's coordinates (camera.go).
			spawn.X = entinst.X + ve.dx
			spawn.Y = entinst.Y + ve.dy
			spawn.Appearance = appearanceToPB(entinst.Appearance)
			spawn.Label = entinst.Properties["label"]
			spawn.DrawBand = entinst.Draw.Band
			spawn.DrawSeq = entinst.Draw.Seq
			spawn.DrawIndex = entinst.Draw.Index

			rp.currentFrame.EntitySpawns = append(rp.currentFrame.EntitySpawns, &spawn)

			rp.KnownEntities[entinst.ServerId] = entinst;
			// Send its position next frame too (the client may be waiting
			// for an authoritative one, e.g. after a scroll transition).
			delete(rp.sentPositions, entinst.ServerId)
		}
	}
}

func frameSpawnPlayer(s *serverInterface, rp *RemotePlayer) {
	if !rp.Spawned {
		log.WithFields(log.Fields {
			"player": rp.Username,
		}).Info("Spawning player");

		playerJoin := pb.PlayerJoined{}
		playerJoin.Username = rp.Username
		playerJoin.EntityId = rp.Entity.ServerId

		// Only the joining client needs its entity id; others see this player via spawns.
		rp.currentFrame.PlayerJoined = &playerJoin

		rp.Spawned = true
	}
}
