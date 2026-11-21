package greyvarserver

// Portal gravity: a rift portal draws in players standing near it and only
// takes them once they reach its centre. Within portalGravityRadius px of
// the portal (player and portal positions compared directly: equal means
// standing dead centre) a player is pulled towards it every frame, gently
// at the edge (1 px a frame) and nearly as hard as walking near the middle,
// so you can walk out of the pull except right at the centre. Within
// portalCapturePx the portal fires (entityContactTriggered).
//
// A player thrown out by the portal (eject.go) is not pulled back: the
// throw lands them outside the radius, and they are immune until they have
// left it once (in case a wall cut the throw short).

import "math"

const (
	portalGravityRadius = 28.0 // px; the ejection throws 32
	portalCapturePx     = 2.0
	portalMaxPull       = 5.0 // px a frame at the centre (walking is 6)
)

func portalDistance(player, portal *Entity) (dx, dy, d float64) {
	dx, dy = float64(portal.X-player.X), float64(portal.Y-player.Y)
	return dx, dy, math.Hypot(dx, dy)
}

// portalPull is how far a player d px from a portal is pulled this frame.
func portalPull(d float64) float64 {
	if d >= portalGravityRadius {
		return 0
	}
	return 1 + (portalMaxPull-1)*(portalGravityRadius-d)/portalGravityRadius
}

// tickPortalGravity pulls rp towards the nearest rift portal in range.
func (s *serverInterface) tickPortalGravity(rp *RemotePlayer) {
	if rp == nil || rp.Entity == nil || rp.eject != nil || rp.seat != nil || rp.NeedsGridUpdate {
		return
	}
	var portal *Entity
	best := math.Inf(1)
	for _, ent := range s.entitiesOnGrid(rp.CurrentWorldId, rp.CurrentGridId) {
		if !isRiftPortal(ent) {
			continue
		}
		if _, _, d := portalDistance(rp.Entity, ent); d < best {
			portal, best = ent, d
		}
	}
	if rp.gravityImmune {
		if best < portalGravityRadius {
			return
		}
		rp.gravityImmune = false
	}
	if portal == nil || best <= portalCapturePx || best >= portalGravityRadius {
		return
	}
	dx, dy, d := portalDistance(rp.Entity, portal)
	pull := portalPull(d)
	var x, y int32
	if pull >= d-portalCapturePx/2 {
		x, y = portal.X, portal.Y // the last bit: onto the centre
	} else {
		x = rp.Entity.X + int32(math.Round(dx/d*pull))
		y = rp.Entity.Y + int32(math.Round(dy/d*pull))
	}
	if x == rp.Entity.X && y == rp.Entity.Y {
		return
	}
	if nx, ny, ok := s.resolveMoveDestination(rp, x, y); ok {
		rp.Entity.X, rp.Entity.Y = nx, ny
		s.processEntityInteractions(rp)
	}
}
