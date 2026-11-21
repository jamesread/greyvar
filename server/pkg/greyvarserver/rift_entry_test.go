package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func isleRiftPortal(t *testing.T, s *serverInterface) *Entity {
	t.Helper()
	for _, e := range s.entitiesOnGrid("isleOfStarting_dev_tiled", "1.1.tmj") {
		if e.Definition == "riftPortal" {
			return e
		}
	}
	t.Fatal("isleOfStarting 1.1 should have a rift portal")
	return nil
}

func stepOn(s *serverInterface, rp *RemotePlayer, x, y int32) {
	rp.Entity.X, rp.Entity.Y = x, y
	s.processEntityInteractions(rp)
}

// The portal on the spawn grid: step on for a puzzle, friends who follow
// join it, and the exit brings you back onto the portal without sending you
// straight back in.
func TestPuzzlePortalOnIsleOfStarting(t *testing.T) {
	s, ann, bob := partyServer(t)
	portal := isleRiftPortal(t, s)
	if !s.isTraversableOnGrid("isleOfStarting_dev_tiled", "1.1.tmj", portal.X, portal.Y) {
		t.Fatal("the portal should be on open ground")
	}

	stepOn(s, ann, portal.X, portal.Y)
	inst := s.riftFor(ann.CurrentWorldId)
	if inst == nil || inst.spec.Level != 1 {
		t.Fatalf("ann should be in a level 1 puzzle, is in %s", ann.CurrentWorldId)
	}
	stepOn(s, bob, portal.X, portal.Y)
	if bob.CurrentWorldId != inst.id {
		t.Fatalf("bob should join ann's puzzle %s, is in %s", inst.id, bob.CurrentWorldId)
	}

	exit := findRiftEnt(t, s, inst, "exit")
	stepOn(s, bob, exit.X, exit.Y)
	for _, p := range []*RemotePlayer{ann, bob} {
		if p.CurrentWorldId != "isleOfStarting_dev_tiled" || p.Entity.X != portal.X || p.Entity.Y != portal.Y {
			t.Fatalf("%s should be back on the portal, is in %s at %d,%d", p.Username, p.CurrentWorldId, p.Entity.X, p.Entity.Y)
		}
		// Standing (or shuffling) on the portal does not fire it again...
		stepOn(s, p, portal.X+2, portal.Y)
		if s.riftFor(p.CurrentWorldId) != nil {
			t.Fatalf("%s was sent straight back into a puzzle", p.Username)
		}
	}
	// ...stepping off and on again does: the next level.
	stepOn(s, ann, portal.X, portal.Y+32)
	stepOn(s, ann, portal.X, portal.Y)
	next := s.riftFor(ann.CurrentWorldId)
	if next == nil || next.spec.Level != 2 {
		t.Fatalf("stepping back on should start level 2, in %s", ann.CurrentWorldId)
	}
}

func TestPuzzlePortalFixedLevelAndMechanics(t *testing.T) {
	s, ann, _ := partyServer(t)
	portal := isleRiftPortal(t, s)
	portal.Properties = map[string]string{"rift_level": "6", "rift_mechanics": "lever"}
	stepOn(s, ann, portal.X, portal.Y)
	inst := s.riftFor(ann.CurrentWorldId)
	if inst == nil || inst.spec.Level != 6 {
		t.Fatalf("portal puzzle_level 6: in %s", ann.CurrentWorldId)
	}
	for _, e := range inst.result.Puzzle.Ents {
		if typ := e.Kind.Type(); typ == "pushBlock" || typ == "pressureButton" {
			t.Fatalf("lever-only portal placed a %s", typ)
		}
	}
}

func TestConsolePuzzleCommand(t *testing.T) {
	s, ann, _ := partyServer(t)
	last := func() string { return ann.PendingConsoleMessages[len(ann.PendingConsoleMessages)-1] }

	processRiftRequest(s, ann, &pb.RiftRequest{Level: 3, Seed: 4})
	inst := s.riftFor(ann.CurrentWorldId)
	if inst == nil || inst.spec.Level != 3 || inst.spec.Seed != 4 || !strings.Contains(last(), "level 3") {
		t.Fatalf("puzzle 3 seed=4: in %s, said %q", ann.CurrentWorldId, last())
	}
	processRiftRequest(s, ann, &pb.RiftRequest{Level: 2})
	if !strings.Contains(last(), "already in a rift") {
		t.Fatalf("a second puzzle from inside one: %q", last())
	}
	processRiftRequest(s, ann, &pb.RiftRequest{Leave: true})
	if s.riftFor(ann.CurrentWorldId) != nil || s.riftFor(inst.id) != nil || last() != "left the rift" {
		t.Fatalf("leave: in %s, said %q", ann.CurrentWorldId, last())
	}
	processRiftRequest(s, ann, &pb.RiftRequest{Leave: true})
	if !strings.Contains(last(), "not in a rift") {
		t.Fatalf("leave outside a puzzle: %q", last())
	}
	processRiftRequest(s, ann, &pb.RiftRequest{Mechanics: []string{"lever,teleport"}})
	if !strings.Contains(last(), "unknown mechanic") || s.riftFor(ann.CurrentWorldId) != nil {
		t.Fatalf("bad mechanic: %q", last())
	}
	processRiftRequest(s, ann, &pb.RiftRequest{Mechanics: []string{"lever", "keyChest"}})
	if s.riftFor(ann.CurrentWorldId) == nil {
		t.Fatalf("puzzle mechanics=lever,keyChest: %q", last())
	}
}

