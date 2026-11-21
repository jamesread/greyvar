package greyvarserver

import (
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// A park bench in the plaza (isleOfStarting 1.1): two places side by side.
func TestSitOnTheParkBench(t *testing.T) {
	s := tailorServer(t)
	const grid = "1.1.tmj"
	use := func(rp *RemotePlayer) {
		rp.currentFrame = &pb.ServerUpdate{}
		processInteractRequest(s, rp, &pb.InteractRequest{Facing: "Up"})
	}
	var places [][2]int32
	for _, p := range s.gridById("isleOfStarting_dev_tiled", grid).Props {
		if p.Name == "park_bench" && p.Seats == 2 {
			places = seatPlaces(p)
			break
		}
	}
	if len(places) != 2 {
		t.Fatal("1.1 should have a two-seat park bench")
	}
	left, right := places[0], places[1]
	// Somewhere open in reach of each place (in front of the bench).
	probe := playerOn(s, grid, 0, 0)
	near := func(pl [2]int32) (int32, int32) {
		for dy := int32(0); dy <= 20; dy += 2 {
			for _, dx := range []int32{0, -2, 2, -4, 4, -6, 6} {
				x, y := pl[0]-8+dx, pl[1]-16+dy
				if s.isTraversableAt(probe, x, y) {
					return x, y
				}
			}
		}
		t.Fatalf("no open ground in front of the bench place %v", pl)
		return 0, 0
	}
	ax, ay := near(left)
	bx, by := near(right)
	delete(s.remotePlayers, "visitor")
	ann := playerOn(s, grid, ax, ay)
	use(ann)
	if ann.seat == nil || ann.Entity.State != "sit" || ann.Entity.X != left[0]-8 || ann.Entity.Y != left[1]-2-16 {
		t.Fatalf("ann should sit at the bench's left place: seat %+v state %q at (%d,%d)", ann.seat, ann.Entity.State, ann.Entity.X, ann.Entity.Y)
	}
	sawSit := false
	for _, c := range ann.currentFrame.EntityStateChanges {
		sawSit = sawSit || c.EntityId == ann.Entity.ServerId && c.NewState == "sit"
	}
	if !sawSit {
		t.Fatal("ann's own client should be told she sat down")
	}

	// Bob, beside her, gets the other place; carl finds no room.
	bob := &RemotePlayer{Username: "bob", Entity: &Entity{ServerId: s.nextEntityId(), Definition: "player", X: bx, Y: by, WorldId: ann.CurrentWorldId, GridId: grid},
		CurrentWorldId: ann.CurrentWorldId, CurrentGridId: grid, KnownEntities: map[int64]*Entity{}, currentFrame: &pb.ServerUpdate{}}
	s.entityInstances[bob.Entity.ServerId] = bob.Entity
	s.remotePlayers["bob"] = bob
	use(bob)
	if bob.seat == nil || bob.Entity.X != right[0]-8 {
		t.Fatalf("bob should take the right place, is at x=%d (%+v)", bob.Entity.X, bob.seat)
	}
	carl := &RemotePlayer{Username: "carl", Entity: &Entity{ServerId: s.nextEntityId(), Definition: "player", X: (ax + bx) / 2, Y: ay, WorldId: ann.CurrentWorldId, GridId: grid},
		CurrentWorldId: ann.CurrentWorldId, CurrentGridId: grid, KnownEntities: map[int64]*Entity{}, currentFrame: &pb.ServerUpdate{}}
	s.entityInstances[carl.Entity.ServerId] = carl.Entity
	s.remotePlayers["carl"] = carl
	if use(carl); carl.seat != nil {
		t.Fatal("a full bench has no room for carl")
	}

	// Moving stands ann up where she was; so does the use key for bob.
	processMoveRequest(s, ann, &pb.MoveRequest{Y: 1})
	if ann.seat != nil || ann.Entity.State != "idle" || ann.Entity.X != ax || ann.Entity.Y != ay {
		t.Fatalf("ann should be back on her feet at (%d,%d), is at (%d,%d) %q", ax, ay, ann.Entity.X, ann.Entity.Y, ann.Entity.State)
	}
	use(bob)
	if bob.seat != nil || bob.Entity.X != bx || bob.Entity.Y != by {
		t.Fatalf("the use key should stand bob up at (%d,%d), is at (%d,%d)", bx, by, bob.Entity.X, bob.Entity.Y)
	}
	// Now there is room for carl.
	if use(carl); carl.seat == nil {
		t.Fatal("carl should sit once a place is free")
	}

	// Too far from any seat: nothing.
	far := &RemotePlayer{Username: "far", Entity: &Entity{ServerId: s.nextEntityId(), Definition: "player", X: left[0] - 8, Y: left[1] + 40, WorldId: ann.CurrentWorldId, GridId: grid},
		CurrentWorldId: ann.CurrentWorldId, CurrentGridId: grid, KnownEntities: map[int64]*Entity{}, currentFrame: &pb.ServerUpdate{}}
	if use(far); far.seat != nil {
		t.Fatal("no seat within reach")
	}
}
