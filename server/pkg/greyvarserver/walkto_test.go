package greyvarserver

import (
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// walkFrames runs frames (no keys pressed) until the walk ends or n frames.
func walkFrames(s *serverInterface, rp *RemotePlayer, n int) int {
	for i := 0; i < n; i++ {
		if rp.walk == nil {
			return i
		}
		s.frameTime += 70_000_000
		rp.currentFrame = &pb.ServerUpdate{}
		s.processPlayerRequests()
	}
	return n
}

func walkTo(s *serverInterface, rp *RemotePlayer, feetX, feetY int32) {
	rp.pendingRequests = append(rp.pendingRequests, &pb.ClientRequests{WalkToRequest: &pb.WalkToRequest{X: feetX, Y: feetY}})
	s.frameTime += 70_000_000
	s.processPlayerRequests()
}

// Up the beach ladder on 1.0 onto the hill: the path finds the ladder.
func TestWalkToFindsTheLadder(t *testing.T) {
	s := tailorServer(t)
	rp := playerOn(s, "1.0.tmj", 10*16, 9*16) // on the beach, left of the ladder
	walkTo(s, rp, 13*16+8, 3*16+14)            // a spot on the hill above it
	if rp.walk == nil {
		t.Fatal("a walk should start")
	}
	frames := walkFrames(s, rp, 200)
	if rp.walk != nil {
		t.Fatalf("walk still going after %d frames at (%d,%d)", frames, rp.Entity.X, rp.Entity.Y)
	}
	if rp.CurrentGridId != "1.0.tmj" || absInt32(rp.Entity.X-13*16) > 2 || absInt32(rp.Entity.Y-3*16) > 2 {
		t.Fatalf("should be on the hill at about (208,48), is at (%d,%d) on %s", rp.Entity.X, rp.Entity.Y, rp.CurrentGridId)
	}
}

// Across the plaza on 1.1, around whatever is in the way; a move key stops it.
func TestWalkToAcrossThePlazaAndCancel(t *testing.T) {
	s := tailorServer(t)
	rp := playerOn(s, "1.1.tmj", 7*16, 7*16)
	walkTo(s, rp, 12*16+8, 12*16+14)
	walkFrames(s, rp, 200)
	if rp.walk != nil || absInt32(rp.Entity.X-12*16) > 2 || absInt32(rp.Entity.Y-12*16) > 2 {
		t.Fatalf("should reach (192,192), is at (%d,%d)", rp.Entity.X, rp.Entity.Y)
	}

	walkTo(s, rp, 3*16+8, 12*16+14)
	walkFrames(s, rp, 3)
	if rp.walk == nil {
		t.Fatal("the second walk should be under way")
	}
	rp.pendingRequests = append(rp.pendingRequests, &pb.ClientRequests{MoveRequest: &pb.MoveRequest{Y: -1}})
	s.frameTime += 70_000_000
	s.processPlayerRequests()
	if rp.walk != nil {
		t.Fatal("a move key should cancel the walk")
	}
}

// A tap by an edge that leads to another map walks off that edge into it.
func TestWalkToTheEdgeChangesMap(t *testing.T) {
	s := tailorServer(t)
	rp := playerOn(s, "1.1.tmj", 9*16, 8*16)
	// 1.1's east edge leads to 1.2: tap 4 px from it, on the path row.
	walkTo(s, rp, 16*16-4, 7*16+8)
	if rp.walk == nil || rp.walk.exitDX != 1 {
		t.Fatalf("a tap by the east edge should plan a walk off it: %+v", rp.walk)
	}
	walkFrames(s, rp, 200)
	if rp.CurrentGridId != "1.2.tmj" {
		t.Fatalf("should have walked into 1.2, is on %s at (%d,%d)", rp.CurrentGridId, rp.Entity.X, rp.Entity.Y)
	}
}

// Somewhere unreachable (inside a wall): get as close as possible.
func TestWalkToUnreachableGetsClose(t *testing.T) {
	s := tailorServer(t)
	rp := playerOn(s, "1.0.tmj", 10*16, 9*16)
	walkTo(s, rp, 13*16+8, 7*16+4) // the cliff face beside the ladder
	walkFrames(s, rp, 200)
	if rp.walk != nil {
		t.Fatal("the walk should end")
	}
	dx, dy := rp.Entity.X+8-(13*16+8), rp.Entity.Y+14-(7*16+4)
	if dx*dx+dy*dy > 20*20 {
		t.Fatalf("should end near the cliff, ended at (%d,%d)", rp.Entity.X, rp.Entity.Y)
	}
}

// A tap by an edge whose nearest stretch is blocked heads for the nearest
// reachable spot on that edge, and still crosses.
func TestWalkToTheEdgeFindsAWayOff(t *testing.T) {
	s := tailorServer(t)
	rp := playerOn(s, "1.1.tmj", 7*16, 7*16)
	// 1.1's west edge is blocked at row 7 (tested above to be so).
	if s.canMoveTo(rp, rp.Entity, 0, 7*16) {
		t.Skip("the west edge at row 7 is open now; nothing to test")
	}
	walkTo(s, rp, 3, 7*16+8)
	walkFrames(s, rp, 400)
	if rp.CurrentGridId == "1.1.tmj" {
		// Only fine if no stretch of the west edge is reachable at all.
		for y := int32(0); y <= 15*16; y += 2 {
			if s.canMoveTo(rp, rp.Entity, 0, y) {
				if path, ok := s.findWalkPath(rp, walkPoint{0, y}, 15*16, 15*16, func(p walkPoint) bool { return p.x <= 0 }); path != nil && ok {
					t.Fatalf("the west edge is reachable at y=%d but the walk didn't take it; ended at (%d,%d)", y, rp.Entity.X, rp.Entity.Y)
				}
			}
		}
	}
}