// Coming back out of a rift, the portal throws you forward out of it
// (south by default), easing to a stop; moves made meanwhile are dropped.
func TestPortalEjectsReturningPlayer(t *testing.T) {
	s, ann, _ := partyServer(t)
	portal := isleRiftPortal(t, s)
	stepOn(s, ann, portal.X, portal.Y)
	if s.riftFor(ann.CurrentWorldId) == nil {
		t.Fatal("ann should be in a rift")
	}
	if err := s.leaveRift(ann); err != nil {
		t.Fatal(err)
	}
	if ann.CurrentGridId != "1.1.tmj" || ann.Entity.X != portal.X || ann.Entity.Y != portal.Y || ann.eject == nil {
		t.Fatalf("ann should land on the portal and be ejected: (%d,%d) %+v", ann.Entity.X, ann.Entity.Y, ann.eject)
	}
	frame := func() {
		s.frameTime += 70_000_000
		ann.pendingRequests = append(ann.pendingRequests, &pb.ClientRequests{MoveRequest: &pb.MoveRequest{Y: -1}})
		s.processPlayerRequests()
	}
	frame() // grid not sent yet: held on the portal
	ann.NeedsGridUpdate = false
	var ys []int32
	for i := 0; i < ejectHoldFrames+len(ejectSteps); i++ {
		frame()
		ys = append(ys, ann.Entity.Y)
	}
	if ann.Entity.X != portal.X || ann.Entity.Y != portal.Y+32 {
		t.Fatalf("ejected to (%d,%d), want 32 px south of the portal (%d,%d); path %v", ann.Entity.X, ann.Entity.Y, portal.X, portal.Y+32, ys)
	}
	if ann.eject == nil {
		t.Fatal("the last frame of the push still ignores moves")
	}
	// The next frame is yours again: one step, not the moves sent meanwhile.
	frame()
	if ann.eject != nil || ann.Entity.Y != portal.Y+32-DISTANCE_PER_REQUEST {
		t.Fatalf("after the push you walk one step (dropped moves are not queued): y=%d", ann.Entity.Y)
	}
	if s.riftFor(ann.CurrentWorldId) != nil {
		t.Fatal("the push must not send ann back in")
	}
}

// Portal gravity: standing near the portal draws you to its centre, and only
// there does it take you; from the edge of the pull you can walk away.
func TestPortalGravityDrawsPlayersIn(t *testing.T) {
	s, ann, bob := partyServer(t)
	portal := isleRiftPortal(t, s)
	idle := func(rp *RemotePlayer) {
		s.frameTime += 70_000_000
		s.processPlayerRequests()
	}

	// Out of range: nothing happens.
	bob.Entity.X, bob.Entity.Y = portal.X, portal.Y+30
	idle(bob)
	if bob.Entity.Y != portal.Y+30 {
		t.Fatalf("30 px away should be out of the pull, moved to y=%d", bob.Entity.Y)
	}
	bob.Entity.X, bob.Entity.Y = 200, 200

	// In range: drawn in, gently then faster, and taken at the centre.
	ann.Entity.X, ann.Entity.Y = portal.X, portal.Y+20
	var ys []int32
	for i := 0; i < 20 && ann.CurrentGridId == "1.1.tmj" && s.riftFor(ann.CurrentWorldId) == nil; i++ {
		before := ann.Entity.Y
		idle(ann)
		if s.riftFor(ann.CurrentWorldId) == nil {
			ys = append(ys, ann.Entity.Y)
			if ann.Entity.Y >= before {
				t.Fatalf("ann should be pulled closer every frame: %v", ys)
			}
		}
	}
	if s.riftFor(ann.CurrentWorldId) == nil {
		t.Fatalf("ann should be drawn into the rift, path %v", ys)
	}
	if len(ys) < 3 {
		t.Fatalf("the pull should take a few frames, not snap: %v", ys)
	}
	for _, y := range ys[:len(ys)-1] {
		if y-portal.Y <= int32(portalCapturePx) {
			t.Fatalf("taken only at the centre, but was at %d px earlier: %v", y-portal.Y, ys)
		}
	}

	// From the edge of the pull, walking away wins.
	bob.Entity.X, bob.Entity.Y = portal.X, portal.Y+24
	for i := 0; i < 4; i++ {
		bob.pendingRequests = append(bob.pendingRequests, &pb.ClientRequests{MoveRequest: &pb.MoveRequest{Y: 1}})
		idle(bob)
	}
	if bob.Entity.Y <= portal.Y+24 || s.riftFor(bob.CurrentWorldId) != nil {
		t.Fatalf("bob should walk out of the pull, is at y=%d", bob.Entity.Y-portal.Y)
	}
}
