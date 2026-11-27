package greyvarserver

// Use messages: anything placed in a map (a prop such as a fireplace, or
// an entity) can have a use_msg property, on its tile in the tileset (every
// one of them says it) or on the placed object (just that one, overriding
// the tile's). Using it, when using does nothing else, shows the message;
// the use hint calls it "Look".

import (
	"github.com/jamesread/greyvar/datlib/gridfiles"
	"github.com/jamesread/greyvar/datlib/tiled"
)

const useMsgLabel = "Look"

// entityUseMsg is what using ent says, "" if nothing.
func (s *serverInterface) entityUseMsg(ent *Entity) string {
	vis, _, _ := s.entityVisualInfo(ent)
	return entityProp(ent, vis, tiled.UseMsgProperty)
}

// showUseMsg shows a use message, by the entity it came from (0: none).
func showUseMsg(rp *RemotePlayer, msg string, entityId int64) {
	m := msg
	rp.PendingHudMessage = &m
	rp.PendingHudEntityId = entityId
}

// useMsgProp is the prop with a use message that rp faces, if any: the
// faced point (as facedCellOf: 12px out from the player's middle) is on
// its footprint (stand props) or its image (floor and wall props), give or
// take a few pixels.
func (s *serverInterface) useMsgProp(rp *RemotePlayer) *gridfiles.Prop {
	g := s.gridForPlayer(rp)
	if g == nil || rp.Entity == nil {
		return nil
	}
	fx, fy := rp.faceX, rp.faceY
	if fx == 0 && fy == 0 {
		fy = 1
	}
	px := float64(rp.Entity.X + 8 + fx*12)
	py := float64(rp.Entity.Y + 8 + fy*12)
	const slack = 4
	for i := range g.Props {
		p := &g.Props[i]
		if p.UseMsg == "" {
			continue
		}
		rects := p.Footprint
		if len(rects) == 0 {
			rects = []gridfiles.CollisionRect{{X: float64(p.X), Y: float64(p.Y), W: float64(p.W), H: float64(p.H)}}
		}
		for _, r := range rects {
			if px >= r.X-slack && px < r.X+r.W+slack && py >= r.Y-slack && py < r.Y+r.H+slack {
				return p
			}
		}
	}
	return nil
}

// tryUseMsgProp shows the faced prop's use message.
func (s *serverInterface) tryUseMsgProp(rp *RemotePlayer) bool {
	p := s.useMsgProp(rp)
	if p == nil {
		return false
	}
	showUseMsg(rp, p.UseMsg, 0)
	return true
}
