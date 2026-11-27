package greyvarserver

import (
	"strings"
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// Every set of steps up the 1.0 hill is a ladder: walking up them, the
// player is centred on it and climbs (state climb); off the top, they walk
// again; and back down the same way. (Steps over a shore whose water the
// cliff face hides must still be reachable: the hidden water does not block.)
func TestClimbingTheStepsUpAHill(t *testing.T) {
	s := tailorServer(t)
	grid := s.gridById("isleOfStarting_dev_tiled", "1.0.tmj")
	ladders := 0
	for r := uint32(1); r+1 < grid.RowCount; r++ {
		for c := uint32(0); c < grid.ColCount; c++ {
			if !grid.LadderAt(r, c) || grid.LadderAt(r+1, c) {
				continue // not the bottom of a ladder
			}
			ladders++
			top := r
			for top > 0 && grid.LadderAt(top-1, c) {
				top--
			}
			climb(t, s, c, int32(r+1)*16+4, -1)
			climb(t, s, c, int32(top-1)*16-4, 1)
		}
	}
	if ladders < 2 {
		t.Fatalf("1.0 should have steps up its hill, found %d", ladders)
	}
}

// climb walks a player from y (in column col) along dy until they have been
// on the ladder and are off it again, checking the climb on the way.
func climb(t *testing.T, s *serverInterface, col uint32, y int32, dy int32) {
	t.Helper()
	rp := playerOn(s, "1.0.tmj", int32(col)*16+3, y)
	if !s.isTraversableAt(rp, rp.Entity.X, rp.Entity.Y) {
		t.Fatalf("ladder in column %d: the start %d,%d should be open ground", col, rp.Entity.X, y)
	}
	rp.Entity.State = "idle"
	climbed := false
	for i := 0; i < 60; i++ {
		rp.currentFrame = &pb.ServerUpdate{}
		processMoveRequest(s, rp, &pb.MoveRequest{Y: dy})
		_, _, on := s.ladderCellAt(rp, rp.Entity.X, rp.Entity.Y)
		if climbed && !on {
			break
		}
		if on {
			climbed = true
			if rp.Entity.State != climbState {
				t.Fatalf("column %d: on the ladder at %d,%d the state is %q", col, rp.Entity.X, rp.Entity.Y, rp.Entity.State)
			}
			if rp.Entity.X != int32(col)*16 {
				t.Fatalf("column %d: on the ladder the player is centred on it: x %d, want %d", col, rp.Entity.X, int32(col)*16)
			}
		}
	}
	if !climbed {
		t.Fatalf("column %d (dy %d): walking never reached the ladder (stopped at %d,%d)", col, dy, rp.Entity.X, rp.Entity.Y)
	}
	if _, _, on := s.ladderCellAt(rp, rp.Entity.X, rp.Entity.Y); on {
		t.Fatalf("column %d (dy %d): walking on should leave the ladder (at %d,%d)", col, dy, rp.Entity.X, rp.Entity.Y)
	}
	if rp.Entity.State != "idle" {
		t.Fatalf("column %d: off the ladder the state is back to idle, not %q", col, rp.Entity.State)
	}
}

// Smashing a rock swings the pickaxe at it, for everyone watching and the
// smasher too.
func TestSmashingARockSwingsThePickaxe(t *testing.T) {
	s := tailorServer(t)
	stone := entityOn(t, s, "1.0.tmj", "deposit_stone")
	rp := playerOn(s, "1.0.tmj", stone.X, stone.Y+16)
	rp.addInventoryItem("pickaxe", 1)
	rp.currentFrame = &pb.ServerUpdate{}
	processInteractRequest(s, rp, &pb.InteractRequest{EntityId: stone.ServerId, Facing: "Up"})
	got := ""
	for _, ec := range rp.currentFrame.EntityStateChanges {
		if ec.EntityId == rp.Entity.ServerId && strings.HasPrefix(ec.NewState, "swing") {
			got = ec.NewState
		}
	}
	if got != "swingUp" {
		t.Fatalf("smashing the rock above should swing up, got %q", got)
	}
}
