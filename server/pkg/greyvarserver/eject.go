package greyvarserver

// Ejection: coming back out of a rift, the portal throws the player forward
// out of it instead of leaving them standing on it. returnFromRift starts
// one when the player lands on a rift portal; each frame then moves them a
// step along the portal's `eject` direction (map property, default south),
// fast at first and slowing to a stop, while their own moves are ignored.
// A wall ends it early.

import (
	"github.com/jamesread/greyvar/datlib/tiled"
)

// ejectSteps are the px moved on each frame of an ejection (walking is
// DISTANCE_PER_REQUEST a frame): 32 px, two cells, clear of the portal.
var ejectSteps = []int32{9, 8, 6, 4, 3, 2}

// ejectHoldFrames: frames on the portal, once the client has the grid,
// before the push (so the player sees where they came out).
const ejectHoldFrames = 4

type ejection struct {
	dx, dy int32
	hold   int
	step   int
}

func ejectDirection(name string) (int32, int32) {
	switch name {
	case "north":
		return 0, -1
	case "east":
		return 1, 0
	case "west":
		return -1, 0
	}
	return 0, 1
}

// startEjection pushes rp out of the rift portal they are standing on, if any.
func (s *serverInterface) startEjection(rp *RemotePlayer) {
	if rp == nil || rp.Entity == nil {
		return
	}
	for _, ent := range s.entitiesOnGrid(rp.CurrentWorldId, rp.CurrentGridId) {
		if ent.Definition != "riftPortal" {
			continue
		}
		vis, ct, ok := s.entityVisualInfo(ent)
		if !ok || ct != tiled.CollisionPressure {
			continue
		}
		if hit, _ := s.entityContactTriggered(rp.Entity, ent, vis, ct); hit {
			dx, dy := ejectDirection(entityProp(ent, vis, "eject"))
			rp.eject = &ejection{dx: dx, dy: dy, hold: ejectHoldFrames}
			rp.gravityImmune = true
			return
		}
	}
}

// tickEjection moves an ejected player one step; true while it lasts (the
// frame's move is used up).
func (s *serverInterface) tickEjection(rp *RemotePlayer) bool {
	e := rp.eject
	if e == nil {
		return false
	}
	if rp.NeedsGridUpdate {
		return true // the client hasn't got the grid yet
	}
	if e.hold > 0 {
		e.hold--
		return true
	}
	if e.step >= len(ejectSteps) {
		rp.eject = nil
		return false
	}
	n := ejectSteps[e.step]
	e.step++
	x, y, ok := s.resolveMoveDestination(rp, rp.Entity.X+e.dx*n, rp.Entity.Y+e.dy*n)
	if !ok {
		rp.eject = nil
		return true
	}
	rp.Entity.X, rp.Entity.Y = x, y
	rp.TimeOfLastMoveRequest = s.frameTime
	s.processEntityInteractions(rp)
	return true
}
