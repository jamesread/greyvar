package greyvarserver

import pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"

var useFacings = map[string]bool{
	"Up": true, "Down": true, "Left": true, "Right": true,
	"UpLeft": true, "UpRight": true, "DownLeft": true, "DownRight": true,
}

// useState names the one-off "use" event for a facing, e.g. Left -> useLeft
// (the player rig's use clips; diagonals fall back to the side clip on the
// client). Unknown facings use the front view.
func useState(facing string) string {
	if !useFacings[facing] {
		facing = "Down"
	}
	return "use" + facing
}

// broadcastUse tells the other players who can see rp that it pressed the
// action key, so they play its use animation. Like bumps it is an event, not
// a state; the sender already played it locally when the key went down.
func (s *serverInterface) broadcastUse(rp *RemotePlayer, facing string) {
	if rp.Entity == nil {
		return
	}
	change := &pb.EntityStateChange{EntityId: rp.Entity.ServerId, NewState: useState(facing)}
	for _, p := range s.remotePlayers {
		if p == rp || p.currentFrame == nil {
			continue
		}
		if !s.seesEntity(p, rp.Entity) {
			continue
		}
		if _, known := p.KnownEntities[rp.Entity.ServerId]; !known {
			continue
		}
		p.currentFrame.EntityStateChanges = append(p.currentFrame.EntityStateChanges, change)
	}
}

// swingTools are the items with a swing animation, and its clip name: the
// rig's swing<Dir> clips draw a pickaxe, chop<Dir> an axe, dig<Dir> a
// spade (shovel).
var swingTools = map[string]string{"pickaxe": "swing", "axe": "chop", "shovel": "dig"}

// facingToward is the facing (Up, Down, Left, Right) from ent towards
// target, along whichever axis is further.
func facingToward(ent, target *Entity) string {
	dx, dy := target.X-ent.X, target.Y-ent.Y
	if absInt32(dx) > absInt32(dy) {
		if dx < 0 {
			return "Left"
		}
		return "Right"
	}
	if dy < 0 {
		return "Up"
	}
	return "Down"
}

// broadcastSwing plays rp's swing of tool towards target for everyone who
// can see rp, rp included (unlike use, which the sender plays itself when
// the key goes down, a swing only happens once the server has agreed to it).
func (s *serverInterface) broadcastSwing(rp *RemotePlayer, target *Entity, tool string) {
	clip := swingTools[tool]
	if rp.Entity == nil || target == nil || clip == "" {
		return
	}
	change := &pb.EntityStateChange{EntityId: rp.Entity.ServerId, NewState: clip + facingToward(rp.Entity, target)}
	for _, p := range s.remotePlayers {
		if p.currentFrame == nil {
			continue
		}
		if p != rp {
			if !s.seesEntity(p, rp.Entity) {
				continue
			}
			if _, known := p.KnownEntities[rp.Entity.ServerId]; !known {
				continue
			}
		}
		p.currentFrame.EntityStateChanges = append(p.currentFrame.EntityStateChanges, change)
	}
}
